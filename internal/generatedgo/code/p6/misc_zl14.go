package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL14add_extra_depsP4ListI10TABLE_LISTEy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	v6 = int32(1)
	v7 = m.G1
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(372))), 0, 4)))
	goto L2
L1:
	;
	return v34
L2:
	;
	v12 = F__Z19check_stack_overrunP3THDlPh(m, v10, int32(16000))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v12 != 0 {
		v34 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = v16
	goto L6
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v22 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v34 = int32(0)
	goto L1
L8:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 584, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 584, 8))) = v23 | l1
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 600, 4)))
	if v26 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v27 = F__ZL14add_extra_depsP4ListI10TABLE_LISTEy(m, v26, l1)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v19 = v29
	goto L6
L14:
	;
	if v27 != 0 {
		v34 = v6
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L13
}
func F__ZL14add_identifierP3THDPcPKcS3_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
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
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	v11 = m.G0
	v13 = v11 - int32(1040)
	m.G0 = v13
	v16 = l3 + l4
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l4 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v48 = l3
	goto L3
L3:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v54 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, int32(18483584), v48, l4, v50, v13, int32(512), v13+int32(1036))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v42 = v13 + int32(512)
	v44 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+l4)), 0, 1))) = uint8(v44)
	v48 = v42
	goto L3
L5:
	;
	goto L4
L6:
	;
	v23 = v13 + int32(512)
	v24 = l3
	v25 = l4
	goto L7
L7:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v27)
	if v27 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L8:
	;
	goto L5
L9:
	;
	v31 = int32(1)
	v36 = v25 - v31
	if v36 != 0 {
		v23 = v23 + v31
		v24 = v24 + v31
		v25 = v36
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	return int32(0)
L12:
	;
	v58 = int32(0)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1036, 4)))
	v63 = base.B2i32(v54 == v58) | base.B2i32(v60 != v58)
	if v63 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v64 = l3
	goto L15
L14:
	;
	v64 = v13
	goto L15
L15:
	;
	if l0 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	m.G0 = v13 + int32(1040)
	return v193
L17:
	;
	if v166 == int32(0) {
		v185 = l1
		goto L54
	} else {
		goto L55
	}
L18:
	;
	v76 = l2 - l1
	if v76 < int32(3) {
		v166 = v76
		goto L17
	} else {
		goto L24
	}
L19:
	;
	v75 = int32(96)
	goto L18
L20:
	;
	goto L21
L21:
	;
	v70 = F__Z29get_quote_char_for_identifierP3THDPKcm(m, l0, v64, v54-int32(1))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	if v70 != int32(-1) {
		v75 = v70
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v166 = l2 - l1
	goto L17
L24:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v75)
	v81 = l1 + int32(1)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	if v82 == int32(0) {
		v153 = v81
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if base.Ui32(l2) <= base.Ui32(v153) {
		v193 = v153
		goto L16
	} else {
		goto L51
	}
L26:
	;
	if v63 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v86 = v16
	goto L29
L28:
	;
	v86 = v13 + v54
	goto L29
L29:
	;
	v91 = v64
	v92 = v81
	goto L30
L30:
	;
	v98 = l2 - v92
	if v98 < int32(2) {
		v153 = v92
		goto L25
	} else {
		goto L32
	}
L31:
	;
	v153 = v146
	goto L25
L32:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 104, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 88, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32, int32, int32) int32)(m, v102, v91, v86)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L11
	} else {
		goto L35
	}
L33:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	if v148 != 0 {
		v91 = v147
		v92 = v146
		goto L30
	} else {
		goto L50
	}
L34:
	;
	if int32(1) < v105 {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v108 = base.B2i32(int32(1) < v105)
	if int32(1) < v105 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	if base.I32_extend8_s(v75) != v109 {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	if v98 == int32(2) {
		v153 = v92
		goto L25
	} else {
		goto L38
	}
L38:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v75)
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1, 1))) = uint8(v114)
	v146 = v92 + int32(2)
	v147 = v91 + int32(1)
	goto L33
L39:
	;
	v121 = v105
	goto L41
L40:
	;
	v121 = int32(1)
	goto L41
L41:
	;
	if base.Ui32(v98) <= base.Ui32(v121) {
		v153 = v92
		goto L25
	} else {
		goto L42
	}
L42:
	;
	if v121 == int32(0) {
		v140 = v92
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v146 = v140
	v147 = v121 + v91
	goto L33
L44:
	;
	goto L43
L45:
	;
	v126 = v92
	v127 = v91
	v128 = v121
	goto L46
L46:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v130)
	if v130 == int32(0) {
		v140 = v126
		goto L44
	} else {
		goto L48
	}
L47:
	;
	v140 = v135
	goto L44
L48:
	;
	v134 = int32(1)
	v135 = v126 + v134
	v139 = v128 - v134
	if v139 != 0 {
		v126 = v135
		v127 = v127 + v134
		v128 = v139
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	goto L31
L51:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v75)
	v162 = v153 + int32(1)
	if base.Ui32(l2) <= base.Ui32(v162) {
		v193 = v162
		goto L16
	} else {
		goto L52
	}
L52:
	;
	v164 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v164)
	v193 = v162
	goto L16
L53:
	;
	v193 = v185
	goto L16
L54:
	;
	goto L53
L55:
	;
	v171 = l1
	v172 = v64
	v173 = v166
	goto L56
L56:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))) = uint8(v175)
	if v175 == int32(0) {
		v185 = v171
		goto L54
	} else {
		goto L58
	}
L57:
	;
	v185 = v180
	goto L54
