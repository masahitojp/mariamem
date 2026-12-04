package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ha_myisammrg13external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	v4 = int32(0)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 1))))
	if v6 == v4 {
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
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v12 == v13 {
		v65 = v4
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v72
L5:
	;
	v72 = v65
	goto L4
L6:
	;
	if l2 != int32(2) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v17 = v12
	goto L10
L8:
	;
	goto L9
L9:
	;
	v48 = v12
	v51 = v4
	goto L23
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v23 = F_mi_lock_database(m, v22, l2)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	if v23 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v28 = v17 - int32(16)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if base.Ui32(v28) < base.Ui32(v29) {
		v72 = v23
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v45 = v17 + int32(16)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v45 != v46 {
		v17 = v45
		goto L10
	} else {
		goto L22
	}
L17:
	;
	v31 = v28
	goto L18
L18:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v38 = F_mi_lock_database(m, v36, int32(2))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L12
	} else {
		goto L20
	}
L19:
	;
	v72 = v23
	goto L4
L20:
	;
	v41 = v31 - int32(16)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if base.Ui32(v42) <= base.Ui32(v41) {
		v31 = v41
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v65 = v4
	goto L5
L23:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v55 = F_mi_lock_database(m, v53, int32(2))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L12
	} else {
		goto L25
	}
L24:
	;
	v65 = v57
	goto L5
L25:
	;
	if v55 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v57 = v55
	goto L28
L27:
	;
	v57 = v51
	goto L28
L28:
	;
	v59 = v48 + int32(16)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v59 != v60 {
		v48 = v59
		v51 = v57
		goto L23
	} else {
		goto L29
	}
L29:
	;
	goto L24
}
func F__ZN12ha_myisammrg14index_read_mapEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v8 = F_myrg_rkey(m, v6, l1, v7, l2, l3, l4)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN12ha_partition15end_bulk_deleteEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int64
	_ = v58
	var v59 int64
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int64
	_ = v72
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	v5 = int64(0)
	v11, v11__h = 0x0, 0x0
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v19 = v17
	v20 = v14 + int32(4)
	v21 = int32(0)
	goto L1
L1:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 140, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 8))) = int64(0)
	v43, v43__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(1040), v43, v43__h)
	base.Simd_p_v128_store(m, l0, int32(1024), v11, v11__h)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v52 = int32(0)
	v55 = v5
	v56 = v5
	v57 = v5
	v58 = v5
	v59 = v5
	goto L9
L3:
	;
	return int32(0)
L4:
	;
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v37 = v33
	goto L7
L6:
	;
	v37 = v21
	goto L7
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v38 != 0 {
		v19 = v38
		v20 = v20 + int32(4)
		v21 = v37
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L2
L9:
	;
	v64 = v52 + v49
	v66 = v52 >> (uint(int32(2)) % 32)
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(base.Ui32(v66)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v72)>>(uint(base.I64_extend_i32_u(v66))%64))&int64(1)) != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	return v37
L11:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1024, 8)))
	v80 = v79 + v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 8))) = v80
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1032, 8)))
	v83 = v82 + v58
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 8))) = v83
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1040, 8)))
	v86 = v85 + v57
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 8))) = v86
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1048, 8)))
	v89 = v88 + v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 8))) = v89
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1056, 8)))
	v92 = v91 + v55
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 8))) = v92
	v95 = v92
	v96 = v89
	v97 = v86
	v98 = v83
	v99 = v80
	goto L13
L12:
	;
	v95 = v55
	v96 = v56
	v97 = v57
	v98 = v58
	v99 = v59
	goto L13
L13:
	;
	v100 = int32(4)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v100)), 0, 4)))
	if v104 != 0 {
		v52 = v52 + v100
		v55 = v95
		v56 = v96
		v57 = v97
		v58 = v98
		v59 = v99
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
}
func F__ZN12ha_partition15read_range_nextEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 366, 1))))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))))
	if v7 == int32(1) {
		v12 = F__ZN12ha_partition19handle_ordered_nextEPhb(m, l0, v6, v4&int32(1))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return v12
		}
	} else {
		v19 = F__ZN12ha_partition21handle_unordered_nextEPhb(m, l0, v6, v4&int32(1))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			return v19
		}
	}
}
func F__ZN12ha_partition16change_table_ptrEP5TABLEP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v15 = v11
	v16 = v8 + int32(4)
	goto L4
L2:
	;
	goto L3
L3:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4)))
	if v29 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
	m.T0[v18].(func(*base.Module, int32, int32, int32))(m, v15, l1, l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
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
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v21 != 0 {
		v15 = v21
		v16 = v16 + int32(4)
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	return
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v32 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v40 = v32
	v41 = v29 + int32(4)
	goto L12
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4)))
	m.T0[v43].(func(*base.Module, int32, int32, int32))(m, v40, l1, l2)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L6
	} else {
		goto L14
	}
L13:
	;
	goto L9
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v46 != 0 {
		v40 = v46
		v41 = v41 + int32(4)
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
}
func F__ZN12ha_partition16check_and_repairEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v9 = v8
	v11 = v5 + int32(4)
	goto L1
L1:
	;
	v13 = F__ZN7handler19ha_check_and_repairEP3THD(m, v9, l1)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return v13
L3:
	;
	return int32(0)
