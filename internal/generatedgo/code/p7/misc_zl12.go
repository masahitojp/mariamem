package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL12and_all_keysP15RANGE_OPT_PARAMP7SEL_ARGS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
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
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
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
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v10 = F__ZL28sel_arg_and_weight_heuristicP15RANGE_OPT_PARAMP7SEL_ARGS2_(m, l0, l1, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 4)))
	v226 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 4))) = v225 + v226
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	v231 = v229 + v226
	v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 2))))
	if base.Ui32(v232) < base.Ui32(v231) {
		goto L87
	} else {
		goto L88
	}
L2:
	;
	return int32(0)
L3:
	;
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v215 = l1
	goto L6
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v14 != int32(1) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return v215
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v19 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v14 + v17 - v19
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v24 = v22 - v19
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	if v26 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v54 == int32(2) {
		goto L24
	} else {
		goto L25
	}
L10:
	;
	goto L9
L11:
	;
	goto L10
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v29 + v24
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
	if v33 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	v41 = v32
	goto L14
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4)))
	if v42 != int32(18561072) {
		v41 = v42
		goto L14
	} else {
		goto L16
	}
L15:
	;
	v45 = v41
	goto L17
L16:
	;
	goto L15
L17:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 48, 4)))
	if v48 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L11
L19:
	;
	F__ZN7SEL_ARG19increment_use_countEl(m, v45, (v36-v24)*v24)
	mBase = m.M
	goto L21
L20:
	;
	goto L21
L21:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 36, 4)))
	if v50 != 0 {
		v45 = v50
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	v84 = l1
	goto L34
L24:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	if v57 == int32(3) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v76 == int32(0) {
		v218 = l1
		goto L1
	} else {
		goto L33
	}
L27:
	;
	return l2
L28:
	;
	goto L29
L29:
	;
	v61 = int32(18561072)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v61
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8))) = int64(0)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v67 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = int32(1)
	goto L23
L31:
	;
	goto L32
L32:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v72 + int32(1)
	goto L23
L33:
	;
	goto L23
L34:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 28, 4)))
	if v88 != int32(18561072) {
		v84 = v88
		goto L34
	} else {
		goto L36
	}
L35:
	;
	if v9 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L35
L37:
	;
	if v199 != 0 {
		v218 = v199
		goto L1
	} else {
		goto L86
	}
L38:
	;
	v94 = l1
	v98 = v84
	goto L41
L39:
	;
	goto L40
L40:
	;
	v131 = l1
	v135 = v84
	goto L57
L41:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4)))
	if v101 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 36, 4)))
	if v129 != 0 {
		v94 = v126
		v98 = v129
		goto L41
	} else {
		goto L56
	}
L44:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 60, 4)))
	v103 = F__ZL7key_andP15RANGE_OPT_PARAMP7SEL_ARGS2_j(m, l0, v101, l2, l3)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L2
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4))) = l2
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 60, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 60, 4))) = v122 + v123
	v126 = v94
	goto L43
L47:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 60, 4))) = v113 + (v112 - v102)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2220, 4)))
	if base.Ui32(v117) <= base.Ui32(v119) {
		v126 = v94
		goto L43
	} else {
		goto L55
	}
L48:
	;
	if v103 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 56, 4)))
	if v105 != 0 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	v109 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4))) = v109
	v112 = v109
	goto L47
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4))) = v103
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 60, 4)))
	v112 = v107
	goto L47
L53:
	;
	goto L54
L54:
	;
	v108 = F__ZN7SEL_ARG11tree_deleteEPS_(m, v94, v98)
	mBase = m.M
	v126 = v108
	goto L43
L55:
	;
	v218 = v94
	goto L1
L56:
	;
	v199 = v126
	goto L37
L57:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 4)))
	if v138 != 0 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	v199 = v194
	goto L37
L59:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 36, 4)))
	if v197 != 0 {
		v131 = v194
		v135 = v197
		goto L57
	} else {
		goto L85
	}
L60:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 60, 4)))
	v140 = F__ZL7key_andP15RANGE_OPT_PARAMP7SEL_ARGS2_j(m, l0, v138, l2, l3)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L2
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 4))) = l2
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 60, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 60, 4))) = v190 + v191
	v194 = v131
	goto L59
L63:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 60, 4))) = v152 + (v151 - v139)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 4)))
	if v157 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L64:
	;
	if v140 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 56, 4)))
	if v142 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v148 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 4))) = v148
	v151 = v148
	goto L63
L68:
	;
	v145 = F__ZN7SEL_ARG11tree_deleteEPS_(m, v131, v135)
	mBase = m.M
	v194 = v145
	goto L59
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 4))) = v140
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 60, 4)))
	v151 = v147
	goto L63
L71:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 2220, 4)))
	if base.Ui32(v185) <= base.Ui32(v187) {
		v194 = v131
		goto L59
	} else {
		goto L84
	}
L72:
	;
	goto L71
L73:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 12, 4))) = v160 + v9
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 28, 4)))
	if v164 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 12, 4)))
	v172 = v163
	goto L75
L75:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 28, 4)))
	if v173 != int32(18561072) {
		v172 = v173
		goto L75
	} else {
		goto L77
	}
L76:
	;
	v176 = v172
	goto L78
L77:
	;
	goto L76
L78:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 48, 4)))
	if v179 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L72
L80:
	;
	F__ZN7SEL_ARG19increment_use_countEl(m, v176, (v167-v9)*v9)
	mBase = m.M
	goto L82
L81:
	;
	goto L82
L82:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 36, 4)))
	if v181 != 0 {
		v176 = v181
		goto L78
	} else {
		goto L83
	}
L83:
	;
	goto L79
L84:
	;
	v218 = v131
	goto L1
L85:
	;
	goto L58
L86:
	;
	v215 = int32(18561072)
	goto L6
