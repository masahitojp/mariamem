package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int64
	_ = v58
	var v62 int64
	_ = v62
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int64
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	if l0 == v2 {
		v226 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(160)
	return v226
L2:
	;
	if base.Ui32(int32(268435456)) <= base.Ui32(l0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v17 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v28 = l0 << (uint(int32(4)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 152, 4))) = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16858600, 0, 4)))
	v32 = F___wrap_malloc(m, v28)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L6
	} else {
		goto L10
	}
L6:
	;
	return int32(0)
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(8961908)
	goto L8
L8:
	;
	F___cxa_throw(m, v17, int32(8962076), int32(53))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	v35 = base.B2i32(v32 == int32(0))
	if v32 != 0 {
		v104 = v32
		v105 = v35
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v105 == int32(0) {
		v226 = v104
		goto L1
	} else {
		goto L29
	}
L12:
	;
	v36 = int32(2)
	if base.Ui32(v31) < base.Ui32(v36) {
		v104 = v32
		v105 = v35
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v39 = v36
	goto L14
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(1000000000)
	v54 = m.G0
	v56 = v54 - int32(16)
	m.G0 = v56
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 8)))
	if v58 <= int64(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v104 = v93
	v105 = v96
	goto L11
L16:
	;
	v93 = F___wrap_malloc(m, v28)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L6
	} else {
		goto L26
	}
L17:
	;
	m.G0 = v56 + int32(16)
	goto L16
L18:
	;
	v62 = base.I64_div_u_s(v58, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v62
	v66 = v62*int64(3294967296) + v58
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = uint32(v66)
	v68 = m.G1
	goto L19
L19:
	;
	v74 = F_clock_nanosleep(m, v56)
	mBase = m.M
	if v74 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L17
L21:
	;
	v75 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v74
	v79 = int32(-1)
	goto L23
L22:
	;
	v79 = int32(0)
	goto L23
L23:
	;
	if v79 != int32(-1) {
		goto L17
	} else {
		goto L24
	}
L24:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v82 == int32(27) {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	goto L20
L26:
	;
	v96 = base.B2i32(v93 == int32(0))
	if v93 != 0 {
		v104 = v93
		v105 = v96
		goto L11
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(v39) < base.Ui32(v31) {
		v39 = v39 + int32(1)
		goto L14
	} else {
		goto L28
	}
L28:
	;
	goto L15
L29:
	;
	v111 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10+int32(8))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L6
	} else {
		goto L30
	}
L30:
	;
	v113 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 140, 1))) = uint8(v113)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8923189)
	goto L31
L31:
	;
	v119 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v111, v10+int32(156))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	F__ZN2ib14fatal_or_errorD2Ev(m, v111)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L6
	} else {
		goto L54
	}
L33:
	;
	v204 = int32(m.ExcTag)
	v205 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN2ib14fatal_or_errorD2Ev(m, v111)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L6
	} else {
		goto L53
	}
L34:
	;
	v123 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v119, v10+int32(152))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8920513)
	v129 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v123, v10+int32(156))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v132 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v129, int32(16858600))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L33
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8920454)
	v138 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v132, v10+int32(156))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	v141 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v138, int32(16858600))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8928797)
	v147 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v141, v10+int32(156))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v149 = m.G1
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v154 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v176
	v180 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v147, v10+int32(4))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L33
	} else {
		goto L48
	}
L42:
	;
	v158 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v158
	v161 = v158
	goto L44
L43:
	;
	v161 = v154
	goto L44
L44:
	;
	v163 = v150 >> (uint(int32(31)) % 32)
	v165 = v150 ^ v163 - v163
	if base.Ui32(v165) <= base.Ui32(int32(79)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v169 = v165
	goto L47
L46:
	;
	v169 = int32(0)
	goto L47
L47:
	;
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169<<(uint(int32(1))%32))), 8390192, 2))))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 20, 4)))
	v176 = F___lctrans_impl(m, v172+int32(8388608), v175)
	mBase = m.M
	goto L41
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8897846)
	v186 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v180, v10+int32(156))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L33
	} else {
		goto L49
	}
L49:
	;
	v188 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v186, v149)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L33
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8930450)
	v194 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v188, v10+int32(156))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L33
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8860362)
	v200 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v194, v10+int32(156))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L33
	} else {
		goto L52
	}
L52:
	;
	goto L32
L53:
	;
	{
		m.ExcTag = uint32(v204)
		m.ExcVals[0] = uint64(v205)
		m.ExcPending = 1
	}
	goto L6
L54:
	;
	v214 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L6
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = int32(8961908)
	goto L56