L4:
	;
	if v13 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v19 != 0 {
		v9 = v19
		v11 = v11 + int32(4)
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L2
L8:
	;
	goto L7
}
func F__ZN12ha_partition22discover_check_versionEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN12ha_partition22pre_direct_update_rowsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v10)
	v13 = v7 + int32(8)
	v16 = F__ZN12ha_partition18direct_update_rowsEPyS0_(m, l0, v13, v13)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v9)
		m.G0 = v7 + int32(16)
		return v16
	}
}
func F__ZN12ha_partition23return_record_by_parentEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+v3<<(uint(int32(2))%32))), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 464, 4)))
	m.T0[v9].(func(*base.Module, int32))(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		return
	}
}
func F__ZN12ha_partition24try_semi_consistent_readEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v77 int64
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v7 = v5 + int32(168)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if base.Ui32(v11) <= base.Ui32(v12) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v39) < base.Ui32(v40) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v15 = int32(0)
	v16 = v11
	goto L5
L3:
	;
	goto L4
L4:
	;
	v39 = int32(-1)
	goto L1
L5:
	;
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	if v19 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v39 = base.I32_wrap_i64(base.I64_ctz(v19)) + v15
	goto L1
L8:
	;
	goto L9
L9:
	;
	v28 = v16 + int32(8)
	if base.Ui32(v28) <= base.Ui32(v12) {
		v15 = v15 - int32(-64)
		v16 = v28
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v44 = v39
	goto L14
L12:
	;
	goto L13
L13:
	;
	return
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v44<<(uint(int32(2))%32))), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 356, 4)))
	m.T0[v52].(func(*base.Module, int32, int32))(m, v50, l1)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	return
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v57 = v55 + int32(168)
	v62 = int32(-1)
	v64 = v44 + int32(1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4)))
	if base.Ui32(v65) <= base.Ui32(v64) {
		v117 = v62
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v126) < base.Ui32(v127) {
		v44 = v126
		goto L14
	} else {
		goto L31
	}
L19:
	;
	v126 = v117
	goto L18
L20:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v72 = v67 + int32(base.Ui32(v64)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	v77 = v73 & (int64(-1) << (uint(base.I64_extend_i32_u(v64)) % 64))
	if v77 == int64(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v83 = v72 + int32(8)
	v84 = v64
	goto L24
L22:
	;
	goto L23
L23:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v77)>>(uint(base.I64_extend_i32_u(v64&int32(63)))%64)))&int32(1) != 0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	if base.Ui32(v80) < base.Ui32(v83) {
		v117 = v62
		goto L19
	} else {
		goto L26
	}
L25:
	;
	v126 = base.I32_wrap_i64(base.I64_ctz(v92)) | v91&int32(-64)
	goto L18
L26:
	;
	v91 = v84 - int32(-64)
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8)))
	if v92 == int64(0) {
		v83 = v83 + int32(8)
		v84 = v91
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v126 = v64
	goto L18
L29:
	;
	goto L30
L30:
	;
	v117 = base.I32_wrap_i64(base.I64_ctz(v77)) | v64&int32(-64)
	goto L19
L31:
	;
	goto L15
}
func F__ZN12ha_partition26multi_range_key_create_keyEP15st_range_seq_ifPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v262 int64
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int64
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int64
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int64
	_ = v399
	var v408 int32
	_ = v408
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v445 int64
	_ = v445
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v503 int32
	_ = v503
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1728, 4)))
	v23 = int32(base.Ui32(v17+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	base.MemoryFill(m, v24, int32(0), v23)
	goto L3
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 4))) = int32(0)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v31 = v29 << (uint(int32(2)) % 32)
	if v31 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1768, 4)))
	base.MemoryFill(m, v32, int32(0), v31)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v36 = l0 + int32(1764)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4)))
	if v37 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	m.G0 = v15 + int32(32)
	return v503
L8:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v67 != 0 {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 8))) = int64(68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v36
	v43 = int32(16)
	v46 = F_my_multi_malloc(m, v43, v15+v43)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v37
	goto L8
L12:
	;
	return int32(0)
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4))) = v46
	if v46 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v503 = int32(128)
	goto L7
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(1)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4)))
	v57 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v57
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = v57
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 64, 4))) = v57
	goto L8
L17:
	;
	v68 = int32(0)
	v73 = v68
	v74 = v68
	goto L20
L18:
	;
	goto L19
L19:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v125 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4))) = v125
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 4))) = v125
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32, int32) int32)(m, l2, v130+int32(20))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L12
	} else {
		goto L29
	}
L20:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4)))
	v83 = v82 + v73
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1772, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v73)), 0, 4)))
	if v86 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L19
L22:
	;
	v109 = v74 + int32(1)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v109) < base.Ui32(v110) {
		v73 = v73 + int32(4)
		v74 = v109
		goto L20
	} else {
		goto L28
	}
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v83
	v93 = F_my_multi_malloc(m, int32(48), v15)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L12
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v86
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v73)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(0)
	goto L22
L26:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1772, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v73)), 0, 4))) = v93
	if v93 != 0 {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v503 = int32(128)
	goto L7
L28:
	;
	goto L21
L29:
	;
	if v134 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	goto L33
L31:
	;
	goto L32
L32:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 4)))
	if v382 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L33:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 4))) = v152 + int32(1)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v158 = v156 + int32(20)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 20, 4)))
	if v159 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L32