L87:
	;
	v234 = v231
	goto L89
L88:
	;
	v234 = v232
	goto L89
L89:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 6, 2))) = uint16(v234)
	return v218
}
func F__ZL12buf_relocateP10buf_page_tS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	v12 = m.G0
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v25 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742308), int32(0), 4)))))
	v26 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v15)>>(uint(int64(32))%64)))*int32(1048577)+base.I32_wrap_i64(v15), v25)
	v28 = base.I32_div_u_s(v26, int32(15))
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 2))))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v41 = l1 + int32(60)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v44 == int32(0) {
	} else {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
		if v47 == int32(0) {
		} else {
			v51 = l1 + int32(72)
			for {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
				v59 = base.AtomicRmwCmpxchg32(m, v51, int32(0), v55, v55|int32(-2147483648))
				if v55 != v59 {
					continue
				} else {
					break
				}
				break
			}
			v62 = l1 + int32(68)
			for {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
				v70 = base.AtomicRmwCmpxchg32(m, v62, int32(0), v66, v66+int32(1))
				if v66 != v70 {
					continue
				} else {
					break
				}
				break
			}
			v72 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v62, v72)
			mBase = m.M
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
			if v74&v72 == int32(0) {
			} else {
				v80 = v74
				for {
					F___wait(m, v51, int32(0), v80)
					mBase = m.M
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
					if v84&int32(2147483647) != 0 {
						v80 = v84
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	v95 = l1 + int32(108)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v98 == int32(0) {
	} else {
		v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
		if v101 == int32(0) {
		} else {
			v105 = l1 + int32(120)
			for {
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
				v113 = base.AtomicRmwCmpxchg32(m, v105, int32(0), v109, v109|int32(-2147483648))
				if v109 != v113 {
					continue
				} else {
					break
				}
				break
			}
			v116 = l1 + int32(116)
			for {
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
				v124 = base.AtomicRmwCmpxchg32(m, v116, int32(0), v120, v120+int32(1))
				if v120 != v124 {
					continue
				} else {
					break
				}
				break
			}
			v126 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v116, v126)
			mBase = m.M
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
			if v128&v126 == int32(0) {
			} else {
				v134 = v128
				for {
					F___wait(m, v105, int32(0), v134)
					mBase = m.M
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
					if v138&int32(2147483647) != 0 {
						v134 = v138
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	v148 = F__ZN10buf_page_tC2ERKS_(m, l1, l0)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		m.ExcPending = 0
		m.G0 = v12
		F__ZSt9terminatev(m)
		mBase = m.M
		v155 = m.ExcPending
		if v155 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 2))) = uint16(v29)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v30
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v31
		v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742840, 0, 4)))
		if v160 == l0 {
			v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 192, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742840, 0, 4))) = v163
		} else {
		}
		v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742848, 0, 4)))
		if v166 == l0 {
			v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 192, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742848, 0, 4))) = v169
		} else {
		}
		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
		if v172 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
			mBase = m.M
			v179 = m.ExcPending
			if v179 != 0 {
				m.ExcPending = 0
				m.G0 = v12
				F__ZSt9terminatev(m)
				mBase = m.M
				v185 = m.ExcPending
				if v185 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
			v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742864, 0, 4)))
			v191 = l0 + v190
			v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
			if v192 != 0 {
				v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v190)), 0, 4))) = v194
				v199 = v194
			} else {
				v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4))) = v197
				v199 = v197
			}
			if v199 != 0 {
				v205 = v199 + v190
			} else {
				v205 = int32(18742852)
			}
			v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4))) = v206
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8))) = int64(0)
			v210 = int32(18742852)
			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4))) = v212 - int32(1)
			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742864, 0, 4)))
			if v188 != 0 {
				v218 = v217 + v148
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v188
				v220 = v217 + v188
				v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v221
				if v221 != 0 {
					v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742864, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+v224)), 0, 4))) = v148
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4))) = v148
				v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4)))
				if v229 == v188 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4))) = v148
				} else {
				}
			} else {
				v231 = v217 + v148
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = int32(0)
				v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742856, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4))) = v235
				if v235 != 0 {
					v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742864, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+v238)), 0, 4))) = v148
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742856, 0, 4))) = v148
				v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4)))
				if v244 != 0 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742860, 0, 4))) = v148
				}
			}
			v256 = int32(18742852)
			v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4))) = v258 + int32(1)
			v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4)))
			if l0 == v263 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4))) = v148
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
			v272 = v14 + v26<<(uint(int32(2))%32) + v28<<(uint(int32(2))%32) + int32(4)
			for {
				v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
				if l0 != v282 {
					v272 = v282 + int32(8)
					continue
				} else {
					break
				}
				break
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v148
			return
		}
	}
}
func F__ZL12do_save_blobPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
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
	var v34 int32
	_ = v34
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(800)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 2))) = uint16(v2)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v6 + int32(32)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v21 = v6 + int32(8)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, v19, v21, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v45 = int32(m.ExcTag)
		v46 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
		if v49 == int32(1) {
			v52 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v52)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
			F_my_free(m, v54)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v45)
					m.ExcVals[0] = uint64(v46)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v45)
				m.ExcVals[0] = uint64(v46)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v28
		v34 = F__ZN13Binary_string4copyERKS_(m, l0+int32(48), v6+int32(12))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			v45 = int32(m.ExcTag)
			v46 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
			if v49 == int32(1) {
				v52 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v52)
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				F_my_free(m, v54)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v45)
						m.ExcVals[0] = uint64(v46)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v45)
					m.ExcVals[0] = uint64(v46)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4)))
			v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32) int32)(m, v36, v37, v38, v39)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				v45 = int32(m.ExcTag)
				v46 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
				if v49 == int32(1) {
					v52 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v52)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
					F_my_free(m, v54)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v45)
							m.ExcVals[0] = uint64(v46)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v45)
						m.ExcVals[0] = uint64(v46)
						m.ExcPending = 1
					}
					return
				}
			} else {
				v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
				if v64 == int32(1) {
					v67 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v67)
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
					F_my_free(m, v69)
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v6 + int32(800)
						return
					}
				} else {
					m.G0 = v6 + int32(800)
					return
				}
			}
		}
	}
}
func F__ZL12make_db_listP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEP22st_lookup_field_values(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))))
	if v12 == int32(1) {
		if v11 != 0 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 4)))
			v19 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, v16, v18, v11)
			mBase = m.M
			if v19 != 0 {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129028, 0, 4)))
				v34 = F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_(m, l0, l1, int32(0), v33, l2)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v91 = v34
					m.G0 = v9 + int32(16)
					return v91
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18632616)
				v24 = F_insert_dynamic(m, l1, v9+int32(12))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					if v24 == int32(0) {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129028, 0, 4)))
						v34 = F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_(m, l0, l1, int32(0), v33, l2)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							v91 = v34
							m.G0 = v9 + int32(16)
							return v91
						}
					} else {
						v91 = int32(1)
						m.G0 = v9 + int32(16)
						return v91
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18632616)
			v24 = F_insert_dynamic(m, l1, v9+int32(12))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v24 == int32(0) {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129028, 0, 4)))
					v34 = F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_(m, l0, l1, int32(0), v33, l2)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v91 = v34
						m.G0 = v9 + int32(16)
						return v91
					}
				} else {
					v91 = int32(1)
					m.G0 = v9 + int32(16)
					return v91
				}
			}
		}
	} else {
		if v11 != 0 {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			if base.Ui32(int32(192)) < base.Ui32(v37) {
				v91 = int32(0)
				m.G0 = v9 + int32(16)
				return v91
			} else {
				if v37 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l2
					v72 = F_insert_dynamic(m, l1, v9+int32(12))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v91 = base.B2i32(v72 != int32(0))
						m.G0 = v9 + int32(16)
						return v91
					}
				} else {
					v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 8)))
					v46 = int64(32)
					v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
					v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v44), base.I32_wrap_i64(int64(base.Ui64(v44)>>(uint(v46)%64))), base.I32_wrap_i64(v49), base.I32_wrap_i64(int64(base.Ui64(v49)>>(uint(v46)%64))), int32(0))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						if v58 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l2
							v72 = F_insert_dynamic(m, l1, v9+int32(12))
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								v91 = base.B2i32(v72 != int32(0))
								m.G0 = v9 + int32(16)
								return v91
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18632616)
							v64 = F_insert_dynamic(m, l1, v9+int32(12))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v91 = base.B2i32(v64 != int32(0))
								m.G0 = v9 + int32(16)
								return v91
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18632616)
			v81 = F_insert_dynamic(m, l1, v9+int32(12))
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				return int32(0)
			} else {
				if v81 != 0 {
					v91 = int32(1)
					m.G0 = v9 + int32(16)
					return v91
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129028, 0, 4)))
					v87 = F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_(m, l0, l1, int32(0), v85, int32(16786520))
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int32(0)
					} else {
						v91 = v87
						m.G0 = v9 + int32(16)
						return v91
					}
				}
			}
		}
	}
}
func F__ZL12remove_constP4JOINP8st_orderP4ItembPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v149 int64
	_ = v149
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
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
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v202 int64
	_ = v202
	var v205 int64
	_ = v205
	var v213 int32
	_ = v213
	var v214 int64
	_ = v214
	var v215 int64
	_ = v215
	var v217 int64
	_ = v217
	var v221 int64
	_ = v221
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int64
	_ = v277
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int64
	_ = v327
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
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
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int64
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int64
	_ = v395
	var v396 int32
	_ = v396
	var v403 int32
	_ = v403
	var v417 int32
	_ = v417
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v454 int32
	_ = v454
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v506 int32
	_ = v506
	v9 = int64(0)
	v17 = m.G0
	v19 = v17 - int32(32)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 648, 1))))
	v24 = v22 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = l1
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v27 == v28 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v33 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	m.G0 = v19 + int32(32)
	return v506
