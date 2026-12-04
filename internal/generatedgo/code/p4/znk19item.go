package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK19Item_func_inet_aton12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16904460)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v67
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK19Item_func_inet_ntoa17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18764628, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK19Item_func_now_local12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v67 int64
	_ = v67
	var v69 int64
	_ = v69
	var v71 int32
	_ = v71
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v75 int32
	_ = v75
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v81 int32
	_ = v81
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16660716)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 8))) = v67
			v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 8))) = v69
			v71 = int32(144)
			v75 = int32(160)
			base.Simd_p_fx296(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16662636)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v81
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK19Item_func_to_base6417func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18556628, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK19Item_func_to_number18Ha_double_fraction8val_realEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int64
	_ = v59
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 float64
	_ = v117
	var v121 float64
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(144)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v13 + int32(54)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 148, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32) int32)(m, v27, v13+int32(32))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		v88 = int32(m.ExcTag)
		v89 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v13
		v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
		if v92 == int32(1) {
			v95 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v95)
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
			F_my_free(m, v97)
			mBase = m.M
			v99 = m.ExcPending
			if v99 != 0 {
				m.ExcPending = 0
				m.G0 = v13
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
				{
					m.ExcTag = uint32(v88)
					m.ExcVals[0] = uint64(v89)
					m.ExcPending = 1
				}
				return float64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v88)
				m.ExcVals[0] = uint64(v89)
				m.ExcPending = 1
			}
			return float64(0)
		}
	} else {
		if v32 == int32(0) {
			v109 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v109)
			v121 = float64(0)
			v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
			if v122 == int32(1) {
				v125 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v125)
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
				F_my_free(m, v127)
				mBase = m.M
				v129 = m.ExcPending
				if v129 != 0 {
					m.ExcPending = 0
					m.G0 = v13
					F__ZSt9terminatev(m)
					mBase = m.M
					v135 = m.ExcPending
					if v135 != 0 {
						return float64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v13 + int32(144)
					return v121
				}
			} else {
				m.G0 = v13 + int32(144)
				return v121
			}
		} else {
			v36 = F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String(m, v32)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				v88 = int32(m.ExcTag)
				v89 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v13
				v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
				if v92 == int32(1) {
					v95 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v95)
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
					F_my_free(m, v97)
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
						m.ExcPending = 0
						m.G0 = v13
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
						{
							m.ExcTag = uint32(v88)
							m.ExcVals[0] = uint64(v89)
							m.ExcPending = 1
						}
						return float64(0)
					}
				} else {
					{
						m.ExcTag = uint32(v88)
						m.ExcVals[0] = uint64(v89)
						m.ExcPending = 1
					}
					return float64(0)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v36)
				if v36 != 0 {
					v121 = float64(0)
					v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
					if v122 == int32(1) {
						v125 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v125)
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
						F_my_free(m, v127)
						mBase = m.M
						v129 = m.ExcPending
						if v129 != 0 {
							m.ExcPending = 0
							m.G0 = v13
							F__ZSt9terminatev(m)
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
								return float64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v13 + int32(144)
							return v121
						}
					} else {
						m.G0 = v13 + int32(144)
						return v121
					}
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
					if v40 != 0 {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
						if v42 == int32(46) {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
							v53 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 140, 4))) = v40 - v53
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 4))) = v41 + v53
							v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v59
							F__ZNK6Parser13Fraction_body13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v13+int32(16), l1+int32(200), v13+int32(8), v52)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								v88 = int32(m.ExcTag)
								v89 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
								if v92 == int32(1) {
									v95 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v95)
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
									F_my_free(m, v97)
									mBase = m.M
									v99 = m.ExcPending
									if v99 != 0 {
										m.ExcPending = 0
										m.G0 = v13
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
										{
											m.ExcTag = uint32(v88)
											m.ExcVals[0] = uint64(v89)
											m.ExcPending = 1
										}
										return float64(0)
									}
								} else {
									{
										m.ExcTag = uint32(v88)
										m.ExcVals[0] = uint64(v89)
										m.ExcPending = 1
									}
									return float64(0)
								}
							} else {
								v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v69)
								if v69 != int32(1) {
									v117 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
									v121 = v117
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
									if v122 == int32(1) {
										v125 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v125)
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
										F_my_free(m, v127)
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
											m.ExcPending = 0
											m.G0 = v13
											F__ZSt9terminatev(m)
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
												return float64(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v13 + int32(144)
											return v121
										}
									} else {
										m.G0 = v13 + int32(144)
										return v121
									}
								} else {
									v76 = m.G1
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(372))), 0, 4)))
									F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v79, l1+int32(316), v32)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										v88 = int32(m.ExcTag)
										v89 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v13
										v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
										if v92 == int32(1) {
											v95 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v95)
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
											F_my_free(m, v97)
											mBase = m.M
											v99 = m.ExcPending
											if v99 != 0 {
												m.ExcPending = 0
												m.G0 = v13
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
												{
													m.ExcTag = uint32(v88)
													m.ExcVals[0] = uint64(v89)
													m.ExcPending = 1
												}
												return float64(0)
											}
										} else {
											{
												m.ExcTag = uint32(v88)
												m.ExcVals[0] = uint64(v89)
												m.ExcPending = 1
											}
											return float64(0)
										}
									} else {
										v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 1))))
										if v113 != 0 {
											v121 = float64(0)
										} else {
											v117 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
											v121 = v117
										}
										v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
										if v122 == int32(1) {
											v125 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v125)
											v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
											F_my_free(m, v127)
											mBase = m.M
											v129 = m.ExcPending
											if v129 != 0 {
												m.ExcPending = 0
												m.G0 = v13
												F__ZSt9terminatev(m)
												mBase = m.M
												v135 = m.ExcPending
												if v135 != 0 {
													return float64(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v13 + int32(144)
												return v121
											}
										} else {
											m.G0 = v13 + int32(144)
											return v121
										}
									}
								}
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = int64(0)
							v48 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 1))) = uint8(v48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v48)
							v76 = m.G1
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(372))), 0, 4)))
							F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v79, l1+int32(316), v32)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								v88 = int32(m.ExcTag)
								v89 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
								if v92 == int32(1) {
									v95 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v95)
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
									F_my_free(m, v97)
									mBase = m.M
									v99 = m.ExcPending
									if v99 != 0 {
										m.ExcPending = 0
										m.G0 = v13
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
										{
											m.ExcTag = uint32(v88)
											m.ExcVals[0] = uint64(v89)
											m.ExcPending = 1
										}
										return float64(0)
									}
								} else {
									{
										m.ExcTag = uint32(v88)
										m.ExcVals[0] = uint64(v89)
										m.ExcPending = 1
									}
									return float64(0)
								}
							} else {
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 1))))
								if v113 != 0 {
									v121 = float64(0)
								} else {
									v117 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
									v121 = v117
								}
								v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
								if v122 == int32(1) {
									v125 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v125)
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
									F_my_free(m, v127)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										m.ExcPending = 0
										m.G0 = v13
										F__ZSt9terminatev(m)
										mBase = m.M
										v135 = m.ExcPending
										if v135 != 0 {
											return float64(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v13 + int32(144)
										return v121
									}
								} else {
									m.G0 = v13 + int32(144)
									return v121
								}
							}
						}
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = int64(0)
						v48 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 1))) = uint8(v48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v48)
						v76 = m.G1
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(372))), 0, 4)))
						F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v79, l1+int32(316), v32)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							v88 = int32(m.ExcTag)
							v89 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
							if v92 == int32(1) {
								v95 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v95)
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
								F_my_free(m, v97)
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									m.ExcPending = 0
									m.G0 = v13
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
									{
										m.ExcTag = uint32(v88)
										m.ExcVals[0] = uint64(v89)
										m.ExcPending = 1
									}
									return float64(0)
								}
							} else {
								{
									m.ExcTag = uint32(v88)
									m.ExcVals[0] = uint64(v89)
									m.ExcPending = 1
								}
								return float64(0)
							}
						} else {
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 1))))
							if v113 != 0 {
								v121 = float64(0)
							} else {
								v117 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
								v121 = v117
							}
							v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))))
							if v122 == int32(1) {
								v125 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v125)
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
								F_my_free(m, v127)
								mBase = m.M
								v129 = m.ExcPending
								if v129 != 0 {
									m.ExcPending = 0
									m.G0 = v13
									F__ZSt9terminatev(m)
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
										return float64(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v13 + int32(144)
									return v121
								}
							} else {
								m.G0 = v13 + int32(144)
								return v121
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK19Item_func_to_number29Ha_double_with_format_per_row8val_realEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 float64
	_ = v5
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v84 int64
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 float64
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v144 float64
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	v3 = int32(0)
	v5 = float64(0)
	v9 = m.G0
	v11 = v9 - int32(256)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 168, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v11 + int32(174)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 148, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, v25, v11+int32(152))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		v117 = int32(m.ExcTag)
		v118 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
		if v121 == int32(1) {
			v124 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v124)
			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
			F_my_free(m, v126)
			mBase = m.M
			v128 = m.ExcPending
			if v128 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v136 = m.ExcPending
				if v136 != 0 {
					return float64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v117)
					m.ExcVals[0] = uint64(v118)
					m.ExcPending = 1
				}
				return float64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v117)
				m.ExcVals[0] = uint64(v118)
				m.ExcPending = 1
			}
			return float64(0)
		}
	} else {
		if v30 == int32(0) {
			v140 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v140)
			v144 = v5
			v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
			if v148 == int32(1) {
				v151 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v151)
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
				F_my_free(m, v153)
				mBase = m.M
				v155 = m.ExcPending
				if v155 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v161 = m.ExcPending
					if v161 != 0 {
						return float64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v11 + int32(256)
					return v144
				}
			} else {
				m.G0 = v11 + int32(256)
				return v144
			}
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
			v37 = l1 + int32(316)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 148, 4)))
			v40 = m.T0[v39].(func(*base.Module, int32, int32) int32)(m, v35, v37)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				v117 = int32(m.ExcTag)
				v118 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
				if v121 == int32(1) {
					v124 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v124)
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
					F_my_free(m, v126)
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return float64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v117)
							m.ExcVals[0] = uint64(v118)
							m.ExcPending = 1
						}
						return float64(0)
					}
				} else {
					{
						m.ExcTag = uint32(v117)
						m.ExcVals[0] = uint64(v118)
						m.ExcPending = 1
					}
					return float64(0)
				}
			} else {
				if v40 == int32(0) {
					v140 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v140)
					v144 = v5
					v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
					if v148 == int32(1) {
						v151 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v151)
						v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
						F_my_free(m, v153)
						mBase = m.M
						v155 = m.ExcPending
						if v155 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v161 = m.ExcPending
							if v161 != 0 {
								return float64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v11 + int32(256)
							return v144
						}
					} else {
						m.G0 = v11 + int32(256)
						return v144
					}
				} else {
					v44 = F__ZN19Item_func_to_number33copy_or_convert_to_mb1_maybe_selfEP6StringRKS0_(m, v37, v40)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						v117 = int32(m.ExcTag)
						v118 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
						if v121 == int32(1) {
							v124 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v124)
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
							F_my_free(m, v126)
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return float64(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v117)
									m.ExcVals[0] = uint64(v118)
									m.ExcPending = 1
								}
								return float64(0)
							}
						} else {
							{
								m.ExcTag = uint32(v117)
								m.ExcVals[0] = uint64(v118)
								m.ExcPending = 1
							}
							return float64(0)
						}
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v44)
						if v44 != 0 {
							v144 = v5
							v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
							if v148 == int32(1) {
								v151 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v151)
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
								F_my_free(m, v153)
								mBase = m.M
								v155 = m.ExcPending
								if v155 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v161 = m.ExcPending
									if v161 != 0 {
										return float64(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v11 + int32(256)
									return v144
								}
							} else {
								m.G0 = v11 + int32(256)
								return v144
							}
						} else {
							v47 = m.G1
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(372))), 0, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 860, 4)))
							m.T0[v54].(func(*base.Module, int32, int32))(m, v11+int32(144), l1)
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								v117 = int32(m.ExcTag)
								v118 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
								if v121 == int32(1) {
									v124 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v124)
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
									F_my_free(m, v126)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v136 = m.ExcPending
										if v136 != 0 {
											return float64(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v117)
											m.ExcVals[0] = uint64(v118)
											m.ExcPending = 1
										}
										return float64(0)
									}
								} else {
									{
										m.ExcTag = uint32(v117)
										m.ExcVals[0] = uint64(v118)
										m.ExcPending = 1
									}
									return float64(0)
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v50
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 316, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v58
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 320, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v60
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 324, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v60 + v62
								v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 144, 8)))
								F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m, v11+int32(20), v11+int32(4))
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									v117 = int32(m.ExcTag)
									v118 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
									if v121 == int32(1) {
										v124 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v124)
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
										F_my_free(m, v126)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v136 = m.ExcPending
											if v136 != 0 {
												return float64(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v117)
												m.ExcVals[0] = uint64(v118)
												m.ExcPending = 1
											}
											return float64(0)
										}
									} else {
										{
											m.ExcTag = uint32(v117)
											m.ExcVals[0] = uint64(v118)
											m.ExcPending = 1
										}
										return float64(0)
									}
								} else {
									v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 272, 8))) = v72
									base.Simd_p_fx663(m, v11, l1)
									v78 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 1))) = uint8(v78)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = v65
									v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 296, 8))) = v81
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v60
									v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 304, 8))) = v84
									v89 = l1 + int32(272)
									v90 = F__ZN16Parser_templates4AND2I6ParserNS_3OPTIS1_NS_4OR4CIS1_NS_13OR_CONTAINER4IS1_NS1_6FormatENS1_12Format_flagsENS1_11Prefix_signENS1_26Currency_with_postfix_signENS1_9Format_TMEEENS3_IS1_NS_13OR_CONTAINER2IS1_S8_NS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS0_IS1_NSF_IS1_LSH_262EEENS_4OR3CIS1_NSB_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailESD_EESI_NS0_IS1_NS_4OR2CIS1_NSB_IS1_SM_NS1_12Decimal_tailENS1_4EEEEEEENS0_IS1_NSO_IS1_NSB_IS1_SP_NS1_7IntegerENS1_8FractionEEENS0_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESS_EENS1_15Integer_elementELSH_0ELm1EEENS2_IS1_NSO_IS1_NS_13OR_CONTAINER3IS1_ST_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENST_34pDVCLU_signature_Opt_Fraction_bodyENST_24pDV_Opt_Postfix_currencyEEEEEEES18_EENS2_IS1_NSF_IS1_LSH_265EEEEEEES1D_EENS2_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LSH_83ELSH_256ELSH_258EEEEEEEEES1K_EEEENS0_IS1_NS3_IS1_NS11_IS1_SC_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS0_IS1_NSF_IS1_LSH_263EEENS2_IS1_S1F_EEEENS0_IS1_NSV_IS1_NSW_IS1_NS1_12LS_containerES1P_EENS1G_IS1_NS_16TokenChoiceCond2IS1_LSH_66ELSH_36EEEEELSH_0ELm1EEENS2_IS1_NSO_IS1_NSW_IS1_SM_S1Q_EENS0_IS1_NS1_14Zeros_or_ninesES1T_EES18_EEEEEENS0_IS1_NS1G_IS1_NS1O_4CondEEENS2_IS1_NSO_IS1_NSB_IS1_NS1_20LFlagged_approximateES1P_S1Q_EENSO_IS1_S21_NS0_IS1_S22_NS2_IS1_NSO_IS1_SR_NS0_IS1_NSO_IS1_SU_NS0_IS1_S10_NS2_IS1_NS0_IS1_NS1_22Fraction_pDV_signatureENSV_IS1_NSW_IS1_SX_S13_EENS1_18Fractional_elementELSH_0ELm0EEEEEEEEENST_3pDVEEES1D_EES1D_EEEEEES2I_EENS0_IS1_NSF_IS1_LSH_66EEENS2_IS1_S2O_EEEEEEEEEENS_4AND3IS1_S2I_S1D_NS2_IS1_NS1G_IS1_NS14_4CondEEEEEEEEES1K_EENS1_31Postfix_specific_sign_signatureEEENS0_IS1_NSF_IS1_LSH_257EEENS2_IS1_NSK_IS1_NS11_IS1_NS1_14Format_FM_tailES7_NS1_15Unsigned_formatESD_EENS1G_IS1_NS1H_IS1_LSH_259ELSH_260ELSH_261EEEEENS0_IS1_NSF_IS1_LSH_83EEENS2_IS1_NSO_IS1_NSB_IS1_S36_SC_S9_EENSO_IS1_S1R_NS0_IS1_SJ_S1T_EES30_EES39_EEEEEES33_EEEEEENS2V_IS1_S3A_NS2_IS1_S34_EES3F_EES39_EEEENSF_IS1_LSH_2EEEEC2EPS1_(m, v11+int32(4), v89)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										v117 = int32(m.ExcTag)
										v118 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
										if v121 == int32(1) {
											v124 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v124)
											v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
											F_my_free(m, v126)
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v136 = m.ExcPending
												if v136 != 0 {
													return float64(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v117)
													m.ExcVals[0] = uint64(v118)
													m.ExcPending = 1
												}
												return float64(0)
											}
										} else {
											{
												m.ExcTag = uint32(v117)
												m.ExcVals[0] = uint64(v118)
												m.ExcPending = 1
											}
											return float64(0)
										}
									} else {
										v93 = l1 + int32(132)
										base.MemoryCopy(m, v93, v90, int32(140))
										v97 = F__ZNK6Parser4Goal5checkERKS_N21Sql_state_errno_level18enum_warning_levelE(m, v93, v89, int32(1))
										mBase = m.M
										v98 = m.ExcPending
										if v98 != 0 {
											v117 = int32(m.ExcTag)
											v118 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
											if v121 == int32(1) {
												v124 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v124)
												v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
												F_my_free(m, v126)
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														return float64(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v117)
														m.ExcVals[0] = uint64(v118)
														m.ExcPending = 1
													}
													return float64(0)
												}
											} else {
												{
													m.ExcTag = uint32(v117)
													m.ExcVals[0] = uint64(v118)
													m.ExcPending = 1
												}
												return float64(0)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v97)
											if v97 != 0 {
												v144 = v5
												v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
												if v148 == int32(1) {
													v151 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v151)
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
													F_my_free(m, v153)
													mBase = m.M
													v155 = m.ExcPending
													if v155 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v161 = m.ExcPending
														if v161 != 0 {
															return float64(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v11 + int32(256)
														return v144
													}
												} else {
													m.G0 = v11 + int32(256)
													return v144
												}
											} else {
												v101 = F__ZNK19Item_func_to_number22func_handler_by_formatEP3THDRKN6Parser4GoalERKS2_N21Sql_state_errno_level18enum_warning_levelE(m, v50, v93, v89, int32(1))
												mBase = m.M
												v102 = m.ExcPending
												if v102 != 0 {
													v117 = int32(m.ExcTag)
													v118 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v11
													v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
													if v121 == int32(1) {
														v124 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v124)
														v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
														F_my_free(m, v126)
														mBase = m.M
														v128 = m.ExcPending
														if v128 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v136 = m.ExcPending
															if v136 != 0 {
																return float64(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v117)
																m.ExcVals[0] = uint64(v118)
																m.ExcPending = 1
															}
															return float64(0)
														}
													} else {
														{
															m.ExcTag = uint32(v117)
															m.ExcVals[0] = uint64(v118)
															m.ExcPending = 1
														}
														return float64(0)
													}
												} else {
													v104 = base.B2i32(v101 == int32(0))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v104)
													if v101 == int32(0) {
														v144 = v5
														v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
														if v148 == int32(1) {
															v151 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v151)
															v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
															F_my_free(m, v153)
															mBase = m.M
															v155 = m.ExcPending
															if v155 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v161 = m.ExcPending
																if v161 != 0 {
																	return float64(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																m.G0 = v11 + int32(256)
																return v144
															}
														} else {
															m.G0 = v11 + int32(256)
															return v144
														}
													} else {
														v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4)))
														v110 = m.T0[v109].(func(*base.Module, int32, int32) float64)(m, v101, l1)
														mBase = m.M
														v111 = m.ExcPending
														if v111 != 0 {
															v117 = int32(m.ExcTag)
															v118 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v11
															v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
															if v121 == int32(1) {
																v124 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v124)
																v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
																F_my_free(m, v126)
																mBase = m.M
																v128 = m.ExcPending
																if v128 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v136 = m.ExcPending
																	if v136 != 0 {
																		return float64(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v117)
																		m.ExcVals[0] = uint64(v118)
																		m.ExcPending = 1
																	}
																	return float64(0)
																}
															} else {
																{
																	m.ExcTag = uint32(v117)
																	m.ExcVals[0] = uint64(v118)
																	m.ExcPending = 1
																}
																return float64(0)
															}
														} else {
															v144 = v110
															v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))))
															if v148 == int32(1) {
																v151 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 1))) = uint8(v151)
																v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4)))
																F_my_free(m, v153)
																mBase = m.M
																v155 = m.ExcPending
																if v155 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v161 = m.ExcPending
																	if v161 != 0 {
																		return float64(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	m.G0 = v11 + int32(256)
																	return v144
																}
															} else {
																m.G0 = v11 + int32(256)
																return v144
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK19Item_sum_dense_rank12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v52 int32
	_ = v52
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int64
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v89 int32
	_ = v89
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(192))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16279172)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v50
			v52 = int32(84)
			base.Simd_p_fx115(m, l0, v8)
			v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 8))) = v56
			v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 1))) = uint8(v58)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16613068)
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 8))) = v62
			v64 = int32(124)
			base.Simd_p_fx126(m, l0, v8)
			v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 137, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 137, 8))) = v68
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = v70
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = v72
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if v70 != 0 {
				v77 = v74
			} else {
				v77 = v8 + int32(148)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v77
			v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 160, 8))) = v79
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4))) = v81
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(17018304)
			v85 = int32(176)
			base.Simd_p_fx691(m, l0, v8)
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v8
		} else {
		}
		return v8
	}
}
func F__ZNK19Item_sum_last_value12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v52 int32
	_ = v52
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int64
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(184))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16279172)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v50
			v52 = int32(84)
			base.Simd_p_fx115(m, l0, v8)
			v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 8))) = v56
			v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 1))) = uint8(v58)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16613068)
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 8))) = v62
			v64 = int32(124)
			base.Simd_p_fx126(m, l0, v8)
			v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 137, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 137, 8))) = v68
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = v70
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = v72
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if v70 != 0 {
				v77 = v74
			} else {
				v77 = v8 + int32(148)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v77
			v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 160, 8))) = v79
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4))) = v81
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(17019280)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 4))) = v83
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(17590632)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 176, 4))) = v87
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v91
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v8
		} else {
		}
		return v8
	}
}
