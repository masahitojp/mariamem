package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL22add_column_list_valuesP6StringP14partition_infoP10p_elem_valP14HA_CREATE_INFOP10Alter_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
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
	var v121 int32
	_ = v121
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int64
	_ = v139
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
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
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
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v236 int32
	_ = v236
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	v6 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 316, 4)))
	if v27 != int32(3) {
		v44 = v6
		v45 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v25 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 268, 4)))
	if base.Ui32(v31) < base.Ui32(int32(2)) {
		v44 = v6
		v45 = int32(0)
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v34 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 13, 1))) = uint8(v34)
	v36 = int32(1)
	v40 = F__ZN6String6appendEPKcm(m, l0, v23+int32(13), v36)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v44 = v36
	v45 = v40
	goto L1
L6:
	;
	m.G0 = v23 + int32(16)
	return v299
L7:
	;
	v50 = int32(0)
	v59 = v50
	v60 = v45
	v66 = l1 + int32(40)
	goto L10
L8:
	;
	v269 = v45
	goto L9
L9:
	;
	if v44 == int32(0) {
		v299 = v269
		goto L6
	} else {
		goto L56
	}
L10:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v79 = v76 + v59*int32(20)
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 1))))
	if v80 == int32(1) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v269 = v260
	goto L9
L12:
	;
	if v59 != v25-int32(1) {
		goto L51
	} else {
		goto L52
	}
L13:
	;
	v85 = F__ZN6String6appendEPKcm(m, l0, int32(8773136), int32(8))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L4
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 17, 1))))
	if v88 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v236 = v85 + v60
	goto L12
L17:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786552, 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786556, 0, 4)))
	v95 = F__ZN6String6appendEPKcm(m, l0, v92, v94)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L4
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 74, 1))))
	if v99 == int32(1) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v236 = v95 + v60
	goto L12
L21:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786552, 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786556, 0, 4)))
	v106 = F__ZN6String6appendEPKcm(m, l0, v103, v105)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L4
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if l3 != 0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	v236 = v106 + v60
	goto L12
L25:
	;
	v299 = int32(1)
	goto L6
L26:
	;
	v206 = int32(0)
	F_my_error(m, int32(1488), v206, v206)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L4
	} else {
		goto L50
	}
L27:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 160, 4)))
	v201 = m.T0[v200].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v185, l0, v98, v198, base.B2i32(l4 != v50))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L4
	} else {
		goto L48
	}
L28:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 312, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	if v110 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v59<<(uint(int32(2))%32))), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 236, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v163)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L4
	} else {
		goto L44
	}
L31:
	;
	v111 = F_strlen(m, v110)
	mBase = m.M
	v113 = v111
	goto L33
L32:
	;
	v113 = int32(0)
	goto L33
L33:
	;
	v121 = l4 - int32(-64)
	goto L34
L34:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	if v135 == int32(0) {
		goto L26
	} else {
		goto L36
	}
L35:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 156, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32, int32, int32) int32)(m, v150, v135+int32(40), v98)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L4
	} else {
		goto L39
	}
L36:
	;
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 40, 8)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	v148 = m.T0[v147].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v139), base.I32_wrap_i64(int64(base.Ui64(v139)>>(uint(int64(32))%64))), v110, v113, int32(0))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	if v148 != 0 {
		v121 = v134
		goto L34
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	if v155 != 0 {
		goto L25
	} else {
		goto L40
	}
L40:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 24, 4)))
	if v157 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v158 = v157
	goto L43
L42:
	;
	v158 = v109
	goto L43
L43:
	;
	v185 = v150
	v198 = v158
	goto L27
L44:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 156, 4)))
	v172 = m.T0[v171].(func(*base.Module, int32, int32, int32) int32)(m, v166, v163+int32(24), v98)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L4
	} else {
		goto L45
	}
L45:
	;
	if v172 != 0 {
		goto L25
	} else {
		goto L46
	}
L46:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 444, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32) int32)(m, v163)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L4
	} else {
		goto L47
	}
L47:
	;
	v185 = v166
	v198 = v176
	goto L27
L48:
	;
	if v201 == int32(0) {
		v236 = v60
		goto L12
	} else {
		goto L49
	}
L49:
	;
	goto L25
L50:
	;
	goto L25