L35:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 24, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	if v161 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v186 = v156
	goto L37
L37:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 36, 4)))
	if v189 != 0 {
		goto L51
	} else {
		goto L52
	}
L38:
	;
	if v160 != 0 {
		goto L48
	} else {
		goto L49
	}
L39:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4)))
	if base.Ui32(v160) <= base.Ui32(v162) {
		v179 = v159
		v180 = v161
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v167 = F_my_malloc(m, v160, int32(16))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L12
	} else {
		goto L44
	}
L42:
	;
	F_my_free(m, v161)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L12
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4))) = v167
	if v167 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v503 = int32(128)
	goto L7
L46:
	;
	goto L47
L47:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 12, 4))) = v160
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
	v179 = v176
	v180 = v178
	goto L38
L48:
	;
	base.MemoryCopy(m, v180, v179, v160)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v183
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v186 = v185
	goto L37
L51:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 4)))
	if v191 != 0 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v217 = v186
	goto L53
L53:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 60, 4))) = v221
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 52, 4))) = v223
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	if v225 != 0 {
		goto L70
	} else {
		goto L71
	}
L54:
	;
	if v190 != 0 {
		goto L64
	} else {
		goto L65
	}
L55:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 16, 4)))
	if base.Ui32(v190) <= base.Ui32(v192) {
		v210 = v189
		v211 = v191
		goto L54
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v197 = F_my_malloc(m, v190, int32(16))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L12
	} else {
		goto L60
	}
L58:
	;
	F_my_free(m, v191)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L12
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4))) = v197
	if v197 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v503 = int32(128)
	goto L7
L62:
	;
	goto L63
L63:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 16, 4))) = v190
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 36, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 8, 4)))
	v210 = v206
	v211 = v208
	goto L54
L64:
	;
	base.MemoryCopy(m, v211, v210, v190)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 36, 4))) = v214
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v217 = v216
	goto L53
L67:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 64, 4)))
	if v337 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L68:
	;
	v251 = v245 << (uint(int32(2)) % 32)
	v252 = v245
	goto L76
L69:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 36, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	F__Z17get_partition_setPK5TABLEPhjPK12st_key_rangeP13part_id_range(m, v236, v237, v238, v158, l0+int32(1416))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L12
	} else {
		goto L74
	}
L70:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 32, 4)))
	if v226 == int32(0) {
		goto L69
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v229 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v229
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v232 - int32(1)
	v245 = v229
	goto L68
L73:
	;
	goto L72
L74:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v242) < base.Ui32(v241) {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	v245 = v241
	goto L68
L76:
	;
	v262 = int64(1) << (uint(base.I64_extend_i32_u(v252)) % 64)
	v266 = int32(base.Ui32(v252)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 168, 4)))
	v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v268)), 0, 8)))
	if v262&v270 == int64(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L67
L78:
	;
	v321 = v252 + int32(1)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v321) <= base.Ui32(v322) {
		v251 = v251 + int32(4)
		v252 = v321
		goto L76
	} else {
		goto L87
	}
L79:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	v275 = v274 + v266
	v276 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 8))) = v276 | v262
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1768, 4)))
	v280 = v279 + v251
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = v281 + int32(1)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+v251)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4)))
	v291 = v290 + v251
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4)))
	if v293 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v298 = F_my_malloc(m, int32(8), int32(48))
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L12
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4))) = v293
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+v251)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4))) = int32(0)
	goto L78
L83:
	;
	if v298 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v503 = int32(128)
	goto L7
L85:
	;
	goto L86
L86:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+v251)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 4, 4))) = v298
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+v251)), 0, 4))) = v298
	goto L78
L87:
	;
	goto L77
L88:
	;
	v342 = F_my_malloc(m, int32(68), int32(16))
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L12
	} else {
		goto L91
	}
L89:
	;
	v360 = v337
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4))) = v360
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v366 = m.T0[v365].(func(*base.Module, int32, int32) int32)(m, l2, v360+int32(20))
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L12
	} else {
		goto L95
	}
L91:
	;
	if v342 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v503 = int32(128)
	goto L7
L93:
	;
	goto L94
L94:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 64, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = v348 + int32(1)
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 64, 4))) = v342
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 64, 4)))
	v360 = v359
	goto L90
L95:
	;
	if v366 == int32(0) {
		goto L33
	} else {
		goto L96
	}
L96:
	;
	goto L34
L97:
	;
	v503 = int32(137)
	goto L7
L98:
	;
	goto L99
L99:
	;
	v387 = l0 + int32(1712)
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 4, 4)))
	if base.Ui32(v391) <= base.Ui32(v392) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v419
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v421 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L101:
	;
	v395 = int32(0)
	v396 = v391
	goto L104
L102:
	;
	goto L103
L103:
	;
	v419 = int32(-1)
	goto L100
L104:
	;
	v399 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 8)))
	if v399 != int64(0) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L103
L106:
	;
	v419 = base.I32_wrap_i64(base.I64_ctz(v399)) + v395
	goto L100
L107:
	;
	goto L108
L108:
	;
	v408 = v396 + int32(8)
	if base.Ui32(v408) <= base.Ui32(v392) {
		v395 = v395 - int32(-64)
		v396 = v408
		goto L104
	} else {
		goto L109
	}
L109:
	;
	goto L105