L4:
	;
	v31 = int32(0)
	goto L6
L5:
	;
	v31 = l1
	goto L6
L6:
	;
	v506 = v31
	goto L3
L7:
	;
	if l1 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L8:
	;
	v140 = int32(0)
	v141 = v9
	goto L7
L9:
	;
	goto L10
L10:
	;
	v38 = v33 + v27*int32(824)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v39 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 440, 8)))
	v41 = v40
	goto L13
L12:
	;
	v41 = v9
	goto L13
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(v27) < base.Ui32(v42) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v49 = v38
	goto L17
L15:
	;
	v80 = v33
	v83 = v24
	v84 = v27
	goto L16
L16:
	;
	v90 = int32(0)
	v91 = base.B2i32(v39 != v90)
	v94 = v80 + v84*int32(824)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 36, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v103 = base.B2i32(v96 == v90) & base.B2i32(v83&int32(255) != v90)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v103)
	if v103 == v90 {
		v140 = v91
		v141 = v41
		goto L7
	} else {
		goto L20
	}
L17:
	;
	v62 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(541))), 0, 1))) = uint8(v62)
	v64 = int32(824)
	v65 = v49 + v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(v65) < base.Ui32(v66+v67*v64) {
		v49 = v65
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	v80 = v66
	v83 = v73
	v84 = v72
	goto L16
L19:
	;
	goto L18
L20:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 22, 1))))
	if v109&int32(128) == int32(0) {
		v140 = v91
		v141 = v41
		goto L7
	} else {
		goto L21
	}
L21:
	;
	v123 = F__Z19filesort_use_addonsP5TABLEjPjS1_S1_S1_(m, v107, int32(0), v19+int32(4), v19+int32(24), v19+int32(20), v19+int32(16))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v123)
	v140 = v91
	v141 = v41
	goto L7