L51:
	;
	v252 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 14, 1))) = uint8(v252)
	v257 = F__ZN6String6appendEPKcm(m, l0, v23+int32(14), int32(1))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L4
	} else {
		goto L54
	}
L52:
	;
	v260 = v236
	goto L53
L53:
	;
	v262 = v59 + int32(1)
	if v262 != v25 {
		v59 = v262
		v60 = v260
		v66 = v75
		goto L10
	} else {
		goto L55
	}
L54:
	;
	v260 = v257 + v236
	goto L53
L55:
	;
	goto L11
L56:
	;
	v286 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 15, 1))) = uint8(v286)
	v291 = F__ZN6String6appendEPKcm(m, l0, v23+int32(15), int32(1))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L4
	} else {
		goto L57
	}
L57:
	;
	v299 = v291 + v269
	goto L6
}
func F__ZL22buffer_pool_load_abortP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v5 == int32(0) {
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
		if v9 != 0 {
		} else {
			v11 = F___pthread_mutex_unlock(m, int32(27406416))
			mBase = m.M
			v13 = int32(1)
			base.AtomicStore32_8(m, int32(27619334), int32(0), v13)
			v17 = F___pthread_mutex_lock(m, int32(27406416))
			mBase = m.M
		}
	}
	return
}
func F__ZL22fil_node_open_file_lowP10fil_node_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int64
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int64
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v309 int32
	_ = v309
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	v13 = l0 + int32(4)
	goto L3
L1:
	;
	m.G0 = v10 + int32(160)
	return v309
L2:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 32, 4)))
	if v114 != 0 {
		v123 = v113
		goto L34
	} else {
		goto L35
	}
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v25&int32(32) != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v79 = v10 + int32(16)
	base.MemoryFill(m, v79, int32(0), int32(140))
	v85 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v79)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L11
	} else {
		goto L25
	}
L5:
	;
	v28 = int32(5)
	goto L7
L6:
	;
	v28 = int32(1)
	goto L7
L7:
	;
	if v25&int32(16) != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v31 = int32(3)
	goto L10
L9:
	;
	v31 = v28
	goto L10
L10:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	v39 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v21, v31, int32(100), base.B2i32(v34 != int32(0)), v10+int32(12))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v39
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))))
	if base.B2i32(v44 == int32(1))&base.B2i32(v39 != int32(-1)) != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v50&int32(32) != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v54 = int32(0)
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	v62 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v53, v54, int32(100), base.B2i32(v57 != v54), v10+int32(12))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v70 = F__Z22os_file_get_last_errorbb(m, int32(1), int32(0))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L11
	} else {
		goto L19
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v62
	if v62 != int32(-1) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	if v70 == int32(133) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v76 = F__ZN11fil_space_t12try_to_closeEPS_b(m, int32(0), int32(1))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L11
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	goto L4
L23:
	;
	if v76 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8911911)
	goto L26
L26:
	;
	v91 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v85, v10+int32(156))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v109 = F__ZN2ib4warnD2Ev(m, v85)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L11
	} else {
		goto L33
	}
L28:
	;
	v102 = int32(m.ExcTag)
	v103 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v106 = F__ZN2ib4warnD2Ev(m, v85)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L11
	} else {
		goto L32
	}
L29:
	;
	v93 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v91, v13)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8863611)
	v99 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v93, v10+int32(156))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	{
		m.ExcTag = uint32(v102)
		m.ExcVals[0] = uint64(v103)
		m.ExcPending = 1
	}
	goto L11
L33:
	;
	v309 = int32(0)
	goto L1
L34:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 192, 4)))
	v133 = int32(base.Ui32(v124)>>(uint(int32(5))%32)) & (v124 << (uint(int32(27)) % 32) >> (uint(int32(31)) % 32)) & int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v133
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v135 != 0 {
		v212 = v123
		goto L41
	} else {
		goto L42
	}
L35:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v116 != 0 {
		v123 = v113
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18895532, 0, 1))))
	if v118 == int32(0) {
		v123 = v113
		goto L34
	} else {
		goto L37
	}
L37:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v123 = v122
	goto L34
L38:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v300 = F__Z18os_file_close_funci(m, v299)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L11
	} else {
		goto L85
	}
L39:
	;
	v251 = v10 + int32(16)
	base.MemoryFill(m, v251, int32(0), int32(140))
	v257 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v251)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L11
	} else {
		goto L74
	}