L110:
	;
	v503 = int32(0)
	goto L7
L111:
	;
	goto L112
L112:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	v431 = v421 - int32(1)
	goto L114
L113:
	;
	v459 = int32(0)
	v465 = int32(8)
	v466 = v459
	v468 = v459
	goto L120
L114:
	;
	v445 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+int32(base.Ui32(v431)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v445)>>(uint(base.I64_extend_i32_u(v431))%64))&int64(1) == int64(0) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v431
	goto L113
L116:
	;
	v453 = v431 - int32(1)
	if v453 != int32(-1) {
		v431 = v453
		goto L114
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	goto L115
L119:
	;
	goto L113
L120:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1780, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+v465-int32(8))), 0, 4))) = l0
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1780, 4)))
	v481 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479+v465-v481)), 0, 4))) = v468
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1780, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1772, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486+v466)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+v465)), 0, 4))) = v488
	v495 = v468 + int32(1)
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v495) < base.Ui32(v496) {
		v465 = v465 + int32(12)
		v466 = v466 + v481
		v468 = v495
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v503 = v459
	goto L7
L122:
	;
	goto L121
}
func F__ZN12ha_partition27pre_direct_delete_rows_initEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v5)
	v7 = F__ZN12ha_partition23direct_delete_rows_initEv(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v4)
		return v7
	}
}
func F__ZN12ha_partition34count_query_cache_dependant_tablesEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 520, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v13 = v8 | v12
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v13)
		if v8 == int32(2) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
			v19 = v18
		} else {
			v19 = int32(0)
		}
		return v19
	}
}
func F__ZN12ha_partition7cmp_refEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4)))
	v5 = int32(2)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32, int32, int32) int32)(m, v4, l1+v5, l2+v5)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v23 = v11
		} else {
			v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
			v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
			if v16 == v17 {
				v23 = int32(0)
			} else {
				if base.Ui32(v16) < base.Ui32(v17) {
					v22 = int32(-1)
				} else {
					v22 = int32(1)
				}
				v23 = v22
			}
		}
		return v23
	}
}
func F__ZN12ha_partition8cond_popEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int64
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	v6 = l0 + int32(1600)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if base.Ui32(v10) <= base.Ui32(v11) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v38) < base.Ui32(v39) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v14 = int32(0)
	v15 = v10
	goto L5
L3:
	;
	goto L4
L4:
	;
	v38 = int32(-1)
	goto L1
L5:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	if v18 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v38 = base.I32_wrap_i64(base.I64_ctz(v18)) + v14
	goto L1
L8:
	;
	goto L9
L9:
	;
	v27 = v15 + int32(8)
	if base.Ui32(v27) <= base.Ui32(v11) {
		v14 = v14 - int32(-64)
		v15 = v27
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v42 = v38
	goto L14
L12:
	;
	goto L13
L13:
	;
	return
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(base.Ui32(v42)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v51)>>(uint(base.I64_extend_i32_u(v42))%64))&int64(1)) != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v42<<(uint(int32(2))%32))), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 544, 4)))
	m.T0[v63].(func(*base.Module, int32))(m, v61)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v71 = int32(-1)
	v73 = v42 + int32(1)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	if base.Ui32(v74) <= base.Ui32(v73) {
		v126 = v71
		goto L22
	} else {
		goto L23
	}
L19:
	;
	return
L20:
	;
	goto L18
L21:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v135) < base.Ui32(v136) {
		v42 = v135
		goto L14
	} else {
		goto L34
	}
L22:
	;
	v135 = v126
	goto L21
L23:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v81 = v76 + int32(base.Ui32(v73)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
	v86 = v82 & (int64(-1) << (uint(base.I64_extend_i32_u(v73)) % 64))
	if v86 == int64(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v92 = v81 + int32(8)
	v93 = v73
	goto L27
L25:
	;
	goto L26
L26:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v86)>>(uint(base.I64_extend_i32_u(v73&int32(63)))%64)))&int32(1) != 0 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	if base.Ui32(v89) < base.Ui32(v92) {
		v126 = v71
		goto L22
	} else {
		goto L29
	}
L28:
	;
	v135 = base.I32_wrap_i64(base.I64_ctz(v101)) | v100&int32(-64)
	goto L21
L29:
	;
	v100 = v93 - int32(-64)
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8)))
	if v101 == int64(0) {
		v92 = v92 + int32(8)
		v93 = v100
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v135 = v73
	goto L21
L32:
	;
	goto L33
L33:
	;
	v126 = base.I32_wrap_i64(base.I64_ctz(v86)) | v73&int32(-64)
	goto L22
L34:
	;
	goto L15
}
func F__ZN12ha_partition8optimizeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m, l0, l1, l2, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN12ha_partition8rnd_initEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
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
	var v139 int32
	_ = v139
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v175 int64
	_ = v175
	var v176 int64
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v194 int64
	_ = v194
	var v195 int64
	_ = v195
	var v198 int32
	_ = v198
	var v201 int64
	_ = v201
	var v206 int64
	_ = v206
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int64
	_ = v226
	var v235 int32
	_ = v235
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int64
	_ = v341
	var v345 int64
	_ = v345
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v360 int64
	_ = v360
	var v385 int32
	_ = v385
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v473 int64
	_ = v473
	var v477 int64
	_ = v477
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v491 int32
	_ = v491
	var v492 int64
	_ = v492
	var v517 int32
	_ = v517
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	if v7 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v214 = v212 + int32(168)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4)))
	if base.Ui32(v218) <= base.Ui32(v219) {
		goto L50
	} else {
		goto L51
	}
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v12 = v10 + int32(112)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 340, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v21 = v20
	v22 = v19
	goto L4
