package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK19Item_func_bit_count17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18553456, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK19Item_func_collation12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(128))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16588132)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v67
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK19Item_func_concat_ws17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18556692, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK19Item_func_monthname12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(136))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16642956)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v69
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK19Item_func_numpoints12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(152))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16485236)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v73
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 2))) = uint16(v36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16471724)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v81
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK19Item_func_row_count17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18553600, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK19Item_func_to_number17Ha_double_integer8val_realEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 float64
	_ = v91
	var v93 float64
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(144)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v11 + int32(62)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 148, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, v25, v11+int32(40))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		v65 = int32(m.ExcTag)
		v66 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))))
		if v69 == int32(1) {
			v72 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))) = uint8(v72)
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
			F_my_free(m, v74)
			mBase = m.M
			v76 = m.ExcPending
			if v76 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return float64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v65)
					m.ExcVals[0] = uint64(v66)
					m.ExcPending = 1
				}
				return float64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v65)
				m.ExcVals[0] = uint64(v66)
				m.ExcPending = 1
			}
			return float64(0)
		}
	} else {
		if v30 == int32(0) {
			v86 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v86)
			v93 = float64(0)
			v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))))
			if v94 == int32(1) {
				v97 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))) = uint8(v97)
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
				F_my_free(m, v99)
				mBase = m.M
				v101 = m.ExcPending
				if v101 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						return float64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v11 + int32(144)
					return v93
				}
			} else {
				m.G0 = v11 + int32(144)
				return v93
			}
		} else {
			v34 = F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String(m, v30)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				v65 = int32(m.ExcTag)
				v66 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))))
				if v69 == int32(1) {
					v72 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))) = uint8(v72)
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
					F_my_free(m, v74)
					mBase = m.M
					v76 = m.ExcPending
					if v76 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return float64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v65)
							m.ExcVals[0] = uint64(v66)
							m.ExcPending = 1
						}
						return float64(0)
					}
				} else {
					{
						m.ExcTag = uint32(v65)
						m.ExcVals[0] = uint64(v66)
						m.ExcPending = 1
					}
					return float64(0)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v34)
				if v34 != 0 {
					v93 = float64(0)
					v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))))
					if v94 == int32(1) {
						v97 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))) = uint8(v97)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
						F_my_free(m, v99)
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								return float64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v11 + int32(144)
							return v93
						}
					} else {
						m.G0 = v11 + int32(144)
						return v93
					}
				} else {
					v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v38
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v41
					F__ZNK6Parser7Integer13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v11+int32(24), l1+int32(164), v11+int32(8), v40)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v65 = int32(m.ExcTag)
						v66 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))))
						if v69 == int32(1) {
							v72 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))) = uint8(v72)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
							F_my_free(m, v74)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return float64(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v65)
									m.ExcVals[0] = uint64(v66)
									m.ExcPending = 1
								}
								return float64(0)
							}
						} else {
							{
								m.ExcTag = uint32(v65)
								m.ExcVals[0] = uint64(v66)
								m.ExcPending = 1
							}
							return float64(0)
						}
					} else {
						v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v51)
						if v51 != int32(1) {
							v91 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8)))
							v93 = v91
							v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))))
							if v94 == int32(1) {
								v97 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))) = uint8(v97)
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
								F_my_free(m, v99)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										return float64(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v11 + int32(144)
									return v93
								}
							} else {
								m.G0 = v11 + int32(144)
								return v93
							}
						} else {
							v55 = m.G1
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(372))), 0, 4)))
							F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v58, l1+int32(316), v30)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								v65 = int32(m.ExcTag)
								v66 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))))
								if v69 == int32(1) {
									v72 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))) = uint8(v72)
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
									F_my_free(m, v74)
									mBase = m.M
									v76 = m.ExcPending
									if v76 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return float64(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v65)
											m.ExcVals[0] = uint64(v66)
											m.ExcPending = 1
										}
										return float64(0)
									}
								} else {
									{
										m.ExcTag = uint32(v65)
										m.ExcVals[0] = uint64(v66)
										m.ExcPending = 1
									}
									return float64(0)
								}
							} else {
								v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
								if v90 != 0 {
									v93 = float64(0)
								} else {
									v91 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8)))
									v93 = v91
								}
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))))
								if v94 == int32(1) {
									v97 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 1))) = uint8(v97)
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
									F_my_free(m, v99)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v107 = m.ExcPending
										if v107 != 0 {
											return float64(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v11 + int32(144)
										return v93
									}
								} else {
									m.G0 = v11 + int32(144)
									return v93
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK19Item_func_to_number25Ha_double_signed_currency8val_realEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 float64
	_ = v5
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int64
	_ = v76
	var v85 int32
	_ = v85
	var v86 float64
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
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
	var v144 float64
	_ = v144
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	v3 = int32(0)
	v5 = float64(0)
	v12 = l1 + int32(132)
	v13 = m.G0
	v15 = v13 - int32(144)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v15 + int32(38)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 148, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32, int32) int32)(m, v29, v15+int32(16))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		v122 = int32(m.ExcTag)
		v123 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v15
		v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
		if v126 == int32(1) {
			v129 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v129)
			v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
			F_my_free(m, v131)
			mBase = m.M
			v133 = m.ExcPending
			if v133 != 0 {
				m.ExcPending = 0
				m.G0 = v15
				F__ZSt9terminatev(m)
				mBase = m.M
				v141 = m.ExcPending
				if v141 != 0 {
					return float64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v122)
					m.ExcVals[0] = uint64(v123)
					m.ExcPending = 1
				}
				return float64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v122)
				m.ExcVals[0] = uint64(v123)
				m.ExcPending = 1
			}
			return float64(0)
		}
	} else {
		if v34 != 0 {
			v36 = F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String(m, v34)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				v122 = int32(m.ExcTag)
				v123 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v15
				v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
				if v126 == int32(1) {
					v129 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v129)
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
					F_my_free(m, v131)
					mBase = m.M
					v133 = m.ExcPending
					if v133 != 0 {
						m.ExcPending = 0
						m.G0 = v15
						F__ZSt9terminatev(m)
						mBase = m.M
						v141 = m.ExcPending
						if v141 != 0 {
							return float64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v122)
							m.ExcVals[0] = uint64(v123)
							m.ExcPending = 1
						}
						return float64(0)
					}
				} else {
					{
						m.ExcTag = uint32(v122)
						m.ExcVals[0] = uint64(v123)
						m.ExcPending = 1
					}
					return float64(0)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v36)
				if v36 != 0 {
					v144 = v5
					v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
					if v149 == int32(1) {
						v152 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
						F_my_free(m, v154)
						mBase = m.M
						v156 = m.ExcPending
						if v156 != 0 {
							m.ExcPending = 0
							m.G0 = v15
							F__ZSt9terminatev(m)
							mBase = m.M
							v162 = m.ExcPending
							if v162 != 0 {
								return float64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v15 + int32(144)
							return v144
						}
					} else {
						m.G0 = v15 + int32(144)
						return v144
					}
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if v42 == int32(0) {
						v70 = v40
						v71 = v3
						v72 = v41
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 124, 4))) = v70
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 120, 4))) = v72
						v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 120, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v76
						F__ZNK6Parser26Currency_with_postfix_sign13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v15+int32(128), l1+int32(148), v15+int32(8), v39)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							v122 = int32(m.ExcTag)
							v123 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v15
							v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
							if v126 == int32(1) {
								v129 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v129)
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
								F_my_free(m, v131)
								mBase = m.M
								v133 = m.ExcPending
								if v133 != 0 {
									m.ExcPending = 0
									m.G0 = v15
									F__ZSt9terminatev(m)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return float64(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v122)
										m.ExcVals[0] = uint64(v123)
										m.ExcPending = 1
									}
									return float64(0)
								}
							} else {
								{
									m.ExcTag = uint32(v122)
									m.ExcVals[0] = uint64(v123)
									m.ExcPending = 1
								}
								return float64(0)
							}
						} else {
							v86 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 8)))
							v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 1))))
							v88 = int32(1)
							if v71&(v87^v88) == v88 {
								v93 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v93)
								v144 = base.F64_neg(v86)
								v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
								if v149 == int32(1) {
									v152 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
									F_my_free(m, v154)
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										m.ExcPending = 0
										m.G0 = v15
										F__ZSt9terminatev(m)
										mBase = m.M
										v162 = m.ExcPending
										if v162 != 0 {
											return float64(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v15 + int32(144)
										return v144
									}
								} else {
									m.G0 = v15 + int32(144)
									return v144
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v87)
								if v87&int32(1) == int32(0) {
									v144 = v86
									v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
									if v149 == int32(1) {
										v152 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
										F_my_free(m, v154)
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											m.ExcPending = 0
											m.G0 = v15
											F__ZSt9terminatev(m)
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return float64(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v15 + int32(144)
											return v144
										}
									} else {
										m.G0 = v15 + int32(144)
										return v144
									}
								} else {
									v106 = m.G1
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(372))), 0, 4)))
									F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v109, l1+int32(316), v34)
									mBase = m.M
									v113 = m.ExcPending
									if v113 != 0 {
										v122 = int32(m.ExcTag)
										v123 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v15
										v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
										if v126 == int32(1) {
											v129 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v129)
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
											F_my_free(m, v131)
											mBase = m.M
											v133 = m.ExcPending
											if v133 != 0 {
												m.ExcPending = 0
												m.G0 = v15
												F__ZSt9terminatev(m)
												mBase = m.M
												v141 = m.ExcPending
												if v141 != 0 {
													return float64(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v122)
													m.ExcVals[0] = uint64(v123)
													m.ExcPending = 1
												}
												return float64(0)
											}
										} else {
											{
												m.ExcTag = uint32(v122)
												m.ExcVals[0] = uint64(v123)
												m.ExcPending = 1
											}
											return float64(0)
										}
									} else {
										v144 = float64(0)
										v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
										if v149 == int32(1) {
											v152 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
											F_my_free(m, v154)
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												m.ExcPending = 0
												m.G0 = v15
												F__ZSt9terminatev(m)
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return float64(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v15 + int32(144)
												return v144
											}
										} else {
											m.G0 = v15 + int32(144)
											return v144
										}
									}
								}
							}
						}
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
						v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
						if v46&int32(223) != int32(83) {
							v66 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v66)
							v106 = m.G1
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(372))), 0, 4)))
							F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v109, l1+int32(316), v34)
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								v122 = int32(m.ExcTag)
								v123 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v15
								v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
								if v126 == int32(1) {
									v129 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v129)
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
									F_my_free(m, v131)
									mBase = m.M
									v133 = m.ExcPending
									if v133 != 0 {
										m.ExcPending = 0
										m.G0 = v15
										F__ZSt9terminatev(m)
										mBase = m.M
										v141 = m.ExcPending
										if v141 != 0 {
											return float64(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v122)
											m.ExcVals[0] = uint64(v123)
											m.ExcPending = 1
										}
										return float64(0)
									}
								} else {
									{
										m.ExcTag = uint32(v122)
										m.ExcVals[0] = uint64(v123)
										m.ExcPending = 1
									}
									return float64(0)
								}
							} else {
								v144 = float64(0)
								v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
								if v149 == int32(1) {
									v152 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
									F_my_free(m, v154)
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										m.ExcPending = 0
										m.G0 = v15
										F__ZSt9terminatev(m)
										mBase = m.M
										v162 = m.ExcPending
										if v162 != 0 {
											return float64(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v15 + int32(144)
										return v144
									}
								} else {
									m.G0 = v15 + int32(144)
									return v144
								}
							}
						} else {
							if v40 == int32(0) {
								v66 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v66)
								v106 = m.G1
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(372))), 0, 4)))
								F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v109, l1+int32(316), v34)
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									v122 = int32(m.ExcTag)
									v123 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v15
									v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
									if v126 == int32(1) {
										v129 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v129)
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
										F_my_free(m, v131)
										mBase = m.M
										v133 = m.ExcPending
										if v133 != 0 {
											m.ExcPending = 0
											m.G0 = v15
											F__ZSt9terminatev(m)
											mBase = m.M
											v141 = m.ExcPending
											if v141 != 0 {
												return float64(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v122)
												m.ExcVals[0] = uint64(v123)
												m.ExcPending = 1
											}
											return float64(0)
										}
									} else {
										{
											m.ExcTag = uint32(v122)
											m.ExcVals[0] = uint64(v123)
											m.ExcPending = 1
										}
										return float64(0)
									}
								} else {
									v144 = float64(0)
									v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
									if v149 == int32(1) {
										v152 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
										F_my_free(m, v154)
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											m.ExcPending = 0
											m.G0 = v15
											F__ZSt9terminatev(m)
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return float64(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v15 + int32(144)
											return v144
										}
									} else {
										m.G0 = v15 + int32(144)
										return v144
									}
								}
							} else {
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
								v55 = v53 - int32(43)
								switch v55 {
								case 0, 2:
									v56 = int32(1)
									switch v55 {
									case 0, 2:
										v70 = v40 - v56
										v71 = base.B2i32(v53 == int32(45))
										v72 = v41 + v56
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 124, 4))) = v70
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 120, 4))) = v72
										v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 120, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v76
										F__ZNK6Parser26Currency_with_postfix_sign13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v15+int32(128), l1+int32(148), v15+int32(8), v39)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											v122 = int32(m.ExcTag)
											v123 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v15
											v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
											if v126 == int32(1) {
												v129 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v129)
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
												F_my_free(m, v131)
												mBase = m.M
												v133 = m.ExcPending
												if v133 != 0 {
													m.ExcPending = 0
													m.G0 = v15
													F__ZSt9terminatev(m)
													mBase = m.M
													v141 = m.ExcPending
													if v141 != 0 {
														return float64(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v122)
														m.ExcVals[0] = uint64(v123)
														m.ExcPending = 1
													}
													return float64(0)
												}
											} else {
												{
													m.ExcTag = uint32(v122)
													m.ExcVals[0] = uint64(v123)
													m.ExcPending = 1
												}
												return float64(0)
											}
										} else {
											v86 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 8)))
											v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 1))))
											v88 = int32(1)
											if v71&(v87^v88) == v88 {
												v93 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v93)
												v144 = base.F64_neg(v86)
												v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
												if v149 == int32(1) {
													v152 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
													F_my_free(m, v154)
													mBase = m.M
													v156 = m.ExcPending
													if v156 != 0 {
														m.ExcPending = 0
														m.G0 = v15
														F__ZSt9terminatev(m)
														mBase = m.M
														v162 = m.ExcPending
														if v162 != 0 {
															return float64(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v15 + int32(144)
														return v144
													}
												} else {
													m.G0 = v15 + int32(144)
													return v144
												}
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v87)
												if v87&int32(1) == int32(0) {
													v144 = v86
													v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
													if v149 == int32(1) {
														v152 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
														F_my_free(m, v154)
														mBase = m.M
														v156 = m.ExcPending
														if v156 != 0 {
															m.ExcPending = 0
															m.G0 = v15
															F__ZSt9terminatev(m)
															mBase = m.M
															v162 = m.ExcPending
															if v162 != 0 {
																return float64(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															m.G0 = v15 + int32(144)
															return v144
														}
													} else {
														m.G0 = v15 + int32(144)
														return v144
													}
												} else {
													v106 = m.G1
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(372))), 0, 4)))
													F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v109, l1+int32(316), v34)
													mBase = m.M
													v113 = m.ExcPending
													if v113 != 0 {
														v122 = int32(m.ExcTag)
														v123 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v15
														v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
														if v126 == int32(1) {
															v129 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v129)
															v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
															F_my_free(m, v131)
															mBase = m.M
															v133 = m.ExcPending
															if v133 != 0 {
																m.ExcPending = 0
																m.G0 = v15
																F__ZSt9terminatev(m)
																mBase = m.M
																v141 = m.ExcPending
																if v141 != 0 {
																	return float64(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v122)
																	m.ExcVals[0] = uint64(v123)
																	m.ExcPending = 1
																}
																return float64(0)
															}
														} else {
															{
																m.ExcTag = uint32(v122)
																m.ExcVals[0] = uint64(v123)
																m.ExcPending = 1
															}
															return float64(0)
														}
													} else {
														v144 = float64(0)
														v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
														if v149 == int32(1) {
															v152 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
															v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
															F_my_free(m, v154)
															mBase = m.M
															v156 = m.ExcPending
															if v156 != 0 {
																m.ExcPending = 0
																m.G0 = v15
																F__ZSt9terminatev(m)
																mBase = m.M
																v162 = m.ExcPending
																if v162 != 0 {
																	return float64(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																m.G0 = v15 + int32(144)
																return v144
															}
														} else {
															m.G0 = v15 + int32(144)
															return v144
														}
													}
												}
											}
										}
									default:
										v66 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v66)
										v106 = m.G1
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(372))), 0, 4)))
										F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v109, l1+int32(316), v34)
										mBase = m.M
										v113 = m.ExcPending
										if v113 != 0 {
											v122 = int32(m.ExcTag)
											v123 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v15
											v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
											if v126 == int32(1) {
												v129 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v129)
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
												F_my_free(m, v131)
												mBase = m.M
												v133 = m.ExcPending
												if v133 != 0 {
													m.ExcPending = 0
													m.G0 = v15
													F__ZSt9terminatev(m)
													mBase = m.M
													v141 = m.ExcPending
													if v141 != 0 {
														return float64(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v122)
														m.ExcVals[0] = uint64(v123)
														m.ExcPending = 1
													}
													return float64(0)
												}
											} else {
												{
													m.ExcTag = uint32(v122)
													m.ExcVals[0] = uint64(v123)
													m.ExcPending = 1
												}
												return float64(0)
											}
										} else {
											v144 = float64(0)
											v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
											if v149 == int32(1) {
												v152 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
												F_my_free(m, v154)
												mBase = m.M
												v156 = m.ExcPending
												if v156 != 0 {
													m.ExcPending = 0
													m.G0 = v15
													F__ZSt9terminatev(m)
													mBase = m.M
													v162 = m.ExcPending
													if v162 != 0 {
														return float64(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v15 + int32(144)
													return v144
												}
											} else {
												m.G0 = v15 + int32(144)
												return v144
											}
										}
									}
								default:
									v66 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v66)
									v106 = m.G1
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(372))), 0, 4)))
									F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v109, l1+int32(316), v34)
									mBase = m.M
									v113 = m.ExcPending
									if v113 != 0 {
										v122 = int32(m.ExcTag)
										v123 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v15
										v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
										if v126 == int32(1) {
											v129 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v129)
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
											F_my_free(m, v131)
											mBase = m.M
											v133 = m.ExcPending
											if v133 != 0 {
												m.ExcPending = 0
												m.G0 = v15
												F__ZSt9terminatev(m)
												mBase = m.M
												v141 = m.ExcPending
												if v141 != 0 {
													return float64(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v122)
													m.ExcVals[0] = uint64(v123)
													m.ExcPending = 1
												}
												return float64(0)
											}
										} else {
											{
												m.ExcTag = uint32(v122)
												m.ExcVals[0] = uint64(v123)
												m.ExcPending = 1
											}
											return float64(0)
										}
									} else {
										v144 = float64(0)
										v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
										if v149 == int32(1) {
											v152 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
											F_my_free(m, v154)
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												m.ExcPending = 0
												m.G0 = v15
												F__ZSt9terminatev(m)
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return float64(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v15 + int32(144)
												return v144
											}
										} else {
											m.G0 = v15 + int32(144)
											return v144
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v68 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v68)
			v144 = v5
			v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
			if v149 == int32(1) {
				v152 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v152)
				v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
				F_my_free(m, v154)
				mBase = m.M
				v156 = m.ExcPending
				if v156 != 0 {
					m.ExcPending = 0
					m.G0 = v15
					F__ZSt9terminatev(m)
					mBase = m.M
					v162 = m.ExcPending
					if v162 != 0 {
						return float64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v15 + int32(144)
					return v144
				}
			} else {
				m.G0 = v15 + int32(144)
				return v144
			}
		}
	}
}
func F__ZNK19Item_func_to_number38Ha_double_without_format_using_val_str8val_realEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) float64 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 float64
	_ = v10
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v287 int32
	_ = v287
	var v288 int64
	_ = v288
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 float64
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 float64
	_ = v315
	var v333 float64
	_ = v333
	var v334 int32
	_ = v334
	var v342 float64
	_ = v342
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v384 int32
	_ = v384
	var v385 int64
	_ = v385
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v416 float64
	_ = v416
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v440 int32
	_ = v440
	v3 = int32(0)
	v10 = float64(0)
	v22 = l1 + int32(132)
	v23 = m.G0
	v25 = v23 - int32(144)
	m.G0 = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = v25 + int32(38)
	goto L3