L24:
	;
	if l3 != 0 {
		goto L101
	} else {
		goto L102
	}
L25:
	;
	v471 = v19 + int32(28)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v149 = v32 ^ int64(-1)
	v156 = l1
	goto L28
L28:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 300, 4)))
	m.T0[v169].(func(*base.Module, int32))(m, v167)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L22
	} else {
		goto L30
	}
L29:
	;
	v245 = l1
	v249 = v19 + int32(28)
	goto L44
L30:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 236, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32) int64)(m, v173)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L22
	} else {
		goto L31
	}
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 48, 8))) = v176
	if base.Ui64(int64(4611686018427387903)) < base.Ui64(v176) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if v240 != 0 {
		v156 = v240
		goto L28
	} else {
		goto L43
	}
L33:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 70, 1))))
	if v185&int32(8) != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	if v176 == int64(0) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v190 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v199 = v193
	v202 = v176
	v205 = v176
	goto L37
L37:
	;
	if base.I32_wrap_i64(v202&int64(1)) != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L32
L39:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 608, 8)))
	v215 = v214 | v205
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 48, 8))) = v215
	v217 = v215
	goto L41
L40:
	;
	v217 = v205
	goto L41
L41:
	;
	v221 = int64(base.Ui64(v202) >> (uint(int64(1)) % 64))
	if v221 != int64(0) {
		v199 = v199 + int32(4)
		v202 = v221
		v205 = v217
		goto L37
	} else {
		goto L42
	}
L42:
	;
	goto L38
L43:
	;
	goto L29
L44:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 236, 4)))
	v264 = m.T0[v263].(func(*base.Module, int32) int64)(m, v261)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L22
	} else {
		goto L46
	}
L45:
	;
	v471 = v454
	goto L24
L46:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	v268 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 70, 2))))
	if v268&int32(10) != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	if v465 != 0 {
		v245 = v465
		v249 = v454
		goto L44
	} else {
		goto L100
	}
L48:
	;
	v417 = v19 + int32(28)
	goto L94
L49:
	;
	v403 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v403)
	goto L48
L50:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if base.Ui32(v271) < base.Ui32(int32(2)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	if v264&v149 == int64(0) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if v274 != int32(1) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v277 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
	if v277 != int64(0) {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	goto L51
L55:
	;
	if v268&int32(16) == int32(0) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L57
L57:
	;
	if base.Ui64(int64(4611686018427387903)) < base.Ui64(v264) {
		goto L49
	} else {
		goto L69
	}
L58:
	;
	v454 = v249
	goto L47
L59:
	;
	goto L60
L60:
	;
	goto L61
L61:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 20, 4)))
	v290 = F_alloc_root(m, v288, int32(8))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v290 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L22
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4))) = int32(0)
	v454 = v249
	goto L47
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 4))) = v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4))) = int32(18586424)
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4))) = v290
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v309
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4))) = v311 + int32(1)
	v454 = v249
	goto L47
L69:
	;
	if l2 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	if v140 == int32(0) {
		goto L48
	} else {
		goto L74
	}
L71:
	;
	v319 = int32(0)
	v321 = F__Z25const_expression_in_whereP4ItemS0_P5FieldPS0_(m, l2, v267, v319, v319)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L22
	} else {
		goto L72
	}
L72:
	;
	if v321 == int32(0) {
		goto L70
	} else {
		goto L73
	}
L73:
	;
	v454 = v249
	goto L47
L74:
	;
	v327 = v264 & (v141 ^ v149)
	if v327 == int64(0) {
		goto L48
	} else {
		goto L75
	}
L75:
	;
	if v264&v141 != int64(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1867, 1))))
	if v339&int32(32) == int32(0) {
		goto L49
	} else {
		goto L80
	}
L77:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v334 = F__ZL18only_eq_ref_tablesP4JOINP8st_ordery(m, l0, v333, v327)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L22
	} else {
		goto L78
	}
L78:
	;
	if v334 == int32(0) {
		goto L76
	} else {
		goto L79
	}
L79:
	;
	v454 = v249
	goto L47
L80:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 396, 4)))
	v348 = m.T0[v347].(func(*base.Module, int32) int32)(m, v345)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L22
	} else {
		goto L81
	}
L81:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 112, 4)))
	v352 = m.T0[v351].(func(*base.Module, int32) int32)(m, v348)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L22
	} else {
		goto L82
	}
L82:
	;
	if v352 != 0 {
		goto L49
	} else {
		goto L83
	}
L83:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	if v354 == int32(0) {
		goto L49
	} else {
		goto L84
	}
L84:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+v358*int32(824))), 0, 4)))
	v363 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 440, 8)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = int32(18770124)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = int32(1)
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 664, 4)))
	v377 = m.T0[v376].(func(*base.Module, int32, int32, int32, int32) int32)(m, v366, v364, v19+int32(4), v354)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L22
	} else {
		goto L85
	}
L85:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 808, 4)))
	v381 = m.T0[v380].(func(*base.Module, int32) int32)(m, v377)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L22
	} else {
		goto L86
	}
L86:
	;
	if v381 == int32(0) {
		goto L49
	} else {
		goto L87
	}
L87:
	;
	v387 = F__ZN10Item_equal9get_firstEP13st_join_tableP4Item(m, v381, int32(1), int32(0))
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L22
	} else {
		goto L88
	}
L88:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 284, 4)))
	v391 = m.T0[v390].(func(*base.Module, int32) int32)(m, v387)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L22
	} else {
		goto L89
	}
L89:
	;
	if v391 != 0 {
		goto L48
	} else {
		goto L90
	}
L90:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 236, 4)))
	v395 = m.T0[v394].(func(*base.Module, int32) int64)(m, v387)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L22
	} else {
		goto L91
	}