L56:
	;
	F___cxa_throw(m, v214, int32(8962076), int32(53))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L6
	} else {
		goto L57
	}
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v47 int64
	_ = v47
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	v11 = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16858600, 0, 4)))
	v16 = F___wrap_malloc(m, v11)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v21 = base.B2i32(v16 == int32(0))
	if v16 != 0 {
		v87 = v16
		v90 = v21
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if v90 != 0 {
		goto L21
	} else {
		goto L22
	}
L4:
	;
	v22 = int32(2)
	if base.Ui32(v14) < base.Ui32(v22) {
		v87 = v16
		v90 = v21
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v27 = v22
	goto L6
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1000000000)
	v39 = m.G0
	v41 = v39 - int32(16)
	m.G0 = v41
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 8)))
	if v43 <= int64(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v87 = v79
	v90 = v82
	goto L3
L8:
	;
	v79 = F___wrap_malloc(m, int32(20))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L1
	} else {
		goto L18
	}
L9:
	;
	m.G0 = v41 + int32(16)
	goto L8
L10:
	;
	v47 = base.I64_div_u_s(v43, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v47
	v51 = v47*int64(3294967296) + v43
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = uint32(v51)
	v53 = m.G1
	goto L11
L11:
	;
	v59 = F_clock_nanosleep(m, v41)
	mBase = m.M
	if v59 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L9
L13:
	;
	v60 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v59
	v64 = int32(-1)
	goto L15
L14:
	;
	v64 = int32(0)
	goto L15
L15:
	;
	if v64 != int32(-1) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v67 == int32(27) {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	goto L12
L18:
	;
	v82 = base.B2i32(v79 == int32(0))
	if v79 != 0 {
		v87 = v79
		v90 = v82
		goto L3
	} else {
		goto L19
	}
L19:
	;
	if base.Ui32(v27) < base.Ui32(v14) {
		v27 = v27 + int32(1)
		goto L6
	} else {
		goto L20
	}
L20:
	;
	goto L7
L21:
	;
	v94 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v9+int32(8))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L1
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	m.G0 = v9 + int32(160)
	return v87
L24:
	;
	v96 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 140, 1))) = uint8(v96)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8923189)
	goto L25
L25:
	;
	v102 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v94, v9+int32(156))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	F__ZN2ib14fatal_or_errorD2Ev(m, v94)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L1
	} else {
		goto L48
	}
L27:
	;
	v187 = int32(m.ExcTag)
	v188 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	F__ZN2ib14fatal_or_errorD2Ev(m, v94)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L1
	} else {
		goto L47
	}
L28:
	;
	v106 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v102, v9+int32(152))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8920513)
	v112 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v106, v9+int32(156))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v115 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v112, int32(16858600))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8920454)
	v121 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v115, v9+int32(156))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	v124 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v121, int32(16858600))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L27
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8928797)
	v130 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v124, v9+int32(156))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L27
	} else {
		goto L34
	}
L34:
	;
	v132 = m.G1
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v137 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v159
	v163 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v130, v9+int32(4))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L27
	} else {
		goto L42
	}
L36:
	;
	v141 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v141
	v144 = v141
	goto L38
L37:
	;
	v144 = v137
	goto L38
L38:
	;
	v146 = v133 >> (uint(int32(31)) % 32)
	v148 = v133 ^ v146 - v146
	if base.Ui32(v148) <= base.Ui32(int32(79)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v152 = v148
	goto L41
L40:
	;
	v152 = int32(0)
	goto L41
L41:
	;
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(int32(1))%32))), 8390192, 2))))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 20, 4)))
	v159 = F___lctrans_impl(m, v155+int32(8388608), v158)
	mBase = m.M
	goto L35
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8897846)
	v169 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v163, v9+int32(156))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L27
	} else {
		goto L43
	}
L43:
	;
	v171 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v169, v132)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L27
	} else {
		goto L44
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8930450)
	v177 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v171, v9+int32(156))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L27
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8860362)
	v183 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v177, v9+int32(156))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L27
	} else {
		goto L46
	}
L46:
	;
	goto L26
L47:
	;
	{
		m.ExcTag = uint32(v187)
		m.ExcVals[0] = uint64(v188)
		m.ExcPending = 1
	}
	goto L1
L48:
	;
	v197 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L1
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = int32(8961908)
	goto L50
