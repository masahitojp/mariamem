package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ha_myisammrg10index_lastEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v10 = F__myrg_init_queue(m, v7, v8, int32(2))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v71
L2:
	;
	return int32(0)
L3:
	;
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v14 = m.G1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(368))), 0, 4)))
	goto L7
L5:
	;
	goto L6
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if base.Ui32(v19) < base.Ui32(v20) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v71 = v18
	goto L1
L8:
	;
	v71 = v62
	goto L1
L9:
	;
	v24 = v19
	goto L12
L10:
	;
	v42 = v19
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v42
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4)))
	if v50 == int32(0) {
		v71 = int32(137)
		goto L1
	} else {
		goto L21
	}
L12:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v32 = F_mi_rlast(m, v30, int32(0), v8)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L2
	} else {
		goto L14
	}
L13:
	;
	v42 = v39
	goto L11
L14:
	;
	if v32 != int32(137) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v32 != 0 {
		v62 = v32
		goto L8
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v39 = v24 + int32(16)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if base.Ui32(v39) < base.Ui32(v40) {
		v24 = v39
		goto L12
	} else {
		goto L20
	}
L18:
	;
	F_queue_insert(m, v7+int32(84), v24)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	goto L13
L21:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v57 = F__myrg_mi_read_record(m, v56, l1)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v62 = v57
	goto L8
}
func F__ZN12ha_myisammrg18update_create_infoEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var __phi27 int32
	_ = __phi27
	var v28 int32
	_ = v28
	var __phi28 int32
	_ = __phi28
	var v31 int32
	_ = v31
	var __phi31 int32
	_ = __phi31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 1))))
	if v8&int32(4) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 1))))
	if v75&int32(8) != 0 {
		goto L1
	} else {
		goto L30
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v11 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	if v16 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L5:
	;
	goto L4
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	if v12 != 0 {
		v15 = v12
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v14 = F__current_thd(m)
	mBase = m.M
	v15 = v14
	goto L5
L9:
	;
	goto L8
L10:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v21 = F_alloc_root(m, v19, int32(1304))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return
L12:
	;
	if v21 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	__phi27 = v16
	__phi28 = v21
	__phi31 = int32(0)
	v27 = __phi27
	v28 = __phi28
	v31 = __phi31
	goto L14
L14:
	;
	base.MemoryFill(m, v28, int32(0), int32(1304))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4)))
	v38 = F_strmake_root(m, v35, v36, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L16
	}
L15:
	;
	goto L1
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v38
	if v38 == int32(0) {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	if v45 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
	v48 = F_strmake_root(m, v46, v45, v47)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L11
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4)))
	if v56 != 0 {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v48
	if v48 == int32(0) {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v60 = v27 + int32(4)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	if v60 == v61 {
		goto L2
	} else {
		goto L27
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v28
	goto L23
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4))) = v28
	goto L23
L27:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v66 = F_alloc_root(m, v64, int32(1304))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L11
	} else {
		goto L28
	}
L28:
	;
	if v66 != 0 {
		__phi27 = v63
		__phi28 = v66
		__phi31 = v28
		v27 = __phi27
		v28 = __phi28
		v31 = __phi31
		goto L14
	} else {
		goto L29
	}
L29:
	;
	goto L15
L30:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4))) = v79
	goto L1
}
func F__ZN12ha_myisammrg32check_if_supported_inplace_alterEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return int32(7)
}
func F__ZN12ha_myisammrg9extra_optE17ha_extra_functionm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v13 = F_myrg_extra(m, v10, l1, v7+int32(12))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v13
	}
}
func F__ZN12ha_myisammrgD2Ev(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	v3 = m.G0
	F_free_root(m, l0+int32(1248), int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return l0
	}
}
func F__ZN12ha_partition10row_blocksEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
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
	var v17 int64
	_ = v17
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int64
	_ = v37
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v6 = v4 + int32(168)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if base.Ui32(v10) <= base.Ui32(v11) {
		v14 = v2
		v15 = v10
		for {
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
			v25 = base.I32_popcnt(base.I32_wrap_i64(v17)) + v14 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v17)>>(uint(int64(32))%64))))
			v27 = v15 + int32(8)
			if base.Ui32(v27) <= base.Ui32(v11) {
				v14 = v25
				v15 = v27
				continue
			} else {
				break
			}
			break
		}
		v30 = v25
	} else {
		v30 = v2
	}
	if base.Ui32(v30) <= base.Ui32(int32(1)) {
		v35 = int32(1)
	} else {
		v35 = v30
	}
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	return base.I64_extend_i32_u(v35) + int64(base.Ui64(v37+int64(4095))>>(uint(int64(12))%64)) - int64(1)
}
func F__ZN12ha_partition11pre_ft_initEv(m *base.Module, l0 int32) int32 {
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
	v7 = F__ZN12ha_partition7ft_initEv(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v4)
		return v7
	}
}
func F__ZN12ha_partition12keyread_timeEjmyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) {
	mBase := m.M
	_ = mBase
	var v7 float64
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v77 int32
	_ = v77
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v97 float64
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 float64
	_ = v111
	var v112 float64
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v193 float64
	_ = v193
	var v200 int32
	_ = v200
	var v201 float64
	_ = v201
	v7 = float64(0)
	v8 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17, v17__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, v8, v17, v17__h)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v22 = v20 + int32(168)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if base.Ui32(v26) <= base.Ui32(v27) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v46 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v30 = v8
	v31 = v26
	goto L5
L3:
	;
	v46 = v8
	goto L4
L4:
	;
	goto L1
L5:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	v41 = base.I32_popcnt(base.I32_wrap_i64(v33)) + v30 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v33)>>(uint(int64(32))%64))))
	v43 = v31 + int32(8)
	if base.Ui32(v43) <= base.Ui32(v27) {
		v30 = v41
		v31 = v43
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v46 = v41
	goto L4
L7:
	;
	goto L6
L8:
	;
	v49 = base.I64_extend_i32_u(v46)
	v53 = base.I64_div_u_s(l4+v49-int64(1), v49)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v56 = v54 + int32(168)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	if base.Ui32(v60) <= base.Ui32(v61) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	m.G0 = v15 + int32(16)
	return
L11:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1404, 4)))
	if base.Ui32(v88) < base.Ui32(v89) {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	v64 = int32(0)
	v65 = v60
	goto L15
L13:
	;
	goto L14
L14:
	;
	v88 = int32(-1)
	goto L11
L15:
	;
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8)))
	if v68 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v88 = base.I32_wrap_i64(base.I64_ctz(v68)) + v64
	goto L11
