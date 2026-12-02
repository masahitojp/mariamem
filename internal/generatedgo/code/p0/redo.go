package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_REDO_LOGREC_REDO_DROP_TABLE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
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
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v92 int64
	_ = v92
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	v2 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394324, 0, 1))))
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(48)
	return v251
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v20, int32(8932852), int32(0))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4)))
	if base.Ui32(v31) < base.Ui32(v29) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	return int32(0)
L6:
	;
	v251 = v2
	goto L1
L7:
	;
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4))) = v29
	v35 = int32(27394352)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v39 = F_my_realloc(m, v37, v29, int32(80))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v44 = v43
	goto L7
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4))) = v39
	v44 = v39
	goto L7
L12:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v63
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v66, int32(8907438), v15+int32(32))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L5
	} else {
		goto L19
	}
L13:
	;
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v48 = l0 + int32(16)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = F_translog_read_record(m, v45, int32(0), v49, v44)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v56, int32(8661284), int32(0))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L5
	} else {
		goto L18
	}
L16:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v50 == v52 {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v251 = int32(1)
	goto L1
L19:
	;
	v74 = F_maria_open(m, v63, int32(67108864), int32(32))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L22
	}
L20:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v242, int32(8951472), int32(0))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L5
	} else {
		goto L67
	}
L21:
	;
	v222 = int32(0)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v224, int32(8951472), v222)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L5
	} else {
		goto L66
	}
L22:
	;
	if v74 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 992, 1))))
	if v77 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v205, int32(8436319), int32(0))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L5
	} else {
		goto L65
	}
L26:
	;
	v80 = int32(0)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v82, int32(8935300), v80)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L5
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 344, 8)))
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v88 <= v87 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v229 = v80
	goto L20
L30:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v87)
	v92 = int64(base.Ui64(v87) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v92)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v96, int32(8577908), v15+int32(16))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L5
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 336, 1))))
	if v102&int32(2) != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v229 = int32(0)
	goto L20
L34:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v106, int32(8451714), int32(0))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L5
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v112 = int32(1)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1180, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
	v119 = int32(0)
	v122 = v2
	goto L38
L37:
	;
	v229 = int32(1)
	goto L20
L38:
	;
	v129 = v116 + v119
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	if v130 == int32(0) {
		v173 = v122
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if base.I32_extend8_s(v173) != 0 {
		v229 = v112
		goto L20
	} else {
		goto L57
	}
L40:
	;
	if base.Ui32(v119) < base.Ui32(int32(262140)) {
		v119 = v119 + int32(4)
		v122 = v173
		goto L38
	} else {
		goto L56
	}
L41:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1180, 4)))
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	if v138 == int32(0) {
		v161 = v137
		v162 = v138
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v162-v161 != 0 {
		v173 = v122
		goto L40
	} else {
		goto L50
	}
L43:
	;
	goto L42
L44:
	;
	if v137 != v138 {
		v161 = v137
		v162 = v138
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v142 = int32(1)
	v146 = v134 + v142
	v147 = v113 + v142
	goto L46
L46:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	if v151 == int32(0) {
		v161 = v150
		v162 = v151
		goto L43
	} else {
		goto L48
	}
L47:
	;
	v161 = v150
	v162 = v151
	goto L43
L48:
	;
	v154 = int32(1)
	if v150 == v151 {
		v146 = v146 + v154
		v147 = v147 + v154
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	F_prepare_table_for_close(m, v130, v88)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L5
	} else {
		goto L51
	}
L51:
	;
	v166 = F_maria_close(m, v130)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L5
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(0)
	if v166 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v171 = int32(1)
	goto L55
L54:
	;
	v171 = v122
	goto L55
L55:
	;
	v173 = v171
	goto L40
L56:
	;
	goto L39
L57:
	;
	v179 = F_maria_close(m, v74)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	if v179 != 0 {
		v229 = v112
		goto L20
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v63
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v183, int32(8905812), v15)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L5
	} else {
		goto L60
	}
L60:
	;
	v187 = F_maria_delete_table(m, v63)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L5
	} else {
		goto L61
	}
L61:
	;
	if v187 == int32(0) {
		goto L21
	} else {
		goto L62
	}
L62:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v192, int32(8644356), int32(0))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L5
	} else {
		goto L63
	}
L63:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v198, int32(8951472), int32(0))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L5
	} else {
		goto L64
	}
L64:
	;
	v251 = int32(1)
	goto L1
L65:
	;
	goto L21
L66:
	;
	v251 = v222
	goto L1
L67:
	;
	v247 = F_maria_close(m, v74)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L5
	} else {
		goto L68
	}