L40:
	;
	v248 = F__ZN2ib4warnD2Ev(m, v173)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L11
	} else {
		goto L73
	}
L41:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4)))
	if v214 != 0 {
		goto L67
	} else {
		goto L68
	}
L42:
	;
	v136 = F__ZN10fil_node_t10read_page0EPKhb(m, l0, l1, l2)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L11
	} else {
		goto L43
	}
L43:
	;
	if v136 == int32(0) {
		goto L38
	} else {
		goto L44
	}
L44:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 192, 1))))
	if v141&int32(16) == int32(0) {
		v212 = v140
		goto L41
	} else {
		goto L45
	}
L45:
	;
	switch v133 - int32(2) {
	case 0:
		goto L46
	case 1:
		goto L51
	case 2:
		goto L50
	case 3:
		goto L49
	case 4:
		goto L48
	case 5:
		goto L47
	default:
		v212 = v140
		goto L41
	}
L46:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622452, 0, 4)))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 12, 1))))
	if v209 == int32(0) {
		goto L39
	} else {
		goto L66
	}
L47:
	;
	v167 = v10 + int32(16)
	base.MemoryFill(m, v167, int32(0), int32(140))
	v173 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v167)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L11
	} else {
		goto L56
	}
L48:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622432, 0, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 1))))
	if v165 != 0 {
		v212 = v140
		goto L41
	} else {
		goto L55
	}
L49:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622408, 0, 4)))
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 32, 1))))
	if v160 == int32(0) {
		goto L39
	} else {
		goto L54
	}
L50:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622352, 0, 4)))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 1))))
	if v155 == int32(0) {
		goto L39
	} else {
		goto L53
	}
L51:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622368, 0, 4)))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 1))))
	if v150 == int32(0) {
		goto L39
	} else {
		goto L52
	}
L52:
	;
	v212 = v140
	goto L41
L53:
	;
	v212 = v140
	goto L41
L54:
	;
	v212 = v140
	goto L41
L55:
	;
	goto L39
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8912782)
	goto L57
L57:
	;
	v179 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v173, v10+int32(156))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v200 = int32(m.ExcTag)
	v201 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v204 = F__ZN2ib4warnD2Ev(m, v173)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L11
	} else {
		goto L65
	}
L60:
	;
	v181 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v179, v13)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8922255)
	v187 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v181, v10+int32(156))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8929048)
	v193 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v187, v10+int32(156))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L59
	} else {
		goto L63
	}
L63:
	;
	v197 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v193, v10+int32(12))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L59
	} else {
		goto L64
	}
L64:
	;
	goto L40
L65:
	;
	{
		m.ExcTag = uint32(v200)
		m.ExcVals[0] = uint64(v201)
		m.ExcPending = 1
	}
	goto L11
L66:
	;
	v212 = v140
	goto L41
L67:
	;
	v241 = int32(18741632)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741632, 0, 4)))
	v244 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741632, 0, 4))) = v243 + v244
	v309 = v244
	goto L1
L68:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741568, 0, 4)))
	if v216 == v212 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 20, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4))) = v218
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741568, 0, 4)))
	if v223 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v227 = v223 + int32(16)
	goto L72
L71:
	;
	v227 = int32(18741656)
	goto L72
L72:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4)))
	v231 = v212 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4))) = v231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4))) = v231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741568, 0, 4))) = v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4))) = v228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 20, 4))) = v229
	goto L67
L73:
	;
	goto L38
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8912782)
	goto L75
L75:
	;
	v263 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v257, v10+int32(156))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v294 = F__ZN2ib4warnD2Ev(m, v257)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L11
	} else {
		goto L84
	}
L77:
	;
	v287 = int32(m.ExcTag)
	v288 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v291 = F__ZN2ib4warnD2Ev(m, v257)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L11
	} else {
		goto L83
	}
L78:
	;
	v265 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v263, v13)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8922255)
	v271 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v265, v10+int32(156))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L77
	} else {
		goto L80
	}
L80:
	;
	v277 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v271, v133<<(uint(int32(2))%32)+int32(18755920))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L77
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8692368)
	v283 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v277, v10+int32(156))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L77
	} else {
		goto L82
	}
L82:
	;
	goto L76
L83:
	;
	{
		m.ExcTag = uint32(v287)
		m.ExcVals[0] = uint64(v288)
		m.ExcPending = 1
	}
	goto L11