L58:
	;
	v179 = int32(1)
	v180 = v171 + v179
	v184 = v173 - v179
	if v184 != 0 {
		v171 = v180
		v172 = v172 + v179
		v173 = v184
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
}
func F__ZL14check_func_intP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v41 int64
	_ = v41
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v61 int64
	_ = v61
	var v63 int64
	_ = v63
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v77 int32
	_ = v77
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v91 int64
	_ = v91
	var v93 int64
	_ = v93
	var v95 int64
	_ = v95
	var v97 int64
	_ = v97
	var v101 int32
	_ = v101
	var v103 int64
	_ = v103
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v118 int64
	_ = v118
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v132 int64
	_ = v132
	var v140 int32
	_ = v140
	var v142 int64
	_ = v142
	var v146 int64
	_ = v146
	var v148 int64
	_ = v148
	var v150 int64
	_ = v150
	var v152 float64
	_ = v152
	var v157 int64
	_ = v157
	var v159 int64
	_ = v159
	var v161 int64
	_ = v161
	var v163 int32
	_ = v163
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v171 int64
	_ = v171
	var v173 int32
	_ = v173
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v183 int32
	_ = v183
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v191 int64
	_ = v191
	var v193 int32
	_ = v193
	var v197 int64
	_ = v197
	var v199 int64
	_ = v199
	var v201 int64
	_ = v201
	var v203 int64
	_ = v203
	var v207 int64
	_ = v207
	var v209 int64
	_ = v209
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v217 int64
	_ = v217
	var v219 int64
	_ = v219
	var v221 int64
	_ = v221
	var v223 float64
	_ = v223
	var v228 int32
	_ = v228
	var v230 int64
	_ = v230
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v245 int64
	_ = v245
	var v251 int64
	_ = v251
	var v252 int64
	_ = v252
	var v259 int64
	_ = v259
	var v267 int32
	_ = v267
	var v269 int64
	_ = v269
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int64
	_ = v295
	var v300 int32
	_ = v300
	var v301 int64
	_ = v301
	var v306 int64
	_ = v306
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v314 int64
	_ = v314
	var v319 int64
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int64
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int64
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	v9 = m.G0
	v11 = v9 - int32(96)
	m.G0 = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32) int32)(m, l3, v11+int32(80))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 8)))
		v22 = v11 + int32(8)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v28 = v26 & int32(511)
		if base.Ui32(v28) <= base.Ui32(int32(256)) {
			switch v28 - int32(1) {
			case 0:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(2)
				v132 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = int32(18630892)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v132
			case 1:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(3)
				v41 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v41
				v43 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v43
				v45 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v45
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = v47
			case 2:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(5)
				v61 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v61
				v63 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v63
				v65 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v65
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = v67
			case 3:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(7)
				v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v81
				v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v83
				v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v85
				v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = uint32(v87)
			case 4:
				if v26&int32(32768) != 0 {
					v140 = int32(10)
				} else {
					v140 = int32(9)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v140
				v142 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v142
			case 5:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(12)
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v101
				v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v103
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = int64(0)
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = base.I64_extend_i32_u(v109 - int32(1))
			case 6:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(13)
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v116
				v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v118
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = int64(0)
				v124 = int64(-1)
				v125 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v124<<(uint(v125)%64) ^ v124
			case 7:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(14)
				v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v146
				v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v148
				v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v150
				v152 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = base.I32_trunc_sat_f64_s(v152)
			default:
				switch v28 - int32(130) {
				case 0:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(4)
					v51 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v51
					v53 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v53
					v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v55
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = v57
				case 1:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(6)
					v71 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v71
					v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v73
					v75 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v75
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = v77
				case 2:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(8)
					v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v91
					v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v93
					v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v95
					v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = uint32(v97)
				default:
				}
			}
		} else {
			switch v28 - int32(257) {
			case 0:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(2)
				v259 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = int32(18630892)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v259
			case 1:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(3)
				v157 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v157
				v159 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v159
				v161 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v161
				v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = v163
			case 2:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(5)
				v177 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v177
				v179 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v179
				v181 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v181
				v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = v183
			case 3:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(7)
				v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v197
				v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v199
				v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v201
				v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = uint32(v203)
			case 4:
				if v26&int32(32768) != 0 {
					v267 = int32(10)
				} else {
					v267 = int32(9)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v267
				v269 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v269
			case 5:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(12)
				v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v228
				v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v230
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = int64(0)
				v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = base.I64_extend_i32_u(v236 - int32(1))
			case 6:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(13)
				v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v243
				v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v245
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = int64(0)
				v251 = int64(-1)
				v252 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v251<<(uint(v252)%64) ^ v251
			case 7:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(14)
				v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v217
				v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v219
				v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v221
				v223 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = base.I32_trunc_sat_f64_s(v223)
			default:
				switch v28 - int32(386) {
				case 0:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(4)
					v167 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v167
					v169 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v169
					v171 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v171
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = v173
				case 1:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(6)
					v187 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v187
					v189 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v189
					v191 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v191
					v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = v193
				case 2:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(8)
					v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v207
					v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v209
					v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v211
					v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = uint32(v213)
				default:
				}
			}
		}
		v273 = int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v273
		v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v281 = int32(base.Ui32(v275^int32(-1))>>(uint(int32(11))%32)) & v273
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v281
		v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v284&int32(8192) != 0 {
			v287 = int32(1)
		} else {
			v287 = v281
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v287
		v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
		v291 = m.T0[v290].(func(*base.Module, int32) int32)(m, l3)
		mBase = m.M
		v292 = m.ExcPending
		if v292 != 0 {
			return int32(0)
		} else {
			if v289&int32(128) != 0 {
				v295 = int64(0)
				v300 = base.B2i32(v291 == int32(0)) & base.B2i32(v20 < v295)
				if v300 != 0 {
					v301 = v295
				} else {
					v301 = v20
				}
				v306 = F_getopt_ull_limit_value(m, v301, v11+int32(8), v11+int32(95))
				mBase = m.M
				v307 = m.ExcPending
				if v307 != 0 {
					return int32(0)
				} else {
					v321 = v300
					v322 = v306
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = uint32(v322)
					v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 95, 1))))
					v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
					v330 = m.T0[v329].(func(*base.Module, int32) int32)(m, l3)
					mBase = m.M
					v331 = m.ExcPending
					if v331 != 0 {
						return int32(0)
					} else {
						v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 8)))
						v335 = F__Z20throw_bounds_warningP3THDPKcbbx(m, l0, v324, v321|base.B2i32(v325 != int32(0)), base.B2i32(v330 != int32(0)), v334)
						mBase = m.M
						v336 = m.ExcPending
						if v336 != 0 {
							return int32(0)
						} else {
							m.G0 = v11 + int32(96)
							return v335
						}
					}
				}
			} else {
				v313 = base.B2i32(v291 != int32(0)) & base.B2i32(v20 < int64(0))
				if v313 != 0 {
					v314 = int64(9223372036854775807)
				} else {
					v314 = v20
				}
				v319 = F_getopt_ll_limit_value(m, v314, v11+int32(8), v11+int32(95))
				mBase = m.M
				v320 = m.ExcPending
				if v320 != 0 {
					return int32(0)
				} else {
					v321 = v313
					v322 = v319
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = uint32(v322)
					v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 95, 1))))
					v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
					v330 = m.T0[v329].(func(*base.Module, int32) int32)(m, l3)
					mBase = m.M
					v331 = m.ExcPending
					if v331 != 0 {
						return int32(0)
					} else {
						v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 8)))
						v335 = F__Z20throw_bounds_warningP3THDPKcbbx(m, l0, v324, v321|base.B2i32(v325 != int32(0)), base.B2i32(v330 != int32(0)), v334)
						mBase = m.M
						v336 = m.ExcPending
						if v336 != 0 {
							return int32(0)
						} else {
							m.G0 = v11 + int32(96)
							return v335
						}
					}
				}
			}
		}
	}
}
func F__ZL14check_func_setP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v49 int64
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v69 int64
	_ = v69
	var v73 int32
	_ = v73
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v6
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v18&int32(256) != 0 {
		v21 = int32(36)
	} else {
		v21 = int32(32)
	}
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v21)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		if v25 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(80)
			v33 = int32(1)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32, int32) int32)(m, l3, v10+int32(16), v10)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				if v37 == int32(0) {
					v73 = v33
					m.G0 = v10 + int32(96)
					return v73
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v49 = F__Z8find_setPK10st_typelibPKcmPK15charset_info_stPPcPjPb(m, v23, v37, v41, int32(0), v10+int32(12), v10+int32(8), v10+int32(7))
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						if v51 == int32(0) {
							v69 = v49
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v69
							v73 = int32(0)
						} else {
							v73 = v33
						}
						m.G0 = v10 + int32(96)
						return v73
					}
				}
			}
		} else {
			v54 = int32(1)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
			v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, l3, v10+int32(16))
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				if v58 != 0 {
					v73 = v54
				} else {
					v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
					v61 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))))
					if base.Ui64(int64(31)) < base.Ui64(v61) {
						v69 = v60
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v69
						v73 = int32(0)
					} else {
						if int64(base.Ui64(v60)>>(uint(v61)%64)) != int64(0) {
							v73 = v54
						} else {
							v69 = v60
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v69
							v73 = int32(0)
						}
					}
				}
				m.G0 = v10 + int32(96)
				return v73
			}
		}
	}
}
func F__ZL14check_sql_modeP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v13 int64
	_ = v13
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v27 int64
	_ = v27
	var v32 int64
	_ = v32
	var v37 int64
	_ = v37
	var v44 int64
	_ = v44
	var v47 int64
	_ = v47
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v62 int64
	_ = v62
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	if v6&int64(262144) == int64(0) {
		v13 = v6
	} else {
		v13 = v6 | int64(15)
	}
	if v13&int64(512) == int64(0) {
		v20 = v13
	} else {
		v20 = v13 | int64(8858427406)
	}
	v22 = v20 | int64(57358)
	if v20&int64(1024) == int64(0) {
		v27 = v20
	} else {
		v27 = v22
	}
	if v27&int64(256) == int64(0) {
		v32 = v27
	} else {
		v32 = v22
	}
	if v32&int64(2048) == int64(0) {
		v37 = v32
	} else {
		v37 = v22
	}
	if v37&int64(4096) == int64(0) {
		v44 = v37
	} else {
		v44 = v37 | int64(268492814)
	}
	v47 = int64(536870912)
	if v44&int64(65536) == int64(0) {
		v54 = v44 << (uint(int64(12)) % 64) & v47
	} else {
		v54 = v47
	}
	v55 = v54 | v44
	if v44&int64(134217728) == int64(0) {
		v62 = v55
	} else {
		v62 = v55 | int64(1440743424)
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v62
	return int32(0)
}
func F__ZL14create_ddl_logv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	v6 = m.G0
	v8 = v6 - int32(544)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4)))
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = v13
	goto L4
