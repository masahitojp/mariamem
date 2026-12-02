package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxx_global_array_dtor_6(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	F__ZN5tpool10task_groupD2Ev(m, int32(27567512))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e15_7(m *base.Module, l0 int32) {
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
	v2 = int32(27744396)
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744396, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744396, 0, 4))) = int32(0)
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
func F___cxx_global_array_dtor_x2e29(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395116, 0, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = m.G0
	v8 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	v40 = int32(27395108)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395108, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395108, 0, 4))) = int32(0)
	if v41 != 0 {
		goto L20
	} else {
		goto L21
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if v14 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	goto L9
L7:
	;
	goto L8
L8:
	;
	if v8 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	m.T0[v14].(func(*base.Module, int32))(m, v15)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	if v12 != 0 {
		v8 = v12
		goto L4
	} else {
		goto L19
	}
L16:
	;
	F_dlfree(m, v8)
	mBase = m.M
	goto L15
L17:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v27 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v31 = F_malloc_usable_size(m, v8)
	mBase = m.M
	v34 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v31))
	goto L16
L19:
	;
	goto L5
L20:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395112, 0, 4)))
	if v41 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	goto L22
L22:
	;
	return
L23:
	;
	goto L22
L24:
	;
	F_dlfree(m, v41)
	mBase = m.M
	goto L23
L25:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v50 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v54 = F_malloc_usable_size(m, v41)
	mBase = m.M
	v57 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v54))
	goto L24
}
func F___cxx_global_array_dtor_x2e32_3(m *base.Module, l0 int32) {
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
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498888, 0, 1))))
	if v3 == int32(1) {
		v6 = m.G0
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498888, 0, 1))) = uint8(v8)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498872, 0, 4)))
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
func F___cxx_global_array_dtor_x2e33_2(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v2 = m.G1
	v7 = F__ZNSt3__218condition_variableD2Ev(m, v2+int32(424))
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v11 = F__ZNSt3__25mutexD2Ev(m, v2+int32(400))
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			return
		}
	}
}
func F___cxx_global_array_dtor_x2e59(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = F__ZNSt3__25mutexD2Ev(m, int32(27743736))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e70(m *base.Module, l0 int32) {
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
	v3 = int32(168)
	for {
		v6 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(27462943))), 0, 1))))
		if v6 < int32(0) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(27462940))), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(27462932))), 0, 4)))
			if v14 == int32(0) {
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v18 == int32(0) {
				} else {
					v22 = F_malloc_usable_size(m, v14)
					mBase = m.M
					v25 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v22))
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
