package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_mysql_client_plugin_init(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v44 int64
	_ = v44
	var v48 int64
	_ = v48
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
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
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	v8 = m.G0
	v10 = v8 - int32(976)
	m.G0 = v10
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27457492, 0, 1))))
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(976)
	return int32(0)
L2:
	;
	v16 = int32(0)
	base.MemoryFill(m, v10+int32(8), v16, int32(968))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457520, 0, 4))) = v16
	v27 = m.G0
	v29 = v27 - int32(32)
	v31 = v29 + int32(16)
	v32 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v32
	v35 = v29 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8))) = v32
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = v32
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27457496, 0, 8))) = v40
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27457504, 0, 8))) = v44
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27457512, 0, 8))) = v48
	goto L5
L3:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457524, 0, 4)))
	v56 = int32(128)
	F_init_alloc_root(m, v54, int32(27457528), v56, v56, int32(0))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27457564, 0, 8))) = int64(0)
	v67 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27457492, 0, 1))) = uint8(v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457572, 0, 4))) = int32(0)
	v73 = F___pthread_mutex_lock(m, int32(27457496))
	mBase = m.M
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548800, 0, 4)))
	if v75 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v77 = v75
	v80 = int32(18548804)
	goto L12
L10:
	;
	goto L11
L11:
	;
	v183 = F___pthread_mutex_unlock(m, int32(27457496))
	mBase = m.M
	v185 = F_getenv(m, int32(8735002))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L7
	} else {
		goto L34
	}
L12:
	;
	v85 = v10 + int32(8)
	v86 = m.G0
	v88 = v86 - int32(1056)
	m.G0 = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1052, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1048, 4))) = int32(0)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if int32(2) < v93 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	goto L11
L14:
	;
	m.G0 = v88 + int32(1056)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if v172 != 0 {
		v77 = v172
		v80 = v80 + int32(4)
		goto L12
	} else {
		goto L33
	}
L15:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v146 = int32(2)
	v148 = int32(27457564)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145<<(uint(v146)%32)+v148)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v150
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v146)%32)+v148)), 0, 4))) = v125
	v158 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 95, 1))) = uint8(v158)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 88, 4))) = v158
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548648, 0, 4)))
	v166 = F_strcpy(m, v10+int32(615), v165)
	mBase = m.M
	goto L32
L16:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v133
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548620, 0, 4)))
	F_set_mysql_extended_error(m, v85, int32(2059), v140, v142, v88)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L7
	} else {
		goto L31
	}
L17:
	;
	v133 = int32(8631436)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93<<(uint(int32(2))%32)+int32(16018436))), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
	if base.Ui32(int32(255)) < base.Ui32(v101^v102) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v133 = int32(8659922)
	goto L16
L21:
	;
	goto L22
L22:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4)))
	if v107 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v125 = F_memdup_root(m, int32(27457528), v88+int32(1044), int32(12))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L7
	} else {
		goto L27
	}
L24:
	;
	v113 = int32(0)
	v115 = m.T0[v107].(func(*base.Module, int32, int32, int32, int32) int32)(m, v88+int32(16), int32(1024), v113, v113)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	if v115 == int32(0) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v133 = v88 + int32(16)
	goto L16
L27:
	;
	if v125 != 0 {
		goto L15
	} else {
		goto L28
	}
L28:
	;
	v127 = int32(8410044)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4)))
	if v128 == int32(0) {
		v133 = v127
		goto L16
	} else {
		goto L29
	}
L29:
	;
	v131 = m.T0[v128].(func(*base.Module) int32)(m)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	v133 = v127
	goto L16
L31:
	;
	goto L14
L32:
	;
	goto L14
L33:
	;
	goto L13
L34:
	;
	if v185 == int32(0) {
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457576, 0, 4)))
	v192 = F_my_strdup(m, v185, int32(16))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L7
	} else {
		goto L36
	}
L36:
	;
	v194 = int32(59)
	v195 = F___strchrnul(m, v192, v194)
	mBase = m.M
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
	if v197 == v194 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v201 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	v201 = v195
	goto L40
L39:
	;
	v201 = int32(0)
	goto L40
L40:
	;
	goto L37
L41:
	;
	v202 = v201
	v205 = v192
	goto L44
L42:
	;
	v229 = v192
	goto L43
L43:
	;
	F_mysql_load_plugin(m, v10+int32(8), v229, int32(-1))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L7
	} else {
		goto L52
	}
L44:
	;
	v209 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))) = uint8(v209)
	F_mysql_load_plugin(m, v10+int32(8), v205, int32(-1))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L7
	} else {
		goto L46
	}
L45:
	;
	v229 = v217
	goto L43