L2:
	;
	goto L3
L3:
	;
	if v11 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v16)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return int32(0)
L7:
	;
	if v19 != 0 {
		v16 = v19
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v29 = v11
	goto L12
L10:
	;
	goto L11
L11:
	;
	v43 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498803, 0, 1))) = uint8(v43)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27498788, 0, 8))) = int64(240518168576)
	v52 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27498801, 0, 2))) = uint16(v52)
	v54 = int32(4096)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498772, 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4)))
	if v58 == v54 {
		v79 = v54
		v80 = v56
		goto L17
	} else {
		goto L18
	}
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	F_my_free(m, v29)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	if v34 != 0 {
		v29 = v34
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	m.G0 = v8 + int32(544)
	return v166
L17:
	;
	if v79 != 0 {
		goto L24
	} else {
		goto L25
	}
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412500, 0, 4)))
	v65 = F_my_realloc(m, v56, int32(4096), int32(80))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v65 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4))) = int32(4096)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498772, 0, 4))) = v65
	v79 = v54
	v80 = v65
	goto L17
L21:
	;
	goto L22
L22:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498772, 0, 4)))
	if v74 == int32(0) {
		v166 = int32(1)
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4)))
	v79 = v78
	v80 = v74
	goto L17
L24:
	;
	base.MemoryFill(m, v80, int32(0), v79)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27399940, 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126852, 0, 4)))
	v92 = F_fn_format(m, v8+int32(16), v87, v89, int32(8596534), int32(2))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	v100 = F_my_create(m, v8+int32(16), int32(0), int32(335577088), int32(80))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4))) = v100
	if v100 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 + int32(16)
	F__Z15sql_print_errorPKcz(m, int32(8515294), v8)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L6
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 540, 1))) = uint8(v119)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18628988, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 532, 4))) = v122
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 536, 2))) = uint16(v125)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498792, 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 538, 2))) = uint16(v128)
	v135 = F_my_pwrite(m, v100, v8+int32(532), int32(9), int64(0), int32(20))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L6
	} else {
		goto L35
	}
L32:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498772, 0, 4)))
	F_my_free(m, v112)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L6
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498772, 0, 4))) = int32(0)
	v166 = int32(1)
	goto L16
L34:
	;
	v160 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498801, 0, 1))) = uint8(v160)
	v166 = int32(0)
	goto L16
L35:
	;
	if v135 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v142 = F_my_sync(m, v140, int32(16))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L6
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v149 = F_my_close(m, v147, int32(16))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L6
	} else {
		goto L41
	}
L39:
	;
	if v142 == int32(0) {
		goto L34
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498772, 0, 4)))
	F_my_free(m, v152)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L6
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498772, 0, 4))) = int32(0)
	v166 = int32(1)
	goto L16
}
func F__ZL14fts_lock_tableP5trx_tPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int64
	_ = v35
	var v39 int64
	_ = v39
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int64
	_ = v86
	var v90 int64
	_ = v90
	var v94 int64
	_ = v94
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v141 int64
	_ = v141
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v173 int32
	_ = v173
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int64
	_ = v188
	var v192 int64
	_ = v192
	var v196 int64
	_ = v196
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v224 int32
	_ = v224
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int64
	_ = v239
	var v243 int64
	_ = v243
	var v247 int64
	_ = v247
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v275 int32
	_ = v275
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int64
	_ = v290
	var v294 int64
	_ = v294
	var v298 int64
	_ = v298
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v326 int32
	_ = v326
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int64
	_ = v341
	var v345 int64
	_ = v345
	var v349 int64
	_ = v349
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v377 int32
	_ = v377
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int64
	_ = v392
	var v396 int64
	_ = v396
	var v400 int64
	_ = v400
	var v402 int32
	_ = v402
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v428 int32
	_ = v428
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v443 int64
	_ = v443
	var v447 int64
	_ = v447
	var v451 int64
	_ = v451
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v479 int32
	_ = v479
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v494 int64
	_ = v494
	var v498 int64
	_ = v498
	var v502 int64
	_ = v502
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v530 int32
	_ = v530
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v545 int64
	_ = v545
	var v549 int64
	_ = v549
	var v553 int64
	_ = v553
	var v555 int32
	_ = v555
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v581 int32
	_ = v581
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int64
	_ = v596
	var v600 int64
	_ = v600
	var v604 int64
	_ = v604
	var v606 int32
	_ = v606
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v632 int32
	_ = v632
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v647 int64
	_ = v647
	var v651 int64
	_ = v651
	var v655 int64
	_ = v655
	var v657 int32
	_ = v657
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v683 int32
	_ = v683
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v698 int64
	_ = v698
	var v702 int64
	_ = v702
	var v706 int64
	_ = v706
	var v708 int32
	_ = v708
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, l1, v3, int32(15))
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
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v17 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v11, l0, int32(3), int32(0))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v743 = v3
	goto L5
L5:
	;
	m.G0 = v7 + int32(16)
	return v743
L6:
	;
	v20 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v20) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v742 = base.AtomicRmwSub32(m, v11, int32(352), int32(1))
	v743 = v739
	goto L5
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v31 = m.G0
	v33 = v31 - int32(16)
	m.G0 = v33
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v35 <= int64(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v71 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v71) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L19
	}
L10:
	;
	m.G0 = v33 + int32(16)
	goto L9
L11:
	;
	v39 = base.I64_div_u_s(v35, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8))) = v39
	v43 = v39*int64(3294967296) + v35
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4))) = uint32(v43)
	v45 = m.G1
	goto L12
L12:
	;
	v51 = F_clock_nanosleep(m, v33)
	mBase = m.M
	if v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L10
L14:
	;
	v52 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v51
	v56 = int32(-1)
	goto L16
L15:
	;
	v56 = int32(0)
	goto L16