L3:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 336, 4)))
	if v42 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	if base.Ui32(v18) < base.Ui32(v21) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v42 = int32(1)
	goto L3
L6:
	;
	v42 = int32(0)
	goto L3
L7:
	;
	goto L8
L8:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	v30 = int32(8)
	if v28&v29 == int64(0) {
		v21 = v21 + v30
		v22 = v22 + v30
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
L10:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	if v45 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v66 = v64 + int32(112)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	v78 = int32(63)
	v80 = int32(6)
	v81 = int32(base.Ui32(v77+v78) >> (uint(v80) % 32))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
	v86 = int32(base.Ui32(v82+v78) >> (uint(v80) % 32))
	if base.Ui32(v81) < base.Ui32(v86) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v55 = int32(base.Ui32(v45+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v55 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	base.MemoryFill(m, v56, int32(255), v55)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8))) = v60 ^ int64(-1)
	goto L1
L17:
	;
	goto L1
L18:
	;
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 8)))
	if base.Ui32(v77) < base.Ui32(v82) {
		goto L42
	} else {
		goto L43
	}
L19:
	;
	v88 = v81
	goto L21
L20:
	;
	v88 = v86
	goto L21
L21:
	;
	if base.Ui32(v88) < base.Ui32(int32(2)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v184 = v76
	v185 = v75
	goto L18
L23:
	;
	goto L24
L24:
	;
	v92 = v75 ^ int32(-1)
	v95 = v75 + v88<<(uint(int32(3))%32)
	v96 = int32(8)
	v97 = v95 - v96
	v99 = v75 + v96
	if base.Ui32(v99) < base.Ui32(v97) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v165 = v155
	v166 = v156
	goto L39
L26:
	;
	v155 = v76
	v156 = v75
	goto L25
L27:
	;
	v101 = v97
	goto L29
L28:
	;
	v101 = v99
	goto L29
L29:
	;
	v102 = v92 + v101
	if base.Ui32(v102) < base.Ui32(int32(152)) {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v106 = v95 - int32(8)
	if base.Ui32(v99) < base.Ui32(v106) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v108 = v106
	goto L33
L32:
	;
	v108 = v99
	goto L33
L33:
	;
	v113 = (v108+v92)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v75) < base.Ui32(v76+v113))&base.B2i32(base.Ui32(v76) < base.Ui32(v113+v75)) != 0 {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	v119 = int32(3)
	v122 = int32(base.Ui32(v102)>>(uint(v119)%32)) + int32(1)
	v124 = v122 & int32(1073741822)
	v126 = v124 << (uint(v119) % 32)
	v127 = v76 + v126
	v128 = v126 + v75
	v131 = v75
	v132 = v76
	v133 = v124
	goto L35
L35:
	;
	v139 = int32(0)
	base.Simd_p_fx108(m, v131, v132)
	v146 = int32(16)
	v151 = v133 - int32(2)
	if v151 != 0 {
		v131 = v131 + v146
		v132 = v132 + v146
		v133 = v151
		goto L35
	} else {
		goto L37
	}
L36:
	;
	if v124 == v122 {
		v184 = v127
		v185 = v128
		goto L18
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	v155 = v127
	v156 = v128
	goto L25
L39:
	;
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8)))
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8))) = v175 | v176
	v179 = int32(8)
	v180 = v165 + v179
	v182 = v166 + v179
	if base.Ui32(v182) < base.Ui32(v97) {
		v165 = v180
		v166 = v182
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v184 = v180
	v185 = v182
	goto L18
L41:
	;
	goto L40
L42:
	;
	v198 = v77
	goto L44
L43:
	;
	v198 = v82
	goto L44
L44:
	;
	v201 = int64(-1)
	if v198&int32(63) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v206 = int64(-1)<<(uint(base.I64_extend_i32_u(v198))%64) ^ v201
	goto L47
L46:
	;
	v206 = v201
	goto L47
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8))) = v194 | v195&v206
	goto L17
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = int32(2)
	return v531
L49:
	;
	if v246 == int32(-1) {
		goto L59
	} else {
		goto L60
	}
L50:
	;
	v222 = int32(0)
	v223 = v218
	goto L53
L51:
	;
	goto L52
L52:
	;
	v246 = int32(-1)
	goto L49
L53:
	;
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 8)))
	if v226 != int64(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	v246 = base.I32_wrap_i64(base.I64_ctz(v226)) + v222
	goto L49
L56:
	;
	goto L57
L57:
	;
	v235 = v223 + int32(8)
	if base.Ui32(v235) <= base.Ui32(v219) {
		v222 = v222 - int32(-64)
		v223 = v235
		goto L53
	} else {
		goto L58
	}
L58:
	;
	goto L54
L59:
	;
	v531 = int32(0)
	goto L48
L60:
	;
	goto L61
L61:
	;
	if l1 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v250 = F__ZN12ha_partition7rnd_endEv(m, l0)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v246) < base.Ui32(v300) {
		goto L84
	} else {
		goto L85
	}