L46:
	;
	v217 = v202 + int32(1)
	v218 = int32(59)
	v219 = F___strchrnul(m, v217, v218)
	mBase = m.M
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	if v221 == v218 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v225 != 0 {
		v202 = v225
		v205 = v217
		goto L44
	} else {
		goto L51
	}
L48:
	;
	v225 = v219
	goto L50
L49:
	;
	v225 = int32(0)
	goto L50
L50:
	;
	goto L47
L51:
	;
	goto L45
L52:
	;
	F_my_free(m, v192)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L7
	} else {
		goto L53
	}
L53:
	;
	goto L1
}
func F_mysql_fetch_row(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int64
	_ = v192
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	v2 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v17 == v2 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v232
L2:
	;
	v218 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v218)
	v220 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 896, 4))) = v220
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 952, 4)))
	if v223 == l0+int32(85) {
		goto L56
	} else {
		goto L57
	}
L3:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
	if v20 != 0 {
		v232 = v2
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v196 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 896, 4)))
	if v22 != int32(2) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 85, 1))))
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(0)
	v50 = F_cli_safe_read_reallen(m, v21, v15+int32(12))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	v28 = int32(2050)
	goto L12
L11:
	;
	v28 = int32(2014)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28<<(uint(int32(2))%32)+int32(18540384))), 0, 4)))
	v39 = F___stpcpy(m, v21+int32(95), v38)
	mBase = m.M
	goto L13
L13:
	;
	v42 = F___stpcpy(m, v21+int32(607), v31)
	mBase = m.M
	goto L14
L14:
	;
	goto L2
L15:
	;
	return int32(0)
L16:
	;
	if v50 == int32(-1) {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	if base.Ui32(int32(8)) < base.Ui32(v50) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v56
	v69 = v50 + v56
	v73 = v44
	v75 = v43
	v76 = v2
	v81 = v45
	goto L22
L19:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v59 != int32(254) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	if base.Ui32(v50) < base.Ui32(int32(2)) {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 756, 4))) = v64
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 3, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 748, 4))) = v66
	goto L2
L22:
	;
	v83 = v15 + int32(8)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if base.Ui32(v87) <= base.Ui32(int32(250)) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v45<<(uint(int32(2))%32))), 0, 4))) = v179 + int32(1)
	v188 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v188)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v190
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v192 + int64(1)
	v232 = v190
	goto L1
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v170
	if v76 != 0 {
		goto L49
	} else {
		goto L50
	}
L25:
	;
	if v118 == int32(-1) {
		goto L33
	} else {
		goto L34
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v86 + int32(1)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	v118 = v93
	goto L25
L27:
	;
	goto L28
L28:
	;
	switch v87 - int32(251) {
	case 0:
		goto L32
	case 1:
		goto L31
	case 2:
		goto L30
	default:
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v86 + int32(9)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1, 4)))
	v118 = v117
	goto L25
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v86 + int32(4)
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1, 2))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(3))), 0, 1))))
	v118 = v107 | v110<<(uint(int32(16))%32)
	goto L25
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v86 + int32(3)
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1, 2))))
	v118 = v103
	goto L25
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v86 + int32(1)
	v118 = int32(-1)
	goto L25
L33:
	;
	v121 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v121
	v170 = v121
	goto L24
L34:
	;
	goto L35
L35:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	if base.B2i32(base.Ui32(v118) <= base.Ui32(v69-v124))&base.B2i32(base.Ui32(v124) <= base.Ui32(v69)) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v131 = int32(2000)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	if v21 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v118 + v124
	v170 = v118
	goto L24
L39:
	;
	goto L2
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = v131
	goto L44
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v131
	goto L47
L44:
	;
	goto L45
L45:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548384, 0, 4)))
	v148 = F_strcpy(m, v21+int32(95), v147)
	mBase = m.M
	v151 = F_strcpy(m, v21+int32(607), v133)
	mBase = m.M
	goto L39
L47:
	;
	goto L48
L48:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548384, 0, 4)))
	v166 = F_strcpy(m, int32(27456960), v165)
	mBase = m.M
	goto L39
L49:
	;
	v173 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v173)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v175 = int32(4)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v181 = v81 - int32(1)
	if v181 != 0 {
		v73 = v73 + v175
		v75 = v75 + v175
		v76 = v179
		v81 = v181
		goto L22
	} else {
		goto L52
	}
L52:
	;
	goto L23
L53:
	;
	v199 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v199
	v232 = v199
	goto L1
L54:
	;
	goto L55