L91:
	;
	if v395 == v363 {
		goto L48
	} else {
		goto L92
	}
L92:
	;
	goto L49
L93:
	;
	if l3 == int32(0) {
		v454 = v245
		goto L47
	} else {
		goto L99
	}
L94:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	if v428 == v245 {
		goto L93
	} else {
		goto L96
	}
L95:
	;
	v454 = v249
	goto L47
L96:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 4, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v434 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 6, 1))) = uint8(v434)
	v436 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 2))) = uint16(v436)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 88, 4)))
	v442 = m.T0[v441].(func(*base.Module, int32, int32, int32) int32)(m, v433, v431, v19+int32(4))
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L22
	} else {
		goto L97
	}
L97:
	;
	if v442 == int32(0) {
		v417 = v428
		goto L94
	} else {
		goto L98
	}
L98:
	;
	goto L95
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v245
	v454 = v245
	goto L47
L100:
	;
	goto L45
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4))) = int32(0)
	goto L103
L102:
	;
	goto L103
L103:
	;
	if v19+int32(28) == v471 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v487 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v487)
	goto L106
L105:
	;
	goto L106
L106:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v506 = v489
	goto L3
}
func F__ZL12servers_loadP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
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
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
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
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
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
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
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
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v275 int64
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v288 int64
	_ = v288
	var v290 int64
	_ = v290
	var v295 int32
	_ = v295
	var v296 int64
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v556 int32
	_ = v556
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v607 int32
	_ = v607
	var v623 int32
	_ = v623
	var v624 int64
	_ = v624
	var v628 int32
	_ = v628
	var v636 int32
	_ = v636
	var v644 int32
	_ = v644
	var v656 int32
	_ = v656
	var v662 int32
	_ = v662
	v3 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(96)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v3
	goto L2
L1:
	;
	goto L184
L2:
	;
	F_my_hash_reset(m, int32(27479272))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v644 = base.B2i32(v73 == int32(0))
	goto L1
L4:
	;
	v623 = int32(m.ExcTag)
	v624 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	goto L178
L5:
	;
	F_free_root(m, int32(27479336), int32(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v31 = int32(0)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v31, int32(27479336), int32(1024), v31, v31)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v40 = v38 + int32(312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4))) = v40
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v43 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 120, 4)))
	m.T0[v46].(func(*base.Module, int32, int32))(m, v43, int32(0))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v49 = int32(1)
	v50 = int32(0)
	v55 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v18, l0, l1, v50, v50, v49, v50, v50)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L4
	} else {
		goto L12
	}
L11:
	;
	goto L10
L12:
	;
	if v55 != 0 {
		v644 = v49
		goto L1
	} else {
		goto L13
	}
L13:
	;
	goto L14
L14:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v18)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v18)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L4
	} else {
		goto L177
	}
L16:
	;
	goto L15
L17:
	;
	if v73 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v77 = F_alloc_root(m, int32(27479336), int32(48))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v82 = F__Z9get_fieldP11st_mem_rootP5Field(m, int32(27479336), v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v82 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v85 = v82
	goto L23
L22:
	;
	v85 = int32(8953159)
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v85
	v87 = F_strlen(m, v85)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4))) = v87
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	v92 = F__Z9get_fieldP11st_mem_rootP5Field(m, int32(27479336), v91)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	if v92 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v95 = v92
	goto L27
L26:
	;
	v95 = int32(8953159)
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4))) = v95
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
	v100 = F__Z9get_fieldP11st_mem_rootP5Field(m, int32(27479336), v99)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L28
	}
L28:
	;
	if v100 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v103 = v100
	goto L31
L30:
	;
	v103 = int32(8953159)
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4))) = v103
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4)))
	v108 = F__Z9get_fieldP11st_mem_rootP5Field(m, int32(27479336), v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L4
	} else {
		goto L32
	}
L32:
	;
	if v108 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v111 = v108
	goto L35
L34:
	;
	v111 = int32(8953159)
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4))) = v111
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
	v116 = F__Z9get_fieldP11st_mem_rootP5Field(m, int32(27479336), v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	if v116 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v119 = v116
	goto L39
L38:
	;
	v119 = int32(8953159)
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 4))) = v119
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 20, 4)))
	v124 = F__Z9get_fieldP11st_mem_rootP5Field(m, int32(27479336), v123)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	if v124 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v127 = v124
	goto L43
L42:
	;
	v127 = int32(8953159)
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4))) = v127
	v133 = v127
	goto L45
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4))) = v189
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 24, 4)))
	v194 = F__Z9get_fieldP11st_mem_rootP5Field(m, int32(27479336), v193)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L4
	} else {
		goto L62
	}
L45:
	;
	v138 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	v142 = v133 + int32(1)
	v144 = v138 & int32(255)
	if v144 == int32(32) {
		v133 = v142
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v149 = int32(1)
	switch v144 - int32(43) {
	case 0:
		v155 = v149
		goto L50
	default:
		goto L52
	case 2:
		goto L51
	}
L47:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v138-int32(14)) {
		v133 = v142
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	v160 = int32(0)
	v162 = v158 - int32(48)
	if base.Ui32(v162) <= base.Ui32(int32(9)) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	v157 = v142
	v158 = v156
	v159 = v155
	goto L49
L51:
	;
	v155 = int32(0)
	goto L50
L52:
	;
	v157 = v142 - int32(1)
	v158 = v138
	v159 = v149
	goto L49
L53:
	;
	v167 = v157 + int32(1)
	v168 = v162
	v169 = v160
	goto L56
L54:
	;
	v184 = v160
	goto L55
L55:
	;
	if v159 != 0 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v172 = int32(10)
	v174 = v169*v172 - v168
	v175 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	v179 = v175 - int32(48)
	if base.Ui32(v179) < base.Ui32(v172) {
		v167 = v167 + int32(1)
		v168 = v179
		v169 = v174
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v184 = v174
	goto L55
L58:
	;
	goto L57
L59:
	;
	v189 = int32(0) - v184
	goto L61
L60:
	;
	v189 = v184
	goto L61
L61:
	;
	goto L44
L62:
	;
	if v194 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))))
	if v197 != 0 {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v200 = int32(8953159)
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 28, 4))) = v200
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 28, 4)))
	v205 = F__Z9get_fieldP11st_mem_rootP5Field(m, int32(27479336), v204)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L4
	} else {
		goto L69
	}