L84:
	;
	goto L38
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(-1)
	v309 = int32(0)
	goto L1
}
func F__ZL22fts_query_union_doc_idP11fts_query_tyf(m *base.Module, l0 int32, l1 int64, l2 float32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int64
	_ = v44
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v67 int64
	_ = v67
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int64
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8))) = l1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(8))), 0, 4)))
	v25 = int32(-1)
	if v19 == v4 {
		v81 = v25
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v11 + int32(48)
	return
L2:
	;
	if int32(0) <= v91 {
		goto L1
	} else {
		goto L29
	}
L3:
	;
	v91 = v81
	goto L2
L4:
	;
	if v19 <= int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v57 != v58 {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	v57 = v19
	v58 = v4
	goto L5
L7:
	;
	goto L8
L8:
	;
	v33 = v19
	v34 = v4
	goto L9
L9:
	;
	v40 = (v33 + v34) >> (uint(int32(1)) % 32)
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v40<<(uint(int32(3))%32))), 0, 8)))
	if base.Ui64(v44) < base.Ui64(l1) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v57 = v51
	v58 = v52
	goto L5
L11:
	;
	if v52 < v51 {
		v33 = v51
		v34 = v52
		goto L9
	} else {
		goto L18
	}
L12:
	;
	v51 = v33
	v52 = v40 + int32(1)
	goto L11
L13:
	;
	goto L14
L14:
	;
	if base.Ui64(v44) <= base.Ui64(l1) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v91 = v40
	goto L2
L16:
	;
	goto L17
L17:
	;
	v51 = v40 - int32(1)
	v52 = v34
	goto L11
L18:
	;
	goto L10
L19:
	;
	if v58 != 0 {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	if v19 <= v58 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v57<<(uint(int32(3))%32))), 0, 8)))
	if v67 == l1 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v91 = v57
	goto L2
L23:
	;
	goto L24
L24:
	;
	if v57 == int32(0) {
		v81 = v25
		goto L3
	} else {
		goto L25
	}
L25:
	;
	goto L19
L26:
	;
	v74 = int32(0) - v58
	goto L28
L27:
	;
	v74 = int32(-1)
	goto L28
L28:
	;
	v81 = v74
	goto L3
L29:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v99 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v94, v11+int32(32), v11+int32(40))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return
L31:
	;
	if v99 == int32(0) {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = l2
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v104
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(24))), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4)))
	v115 = v113 + int32(8)
	if base.Ui32(v110) < base.Ui32(v115) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v118 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v106, int32(4))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L30
	} else {
		goto L36
	}
L34:
	;
	v125 = v107
	v126 = v115
	v127 = v113
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(36))), 0, 4))) = v126
	v131 = v125 + v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v131
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v142 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v137, v11+int32(32), v11+int32(8))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L30
	} else {
		goto L37
	}
L36:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(36))), 0, 4)))
	v125 = v118
	v126 = v122 + int32(8)
	v127 = v122
	goto L35
L37:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v144 + int32(48)
	goto L1
}
func F__ZL22innobase_commit_by_xidP5xid_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v3 != 0 {
		return int32(-7)
	} else {
		v6 = F__Z18trx_get_trx_by_xidPK5xid_t(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 == int32(0) {
				return int32(-4)
			} else {
				F__Z20trx_commit_for_mysqlP5trx_t(m, v6)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1456, 8))) = int64(0)
					v18 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1435, 1))) = uint8(v18)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1433, 2))) = uint16(v18)
					F__ZN5trx_t4freeEv(m, v6)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZL22mysql_sql_stmt_executeP3THDRK13Lex_ident_sysPKcbP13select_resultPP18Server_side_cursor(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v24 int32
	_ = v24
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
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
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v151 int32
	_ = v151
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v199 int64
	_ = v199
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int64
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int64
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int64
	_ = v257
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v319 int32
	_ = v319
	v7 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(112)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = int32(18521900)
	v19, v19__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(92), v19, v19__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 2))) = uint16(v7)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4))) = v24
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 8))) = v26
	goto L3
L1:
	;
	m.G0 = v14 + int32(112)
	return v319
L2:
	;
	v319 = int32(1)
	goto L1