L55:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v202
	v232 = v203
	goto L1
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 952, 4))) = int32(0)
	goto L58
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	v232 = v220
	goto L1
}
func F_mysql_select_db(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	v3 = int32(0)
	v8 = F_strlen(m, l1)
	mBase = m.M
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, int32(2), v3, v3, l1, v8, v3, v3)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v28 = v13
			return v28
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
			F_my_free(m, v17)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457480, 0, 4)))
				v23 = F_my_strdup(m, l1, int32(16))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v23
					v28 = int32(0)
					return v28
				}
			}
		}
	}
}
func F_mysql_server_end(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))))
	if v2 != 0 {
		F_mysql_client_plugin_deinit(m)
		mBase = m.M
		v4 = m.ExcPending
		if v4 != 0 {
			return
		} else {
			F_finish_client_errs(m)
			mBase = m.M
			v6 = m.ExcPending
			if v6 != 0 {
				return
			} else {
				v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548640, 0, 4)))
				if v8 != 0 {
					v9 = F_wolfSSL_Cleanup(m)
					mBase = m.M
					v10 = m.ExcPending
					if v10 != 0 {
						return
					} else {
						v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27412748, 0, 1))))
						if v12 != 0 {
							v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412740, 0, 4)))
							F_my_free(m, v14)
							mBase = m.M
							v16 = m.ExcPending
							if v16 != 0 {
								return
							} else {
								v18 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412740, 0, 4))) = v18
								F__ZL8clean_upbb(m, v18)
								mBase = m.M
								v22 = m.ExcPending
								if v22 != 0 {
									return
								} else {
									v24 = F_pthread_cond_destroy(m, int32(27395388))
									mBase = m.M
									v26 = F_pthread_cond_destroy(m, int32(27395336))
									mBase = m.M
									v28 = F_pthread_mutex_destroy(m, int32(27395440))
									mBase = m.M
									v30 = F_pthread_mutex_destroy(m, int32(27404016))
									mBase = m.M
									v32 = F_pthread_mutex_destroy(m, int32(27404044))
									mBase = m.M
									v34 = F_pthread_mutex_destroy(m, int32(27404128))
									mBase = m.M
									v36 = F_pthread_mutex_destroy(m, int32(27404156))
									mBase = m.M
									v38 = F_pthread_mutex_destroy(m, int32(27404184))
									mBase = m.M
									v40 = F_pthread_mutex_destroy(m, int32(27404212))
									mBase = m.M
									v42 = F_pthread_mutex_destroy(m, int32(27404268))
									mBase = m.M
									v44 = F_pthread_mutex_destroy(m, int32(27404492))
									mBase = m.M
									v46 = F_pthread_mutex_destroy(m, int32(27404352))
									mBase = m.M
									v48 = F_pthread_mutex_destroy(m, int32(27404380))
									mBase = m.M
									v50 = F_pthread_mutex_destroy(m, int32(27404408))
									mBase = m.M
									v52 = F_pthread_mutex_destroy(m, int32(27404436))
									mBase = m.M
									v54 = F_pthread_mutex_destroy(m, int32(27405124))
									mBase = m.M
									v56 = F_pthread_mutex_destroy(m, int32(27404464))
									mBase = m.M
									v58 = F_pthread_mutex_destroy(m, int32(27404548))
									mBase = m.M
									v60 = F_pthread_mutex_destroy(m, int32(27404576))
									mBase = m.M
									v62 = F_pthread_mutex_destroy(m, int32(27403876))
									mBase = m.M
									v64 = F_pthread_mutex_destroy(m, int32(27404240))
									mBase = m.M
									F_rw_pr_destroy(m, int32(27404784))
									mBase = m.M
									v68 = F_pthread_mutex_destroy(m, int32(27404100))
									mBase = m.M
									v70 = F_pthread_mutex_destroy(m, int32(27404520))
									mBase = m.M
									v72 = F_pthread_mutex_destroy(m, int32(27404296))
									mBase = m.M
									v74 = F_pthread_cond_destroy(m, int32(27404872))
									mBase = m.M
									v76 = F_pthread_mutex_destroy(m, int32(27404960))
									mBase = m.M
									v78 = F_pthread_cond_destroy(m, int32(27404988))
									mBase = m.M
									v80 = F_pthread_mutex_destroy(m, int32(27468596))
									mBase = m.M
									v82 = F_pthread_cond_destroy(m, int32(27468624))
									mBase = m.M
									v84 = F_pthread_mutex_destroy(m, int32(27468676))
									mBase = m.M
									v86 = F_pthread_mutex_destroy(m, int32(27468704))
									mBase = m.M
									v88 = F_pthread_mutex_destroy(m, int32(27404324))
									mBase = m.M
									v90 = F_pthread_cond_destroy(m, int32(27395520))
									mBase = m.M
									v92 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27412748, 0, 1))) = uint8(v92)
									v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))))
									if v95 == int32(0) {
										F_my_end(m, int32(0))
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return
										} else {
											v102 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))) = uint8(v102)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))) = uint8(v102)
											return
										}
									} else {
										v102 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))) = uint8(v102)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))) = uint8(v102)
										return
									}
								}
							}
						} else {
							v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))))
							if v95 == int32(0) {
								F_my_end(m, int32(0))
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									return
								} else {
									v102 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))) = uint8(v102)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))) = uint8(v102)
									return
								}
							} else {
								v102 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))) = uint8(v102)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))) = uint8(v102)
								return
							}
						}
					}
				} else {
					v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27412748, 0, 1))))
					if v12 != 0 {
						v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412740, 0, 4)))
						F_my_free(m, v14)
						mBase = m.M
						v16 = m.ExcPending
						if v16 != 0 {
							return
						} else {
							v18 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412740, 0, 4))) = v18
							F__ZL8clean_upbb(m, v18)
							mBase = m.M
							v22 = m.ExcPending
							if v22 != 0 {
								return
							} else {
								v24 = F_pthread_cond_destroy(m, int32(27395388))
								mBase = m.M
								v26 = F_pthread_cond_destroy(m, int32(27395336))
								mBase = m.M
								v28 = F_pthread_mutex_destroy(m, int32(27395440))
								mBase = m.M
								v30 = F_pthread_mutex_destroy(m, int32(27404016))
								mBase = m.M
								v32 = F_pthread_mutex_destroy(m, int32(27404044))
								mBase = m.M
								v34 = F_pthread_mutex_destroy(m, int32(27404128))
								mBase = m.M
								v36 = F_pthread_mutex_destroy(m, int32(27404156))
								mBase = m.M
								v38 = F_pthread_mutex_destroy(m, int32(27404184))
								mBase = m.M
								v40 = F_pthread_mutex_destroy(m, int32(27404212))
								mBase = m.M
								v42 = F_pthread_mutex_destroy(m, int32(27404268))
								mBase = m.M
								v44 = F_pthread_mutex_destroy(m, int32(27404492))
								mBase = m.M
								v46 = F_pthread_mutex_destroy(m, int32(27404352))
								mBase = m.M
								v48 = F_pthread_mutex_destroy(m, int32(27404380))
								mBase = m.M
								v50 = F_pthread_mutex_destroy(m, int32(27404408))
								mBase = m.M
								v52 = F_pthread_mutex_destroy(m, int32(27404436))
								mBase = m.M
								v54 = F_pthread_mutex_destroy(m, int32(27405124))
								mBase = m.M
								v56 = F_pthread_mutex_destroy(m, int32(27404464))
								mBase = m.M
								v58 = F_pthread_mutex_destroy(m, int32(27404548))
								mBase = m.M
								v60 = F_pthread_mutex_destroy(m, int32(27404576))
								mBase = m.M
								v62 = F_pthread_mutex_destroy(m, int32(27403876))
								mBase = m.M
								v64 = F_pthread_mutex_destroy(m, int32(27404240))
								mBase = m.M
								F_rw_pr_destroy(m, int32(27404784))
								mBase = m.M
								v68 = F_pthread_mutex_destroy(m, int32(27404100))
								mBase = m.M
								v70 = F_pthread_mutex_destroy(m, int32(27404520))
								mBase = m.M
								v72 = F_pthread_mutex_destroy(m, int32(27404296))
								mBase = m.M
								v74 = F_pthread_cond_destroy(m, int32(27404872))
								mBase = m.M
								v76 = F_pthread_mutex_destroy(m, int32(27404960))
								mBase = m.M
								v78 = F_pthread_cond_destroy(m, int32(27404988))
								mBase = m.M
								v80 = F_pthread_mutex_destroy(m, int32(27468596))
								mBase = m.M
								v82 = F_pthread_cond_destroy(m, int32(27468624))
								mBase = m.M
								v84 = F_pthread_mutex_destroy(m, int32(27468676))
								mBase = m.M
								v86 = F_pthread_mutex_destroy(m, int32(27468704))
								mBase = m.M
								v88 = F_pthread_mutex_destroy(m, int32(27404324))
								mBase = m.M
								v90 = F_pthread_cond_destroy(m, int32(27395520))
								mBase = m.M
								v92 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27412748, 0, 1))) = uint8(v92)
								v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))))
								if v95 == int32(0) {
									F_my_end(m, int32(0))
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return
									} else {
										v102 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))) = uint8(v102)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))) = uint8(v102)
										return
									}
								} else {
									v102 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))) = uint8(v102)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))) = uint8(v102)
									return
								}
							}
						}
					} else {
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))))
						if v95 == int32(0) {
							F_my_end(m, int32(0))
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
								return
							} else {
								v102 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))) = uint8(v102)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))) = uint8(v102)
								return
							}
						} else {
							v102 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))) = uint8(v102)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))) = uint8(v102)
							return
						}
					}
				}
			}
		}
	} else {
		return
	}
}
func F_mysql_use_result(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 12, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