L16:
	;
	if v56 != int32(-1) {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v59 == int32(27) {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	goto L13
L19:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v82 = m.G0
	v84 = v82 - int32(16)
	m.G0 = v84
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v86 <= int64(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v122 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v122) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L30
	}
L21:
	;
	m.G0 = v84 + int32(16)
	goto L20
L22:
	;
	v90 = base.I64_div_u_s(v86, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8))) = v90
	v94 = v90*int64(3294967296) + v86
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4))) = uint32(v94)
	v96 = m.G1
	goto L23
L23:
	;
	v102 = F_clock_nanosleep(m, v84)
	mBase = m.M
	if v102 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L21
L25:
	;
	v103 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = v102
	v107 = int32(-1)
	goto L27
L26:
	;
	v107 = int32(0)
	goto L27
L27:
	;
	if v107 != int32(-1) {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	if v110 == int32(27) {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	goto L24
L30:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v133 = m.G0
	v135 = v133 - int32(16)
	m.G0 = v135
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v137 <= int64(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v173 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v173) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L41
	}
L32:
	;
	m.G0 = v135 + int32(16)
	goto L31
L33:
	;
	v141 = base.I64_div_u_s(v137, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 8))) = v141
	v145 = v141*int64(3294967296) + v137
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4))) = uint32(v145)
	v147 = m.G1
	goto L34
L34:
	;
	v153 = F_clock_nanosleep(m, v135)
	mBase = m.M
	if v153 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L32
L36:
	;
	v154 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = v153
	v158 = int32(-1)
	goto L38
L37:
	;
	v158 = int32(0)
	goto L38
L38:
	;
	if v158 != int32(-1) {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	if v161 == int32(27) {
		goto L34
	} else {
		goto L40
	}
L40:
	;
	goto L35
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v184 = m.G0
	v186 = v184 - int32(16)
	m.G0 = v186
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v188 <= int64(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v224 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v224) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L52
	}
L43:
	;
	m.G0 = v186 + int32(16)
	goto L42
L44:
	;
	v192 = base.I64_div_u_s(v188, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8))) = v192
	v196 = v192*int64(3294967296) + v188
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 4))) = uint32(v196)
	v198 = m.G1
	goto L45
L45:
	;
	v204 = F_clock_nanosleep(m, v186)
	mBase = m.M
	if v204 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L43
L47:
	;
	v205 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v204
	v209 = int32(-1)
	goto L49
L48:
	;
	v209 = int32(0)
	goto L49
L49:
	;
	if v209 != int32(-1) {
		goto L43
	} else {
		goto L50
	}
L50:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	if v212 == int32(27) {
		goto L45
	} else {
		goto L51
	}
L51:
	;
	goto L46
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v235 = m.G0
	v237 = v235 - int32(16)
	m.G0 = v237
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v239 <= int64(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v275 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v275) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L63
	}
L54:
	;
	m.G0 = v237 + int32(16)
	goto L53
L55:
	;
	v243 = base.I64_div_u_s(v239, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 8))) = v243
	v247 = v243*int64(3294967296) + v239
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4))) = uint32(v247)
	v249 = m.G1
	goto L56
L56:
	;
	v255 = F_clock_nanosleep(m, v237)
	mBase = m.M
	if v255 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L54
L58:
	;
	v256 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4))) = v255
	v260 = int32(-1)
	goto L60
L59:
	;
	v260 = int32(0)
	goto L60
L60:
	;
	if v260 != int32(-1) {
		goto L54
	} else {
		goto L61
	}
L61:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	if v263 == int32(27) {
		goto L56
	} else {
		goto L62
	}
L62:
	;
	goto L57
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v286 = m.G0
	v288 = v286 - int32(16)
	m.G0 = v288
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v290 <= int64(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v326 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v326) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L74
	}
L65:
	;
	m.G0 = v288 + int32(16)
	goto L64
L66:
	;
	v294 = base.I64_div_u_s(v290, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 8))) = v294
	v298 = v294*int64(3294967296) + v290
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 8, 4))) = uint32(v298)
	v300 = m.G1
	goto L67
L67:
	;
	v306 = F_clock_nanosleep(m, v288)
	mBase = m.M
	if v306 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L65
L69:
	;
	v307 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = v306
	v311 = int32(-1)
	goto L71
L70:
	;
	v311 = int32(0)
	goto L71
L71:
	;
	if v311 != int32(-1) {
		goto L65
	} else {
		goto L72
	}
L72:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	if v314 == int32(27) {
		goto L67
	} else {
		goto L73
	}
L73:
	;
	goto L68
L74:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v337 = m.G0
	v339 = v337 - int32(16)
	m.G0 = v339
	v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v341 <= int64(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v377 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v377) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L85
	}
L76:
	;
	m.G0 = v339 + int32(16)
	goto L75
L77:
	;
	v345 = base.I64_div_u_s(v341, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 8))) = v345
	v349 = v345*int64(3294967296) + v341
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4))) = uint32(v349)
	v351 = m.G1
	goto L78
L78:
	;
	v357 = F_clock_nanosleep(m, v339)
	mBase = m.M
	if v357 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L76
L80:
	;
	v358 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4))) = v357
	v362 = int32(-1)
	goto L82
L81:
	;
	v362 = int32(0)
	goto L82
L82:
	;
	if v362 != int32(-1) {
		goto L76
	} else {
		goto L83
	}
L83:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	if v365 == int32(27) {
		goto L78
	} else {
		goto L84
	}
L84:
	;
	goto L79
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v388 = m.G0
	v390 = v388 - int32(16)
	m.G0 = v390
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v392 <= int64(0) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v428 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v428) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L96
	}
L87:
	;
	m.G0 = v390 + int32(16)
	goto L86
L88:
	;
	v396 = base.I64_div_u_s(v392, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 8))) = v396
	v400 = v396*int64(3294967296) + v392
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 8, 4))) = uint32(v400)
	v402 = m.G1
	goto L89
L89:
	;
	v408 = F_clock_nanosleep(m, v390)
	mBase = m.M
	if v408 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L87
L91:
	;
	v409 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4))) = v408
	v413 = int32(-1)
	goto L93
L92:
	;
	v413 = int32(0)
	goto L93
L93:
	;
	if v413 != int32(-1) {
		goto L87
	} else {
		goto L94
	}
L94:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	if v416 == int32(27) {
		goto L89
	} else {
		goto L95
	}
L95:
	;
	goto L90
L96:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v439 = m.G0
	v441 = v439 - int32(16)
	m.G0 = v441
	v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v443 <= int64(0) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v479 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v479) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L107
	}
L98:
	;
	m.G0 = v441 + int32(16)
	goto L97
L99:
	;
	v447 = base.I64_div_u_s(v443, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 8))) = v447
	v451 = v447*int64(3294967296) + v443
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 8, 4))) = uint32(v451)
	v453 = m.G1
	goto L100
L100:
	;
	v459 = F_clock_nanosleep(m, v441)
	mBase = m.M
	if v459 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	goto L98
L102:
	;
	v460 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 4))) = v459
	v464 = int32(-1)
	goto L104
L103:
	;
	v464 = int32(0)
	goto L104
L104:
	;
	if v464 != int32(-1) {
		goto L98
	} else {
		goto L105
	}
L105:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4)))
	if v467 == int32(27) {
		goto L100
	} else {
		goto L106
	}
L106:
	;
	goto L101
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v490 = m.G0
	v492 = v490 - int32(16)
	m.G0 = v492
	v494 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v494 <= int64(0) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v530 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v530) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L118
	}
L109:
	;
	m.G0 = v492 + int32(16)
	goto L108
