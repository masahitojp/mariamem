package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Item_func_charset17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18557004, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK17Item_func_int_div17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18553192, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK17Item_func_not_all10precedenceEv(m *base.Module, l0 int32) int32 {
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
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v4 != 0 {
		v14 = int32(19)
		return v14
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 292, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v14 = v9
			return v14
		}
	}
}
func F__ZNK17Item_func_not_all12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v69 int64
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(144))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = int32(16228552)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16227652)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 8))) = v69
			v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 1))) = uint8(v71)
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v73
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK17Item_func_opt_neg2eqEPK4ItemRKNS0_9Eq_configE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	v4 = int32(0)
	if l0 == l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v65
L5:
	;
	return int32(0)
L6:
	;
	if v12 != int32(1) {
		v65 = v4
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if v18 != v19 {
		v65 = v4
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 872, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 872, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	if v23 != v27 {
		v65 = v4
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
	if v30 != v31 {
		v65 = v4
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v33 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(1)
L14:
	;
	goto L15
L15:
	;
	v42 = v4
	v43 = v4
	goto L16
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v42)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v42)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 88, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, v46, v49, l2)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L18
	}
L17:
	;
	v65 = v52
	goto L4
L18:
	;
	if v52 == int32(0) {
		v65 = v52
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v59 = v43 + int32(1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v59) < base.Ui32(v60) {
		v42 = v42 + int32(4)
		v43 = v59
		goto L16
	} else {
		goto L20
	}
L20:
	;
	goto L17
}
func F__ZNK17Item_func_replace12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(176))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16543596)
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
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v79
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = v81
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4))) = v83
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = v85
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 2))) = uint16(v36)
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v91
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK17Item_func_replace17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18553016, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK17Item_func_sqlerrm17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18556844, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK17Item_func_to_days12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16639192)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v67
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK17Item_func_uuid_v417func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18765764, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK17Item_handled_func11Handler_int7val_strEPS_P6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int64)(m, l0, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v12 != 0 {
			v17 = int32(0)
			return v17
		} else {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v15 = F__ZN6String7set_intExbPK15charset_info_st(m, l2, v7, v13, v14)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v17 = l2
				return v17
			}
		}
	}
}
func F__ZNK17Item_handled_func12Handler_time13val_str_asciiEPS_P6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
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
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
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
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1884, 1))))
	if v16&int32(4) != 0 {
		v19 = int32(64)
	} else {
		v19 = int32(32)
	}
	v22 = base.I64_extend_i32_u(v19) | int64(4328521732)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v22
	F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), v13, v6+int32(-4), l1, v8)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		return int32(0)
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
		if v34 == int32(2) {
			v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18522012)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if base.Ui32(v40) <= base.Ui32(int32(29)) {
				v46 = F__ZN13Binary_string10real_allocEm(m, l2+int32(4), int32(30))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					if v46 != 0 {
					} else {
						v49 = v6 + int32(-52)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v51 = int32(0)
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						if v53 != 0 {
							v58 = v51
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
							if v54 != 0 {
								v58 = v51
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
								v58 = v55 * int32(24)
							}
						}
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
						v60 = v59 + v58
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 1))))
						if v61 != 0 {
							v62 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v62)
							v66 = v50 + int32(1)
						} else {
							v66 = v50
						}
						if base.Ui32(int32(100)) <= base.Ui32(v60) {
							v71 = F_longlong10_to_str(m, base.I64_extend_i32_u(v60), v66, int32(10))
							mBase = m.M
							v78 = v71
						} else {
							v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60<<(uint(int32(1))%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))) = uint16(v74)
							v78 = v66 + int32(2)
						}
						v79 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v79)
						if v37 == int32(39) {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4)))
							if v85 != 0 {
								v86 = int32(6)
							} else {
								v86 = int32(0)
							}
							v87 = v86
						} else {
							v87 = v37
						}
						v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 1))))
						v89 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 3, 1))) = uint8(v89)
						v91 = int32(1)
						v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88<<(uint(v91)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1, 2))) = uint16(v93)
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 1))))
						v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95<<(uint(v91)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 2))) = uint16(v98)
						if v87 != 0 {
							v100 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 6, 1))) = uint8(v100)
							v102 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))))
							v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v87)<<(uint(int32(3))%32))), 18550368, 8)))
							v108 = base.I64_div_s(v102, v107)
							v112 = F_fmt_usec(m, base.I32_wrap_i64(v108), v78+int32(7), v87)
							mBase = m.M
							v115 = v112
						} else {
							v115 = v78 + int32(6)
						}
						v116 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v116)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v115 - v50
					}
					v120 = l2
					m.G0 = v8 - int32(-64)
					return v120
				}
			} else {
				v49 = v6 + int32(-52)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v51 = int32(0)
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
				if v53 != 0 {
					v58 = v51
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
					if v54 != 0 {
						v58 = v51
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
						v58 = v55 * int32(24)
					}
				}
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
				v60 = v59 + v58
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 1))))
				if v61 != 0 {
					v62 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v62)
					v66 = v50 + int32(1)
				} else {
					v66 = v50
				}
				if base.Ui32(int32(100)) <= base.Ui32(v60) {
					v71 = F_longlong10_to_str(m, base.I64_extend_i32_u(v60), v66, int32(10))
					mBase = m.M
					v78 = v71
				} else {
					v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60<<(uint(int32(1))%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))) = uint16(v74)
					v78 = v66 + int32(2)
				}
				v79 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v79)
				if v37 == int32(39) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4)))
					if v85 != 0 {
						v86 = int32(6)
					} else {
						v86 = int32(0)
					}
					v87 = v86
				} else {
					v87 = v37
				}
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 1))))
				v89 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 3, 1))) = uint8(v89)
				v91 = int32(1)
				v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88<<(uint(v91)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1, 2))) = uint16(v93)
				v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 1))))
				v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95<<(uint(v91)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 2))) = uint16(v98)
				if v87 != 0 {
					v100 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 6, 1))) = uint8(v100)
					v102 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))))
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v87)<<(uint(int32(3))%32))), 18550368, 8)))
					v108 = base.I64_div_s(v102, v107)
					v112 = F_fmt_usec(m, base.I32_wrap_i64(v108), v78+int32(7), v87)
					mBase = m.M
					v115 = v112
				} else {
					v115 = v78 + int32(6)
				}
				v116 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v116)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v115 - v50
				v120 = l2
				m.G0 = v8 - int32(-64)
				return v120
			}
		} else {
			v120 = int32(0)
			m.G0 = v8 - int32(-64)
			return v120
		}
	}
}
func F__ZNK17Item_handled_func12Handler_time8val_realEPS_(m *base.Module, l0 int32, l1 int32) float64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v54 float64
	_ = v54
	var v56 float64
	_ = v56
	var v58 float64
	_ = v58
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1884, 1))))
	if v16&int32(4) != 0 {
		v19 = int32(64)
	} else {
		v19 = int32(32)
	}
	v22 = base.I64_extend_i32_u(v19) | int64(4328521732)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v22
	F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), v13, v6+int32(-4), l1, v8)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		return float64(0)
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
		if v33 == int32(2) {
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
			v38 = v6 + int32(-52)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
			v54 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v49), float64(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(v39+(v40*int32(100)+v43*int32(10000)))))
			if v36 != 0 {
				v56 = base.F64_neg(v54)
			} else {
				v56 = v54
			}
			v58 = v56
		} else {
			v58 = float64(0)
		}
		m.G0 = v8 - int32(-64)
		return v58
	}
}
func F__ZNK17Item_handled_func16Handler_datetime13val_str_asciiEPS_P6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int64
	_ = v126
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1880, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1884, 1))))
	if v21&int32(4) != 0 {
		v24 = int32(64)
	} else {
		v24 = int32(32)
	}
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v8+int32(44), v15, l1, v16&int32(58720256)|v24)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
		if v30 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4))) = int32(1)
		} else {
		}
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v35
		base.Simd_p_fx128(m, v8)
		if v35 == int32(1) {
			v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18522012)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if base.Ui32(v51) <= base.Ui32(int32(29)) {
				v57 = F__ZN13Binary_string10real_allocEm(m, l2+int32(4), int32(30))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					if v57 != 0 {
					} else {
						v60 = v8 + int32(8)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 2))))
						v65 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))) = uint8(v65)
						v67 = int32(100)
						v68 = base.I32_div_u_s(v64, v67)
						v71 = int32(1)
						v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68&int32(255)<<(uint(v71)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v73)
						v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v64-v68*v67)&int32(65535)<<(uint(v71)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 2))) = uint16(v82)
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 7, 1))) = uint8(v65)
						v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(v71)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 5, 2))) = uint16(v89)
						v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 1))))
						v92 = int32(32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 10, 1))) = uint8(v92)
						v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91<<(uint(v71)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 2))) = uint16(v96)
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 1))))
						v99 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 13, 1))) = uint8(v99)
						v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(v71)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 11, 2))) = uint16(v103)
						if v48 == int32(39) {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
							if v109 != 0 {
								v110 = int32(6)
							} else {
								v110 = int32(0)
							}
							v111 = v110
						} else {
							v111 = v48
						}
						v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 1))))
						v113 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 1))) = uint8(v113)
						v115 = int32(1)
						v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112<<(uint(v115)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 14, 2))) = uint16(v117)
						v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 1))))
						v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(v115)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 17, 2))) = uint16(v122)
						if v111 != 0 {
							v124 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))) = uint8(v124)
							v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))))
							v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v111)<<(uint(int32(3))%32))), 18550368, 8)))
							v132 = base.I64_div_s(v126, v131)
							v136 = F_fmt_usec(m, base.I32_wrap_i64(v132), v61+int32(20), v111)
							mBase = m.M
							v139 = v136
						} else {
							v139 = v61 + int32(19)
						}
						v140 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v140)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v139 - v61
					}
					v144 = l2
					m.G0 = v8 + int32(80)
					return v144
				}
			} else {
				v60 = v8 + int32(8)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 2))))
				v65 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))) = uint8(v65)
				v67 = int32(100)
				v68 = base.I32_div_u_s(v64, v67)
				v71 = int32(1)
				v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68&int32(255)<<(uint(v71)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v73)
				v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v64-v68*v67)&int32(65535)<<(uint(v71)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 2))) = uint16(v82)
				v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 7, 1))) = uint8(v65)
				v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(v71)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 5, 2))) = uint16(v89)
				v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 1))))
				v92 = int32(32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 10, 1))) = uint8(v92)
				v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91<<(uint(v71)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 2))) = uint16(v96)
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 1))))
				v99 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 13, 1))) = uint8(v99)
				v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(v71)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 11, 2))) = uint16(v103)
				if v48 == int32(39) {
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
					if v109 != 0 {
						v110 = int32(6)
					} else {
						v110 = int32(0)
					}
					v111 = v110
				} else {
					v111 = v48
				}
				v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 1))))
				v113 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 1))) = uint8(v113)
				v115 = int32(1)
				v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112<<(uint(v115)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 14, 2))) = uint16(v117)
				v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 1))))
				v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(v115)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 17, 2))) = uint16(v122)
				if v111 != 0 {
					v124 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))) = uint8(v124)
					v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))))
					v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v111)<<(uint(int32(3))%32))), 18550368, 8)))
					v132 = base.I64_div_s(v126, v131)
					v136 = F_fmt_usec(m, base.I32_wrap_i64(v132), v61+int32(20), v111)
					mBase = m.M
					v139 = v136
				} else {
					v139 = v61 + int32(19)
				}
				v140 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v140)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v139 - v61
				v144 = l2
				m.G0 = v8 + int32(80)
				return v144
			}
		} else {
			v144 = int32(0)
			m.G0 = v8 + int32(80)
			return v144
		}
	}
}
func F__ZNK17Item_handled_func23Handler_temporal_string11val_decimalEPS_P10my_decimal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1880, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1884, 1))))
	if v20&int32(4) != 0 {
		v23 = int32(64)
	} else {
		v23 = int32(32)
	}
	v25 = F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t(m, v7+int32(12), v14, l1, v15&int32(58720256)|v23)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
		if v29 != int32(-2) {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v37 = int32(100)
			v43 = base.I64_extend_i32_u(v34 + (v35+v36*v37)*v37)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
			if int32(0) < v44 {
				v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))))
				v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))))
				v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))))
				v50 = int64(100)
				v59 = v47 + (v48+(v49+v43*v50)*v50)*v50
			} else {
				v59 = v43
			}
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
			v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = l2 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(9)
			v67 = F_longlong2decimal(m, v59, l2)
			mBase = m.M
			if v60 != 0 {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v73 = base.I32_div_s(v69-int32(1), int32(9))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v73<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v60 * int32(1000)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(6)
			} else {
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(base.B2i32(v61&int32(255) != int32(0)))
			v97 = l2
		} else {
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			v90 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v90
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v90)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
			v97 = v90
		}
		m.G0 = v7 + int32(48)
		return v97
	}
}
func F__ZNK17Item_handled_func23Handler_temporal_string30type_handler_for_create_selectEPKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 36, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32, int32) int32)(m, v5, l1)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
func F__ZNK17Item_handled_func7Handler10val_nativeEP3THDPS_P6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(0)
	return int32(1)
}
