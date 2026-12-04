package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Explain_query10get_selectEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(l1) < base.Ui32(v4) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+l1<<(uint(int32(2))%32))), 0, 4)))
		v11 = v10
	} else {
		v11 = int32(0)
	}
	return v11
}
func F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(144)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v5
	v17 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 1))) = uint8(v17)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 2))) = uint16(v17)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v5
	v23, v23__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, int32(116), v23, v23__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 8))) = int64(4294967295)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 4))) = v11 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 4))) = v11 + int32(8)
	goto L2
L1:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 1))))
	if v208 == int32(1) {
		goto L60
	} else {
		goto L61
	}
L2:
	;
	F__ZN11Json_writer12start_objectEv(m, v11+int32(8))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	goto L1
L4:
	;
	v182 = int32(m.ExcTag)
	v183 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 1))))
	if v186 == int32(1) {
		goto L51
	} else {
		goto L52
	}
L5:
	;
	if l2 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v80 != 0 {
		v95 = v80
		goto L20
	} else {
		goto L21
	}
L7:
	;
	if l3 != int64(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v47 = F__ZN11Json_writer10add_memberEPKc(m, v11+int32(8), int32(8478131))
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
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	if v51 == int64(0) {
		goto L6
	} else {
		goto L13
	}
L11:
	;
	F__ZN11Json_writer7add_ullEy(m, v47, l3)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v57 = F__ZN11Json_writer10add_memberEPKc(m, v11+int32(8), int32(8553582))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	F__ZN11Json_writer12start_objectEv(m, v57)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v64 = F__ZN11Json_writer10add_memberEPKc(m, v11+int32(8), int32(8478175))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27397392, 0, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v64, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v66), float64(1000)), base.F64_convert_i64_u(v71)))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	F__ZN11Json_writer10end_objectEv(m, v11+int32(8))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	goto L6
L19:
	;
	F__ZN11Json_writer10end_objectEv(m, v11+int32(8))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L4
	} else {
		goto L30
	}
L20:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 12, 4)))
	m.T0[v100].(func(*base.Module, int32, int32, int32, int32))(m, v95, l0, v11+int32(8), l2)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L4
	} else {
		goto L29
	}
L21:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v81 != 0 {
		v95 = v81
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v82) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v86 != 0 {
		v95 = v86
		goto L20
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v88) < base.Ui32(int32(2)) {
		v104 = v5
		goto L19
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if v92 == int32(0) {
		v104 = v5
		goto L19
	} else {
		goto L28
	}
L28:
	;
	v95 = v92
	goto L20
L29:
	;
	v104 = int32(1)
	goto L19
L30:
	;
	if v104 == int32(0) {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v112 = v11 + int32(8)
	v113 = m.G0
	v115 = v113 - int32(16)
	m.G0 = v115
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v115 + int32(4)
	goto L32
L32:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 20, 4)))
	v129 = F_alloc_root(m, v127, int32(84))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v129 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	m.ExcPending = 0
	m.G0 = v115
	F__ZSt9terminatev(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L4
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 108, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 4)))
	v139 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v129, v126, v137, v138, v118)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L4
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L41
L40:
	;
	goto L39
L41:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 20, 4)))
	v143 = F_alloc_root(m, v141, int32(8))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v143 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	m.ExcPending = 0
	m.G0 = v115
	F__ZSt9terminatev(m)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L4
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v172 = m.T0[v171].(func(*base.Module, int32, int32) int32)(m, l1, v115+int32(4))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L4
	} else {
		goto L50
	}
L47:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(0)
	goto L46
L48:
	;
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(18586424)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v143
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v162
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4))) = v164 + int32(1)
	goto L46
L50:
	;
	m.G0 = v115 + int32(16)
	goto L3
L51:
	;
	v189 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 1))) = uint8(v189)
	goto L54
L52:
	;
	goto L53
L53:
	;
	{
		m.ExcTag = uint32(v182)
		m.ExcVals[0] = uint64(v183)
		m.ExcPending = 1
	}
	goto L58
L54:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 116, 4)))
	F_my_free(m, v191)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L53
L56:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L55
L58:
	;
	return int32(0)
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	v211 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 1))) = uint8(v211)
	goto L63
L61:
	;
	goto L62
L62:
	;
	m.G0 = v11 + int32(144)
	return int32(0)
L63:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 116, 4)))
	F_my_free(m, v213)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L62
L65:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L58
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN13Explain_query9get_unionEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(l1) < base.Ui32(v4) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+l1<<(uint(int32(2))%32))), 0, 4)))
		v11 = v10
	} else {
		v11 = int32(0)
	}
	return v11
}