L110:
	;
	v498 = base.I64_div_u_s(v494, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 8))) = v498
	v502 = v498*int64(3294967296) + v494
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 8, 4))) = uint32(v502)
	v504 = m.G1
	goto L111
L111:
	;
	v510 = F_clock_nanosleep(m, v492)
	mBase = m.M
	if v510 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L109
L113:
	;
	v511 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4))) = v510
	v515 = int32(-1)
	goto L115
L114:
	;
	v515 = int32(0)
	goto L115
L115:
	;
	if v515 != int32(-1) {
		goto L109
	} else {
		goto L116
	}
L116:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	if v518 == int32(27) {
		goto L111
	} else {
		goto L117
	}
L117:
	;
	goto L112
L118:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v541 = m.G0
	v543 = v541 - int32(16)
	m.G0 = v543
	v545 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v545 <= int64(0) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v581 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v581) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L129
	}
L120:
	;
	m.G0 = v543 + int32(16)
	goto L119
L121:
	;
	v549 = base.I64_div_u_s(v545, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 8))) = v549
	v553 = v549*int64(3294967296) + v545
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 8, 4))) = uint32(v553)
	v555 = m.G1
	goto L122
L122:
	;
	v561 = F_clock_nanosleep(m, v543)
	mBase = m.M
	if v561 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	goto L120
L124:
	;
	v562 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4))) = v561
	v566 = int32(-1)
	goto L126
L125:
	;
	v566 = int32(0)
	goto L126
L126:
	;
	if v566 != int32(-1) {
		goto L120
	} else {
		goto L127
	}
L127:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	if v569 == int32(27) {
		goto L122
	} else {
		goto L128
	}
L128:
	;
	goto L123
L129:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v592 = m.G0
	v594 = v592 - int32(16)
	m.G0 = v594
	v596 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v596 <= int64(0) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v632 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v632) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L140
	}
L131:
	;
	m.G0 = v594 + int32(16)
	goto L130
L132:
	;
	v600 = base.I64_div_u_s(v596, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 8))) = v600
	v604 = v600*int64(3294967296) + v596
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 8, 4))) = uint32(v604)
	v606 = m.G1
	goto L133
L133:
	;
	v612 = F_clock_nanosleep(m, v594)
	mBase = m.M
	if v612 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	goto L131
L135:
	;
	v613 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = v612
	v617 = int32(-1)
	goto L137
L136:
	;
	v617 = int32(0)
	goto L137
L137:
	;
	if v617 != int32(-1) {
		goto L131
	} else {
		goto L138
	}
L138:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	if v620 == int32(27) {
		goto L133
	} else {
		goto L139
	}
L139:
	;
	goto L134
L140:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v643 = m.G0
	v645 = v643 - int32(16)
	m.G0 = v645
	v647 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v647 <= int64(0) {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v683 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(v683) < base.Ui32(int32(2)) {
		v739 = v17
		goto L7
	} else {
		goto L151
	}
L142:
	;
	m.G0 = v645 + int32(16)
	goto L141
L143:
	;
	v651 = base.I64_div_u_s(v647, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 8))) = v651
	v655 = v651*int64(3294967296) + v647
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 8, 4))) = uint32(v655)
	v657 = m.G1
	goto L144
L144:
	;
	v663 = F_clock_nanosleep(m, v645)
	mBase = m.M
	if v663 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	goto L142
L146:
	;
	v664 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 4))) = v663
	v668 = int32(-1)
	goto L148
L147:
	;
	v668 = int32(0)
	goto L148
L148:
	;
	if v668 != int32(-1) {
		goto L142
	} else {
		goto L149
	}
L149:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 4)))
	if v671 == int32(27) {
		goto L144
	} else {
		goto L150
	}
L150:
	;
	goto L145
L151:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(50000000)
	v694 = m.G0
	v696 = v694 - int32(16)
	m.G0 = v696
	v698 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(8))), 0, 8)))
	if v698 <= int64(0) {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v735 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v11, int32(352), 4)))))
	if base.Ui32(int32(1)) < base.Ui32(v735) {
		goto L162
	} else {
		goto L163
	}
L153:
	;
	m.G0 = v696 + int32(16)
	goto L152
L154:
	;
	v702 = base.I64_div_u_s(v698, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 8))) = v702
	v706 = v702*int64(3294967296) + v698
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 8, 4))) = uint32(v706)
	v708 = m.G1
	goto L155
L155:
	;
	v714 = F_clock_nanosleep(m, v696)
	mBase = m.M
	if v714 != 0 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	goto L153
L157:
	;
	v715 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4))) = v714
	v719 = int32(-1)
	goto L159
L158:
	;
	v719 = int32(0)
	goto L159
L159:
	;
	if v719 != int32(-1) {
		goto L153
	} else {
		goto L160
	}
L160:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	if v722 == int32(27) {
		goto L155
	} else {
		goto L161
	}
L161:
	;
	goto L156
L162:
	;
	v738 = int32(33)
	goto L164
L163:
	;
	v738 = v17
	goto L164
L164:
	;
	v739 = v738
	goto L7
}
func F__ZL14log_parse_file9page_id_tbhPKhj(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v124 int64
	_ = v124
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v153 int64
	_ = v153
	var v156 int64
	_ = v156
	var v161 int64
	_ = v161
	var v166 int32
	_ = v166
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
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
	var v210 int32
	_ = v210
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
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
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
	var v544 int64
	_ = v544
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int64
	_ = v557
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v575 int64
	_ = v575
	var v582 int64
	_ = v582
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v595 int64
	_ = v595
	var v597 int32
	_ = v597
	var v599 int64
	_ = v599
	var v601 int32
	_ = v601
	var v603 int64
	_ = v603
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int64
	_ = v644
	var v645 int64
	_ = v645
	var v647 int64
	_ = v647
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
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
	var v680 int32
	_ = v680
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v703 int64
	_ = v703
	var v705 int64
	_ = v705
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v719 int64
	_ = v719
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v746 int32
	_ = v746
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v762 int32
	_ = v762
	var v765 int64
	_ = v765
	var v769 int32
	_ = v769
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v788 int64
	_ = v788
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v820 int32
	_ = v820
	var v824 int32
	_ = v824
	var v827 int64
	_ = v827
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v851 int32
	_ = v851
	var v852 int64
	_ = v852
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v899 int32
	_ = v899
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v918 int32
	_ = v918
	var v933 int32
	_ = v933
	v6 = int32(0)
	v15 = m.G0
	v17 = v15 + int32(-64)
	m.G0 = v17
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737216, 0, 8)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	if base.Ui64(v22) < base.Ui64(v20) {
		v918 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 - int32(-64)
	return v918
L2:
	;
	if l4 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v911 = F__ZL20log_record_corruptedv(m)
	mBase = m.M
	v912 = m.ExcPending
	if v912 != 0 {
		goto L40
	} else {
		goto L237
	}
L4:
	;
	if l0 != int64(0) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if base.I32_wrap_i64(l0) != 0 {
		goto L3
	} else {
		goto L9
	}
L7:
	;
	if l2 == int32(242) {
		v918 = v6
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	v32 = l2 & int32(240)
	v33 = int32(4)
	v34 = int32(base.Ui32(v32) >> (uint(v33) % 32))
	if base.Ui32(v33) <= base.Ui32(v34-int32(8)) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	if v34 != int32(15) {
		goto L3
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if l0 == int64(0) {
		goto L3
	} else {
		goto L44
	}
L13:
	;
	if l0 != int64(0) {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+l4)), 0, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v44) {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	if l4 != int32(8) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32(int32(65536)) < base.Ui32(l4) {
		goto L3
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	if v80 == int64(0) {
		v918 = v6
		goto L1
	} else {
		goto L30
	}
L19:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	v53 = int32(0)
	if l4 == v53 {
		v77 = v53
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v77 != 0 {
		goto L3
	} else {
		goto L29
	}
L21:
	;
	goto L20
L22:
	;
	v58 = l3
	v59 = v52
	v60 = l4
	goto L23
L23:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v64 == v65 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v77 = v64 - v65
	goto L21
L25:
	;
	v67 = int32(1)
	v72 = v60 - v67
	if v72 != 0 {
		v58 = v58 + v67
		v59 = v59 + v67
		v60 = v72
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v77 = v53
	goto L21
L29:
	;
	v918 = v6
	goto L1
L30:
	;
	v83 = int64(56)
	v85 = int64(65280)
	v87 = int64(40)
	v90 = int64(16711680)
	v92 = int64(24)
	v94 = int64(4278190080)
	v96 = int64(8)
	v117 = v80<<(uint(v83)%64) | v80&v85<<(uint(v87)%64) | (v80&v90<<(uint(v92)%64) | v80&v94<<(uint(v96)%64)) | (int64(base.Ui64(v80)>>(uint(v96)%64))&v94 | int64(base.Ui64(v80)>>(uint(v92)%64))&v90 | (int64(base.Ui64(v80)>>(uint(v87)%64))&v85 | int64(base.Ui64(v80)>>(uint(v83)%64))))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742792, 0, 4)))
	if v119 == int32(2) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v124 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-48))), 0, 8))) = v128
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737224, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = v117
	if v131 == int64(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v153 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	if v117 != v153 {
		v918 = v6
		goto L1
	} else {
		goto L42
	}
L34:
	;
	v138 = int32(8695293)
	goto L36
L35:
	;
	v138 = int32(8694418)
	goto L36
L36:
	;
	if v117 != v124 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v140 = int32(8679808)
	goto L39
L38:
	;
	v140 = v138
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v140
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v145 = F_fprintf(m, v143, int32(8930276), v17)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	return int32(0)
L41:
	;
	goto L33
L42:
	;
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737224, 0, 8)))
	if v156 != int64(0) {
		v918 = v6
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737224, 0, 8))) = v161
	v918 = int32(2)
	goto L1
