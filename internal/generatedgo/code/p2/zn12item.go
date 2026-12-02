package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12Item_decimalD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(16267440)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v7 == int32(1) {
		v10 = m.G0
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		F_my_free(m, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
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
func F__ZN12Item_extract31check_valid_arguments_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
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
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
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
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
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
	var v156 int32
	_ = v156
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
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	v6 = int32(1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if base.Ui32(int32(19)) < base.Ui32(v7) {
		v180 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v180
L2:
	;
	v11 = int32(1) << (uint(v7) % 32)
	if v11&int32(975328) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v121 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L4:
	;
	if v11&int32(535) != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v66 == int32(0) {
		v180 = v6
		goto L1
	} else {
		goto L20
	}
L7:
	;
	if int32(1)<<(uint(v7)%32)&int32(72704) == int32(0) {
		v180 = v6
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v24 == int32(0) {
		v180 = v6
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v27 = int32(0)
	v30 = v27
	v33 = v27
	goto L10
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v30)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v180 = v61
	goto L1
L12:
	;
	v61 = int32(1)
	v63 = v33 + v61
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v63) < base.Ui32(v64) {
		v30 = v30 + int32(4)
		v33 = v63
		goto L10
	} else {
		goto L19
	}
L13:
	;
	return int32(0)
L14:
	;
	if v39 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v30)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 92, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v45)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v48)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	if v52 != int32(12) {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	return int32(0)
L19:
	;
	goto L11
L20:
	;
	v69 = int32(0)
	v72 = v69
	v75 = v69
	goto L21
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v72)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 112, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v78)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L13
	} else {
		goto L23
	}
L22:
	;
	v180 = v116
	goto L1
L23:
	;
	if v81 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v85 = int32(0)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v72)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 92, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v88)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L13
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v116 = int32(1)
	v118 = v75 + v116
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v118) < base.Ui32(v119) {
		v72 = v72 + int32(4)
		v75 = v118
		goto L21
	} else {
		goto L33
	}
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 28, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L13
	} else {
		goto L28
	}
L28:
	;
	if v95 == int32(11) {
		v180 = v85
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v72)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 92, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32) int32)(m, v101)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L13
	} else {
		goto L30
	}
L30:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 28, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32) int32)(m, v104)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L13
	} else {
		goto L31
	}
L31:
	;
	if v108 == int32(12) {
		v180 = v85
		goto L1
	} else {
		goto L32
	}
L32:
	;
	goto L26
L33:
	;
	goto L22
L34:
	;
	return int32(1)
L35:
	;
	goto L36
L36:
	;
	v126 = int32(0)
	v129 = v126
	v132 = v126
	goto L37
L37:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v129)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 112, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32) int32)(m, v135)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L13
	} else {
		goto L39
	}
L38:
	;
	v180 = v173
	goto L1
L39:
	;
	if v138 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v142 = int32(0)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v129)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 92, 4)))
	v148 = m.T0[v147].(func(*base.Module, int32) int32)(m, v145)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L13
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v173 = int32(1)
	v175 = v132 + v173
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v175) < base.Ui32(v176) {
		v129 = v129 + int32(4)
		v132 = v175
		goto L37
	} else {
		goto L49
	}
L43:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 28, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32) int32)(m, v148)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L13
	} else {
		goto L44
	}
L44:
	;
	if v152 == int32(10) {
		v180 = v142
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v129)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 92, 4)))
	v161 = m.T0[v160].(func(*base.Module, int32) int32)(m, v158)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L13
	} else {
		goto L46
	}
L46:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 28, 4)))
	v165 = m.T0[v164].(func(*base.Module, int32) int32)(m, v161)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L13
	} else {
		goto L47
	}
L47:
	;
	if v165 == int32(12) {
		v180 = v142
		goto L1
	} else {
		goto L48
	}
L48:
	;
	goto L42
L49:
	;
	goto L38
}
func F__ZN12Item_func_in35in_predicate_to_in_subs_transformerEP3THDPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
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
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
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
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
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
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v230 int32
	_ = v230
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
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
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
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
	var v286 int32
	_ = v286
	var v308 int32
	_ = v308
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
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v476 int64
	_ = v476
	var v486 int32
	_ = v486
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v524, v524__h uint64
	_, _ = v524, v524__h
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583, v583__h uint64
	_, _ = v583, v583__h
	var v584 int32
	_ = v584
	var v593 int32
	_ = v593
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v616 int64
	_ = v616
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v643 int64
	_ = v643
	var v645 int64
	_ = v645
	var v647 int64
	_ = v647
	var v650 int64
	_ = v650
	var v652 int64
	_ = v652
	var v654 int64
	_ = v654
	var v660 int64
	_ = v660
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v740 int64
	_ = v740
	var v750 int32
	_ = v750
	var v761 int32
	_ = v761
	var v767 int32
	_ = v767
	var v788, v788__h uint64
	_, _ = v788, v788__h
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v873 int32
	_ = v873
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v890 int32
	_ = v890
	var v895 int32
	_ = v895
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v934 int32
	_ = v934
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v976 int32
	_ = v976
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1037 int32
	_ = v1037
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1085 int32
	_ = v1085
	var v1093 int32
	_ = v1093
	var v1110 int32
	_ = v1110
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1203 int32
	_ = v1203
	var v1207 int32
	_ = v1207
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1216 int32
	_ = v1216
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1226 int32
	_ = v1226
	var v1228 int64
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1233 int32
	_ = v1233
	var v1240 int32
	_ = v1240
	var v1243 int32
	_ = v1243
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1257 int32
	_ = v1257
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1286 int32
	_ = v1286
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1315 int32
	_ = v1315
	var v1318 int32
	_ = v1318
	var v1320 int32
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1326 int32
	_ = v1326
	var v1333 int32
	_ = v1333
	var v1335 int32
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1344 int32
	_ = v1344
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1354 int32
	_ = v1354
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1367 int32
	_ = v1367
	var v1369 int32
	_ = v1369
	var v1371 int32
	_ = v1371
	var v1373 int32
	_ = v1373
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1389 int32
	_ = v1389
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1424 int32
	_ = v1424
	var v1426 int32
	_ = v1426
	var v1428 int32
	_ = v1428
	var v1454 int32
	_ = v1454
	var v1455 int64
	_ = v1455
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1464 int32
	_ = v1464
	var v1491 int32
	_ = v1491
	var v1495 int32
	_ = v1495
	var v1501 int32
	_ = v1501
	var v1552 int32
	_ = v1552
	var v1553 int64
	_ = v1553
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1585 int32
	_ = v1585
	var v1586 int64
	_ = v1586
	var v1591 int32
	_ = v1591
	var v1594 int32
	_ = v1594
	var v1596 int32
	_ = v1596
	var v1622 int32
	_ = v1622
	var v1625 int32
	_ = v1625
	var v1629 int32
	_ = v1629
	var v1635 int32
	_ = v1635
	var v1641 int32
	_ = v1641
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	v25 = m.G0
	v27 = v25 - int32(112)
	m.G0 = v27
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 1))))
	if v29 != int32(1) {
		v1648 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v27 + int32(112)
	return v1648
L2:
	;
	goto L4
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(16257352)
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	if v1622 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L4:
	;
	goto L7
L6:
	;
	v1585 = int32(m.ExcTag)
	v1586 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1591 = F__ZN18Json_writer_objectD2Ev(m, v27+int32(96))
	mBase = m.M
	v1594 = m.ExcPending
	if v1594 != 0 {
		goto L265
	} else {
		goto L266
	}
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v32 != 0 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v1552 = int32(m.ExcTag)
	v1553 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1558 = F__ZN18Json_writer_objectD2Ev(m, v27+int32(80))
	mBase = m.M
	v1559 = m.ExcPending
	if v1559 != 0 {
		goto L6
	} else {
		goto L264
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v27 + int32(68)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4161, 1))))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2320, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 684, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32) int32)(m, v113)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L9
	} else {
		goto L41
	}