L18:
	;
	goto L19
L19:
	;
	v77 = v65 + int32(8)
	if base.Ui32(v77) <= base.Ui32(v61) {
		v64 = v64 - int32(-64)
		v65 = v77
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v97 = v7
	v99 = v88
	goto L24
L22:
	;
	v193 = v7
	goto L23
L23:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v193
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v201 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_mul(v201, base.F64_convert_i32_u((v46-int32(1))*l3))
	goto L10
L24:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1296, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v99<<(uint(int32(2))%32))), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 84, 4)))
	m.T0[v109].(func(*base.Module, int32, int32, int32, int32, int64, int64))(m, v15, v107, l2, l3, v53, l5)
	mBase = m.M
	v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	v112 = base.F64_add(v111, v97)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v115 = v113 + int32(168)
	v120 = int32(-1)
	v122 = v99 + int32(1)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	if base.Ui32(v123) <= base.Ui32(v122) {
		v175 = v120
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v193 = v112
	goto L23
L26:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1404, 4)))
	if base.Ui32(v184) < base.Ui32(v185) {
		v97 = v112
		v99 = v184
		goto L24
	} else {
		goto L39
	}
L27:
	;
	v184 = v175
	goto L26
L28:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v130 = v125 + int32(base.Ui32(v122)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8)))
	v135 = v131 & (int64(-1) << (uint(base.I64_extend_i32_u(v122)) % 64))
	if v135 == int64(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v141 = v130 + int32(8)
	v142 = v122
	goto L32
L30:
	;
	goto L31
L31:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v135)>>(uint(base.I64_extend_i32_u(v122&int32(63)))%64)))&int32(1) != 0 {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	if base.Ui32(v138) < base.Ui32(v141) {
		v175 = v120
		goto L27
	} else {
		goto L34
	}
L33:
	;
	v184 = base.I32_wrap_i64(base.I64_ctz(v150)) | v149&int32(-64)
	goto L26
L34:
	;
	v149 = v142 - int32(-64)
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 8)))
	if v150 == int64(0) {
		v141 = v141 + int32(8)
		v142 = v149
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v184 = v122
	goto L26
L37:
	;
	goto L38
L38:
	;
	v175 = base.I32_wrap_i64(base.I64_ctz(v135)) | v122&int32(-64)
	goto L27
L39:
	;
	goto L25
}
func F__ZN12ha_partition15handle_pre_scanEbb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int64
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int64
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v82 int64
	_ = v82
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
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v11) <= base.Ui32(v12) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v131
L2:
	;
	v21 = v11
	v22 = v11 << (uint(int32(2)) % 32)
	v24 = v12
	goto L5
L3:
	;
	goto L4
L4:
	;
	v122 = int32(0)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v122
	v131 = v122
	goto L1
L5:
	;
	v30 = int64(1) << (uint(base.I64_extend_i32_u(v21)) % 64)
	v34 = int32(base.Ui32(v21)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 168, 4)))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v36)), 0, 8)))
	if v30&v38 == int64(0) {
		v106 = v24
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v110 = v21 + int32(1)
	if base.Ui32(v110) <= base.Ui32(v106) {
		v21 = v110
		v22 = v22 + int32(4)
		v24 = v106
		goto L5
	} else {
		goto L35
	}
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v22)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4)))
	switch v46 {
	case 0:
		goto L17
	case 1:
		goto L16
	default:
		v131 = int32(0)
		goto L1
	case 3:
		goto L15
	case 4:
		goto L14
	case 5:
		goto L13
	case 6:
		goto L10
	case 7:
		goto L12
	case 8:
		goto L11
	}
L9:
	;
	if v98 != int32(137) {
		goto L31
	} else {
		goto L32
	}
L10:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 172, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32, int32) int32)(m, v44, l1)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L18
	} else {
		goto L30
	}
L11:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 168, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32) int32)(m, v44, l1)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L18
	} else {
		goto L29
	}
L12:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v34)), 0, 8)))
	if v82&v30 == int64(0) {
		v106 = v24
		goto L7
	} else {
		goto L27
	}
L13:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	if v71 != 0 {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 156, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32, int32, int32, int32) int32)(m, v44, v64, v65, l1)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L18
	} else {
		goto L22
	}
L15:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 152, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v44, l1)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L18
	} else {
		goto L21
	}
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 148, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, v44, l1)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L18
	} else {
		goto L20
	}
L17:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1444, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 144, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v44, v47, v48, v49, l1)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(0)
L19:
	;
	v98 = v52
	goto L9
L20:
	;
	v98 = v58
	goto L9
L21:
	;
	v98 = v62
	goto L9
L22:
	;
	v98 = v68
	goto L9
L23:
	;
	v72 = l0 + int32(1432)
	goto L25
L24:
	;
	v72 = int32(0)
	goto L25
L25:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 366, 1))))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 164, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v44, v72, v73, v74, int32(1), l1)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	v98 = v78
	goto L9
L27:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 160, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32, int32) int32)(m, v44, l1)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L18
	} else {
		goto L28
	}
L28:
	;
	v98 = v88
	goto L9
L29:
	;
	v98 = v92
	goto L9
L30:
	;
	v98 = v96
	goto L9
L31:
	;
	v102 = v98
	goto L33
L32:
	;
	v102 = int32(0)
	goto L33
