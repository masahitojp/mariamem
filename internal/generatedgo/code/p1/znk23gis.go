package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK23Gis_geometry_collection7get_mbrEP3MBRPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v91 int32
	_ = v91
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = v15 + int32(4)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v18) < base.Ui32(v17) {
		v91 = v14
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v91
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v17
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v22 = m.G1
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(372))), 0, 4)))
	goto L6
L4:
	;
	v77 = v17
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
	v91 = int32(0)
	goto L1
L6:
	;
	v27 = F__Z19check_stack_overrunP3THDlPh(m, v25, int32(16000))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	if v27 != 0 {
		v91 = v14
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v35 = v31
	v37 = v20
	goto L10
L10:
	;
	v42 = v35 + int32(5)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v43) < base.Ui32(v42) {
		v91 = v14
		goto L1
	} else {
		goto L12
	}
L11:
	;
	v77 = v71
	goto L5
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v42
	if base.Ui32(v45-int32(8)) < base.Ui32(int32(-7)) {
		v91 = v14
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45<<(uint(int32(2))%32))), 18561200, 4)))
	if v53 == int32(0) {
		v91 = v14
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	if v57 == int32(0) {
		v91 = v14
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = v61
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4))) = v63
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 40, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32, int32, int32) int32)(m, v57, l1, v12+int32(12))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	if v69 != 0 {
		v91 = v14
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v73 = v37 - int32(1)
	if v73 != 0 {
		v35 = v71
		v37 = v73
		goto L10
	} else {
		goto L19
	}
L19:
	;
	goto L11
}
func F__ZNK23Gis_geometry_collection8is_validEPi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v121 int32
	_ = v121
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
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v189 int32
	_ = v189
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v3
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, l0, v14+int32(32))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(48)
	return v189
L2:
	;
	return int32(0)
L3:
	;
	if v23 != 0 {
		v189 = int32(1)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v29 = v14 + int32(12)
	v39 = int32(1)
	v41 = v3
	goto L8
L6:
	;
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	v189 = int32(0)
	goto L1
L8:
	;
	v42, v42__h = 0x0, 0x0
	v43 = int32(0)
	base.Simd_p_v128_store(m, v29, v43, v42, v42__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 2))) = uint16(v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(18521900)
	v50 = F__ZN13Binary_string10real_allocEm(m, v29, v43)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L2
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	goto L12
L11:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v151 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v55 = F__ZN13Binary_string11realloc_rawEm(m, v29, v52+int32(11))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v138 != 0 {
		goto L33
	} else {
		goto L34
	}
L14:
	;
	v117 = int32(m.ExcTag)
	v118 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v121 == int32(1) {
		goto L25
	} else {
		goto L26
	}
L15:
	;
	v57 = int32(0)
	v58 = int32(1)
	if v55 != 0 {
		v147 = v58
		v149 = v57
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v52+int32(10))), 0, 1))) = uint8(v63)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v66)), 0, 4))) = v63
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v70 + int32(4)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 112, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32, int32, int32) int32)(m, l0, v39, v14+int32(8))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	if v78 != 0 {
		v147 = v58
		v149 = v57
		goto L11
	} else {
		goto L18
	}
L18:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if base.Ui32(v80) < base.Ui32(int32(9)) {
		v147 = v58
		v149 = v57
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 5, 4)))
	if base.Ui32(v84-int32(8)) < base.Ui32(int32(-7)) {
		v147 = v58
		v149 = v57
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(int32(2))%32))), 18561200, 4)))
	if v91 == int32(0) {
		v147 = v58
		v149 = v57
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 20, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v14+int32(36))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L14
	} else {
		goto L22
	}
L22:
	;
	if v97 == int32(0) {
		v147 = v58
		v149 = v57
		goto L11
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4))) = v80 + v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v83 + int32(9)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 68, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32, int32) int32)(m, v97, v14+int32(4))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L14
	} else {
		goto L24
	}
L24:
	;
	goto L13
L25:
	;
	v124 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v124)
	goto L28
L26:
	;
	goto L27
L27:
	;
	{
		m.ExcTag = uint32(v117)
		m.ExcVals[0] = uint64(v118)
		m.ExcPending = 1
	}
	goto L2
L28:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F_my_free(m, v126)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L2
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	v139 = v41
	goto L35
L34:
	;
	v139 = int32(0)
	goto L35
L35:
	;
	if v110 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v140 = int32(1)
	goto L38
L37:
	;
	v140 = v139
	goto L38
L38:
	;
	v141 = int32(0)
	v147 = v140
	v149 = base.B2i32(v110 == v141) & base.B2i32(v138 != v141)
	goto L11
L39:
	;
	v154 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v154)
	goto L42
L40:
	;
	goto L41
L41:
	;
	if v149 == int32(0) {
		v189 = v147
		goto L1
	} else {
		goto L47
	}
L42:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F_my_free(m, v156)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L2
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	v168 = v39 + int32(1)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	if base.Ui32(v168) <= base.Ui32(v169) {
		v39 = v168
		v41 = v147
		goto L8
	} else {
		goto L48
	}
L48:
	;
	goto L9
}