L66:
	;
	v198 = v194
	goto L68
L67:
	;
	v198 = int32(8953159)
	goto L68
L68:
	;
	v200 = v198
	goto L65
L69:
	;
	if v205 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v208 = v205
	goto L72
L71:
	;
	v208 = int32(8953159)
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4))) = v208
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 32, 4)))
	v213 = F__Z9get_fieldP11st_mem_rootP5Field(m, int32(27479336), v212)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L4
	} else {
		goto L73
	}
L73:
	;
	if v213 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v216 = v213
	goto L76
L75:
	;
	v216 = int32(8953159)
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 32, 4))) = v216
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 588, 4)))
	if base.Ui32(v219) <= base.Ui32(int32(9)) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v587 = F_my_hash_insert(m, int32(27479272), v77)
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L4
	} else {
		goto L175
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4))) = int32(0)
	goto L77
L79:
	;
	goto L80
L80:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 36, 4)))
	v227 = F__Z9get_fieldP11st_mem_rootP5Field(m, int32(27479336), v226)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L4
	} else {
		goto L81
	}
L81:
	;
	v229 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4))) = v229
	if v227 == v229 {
		goto L77
	} else {
		goto L82
	}
L82:
	;
	v233 = m.G0
	v235 = v233 + int32(-64)
	m.G0 = v235
	v237 = F_strlen(m, v227)
	mBase = m.M
	v248 = F_json_get_object_nkey(m, v227, v237+v227, int32(0), v233+int32(-4), v233+int32(-8), v233+int32(-12), v233+int32(-16))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L4
	} else {
		goto L84
	}
L83:
	;
	m.G0 = v235 - int32(-64)
	if v556 != 0 {
		goto L16
	} else {
		goto L174
	}
L84:
	;
	if v248 != int32(3) {
		v556 = v248
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v264 = v235
	v265 = int32(1)
	goto L86
L86:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 24, 4))) = v270
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 28, 4))) = v272 - v270
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 8, 8))) = v275
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 52, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 48, 4)))
	F_safe_lexcstrdup_root(m, v233+int32(-32), int32(27479336), v233+int32(-56))
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L4
	} else {
		goto L88
	}
L87:
	;
	v556 = v547
	goto L83
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 20, 4))) = v278
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4))) = v277
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 8))) = v288
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 32, 8)))
	F_safe_lexcstrdup_root(m, v233+int32(-32), int32(27479336), v235)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L4
	} else {
		goto L89
	}
L89:
	;
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 32, 8)))
	goto L90
L90:
	;
	v299 = F_alloc_root(m, int32(27479336), int32(24))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	if v299 != 0 {
		goto L95
	} else {
		goto L96
	}
L92:
	;
	m.ExcPending = 0
	m.G0 = v264
	F__ZSt9terminatev(m)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L4
	} else {
		goto L94
	}
L93:
	;
	goto L91
L94:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L95:
	;
	v307 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 20, 2))) = uint16(v307)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 8))) = v296
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 8))) = v290
	goto L97
L96:
	;
	goto L97
L97:
	;
	F__ZN19engine_option_value4linkEPPS_S1_(m, v299, v77+int32(44), v233+int32(-20))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L4
	} else {
		goto L98
	}
L98:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 4)))
	if v317 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	if base.Ui32(v317) <= base.Ui32(int32(4096)) {
		goto L103
	} else {
		goto L104
	}
L100:
	;
	v536 = v264
	goto L101
L101:
	;
	v537 = F_strlen(m, v227)
	mBase = m.M
	v547 = F_json_get_object_nkey(m, v227, v537+v227, v265, v233+int32(-4), v233+int32(-8), v233+int32(-12), v233+int32(-16))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L4
	} else {
		goto L172
	}
L102:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4)))
	v339 = F_json_unescape_json(m, v336, v333+v336, v334, v333+v334)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L4
	} else {
		goto L110
	}
L103:
	;
	v324 = v264 - (v317+int32(15))&int32(-16)
	m.G0 = v324
	v333 = v317
	v334 = v324
	v335 = v324
	goto L102
L104:
	;
	goto L105
L105:
	;
	v327 = F_my_malloc(m, v317, int32(65552))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L4
	} else {
		goto L106
	}
L106:
	;
	if v327 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v556 = int32(1)
	goto L83
L108:
	;
	goto L109
L109:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 4)))
	v333 = v332
	v334 = v327
	v335 = v264
	goto L102
L110:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 4)))
	if v339 < int32(0) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v344 = int32(1)
	if base.Ui32(v341) < base.Ui32(int32(4097)) {
		v556 = v344
		goto L83
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	if v339 < v341 {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	F_my_free(m, v334)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L4
	} else {
		goto L115
	}
L115:
	;
	v556 = v344
	goto L83
L116:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4)))
	if (v350^v334)&int32(3) != 0 {
		goto L124
	} else {
		goto L125
	}
L117:
	;
	v527 = v341
	goto L118
L118:
	;
	if base.Ui32(int32(4097)) <= base.Ui32(v527) {
		goto L168
	} else {
		goto L169
	}
L119:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 4)))
	v527 = v526
	goto L118
L120:
	;
	if v517 != 0 {
		goto L165
	} else {
		goto L166
	}
L121:
	;
	v517 = int32(0)
	v519 = v510
	goto L120