L11:
	;
	v75 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 1))) = uint8(v75)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(16257352)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4))) = v79
	if v79 == v75 {
		v101 = v62
		goto L10
	} else {
		goto L27
	}
L12:
	;
	v69 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 1))) = uint8(v69)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(16257352)
	v101 = v68
	goto L10
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
	if v63 == int32(0) {
		goto L11
	} else {
		goto L26
	}
L14:
	;
	if v56 == int32(0) {
		v68 = v57
		goto L12
	} else {
		goto L25
	}
L15:
	;
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 108, 1))) = uint8(v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4))) = int32(16257352)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v47
	if v47 == v43 {
		v61 = v32
		v62 = int32(0)
		goto L13
	} else {
		goto L20
	}
L16:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4)))
	if v33 == int32(0) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 108, 1))) = uint8(v36)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4))) = int32(16257352)
	v56 = v32
	v57 = v36
	goto L14
L19:
	;
	goto L18
L20:
	;
	goto L21
L21:
	;
	F__ZN11Json_writer12start_objectEv(m, v47)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	v56 = v54
	v57 = v47
	goto L14
L23:
	;
	goto L9
L24:
	;
	goto L22
L25:
	;
	v61 = v56
	v62 = v57
	goto L13
L26:
	;
	v68 = v62
	goto L12
L27:
	;
	goto L28
L28:
	;
	v85 = F__ZN11Json_writer10add_memberEPKc(m, v79, int32(8559940))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L32
L30:
	;
	goto L6
L31:
	;
	goto L29
L32:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	F__ZN11Json_writer12start_objectEv(m, v87)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	if v90 == int32(0) {
		v101 = v62
		goto L10
	} else {
		goto L36
	}
L34:
	;
	goto L6
L35:
	;
	goto L33
L36:
	;
	v94 = F__ZN11Json_writer10add_memberEPKc(m, v90, int32(8572343))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L9
	} else {
		goto L37
	}
L37:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4)))
	F__ZN11Json_writer7add_strEP4Item(m, v96, l0)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L9
	} else {
		goto L38
	}
L38:
	;
	v101 = v62
	goto L10
L39:
	;
	v230 = int32(1)
	goto L58
L40:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	if v206 == int32(0) {
		v1596 = l0
		goto L3
	} else {
		goto L55
	}
L41:
	;
	if v116 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v120 = int32(0)
	v124 = v120
	v126 = v120
	goto L43
L43:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 688, 4)))
	v150 = m.T0[v149].(func(*base.Module, int32, int32) int32)(m, v147, v126)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L9
	} else {
		goto L45
	}
L44:
	;
	if v153 == int32(0) {
		goto L40
	} else {
		goto L47
	}
L45:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
	v153 = v152 + v124
	v155 = v126 + int32(1)
	if v155 != v116 {
		v124 = v153
		v126 = v155
		goto L43
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	v160 = int32(2300)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v166 = base.I32_div_u_s(v162-int32(21), int32(3))
	v168 = v166 - int32(125)
	if base.Ui32(v160) <= base.Ui32(v168) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if base.Ui32(v171) < base.Ui32(v153) {
		goto L40
	} else {
		goto L52
	}
L49:
	;
	v171 = v160
	goto L51
L50:
	;
	v171 = v168
	goto L51
L51:
	;
	goto L48
L52:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 684, 4)))
	v177 = m.T0[v176].(func(*base.Module, int32) int32)(m, v174)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L9
	} else {
		goto L53
	}
L53:
	;
	if base.Ui32(int32(32)) < base.Ui32(v177) {
		goto L40
	} else {
		goto L54
	}
L54:
	;
	goto L39
L55:
	;
	v213 = F__ZN18Json_writer_object3addEPKcb(m, v27+int32(80), int32(8632381), int32(0))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L9
	} else {
		goto L56
	}
L56:
	;
	v217 = F__ZN18Json_writer_object3addEPKcS1_(m, v213, int32(8546030), int32(8599011))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L9
	} else {
		goto L57
	}
L57:
	;
	v1596 = l0
	goto L3
L58:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v230) < base.Ui32(v243) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v230 = v230 + int32(1)
	goto L58
L61:
	;
	v246 = v230 << (uint(int32(2)) % 32)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v247)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 284, 4)))
	v252 = m.T0[v251].(func(*base.Module, int32) int32)(m, v249)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L9
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v379 != 0 {
		goto L93
	} else {
		goto L94
	}
L64:
	;
	if v252 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	if v256 == int32(0) {
		v1596 = l0
		goto L3
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v269)), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 684, 4)))
	v275 = m.T0[v274].(func(*base.Module, int32) int32)(m, v272)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L9
	} else {
		goto L72
	}
L68:
	;
	v263 = F__ZN18Json_writer_object3addEPKcb(m, v27+int32(80), int32(8632381), int32(0))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L9
	} else {
		goto L69
	}
L69:
	;
	v267 = F__ZN18Json_writer_object3addEPKcS1_(m, v263, int32(8546030), int32(8437268))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L9
	} else {
		goto L70
	}
L70:
	;
	v1596 = l0
	goto L3
L71:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	if v366 == int32(0) {
		v1596 = l0
		goto L3
	} else {
		goto L88
	}
L72:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 696, 4)))
	v279 = m.T0[v278].(func(*base.Module, int32, int32) int32)(m, v270, v275)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L9
	} else {
		goto L73
	}
L73:
	;
	if v279 != 0 {
		goto L71
	} else {
		goto L74
	}