L3:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v32 = F_my_hash_search(m, l0+int32(5336), v30, v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		v252 = v7
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	if v277 != 0 {
		goto L83
	} else {
		goto L84
	}
L5:
	;
	v256 = int32(m.ExcTag)
	v257 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	if v252&int32(1) != 0 {
		goto L74
	} else {
		goto L75
	}
L6:
	;
	if v32 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = base.I64_rotl(v36, int64(32))
	F_my_error(m, int32(1243), int32(0), v14)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		v252 = v7
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if l3 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L2
L11:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v144 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v144
	v147 = l0 + int32(184)
	if l0 != 0 {
		goto L41
	} else {
		goto L42
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 280, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4388, 4)))
	if v47 != v48 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if v92 != 0 {
		goto L29
	} else {
		goto L30
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = l2
	F_my_error(m, int32(1210), int32(0), v14+int32(32))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		v252 = v7
		goto L5
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v61 = v16 + int32(4380)
	goto L19
L18:
	;
	goto L2
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	if v71 == int32(0) {
		goto L11
	} else {
		goto L21
	}
L20:
	;
	goto L2
L21:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 68, 1))))
	if v74&int32(4) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 44, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32, int32, int32) int32)(m, v71, l0, int32(0))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		v252 = v7
		goto L5
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 696, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32, int32) int32)(m, v71, int32(1))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		v252 = v7
		goto L5
	} else {
		goto L27
	}
L25:
	;
	if v82 != 0 {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	if v87 == int32(0) {
		v61 = v70
		goto L19
	} else {
		goto L28
	}
L28:
	;
	goto L20
L29:
	;
	v94 = int32(0)
	F_my_error(m, int32(1322), v94, v94)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		v252 = v7
		goto L5
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 280, 4)))
	if v98 == int32(0) {
		goto L11
	} else {
		goto L33
	}
L32:
	;
	goto L2
L33:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 264, 4)))
	v103 = v101
	v109 = v98
	goto L34
L34:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 108, 4)))
	if base.Ui32(v114-int32(1)) < base.Ui32(int32(3)) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v123 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(8756596)
	F_my_error(m, int32(1210), v123, v14+int32(16))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		v252 = v123
		goto L5
	} else {
		goto L40
	}
L36:
	;
	v122 = v109 - int32(1)
	if v122 != 0 {
		v103 = v103 + int32(4)
		v109 = v122
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	goto L11
L40:
	;
	goto L2
L41:
	;
	v149 = v147
	goto L43
L42:
	;
	v149 = v144
	goto L43
L43:
	;
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v149 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = int32(16010256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v151
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4))) = v149
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 8))) = int64(0)
	goto L44
L44:
	;
	if l4 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L4
L46:
	;
	v223 = int32(m.ExcTag)
	v224 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	if v228 != 0 {
		goto L63
	} else {
		goto L64
	}
L47:
	;
	v166 = l4
	goto L49
L48:
	;
	v166 = v32 + int32(192)
	goto L49
L49:
	;
	if l5 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v169 = l5
	goto L52
L51:
	;
	v169 = v32 + int32(268)
	goto L52
L52:
	;
	v172 = int32(0)
	v174 = F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_(m, v32, v14+int32(88), l3, v166, v169, v14+int32(48), v172, v172)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L46
	} else {
		goto L53
	}
L53:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v180 = l0 + int32(188)
	if v178 == v180 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v197
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8))) = v199
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v14 + int32(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v14 + int32(56)
	v208 = l0 + int32(5216)
	v209 = F___pthread_mutex_lock(m, v208)
	mBase = m.M
	v211 = l0 - int32(-64)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 4))) = v212
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 8))) = v214
	v216 = F___pthread_mutex_unlock(m, v208)
	mBase = m.M
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4)))
	v218 = F__ZN3LEX25restore_set_statement_varEv(m, v217)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L46
	} else {
		goto L62
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4))) = v147
	goto L54
L56:
	;
	if v178 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v185 = v178
	goto L58
L58:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v188
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
	if v190 == v180 {
		goto L55
	} else {
		goto L60
	}
L59:
	;
	goto L55
L60:
	;
	if v190 != 0 {
		v185 = v190
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	goto L45
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4))) = v227
	goto L65
L64:
	;
	goto L65
L65:
	;
	if v227 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4))) = v230
	goto L68
L67:
	;
	goto L68
L68:
	;
	goto L69
L69:
	;
	F__ZN11Query_arena10free_itemsEv(m, l0+int32(12))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v143
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))))
	{
		m.ExcTag = uint32(v223)
		m.ExcVals[0] = uint64(v224)
		m.ExcPending = 1
	}
	v252 = v243
	goto L5