L33:
	;
	if v102 != 0 {
		v131 = v102
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	v106 = v103
	goto L7
L35:
	;
	goto L6
}
func F__ZN12ha_partition16records_in_rangeEjPK12st_key_rangeS2_P13st_page_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int64
	_ = v66
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v132 int64
	_ = v132
	var v144 int64
	_ = v144
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v161 int64
	_ = v161
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v193 int32
	_ = v193
	var v199 int64
	_ = v199
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int64
	_ = v221
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int64
	_ = v232
	var v233 int64
	_ = v233
	var v234 int64
	_ = v234
	var v240 int64
	_ = v240
	var v244 int64
	_ = v244
	var v246 int64
	_ = v246
	var v263 int64
	_ = v263
	var v279 int64
	_ = v279
	v6 = int32(0)
	v7 = int64(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v23 = v21 + int32(168)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if base.Ui32(v27) <= base.Ui32(v28) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v47 == int32(1) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v31 = v6
	v32 = v27
	goto L5
L3:
	;
	v47 = v6
	goto L4
L4:
	;
	goto L1
L5:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
	v42 = base.I32_popcnt(base.I32_wrap_i64(v34)) + v31 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v34)>>(uint(int64(32))%64))))
	v44 = v32 + int32(8)
	if base.Ui32(v44) <= base.Ui32(v28) {
		v31 = v42
		v32 = v44
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v47 = v42
	goto L4
L7:
	;
	goto L6
L8:
	;
	v52 = l4
	goto L10
L9:
	;
	v52 = v19
	goto L10
L10:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v55 = v53 + int32(168)
	v56 = int32(0)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if base.Ui32(v59) <= base.Ui32(v60) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v79 != 0 {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	v63 = v56
	v64 = v59
	goto L15
L13:
	;
	v79 = v56
	goto L14
L14:
	;
	goto L11
L15:
	;
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
	v74 = base.I32_popcnt(base.I32_wrap_i64(v66)) + v63 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v66)>>(uint(int64(32))%64))))
	v76 = v64 + int32(8)
	if base.Ui32(v76) <= base.Ui32(v60) {
		v63 = v74
		v64 = v76
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v79 = v74
	goto L14
L17:
	;
	goto L16
L18:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v83) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v144 = v7
	goto L20
L20:
	;
	v156 = int32(0)
	v157 = int64(0)
	v161 = v7
	goto L32
L21:
	;
	v92 = int32(1)
	v93 = int32(2)
	goto L24
L22:
	;
	v128 = int64(1)
	goto L23
L23:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	v132 = base.I64_div_u_s(v128*v129, base.I64_extend_i32_u(v79))
	v144 = v132
	goto L20
L24:
	;
	v104 = int32(1)
	v105 = v92 + v104
	v107 = v93 << (uint(v104) % 32)
	if base.Ui32(v107) < base.Ui32(v83) {
		v92 = v105
		v93 = v107
		goto L24
	} else {
		goto L26
	}
L25:
	;
	if base.Ui32(v105) < base.Ui32(v79) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L25
L27:
	;
	v110 = v105
	goto L29
L28:
	;
	v110 = v79
	goto L29
L29:
	;
	v128 = base.I64_extend_i32_u(v110)
	goto L23
L30:
	;
	m.G0 = v19 + int32(16)
	return v279
L31:
	;
	v263 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 8))) = v263
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8))) = v263
	v279 = v161
	goto L30
L32:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v167) <= base.Ui32(v156) {
		goto L31
	} else {
		goto L34
	}
L33:
	;
	v240 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 8))) = v240
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8))) = v240
	v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	v246 = base.I64_div_u_s(v244*v234, v233)
	v279 = v246
	goto L30
L34:
	;
	if base.Ui32(v167) < base.Ui32(v156) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v170 = v156
	goto L37
L36:
	;
	v170 = v167
	goto L37
L37:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 168, 4)))
	v181 = v171 + v156<<(uint(int32(2))%32)
	v182 = v156
	goto L38
L38:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(base.Ui32(v193)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v199)>>(uint(base.I64_extend_i32_u(v193))%64))&int64(1) == int64(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v193 == int32(-1) {
		goto L31
	} else {
		goto L44
	}
L40:
	;
	v209 = v182 + int32(1)
	if v209 != v170 {
		v181 = v181 + int32(4)
		v182 = v209
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	goto L31
L44:
	;
	v215 = v193 << (uint(int32(2)) % 32)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v216)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 312, 4)))
	v221 = m.T0[v220].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, v218, l1, l2, l3, v52)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	return int64(0)
L46:
	;
	if v221 == int64(-1) {
		v279 = int64(-1)
		goto L30
	} else {
		goto L47
	}
L47:
	;
	v228 = v182 + int32(1)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v215)), 0, 4)))
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 192, 8)))
	v233 = v232 + v157
	v234 = v161 + v221
	if v234 == int64(0) {
		v156 = v228
		v157 = v233
		v161 = v234
		goto L32
	} else {
		goto L48
	}
L48:
	;
	if v233 == int64(0) {
		v156 = v228
		v157 = v233
		v161 = v234
		goto L32
	} else {
		goto L49
	}
L49:
	;
	if base.Ui64(v233) < base.Ui64(v144) {
		v156 = v228
		v157 = v233
		v161 = v234
		goto L32
	} else {
		goto L50
	}
L50:
	;
	goto L33
}
func F__ZN12ha_partition17common_first_lastEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v43 int32
	_ = v43
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	v6 = int32(137)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 532, 1))))
	if v8 != 0 {
		v82 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v82
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4)))
	v10 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v14 = v12 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v14
	if v14 == v10 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v79 = F__ZN12ha_partition25handle_ordered_index_scanEPhb(m, l0, l1, int32(0))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L22
	} else {
		goto L31
	}
L4:
	;
	v71 = F__ZN12ha_partition15handle_pre_scanEbb(m, l0, int32(0))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L22
	} else {
		goto L28
	}
L5:
	;
	v18 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))) = uint8(v18)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v22 = v20 + int32(168)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if base.Ui32(v26) <= base.Ui32(v27) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v54 == int32(-1) {
		v82 = v6
		goto L1
	} else {
		goto L18
	}
L9:
	;
	v30 = int32(0)
	v31 = v26
	goto L12
L10:
	;
	goto L11
L11:
	;
	v54 = int32(-1)
	goto L8