L68:
	;
	v251 = v247 | v229
	goto L1
}
func F_exec_REDO_LOGREC_REDO_REPAIR_TABLE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int64
	_ = v80
	var v82 int32
	_ = v82
	var v86 int64
	_ = v86
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int64
	_ = v123
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v128 int32
	_ = v128
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	v2 = int32(0)
	v8 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			v145 = v2
			return v145
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 336, 1))))
			if v15&int32(2) != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
				F_tprint(m, v19, int32(8936146), int32(0))
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 8)))
				if v26 <= v27 {
					v145 = v2
					return v145
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
					F_tprint(m, v30, int32(8948278), int32(0))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						v37 = F_my_malloc(m, int32(101632), int32(16))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							if v37 == int32(0) {
								v145 = v2
								return v145
							} else {
								base.MemoryFill(m, v37, int32(0), int32(101632))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2864, 8))) = int64(1121501860592640)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2856, 8))) = int64(268427264)
								v49 = int64(-1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 592, 8))) = v49
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 40, 8))) = v49
								v53 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 100863, 1))) = uint8(v53)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 100852, 4))) = int32(52)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 100844, 4))) = int32(335593472)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2872, 4))) = int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2848, 8))) = int64(268434432)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 101556, 4))) = v53
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 100836, 4))) = int32(1024)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 8))) = int64(9223372036854775807)
								v69 = F__my_thread_var(m)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 101628, 4))) = int32(65536)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 584, 8))) = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 101544, 4))) = v69 + int32(108)
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1180, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v78
								v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 8)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393944, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = v82
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2808, 8))) = v80
								v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394288, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2816, 8))) = v86
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
								v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 288, 8))) = v89
								v91 = int32(1)
								v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2808, 8)))
								v97 = int32(base.Ui32(base.I32_wrap_i64(v92))>>(uint(int32(15))%32)) & v91
								if v92&int64(524288) != int64(0) {
									v102 = F_maria_repair_parallel(m, v37, v8, v78, v97)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										return int32(0)
									} else {
										if v102 == int32(0) {
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
											v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
											v120 = int32(18999032)
											v121 = F___pthread_mutex_lock(m, v120)
											mBase = m.M
											v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4)))
											v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 64, 8)))
											v128 = F___pthread_mutex_unlock(m, v120)
											mBase = m.M
											if base.Ui64(v126) < base.Ui64(v123) {
												v130 = v126
											} else {
												v130 = v123
											}
											v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2808, 8)))
											v137 = F__ma_update_state_lsns(m, v116, v117, v130, int32(1), base.B2i32(v132&int64(17179869184) == int64(0)))
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
												return int32(0)
											} else {
												v141 = base.B2i32(v137 != int32(0))
												F_my_free(m, v37)
												mBase = m.M
												v143 = m.ExcPending
												if v143 != 0 {
													return int32(0)
												} else {
													v145 = v141
													return v145
												}
											}
										} else {
											v141 = v91
											F_my_free(m, v37)
											mBase = m.M
											v143 = m.ExcPending
											if v143 != 0 {
												return int32(0)
											} else {
												v145 = v141
												return v145
											}
										}
									}
								} else {
									if v92&int64(262144) != int64(0) {
										v110 = F_maria_repair_by_sort(m, v37, v8, v78, v97)
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
											return int32(0)
										} else {
											if v110 == int32(0) {
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
												v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v120 = int32(18999032)
												v121 = F___pthread_mutex_lock(m, v120)
												mBase = m.M
												v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4)))
												v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 64, 8)))
												v128 = F___pthread_mutex_unlock(m, v120)
												mBase = m.M
												if base.Ui64(v126) < base.Ui64(v123) {
													v130 = v126
												} else {
													v130 = v123
												}
												v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2808, 8)))
												v137 = F__ma_update_state_lsns(m, v116, v117, v130, int32(1), base.B2i32(v132&int64(17179869184) == int64(0)))
												mBase = m.M
												v138 = m.ExcPending
												if v138 != 0 {
													return int32(0)
												} else {
													v141 = base.B2i32(v137 != int32(0))
													F_my_free(m, v37)
													mBase = m.M
													v143 = m.ExcPending
													if v143 != 0 {
														return int32(0)
													} else {
														v145 = v141
														return v145
													}
												}
											} else {
												v141 = v91
												F_my_free(m, v37)
												mBase = m.M
												v143 = m.ExcPending
												if v143 != 0 {
													return int32(0)
												} else {
													v145 = v141
													return v145
												}
											}
										}
									} else {
										v114 = F_maria_repair(m, v37, v8, v78, v97)
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
											return int32(0)
										} else {
											if v114 != 0 {
												v141 = v91
												F_my_free(m, v37)
												mBase = m.M
												v143 = m.ExcPending
												if v143 != 0 {
													return int32(0)
												} else {
													v145 = v141
													return v145
												}
											} else {
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
												v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v120 = int32(18999032)
												v121 = F___pthread_mutex_lock(m, v120)
												mBase = m.M
												v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4)))
												v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 64, 8)))
												v128 = F___pthread_mutex_unlock(m, v120)
												mBase = m.M
												if base.Ui64(v126) < base.Ui64(v123) {
													v130 = v126
												} else {
													v130 = v123
												}
												v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2808, 8)))
												v137 = F__ma_update_state_lsns(m, v116, v117, v130, int32(1), base.B2i32(v132&int64(17179869184) == int64(0)))
												mBase = m.M
												v138 = m.ExcPending
												if v138 != 0 {
													return int32(0)
												} else {
													v141 = base.B2i32(v137 != int32(0))
													F_my_free(m, v37)
													mBase = m.M
													v143 = m.ExcPending
													if v143 != 0 {
														return int32(0)
													} else {
														v145 = v141
														return v145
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
	}
}