L65:
	;
	return int32(0)
L66:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v254 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4))) = int32(6)
	goto L64
L68:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v257&int32(1) == int32(0) {
		goto L67
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+v246<<(uint(int32(2))%32))), 0, 4)))
	if v254 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L70
L72:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v283 == int32(1) {
		goto L79
	} else {
		goto L80
	}
L73:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1488, 4)))
	if v270 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 340, 4)))
	v275 = m.T0[v274].(func(*base.Module, int32, int32) int32)(m, v266, int32(3))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L65
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 344, 4)))
	v279 = m.T0[v278].(func(*base.Module, int32, int32, int32) int32)(m, v266, int32(3), v270)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L65
	} else {
		goto L78
	}
L77:
	;
	goto L72
L78:
	;
	goto L72
L79:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 340, 4)))
	v289 = m.T0[v288].(func(*base.Module, int32, int32) int32)(m, v266, int32(28))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L65
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v246
	goto L67
L82:
	;
	goto L81
L83:
	;
	if l1 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L84:
	;
	v307 = v246
	goto L87
L85:
	;
	v399 = v300
	goto L86
L86:
	;
	v403 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 1))) = uint8(v403)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v399 - v403
	return int32(0)
L87:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v307<<(uint(int32(2))%32))), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 640, 4)))
	v315 = m.T0[v314].(func(*base.Module, int32, int32) int32)(m, v312, l1)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L65
	} else {
		goto L89
	}
L88:
	;
	v399 = v395
	goto L86
L89:
	;
	v317 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 352, 4))) = v317
	if v315 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v321 = v317
	goto L92
L91:
	;
	v321 = int32(2)
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 404, 4))) = v321
	if v315 != 0 {
		goto L83
	} else {
		goto L93
	}
L93:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v325 = v323 + int32(168)
	v330 = int32(-1)
	v332 = v307 + int32(1)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 16, 4)))
	if base.Ui32(v333) <= base.Ui32(v332) {
		v385 = v330
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v394) < base.Ui32(v395) {
		v307 = v394
		goto L87
	} else {
		goto L107
	}
L95:
	;
	v394 = v385
	goto L94
L96:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v340 = v335 + int32(base.Ui32(v332)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 8)))
	v345 = v341 & (int64(-1) << (uint(base.I64_extend_i32_u(v332)) % 64))
	if v345 == int64(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v351 = v340 + int32(8)
	v352 = v332
	goto L100
L98:
	;
	goto L99
L99:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v345)>>(uint(base.I64_extend_i32_u(v332&int32(63)))%64)))&int32(1) != 0 {
		goto L104
	} else {
		goto L105
	}
L100:
	;
	if base.Ui32(v348) < base.Ui32(v351) {
		v385 = v330
		goto L95
	} else {
		goto L102
	}
L101:
	;
	v394 = base.I32_wrap_i64(base.I64_ctz(v360)) | v359&int32(-64)
	goto L94
L102:
	;
	v359 = v352 - int32(-64)
	v360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 8)))
	if v360 == int64(0) {
		v351 = v351 + int32(8)
		v352 = v359
		goto L100
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	v394 = v332
	goto L94
L105:
	;
	goto L106
L106:
	;
	v385 = base.I32_wrap_i64(base.I64_ctz(v345)) | v332&int32(-64)
	goto L95
L107:
	;
	goto L88
L108:
	;
	if base.Ui32(v307) <= base.Ui32(v246) {
		v531 = v315
		goto L48
	} else {
		goto L115
	}
L109:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v414 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v417&int32(1) == int32(0) {
		goto L108
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v246<<(uint(int32(2))%32))), 0, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 340, 4)))
	v430 = m.T0[v429].(func(*base.Module, int32, int32) int32)(m, v426, int32(4))
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L65
	} else {
		goto L114
	}
L113:
	;
	goto L112
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(-1)
	goto L108
L115:
	;
	v440 = v246
	goto L116
L116:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442+v440<<(uint(int32(2))%32))), 0, 4)))
	v447 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 352, 4))) = v447
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 404, 4))) = v447
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 644, 4)))
	v453 = m.T0[v452].(func(*base.Module, int32) int32)(m, v446)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L65
	} else {
		goto L118
	}
L117:
	;
	v531 = v315
	goto L48
L118:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v457 = v455 + int32(168)
	v462 = int32(-1)
	v464 = v440 + int32(1)
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 16, 4)))
	if base.Ui32(v465) <= base.Ui32(v464) {
		v517 = v462
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if base.Ui32(v526) < base.Ui32(v307) {
		v440 = v526
		goto L116
	} else {
		goto L132
	}
L120:
	;
	v526 = v517
	goto L119
L121:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
	v472 = v467 + int32(base.Ui32(v464)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v473 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 8)))
	v477 = v473 & (int64(-1) << (uint(base.I64_extend_i32_u(v464)) % 64))
	if v477 == int64(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 4, 4)))
	v483 = v472 + int32(8)
	v484 = v464
	goto L125
L123:
	;
	goto L124
L124:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v477)>>(uint(base.I64_extend_i32_u(v464&int32(63)))%64)))&int32(1) != 0 {
		goto L129
	} else {
		goto L130
	}