L12:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	if v34 != int64(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v54 = base.I32_wrap_i64(base.I64_ctz(v34)) + v30
	goto L8
L15:
	;
	goto L16
L16:
	;
	v43 = v31 + int32(8)
	if base.Ui32(v43) <= base.Ui32(v27) {
		v30 = v30 - int32(-64)
		v31 = v43
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if base.Ui32(v57) < base.Ui32(v54) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v54
	goto L21
L20:
	;
	goto L21
L21:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1468, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))) = uint8(v60)
	v62 = F__ZN12ha_partition22can_skip_merging_scansEv(m, l0)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	if v62 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v66 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))) = uint8(v66)
	goto L4
L25:
	;
	goto L26
L26:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))))
	if v68 != 0 {
		goto L3
	} else {
		goto L27
	}
L27:
	;
	goto L4
L28:
	;
	if v71 != 0 {
		v82 = v71
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v75 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, l1, base.B2i32(v9 == int32(3)))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L22
	} else {
		goto L30
	}
L30:
	;
	return v75
L31:
	;
	v82 = v79
	goto L1
}
func F__ZN12ha_partition17start_bulk_deleteEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v8 = v7
	v9 = v4 + int32(4)
	goto L1
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v8)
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
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v19 != 0 {
		v8 = v19
		v9 = v9 + int32(4)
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
func F__ZN12ha_partition18calculate_checksumEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v43 int32
	_ = v43
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	v2 = int32(0)
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v2
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v120 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v120)
	return v79
L2:
	;
	v90 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v90)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v95 = v93
	v96 = v92
	goto L29
L3:
	;
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v10)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
	if base.Ui32(v12-int32(3)) < base.Ui32(int32(-2)) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	if v17 != int32(2) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v22 = v20 + int32(192)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if base.Ui32(v26) <= base.Ui32(v27) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v59 = v2
	goto L7
L7:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v59<<(uint(int32(2))%32))), 0, 4)))
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 19, 2))))
	if v65&int32(16385) == int32(0) {
		goto L2
	} else {
		goto L21
	}
L8:
	;
	if v54 != int32(-1) {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	v30 = int32(0)
	v31 = v26
	goto L12
L10:
	;
	goto L11
L11:
	;
	v54 = int32(-1)
	goto L8
L12:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	if v34 != int64(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v54 = base.I32_wrap_i64(base.I64_ctz(v34)) + v30
	goto L8
L15:
	;
	goto L16
L16:
	;
	v43 = v31 + int32(8)
	if base.Ui32(v43) <= base.Ui32(v27) {
		v30 = v30 - int32(-64)
		v31 = v43
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v58 = v54
	goto L20
L19:
	;
	v58 = int32(0)
	goto L20
L20:
	;
	v59 = v58
	goto L7
L21:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v74 = v72
	v75 = v60 + int32(4)
	goto L22
L22:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 496, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32) int32)(m, v74)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L2
L24:
	;
	return int32(0)
L25:
	;
	if v79 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	if v83 != 0 {
		v74 = v83
		v75 = v75 + int32(4)
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L23
L28:
	;
	return v117
L29:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 500, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32) int32)(m, v95)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L24
	} else {
		goto L31
	}
L30:
	;
	v117 = int32(0)
	goto L28
L31:
	;
	if v100 != 0 {
		v117 = v100
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 248, 1))))
	if v103 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 244, 4)))
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))) = uint8(v107)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v106 + v109
	goto L35
L34:
	;
	goto L35
L35:
	;
	v114 = v96 + int32(4)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	if v115 != 0 {
		v95 = v115
		v96 = v114
		goto L29
	} else {
		goto L36
	}
L36:
	;
	goto L30
}
func F__ZN12ha_partition18direct_delete_rowsEPy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int64
	_ = v66
	var v70 int32
	_ = v70
	var v72 int64
	_ = v72
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 8))) = v35
	v37 = base.I32_wrap_i64(v35)
	if base.Ui32(base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(32))%64)))) < base.Ui32(v37) {
		v199 = v3
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v20 = int32(408)
	goto L4
L3:
	;
	v20 = int32(404)
	goto L4
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v20)), 0, 4)))
	if v22 != int32(2) {
		v32 = v3
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4)))
	if v26 != int32(1) {
		v32 = int32(0)
		goto L1
	} else {
		goto L6
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = int32(2)
	v32 = int32(1)
	goto L1
L7:
	;
	m.G0 = v12 + int32(16)
	return v199
L8:
	;
	v45 = v37
	v51 = v37 << (uint(int32(2)) % 32)
	goto L11
L9:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v190)), 0, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32) int32)(m, v55)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L29
	} else {
		goto L59
	}
L10:
	;
	v185 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 352, 4))) = v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 404, 4))) = v185
	v190 = int32(644)
	goto L9
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v51)), 0, 4)))
	v58 = int64(1) << (uint(base.I64_extend_i32_u(v45)) % 64)
	v62 = int32(base.Ui32(v45)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 168, 4)))
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v64)), 0, 8)))
	if v58&v66 == int64(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v199 = int32(0)
	goto L7
L13:
	;
	if v32 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L14:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 192, 4)))
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v62)), 0, 8)))
	if v72&v58 == int64(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v32 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	if v128 == int32(0) {
		goto L13
	} else {
		goto L43
	}
L17:
	;
	v124 = F__ZN7handler21ha_direct_delete_rowsEPy(m, v55, v12+int32(8))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L29
	} else {
		goto L42
	}
L18:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 692, 4)))
	v118 = m.T0[v117].(func(*base.Module, int32) int32)(m, v55)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L29
	} else {
		goto L41
	}
L19:
	;
	if v76&int32(1) == int32(0) {
		goto L17
	} else {
		goto L40
	}
L20:
	;
	v82 = v76 & int32(1)
	if v82 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v83 = int32(408)
	goto L23
L22:
	;
	v83 = int32(404)
	goto L23
L23:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v83)), 0, 4)))
	if v85 != 0 {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v82 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v107 != 0 {
		v199 = v107
		goto L7
	} else {
		goto L38
	}
L26:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 176, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32) int32)(m, v55, int32(1))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 640, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, v55, int32(1))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L29
	} else {
		goto L34
	}
L29:
	;
	return int32(0)
L30:
	;
	if v91 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v95 = int32(0)
	goto L33
