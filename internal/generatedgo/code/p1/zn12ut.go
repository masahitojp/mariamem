package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb(m *base.Module) int32 {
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
	v11 = int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16856424, 0, 4)))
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
	v79 = F___wrap_malloc(m, int32(48))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8921553)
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8918877)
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
	v115 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v112, int32(16856424))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8918818)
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
	v124 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v121, int32(16856424))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L27
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8927161)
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
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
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
	v141 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v141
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8896116)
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8928814)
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8858632)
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = int32(8959772)
	goto L50
L50:
	;
	F___cxa_throw(m, v197, int32(8959940), int32(53))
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
