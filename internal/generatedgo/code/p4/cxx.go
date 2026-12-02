package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxx_global_array_dtor_11(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	F__ZN5tpool10task_groupD2Ev(m, int32(27617160))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_4(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547776, 0, 4))) = int32(16856580)
	goto L1
L1:
	;
	F__ZN10Tablespace8shutdownEv(m, int32(27547776))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27547816, 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547776, 0, 4))) = int32(16856648)
	v24 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27547813, 0, 1))) = uint8(v24)
	goto L7
L3:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	F__ZN10Tablespace8shutdownEv(m, int32(27547776))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547780, 0, 4)))
	if v36 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547784, 0, 4)))
	if v36 != v38 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	return
L15:
	;
	v42 = v38 - int32(208)
	goto L18
L16:
	;
	v54 = v36
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547784, 0, 4))) = v36
	if v54 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v42)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L20
	}
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547780, 0, 4)))
	v54 = v53
	goto L17
L20:
	;
	if v42 != v36 {
		v42 = v42 - int32(208)
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	goto L14
L23:
	;
	F_dlfree(m, v54)
	mBase = m.M
	goto L22
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v62 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v66 = F_malloc_usable_size(m, v54)
	mBase = m.M
	v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
	goto L23
}
func F___cxx_global_array_dtor_x2e133(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27463751, 0, 1))))
	if v3 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463748, 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463740, 0, 4)))
		if v9 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, v9)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, v9)
		mBase = m.M
	} else {
	}
	v23 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27463739, 0, 1))))
	if v23 < int32(0) {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463736, 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463728, 0, 4)))
		if v29 == int32(0) {
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v33 == int32(0) {
			} else {
				v37 = F_malloc_usable_size(m, v29)
				mBase = m.M
				v40 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v37))
			}
		}
		F_dlfree(m, v29)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e15_5(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617288, 0, 4))) = int32(16856024)
	v6 = F__ZNSt3__218condition_variableD2Ev(m, int32(27617328))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v9 = F__ZNSt3__25mutexD2Ev(m, int32(27617304))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	}
}
func F___cxx_global_array_dtor_x2e19(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616644, 0, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v4)
		mBase = m.M
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
		F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v6)
		mBase = m.M
		v8 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 31, 1))))
		if v8 < int32(0) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 28, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 20, 4)))
			F___wrap_free(m, v12)
			mBase = m.M
		} else {
		}
		F___wrap_free(m, v3)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e31_2(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462671, 0, 1))))
	if v3 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462668, 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462660, 0, 4)))
		if v9 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, v9)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, v9)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e32_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27459016, 0, 1))))
	if v3 == int32(1) {
		v6 = m.G0
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27459016, 0, 1))) = uint8(v8)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459000, 0, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e34_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462691, 0, 1))))
	if v3 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462688, 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462680, 0, 4)))
		if v9 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, v9)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, v9)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e57(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743732, 0, 4)))
	if v4 == int32(0) {
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743728, 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v10 = int32(27743724)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743724, 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v12
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743732, 0, 4))) = int32(0)
		if v8 == v10 {
		} else {
			v21 = v8
			for {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
				if v21 == int32(0) {
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v27 == int32(0) {
					} else {
						v31 = F_malloc_usable_size(m, v21)
						mBase = m.M
						v34 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v31))
					}
				}
				F_dlfree(m, v21)
				mBase = m.M
				if v23 != int32(27743724) {
					v21 = v23
					continue
				} else {
					break
				}
				break
			}
		}
	}
	return
}