L32:
	;
	v95 = int32(2)
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 408, 4))) = v95
	v107 = v91
	goto L25
L34:
	;
	v101 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 352, 4))) = v101
	if v99 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v105 = v101
	goto L37
L36:
	;
	v105 = int32(2)
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 404, 4))) = v105
	v107 = v99
	goto L25
L38:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v108 != 0 {
		goto L18
	} else {
		goto L39
	}
L39:
	;
	goto L17
L40:
	;
	goto L18
L41:
	;
	v128 = v118
	goto L16
L42:
	;
	v128 = v124
	goto L16
L43:
	;
	if v32 == int32(0) {
		v199 = v128
		goto L7
	} else {
		goto L44
	}
L44:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v133 != int32(1) {
		goto L10
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 408, 4))) = int32(0)
	v190 = int32(180)
	goto L9
L46:
	;
	v181 = v45 + int32(1)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v181) <= base.Ui32(v182) {
		v45 = v181
		v51 = v51 + int32(4)
		goto L11
	} else {
		goto L58
	}
L47:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v143 == int32(1) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v171)), 0, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v55)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L29
	} else {
		goto L56
	}
L49:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 408, 4)))
	switch v147 - int32(1) {
	case 0:
		v151 = int32(188)
		goto L52
	case 1:
		goto L53
	default:
		goto L46
	}
L50:
	;
	goto L51
L51:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 404, 4)))
	switch v154 - int32(1) {
	case 0:
		goto L55
	case 1:
		goto L54
	default:
		goto L46
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 408, 4))) = int32(0)
	v171 = v151
	goto L48
L53:
	;
	v151 = int32(180)
	goto L52
L54:
	;
	v166 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 352, 4))) = v166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 404, 4))) = v166
	v171 = int32(644)
	goto L48
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 388, 4))) = int32(64)
	v159 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 404, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 352, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 332, 4))) = v159
	v171 = int32(636)
	goto L48
L56:
	;
	if v175 != 0 {
		v199 = v175
		goto L7
	} else {
		goto L57
	}
L57:
	;
	goto L46
L58:
	;
	goto L12
L59:
	;
	v199 = v128
	goto L7
}
func F__ZN12ha_partition19set_optimizer_costsEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 float64
	_ = v5
	var v7 float64
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v81 int64
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	v5 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2040, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 8))) = v5
	v7 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2048, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1232, 8))) = v7
	goto L1
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v11 = v9 + int32(168)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if base.Ui32(v15) <= base.Ui32(v16) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v43) < base.Ui32(v44) {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	v19 = int32(0)
	v20 = v15
	goto L6
L4:
	;
	goto L5
L5:
	;
	v43 = int32(-1)
	goto L2
L6:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	if v23 != int64(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	v43 = base.I32_wrap_i64(base.I64_ctz(v23)) + v19
	goto L2
L9:
	;
	goto L10
L10:
	;
	v32 = v20 + int32(8)
	if base.Ui32(v32) <= base.Ui32(v16) {
		v19 = v19 - int32(-64)
		v20 = v32
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v48 = v43
	goto L15
L13:
	;
	goto L14
L14:
	;
	return
L15:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v48<<(uint(int32(2))%32))), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 76, 4)))
	m.T0[v56].(func(*base.Module, int32, int32))(m, v54, l1)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	return
L18:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v61 = v59 + int32(168)
	v66 = int32(-1)
	v68 = v48 + int32(1)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
	if base.Ui32(v69) <= base.Ui32(v68) {
		v121 = v66
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v130) < base.Ui32(v131) {
		v48 = v130
		goto L15
	} else {
		goto L32
	}
L20:
	;
	v130 = v121
	goto L19
L21:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v76 = v71 + int32(base.Ui32(v68)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 8)))
	v81 = v77 & (int64(-1) << (uint(base.I64_extend_i32_u(v68)) % 64))
	if v81 == int64(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v87 = v76 + int32(8)
	v88 = v68
	goto L25
L23:
	;
	goto L24
L24:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v81)>>(uint(base.I64_extend_i32_u(v68&int32(63)))%64)))&int32(1) != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	if base.Ui32(v84) < base.Ui32(v87) {
		v121 = v66
		goto L20
	} else {
		goto L27
	}
L26:
	;
	v130 = base.I32_wrap_i64(base.I64_ctz(v96)) | v95&int32(-64)
	goto L19