L50:
	;
	F___cxa_throw(m, v197, int32(8962076), int32(53))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L1
	} else {
		goto L51
	}
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int64
	_ = v58
	var v62 int64
	_ = v62
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int64
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	if l0 == v2 {
		v226 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(160)
	return v226
L2:
	;
	if base.Ui32(int32(1073741824)) <= base.Ui32(l0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v17 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v28 = l0 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 152, 4))) = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16858600, 0, 4)))
	v32 = F___wrap_malloc(m, v28)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L6
	} else {
		goto L10
	}
L6:
	;
	return int32(0)
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(8961908)
	goto L8
L8:
	;
	F___cxa_throw(m, v17, int32(8962076), int32(53))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	v35 = base.B2i32(v32 == int32(0))
	if v32 != 0 {
		v104 = v32
		v105 = v35
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v105 == int32(0) {
		v226 = v104
		goto L1
	} else {
		goto L29
	}
L12:
	;
	v36 = int32(2)
	if base.Ui32(v31) < base.Ui32(v36) {
		v104 = v32
		v105 = v35
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v39 = v36
	goto L14
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(1000000000)
	v54 = m.G0
	v56 = v54 - int32(16)
	m.G0 = v56
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 8)))
	if v58 <= int64(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v104 = v93
	v105 = v96
	goto L11
L16:
	;
	v93 = F___wrap_malloc(m, v28)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L6
	} else {
		goto L26
	}
L17:
	;
	m.G0 = v56 + int32(16)
	goto L16
L18:
	;
	v62 = base.I64_div_u_s(v58, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v62
	v66 = v62*int64(3294967296) + v58
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = uint32(v66)
	v68 = m.G1
	goto L19
L19:
	;
	v74 = F_clock_nanosleep(m, v56)
	mBase = m.M
	if v74 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L17
L21:
	;
	v75 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v74
	v79 = int32(-1)
	goto L23
L22:
	;
	v79 = int32(0)
	goto L23
L23:
	;
	if v79 != int32(-1) {
		goto L17
	} else {
		goto L24
	}
L24:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v82 == int32(27) {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	goto L20
L26:
	;
	v96 = base.B2i32(v93 == int32(0))
	if v93 != 0 {
		v104 = v93
		v105 = v96
		goto L11
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(v39) < base.Ui32(v31) {
		v39 = v39 + int32(1)
		goto L14
	} else {
		goto L28
	}
L28:
	;
	goto L15
L29:
	;
	v111 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v10+int32(8))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L6
	} else {
		goto L30
	}
L30:
	;
	v113 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 140, 1))) = uint8(v113)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8923189)
	goto L31
L31:
	;
	v119 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v111, v10+int32(156))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	F__ZN2ib14fatal_or_errorD2Ev(m, v111)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L6
	} else {
		goto L54
	}
L33:
	;
	v204 = int32(m.ExcTag)
	v205 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN2ib14fatal_or_errorD2Ev(m, v111)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L6
	} else {
		goto L53
	}
L34:
	;
	v123 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v119, v10+int32(152))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8920513)
	v129 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v123, v10+int32(156))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v132 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v129, int32(16858600))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L33
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8920454)
	v138 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v132, v10+int32(156))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	v141 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v138, int32(16858600))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8928797)
	v147 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v141, v10+int32(156))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v149 = m.G1
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v154 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v176
	v180 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v147, v10+int32(4))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L33
	} else {
		goto L48
	}
L42:
	;
	v158 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v158
	v161 = v158
	goto L44
L43:
	;
	v161 = v154
	goto L44
L44:
	;
	v163 = v150 >> (uint(int32(31)) % 32)
	v165 = v150 ^ v163 - v163
	if base.Ui32(v165) <= base.Ui32(int32(79)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v169 = v165
	goto L47
L46:
	;
	v169 = int32(0)
	goto L47
L47:
	;
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169<<(uint(int32(1))%32))), 8390192, 2))))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 20, 4)))
	v176 = F___lctrans_impl(m, v172+int32(8388608), v175)
	mBase = m.M
	goto L41
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8897846)
	v186 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v180, v10+int32(156))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L33
	} else {
		goto L49
	}
L49:
	;
	v188 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v186, v149)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L33
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8930450)
	v194 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v188, v10+int32(156))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L33
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8860362)
	v200 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v194, v10+int32(156))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L33
	} else {
		goto L52
	}
L52:
	;
	goto L32
L53:
	;
	{
		m.ExcTag = uint32(v204)
		m.ExcVals[0] = uint64(v205)
		m.ExcPending = 1
	}
	goto L6
L54:
	;
	v214 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L6
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = int32(8961908)
	goto L56
L56:
	;
	F___cxa_throw(m, v214, int32(8962076), int32(53))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L6
	} else {
		goto L57
	}
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
