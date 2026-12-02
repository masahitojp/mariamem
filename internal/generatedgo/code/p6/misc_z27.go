package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z27fill_optimizer_costs_tablesP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v6 = F_process_optimizer_costs(m, int32(11507), v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__Z27initialize_data_type_pluginPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 8))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v15 == v2 {
		v31 = v2
		m.G0 = v7 + int32(16)
		return v31
	} else {
		v19 = m.T0[v15].(func(*base.Module, int32) int32)(m, int32(0))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v19 == int32(0) {
				v31 = v2
				m.G0 = v7 + int32(16)
				return v31
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v25
				F__Z15sql_print_errorPKcz(m, int32(8837669), v7)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					v31 = int32(1)
					m.G0 = v7 + int32(16)
					return v31
				}
			}
		}
	}
}
func F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4161, 1))))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 481, 1))))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	if v12 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 630, 1))))
	v15 = v13 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 630, 1))) = uint8(v15)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v18 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10462, 1))) = uint8(v18)
	v20 = int32(0)
	if l2 == v20 {
		v180 = v20
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v182 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 10462, 1))) = uint8(v182)
	return v180
L8:
	;
	if l2&int32(1) == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	if l2 == int32(1) {
		v180 = int32(0)
		goto L7
	} else {
		goto L14
	}
L10:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559856, 0, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32, int32) int32)(m, v27, l0, l1)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v30 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v180 = int32(1)
	goto L7
L14:
	;
	if l2&int32(2) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if base.Ui32(l2) < base.Ui32(int32(4)) {
		v180 = int32(0)
		goto L7
	} else {
		goto L19
	}
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559860, 0, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, v44, l0, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	if v47 == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v180 = int32(1)
	goto L7
L19:
	;
	if l2&int32(4) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if base.Ui32(l2) < base.Ui32(int32(8)) {
		v180 = int32(0)
		goto L7
	} else {
		goto L24
	}
L21:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559864, 0, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32, int32, int32) int32)(m, v59, l0, l1)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	if v62 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v180 = int32(1)
	goto L7
L24:
	;
	if v11&int32(4) != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v74 = int32(415)
	goto L27
L26:
	;
	v74 = int32(487)
	goto L27
L27:
	;
	if l2&int32(8) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if base.Ui32(l2) < base.Ui32(int32(16)) {
		v180 = int32(0)
		goto L7
	} else {
		goto L33
	}
L29:
	;
	if v74&int32(8) == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559868, 0, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32) int32)(m, v83, l0, l1)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L11
	} else {
		goto L31
	}
L31:
	;
	if v86 == int32(0) {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v180 = int32(1)
	goto L7
L33:
	;
	if l2&int32(16) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if base.Ui32(l2) < base.Ui32(int32(32)) {
		v180 = int32(0)
		goto L7
	} else {
		goto L39
	}
L35:
	;
	if v74&int32(16) == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559872, 0, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32, int32, int32) int32)(m, v102, l0, l1)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L11
	} else {
		goto L37
	}
L37:
	;
	if v105 == int32(0) {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	v180 = int32(1)
	goto L7
L39:
	;
	if l2&int32(32) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if base.Ui32(l2) < base.Ui32(int32(64)) {
		v180 = int32(0)
		goto L7
	} else {
		goto L45
	}
L41:
	;
	if v74&int32(32) == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559876, 0, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32, int32, int32) int32)(m, v121, l0, l1)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L11
	} else {
		goto L43
	}
L43:
	;
	if v124 == int32(0) {
		goto L40
	} else {
		goto L44
	}
L44:
	;
	v180 = int32(1)
	goto L7
L45:
	;
	if l2&int32(64) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if base.Ui32(l2) < base.Ui32(int32(128)) {
		v180 = int32(0)
		goto L7
	} else {
		goto L51
	}
L47:
	;
	if v74&int32(64) == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559880, 0, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32, int32) int32)(m, v140, l0, l1)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L11
	} else {
		goto L49
	}
L49:
	;
	if v143 == int32(0) {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	v180 = int32(1)
	goto L7
L51:
	;
	if l2&int32(128) == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	if base.Ui32(l2) < base.Ui32(int32(256)) {
		v180 = int32(0)
		goto L7
	} else {
		goto L56
	}
L53:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559884, 0, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32, int32, int32) int32)(m, v155, l0, l1)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L11
	} else {
		goto L54
	}
L54:
	;
	if v158 == int32(0) {
		goto L52
	} else {
		goto L55
	}
L55:
	;
	v180 = int32(1)
	goto L7
L56:
	;
	if l2&int32(256) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v180 = int32(0)
	goto L7
