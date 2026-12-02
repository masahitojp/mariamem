package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11select_dump9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(800)
	m.G0 = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v13 + int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(32)
	goto L2
L1:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
	if v153 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L2:
	;
	if base.Ui64(v13) <= base.Ui64(int64(1)) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v152 = int32(1)
	goto L1
L4:
	;
	v122 = int32(m.ExcTag)
	v123 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
	if v126 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L5:
	;
	v31 = l0 + int32(40)
	v33 = l1
	goto L8
L6:
	;
	goto L7
L7:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2516, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 688, 4)))
	F_my_message(m, int32(1172), v110, int32(0))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L32
	}
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	if v41 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v103 + v100
	v33 = v40
	goto L8
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 216, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, v41, v11+int32(8))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 10340, 4))) = v95 | int32(65536)
	v152 = int32(0)
	goto L1
L14:
	;
	if v46 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(v51+int32(1)) <= base.Ui32(v50) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	if base.Ui32(v67+v68) <= base.Ui32(v66) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v55)
	v100 = int32(1)
	goto L10
L19:
	;
	goto L20
L20:
	;
	v60 = F__my_b_write(m, v31, int32(8951523), int32(1))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	if v60 == int32(0) {
		v33 = v40
		goto L8
	} else {
		goto L22
	}
L22:
	;
	v152 = int32(1)
	goto L1
L23:
	;
	if v68 == int32(0) {
		v33 = v40
		goto L8
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v76 = F__my_b_write(m, v31, v65, v68)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L4
	} else {
		goto L28
	}
L26:
	;
	if v68 == int32(0) {
		v100 = v68
		goto L10
	} else {
		goto L27
	}
L27:
	;
	base.MemoryCopy(m, v67, v65, v68)
	v100 = v68
	goto L10
L28:
	;
	if v76 == int32(0) {
		v33 = v40
		goto L8
	} else {
		goto L29
	}
L29:
	;
	v80 = m.G1
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(368))), 0, 4)))
	goto L30
L30:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v84
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l0 + int32(208)
	F_my_error(m, int32(1026), int32(0), v11)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L4
	} else {
		goto L31
	}
L31:
	;
	v152 = int32(1)
	goto L1
L32:
	;
	goto L3
L33:
	;
	v129 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v129)
	goto L36
L34:
	;
	goto L35
L35:
	;
	{
		m.ExcTag = uint32(v122)
		m.ExcVals[0] = uint64(v123)
		m.ExcPending = 1
	}
	goto L40
L36:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	F_my_free(m, v131)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L35
L38:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L37
L40:
	;
	return int32(0)
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	v156 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v156)
	goto L45
L43:
	;
	goto L44
L44:
	;
	m.G0 = v11 + int32(800)
	return v152
L45:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	F_my_free(m, v158)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L44
L47:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L40
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11select_send16abort_result_setEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v3 != int32(1) {
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 10476, 4)))
		if v7 == int32(0) {
		} else {
			v10 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v10)
		}
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
	m.T0[v14].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		return
	}
}
func F__ZN11select_send8send_eofEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int64
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v113 int64
	_ = v113
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16248, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 556, 4)))
	if v15 == int32(5) {
		v132 = int32(1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 48, 4)))
	m.T0[v135].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L26
	} else {
		goto L33
	}
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10064, 8))) = int64(-1)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16248, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 556, 4)))
	switch v22 - int32(4) {
	case 0:
		goto L6
	case 1, 2:
		goto L4
	default:
		goto L5
	}
L3:
	;
	v50 = int32(0)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 48, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	if v53 != 0 {
		v132 = v50
		goto L1
	} else {
		goto L16
	}
L4:
	;
	goto L3
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10476, 4)))
	if v31 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10476, 4)))
	if v25 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 688, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v26 + v28
	goto L3
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 552, 4))) = v37
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 564, 1))))
	if v41 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 536, 8))) = int64(0)
	v37 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 688, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
	v37 = v36
	goto L8
L12:
	;
	v42 = int32(4)
	goto L14
L13:
	;
	v42 = int32(2)
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 556, 4))) = v42
	if v41 == int32(0) {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 560, 4))) = int32(4)
	goto L4
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 9936, 4)))
	v59 = v54 + int32(24)
	goto L17
L17:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if v64 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16536, 8)))
	if v70 != int64(0) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 1))))
	if v65&int32(1) == int32(0) {
		v59 = v64
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	v132 = v50
	goto L1
L23:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 10460, 1))))
	v74 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 10460, 1))) = uint8(v74)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2516, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 808, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v79
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v70
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v51, int32(1), int32(4202), v78, v10)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v92 = v51
	goto L25