L125:
	;
	if base.Ui32(v480) < base.Ui32(v483) {
		v517 = v462
		goto L120
	} else {
		goto L127
	}
L126:
	;
	v526 = base.I32_wrap_i64(base.I64_ctz(v492)) | v491&int32(-64)
	goto L119
L127:
	;
	v491 = v484 - int32(-64)
	v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 8)))
	if v492 == int64(0) {
		v483 = v483 + int32(8)
		v484 = v491
		goto L125
	} else {
		goto L128
	}
L128:
	;
	goto L126
L129:
	;
	v526 = v464
	goto L119
L130:
	;
	goto L131
L131:
	;
	v517 = base.I32_wrap_i64(base.I64_ctz(v477)) | v464&int32(-64)
	goto L120
L132:
	;
	goto L117
}
func F__ZN12ha_partition9info_pushEjPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int64
	_ = v57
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v96 int64
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	v4 = int32(0)
	v9 = l0 + int32(1600)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if base.Ui32(v13) <= base.Ui32(v14) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v41) < base.Ui32(v42) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v17 = int32(0)
	v18 = v13
	goto L5
L3:
	;
	goto L4
L4:
	;
	v41 = int32(-1)
	goto L1
L5:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	if v21 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v41 = base.I32_wrap_i64(base.I64_ctz(v21)) + v17
	goto L1
L8:
	;
	goto L9
L9:
	;
	v30 = v18 + int32(8)
	if base.Ui32(v30) <= base.Ui32(v14) {
		v17 = v17 - int32(-64)
		v18 = v30
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v47 = v4
	v48 = v41
	goto L14
L12:
	;
	v151 = v4
	goto L13
L13:
	;
	return v151
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(base.Ui32(v48)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v57)>>(uint(base.I64_extend_i32_u(v48))%64))&int64(1)) != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v151 = v75
	goto L13
L16:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v48<<(uint(int32(2))%32))), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 548, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32, int32) int32)(m, v67, l1, l2)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v75 = v47
	goto L18
L18:
	;
	v81 = int32(-1)
	v83 = v48 + int32(1)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	if base.Ui32(v84) <= base.Ui32(v83) {
		v136 = v81
		goto L25
	} else {
		goto L26
	}
L19:
	;
	return int32(0)
L20:
	;
	if v70 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v74 = v70
	goto L23
L22:
	;
	v74 = v47
	goto L23
L23:
	;
	v75 = v74
	goto L18
L24:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v145) < base.Ui32(v146) {
		v47 = v75
		v48 = v145
		goto L14
	} else {
		goto L37
	}
L25:
	;
	v145 = v136
	goto L24
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v91 = v86 + int32(base.Ui32(v83)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 8)))
	v96 = v92 & (int64(-1) << (uint(base.I64_extend_i32_u(v83)) % 64))
	if v96 == int64(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v102 = v91 + int32(8)
	v103 = v83
	goto L30
L28:
	;
	goto L29
L29:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v96)>>(uint(base.I64_extend_i32_u(v83&int32(63)))%64)))&int32(1) != 0 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	if base.Ui32(v99) < base.Ui32(v102) {
		v136 = v81
		goto L25
	} else {
		goto L32
	}
L31:
	;
	v145 = base.I32_wrap_i64(base.I64_ctz(v111)) | v110&int32(-64)
	goto L24
L32:
	;
	v110 = v103 - int32(-64)
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	if v111 == int64(0) {
		v102 = v102 + int32(8)
		v103 = v110
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v145 = v83
	goto L24
L35:
	;
	goto L36
L36:
	;
	v136 = base.I32_wrap_i64(base.I64_ctz(v96)) | v83&int32(-64)
	goto L25
L37:
	;
	goto L15
}
func F__ZN12ha_partition9scan_timeEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v148 int32
	_ = v148
	var v154 float64
	_ = v154
	var v155 int32
	_ = v155
	v3, v3__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v15 = v13 + int32(168)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if base.Ui32(v19) <= base.Ui32(v20) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1404, 4)))
	if base.Ui32(v47) < base.Ui32(v48) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v23 = int32(0)
	v24 = v19
	goto L5
L3:
	;
	goto L4
L4:
	;
	v47 = int32(-1)
	goto L1
L5:
	;
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	if v27 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v47 = base.I32_wrap_i64(base.I64_ctz(v27)) + v23
	goto L1
L8:
	;
	goto L9
L9:
	;
	v36 = v24 + int32(8)
	if base.Ui32(v36) <= base.Ui32(v20) {
		v23 = v23 - int32(-64)
		v24 = v36
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v52, v52__h = v3, v3__h
	v55 = v47
	goto L14
L12:
	;
	v147, v147__h = v3, v3__h
	v148 = v48
	goto L13
L13:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.Simd_p_f64x2_extract_lane(v147, v147__h, int32(0))
	if v148 != 0 {
		goto L32
	} else {
		goto L33
	}
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1296, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v55<<(uint(int32(2))%32))), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 4)))
	m.T0[v62].(func(*base.Module, int32, int32))(m, v9, v60)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.Simd_p_f64x2_extract_lane(v67, v67__h, int32(1))
	v147, v147__h = v67, v67__h
	v148 = v140
	goto L13
L16:
	;
	return