L27:
	;
	v95 = v88 - int32(-64)
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
	if v96 == int64(0) {
		v87 = v87 + int32(8)
		v88 = v95
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v130 = v68
	goto L19
L30:
	;
	goto L31
L31:
	;
	v121 = base.I32_wrap_i64(base.I64_ctz(v81)) | v68&int32(-64)
	goto L20
L32:
	;
	goto L16
}
func F__ZN12ha_partition21handle_unordered_nextEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	v7 = int32(137)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1452, 1))))
	if v10&int32(1) != 0 {
		v13 = int32(1420)
	} else {
		v13 = int32(1416)
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v13)), 0, 4)))
	if v15 == int32(-1) {
		v80 = v7
		return v80
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
		if base.Ui32(v18) <= base.Ui32(v15) {
			v80 = v7
			return v80
		} else {
			v21 = v15 << (uint(int32(2)) % 32)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v22)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4)))
			switch v25 - int32(5) {
			case 0:
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 256, 4)))
				v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v24)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					if v38 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v15
						return int32(0)
					} else {
						v52 = v38
						if v52 != int32(137) {
							v80 = v52
							return v80
						} else {
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1452, 1))))
							if v55 == int32(1) {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
								v60 = v58 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v60
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
								v68 = v62
								v69 = v60
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
								v65 = v63 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v65
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
								v68 = v65
								v69 = v67
							}
							if base.Ui32(v69) < base.Ui32(v68) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
								v80 = int32(137)
								return v80
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
								if base.Ui32(v71) <= base.Ui32(v69) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
									v80 = int32(137)
									return v80
								} else {
									v74 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, l1, int32(0))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										return v74
									}
								}
							}
						}
					}
				}
			default:
				if l2 != 0 {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1436, 4)))
					v44 = F__ZN7handler18ha_index_next_sameEPhPKhj(m, v24, l1, v42, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						if v44 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v15
							return int32(0)
						} else {
							v52 = v44
							if v52 != int32(137) {
								v80 = v52
								return v80
							} else {
								v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1452, 1))))
								if v55 == int32(1) {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
									v60 = v58 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v60
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
									v68 = v62
									v69 = v60
								} else {
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
									v65 = v63 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v65
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
									v68 = v65
									v69 = v67
								}
								if base.Ui32(v69) < base.Ui32(v68) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
									v80 = int32(137)
									return v80
								} else {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
									if base.Ui32(v71) <= base.Ui32(v69) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
										v80 = int32(137)
										return v80
									} else {
										v74 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, l1, int32(0))
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											return v74
										}
									}
								}
							}
						}
					}
				} else {
					v48 = F__ZN7handler13ha_index_nextEPh(m, v24, l1)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						if v48 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v15
							return int32(0)
						} else {
							v52 = v48
							if v52 != int32(137) {
								v80 = v52
								return v80
							} else {
								v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1452, 1))))
								if v55 == int32(1) {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
									v60 = v58 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v60
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
									v68 = v62
									v69 = v60
								} else {
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
									v65 = v63 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v65
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
									v68 = v65
									v69 = v67
								}
								if base.Ui32(v69) < base.Ui32(v68) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
									v80 = int32(137)
									return v80
								} else {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
									if base.Ui32(v71) <= base.Ui32(v69) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
										v80 = int32(137)
										return v80
									} else {
										v74 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, l1, int32(0))
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											return v74
										}
									}
								}
							}
						}
					}
				}
			case 2:
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 244, 4)))
				v32 = m.T0[v31].(func(*base.Module, int32, int32) int32)(m, v24, v28+v21)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					if v32 != 0 {
						v52 = v32
						if v52 != int32(137) {
							v80 = v52
							return v80
						} else {
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1452, 1))))
							if v55 == int32(1) {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
								v60 = v58 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v60
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
								v68 = v62
								v69 = v60
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
								v65 = v63 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v65
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
								v68 = v65
								v69 = v67
							}
							if base.Ui32(v69) < base.Ui32(v68) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
								v80 = int32(137)
								return v80
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
								if base.Ui32(v71) <= base.Ui32(v69) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
									v80 = int32(137)
									return v80
								} else {
									v74 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, l1, int32(0))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										return v74
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v15
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZN12ha_partition21handler_stats_updatedEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int64
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v84 int64
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v220, v220__h uint64
	_, _ = v220, v220__h
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v253 int64
	_ = v253
	var v254 int64
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v272 int64
	_ = v272
	var v273 int64
	_ = v273
	var v276 int32
	_ = v276
	var v279 int64
	_ = v279
	var v284 int64
	_ = v284
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v8 = v6 + int32(192)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if base.Ui32(v12) <= base.Ui32(v13) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v40) < base.Ui32(v41) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v16 = int32(0)
	v17 = v12
	goto L5
L3:
	;
	goto L4
L4:
	;
	v40 = int32(-1)
	goto L1
L5:
	;
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	if v20 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v40 = base.I32_wrap_i64(base.I64_ctz(v20)) + v16
	goto L1
L8:
	;
	goto L9
L9:
	;
	v29 = v17 + int32(8)
	if base.Ui32(v29) <= base.Ui32(v13) {
		v16 = v16 - int32(-64)
		v17 = v29
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v44 = v40
	goto L14
L12:
	;
	goto L13
L13:
	;
	v141 = l0 + int32(1600)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v144 = v142 + int32(192)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 16, 4)))
	v156 = int32(63)
	v158 = int32(6)
	v159 = int32(base.Ui32(v155+v156) >> (uint(v158) % 32))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4)))
	v164 = int32(base.Ui32(v160+v156) >> (uint(v158) % 32))
	if base.Ui32(v159) < base.Ui32(v164) {
		goto L35
	} else {
		goto L36
	}
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(base.Ui32(v44)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(base.I64_extend_i32_u(v44))%64))&int64(1)) != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v44<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 256, 4))) = v5
	goto L18
L17:
	;
	goto L18
L18:
	;
	v69 = int32(-1)
	v71 = v44 + int32(1)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if base.Ui32(v72) <= base.Ui32(v71) {
		v124 = v69
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v133) < base.Ui32(v134) {
		v44 = v133
		goto L14
	} else {
		goto L32
	}
L20:
	;
	v133 = v124
	goto L19
L21:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v79 = v74 + int32(base.Ui32(v71)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
	v84 = v80 & (int64(-1) << (uint(base.I64_extend_i32_u(v71)) % 64))
	if v84 == int64(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v90 = v79 + int32(8)
	v91 = v71
	goto L25
L23:
	;
	goto L24
L24:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v84)>>(uint(base.I64_extend_i32_u(v71&int32(63)))%64)))&int32(1) != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	if base.Ui32(v87) < base.Ui32(v90) {
		v124 = v69
		goto L20
	} else {
		goto L27
	}
L26:
	;
	v133 = base.I32_wrap_i64(base.I64_ctz(v99)) | v98&int32(-64)
	goto L19
L27:
	;
	v98 = v91 - int32(-64)
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
	if v99 == int64(0) {
		v90 = v90 + int32(8)
		v91 = v98
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v133 = v71
	goto L19
L30:
	;
	goto L31
L31:
	;
	v124 = base.I32_wrap_i64(base.I64_ctz(v84)) | v71&int32(-64)
	goto L20
L32:
	;
	goto L15
L33:
	;
	return
L34:
	;
	v272 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 8)))
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 8)))
	if base.Ui32(v155) < base.Ui32(v160) {
		goto L58
	} else {
		goto L59
	}
L35:
	;
	v166 = v159
	goto L37
L36:
	;
	v166 = v164
	goto L37
L37:
	;
	if base.Ui32(v166) < base.Ui32(int32(2)) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v262 = v154
	v263 = v153
	goto L34
L39:
	;
	goto L40
L40:
	;
	v170 = v153 ^ int32(-1)
	v173 = v153 + v166<<(uint(int32(3))%32)
	v174 = int32(8)
	v175 = v173 - v174
	v177 = v153 + v174
	if base.Ui32(v177) < base.Ui32(v175) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v243 = v233
	v244 = v234
	goto L55