L25:
	;
	v98 = m.G0
	v99 = int32(16)
	v100 = v98 - v99
	m.G0 = v100
	v103 = F___clock_gettime(m, int32(1), v100)
	mBase = m.M
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	v105 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4))))
	m.G0 = v100 + v99
	goto L28
L26:
	;
	return int32(0)
L27:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 10460, 1))) = uint8(v73)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16536, 8))) = int64(0)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v92 = v91
	goto L25
L28:
	;
	v113 = base.I64_div_u_s(v105+v104*int64(1000000000), int64(1000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 7464, 8))) = v113
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1840, 8)))
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 7456, 8)))
	if base.Ui64(v115+v116) <= base.Ui64(v113) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10340, 4))) = v119 | int32(2048)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1212, 4)))
	F__ZN8Protocol13end_statementEv(m, v124)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L26
	} else {
		goto L32
	}
L32:
	;
	v132 = v50
	goto L1
L33:
	;
	m.G0 = v10 + int32(16)
	return v132
}
func F__ZN11select_unit14update_counterEP5Fieldx(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v67 int64
	_ = v67
	var v70 int64
	_ = v70
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int64
	_ = v93
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v100 int64
	_ = v100
	var v104 int32
	_ = v104
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 424, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
		base.MemoryCopy(m, v10, v11, v9)
	} else {
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int64, int32) int32)(m, l1, l2, int32(0))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 3564, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 3564, 4))) = v26 + int32(1)
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10112, 8)))
		v34 = v32 + int64(1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10112, 8))) = v34
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4)))
		v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4544, 8)))
		if base.Ui64(v37) < base.Ui64(v34) {
			F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v31)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1064, 4)))
				if v41 == int32(0) {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 652, 4)))
					v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, v23, v22, v21)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						return v46
					}
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
					v53 = m.G0
					v55 = v53 - int32(16)
					m.G0 = v55
					v58 = F_gettimeofday(m, v55)
					mBase = m.M
					if v58 == int32(0) {
						v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 8)))
						v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8)))
						v70 = v61 + v62*int64(1000000)
					} else {
						v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
						v70 = v67 + int64(1)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v70
					m.G0 = v55 + int32(16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 8))) = v70
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10640, 4)))
					if v77 != 0 {
						v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8)))
						v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10648, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8))) = v78 + (v70 - v79)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10640, 4))) = int32(0)
					} else {
					}
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 652, 4)))
					v87 = m.T0[v86].(func(*base.Module, int32, int32, int32) int32)(m, v23, v22, v21)
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int32(0)
					} else {
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1064, 4)))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 32, 4)))
						v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v93 + int64(1)
						v97 = F_my_timer_microseconds(m)
						mBase = m.M
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 8)))
						v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 8))) = v97 - v98 + v100
						F__Z24process_gap_time_trackerP3THDy(m, v91, v97)
						mBase = m.M
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4)))
						if v104 != 0 {
							F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v91, v104, v97)
							mBase = m.M
						} else {
						}
						return v87
					}
				}
			}
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1064, 4)))
			if v41 == int32(0) {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 652, 4)))
				v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, v23, v22, v21)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					return v46
				}
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
				v53 = m.G0
				v55 = v53 - int32(16)
				m.G0 = v55
				v58 = F_gettimeofday(m, v55)
				mBase = m.M
				if v58 == int32(0) {
					v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 8)))
					v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8)))
					v70 = v61 + v62*int64(1000000)
				} else {
					v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
					v70 = v67 + int64(1)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v70
				m.G0 = v55 + int32(16)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 8))) = v70
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10640, 4)))
				if v77 != 0 {
					v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8)))
					v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10648, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8))) = v78 + (v70 - v79)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10640, 4))) = int32(0)
				} else {
				}
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 652, 4)))
				v87 = m.T0[v86].(func(*base.Module, int32, int32, int32) int32)(m, v23, v22, v21)
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					return int32(0)
				} else {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1064, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 32, 4)))
					v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v93 + int64(1)
					v97 = F_my_timer_microseconds(m)
					mBase = m.M
					v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 8)))
					v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 8))) = v97 - v98 + v100
					F__Z24process_gap_time_trackerP3THDy(m, v91, v97)
					mBase = m.M
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4)))
					if v104 != 0 {
						F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v91, v104, v97)
						mBase = m.M
					} else {
					}
					return v87
				}
			}
		}
	}
}