L122:
	;
	v491 = v483
	v492 = v484
	v493 = v485
	goto L159
L123:
	;
	if v473 == int32(0) {
		v510 = v474
		goto L121
	} else {
		goto L158
	}
L124:
	;
	v473 = v339
	v474 = v350
	v475 = v334
	goto L123
L125:
	;
	goto L126
L126:
	;
	v359 = int32(0)
	v360 = base.B2i32(v339 != v359)
	if v334&int32(3) == v359 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	if v437 == int32(0) {
		v510 = v435
		goto L121
	} else {
		goto L149
	}
L128:
	;
	v434 = v339
	v435 = v350
	v436 = v334
	v437 = v360
	goto L127
L129:
	;
	goto L130
L130:
	;
	if v339 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v434 = v339
	v435 = v350
	v436 = v334
	v437 = v360
	goto L127
L132:
	;
	goto L133
L133:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))) = uint8(v367)
	if v367 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v517 = v339
	v519 = v350
	goto L120
L135:
	;
	goto L136
L136:
	;
	v371 = int32(1)
	v372 = v350 + v371
	v374 = v339 - v371
	v375 = int32(0)
	v378 = v334 + v371
	if v378&int32(3) == v375 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v434 = v374
	v435 = v372
	v436 = v378
	v437 = base.B2i32(v374 != v375)
	goto L127
L138:
	;
	if v374 == int32(0) {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))) = uint8(v385)
	if v385 == int32(0) {
		v517 = v374
		v519 = v372
		goto L120
	} else {
		goto L140
	}
L140:
	;
	v389 = int32(2)
	v390 = v350 + v389
	v392 = v339 - v389
	v393 = int32(0)
	v396 = v334 + v389
	if v396&int32(3) == v393 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v434 = v392
	v435 = v390
	v436 = v396
	v437 = base.B2i32(v392 != v393)
	goto L127
L142:
	;
	if v392 == int32(0) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))) = uint8(v403)
	if v403 == int32(0) {
		v517 = v392
		v519 = v390
		goto L120
	} else {
		goto L144
	}
L144:
	;
	v407 = int32(3)
	v408 = v350 + v407
	v410 = v339 - v407
	v411 = int32(0)
	v414 = v334 + v407
	if v414&v407 == v411 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v434 = v410
	v435 = v408
	v436 = v414
	v437 = base.B2i32(v410 != v411)
	goto L127
L146:
	;
	if v410 == int32(0) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))) = uint8(v421)
	if v421 == int32(0) {
		v517 = v410
		v519 = v408
		goto L120
	} else {
		goto L148
	}
L148:
	;
	v425 = int32(4)
	v430 = v339 - v425
	v434 = v430
	v435 = v350 + v425
	v436 = v334 + v425
	v437 = base.B2i32(v430 != int32(0))
	goto L127
L149:
	;
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))))
	if v441 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v517 = v434
	v519 = v435
	goto L120
L151:
	;
	goto L152
L152:
	;
	if base.Ui32(v434) < base.Ui32(int32(4)) {
		v473 = v434
		v474 = v435
		v475 = v436
		goto L123
	} else {
		goto L153
	}
L153:
	;
	v448 = v434
	v449 = v435
	v450 = v436
	goto L154
L154:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	v458 = int32(-2139062144)
	if (int32(16843008)-v455|v455)&v458 != v458 {
		v483 = v448
		v484 = v449
		v485 = v450
		goto L122
	} else {
		goto L156
	}
L155:
	;
	v473 = v468
	v474 = v464
	v475 = v466
	goto L123
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4))) = v455
	v463 = int32(4)
	v464 = v449 + v463
	v466 = v450 + v463
	v468 = v448 - v463
	if base.Ui32(int32(3)) < base.Ui32(v468) {
		v448 = v468
		v449 = v464
		v450 = v466
		goto L154
	} else {
		goto L157
	}
L157:
	;
	goto L155
L158:
	;
	v483 = v473
	v484 = v474
	v485 = v475
	goto L122
L159:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 1))) = uint8(v497)
	if v497 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	v510 = v502
	goto L121
L161:
	;
	v517 = v491
	v519 = v492
	goto L120
L162:
	;
	goto L163
L163:
	;
	v501 = int32(1)
	v502 = v492 + v501
	v506 = v491 - v501
	if v506 != 0 {
		v491 = v506
		v492 = v502
		v493 = v493 + v501
		goto L159
	} else {
		goto L164
	}
L164:
	;
	goto L160
L165:
	;
	base.MemoryFill(m, v519, int32(0), v517)
	goto L167
L166:
	;
	goto L167
L167:
	;
	goto L119
L168:
	;
	F_my_free(m, v334)
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L4
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 4))) = v339
	v536 = v335
	goto L101
L171:
	;
	goto L170
L172:
	;
	if v547 == int32(3) {
		v264 = v536
		v265 = v265 + int32(1)
		goto L86
	} else {
		goto L173
	}
L173:
	;
	goto L87
L174:
	;
	goto L77
L175:
	;
	if v587 == int32(0) {
		goto L14
	} else {
		goto L176
	}
L176:
	;
	goto L16
L177:
	;
	goto L3
L178:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v18)
	mBase = m.M
	v628 = m.ExcPending
	if v628 != 0 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	{
		m.ExcTag = uint32(v623)
		m.ExcVals[0] = uint64(v624)
		m.ExcPending = 1
	}
	goto L182
L180:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	goto L179
L182:
	;
	return int32(0)
L183:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L184:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v18)
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	m.G0 = v18 + int32(96)
	return v644
L186:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v662 = m.ExcPending
	if v662 != 0 {
		goto L182
	} else {
		goto L188
	}
L187:
	;
	goto L185