L44:
	;
	v166 = int32(0)
	if l3&int32(3) == v166 {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	if base.B2i32(v313 == int32(0))^base.B2i32(v32 != int32(160)) != 0 {
		goto L3
	} else {
		goto L79
	}
L46:
	;
	v313 = int32(0)
	goto L45
L47:
	;
	v291 = v283
	v292 = v284
	goto L73
L48:
	;
	if v238 == int32(0) {
		goto L46
	} else {
		goto L64
	}
L49:
	;
	v236 = l3
	v237 = l4
	v238 = base.B2i32(l4 != v166)
	goto L48
L50:
	;
	if l4 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v178 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v283 = l3
	v284 = l4
	goto L47
L53:
	;
	goto L54
L54:
	;
	v182 = int32(1)
	v183 = l4 - v182
	v184 = int32(0)
	v185 = base.B2i32(v183 != v184)
	v187 = l3 + v182
	if v187&int32(3) == v184 {
		v236 = v187
		v237 = v183
		v238 = v185
		goto L48
	} else {
		goto L55
	}
L55:
	;
	if v183 == int32(0) {
		v236 = v187
		v237 = v183
		v238 = v185
		goto L48
	} else {
		goto L56
	}
L56:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	if v194 == int32(0) {
		v283 = v187
		v284 = v183
		goto L47
	} else {
		goto L57
	}
L57:
	;
	v198 = int32(2)
	v199 = l4 - v198
	v200 = int32(0)
	v201 = base.B2i32(v199 != v200)
	v203 = l3 + v198
	if v203&int32(3) == v200 {
		v236 = v203
		v237 = v199
		v238 = v201
		goto L48
	} else {
		goto L58
	}
L58:
	;
	if v199 == int32(0) {
		v236 = v203
		v237 = v199
		v238 = v201
		goto L48
	} else {
		goto L59
	}
L59:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
	if v210 == int32(0) {
		v283 = v203
		v284 = v199
		goto L47
	} else {
		goto L60
	}
L60:
	;
	v214 = int32(3)
	v215 = l4 - v214
	v216 = int32(0)
	v217 = base.B2i32(v215 != v216)
	v219 = l3 + v214
	if v219&v214 == v216 {
		v236 = v219
		v237 = v215
		v238 = v217
		goto L48
	} else {
		goto L61
	}
L61:
	;
	if v215 == int32(0) {
		v236 = v219
		v237 = v215
		v238 = v217
		goto L48
	} else {
		goto L62
	}
L62:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	if v226 == int32(0) {
		v283 = v219
		v284 = v215
		goto L47
	} else {
		goto L63
	}
L63:
	;
	v230 = int32(4)
	v233 = l4 - v230
	v236 = l3 + v230
	v237 = v233
	v238 = base.B2i32(v233 != int32(0))
	goto L48
L64:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
	if v241 == int32(0) {
		v275 = v236
		v276 = v237
		goto L65
	} else {
		goto L66
	}
L65:
	;
	if v276 == int32(0) {
		goto L46
	} else {
		goto L72
	}
L66:
	;
	if base.Ui32(v237) < base.Ui32(int32(4)) {
		v275 = v236
		v276 = v237
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v254 = v236
	v255 = v237
	goto L68
L68:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v259 = v258 ^ int32(0)
	v262 = int32(-2139062144)
	if (int32(16843008)-v259|v259)&v262 != v262 {
		v283 = v254
		v284 = v255
		goto L47
	} else {
		goto L70
	}
L69:
	;
	v275 = v267
	v276 = v269
	goto L65
L70:
	;
	v266 = int32(4)
	v267 = v254 + v266
	v269 = v255 - v266
	if base.Ui32(int32(3)) < base.Ui32(v269) {
		v254 = v267
		v255 = v269
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v283 = v275
	v284 = v276
	goto L47
L73:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))))
	if int32(0) == v294 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L46
L75:
	;
	v313 = v291
	goto L45
L76:
	;
	goto L77
L77:
	;
	v296 = int32(1)
	v299 = v292 - v296
	if v299 != 0 {
		v291 = v291 + v296
		v292 = v299
		goto L73
	} else {
		goto L78
	}
L78:
	;
	goto L74
L79:
	;
	v319 = l3 + l4
	if v313 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v322 = v313 + int32(1)
	v323 = int32(0)
	v324 = v319 - v322
	if v322&int32(3) == v323 {
		goto L87
	} else {
		goto L88
	}
L81:
	;
	v481 = int32(0)
	goto L82