L58:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559888, 0, 4)))
	v173 = m.T0[v172].(func(*base.Module, int32, int32, int32) int32)(m, v170, l0, l1)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L11
	} else {
		goto L59
	}
L59:
	;
	if v173 == int32(0) {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v180 = int32(1)
	goto L7
}
func F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v34 int32
	_ = v34
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v13 = v11 & int32(7)
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	v161 = F__ZL38rec_get_converted_size_comp_prefix_lowILb0ELb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_tb(m, l0, v28, v27, l2, v26, int32(0))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L39
	} else {
		goto L42
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8705966), int32(1336))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L39
	} else {
		goto L41
	}
L3:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v144 = int32(1)
	v148 = F__ZL38rec_get_converted_size_comp_prefix_lowILb0ELb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_tb(m, l0, v142, v143-v144, l2, v144, int32(0))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L39
	} else {
		goto L40
	}
L4:
	;
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v11 != int32(52) {
		goto L1
	} else {
		goto L11
	}
L5:
	;
	switch v13 - int32(1) {
	case 0:
		goto L3
	default:
		goto L2
	case 3:
		v26 = v13
		goto L4
	}
L6:
	;
	goto L7
L7:
	;
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if base.Ui32(int32(base.Ui32(v19)>>(uint(int32(20))%32))&int32(1023)) < base.Ui32(v18) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v25 = int32(4)
	goto L10
L9:
	;
	v25 = int32(0)
	goto L10
L10:
	;
	v26 = v25
	goto L4
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v34 = int32(1023)
	if base.Ui32(int32(-129)) < base.Ui32(int32(base.Ui32(v31)>>(uint(int32(20))%32))&v34-v27) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v49 = int32(1)
	goto L14
L13:
	;
	v49 = int32(2)
	goto L14
L14:
	;
	v52 = int32(base.Ui32(int32(base.Ui32(v31)>>(uint(int32(10))%32))&v34+int32(7))>>(uint(int32(3))%32)) + v49 + int32(5)
	if v27 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if l2 != 0 {
		goto L36
	} else {
		goto L37
	}
L16:
	;
	v132 = int32(0)
	v135 = v52
	goto L15
L17:
	;
	goto L18
L18:
	;
	v58 = v28 + v27*int32(20)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v66 = int32(0)
	v69 = v28
	v71 = v66
	v72 = v66
	v73 = int32(base.Ui32(v59)>>(uint(int32(10))%32))&int32(1023) + int32(2)
	v74 = v52
	goto L19
L19:
	;
	if v73 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v132 = v119
	v135 = v120
	goto L15
L21:
	;
	v80 = int32(20)
	v81 = v71 + v80
	v83 = v69 + v80
	if v83 == v58 {
		v132 = v81
		v135 = v74
		goto L15
	} else {
		goto L24
	}
L22:
	;
	v85 = v69
	v86 = v71
	goto L23
L23:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
	if v87 != int32(-1) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v85 = v83
	v86 = v81
	goto L23
L25:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v91 = v90 + v72
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(9))), 0, 2))))
	if v94&int32(16368) != 0 {
		v116 = v74
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v119 = v86
	v120 = v74
	goto L27
L27:
	;
	v127 = v85 + int32(20)
	if base.Ui32(v127) < base.Ui32(v58) {
		v69 = v127
		v71 = v119
		v72 = v72 + int32(12)
		v73 = v73 - int32(1)
		v74 = v120
		goto L19
	} else {
		goto L35
	}
L28:
	;
	v119 = v86 + v87
	v120 = v116
	goto L27
L29:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 1))))
	if v97&int32(1) != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v116 = v74 + int32(2)
	goto L28
L31:
	;
	if base.Ui32(v87) < base.Ui32(int32(128)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v116 = v74 + int32(1)
	goto L28
L33:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	if v103&int32(16711680) != 0 {
		goto L30
	} else {
		goto L34
	}
L34:
	;
	switch v103&int32(255) - int32(5) {
	case 0, 9:
		goto L30
	default:
		goto L32
	}
L35:
	;
	goto L20
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v135
	goto L38
L37:
	;
	goto L38
L38:
	;
	return v132 + v135
L39:
	;
	return int32(0)
L40:
	;
	return v148 + int32(4)
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	return v161
}
func F__Z27unpack_to_base_table_fieldsP5TABLE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 188, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 192, 4)))
	if v4 != v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(68))), 0, 4)))
	m.T0[v11].(func(*base.Module, int32))(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v15 = v7 + int32(76)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 192, 4)))
	if v15 != v16 {
		v7 = v15
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
