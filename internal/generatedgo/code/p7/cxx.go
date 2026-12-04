package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxx_global_array_dtor_14(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746096, 0, 4)))
	if v3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746100, 0, 4))) = v3
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746104, 0, 4)))
		if v3 == int32(0) {
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v11 == int32(0) {
			} else {
				v15 = F_malloc_usable_size(m, v3)
				mBase = m.M
				v18 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v15))
			}
		}
		F_dlfree(m, v3)
		mBase = m.M
	} else {
	}
	v21 = F__ZNSt3__25mutexD2Ev(m, int32(27746048))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_9(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741512, 0, 4)))
	if v3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741516, 0, 4))) = v3
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741520, 0, 4)))
		if v3 == int32(0) {
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v11 == int32(0) {
			} else {
				v15 = F_malloc_usable_size(m, v3)
				mBase = m.M
				v18 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v15))
			}
		}
		F_dlfree(m, v3)
		mBase = m.M
	} else {
	}
	v20 = int32(18741488)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 20, 4))) = int32(0)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 8, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 4, 4)))
	v31 = (v27 - v28) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v31) {
		v35 = v28
		for {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			F___wrap_free(m, v39)
			mBase = m.M
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 4, 4)))
			v43 = v41 + int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 4, 4))) = v43
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 8, 4)))
			v47 = int32(2)
			v48 = (v45 - v43) >> (uint(v47) % 32)
			if base.Ui32(v47) < base.Ui32(v48) {
				v35 = v43
				continue
			} else {
				break
			}
			break
		}
		v52 = v43
		v53 = v45
		v54 = v48
	} else {
		v52 = v28
		v53 = v27
		v54 = v31
	}
	switch v54 - int32(1) {
	case 0:
		v60 = int32(512)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 16, 4))) = v60
	case 1:
		v60 = int32(1024)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 16, 4))) = v60
	default:
	}
	if v52 == v53 {
	} else {
		v65 = v52
		for {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
			F___wrap_free(m, v69)
			mBase = m.M
			v72 = v65 + int32(4)
			if v72 != v53 {
				v65 = v72
				continue
			} else {
				break
			}
			break
		}
		v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 4, 4)))
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 8, 4)))
		if v74 == v75 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 8, 4))) = v75 + (v74-v75+int32(3))&int32(-4)
		}
	}
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741488, 0, 4)))
	if v89 != 0 {
		F___wrap_free(m, v89)
		mBase = m.M
	} else {
	}
	v91 = int32(18739416)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739420, 0, 4)))
	if v93 != 0 {
		v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
		F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v91, v94)
		mBase = m.M
		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
		F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v91, v96)
		mBase = m.M
		F___wrap_free(m, v93)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e15_6(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746160, 0, 4)))
	if v3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746164, 0, 4))) = v3
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746168, 0, 4)))
		if v3 == int32(0) {
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v11 == int32(0) {
			} else {
				v15 = F_malloc_usable_size(m, v3)
				mBase = m.M
				v18 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v15))
			}
		}
		F_dlfree(m, v3)
		mBase = m.M
	} else {
	}
	v21 = F__ZNSt3__25mutexD2Ev(m, int32(27746112))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e32_4(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	F__ZN21rpl_binlog_state_baseD2Ev(m, int32(27614432))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e35_3(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477676, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477672, 0, 4)))
	if v6 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v4
	} else {
	}
	if v4 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477672, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v9
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e48(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745760, 0, 4))) = int32(16858200)
	v6 = F__ZNSt3__218condition_variableD2Ev(m, int32(27745800))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v9 = F__ZNSt3__25mutexD2Ev(m, int32(27745776))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	}
}
func F___cxx_global_array_dtor_x2e94(m *base.Module, l0 int32) {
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
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27473664, 0, 1))))
	if v3 == int32(1) {
		v6 = m.G0
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27473664, 0, 1))) = uint8(v8)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473648, 0, 4)))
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