L42:
	;
	v233 = v154
	v234 = v153
	goto L41
L43:
	;
	v179 = v175
	goto L45
L44:
	;
	v179 = v177
	goto L45
L45:
	;
	v180 = v170 + v179
	if base.Ui32(v180) < base.Ui32(int32(152)) {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v184 = v173 - int32(8)
	if base.Ui32(v177) < base.Ui32(v184) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v186 = v184
	goto L49
L48:
	;
	v186 = v177
	goto L49
L49:
	;
	v191 = (v186+v170)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v153) < base.Ui32(v154+v191))&base.B2i32(base.Ui32(v154) < base.Ui32(v191+v153)) != 0 {
		goto L42
	} else {
		goto L50
	}
L50:
	;
	v197 = int32(3)
	v200 = int32(base.Ui32(v180)>>(uint(v197)%32)) + int32(1)
	v202 = v200 & int32(1073741822)
	v204 = v202 << (uint(v197) % 32)
	v205 = v154 + v204
	v206 = v204 + v153
	v209 = v153
	v210 = v154
	v211 = v202
	goto L51
L51:
	;
	v217 = int32(0)
	base.Simd_p_fx108(m, v209, v210)
	v224 = int32(16)
	v229 = v211 - int32(2)
	if v229 != 0 {
		v209 = v209 + v224
		v210 = v210 + v224
		v211 = v229
		goto L51
	} else {
		goto L53
	}
L52:
	;
	if v202 == v200 {
		v262 = v205
		v263 = v206
		goto L34
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	v233 = v205
	v234 = v206
	goto L41
L55:
	;
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 8)))
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 8))) = v253 | v254
	v257 = int32(8)
	v258 = v243 + v257
	v260 = v244 + v257
	if base.Ui32(v260) < base.Ui32(v175) {
		v243 = v258
		v244 = v260
		goto L55
	} else {
		goto L57
	}
L56:
	;
	v262 = v258
	v263 = v260
	goto L34
L57:
	;
	goto L56
L58:
	;
	v276 = v155
	goto L60
L59:
	;
	v276 = v160
	goto L60
L60:
	;
	v279 = int64(-1)
	if v276&int32(63) != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v284 = int64(-1)<<(uint(base.I64_extend_i32_u(v276))%64) ^ v279
	goto L63
L62:
	;
	v284 = v279
	goto L63
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 8))) = v272 | v273&v284
	goto L33
}
func F__ZN12ha_partition22pre_direct_delete_rowsEv(m *base.Module, l0 int32) int32 {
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
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v10)
	v14 = F__ZN12ha_partition18direct_delete_rowsEPy(m, l0, v7+int32(8))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v9)
		m.G0 = v7 + int32(16)
		return v14
	}
}
func F__ZN12ha_partition22start_part_bulk_insertEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int64
	_ = v21
	var v25 int32
	_ = v25
	var v31 int64
	_ = v31
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v70 int32
	_ = v70
	var v80 int64
	_ = v80
	var v84 int64
	_ = v84
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v113 int64
	_ = v113
	v6 = int64(0)
	v11, v11__h = 0x0, 0x0
	v14 = int64(1) << (uint(base.I64_extend_i32_u(l2)) % 64)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4)))
	v17 = int32(base.Ui32(l2) >> (uint(int32(6)) % 32))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v17<<(uint(int32(3))%32))), 0, 8)))
	if v14&v21 != v6 {
		v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 8))) = v113 + int64(1)
		return
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(base.Ui32(v25)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
		if int64(base.Ui64(v31)>>(uint(base.I64_extend_i32_u(v25))%64))&int64(1) == int64(0) {
			v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 8))) = v113 + int64(1)
			return
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2252, 4)))
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
			if base.Ui64(v39-int64(1)) < base.Ui64(int64(9)) {
				v56 = v38
			} else {
				if base.Ui32(v25) < base.Ui32(int32(10)) {
					v56 = v38
				} else {
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 8)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1536, 4)))
					if base.B2i32(v46 == int64(0))&base.B2i32(v49 != int32(0)) != 0 {
						v56 = v38
					} else {
						v55 = base.I32_div_u_s(v38*int32(10), v25)
						v56 = v55
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2252, 4))) = v56
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+l2<<(uint(int32(2))%32))), 0, 4)))
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
			if base.Ui64(v63) < base.Ui64(int64(10)) {
				v84 = v63
			} else {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
				v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 8)))
				if v67 != int64(0) {
					if base.Ui64(v63) <= base.Ui64(v67) {
						v84 = v6
					} else {
						v80 = base.I64_div_u_s(v63-v67, base.I64_extend_i32_u(v66))
						v84 = v80 + int64(1)
					}
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1536, 4)))
					if v70 == int32(0) {
						if base.Ui64(v63) <= base.Ui64(v67) {
							v84 = v6
						} else {
							v80 = base.I64_div_u_s(v63-v67, base.I64_extend_i32_u(v66))
							v84 = v80 + int64(1)
						}
					} else {
						if base.Ui32(v66) < base.Ui32(int32(2)) {
							if base.Ui64(v63) <= base.Ui64(v67) {
								v84 = v6
							} else {
								v80 = base.I64_div_u_s(v63-v67, base.I64_extend_i32_u(v66))
								v84 = v80 + int64(1)
							}
						} else {
							v84 = int64(base.Ui64(v63) >> (uint(int64(1)) % 64))
						}
					}
				}
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1024, 8))) = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 8))) = v84
			v89, v89__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v62, int32(1032), v89, v89__h)
			base.Simd_p_v128_store(m, v62, int32(1048), v11, v11__h)
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 724, 4)))
			m.T0[v96].(func(*base.Module, int32, int64, int32))(m, v62, v84, int32(0))
			mBase = m.M
			v98 = m.ExcPending
			if v98 != 0 {
				return
			} else {
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4)))
				v102 = v99 + v17<<(uint(int32(3))%32)
				v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8))) = v103 | v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2252, 4))) = v38
				v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 8))) = v113 + int64(1)
				return
			}
		}
	}
}
func F__ZN12ha_partition7analyzeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v5 = F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m, l0, l1, l2, int32(2))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			return v5
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			if v10 == int32(0) {
				return v5
			} else {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
				if v13&int32(8) == int32(0) {
					return v5
				} else {
					v19 = F__ZN12ha_partition4infoEj(m, l0, int32(26))
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						return v5
					}
				}
			}
		}
	}
}
func F__ZN12ha_partition7recordsEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v31 int32
	_ = v31
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v74 int32
	_ = v74
	var v77 int64
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int64
	_ = v154
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v10 = v8 + int32(168)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if base.Ui32(v14) <= base.Ui32(v15) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v43) <= base.Ui32(v42) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v18 = int32(0)
	v19 = v14
	goto L5
