package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m *base.Module, l0 int32) int32 {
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
	if base.Ui32(int32(536870912)) <= base.Ui32(l0) {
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
	v28 = l0 << (uint(int32(3)) % 32)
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