L74:
	;
	if v275 == int32(0) {
		goto L60
	} else {
		goto L75
	}
L75:
	;
	v286 = int32(0)
	goto L76
L76:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 688, 4)))
	v310 = m.T0[v309].(func(*base.Module, int32, int32) int32)(m, v272, v286)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L9
	} else {
		goto L78
	}
L77:
	;
	goto L60
L78:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 688, 4)))
	v314 = m.T0[v313].(func(*base.Module, int32, int32) int32)(m, v270, v286)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L9
	} else {
		goto L79
	}
L79:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 684, 4)))
	v318 = m.T0[v317].(func(*base.Module, int32) int32)(m, v310)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L9
	} else {
		goto L80
	}
L80:
	;
	if v318 != int32(1) {
		goto L71
	} else {
		goto L81
	}
L81:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 684, 4)))
	v324 = m.T0[v323].(func(*base.Module, int32) int32)(m, v314)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L9
	} else {
		goto L82
	}
L82:
	;
	if v324 != int32(1) {
		goto L71
	} else {
		goto L83
	}
L83:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 92, 4)))
	v330 = m.T0[v329].(func(*base.Module, int32) int32)(m, v310)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L9
	} else {
		goto L84
	}
L84:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 496, 4)))
	v335 = m.T0[v334].(func(*base.Module, int32, int32, int32, int32) int32)(m, v330, v310, v314, int32(1))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L9
	} else {
		goto L85
	}
L85:
	;
	if v335 == int32(0) {
		goto L71
	} else {
		goto L86
	}
L86:
	;
	v340 = v286 + int32(1)
	if v275 != v340 {
		v286 = v340
		goto L76
	} else {
		goto L87
	}
L87:
	;
	goto L77
L88:
	;
	v373 = F__ZN18Json_writer_object3addEPKcb(m, v27+int32(80), int32(8632381), int32(0))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L9
	} else {
		goto L89
	}
L89:
	;
	v377 = F__ZN18Json_writer_object3addEPKcS1_(m, v373, int32(8546030), int32(8593177))
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L9
	} else {
		goto L90
	}
L90:
	;
	v1596 = l0
	goto L3
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = int32(16780264)
	goto L102
L92:
	;
	v390 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 1))) = uint8(v390)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4))) = int32(16762568)
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4))) = v394
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4))) = v394
	if v394 == v390 {
		v406 = v390
		goto L91
	} else {
		goto L97
	}
L93:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 36, 4)))
	if v380 == int32(0) {
		goto L92
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v383 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 1))) = uint8(v383)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4))) = int32(16762568)
	v406 = v383
	goto L91
L96:
	;
	goto L95
L97:
	;
	v401 = F__ZN11Json_writer10add_memberEPKc(m, v394, int32(8560239))
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L9
	} else {
		goto L98
	}
L98:
	;
	F__ZN11Json_writer11start_arrayEv(m, v394)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L9
	} else {
		goto L99
	}
L99:
	;
	v406 = v394
	goto L91
L100:
	;
	if v406 == int32(0) {
		v1596 = v1491
		goto L3
	} else {
		goto L258
	}
L101:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4161, 1))) = uint8(v110)
	v1464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1464)), 2320, 4))) = v111
	v1491 = int32(0)
	goto L100
L102:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v410 == int32(5) {
		v438 = int32(0)
		goto L105
	} else {
		goto L106
	}
L103:
	;
	goto L101
L104:
	;
	v1454 = int32(m.ExcTag)
	v1455 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	v1460 = F__ZN17Json_writer_arrayD2Ev(m, v27+int32(52))
	mBase = m.M
	v1461 = m.ExcPending
	if v1461 != 0 {
		goto L9
	} else {
		goto L257
	}
L105:
	;
	v439 = F__Z16mysql_new_selectP3LEXbP13st_select_lex(m, v109)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L104
	} else {
		goto L111
	}
L106:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 12, 4)))
	if v415 == int32(3) {
		v438 = int32(0)
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 4)))
	if v419 == v420 {
		v438 = int32(0)
		goto L105
	} else {
		goto L108
	}
L108:
	;
	v423 = v27 + int32(32)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 8, 4))) = v424
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 4, 4))) = v426
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 12, 4))) = v428
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v430
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v432
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v434
	goto L109
L109:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v438 = v436
	goto L105
L110:
	;
	if v438 == int32(0) {
		goto L101
	} else {
		goto L255
	}
L111:
	;
	if v439 != 0 {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2320, 4)))
	v442 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 264, 4))) = v442
	v445 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 244, 4))) = v445
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 252, 4))) = v442
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 332, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 256, 4))) = v445
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 248, 4))) = v441 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 340, 4))) = v441 + int32(336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 260, 4))) = v441 + int32(256)
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 356, 4)))
	if v462 == v442 {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2384, 8))) = int64(0)
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 560, 4))) = int32(2)
	goto L117
L114:
	;
	v470 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 592, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 508, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 108, 4))) = v470
	v476 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 88, 8))) = v476
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 168, 4))) = v470
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 580, 8))) = v476
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 216, 4))) = v470
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 32, 8))) = v476
	v486 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 208, 4))) = v486
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 436, 8))) = v476
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 432, 2))) = uint16(v470)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 396, 8))) = v476
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 136, 4))) = v470
	v497 = v441 + int32(208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 212, 4))) = v497
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 404, 4))) = v441 + int32(400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 204, 4))) = v497
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 496, 4))) = v503 & int32(-16259085)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 612, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 196, 8))) = v476
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 180, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 172, 4))) = v486
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 176, 4))) = v441 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 556, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 164, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 144, 4))) = v470
	v524, v524__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v441, int32(656), v524, v524__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 676, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 476, 4))) = v486
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 480, 4))) = v441 + int32(476)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 484, 8))) = v476
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 152, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 276, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 604, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 544, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 272, 4))) = v441 + int32(268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 268, 4))) = v486
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 629, 1))) = uint8(v470)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 548, 1))) = uint8(v470)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 472, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 492, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 640, 8))) = v476
	goto L113
L115:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 8, 4)))
	if v465 == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 8, 4))) = int32(0)
	goto L114
L117:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v566 = F_alloc_root(m, v564, int32(176))
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	if v566 == int32(0) {
		goto L110
	} else {
		goto L122
	}
L119:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L104
	} else {
		goto L121
	}
L120:
	;
	goto L118