L1:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 1))))
	if v427 == int32(1) {
		goto L66
	} else {
		goto L67
	}
L2:
	;
	v405 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v405)
	v416 = v10
	goto L1
L3:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 148, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32, int32) int32)(m, v39, v25+int32(16))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v384 = int32(m.ExcTag)
	v385 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 1))))
	if v388 == int32(1) {
		goto L57
	} else {
		goto L58
	}
L6:
	;
	if v44 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v48 = F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String(m, v44)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v48)
	if v48 != 0 {
		v416 = v10
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if v54 == int32(0) {
		v75 = v52
		v77 = v53
		v78 = v3
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 124, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 120, 4))) = v77
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 8))) = v81
	v84 = v25 + int32(128)
	v86 = m.G0
	v88 = v86 - int32(16)
	m.G0 = v88
	v90 = int32(1)
	v92 = l1 + int32(148)
	v98 = v25 + int32(8)
	v99 = F__ZNK6Parser12Postfix_sign3getEPbPN9Tokenizer2LSE(m, l1+int32(244), v88+int32(7), v98)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L5
	} else {
		goto L18
	}
L11:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v58&int32(223) != int32(83) {
		v75 = v52
		v77 = v53
		v78 = v3
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if v52 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v75 = int32(0)
	v77 = v53
	v78 = v3
	goto L10
L14:
	;
	goto L15
L15:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	switch v66 - int32(43) {
	case 0, 2:
		goto L16
	default:
		v75 = v52
		v77 = v53
		v78 = v3
		goto L10
	}
L16:
	;
	v69 = int32(1)
	v75 = v52 - v69
	v77 = v53 + v69
	v78 = base.B2i32(v66 == int32(45))
	goto L10
L17:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 8))) = v333
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v334)
	m.G0 = v88 + int32(16)
	v342 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 136, 8)))
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 1))))
	if (v343^int32(1))&v78 != 0 {
		goto L51
	} else {
		goto L52
	}