L82:
	;
	v486 = base.I32_wrap_i64(int64(base.Ui64(l0) >> (uint(int64(32)) % 64)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(v488-int32(1)) < base.Ui32(v486) {
		goto L120
	} else {
		goto L121
	}
L83:
	;
	if v324 < int32(4) {
		goto L3
	} else {
		goto L117
	}
L84:
	;
	v471 = int32(0)
	goto L83
L85:
	;
	v449 = v441
	v450 = v442
	goto L111
L86:
	;
	if v396 == int32(0) {
		goto L84
	} else {
		goto L102
	}
L87:
	;
	v394 = v322
	v395 = v324
	v396 = base.B2i32(v324 != v323)
	goto L86
L88:
	;
	if v324 == int32(0) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	if v336 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v441 = v322
	v442 = v324
	goto L85
L91:
	;
	goto L92
L92:
	;
	v341 = v324 - int32(1)
	v342 = int32(0)
	v343 = base.B2i32(v341 != v342)
	v345 = v313 + int32(2)
	if v345&int32(3) == v342 {
		v394 = v345
		v395 = v341
		v396 = v343
		goto L86
	} else {
		goto L93
	}
L93:
	;
	if v341 == int32(0) {
		v394 = v345
		v395 = v341
		v396 = v343
		goto L86
	} else {
		goto L94
	}
L94:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	if v352 == int32(0) {
		v441 = v345
		v442 = v341
		goto L85
	} else {
		goto L95
	}
L95:
	;
	v357 = v324 - int32(2)
	v358 = int32(0)
	v359 = base.B2i32(v357 != v358)
	v933 = int32(3)
	v361 = v313 + v933
	if v361&v933 == v358 {
		v394 = v361
		v395 = v357
		v396 = v359
		goto L86
	} else {
		goto L96
	}
L96:
	;
	if v357 == int32(0) {
		v394 = v361
		v395 = v357
		v396 = v359
		goto L86
	} else {
		goto L97
	}
L97:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))))
	if v368 == int32(0) {
		v441 = v361
		v442 = v357
		goto L85
	} else {
		goto L98
	}
L98:
	;
	v372 = int32(3)
	v373 = v324 - v372
	v374 = int32(0)
	v375 = base.B2i32(v373 != v374)
	v377 = v313 + int32(4)
	if v377&v372 == v374 {
		v394 = v377
		v395 = v373
		v396 = v375
		goto L86
	} else {
		goto L99
	}
L99:
	;
	if v373 == int32(0) {
		v394 = v377
		v395 = v373
		v396 = v375
		goto L86
	} else {
		goto L100
	}
L100:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
	if v384 == int32(0) {
		v441 = v377
		v442 = v373
		goto L85
	} else {
		goto L101
	}
L101:
	;
	v391 = v324 - int32(4)
	v394 = v313 + int32(5)
	v395 = v391
	v396 = base.B2i32(v391 != int32(0))
	goto L86
L102:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	if v399 == int32(0) {
		v433 = v394
		v434 = v395
		goto L103
	} else {
		goto L104
	}
L103:
	;
	if v434 == int32(0) {
		goto L84
	} else {
		goto L110
	}
L104:
	;
	if base.Ui32(v395) < base.Ui32(int32(4)) {
		v433 = v394
		v434 = v395
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v412 = v394
	v413 = v395
	goto L106
L106:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	v417 = v416 ^ int32(0)
	v420 = int32(-2139062144)
	if (int32(16843008)-v417|v417)&v420 != v420 {
		v441 = v412
		v442 = v413
		goto L85
	} else {
		goto L108
	}
L107:
	;
	v433 = v425
	v434 = v427
	goto L103
L108:
	;
	v424 = int32(4)
	v425 = v412 + v424
	v427 = v413 - v424
	if base.Ui32(int32(3)) < base.Ui32(v427) {
		v412 = v425
		v413 = v427
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	v441 = v433
	v442 = v434
	goto L85
L111:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))))
	if int32(0) == v452 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L84
L113:
	;
	v471 = v449
	goto L83
L114:
	;
	goto L115
L115:
	;
	v454 = int32(1)
	v457 = v450 - v454
	if v457 != 0 {
		v449 = v449 + v454
		v450 = v457
		goto L111
	} else {
		goto L116
	}
L116:
	;
	goto L112
L117:
	;
	if v471 != 0 {
		goto L3
	} else {
		goto L118
	}
L118:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319-int32(4))), 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739524, 0, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	if v476 != v479 {
		goto L3
	} else {
		goto L119
	}
L119:
	;
	v481 = v322
	goto L82
L120:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if base.Ui32(v486) < base.Ui32(v493+v488) {
		goto L3
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	if v313 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	goto L122
L124:
	;
	v496 = v313
	goto L126
L125:
	;
	v496 = v319
	goto L126
L126:
	;
	v497 = v496 - l3
	if v497 < int32(4) {
		goto L3
	} else {
		goto L127
	}
L127:
	;
	v501 = v496 - int32(4)
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739524, 0, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	if v502 != v505 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739536, 0, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4)))
	if v507 != v510 {
		goto L3
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v512 = int32(0)
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616612, 0, 1))))
	if v514 == v512 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	goto L130
L132:
	;
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v518 != 0 {
		v918 = v512
		goto L1
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	if v313 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	goto L134
L136:
	;
	v520 = v319
	goto L138
L137:
	;
	v520 = int32(0)
	goto L138
L138:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	if v522&int32(-5) == int32(2) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616652, 0, 4)))
	if v528 == int32(0) {
		v918 = v512
		goto L1
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	if v481 != 0 {
		goto L147
	} else {
		goto L148
	}
L142:
	;
	if v481 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v533 = v520 - v481
	goto L145
L144:
	;
	v533 = int32(0)
	goto L145
L145:
	;
	m.T0[v528].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v486, v32, l3, v497, v481, v533)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L40
	} else {
		goto L146
	}
L146:
	;
	v918 = v512
	goto L1
L147:
	;
	v537 = int32(176)
	goto L149
L148:
	;
	v537 = v32
	goto L149
L149:
	;
	v538 = F__ZL16fil_name_processPKcmj12mfile_type_tb(m, l3, v497, v486, v537, l1)
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L40
	} else {
		goto L150
	}
L150:
	;
	if v481 != 0 {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	v899 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737181, 0, 1))))
	v918 = v899 << (uint(int32(1)) % 32) & int32(2)
	goto L1
L152:
	;
	goto L171
L153:
	;
	v540 = v520 - v481
	v541 = F__ZL16fil_name_processPKcmj12mfile_type_tb(m, v481, v540, v486, v32, l1)
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L40
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	if int32(-113) < base.I32_extend8_s(l2) {
		goto L151
	} else {
		goto L170
	}
L156:
	;
	v544 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737224, 0, 8)))
	if v544 == int64(0) {
		goto L151
	} else {
		goto L157
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v486
	v550 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100EPKcm(m, v15+int32(-24), l3, v497)
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L40
	} else {
		goto L158
	}
L158:
	;
	goto L159
L159:
	;
	v554 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100EPKcm(m, v15+int32(-12), v481, v540)
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v556 = int32(m.ExcTag)
	v557 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v560 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 51, 1))))
	if v560 < int32(0) {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	goto L152
L163:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4)))
	if v564 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	goto L165
L165:
	;
	{
		m.ExcTag = uint32(v556)
		m.ExcVals[0] = uint64(v557)
		m.ExcPending = 1
	}
	goto L40
L166:
	;
	goto L165
L167:
	;
	F_dlfree(m, v564)
	mBase = m.M
	goto L166
L168:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v568 == int32(0) {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v572 = F_malloc_usable_size(m, v564)
	mBase = m.M
	v575 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v572))
	goto L167
L170:
	;
	v582 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737208, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 24, 8))) = v582
	goto L151
L171:
	;
	v585 = v15 + int32(-28)
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616632, 0, 4)))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616636, 0, 4)))
	if base.Ui32(v587) < base.Ui32(v589) {
		goto L175
	} else {
		goto L176
	}
L172:
	;
	v871 = v15 + int32(-28)
	v872 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 27, 1))))
	if v872 < int32(0) {
		goto L231
	} else {
		goto L232
	}