L121:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L122:
	;
	v578 = int32(16784344)
	v580 = int32(16784360)
	v582 = int32(0)
	v583, v583__h = 0x0, 0x0
	v584 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 12, 4))) = v584
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 10, 1))) = uint8(v582)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 8, 2))) = uint16(v582)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 4, 4))) = v582
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 28, 4))) = v584
	base.Simd_p_v128_store(m, v566, int32(32), v583, v583__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 48, 2))) = uint16(v582)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 68, 8))) = int64(-72057594037927932)
	v607 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 76, 1))) = uint8(v607)
	if v593&int32(4096) != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 2320, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 560, 4)))
	if v693 == int32(12) {
		goto L133
	} else {
		goto L134
	}
L124:
	;
	v613 = int32(223)
	goto L126
L125:
	;
	v613 = int32(255)
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 20, 4))) = v613
	v616 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 60, 8))) = v616
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 52, 8))) = v616
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 24, 4))) = v619
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v566
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 2320, 4)))
	if v623 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v635 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 80, 4))) = v635
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 4))) = int32(16259232)
	v639 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 68, 2))))
	v641 = v639 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 68, 2))) = uint16(v641)
	v643 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 84, 8))) = v643
	v645 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 92, 8))) = v645
	v647 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784360, 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 108, 4))) = v561 + int32(44)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 100, 8))) = v647
	v650 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 112, 8))) = v650
	v652 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 120, 8))) = v652
	v654 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784360, 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 136, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 128, 8))) = v654
	v660 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784360, 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 172, 4))) = v635
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 148, 4))) = int32(16264684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 4))) = int32(16263796)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 52, 8))) = v660
	base.Simd_p_v128_store(m, v566, int32(152), v583, v583__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 168, 1))) = uint8(v635)
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 16, 4))) = int32(2)
	if v673 == v635 {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 560, 4)))
	v627 = int32(1)
	if base.Ui32(v627) < base.Ui32(v626-v627) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 512, 4))) = v631 + int32(1)
	goto L127
L130:
	;
	v685 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 70, 2))))
	v687 = v685 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 70, 2))) = uint16(v687)
	goto L123
L131:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 560, 4)))
	if v678 == int32(1) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 528, 4))) = v681 + int32(1)
	goto L130
L133:
	;
	v696 = v689 + int32(1608)
	goto L135
L134:
	;
	v696 = v692
	goto L135
L135:
	;
	v697 = F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m, v696, l1, v566)
	mBase = m.M
	v698 = m.ExcPending
	if v698 != 0 {
		goto L104
	} else {
		goto L136
	}
L136:
	;
	if v697 != 0 {
		goto L110
	} else {
		goto L137
	}
L137:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 592, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 592, 4))) = v699 + int32(1)
	v703 = F__Z16mysql_new_selectP3LEXbP13st_select_lex(m, v109)
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L104
	} else {
		goto L138
	}
L138:
	;
	if v703 != 0 {
		goto L110
	} else {
		goto L139
	}
L139:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2320, 4)))
	v706 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 264, 4))) = v706
	v709 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 244, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 252, 4))) = v706
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 332, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 256, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 248, 4))) = v705 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 340, 4))) = v705 + int32(336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 260, 4))) = v705 + int32(256)
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 356, 4)))
	if v726 == v706 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2384, 8))) = int64(0)
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2320, 4)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 8, 4)))
	v827 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 41, 1))))
	v828 = int32(1)
	v829 = v827 | v828
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 41, 1))) = uint8(v829)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 24, 4))) = int32(5)
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 41, 1))))
	v835 = v833 | v828
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 41, 1))) = uint8(v835)
	v838 = v27 + int32(68)
	v839 = m.G0
	v841 = v839 - int32(32)
	m.G0 = v841
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 4, 4)))
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 4)))
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 112, 4)))
	v847 = m.T0[v846].(func(*base.Module, int32) int32)(m, v844)
	mBase = m.M
	v848 = m.ExcPending
	if v848 != 0 {
		goto L104
	} else {
		goto L144
	}
L141:
	;
	v734 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 592, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 508, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 108, 4))) = v734
	v740 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 88, 8))) = v740
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 168, 4))) = v734
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 580, 8))) = v740
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 216, 4))) = v734
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 32, 8))) = v740
	v750 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 208, 4))) = v750
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 436, 8))) = v740
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 432, 2))) = uint16(v734)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 396, 8))) = v740
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 136, 4))) = v734
	v761 = v705 + int32(208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 212, 4))) = v761
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 404, 4))) = v705 + int32(400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 204, 4))) = v761
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 496, 4))) = v767 & int32(-16259085)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 612, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 196, 8))) = v740
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 180, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 172, 4))) = v750
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 176, 4))) = v705 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 556, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 164, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 144, 4))) = v734
	v788, v788__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v705, int32(656), v788, v788__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 676, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 476, 4))) = v750
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 480, 4))) = v705 + int32(476)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 484, 8))) = v740
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 152, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 276, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 604, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 544, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 272, 4))) = v705 + int32(268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 268, 4))) = v750
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 629, 1))) = uint8(v734)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 548, 1))) = uint8(v734)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 472, 4))) = v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 492, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 640, 8))) = v740
	goto L140
L142:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 8, 4)))
	if v729 == int32(0) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 8, 4))) = int32(0)
	goto L141
L144:
	;
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v849) {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	m.G0 = v841 + int32(32)
	if v1203 != 0 {
		goto L110
	} else {
		goto L203
	}
L146:
	;
	v873 = int32(1)
	goto L149
L147:
	;
	goto L148
L148:
	;
	v1203 = int32(0)
	goto L145
L149:
	;
	goto L151
L150:
	;
	goto L148
L151:
	;
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v883 = F_alloc_root(m, v881, int32(12))
	mBase = m.M
	v884 = m.ExcPending
	if v884 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	if v883 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L153:
	;
	m.ExcPending = 0
	m.G0 = v841
	F__ZSt9terminatev(m)
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L104
	} else {
		goto L155
	}
L154:
	;
	goto L152
L155:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 4, 4))) = v883
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 0, 4))) = int32(18584248)
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1141)), 0, 4))) = v1078
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 4, 4)))
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 4, 4))) = v1144
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 8, 4)))
	v1147 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 8, 4))) = v1146 + v1147
	v1151 = v873 + v1147
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v1151) < base.Ui32(v1152) {
		v873 = v1151
		goto L149
	} else {
		goto L202
	}
L157:
	;
	v1203 = int32(1)
	goto L145
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 0, 4))) = int32(18584248)
	v895 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 8, 4))) = v895
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 4, 4))) = v883
	v899 = v883 + int32(4)
	if base.B2i32(v847 != int32(17)) == v895 {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 4))) = int32(0)
	goto L157
L160:
	;
	goto L196
L161:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902+v873<<(uint(int32(2))%32))), 0, 4)))
	if v906 == int32(0) {
		goto L157
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	if v873 == int32(1) {
		goto L184
	} else {
		goto L185
	}
L164:
	;
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 684, 4)))
	v911 = m.T0[v910].(func(*base.Module, int32) int32)(m, v906)
	mBase = m.M
	v912 = m.ExcPending
	if v912 != 0 {
		goto L104
	} else {
		goto L165
	}