L18:
	;
	if v99 != 0 {
		v333 = v10
		v334 = v90
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	v103 = int64(base.Ui64(v101) >> (uint(int64(32)) % 64))
	v104 = base.I32_wrap_i64(v101)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4)))
	if v105 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	if v288 == int64(0) {
		v333 = v10
		v334 = v90
		goto L17
	} else {
		goto L41
	}
L21:
	;
	if v103 == int64(0) {
		v333 = v10
		v334 = v90
		goto L17
	} else {
		goto L39
	}
L22:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v105) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 24, 4)))
	if v243 != 0 {
		goto L21
	} else {
		goto L37
	}
L25:
	;
	if v207 != 0 {
		goto L21
	} else {
		goto L36
	}
L26:
	;
	v110 = v105 & int32(-4)
	v113 = v106
	v115 = v110
	v116, v116__h = 0x0, 0x0
	goto L29
L27:
	;
	v157 = int32(0)
	v165 = v3
	goto L28
L28:
	;
	v177 = v106 + v165
	v178 = v105 - v165
	v179 = v157
	goto L33
L29:
	;
	v139, v139__h = base.Simd_p_fx291(m, v113, v116, v116__h, 0x2424242424242424, 0x2424242424242424, 0x100000001, 0x100000001)
	v140 = int32(4)
	v143 = v115 - v140
	if v143 != 0 {
		v113 = v113 + v140
		v115 = v143
		v116, v116__h = v139, v139__h
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v146, v146__h = base.Simd_p_fx96(m, v139, v139__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v146, v146__h)
	v151 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v105 == v110 {
		v207 = v151
		goto L25
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	v157 = v151
	v165 = v110
	goto L28
L33:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	v198 = v179 + base.B2i32(v195 == int32(36))
	v199 = int32(1)
	v202 = v178 - v199
	if v202 != 0 {
		v177 = v177 + v199
		v178 = v202
		v179 = v198
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v207 = v198
	goto L25
L35:
	;
	goto L34
L36:
	;
	goto L24
L37:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 60, 4)))
	if v244 != 0 {
		goto L21
	} else {
		goto L38
	}