L173:
	;
	v851 = int32(m.ExcTag)
	v852 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v856 = v15 + int32(-28)
	v857 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 27, 1))))
	if v857 < int32(0) {
		goto L224
	} else {
		goto L225
	}
L174:
	;
	goto L172
L175:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 4))) = v591
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 12, 4))) = v593
	v595 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 4, 8))) = v595
	v597 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 12, 4))) = v597
	v599 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 4, 8))) = v599
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 24, 4))) = v601
	v603 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 8))) = v603
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 16, 8))) = v599
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 24, 4))) = v597
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616632, 0, 4))) = v587 + int32(28)
	goto L174
L176:
	;
	goto L177
L177:
	;
	v613 = int32(27616632)
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616632, 0, 4)))
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616628, 0, 4)))
	v618 = v615 - v617
	v620 = base.I32_div_s(v618, int32(28))
	v622 = v620 + int32(1)
	if base.Ui32(v622) < base.Ui32(int32(153391690)) {
		goto L180
	} else {
		goto L181
	}
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616632, 0, 4))) = v675
	goto L174
L179:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v832 = m.ExcPending
	if v832 != 0 {
		goto L173
	} else {
		goto L222
	}
L180:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616636, 0, 4)))
	v630 = base.I32_div_s(v627-v617, int32(28))
	v632 = v630 << (uint(int32(1)) % 32)
	if base.Ui32(v622) < base.Ui32(v632) {
		goto L183
	} else {
		goto L184
	}
L181:
	;
	goto L182
L182:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v830 = m.ExcPending
	if v830 != 0 {
		goto L173
	} else {
		goto L221
	}
L183:
	;
	v634 = v632
	goto L185
L184:
	;
	v634 = v622
	goto L185
L185:
	;
	if base.Ui32(int32(76695844)) <= base.Ui32(v630) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v637 = int32(153391689)
	goto L188
L187:
	;
	v637 = v634
	goto L188
L188:
	;
	if base.Ui32(int32(153391690)) <= base.Ui32(v637) {
		goto L179
	} else {
		goto L189
	}
L189:
	;
	v641 = v637 * int32(28)
	v642 = F__Znwm(m, v641)
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L173
	} else {
		goto L190
	}
L190:
	;
	v644 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 16, 8)))
	v645 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 16, 8))) = v645
	v647 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 4, 8))) = v645
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 12, 4)))
	v651 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 12, 4))) = v651
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 24, 4))) = v651
	v656 = v642 + v618
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 4))) = v657
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 4, 8))) = v647
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 12, 4))) = v650
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 16, 8))) = v644
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 24, 4))) = v653
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616632, 0, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616628, 0, 4)))
	v670 = base.I32_div_s(v665-v667, int32(-28))
	v671 = int32(28)
	v673 = v656 + v670*v671
	v675 = v656 + v671
	if v667 != v665 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v678 = v673
	v680 = v667
	goto L194
L192:
	;
	v797 = v667
	goto L193
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616632, 0, 4))) = v675
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616628, 0, 4))) = v673
	v813 = int32(27616636)
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616636, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616636, 0, 4))) = v642 + v641
	if v797 != 0 {
		goto L214
	} else {
		goto L215
	}
L194:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 4))) = v691
	v693 = int32(12)
	v696 = v680 + v693
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+v693)), 0, 4))) = v697
	v699 = int32(4)
	v702 = v680 + v699
	v703 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+v699)), 0, 8))) = v703
	v705 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 8))) = v705
	v707 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4))) = v707
	v709 = int32(24)
	v712 = v680 + v709
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+v709)), 0, 4))) = v713
	v715 = int32(16)
	v718 = v680 + v715
	v719 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+v715)), 0, 8))) = v719
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 8))) = v705
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 4))) = v707
	v725 = int32(28)
	v728 = v680 + v725
	if v728 != v665 {
		v678 = v678 + v725
		v680 = v728
		goto L194
	} else {
		goto L196
	}
L195:
	;
	v732 = v667
	goto L197
L196:
	;
	goto L195
L197:
	;
	v746 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732+int32(27))), 0, 1))))
	if v746 < int32(0) {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616628, 0, 4)))
	v797 = v794
	goto L193
L199:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732+int32(24))), 0, 4)))
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732+int32(16))), 0, 4)))
	if v754 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L200:
	;
	goto L201
L201:
	;
	v769 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732+int32(15))), 0, 1))))
	if v769 < int32(0) {
		goto L206
	} else {
		goto L207
	}
L202:
	;
	goto L201
L203:
	;
	F_dlfree(m, v754)
	mBase = m.M
	goto L202
L204:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v758 == int32(0) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	v762 = F_malloc_usable_size(m, v754)
	mBase = m.M
	v765 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v762))
	goto L203
L206:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732+int32(12))), 0, 4)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732+int32(4))), 0, 4)))
	if v777 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L207:
	;
	goto L208
L208:
	;
	v791 = v732 + int32(28)
	if v791 != v665 {
		v732 = v791
		goto L197
	} else {
		goto L213
	}
L209:
	;
	goto L208
L210:
	;
	F_dlfree(m, v777)
	mBase = m.M
	goto L209
L211:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v781 == int32(0) {
		goto L210
	} else {
		goto L212
	}
L212:
	;
	v785 = F_malloc_usable_size(m, v777)
	mBase = m.M
	v788 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v785))
	goto L210
L213:
	;
	goto L198
L214:
	;
	if v797 == int32(0) {
		goto L218
	} else {
		goto L219
	}
L215:
	;
	goto L216
L216:
	;
	goto L178
L217:
	;
	goto L216
L218:
	;
	F_dlfree(m, v797)
	mBase = m.M
	goto L217
L219:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v820 == int32(0) {
		goto L218
	} else {
		goto L220
	}
L220:
	;
	v824 = F_malloc_usable_size(m, v797)
	mBase = m.M
	v827 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v824))
	goto L218
L221:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L222:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L223:
	;
	{
		m.ExcTag = uint32(v851)
		m.ExcVals[0] = uint64(v852)
		m.ExcPending = 1
	}
	goto L40
L224:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 24, 4)))
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 16, 4)))
	F___wrap_free(m, v861)
	mBase = m.M
	goto L226
L225:
	;
	goto L226
L226:
	;
	v863 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 15, 1))))
	if v863 < int32(0) {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 12, 4)))
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 4, 4)))
	F___wrap_free(m, v867)
	mBase = m.M
	goto L229
L228:
	;
	goto L229
L229:
	;
	goto L223
L230:
	;
	goto L151
L231:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 24, 4)))
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 16, 4)))
	F___wrap_free(m, v876)
	mBase = m.M
	goto L233
L232:
	;
	goto L233
L233:
	;
	v878 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 15, 1))))
	if v878 < int32(0) {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 12, 4)))
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 4, 4)))
	F___wrap_free(m, v882)
	mBase = m.M
	goto L236
L235:
	;
	goto L236
L236:
	;
	goto L230
L237:
	;
	v918 = v911
	goto L1
}
func F__ZL14show_starttimeP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(3)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396248, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v9 - v11
	return int32(0)
}
func F__ZL14spike_blockingP6st_viocPc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v4)
	v6 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 1))) = uint8(base.B2i32(l1 != v6))
	return v6
}
func F__ZL14tina_done_funcPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	F_my_hash_free(m, int32(27748228))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748200, 0, 4)))
		return int32(0)
	}
}