L165:
	;
	if v911 == int32(0) {
		goto L160
	} else {
		goto L166
	}
L166:
	;
	v934 = int32(0)
	goto L167
L167:
	;
	if v873 == int32(1) {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	goto L160
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 4))) = v934 + int32(1)
	v949 = F_snprintf(m, v841+int32(24), int32(8), int32(8589209), v841)
	mBase = m.M
	v950 = m.ExcPending
	if v950 != 0 {
		goto L104
	} else {
		goto L172
	}
L170:
	;
	goto L171
L171:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 688, 4)))
	v965 = m.T0[v964].(func(*base.Module, int32, int32) int32)(m, v906, v934)
	mBase = m.M
	v966 = m.ExcPending
	if v966 != 0 {
		goto L104
	} else {
		goto L175
	}
L172:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 688, 4)))
	v953 = m.T0[v952].(func(*base.Module, int32, int32) int32)(m, v906, v934)
	mBase = m.M
	v954 = m.ExcPending
	if v954 != 0 {
		goto L104
	} else {
		goto L173
	}
L173:
	;
	v956 = v841 + int32(24)
	v959 = F_strlen(m, v956)
	mBase = m.M
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v953, l1, v956, v959, v960)
	mBase = m.M
	v962 = m.ExcPending
	if v962 != 0 {
		goto L104
	} else {
		goto L174
	}
L174:
	;
	goto L171
L175:
	;
	goto L176
L176:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v969 = F_alloc_root(m, v967, int32(8))
	mBase = m.M
	v970 = m.ExcPending
	if v970 != 0 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	if v969 == int32(0) {
		v1093 = v899
		goto L159
	} else {
		goto L181
	}
L178:
	;
	m.ExcPending = 0
	m.G0 = v841
	F__ZSt9terminatev(m)
	mBase = m.M
	v976 = m.ExcPending
	if v976 != 0 {
		goto L104
	} else {
		goto L180
	}
L179:
	;
	goto L177
L180:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 4, 4))) = v965
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 4))) = int32(18584248)
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 0, 4))) = v969
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 4, 4)))
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 4, 4))) = v985
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 8, 4)))
	v988 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 8, 4))) = v987 + v988
	v992 = v934 + v988
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 684, 4)))
	v995 = m.T0[v994].(func(*base.Module, int32) int32)(m, v906)
	mBase = m.M
	v996 = m.ExcPending
	if v996 != 0 {
		goto L104
	} else {
		goto L182
	}
L182:
	;
	if base.Ui32(v992) < base.Ui32(v995) {
		v934 = v992
		goto L167
	} else {
		goto L183
	}
L183:
	;
	goto L168
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 16, 4))) = int32(1)
	v1008 = F_snprintf(m, v841+int32(24), int32(8), int32(8589209), v841+int32(16))
	mBase = m.M
	v1009 = m.ExcPending
	if v1009 != 0 {
		goto L104
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020+v873<<(uint(int32(2))%32))), 0, 4)))
	goto L189
L187:
	;
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 4, 4)))
	v1013 = v841 + int32(24)
	v1016 = F_strlen(m, v1013)
	mBase = m.M
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v1011, l1, v1013, v1016, v1017)
	mBase = m.M
	v1019 = m.ExcPending
	if v1019 != 0 {
		goto L104
	} else {
		goto L188
	}
L188:
	;
	goto L186
L189:
	;
	v1025 = m.G1
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025+int32(372))), 0, 4)))
	goto L192
L190:
	;
	if v1030 == int32(0) {
		v1093 = v899
		goto L159
	} else {
		goto L195
	}
L191:
	;
	m.ExcPending = 0
	m.G0 = v841
	F__ZSt9terminatev(m)
	mBase = m.M
	v1037 = m.ExcPending
	if v1037 != 0 {
		goto L104
	} else {
		goto L194
	}
L192:
	;
	v1030 = F_thd_alloc(m, v1028, int32(8))
	mBase = m.M
	v1031 = m.ExcPending
	if v1031 != 0 {
		goto L191
	} else {
		goto L193
	}
L193:
	;
	goto L190
L194:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 4, 4))) = v1024
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 4))) = int32(18584248)
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 0, 4))) = v1030
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 4, 4)))
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 4, 4))) = v1046
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 8, 4))) = v1048 + int32(1)
	goto L160
L196:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1078 = F_alloc_root(m, v1076, int32(8))
	mBase = m.M
	v1079 = m.ExcPending
	if v1079 != 0 {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	if v1078 != 0 {
		goto L156
	} else {
		goto L201
	}
L198:
	;
	m.ExcPending = 0
	m.G0 = v841
	F__ZSt9terminatev(m)
	mBase = m.M
	v1085 = m.ExcPending
	if v1085 != 0 {
		goto L104
	} else {
		goto L200
	}
L199:
	;
	goto L197
L200:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L201:
	;
	v1093 = v27 + int32(72)
	goto L159
L202:
	;
	goto L150
L203:
	;
	goto L204
L204:
	;
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1209 = F_alloc_root(m, v1207, int32(48))
	mBase = m.M
	v1210 = m.ExcPending
	if v1210 != 0 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	if v1209 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L206:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1216 = m.ExcPending
	if v1216 != 0 {
		goto L104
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 152, 4))) = int32(0)
	goto L110
L210:
	;
	goto L211
L211:
	;
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4))) = v1221
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
	if v1221 != 0 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v1226 = v1223
	goto L214
L213:
	;
	v1226 = v27 + int32(20)
	goto L214
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = v1226
	v1228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 32, 8)))
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 4, 4))) = v1229
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 40, 8))) = v1228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 12, 4))) = v1221
	v1233 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 16, 4))) = v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 20, 4))) = v825
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 32, 4))) = v1233
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 24, 8))) = int64(0)
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
	if v1221 != 0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v1243 = v1240
	goto L217
L216:
	;
	v1243 = v1209 + int32(4)
	goto L217
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 8, 4))) = v1243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 152, 4))) = v1209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2320, 4))) = v561
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v1229
	goto L218
L218:
	;
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1250 = F_alloc_root(m, v1248, int32(20))
	mBase = m.M
	v1251 = m.ExcPending
	if v1251 != 0 {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	if v1250 == int32(0) {
		goto L110
	} else {
		goto L223
	}
L220:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1257 = m.ExcPending
	if v1257 != 0 {
		goto L104
	} else {
		goto L222
	}
L221:
	;
	goto L219
L222:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1250)), 12, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1250)), 8, 4))) = int32(18559816)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1250)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1250)), 0, 4))) = int32(27471368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1250)), 16, 4))) = v826
	v1270 = v27 + int32(12)
	v1271 = m.G0
	v1273 = v1271 - int32(16)
	m.G0 = v1273
	if v111 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 544, 4)))
	v1277 = v1275
	goto L226