L38:
	;
	v287 = v104
	v288 = v103
	v297 = v104
	goto L20
L39:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
	if v267 != int32(36) {
		v333 = v10
		v334 = v90
		goto L17
	} else {
		goto L40
	}
L40:
	;
	v270 = int32(1)
	v287 = v104 + v270
	v288 = (v103 - int64(1)) & int64(4294967295)
	v297 = v270
	goto L20
L41:
	;
	v300 = base.I32_wrap_i64(v288)
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 104, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 72, 4)))
	v307 = m.T0[v306].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v51, v287, v300, v88+int32(12), v88+int32(8))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L5
	} else {
		goto L42
	}
L42:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	if v309 != 0 {
		v333 = v10
		v334 = v90
		goto L17
	} else {
		goto L43
	}
L43:
	;
	if v297 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4)))
	if base.Ui32(v310) < base.Ui32(v300+v287) {
		v333 = v10
		v334 = v90
		goto L17
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 7, 1))))
	if v314 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L46
L48:
	;
	v315 = base.F64_neg(v307)
	goto L50
L49:
	;
	v315 = v307
	goto L50
L50:
	;
	v333 = v315
	v334 = int32(0)
	goto L17
L51:
	;
	v347 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v347)
	v416 = base.F64_neg(v342)
	goto L1