L71:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		v252 = v228
		goto L5
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	v262 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))) = uint8(v262)
	goto L77
L75:
	;
	goto L76
L76:
	;
	{
		m.ExcTag = uint32(v256)
		m.ExcVals[0] = uint64(v257)
		m.ExcPending = 1
	}
	goto L81
L77:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	F_my_free(m, v264)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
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
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L78
L81:
	;
	return int32(0)
L82:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4))) = v276
	goto L85
L84:
	;
	goto L85
L85:
	;
	if v276 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 4, 4))) = v279
	goto L88
L87:
	;
	goto L88
L88:
	;
	goto L89
L89:
	;
	F__ZN11Query_arena10free_itemsEv(m, l0+int32(12))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v143
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))))
	if v292 != int32(1) {
		v319 = v174
		goto L1
	} else {
		goto L94
	}
L91:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L81
	} else {
		goto L93
	}
L92:
	;
	goto L90
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L94:
	;
	v295 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))) = uint8(v295)
	goto L95
L95:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	F_my_free(m, v297)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L81
	} else {
		goto L99
	}
L98:
	;
	v319 = v174
	goto L1
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL22trx_purge_close_tablesP3THDP11purge_tableb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int64
	_ = v126
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int64
	_ = v190
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v270 int32
	_ = v270
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v430 int64
	_ = v430
	var v454 int32
	_ = v454
	v4 = int32(0)
	v16 = m.G0
	goto L2
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v18 = l0 + int32(296)
	goto L5
L4:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L109
	} else {
		goto L110
	}
L5:
	;
	v19 = int32(0)
	if l1 == v19 {
		v74 = v4
		v75 = v19
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587228, 0, 4)))
	v81 = v77 + int32(56)
	v84 = v75
	v87 = v74
	v88 = v75
	goto L19
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v22-int32(1)) <= base.Ui32(int32(-3)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v27&int32(1) == int32(0) {
		v40 = v22
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v49&int32(1) == int32(0) {
		v59 = v49
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v44 = base.AtomicRmwSub32(m, v40, int32(352), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
	goto L10
L12:
	;
	v33 = v27 & int32(-2)
	if v33 == int32(0) {
		v40 = v22
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587272, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v40 = v39
	goto L11
L14:
	;
	v61 = int32(0)
	if v59 == v61 {
		v74 = v4
		v75 = v61
		goto L6
	} else {
		goto L17
	}
L15:
	;
	v55 = v49 & int32(-2)
	if v55 == int32(0) {
		v59 = v49
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 664, 4)))
	v59 = v58
	goto L14
L17:
	;
	v65 = F__Znwm(m, int32(4))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v59
	v74 = v65
	v75 = v65 + int32(4)
	goto L6
L19:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if v95 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	F__Z9reset_thdP3THD(m, l0)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L4
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 36, 4)))
	v139 = v137 + int32(240)
	v141 = v139
	v144 = v84
	v147 = v87
	v148 = v88
	goto L41
L24:
	;
	v101 = v87
	goto L25
L25:
	;
	if v101 == v84 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	if v87 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if v128 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L30:
	;
	if v87 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	return
L33:
	;
	goto L32
L34:
	;
	F_dlfree(m, v87)
	mBase = m.M
	goto L33
L35:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v119 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v123 = F_malloc_usable_size(m, v87)
	mBase = m.M
	v126 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v123))
	goto L34
L37:
	;
	v101 = v101 + int32(4)
	goto L25
L38:
	;
	if v18 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v18, v128)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	goto L37
L41:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if v155 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if l2 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 20, 4)))
	if base.Ui32(v338-int32(1)) <= base.Ui32(int32(-3)) {
		goto L71
	} else {
		goto L72
	}
L46:
	;
	v81 = v95 + int32(68)
	v84 = v144
	v87 = v147
	v88 = v148
	goto L19
L47:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 244, 4)))
	if v160 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	if v163 != 0 {
		goto L49
	} else {
		goto L50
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
	v207 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 240, 4))) = v207
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 236, 4)))
	if v209 == v207 {
		goto L59
	} else {
		goto L60
	}
L52:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	if v165 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L51
L54:
	;
	if v179 != 0 {
		v165 = v179
		goto L52
	} else {
		goto L58
	}
