package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxx_global_array_dtor_12(m *base.Module, l0 int32) {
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
	var v10 int32
	_ = v10
	v2 = int32(27745088)
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745088, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745088, 0, 4))) = int32(0)
	if v3 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		m.T0[v8].(func(*base.Module, int32))(m, v3)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F___cxx_global_array_dtor_3(m *base.Module, l0 int32) {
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
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27477611, 0, 1))))
	if v3 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477608, 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477600, 0, 4)))
		if v9 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, v9)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, v9)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e109(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	v3 = int32(288)
	for {
		v6 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(27465599))), 0, 1))))
		if v6 < int32(0) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(27465596))), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(27465588))), 0, 4)))
			if v14 == int32(0) {
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v18 == int32(0) {
				} else {
					v22 = F_malloc_usable_size(m, v14)
					mBase = m.M
					v25 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v22))
				}
			}
			F_dlfree(m, v14)
			mBase = m.M
		} else {
		}
		v28 = v3 - int32(12)
		if v28 != 0 {
			v3 = v28
			continue
		} else {
			break
		}
		break
	}
	return
}
func F___cxx_global_array_dtor_x2e31_5(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v2 = int32(27587776)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587780, 0, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		F__ZNSt3__26__treeIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v2, v5)
		mBase = m.M
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		F__ZNSt3__26__treeIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v2, v7)
		mBase = m.M
		F___wrap_free(m, v4)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e34_2(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469548, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469544, 0, 4)))
	if v6 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v4
	} else {
	}
	if v4 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469544, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v9
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e36_1(m *base.Module, l0 int32) {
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
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27464883, 0, 1))))
	if v3 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464880, 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464872, 0, 4)))
		if v9 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, v9)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, v9)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e40_2(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745296, 0, 4))) = int32(16858200)
	v6 = F__ZNSt3__218condition_variableD2Ev(m, int32(27745336))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v9 = F__ZNSt3__25mutexD2Ev(m, int32(27745312))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	}
}
func F___cxx_global_array_dtor_x2e42_3(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	F__ZN5tpool10task_groupD2Ev(m, int32(27745400))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e52(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = F__ZNSt3__26localeD1Ev(m, int32(27466452))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e91(m *base.Module, l0 int32) {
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
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27473640, 0, 1))))
	if v3 == int32(1) {
		v6 = m.G0
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27473640, 0, 1))) = uint8(v8)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473624, 0, 4)))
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