L52:
	;
	goto L53
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v343)
	if v343&int32(1) == int32(0) {
		v416 = v342
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v355 = m.G1
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+int32(372))), 0, 4)))
	goto L55
L55:
	;
	F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v358, l1+int32(316), v44)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L5
	} else {
		goto L56
	}
L56:
	;
	v416 = float64(0)
	goto L1
L57:
	;
	v391 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 1))) = uint8(v391)
	goto L60
L58:
	;
	goto L59
L59:
	;
	{
		m.ExcTag = uint32(v384)
		m.ExcVals[0] = uint64(v385)
		m.ExcPending = 1
	}
	goto L64
L60:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	F_my_free(m, v393)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L59
L62:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L61
L64:
	;
	return float64(0)
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v430 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 1))) = uint8(v430)
	goto L69
L67:
	;
	goto L68
L68:
	;
	m.G0 = v25 + int32(144)
	return v416
L69:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	F_my_free(m, v432)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L68
L71:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L64
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK19Item_func_trig_cond17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18623760, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK19Item_func_xpath_sum12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(344))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16703960)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v73
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 2))) = uint16(v36)
			v79 = int32(150)
			base.MemoryCopy(m, v9+v79, l0+v79, int32(192))
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v85
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK19Item_variance_field12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(88))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v18
			v20 = int32(4)
			base.Simd_p_fx113(m, l0, v8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16260496)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v35 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v34
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 2))) = uint16(v35)
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 8))) = v40
			v42 = int32(60)
			base.Simd_p_fx114(m, l0, v8)
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 1))) = uint8(v46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16634580)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16632636)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v50
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4))) = v54
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v8
		} else {
		}
		return v8
	}
}