L225:
	;
	v1277 = int32(0)
	goto L226
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 0, 4))) = v1277
	v1283 = F_my_snprintf(m, v1273+int32(10), int32(6), int32(8428867), v1273)
	mBase = m.M
	v1284 = m.ExcPending
	if v1284 != 0 {
		goto L104
	} else {
		goto L227
	}
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1270)), 4, 4))) = v1283
	v1286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1289 = F_strmake_root(m, v1286, v1273+int32(10), v1283)
	mBase = m.M
	v1290 = m.ExcPending
	if v1290 != 0 {
		goto L104
	} else {
		goto L228
	}
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1270)), 0, 4))) = v1289
	m.G0 = v1273 + int32(16)
	if v1289 == int32(0) {
		goto L110
	} else {
		goto L229
	}
L229:
	;
	v1299 = int32(0)
	v1300 = int32(3)
	v1304 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v561, l1, v1250, v27+int32(12), v1299, v1300, v1300, v1299, v1299)
	mBase = m.M
	v1305 = m.ExcPending
	if v1305 != 0 {
		goto L104
	} else {
		goto L230
	}
L230:
	;
	if v1304 == int32(0) {
		goto L110
	} else {
		goto L231
	}
L231:
	;
	F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST(m, v561, v1304)
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L104
	} else {
		goto L232
	}
L232:
	;
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 12, 4)))
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1310)), 528, 4)))
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 52, 4))) = v1312
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 48, 4))) = v1312
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 528, 4))) = v1311 + v1315
	v1318 = int32(42)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 481, 1))) = uint8(v1318)
	v1320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4161, 1))))
	v1322 = v1320 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4161, 1))) = uint8(v1322)
	v1324 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 104, 4))) = v1324
	v1326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 496, 4))) = v1326 & int32(-33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 1416, 4))) = v1324
	goto L235
L233:
	;
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 560, 4))) = v1333
	goto L237
L235:
	;
	goto L236
L236:
	;
	goto L233
L237:
	;
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1337 = F_alloc_root(m, v1335, int32(320))
	mBase = m.M
	v1338 = m.ExcPending
	if v1338 != 0 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	if v1337 == int32(0) {
		goto L110
	} else {
		goto L242
	}
L239:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1344 = m.ExcPending
	if v1344 != 0 {
		goto L104
	} else {
		goto L241
	}
L240:
	;
	goto L238
L241:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L242:
	;
	v1347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1347)), 0, 4)))
	v1349 = F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex(m, v1337, l1, v1348, v561)
	mBase = m.M
	v1350 = m.ExcPending
	if v1350 != 0 {
		goto L104
	} else {
		goto L243
	}
L243:
	;
	v1351 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1349)), 316, 1))) = uint8(v1351)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v1349
	v1354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v1354 == v1351 {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	if v438 != 0 {
		goto L249
	} else {
		goto L250
	}
L245:
	;
	v1357 = F__Z17negate_expressionP3THDP4Item(m, l1, v1349)
	mBase = m.M
	v1358 = m.ExcPending
	if v1358 != 0 {
		goto L104
	} else {
		goto L248
	}
L246:
	;
	goto L247
L247:
	;
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1349)), 224, 4))) = v1360
	v1362 = v1349
	goto L244
L248:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v1357
	v1362 = v1357
	goto L244
L249:
	;
	v1364 = v27 + int32(32)
	v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 8, 4))) = v1365
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 4, 4))) = v1367
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 12, 4))) = v1369
	v1371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v1371
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v1373
	v1375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v1375
	goto L252
L250:
	;
	goto L251
L251:
	;
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 2320, 4))) = v111
	v1381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 0, 4)))
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 44, 4)))
	v1383 = m.T0[v1382].(func(*base.Module, int32, int32, int32) int32)(m, v1362, l1, v27+int32(8))
	mBase = m.M
	v1384 = m.ExcPending
	if v1384 != 0 {
		goto L104
	} else {
		goto L253
	}
L252:
	;
	goto L251
L253:
	;
	if v1383 != 0 {
		goto L110
	} else {
		goto L254
	}
L254:
	;
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 544, 4))) = v1385 + int32(1)
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v1491 = v1389
	goto L100
L255:
	;
	v1417 = v27 + int32(32)
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 8, 4))) = v1418
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 4, 4))) = v1420
	v1422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 12, 4))) = v1422
	v1424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v1424
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v1426
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v1428
	goto L256
L256:
	;
	goto L103
L257:
	;
	{
		m.ExcTag = uint32(v1454)
		m.ExcVals[0] = uint64(v1455)
		m.ExcPending = 1
	}
	goto L9
L258:
	;
	goto L259
L259:
	;
	F__ZN11Json_writer9end_arrayEv(m, v406)
	mBase = m.M
	v1495 = m.ExcPending
	if v1495 != 0 {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1501 = m.ExcPending
	if v1501 != 0 {
		goto L9
	} else {
		goto L263
	}
L262:
	;
	v1596 = v1491
	goto L3
L263:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L264:
	;
	{
		m.ExcTag = uint32(v1552)
		m.ExcVals[0] = uint64(v1553)
		m.ExcPending = 1
	}
	goto L6
L265:
	;
	return int32(0)
L266:
	;
	{
		m.ExcTag = uint32(v1585)
		m.ExcVals[0] = uint64(v1586)
		m.ExcPending = 1
	}
	goto L265
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4))) = int32(16257352)
	if v101 == int32(0) {
		v1648 = v1596
		goto L1
	} else {
		goto L275
	}
L268:
	;
	v1625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 1))))
	if v1625&int32(1) != 0 {
		goto L267
	} else {
		goto L269
	}
L269:
	;
	goto L270
L270:
	;
	F__ZN11Json_writer10end_objectEv(m, v1622)
	mBase = m.M
	v1629 = m.ExcPending
	if v1629 != 0 {
		goto L272
	} else {
		goto L273
	}
L271:
	;
	goto L267
L272:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1635 = m.ExcPending
	if v1635 != 0 {
		goto L265
	} else {
		goto L274
	}
L273:
	;
	goto L271
L274:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L275:
	;
	goto L276
L276:
	;
	F__ZN11Json_writer10end_objectEv(m, v101)
	mBase = m.M
	v1641 = m.ExcPending
	if v1641 != 0 {
		goto L278
	} else {
		goto L279
	}
L277:
	;
	v1648 = v1596
	goto L1