L3:
	;
	goto L4
L4:
	;
	v42 = int32(-1)
	goto L1
L5:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	if v22 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v42 = base.I32_wrap_i64(base.I64_ctz(v22)) + v18
	goto L1
L8:
	;
	goto L9
L9:
	;
	v31 = v19 + int32(8)
	if base.Ui32(v31) <= base.Ui32(v15) {
		v18 = v18 - int32(-64)
		v19 = v31
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	return int64(0)
L12:
	;
	goto L13
L13:
	;
	v48 = v42
	v50 = int64(0)
	goto L14
L14:
	;
	v55 = v48 << (uint(int32(2)) % 32)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v56)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 100, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v58)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	return v154
L16:
	;
	return int64(0)
L17:
	;
	if v61 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int64(-1)
L19:
	;
	goto L20
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v55)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 104, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32) int64)(m, v70)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	if v73 != int64(-1) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v77 = v50 + v73
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v80 = v78 + int32(168)
	v85 = int32(-1)
	v87 = v48 + int32(1)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
	if base.Ui32(v88) <= base.Ui32(v87) {
		v140 = v85
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v154 = int64(-1)
	goto L24
L24:
	;
	goto L15
L25:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v149) < base.Ui32(v150) {
		v48 = v149
		v50 = v77
		goto L14
	} else {
		goto L38
	}
L26:
	;
	v149 = v140
	goto L25
L27:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v95 = v90 + int32(base.Ui32(v87)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
	v100 = v96 & (int64(-1) << (uint(base.I64_extend_i32_u(v87)) % 64))
	if v100 == int64(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v106 = v95 + int32(8)
	v107 = v87
	goto L31
L29:
	;
	goto L30
L30:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v100)>>(uint(base.I64_extend_i32_u(v87&int32(63)))%64)))&int32(1) != 0 {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	if base.Ui32(v103) < base.Ui32(v106) {
		v140 = v85
		goto L26
	} else {
		goto L33
	}
L32:
	;
	v149 = base.I32_wrap_i64(base.I64_ctz(v115)) | v114&int32(-64)
	goto L25
L33:
	;
	v114 = v107 - int32(-64)
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
	if v115 == int64(0) {
		v106 = v106 + int32(8)
		v107 = v114
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v149 = v87
	goto L25
L36:
	;
	goto L37
L37:
	;
	v140 = base.I32_wrap_i64(base.I64_ctz(v100)) | v87&int32(-64)
	goto L26
L38:
	;
	v154 = v77
	goto L24
}
func F__ZN12ha_partition9cond_pushEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v31 int32
	_ = v31
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v59 int64
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v108 int64
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	v3 = int32(0)
	v10 = l0 + int32(1600)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if base.Ui32(v14) <= base.Ui32(v15) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v42) < base.Ui32(v43) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v18 = int32(0)
	v19 = v14
	goto L5
L3:
	;
	goto L4
L4:
	;
	v42 = int32(-1)
	goto L1
L5:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	if v22 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v42 = base.I32_wrap_i64(base.I64_ctz(v22)) + v18
	goto L1
L8:
	;
	goto L9
L9:
	;
	v31 = v19 + int32(8)
	if base.Ui32(v31) <= base.Ui32(v15) {
		v18 = v18 - int32(-64)
		v19 = v31
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v47 = v3
	v48 = v42
	goto L14
L12:
	;
	v162 = v3
	goto L13
L13:
	;
	return v162
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(base.Ui32(v48)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v59)>>(uint(base.I64_extend_i32_u(v48))%64))&int64(1) == int64(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v162 = v86
	goto L13
L16:
	;
	v93 = int32(-1)
	v95 = v48 + int32(1)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if base.Ui32(v96) <= base.Ui32(v95) {
		v148 = v93
		goto L24
	} else {
		goto L25
	}
L17:
	;
	v86 = v47
	goto L16
L18:
	;
	v67 = v48 << (uint(int32(2)) % 32)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v68)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 412, 4)))
	if v71 == l1 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 540, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v70, l1)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return int32(0)
L21:
	;
	if v75 != 0 {
		v86 = l1
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v67)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 412, 4))) = l1
	goto L17
L23:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v157) < base.Ui32(v158) {
		v47 = v86
		v48 = v157
		goto L14
	} else {
		goto L36
	}
L24:
	;
	v157 = v148
	goto L23
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v103 = v98 + int32(base.Ui32(v95)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
	v108 = v104 & (int64(-1) << (uint(base.I64_extend_i32_u(v95)) % 64))
	if v108 == int64(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v114 = v103 + int32(8)
	v115 = v95
	goto L29
L27:
	;
	goto L28
L28:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v108)>>(uint(base.I64_extend_i32_u(v95&int32(63)))%64)))&int32(1) != 0 {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	if base.Ui32(v111) < base.Ui32(v114) {
		v148 = v93
		goto L24
	} else {
		goto L31
	}
L30:
	;
	v157 = base.I32_wrap_i64(base.I64_ctz(v123)) | v122&int32(-64)
	goto L23
L31:
	;
	v122 = v115 - int32(-64)
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8)))
	if v123 == int64(0) {
		v114 = v114 + int32(8)
		v115 = v122
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v157 = v95
	goto L23
L34:
	;
	goto L35
L35:
	;
	v148 = base.I32_wrap_i64(base.I64_ctz(v108)) | v95&int32(-64)
	goto L24
L36:
	;
	goto L15
}