L55:
	;
	F_dlfree(m, v165)
	mBase = m.M
	goto L54
L56:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v183 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v187 = F_malloc_usable_size(m, v165)
	mBase = m.M
	v190 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v187))
	goto L55
L58:
	;
	goto L53
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 244, 4))) = int32(0)
	goto L46
L60:
	;
	v213 = v209 & int32(3)
	v214 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v209) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v221 = int32(12)
	v226 = v214
	goto L64
L62:
	;
	v270 = v214
	goto L63
L63:
	;
	v282 = v270 << (uint(int32(2)) % 32)
	v284 = v213
	goto L68
L64:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 232, 4)))
	v239 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+v221-int32(12))), 0, 4))) = v239
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v221-int32(8))), 0, 4))) = v239
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 232, 4)))
	v249 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v221-v249)), 0, 4))) = v239
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+v221)), 0, 4))) = v239
	v260 = v226 + v249
	if v209&int32(-4) != v260 {
		v221 = v221 + int32(16)
		v226 = v260
		goto L64
	} else {
		goto L66
	}
L65:
	;
	if v213 == int32(0) {
		goto L59
	} else {
		goto L67
	}
L66:
	;
	goto L65
L67:
	;
	v270 = v260
	goto L63
L68:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v282)), 0, 4))) = int32(0)
	v303 = v284 - int32(1)
	if v303 != 0 {
		v282 = v282 + int32(4)
		v284 = v303
		goto L68
	} else {
		goto L70
	}
L69:
	;
	goto L59
L70:
	;
	goto L69
L71:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	if v343&int32(1) == int32(0) {
		v356 = v338
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	if v365&int32(1) == int32(0) {
		v375 = v365
		goto L77
	} else {
		goto L78
	}
L74:
	;
	v360 = base.AtomicRmwSub32(m, v356, int32(352), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 20, 4))) = int32(0)
	goto L73
L75:
	;
	v349 = v343 & int32(-2)
	if v349 == int32(0) {
		v356 = v338
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587272, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 32, 4))) = v353
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 20, 4)))
	v356 = v355
	goto L74
L77:
	;
	if v375 == int32(0) {
		v141 = v155
		goto L41
	} else {
		goto L80
	}
L78:
	;
	v371 = v365 & int32(-2)
	if v371 == int32(0) {
		v375 = v365
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 664, 4)))
	v375 = v374
	goto L77
L80:
	;
	if base.Ui32(v144) < base.Ui32(v148) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4))) = int32(0)
	v141 = v155
	v144 = v144 + int32(4)
	goto L41
L82:
	;
	goto L83
L83:
	;
	v385 = v144 - v147
	v387 = v385 >> (uint(int32(2)) % 32)
	v389 = v387 + int32(1)
	if base.Ui32(int32(1073741824)) <= base.Ui32(v389) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L4
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v395 = v148 - v147
	v397 = v395 >> (uint(int32(1)) % 32)
	if base.Ui32(v389) < base.Ui32(v397) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	goto L1
L88:
	;
	v399 = v397
	goto L90
L89:
	;
	v399 = v389
	goto L90
L90:
	;
	if base.Ui32(int32(2147483644)) <= base.Ui32(v395) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v402 = int32(1073741823)
	goto L93
L92:
	;
	v402 = v399
	goto L93
L93:
	;
	if base.Ui32(int32(1073741824)) <= base.Ui32(v402) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L4
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v408 = v402 << (uint(int32(2)) % 32)
	v409 = F__Znwm(m, v408)
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L4
	} else {
		goto L98
	}
L97:
	;
	goto L1
L98:
	;
	v411 = v409 + v385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4))) = v375
	v415 = v411 - v387<<(uint(int32(2))%32)
	if v385 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	base.MemoryCopy(m, v415, v147, v385)
	goto L101
L100:
	;
	goto L101
L101:
	;
	if v147 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	if v147 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4))) = int32(0)
	v141 = v155
	v144 = v411 + int32(4)
	v147 = v415
	v148 = v408 + v409
	goto L41
L105:
	;
	goto L104
L106:
	;
	F_dlfree(m, v147)
	mBase = m.M
	goto L105
L107:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v423 == int32(0) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v427 = F_malloc_usable_size(m, v147)
	mBase = m.M
	v430 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v427))
	goto L106
L109:
	;
	return
L110:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