L278:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v1647 = m.ExcPending
	if v1647 != 0 {
		goto L265
	} else {
		goto L280
	}
L279:
	;
	goto L277
L280:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN12Item_func_le8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v6 = int32(1)
	v10 = l0 + v5>>(uint(v6)%32) + int32(136)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v5&v6 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v11)), 0, 4)))
		v17 = v16
	} else {
		v17 = v11
	}
	v19 = m.T0[v17].(func(*base.Module, int32) int32)(m, v10)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 <= int32(0) {
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
			v28 = v25 ^ int32(1)
		} else {
			v28 = int32(0)
		}
		return v28 & int32(1)
	}
}
func F__ZN12Item_func_ne16get_func_mm_treeEP15RANGE_OPT_PARAMP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v42 int64
	_ = v42
	var v54 int32
	_ = v54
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
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
	if v9 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v54 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(4), l3)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8)))
	if v12 == int64(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 4)))
	v21 = v12
	goto L4
L4:
	;
	v25 = base.I64_ctz(v21)
	v29 = v16 + base.I32_wrap_i64(v25)*int32(120)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	if v30 != int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v42 = v21 & base.I64_rotl(int64(-2), v25)
	if v42 != int64(0) {
		v21 = v42
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v33&int32(1) == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	return int32(0)
L9:
	;
	goto L5
L10:
	;
	return int32(0)
L11:
	;
	if v54 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	goto L14
L14:
	;
	v63 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(7), l3)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v65 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v54, v63)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	return v65
}
func F__ZN12Item_sum_and3addEv(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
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
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v57 int64
	_ = v57
	var v61 int64
	_ = v61
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 74, 1))))
		if v16 == int32(0) {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))))
			if v19 == int32(1) {
				v24, v24__h = base.Simd_p_i64x2_splat(v10)
				v28 = int64(64)
				v29 = l0 + int32(208)
				v30, v30__h = 0x0, 0x1
				for {
					v32 = int32(0)
					v38 = int32(1)
					__sv2, __sv2__h = base.Simd_p_i64x2_splat(int64(base.Ui64(base.Simd_p_i64x2_extract_lane(v24, v24__h, v32)) >> (uint(base.Simd_p_i64x2_extract_lane(v30, v30__h, v32)) % 64)))
					__sv1, __sv1__h = base.Simd_p_i64x2_replace_lane(__sv2, __sv2__h, v38, int64(base.Ui64(base.Simd_p_i64x2_extract_lane(v24, v24__h, v38))>>(uint(base.Simd_p_i64x2_extract_lane(v30, v30__h, v38))%64)))
					base.Simd_p_fx422(m, v29, __sv1, __sv1__h, 0x1, 0x1)
					v57 = v28 - int64(2)
					if v57 != int64(0) {
						v28 = v57
						v29 = v29 + int32(16)
						v30, v30__h = base.Simd_p_i64x2_add(v30, v30__h, 0x2, 0x2)
						continue
					} else {
						break
					}
					break
				}
				v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
				v63 = v61 + int64(1)
				if v63 == int64(0) {
					v66 = int64(-1)
				} else {
					v66 = v63
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v66
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 932, 4)))
				m.T0[v69].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v74 & v10
				return int32(0)
			}
		} else {
			return int32(0)
		}
	}
}
func F__ZN12Item_sum_avg18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	v3 = m.G1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(372))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v7
	v9 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v9)
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v13 = v11 | v9
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v13)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 136, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v19)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 584, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, v25, l0)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				return v29
			}
		}
	}
}
func F__ZN12Item_sum_lagC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	v5 = int32(0)
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = v5
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v12)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 1))) = uint8(v12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16610892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 148, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v7 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 160, 4))) = v7 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = v7 + int32(148)
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v37 = v35 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v37)
	v39 = int32(0)
	v40 = F__current_thd(m)
	mBase = m.M
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2320, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 596, 4))) = v43 + int32(1)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 496, 4)))
	v48 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 496, 4))) = v47 | v48
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 122, 1))) = uint8(v39)
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))))
	v59 = v55&int32(65523) | v48
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v59)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(17583560)
	v68 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 172, 4))) = int32(18767576)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 2))) = uint16(v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 176, 4))) = v68
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(17591376)
	if v77&int32(4096) != 0 {
		v84 = int32(223)
	} else {
		v84 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v84
	return v7
}
func F__ZN12Item_sum_min3addEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v21 int32
	_ = v21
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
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
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
	if v6 == int32(1) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 872, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v9)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 868, 4)))
			m.T0[v19].(func(*base.Module, int32, int32))(m, v16, v17)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v23 = v12
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 876, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 74, 1))))
					if v30 != 0 {
						v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
						if v69 == int32(1) {
							v72 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v72)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 868, 4)))
							m.T0[v76].(func(*base.Module, int32, int32))(m, v74, v23)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						} else {
							return int32(0)
						}
					} else {
						v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
						if v31 == int32(0) {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
							v36 = int32(1)
							v38 = v34 + v35>>(uint(v36)%32)
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
							if v35&v36 != 0 {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v39)), 0, 4)))
								v45 = v44
							} else {
								v45 = v39
							}
							v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v38)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								if int32(0) <= v46 {
									v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
									if v69 == int32(1) {
										v72 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v72)
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 868, 4)))
										m.T0[v76].(func(*base.Module, int32, int32))(m, v74, v23)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										return int32(0)
									}
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
									v51 = v50
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 868, 4)))
									m.T0[v56].(func(*base.Module, int32, int32))(m, v54, v51)
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
										return int32(0)
									} else {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 876, 4)))
										v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											return int32(0)
										} else {
											v64 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v64)
											v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
											if v69 == int32(1) {
												v72 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v72)
												v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 868, 4)))
												m.T0[v76].(func(*base.Module, int32, int32))(m, v74, v23)
												mBase = m.M
												v78 = m.ExcPending
												if v78 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											} else {
												return int32(0)
											}
										}
									}
								}
							}
						} else {
							v51 = v29
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 868, 4)))
							m.T0[v56].(func(*base.Module, int32, int32))(m, v54, v51)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 876, 4)))
								v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									v64 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v64)
									v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
									if v69 == int32(1) {
										v72 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v72)
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 868, 4)))
										m.T0[v76].(func(*base.Module, int32, int32))(m, v74, v23)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										return int32(0)
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v23 = int32(0)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 876, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 74, 1))))
			if v30 != 0 {
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
				if v69 == int32(1) {
					v72 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v72)
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 868, 4)))
					m.T0[v76].(func(*base.Module, int32, int32))(m, v74, v23)
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					return int32(0)
				}
			} else {
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v31 == int32(0) {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
					v36 = int32(1)
					v38 = v34 + v35>>(uint(v36)%32)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
					if v35&v36 != 0 {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v39)), 0, 4)))
						v45 = v44
					} else {
						v45 = v39
					}
					v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v38)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						if int32(0) <= v46 {
							v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
							if v69 == int32(1) {
								v72 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v72)
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 868, 4)))
								m.T0[v76].(func(*base.Module, int32, int32))(m, v74, v23)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								return int32(0)
							}
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
							v51 = v50
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 868, 4)))
							m.T0[v56].(func(*base.Module, int32, int32))(m, v54, v51)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 876, 4)))
								v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									v64 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v64)
									v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
									if v69 == int32(1) {
										v72 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v72)
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 868, 4)))
										m.T0[v76].(func(*base.Module, int32, int32))(m, v74, v23)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										return int32(0)
									}
								}
							}
						}
					}
				} else {
					v51 = v29
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 868, 4)))
					m.T0[v56].(func(*base.Module, int32, int32))(m, v54, v51)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 876, 4)))
						v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							v64 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v64)
							v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
							if v69 == int32(1) {
								v72 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v72)
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 868, 4)))
								m.T0[v76].(func(*base.Module, int32, int32))(m, v74, v23)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								return int32(0)
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN12Item_sum_sum11reset_fieldEv(m *base.Module, l0 int32) {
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 float64
	_ = v51
	var v52 int32
	_ = v52
	var v53 float64
	_ = v53
	var v55 float64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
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
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v12)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
			if v16 == int32(4) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				if v18&int32(1) != 0 {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
					v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, v21, l0+int32(200))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
						if v62 == int32(1) {
							v65 = int32(256)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v65)
							v73 = l0 + int32(178)
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							v73 = v70 + int32(74)
						}
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
						v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
						if v76 != 0 {
							if v75 == int32(0) {
							} else {
								v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
								v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
								v89 = v79 | v80
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v89)
							}
						} else {
							if v75 == int32(0) {
							} else {
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
								v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
								v89 = v84 & (v85 ^ int32(-1))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v89)
							}
						}
						m.G0 = v8 - int32(-64)
						return
					}
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					v34 = F__ZN4VDecC2EP4Item(m, v6+int32(-60), v33)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
						if v36 != 0 {
							v38 = v36
						} else {
							v38 = int32(27396104)
						}
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4)))
						v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v21, v38)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return
						} else {
							v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
							if v62 == int32(1) {
								v65 = int32(256)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v65)
								v73 = l0 + int32(178)
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
								v73 = v70 + int32(74)
							}
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
							v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
							if v76 != 0 {
								if v75 == int32(0) {
								} else {
									v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
									v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
									v89 = v79 | v80
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v89)
								}
							} else {
								if v75 == int32(0) {
								} else {
									v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
									v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
									v89 = v84 & (v85 ^ int32(-1))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v89)
								}
							}
							m.G0 = v8 - int32(-64)
							return
						}
					}
				}
			} else {
				if v18&int32(1) == int32(0) {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 128, 4)))
					v51 = m.T0[v50].(func(*base.Module, int32) float64)(m, v48)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return
					} else {
						v55 = v51
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v55
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
						if v62 == int32(1) {
							v65 = int32(256)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v65)
							v73 = l0 + int32(178)
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							v73 = v70 + int32(74)
						}
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
						v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
						if v76 != 0 {
							if v75 == int32(0) {
							} else {
								v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
								v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
								v89 = v79 | v80
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v89)
							}
						} else {
							if v75 == int32(0) {
							} else {
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
								v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
								v89 = v84 & (v85 ^ int32(-1))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v89)
							}
						}
						m.G0 = v8 - int32(-64)
						return
					}
				} else {
					v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
					v55 = v53
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v55
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
					if v62 == int32(1) {
						v65 = int32(256)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v65)
						v73 = l0 + int32(178)
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
						v73 = v70 + int32(74)
					}
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
					v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
					if v76 != 0 {
						if v75 == int32(0) {
						} else {
							v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
							v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
							v89 = v79 | v80
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v89)
						}
					} else {
						if v75 == int32(0) {
						} else {
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
							v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
							v89 = v84 & (v85 ^ int32(-1))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v89)
						}
					}
					m.G0 = v8 - int32(-64)
					return
				}
			}
		}
	}
}
func F__ZN12Item_sum_sum11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4)))
		m.T0[v6].(func(*base.Module, int32))(m, v4)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
			v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4)))
				v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v13)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					if v17 == int32(4) {
						v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
						if v22 != 0 {
							v32 = int32(0)
							return v32
						} else {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
							return l0 + v23*int32(56) + int32(256)
						}
					} else {
						v30 = F__ZN4Item21val_decimal_from_realEP10my_decimal(m, l0, l1)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							v32 = v30
							return v32
						}
					}
				}
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4)))
			v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v13)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if v17 == int32(4) {
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
					if v22 != 0 {
						v32 = int32(0)
						return v32
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
						return l0 + v23*int32(56) + int32(256)
					}
				} else {
					v30 = F__ZN4Item21val_decimal_from_realEP10my_decimal(m, l0, l1)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v32 = v30
						return v32
					}
				}
			}
		}
	}
}
func F__ZN12Item_sum_sumC2EP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	v4 = l3
	v5 = int32(0)
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v8 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 1))) = uint8(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16610892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 148, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v7 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 160, 4))) = v7 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = v7 + int32(148)
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v36 = v34 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v36)
	v38 = int32(0)
	v39 = F__current_thd(m)
	mBase = m.M
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2320, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 596, 4))) = v42 + int32(1)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 496, 4)))
	v47 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 496, 4))) = v46 | v47
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v38)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 122, 1))) = uint8(v38)
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))))
	v58 = v54&int32(65523) | v47
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v58)
	v63 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 4))) = v63
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 2))) = uint16(v63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16616788)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(172))), 0, 4))) = int32(18767672)
	v76 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 320, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 264, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 208, 4))) = v76
	v82 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 176, 2))) = uint16(v82)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 121, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 328, 4))) = v7 + int32(332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 272, 4))) = v7 + int32(276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 216, 4))) = v7 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16612788)
	v97 = v4 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 1))) = uint8(v97)
	return v7
}
func F__ZN12Item_sum_xor12copy_or_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v32 int32
	_ = v32
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(720))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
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
		if v8 != 0 {
			v18 = F__ZN8Item_sumC2EP3THDPS_(m, v8, l1, l0)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16624704)
				v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 176, 8))) = v22
				v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 184, 8))) = v24
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 192, 1))) = uint8(v26)
				v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 200, 8))) = v28
				if v26 == int32(1) {
					v32 = int32(208)
					base.MemoryCopy(m, v18+v32, l0+v32, int32(512))
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16627620)
				return v8
			}
		} else {
			return v8
		}
	}
}
