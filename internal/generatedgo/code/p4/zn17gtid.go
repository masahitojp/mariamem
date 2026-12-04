package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Gtid_index_writer24process_gtid_check_batchEjPK8rpl_gtidPPS0_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v143 int32
	_ = v143
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	v10 = l0 + int32(544)
	v11 = F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid(m, v10, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32) int32)(m, l0, int32(8420996))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8)))
	v23 = base.I64_extend_i32_u(l1)
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	if base.Ui64(v23-v24) < base.Ui64(v22) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return int32(1)
L7:
	;
	v27 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v27
	return v27
L8:
	;
	goto L9
L9:
	;
	v33 = int32(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v35 == v33 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414784, 0, 4)))
	v58 = F_my_malloc(m, v52<<(uint(int32(4))%32), int32(0))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L17
	}
L11:
	;
	v52 = int32(0)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v40 = v33
	v41 = v33
	goto L14
L14:
	;
	v42 = F_my_hash_element(m, v10, v41)
	mBase = m.M
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	v44 = v43 + v40
	v46 = v41 + int32(1)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if base.Ui32(v46) < base.Ui32(v47) {
		v40 = v44
		v41 = v46
		goto L14
	} else {
		goto L16
	}
L15:
	;
	v52 = v44
	goto L10
L16:
	;
	goto L15
L17:
	;
	if v58 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, l0, int32(8420881))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v69 = int32(0)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v78 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	return int32(1)
L22:
	;
	if v170 != 0 {
		goto L44
	} else {
		goto L45
	}
L23:
	;
	v82 = v69
	v84 = v69
	goto L26
L24:
	;
	goto L25
L25:
	;
	v170 = int32(0)
	goto L22
L26:
	;
	v91 = F_my_hash_element(m, v10, v84)
	mBase = m.M
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 68, 4)))
	if v92 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L25
L28:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4)))
	v100 = v82
	v101 = int32(0)
	goto L31
L29:
	;
	v133 = v82
	goto L30
L30:
	;
	v143 = v84 + int32(1)
	if v143 != v78 {
		v82 = v133
		v84 = v143
		goto L26
	} else {
		goto L43
	}
L31:
	;
	if base.Ui32(v101) < base.Ui32(v95) {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v133 = v125
	goto L30
L33:
	;
	v128 = v101 + int32(1)
	if base.Ui32(v128) <= base.Ui32(v95) {
		v100 = v125
		v101 = v128
		goto L31
	} else {
		goto L42
	}
L34:
	;
	if base.Ui32(v52) <= base.Ui32(v100) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v110 = F_my_hash_element(m, v91+int32(4), v101)
	mBase = m.M
	if v110 != v92 {
		v113 = v110
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 68, 4)))
	v113 = v112
	goto L34
L38:
	;
	v125 = v100
	goto L33
L39:
	;
	v170 = int32(1)
	goto L22
L40:
	;
	goto L41
L41:
	;
	v119 = int32(0)
	base.Simd_p_fx462(m, v113, v58, v100)
	v125 = v100 + int32(1)
	goto L33
L42:
	;
	goto L32
L43:
	;
	goto L27
L44:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v174 = m.T0[v173].(func(*base.Module, int32, int32) int32)(m, l0, int32(8420938))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L1
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	F__ZN21rpl_binlog_state_base12reset_nolockEv(m, v10)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L1
	} else {
		goto L49
	}
L47:
	;
	F_my_free(m, v58)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	return int32(1)
L49:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v52
	return int32(0)
}