L17:
	;
	v67, v67__h = base.Simd_p_fx653(m, v9, v52, v52__h)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v70 = v68 + int32(168)
	v75 = int32(-1)
	v77 = v55 + int32(1)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if base.Ui32(v78) <= base.Ui32(v77) {
		v130 = v75
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1404, 4)))
	if base.Ui32(v139) < base.Ui32(v140) {
		v52, v52__h = v67, v67__h
		v55 = v139
		goto L14
	} else {
		goto L31
	}
L19:
	;
	v139 = v130
	goto L18
L20:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v85 = v80 + int32(base.Ui32(v77)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
	v90 = v86 & (int64(-1) << (uint(base.I64_extend_i32_u(v77)) % 64))
	if v90 == int64(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v96 = v85 + int32(8)
	v97 = v77
	goto L24
L22:
	;
	goto L23
L23:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(base.I64_extend_i32_u(v77&int32(63)))%64)))&int32(1) != 0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	if base.Ui32(v93) < base.Ui32(v96) {
		v130 = v75
		goto L19
	} else {
		goto L26
	}
L25:
	;
	v139 = base.I32_wrap_i64(base.I64_ctz(v105)) | v104&int32(-64)
	goto L18
L26:
	;
	v104 = v97 - int32(-64)
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	if v105 == int64(0) {
		v96 = v96 + int32(8)
		v97 = v104
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v139 = v77
	goto L18
L29:
	;
	goto L30
L30:
	;
	v130 = base.I32_wrap_i64(base.I64_ctz(v90)) | v77&int32(-64)
	goto L19
L31:
	;
	goto L15
L32:
	;
	v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1232, 8)))
	v155 = int32(1)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_add(base.F64_mul(v154, base.F64_convert_i32_u(v148-v155)), base.Simd_p_f64x2_extract_lane(v147, v147__h, v155))
	goto L34
L33:
	;
	goto L34
L34:
	;
	m.G0 = v9 + int32(16)
	return
}
func F__ZN12ha_partitionD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v220 int32
	_ = v220
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1588, 4)))
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	if v11 != int32(18586424) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	if v117 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L4:
	;
	v19 = v11
	goto L7
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = l0 + int32(1580)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1588, 4))) = int32(0)
	goto L3
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v24 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	if v23 != int32(18586424) {
		v19 = v23
		goto L7
	} else {
		goto L34
	}
L12:
	;
	v25 = int32(0)
	v28 = v25
	v31 = v25
	v33 = v24
	goto L15
L13:
	;
	goto L14
L14:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v59 != 0 {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v28)), 0, 4)))
	if v37 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	m.T0[v39].(func(*base.Module, int32))(m, v37)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v45 = v33
	goto L19
L19:
	;
	v49 = v31 + int32(1)
	if base.Ui32(v49) < base.Ui32(v45) {
		v28 = v28 + int32(4)
		v31 = v49
		v33 = v45
		goto L15
	} else {
		goto L22
	}
L20:
	;
	return int32(0)
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v45 = v44
	goto L19
L22:
	;
	goto L16
L23:
	;
	if v59 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L25
L25:
	;
	if v22 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L26:
	;
	goto L25
L27:
	;
	F_dlfree(m, v59)
	mBase = m.M
	goto L26
L28:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v63 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v67 = F_malloc_usable_size(m, v59)
	mBase = m.M
	v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
	goto L27
L30:
	;
	goto L11
L31:
	;
	F_dlfree(m, v22)
	mBase = m.M
	goto L30
L32:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v75 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v79 = F_malloc_usable_size(m, v22)
	mBase = m.M
	v82 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v79))
	goto L31
L34:
	;
	goto L8
L35:
	;
	goto L45
L36:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v120 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v123 = int32(0)
	v126 = v123
	v128 = v120
	v129 = v123
	goto L38
L38:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v126)), 0, 4)))
	if v135 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L35
L40:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
	m.T0[v137].(func(*base.Module, int32))(m, v135)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L20
	} else {
		goto L43
	}
L41:
	;
	v141 = v128
	goto L42
L42:
	;
	v145 = v129 + int32(1)
	if base.Ui32(v145) < base.Ui32(v141) {
		v126 = v126 + int32(4)
		v128 = v141
		v129 = v145
		goto L38
	} else {
		goto L44
	}
L43:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v141 = v140
	goto L42
L44:
	;
	goto L39
L45:
	;
	F__ZN12ha_partition29destroy_record_priority_queueEv(m, l0)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	return l0
L47:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L20
	} else {
		goto L66
	}
L48:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4)))
	F_my_free(m, v157)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4)))
	if v160 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	if v191 != 0 {
		goto L60
	} else {
		goto L61
	}
L51:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	if v163 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v169 = v163
	v170 = v160 + int32(4)
	goto L53
L53:
	;
	goto L55
L54:
	;
	goto L50
L55:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4)))
	m.T0[v177].(func(*base.Module, int32))(m, v169)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	if v180 != 0 {
		v169 = v180
		v170 = v170 + int32(4)
		goto L53
	} else {
		goto L59
	}
L57:
	;
	goto L47
L58:
	;
	goto L56
L59:
	;
	goto L54
L60:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v191, v192)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L47
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v196 = l0 + int32(1256)
	F_free_root(m, v196, int32(1))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L47
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	v200 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v200
	F_free_root(m, v196, v200)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L47
	} else {
		goto L65
	}
L65:
	;
	goto L46
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