L188:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int64
	_ = v186
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int64
	_ = v224
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v259 int32
	_ = v259
	v11 = m.G0
	v13 = v11 - int32(1152)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 4)))
	v19 = l1 + l2<<(uint(int32(2))%32)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1867, 1))))
	if v27&int32(8) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 216, 4))) = l3
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1120, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 200, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 208, 4))) = l1
	v41 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1148, 2))) = uint16(v41)
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 244, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1144, 4))) = v43
	v47, v47__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(228), v47, v47__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 212, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 204, 4))) = v33
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 320, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 220, 8))) = v52
	v56 = l4 + v36*int32(28)
	goto L5
L2:
	;
	v30 = int32(24)
	goto L4
L3:
	;
	v30 = int32(16)
	goto L4
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v20*int32(120)+v30)), 0, 4)))
	goto L1
L5:
	;
	goto L8
L7:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L77
	} else {
		goto L78
	}
L8:
	;
	goto L11
L10:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v242 != int32(1) {
		goto L8
	} else {
		goto L75
	}
L11:
	;
	goto L14
L12:
	;
	goto L10
L13:
	;
	v223 = int32(m.ExcTag)
	v224 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v227 == int32(1) {
		goto L64
	} else {
		goto L65
	}
L14:
	;
	v75 = F__Z22sel_arg_range_seq_nextPvP18st_key_multi_range(m, v13+int32(200), v13+int32(160))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v75 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L13
L17:
	;
	goto L15
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10364, 4))) = v93
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v198 != 0 {
		goto L56
	} else {
		goto L57
	}
L19:
	;
	v79 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v13 + int32(30)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 2))) = uint16(v79)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(549755813888)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v87
	v89 = m.G1
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(372))), 0, 4)))
	goto L22
L20:
	;
	goto L21
L21:
	;
	m.G0 = v13 + int32(1152)
	return
L22:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10364, 4))) = int32(0)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 184, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 4)))
	v98 = v96 | v97
	goto L23
L23:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 196, 1))))
	if v99&int32(128) != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v185 = int32(m.ExcTag)
	v186 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10364, 4))) = v93
	{
		m.ExcTag = uint32(v185)
		m.ExcVals[0] = uint64(v186)
		m.ExcPending = 1
	}
	goto L13
L26:
	;
	F__ZL19print_keyparts_nameP6StringPK16st_key_part_infojj(m, v13+int32(8), v56, v32, v98)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4)))
	if v118 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v110 = F__ZN6String6appendEPKcm(m, v13+int32(8), int32(8931046), int32(1))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4)))
	F__ZL15print_key_valueP6StringPK16st_key_part_infoPKhj(m, v13+int32(8), v56, v114, v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	goto L18
L32:
	;
	F__ZL19print_keyparts_nameP6StringPK16st_key_part_infojj(m, v13+int32(8), v56, v32, v98)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L25
	} else {
		goto L44
	}
L33:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
	F__ZL15print_key_valueP6StringPK16st_key_part_infoPKhj(m, v13+int32(8), v56, v123, v118)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L25
	} else {
		goto L34
	}
L34:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4)))
	if v126 == int32(3) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v133 = F__ZN6String6appendEPKcm(m, v13+int32(8), int32(8928256), int32(3))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L25
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	if base.Ui32(v126) <= base.Ui32(int32(1)) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L32
L39:
	;
	v141 = F__ZN6String6appendEPKcm(m, v13+int32(8), int32(8928160), int32(4))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L25
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v147 = F__ZN6String6appendEPKcm(m, v13+int32(8), int32(8928156), int32(3))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L25
	} else {
		goto L43
	}
L42:
	;
	goto L32
L43:
	;
	goto L32
L44:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 180, 4)))
	if v154 == int32(0) {
		goto L18
	} else {
		goto L45
	}
L45:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 188, 4)))
	switch v157 - int32(3) {
	case 0:
		goto L48
	case 1:
		goto L49
	default:
		goto L47
	}
L46:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 176, 4)))
	F__ZL15print_key_valueP6StringPK16st_key_part_infoPKhj(m, v13+int32(8), v56, v180, v154)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L25
	} else {
		goto L53
	}
L47:
	;
	v176 = F__ZN6String6appendEPKcm(m, v13+int32(8), int32(8928156), int32(3))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L25
	} else {
		goto L52
	}
L48:
	;
	v170 = F__ZN6String6appendEPKcm(m, v13+int32(8), int32(8928160), int32(4))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L25
	} else {
		goto L51
	}
L49:
	;
	v164 = F__ZN6String6appendEPKcm(m, v13+int32(8), int32(8928256), int32(3))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L25
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	goto L46
L52:
	;
	goto L46
L53:
	;
	goto L18
L54:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v211 == int32(0) {
		goto L10
	} else {
		goto L62
	}
L55:
	;
	v208 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v206)), 0, 1))) = uint8(v208)
	goto L54
L56:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	if base.Ui32(v197) < base.Ui32(v199) {
		v206 = v198
		goto L55
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v203 = F__ZN13Binary_string11realloc_rawEm(m, v13+int32(12), v197+int32(1))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L13
	} else {
		goto L60
	}
L59:
	;
	goto L58
L60:
	;
	if v203 != 0 {
		goto L54
	} else {
		goto L61
	}
L61:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v206 = v205
	goto L55
L62:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v214, v215, v216)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L13
	} else {
		goto L63
	}
L63:
	;
	goto L12
L64:
	;
	v230 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v230)
	goto L67
L65:
	;
	goto L66
L66:
	;
	goto L72
L67:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v232)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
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
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L7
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
L72:
	;
	{
		m.ExcTag = uint32(v223)
		m.ExcVals[0] = uint64(v224)
		m.ExcPending = 1
	}
	goto L74
L74:
	;
	goto L7
L75:
	;
	v245 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v245)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v247)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L7
	} else {
		goto L76
	}
L76:
	;
	goto L8
L77:
	;
	return
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
