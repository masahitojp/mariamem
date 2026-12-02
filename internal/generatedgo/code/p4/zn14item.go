package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int64
	_ = v9
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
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
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	v5 = int32(0)
	v9 = int64(0)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v17 = v11 | (v12 | v13) ^ int64(-1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v18 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 152, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 440, 8)))
	if (v65|v61)&v17 == int64(0) {
		goto L14
	} else {
		goto L15
	}
L2:
	;
	v61 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v25 = v5
	v26 = v5
	v29 = v9
	goto L5
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v25)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 396, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v61 = v46
	goto L1
L7:
	;
	return int32(0)
L8:
	;
	if l2 != v36 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 236, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int64)(m, v36)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v46 = v29
	goto L11
L11:
	;
	v50 = v26 + int32(1)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v50) < base.Ui32(v51) {
		v25 = v25 + int32(4)
		v26 = v50
		v29 = v46
		goto L5
	} else {
		goto L13
	}
L12:
	;
	v46 = v43 | v29
	goto L11
L13:
	;
	goto L6
L14:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 880, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, v63, l3)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L7
	} else {
		goto L17
	}
L15:
	;
	v74 = v5
	goto L16
L16:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 156, 4)))
	if v75 == int32(0) {
		v133 = v74
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v74 = v72
	goto L16
L18:
	;
	return v133
L19:
	;
	v79 = v75 + int32(132)
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 144, 1))))
	if v80 == int32(1) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v84 = v83
	goto L22
L21:
	;
	v84 = v79
	goto L22
L22:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v86 == int32(0) {
		v133 = v74
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v93 = v86
	v94 = v85
	v96 = v74
	goto L24
L24:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 396, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32) int32)(m, v93)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L7
	} else {
		goto L27
	}
L25:
	;
	v133 = v123
	goto L18
L26:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	if v125 != 0 {
		v93 = v125
		v94 = v124
		v96 = v123
		goto L24
	} else {
		goto L36
	}
L27:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 152, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 144, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v63, v103)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L7
	} else {
		goto L28
	}
L28:
	;
	if v106 != 0 {
		v123 = v96
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 440, 8)))
	if (v109|v61)&v17 != int64(0) {
		v123 = v96
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 880, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, v103, l3)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L7
	} else {
		goto L31
	}
L31:
	;
	if v96 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v123 = v116
	goto L26
L33:
	;
	goto L34
L34:
	;
	v120 = F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v96, v116)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L7
	} else {
		goto L35
	}
L35:
	;
	v123 = v120
	goto L26
L36:
	;
	goto L25
}
func F__ZN14Item_cache_int7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v2 != 0 {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			return int64(0)
		} else {
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
			return v14
		}
	} else {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 876, 4)))
		v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int64(0)
		} else {
			if v5 != 0 {
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v11 != 0 {
					return int64(0)
				} else {
					v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
					return v14
				}
			} else {
				return int64(0)
			}
		}
	}
}
func F__ZN14Item_cache_row13element_indexEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+l1<<(uint(int32(2))%32))), 0, 4)))
	return v7
}
func F__ZN14Item_cache_row5storeEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = l1
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v7 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v35 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v35)
	return
L4:
	;
	v10 = v3
	v11 = v3
	goto L7
L5:
	;
	goto L6
L6:
	;
	return
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v10)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 688, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32) int32)(m, l1, v11)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	return
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 868, 4)))
	m.T0[v21].(func(*base.Module, int32, int32))(m, v15, v18)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v27 = v11 + int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v27) < base.Ui32(v28) {
		v10 = v10 + int32(4)
		v11 = v27
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L8
}
func F__ZN14Item_cache_row8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	v2 = m.G0
	v4 = v2 - int32(16)
	m.G0 = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(1)
	F_my_error(m, int32(1241), int32(0), v4)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return float64(0)
	} else {
		m.G0 = v4 + int32(16)
		return float64(0)
	}
}
func F__ZN14Item_cache_strD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16311296)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN14Item_func_like10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v376 int32
	_ = v376
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v409 int32
	_ = v409
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v456, v456__h uint64
	_, _ = v456, v456__h
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v497 int32
	_ = v497
	var v514 int32
	_ = v514
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v654 int32
	_ = v654
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760, v760__h uint64
	_, _ = v760, v760__h
	var v763 int32
	_ = v763
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v855 int32
	_ = v855
	var v860 int32
	_ = v860
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v889 int32
	_ = v889
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v937 int32
	_ = v937
	var v942 int32
	_ = v942
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	v17 = int32(1)
	v18 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v1011
L2:
	;
	return int32(0)
L3:
	;
	if v18 != 0 {
		v1011 = v17
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = l0 + int32(152)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 1))))
	if v25&int32(4) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32, int32) int32)(m, v24, l1, v23)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 696, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, v24, int32(1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	if v32 != 0 {
		v1011 = v17
		goto L1
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	if v37 != 0 {
		v1011 = v17
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v45 = l0 + int32(220)
	v46 = F__Z15fix_escape_itemP3THDP4ItemP6StringbPK15charset_info_stPi(m, l1, v39, l0+int32(172), v42, v43, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	if v46 != 0 {
		v1011 = v17
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v48 = int32(0)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 284, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v49)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	if v52 == int32(0) {
		v1011 = v48
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 284, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v57)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L2
	} else {
		goto L16
	}
L16:
	;
	if v60 == int32(0) {
		v1011 = v48
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 800, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v57)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	if v66 != 0 {
		v1011 = v48
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 1))))
	if v69&int32(64) != 0 {
		v1011 = v48
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 148, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32, int32) int32)(m, v73, l0+int32(196))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	if v78 == int32(0) {
		v1011 = v48
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4)))
	if base.Ui32(v82) < base.Ui32(int32(3)) {
		v1011 = v48
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	if base.Ui32(v82) < base.Ui32(int32(6)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
	if v156 == int32(1) {
		goto L37
	} else {
		goto L38
	}
L25:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18549392, 0, 1))))
	if v88 != v90 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v85-int32(1))), 0, 1))))
	if v95 != v88 {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18549393, 0, 1))))
	v106 = v85 + int32(1)
	v107 = v82 - int32(2)
	goto L28
L28:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	if v119 == v88 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v107 != 0 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	goto L29
L31:
	;
	if v119 == v102 {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v122 = int32(1)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v126 != base.I32_extend8_s(v119) {
		v106 = v106 + v122
		v107 = v107 - v122
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L30
L34:
	;
	v138 = int32(0)
	goto L36
L35:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 88, 4)))
	v138 = base.B2i32(base.Ui32(v135) < base.Ui32(int32(2)))
	goto L36
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v138)
	goto L24
L37:
	;
	v160 = v82 - int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v165 = F_strmake_root(m, v162, v85+int32(1), v160)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L2
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v999 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v1001 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18549392, 0, 1))))
	v1004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18549393, 0, 1))))
	v1006 = base.B2i32(v999 == v1001) | base.B2i32(v999 == v1004)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 157, 1))) = uint8(v1006)
	v1011 = int32(0)
	goto L1
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v165
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v174 = F_alloc_root(m, v168, v169<<(uint(int32(3))%32)+int32(1032))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L2
	} else {
		goto L41
	}
L41:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v177 = int32(2)
	v178 = v176 << (uint(v177) % 32)
	v180 = int32(4)
	v181 = v174 + v178 + v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v178 + v181 + v180
	v187 = int32(0)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v192 = v190 - int32(1)
	v195 = v174 + v192<<(uint(v177)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v190
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 52, 4)))
	if v197 == v187 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if int32(0) < v431 {
		goto L91
	} else {
		goto L92
	}
L43:
	;
	if v190 < int32(2) {
		goto L42
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	if v190 < int32(2) {
		goto L42
	} else {
		goto L68
	}
L46:
	;
	v207 = v192
	v211 = v190 - int32(2)
	v212 = v187
	v215 = int32(1)
	goto L47
L47:
	;
	v222 = v211 << (uint(int32(2)) % 32)
	if v207 < v211 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L42
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v222)), 0, 4))) = v285
	v299 = int32(1)
	if int32(0) < v211 {
		v207 = v283
		v211 = v211 - v299
		v212 = v288
		v215 = v215 + v299
		goto L47
	} else {
		goto L67
	}
L50:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v222-v212<<(uint(int32(2))%32))), 0, 4)))
	if v228 < v211-v207 {
		v283 = v207
		v285 = v228
		v288 = v212
		goto L49
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	if v211 < v207 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L52
L54:
	;
	v283 = v266
	v285 = v211 - v266
	v288 = v211
	goto L49
L55:
	;
	v233 = v211
	goto L57
L56:
	;
	v233 = v207
	goto L57
L57:
	;
	if v233 < int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v266 = v233
	goto L54
L59:
	;
	goto L60
L60:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v242 = v233
	goto L61
L61:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v242)), 0, 1))))
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+(v236+v215))), 0, 1))))
	if v255 != v257 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v266 = int32(-1)
	goto L54
L63:
	;
	v266 = v242
	goto L54
L64:
	;
	goto L65
L65:
	;
	if int32(0) < v242 {
		v242 = v242 - int32(1)
		goto L61
	} else {
		goto L66
	}
L66:
	;
	goto L62
L67:
	;
	goto L48
L68:
	;
	v312 = v192
	v313 = v190 - int32(2)
	v317 = v187
	v325 = int32(1)
	goto L69
L69:
	;
	v327 = v313 << (uint(int32(2)) % 32)
	if v312 < v313 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L42
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v327)), 0, 4))) = v395
	v409 = int32(1)
	if int32(0) < v313 {
		v312 = v393
		v313 = v313 - v409
		v317 = v398
		v325 = v325 + v409
		goto L69
	} else {
		goto L89
	}
L72:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v327-v317<<(uint(int32(2))%32))), 0, 4)))
	if v333 < v313-v312 {
		v393 = v312
		v395 = v333
		v398 = v317
		goto L71
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	if v313 < v312 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L74
L76:
	;
	v393 = v376
	v395 = v313 - v376
	v398 = v313
	goto L71
L77:
	;
	v338 = v313
	goto L79
L78:
	;
	v338 = v312
	goto L79
L79:
	;
	if v338 < int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v376 = v338
	goto L76
L81:
	;
	goto L82
L82:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 52, 4)))
	v348 = v338
	goto L83
L83:
	;
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348+v341)), 0, 1))))
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v361)), 0, 1))))
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348+(v341+v325))), 0, 1))))
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v365)), 0, 1))))
	if v363 != v367 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v376 = int32(-1)
	goto L76
L85:
	;
	v376 = v348
	goto L76
L86:
	;
	goto L87
L87:
	;
	if int32(0) < v348 {
		v348 = v348 - int32(1)
		goto L83
	} else {
		goto L88
	}
L88:
	;
	goto L84
L89:
	;
	goto L70
L90:
	;
	v654 = v644 - v641
	if v639 < v654 {
		goto L131
	} else {
		goto L132
	}
L91:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v437 = v434 + v431<<(uint(int32(2))%32)
	v439 = v434 + int32(4)
	if base.Ui32(v439) < base.Ui32(v437) {
		goto L96
	} else {
		goto L97
	}
L92:
	;
	goto L93
L93:
	;
	v637 = v431 - int32(1)
	v639 = v187
	v641 = v637
	v644 = v637
	goto L90
L94:
	;
	v532 = int32(0)
	v535 = v431 - int32(1)
	v537 = v532
	v538 = v532
	v544 = v535
	goto L109
L95:
	;
	v497 = v481
	goto L106
L96:
	;
	v441 = v437
	goto L98
L97:
	;
	v441 = v439
	goto L98
L98:
	;
	v444 = v441 + (v434 ^ int32(-1))
	if base.Ui32(v444) < base.Ui32(int32(12)) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v481 = v434
	goto L95
L100:
	;
	goto L101
L101:
	;
	v447 = int32(2)
	v450 = int32(base.Ui32(v444)>>(uint(v447)%32)) + int32(1)
	v452 = v450 & int32(2147483644)
	v456, v456__h = base.Simd_p_i32x4_splat(v431)
	v459 = v452
	v460 = v434
	goto L102
L102:
	;
	base.Simd_p_v128_store(m, v460, int32(0), v456, v456__h)
	v478 = v459 - int32(4)
	if v478 != 0 {
		v459 = v478
		v460 = v460 + int32(16)
		goto L102
	} else {
		goto L104
	}
L103:
	;
	if v452 == v450 {
		goto L94
	} else {
		goto L105
	}
L104:
	;
	goto L103
L105:
	;
	v481 = v434 + v452<<(uint(v447)%32)
	goto L95
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4))) = v431
	v514 = v497 + int32(4)
	if base.Ui32(v514) < base.Ui32(v437) {
		v497 = v514
		goto L106
	} else {
		goto L108
	}
L107:
	;
	goto L94
L108:
	;
	goto L107
L109:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v544<<(uint(int32(2))%32))), 0, 4)))
	if v555 != v544+int32(1) {
		v615 = v537
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v639 = v615
	v641 = int32(-1)
	v644 = v535
	goto L90
L111:
	;
	v631 = int32(1)
	v634 = v538 + v631
	if v634 != v431 {
		v537 = v615
		v538 = v634
		v544 = v544 - v631
		goto L109
	} else {
		goto L130
	}
L112:
	;
	v559 = v535 - v544
	if v559 <= v537 {
		v615 = v537
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v561 = int32(1)
	v562 = v537 + v561
	if (v538-v537)&v561 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v569 = v566 + v537<<(uint(int32(2))%32)
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v570 == v571 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	v575 = v537
	goto L116
L116:
	;
	if v538 == v562 {
		v615 = v538
		goto L111
	} else {
		goto L120
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4))) = v559
	goto L119
L118:
	;
	goto L119
L119:
	;
	v575 = v562
	goto L116
L120:
	;
	v580 = v575 << (uint(int32(2)) % 32)
	v582 = v575
	goto L121
L121:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v596 = v595 + v580
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v597 == v598 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v615 = v538
	goto L111
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4))) = v559
	goto L125
L124:
	;
	goto L125
L125:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v604 = v601 + v580 + int32(4)
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v605 == v606 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4))) = v559
	goto L128
L127:
	;
	goto L128
L128:
	;
	v612 = v582 + int32(2)
	if v538 != v612 {
		v580 = v580 + int32(8)
		v582 = v612
		goto L121
	} else {
		goto L129
	}
L129:
	;
	goto L122
L130:
	;
	goto L110
L131:
	;
	v659 = v639
	v661 = v639 << (uint(int32(2)) % 32)
	goto L134
L132:
	;
	goto L133
L133:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if int32(2) <= v701 {
		goto L140
	} else {
		goto L141
	}
L134:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v675 = v674 + v661
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 0, 4)))
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v676 == v677 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	goto L133
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 0, 4))) = v654
	goto L138
L137:
	;
	goto L138
L138:
	;
	v683 = v659 + int32(1)
	if v683 < v654 {
		v659 = v683
		v661 = v661 + int32(4)
		goto L134
	} else {
		goto L139
	}
L139:
	;
	goto L135
L140:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v710 = int32(-1)
	v715 = v644
	v718 = v174
	goto L143
L141:
	;
	goto L142
L142:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v760, v760__h = base.Simd_p_i32x4_splat(v759)
	v763 = int32(0)
	goto L146
L143:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	v726 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704+v644<<(uint(int32(2))%32)-v725<<(uint(v726)%32))), 0, 4))) = v715
	v730 = int32(1)
	v735 = v710 + v730
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v735 < v736-v726 {
		v710 = v735
		v715 = v715 - v730
		v718 = v718 + int32(4)
		goto L143
	} else {
		goto L145
	}
L144:
	;
	goto L142
L145:
	;
	goto L144
L146:
	;
	v777 = v763 + v758
	v778 = int32(0)
	base.Simd_p_v128_store(m, v777, v778, v760, v760__h)
	base.Simd_p_v128_store(m, v777+int32(48), v778, v760, v760__h)
	base.Simd_p_v128_store(m, v777+int32(32), v778, v760, v760__h)
	base.Simd_p_v128_store(m, v777+int32(16), v778, v760, v760__h)
	v793 = v763 - int32(-64)
	if v793 != int32(1024) {
		v763 = v793
		goto L146
	} else {
		goto L148
	}
L147:
	;
	v797 = v759 - int32(1)
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 52, 4)))
	if v798 != 0 {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	goto L147
L149:
	;
	goto L39
L150:
	;
	if v759 < int32(2) {
		goto L149
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	if v759 < int32(2) {
		goto L149
	} else {
		goto L161
	}
L153:
	;
	v801 = int32(0)
	if v759 != int32(2) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v811 = v801
	v812 = v759 - int32(2)
	goto L157
L155:
	;
	v860 = v801
	goto L156
L156:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 52, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v879 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877+v860)), 0, 1))))
	v881 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876+v879)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875+v881<<(uint(int32(2))%32))), 0, 4))) = v797 - v860
	goto L149
L157:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 52, 4)))
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+v811)), 0, 1))))
	v832 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827+v830)), 0, 1))))
	v833 = int32(2)
	v836 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826+v832<<(uint(v833)%32))), 0, 4))) = v812 + v836
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 52, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v845 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841+v811+v836)), 0, 1))))
	v847 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+v845)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+v847<<(uint(v833)%32))), 0, 4))) = v812
	v855 = v811 + v833
	if v797&int32(-2) != v855 {
		v811 = v855
		v812 = v812 - v833
		goto L157
	} else {
		goto L159
	}
L158:
	;
	if v797&int32(1) == int32(0) {
		goto L149
	} else {
		goto L160
	}
L159:
	;
	goto L158
L160:
	;
	v860 = v855
	goto L156
L161:
	;
	v889 = int32(0)
	if v759 != int32(2) {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v899 = v889
	v900 = v759 - int32(2)
	goto L165
L163:
	;
	v942 = v889
	goto L164
L164:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v960 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958+v942)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957+v960<<(uint(int32(2))%32))), 0, 4))) = v797 - v942
	goto L149
L165:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v917 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915+v899)), 0, 1))))
	v918 = int32(2)
	v921 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914+v917<<(uint(v918)%32))), 0, 4))) = v900 + v921
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925+v899+v921)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924+v929<<(uint(v918)%32))), 0, 4))) = v900
	v937 = v899 + v918
	if v797&int32(-2) != v937 {
		v899 = v937
		v900 = v900 - v918
		goto L165
	} else {
		goto L167
	}
L166:
	;
	if v797&int32(1) == int32(0) {
		goto L149
	} else {
		goto L168
	}
L167:
	;
	goto L166
L168:
	;
	v942 = v937
	goto L164
}
func F__ZN14Item_func_likeC2EP3THDP4ItemS3_S3_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v63 int64
	_ = v63
	var v68 int64
	_ = v68
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	v6 = l5
	v7 = int64(0)
	v8, v8__h = 0x0, 0x0
	v9 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = int32(2)
	v12 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v12
	v14 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v14)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v9 + int32(88)
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 2))))
	v29 = v27 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 2))) = uint16(v29)
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16361128)
	v39 = v32 | v31
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 70, 2))) = uint16(v39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 1))) = uint8(v12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = int32(16761508)
	base.Simd_p_v128_store(m, v9, int32(136), v8, v8__h)
	v48 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = v48
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 8))) = int64(1095216660481)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4))) = v48
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 157, 1))) = uint8(v12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = l4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 2))) = uint16(v12)
	base.Simd_p_v128_store(m, v9, int32(176), v8, v8__h)
	v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16760604)
	v68 = v63 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v68)>>(uint(int64(32))%64))) != 0 {
		v73 = int32(-1)
	} else {
		v73 = base.I32_wrap_i64(v68)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 196, 4))) = int32(18519724)
	v77 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 216, 2))) = uint16(v77)
	base.Simd_p_v128_store(m, v9, int32(200), v8, v8__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 224, 1))) = uint8(v77)
	return v9
}
func F__ZN14Item_func_rand10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v14 int32
	_ = v14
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
	var v41 int64
	_ = v41
	var v50 int32
	_ = v50
	v5 = int32(1)
	v6 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v50 = v5
			return v50
		} else {
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v10 | int64(-9223372036854775807-1)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4058, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4058, 4))) = v15 & int32(-2049)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
			if v19 != 0 {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
				if v20 != 0 {
					v50 = int32(0)
					return v50
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
					if v24 == int32(5) {
						v27 = l1 + int32(12)
					} else {
						v27 = v23
					}
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
					v30 = F_alloc_root(m, v28, int32(24))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v30
						if v30 != 0 {
							v50 = int32(0)
						} else {
							v50 = v5
						}
						return v50
					}
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
				if v33&int32(1) == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v33 | int32(1)
					v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1776, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10212, 8))) = v41
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l1 + int32(1776)
				v50 = int32(0)
				return v50
			}
		}
	}
}
func F__ZN14Item_func_trim18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v89 int64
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
	var v97 int64
	_ = v97
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v16 = l0 + int32(12)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v18 == int32(1) {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 860, 4)))
		m.T0[v24].(func(*base.Module, int32, int32))(m, v13+int32(8), l0)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v33 = int32(1)
			v36 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v16, v13+int32(8), v17, v33, int32(11), v33)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				if v36 != 0 {
					v107 = int32(1)
					m.G0 = v13 + int32(16)
					return v107
				} else {
					v39 = int32(1)
					v45 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v16, v13+int32(8), v17, v39, v39, int32(0))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v45 != 0 {
							v107 = v39
							m.G0 = v13 + int32(16)
							return v107
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v47
							F__ZN6String9set_asciiEPKcm(m, l0+int32(152), int32(8929410), int32(1))
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v89 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 88, 4))))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 88, 4)))
								v95 = base.I32_div_u_s(v92, v94)
								v97 = v89 * base.I64_extend_i32_u(v95)
								if base.I32_wrap_i64(int64(base.Ui64(v97)>>(uint(int64(32))%64))) != 0 {
									v102 = int32(-1)
								} else {
									v102 = base.I32_wrap_i64(v97)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v102
								v107 = int32(0)
								m.G0 = v13 + int32(16)
								return v107
							}
						}
					}
				}
			}
		}
	} else {
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 860, 4)))
		m.T0[v58].(func(*base.Module, int32, int32))(m, v13+int32(8), l0)
		mBase = m.M
		v60 = m.ExcPending
		if v60 != 0 {
			return int32(0)
		} else {
			v64 = v17 + int32(4)
			v70 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v16, v13+int32(8), v64, int32(2), int32(15), int32(-1))
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				return int32(0)
			} else {
				if v70 != 0 {
					v107 = int32(1)
					m.G0 = v13 + int32(16)
					return v107
				} else {
					v79 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v16, v13+int32(8), v64, int32(2), int32(-1), int32(0))
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						if v79 != 0 {
							v107 = int32(1)
						} else {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v89 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 88, 4))))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 88, 4)))
							v95 = base.I32_div_u_s(v92, v94)
							v97 = v89 * base.I64_extend_i32_u(v95)
							if base.I32_wrap_i64(int64(base.Ui64(v97)>>(uint(int64(32))%64))) != 0 {
								v102 = int32(-1)
							} else {
								v102 = base.I32_wrap_i64(v97)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v102
							v107 = int32(0)
						}
						m.G0 = v13 + int32(16)
						return v107
					}
				}
			}
		}
	}
}
func F__ZN14Item_func_week31check_valid_arguments_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	return base.B2i32(v3 == int32(2))
}
func F__ZN14Item_subselect18recalc_used_tablesEP13st_select_lexb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v91 int64
	_ = v91
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = v17
	v25 = v16
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v12 + int32(48)
	return
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v27 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	if v105 != 0 {
		v21 = v105
		v25 = v104
		goto L4
	} else {
		goto L21
	}
L7:
	;
	v34 = v27
	v37 = int32(0)
	goto L10
L8:
	;
	goto L9
L9:
	;
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v91 | int64(4611686018427387904)
	goto L6
L10:
	;
	if l1 != v34 {
		v79 = v37
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v79 != 0 {
		goto L6
	} else {
		goto L20
	}
L12:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	goto L18
L13:
	;
	v39 = int32(1)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v40 == int32(0) {
		v79 = v39
		goto L12
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(16779680)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v49 = int64(4294967808)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v49
	v60 = m.T0[v52].(func(*base.Module, int32, int32, int32, int32) int32)(m, v48, v12+int32(8), v12+int32(24), int32(0))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return
L16:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v62 | v63
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v67 = int64(4294967796)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v67
	v73 = int32(0)
	v75 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32) int32)(m, v66, v12, v73, v73)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v79 = v39
	goto L12
L18:
	;
	if v81 != 0 {
		v34 = v81
		v37 = v79
		goto L10
	} else {
		goto L19
	}
L19:
	;
	goto L11
L20:
	;
	goto L9
L21:
	;
	goto L5
}
func F__ZN14Item_subselect25unknown_splocal_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v164 int32
	_ = v164
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 240, 4)))
	if v16 != 0 {
		v164 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(48)
	return v164
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4)))
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v164 = int32(1)
	goto L1
L4:
	;
	v18 = int64(4294967748)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = v18
	v22 = m.G0
	v24 = v22 - int32(16)
	m.G0 = v24
	v26 = int32(0)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v28 == v26 {
		v70 = v26
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v81 = v15
	goto L6
L6:
	;
	v90 = v81
	goto L20
L7:
	;
	m.G0 = v24 + int32(16)
	if v70 != 0 {
		goto L3
	} else {
		goto L18
	}
L8:
	;
	v37 = v28
	v38 = v27
	goto L9
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	if v41 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v70 = int32(1)
	goto L7
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v45 != 0 {
		v37 = v45
		v38 = v44
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v47 = int64(4294967748)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v47
	v54 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32) int32)(m, v41, v24, l1, int32(0))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v70 = int32(0)
	goto L7
L15:
	;
	return int32(0)
L16:
	;
	if v54 == int32(0) {
		v37 = v40
		goto L9
	} else {
		goto L17
	}
L17:
	;
	goto L10
L18:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	if v75 == int32(0) {
		v164 = v3
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v81 = v75
	goto L6
L20:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 104, 4)))
	if v96 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v164 = int32(0)
	goto L1
L22:
	;
	v97 = int64(4294967748)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = v97
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = v97
	v106 = m.T0[v100].(func(*base.Module, int32, int32, int32, int32) int32)(m, v96, v12+int32(24), l1, int32(0))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L15
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 108, 4)))
	if v109 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	if v106 != 0 {
		goto L3
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v110 = int64(4294967748)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v110
	v119 = m.T0[v113].(func(*base.Module, int32, int32, int32, int32) int32)(m, v109, v12+int32(16), l1, int32(0))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L15
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v124 = v90 + int32(360)
	goto L32
L30:
	;
	if v119 != 0 {
		goto L3
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
	if v134 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if v149 != 0 {
		v90 = v149
		goto L20
	} else {
		goto L39
	}
L34:
	;
	v135 = int64(4294967748)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = v135
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v135
	v144 = m.T0[v138].(func(*base.Module, int32, int32, int32, int32) int32)(m, v134, v12+int32(8), l1, int32(0))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L15
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	if v144 == int32(0) {
		v124 = v133
		goto L32
	} else {
		goto L38
	}
L38:
	;
	goto L3
L39:
	;
	goto L21
}
func F__ZN14Item_subselect32subselect_table_finder_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v7 = v4 + int32(12)
	goto L2
L1:
	;
	return base.B2i32(v10 != int32(0))
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v19
	goto L1
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v19 = F__ZN13st_select_lex10find_tableEP3THDPK25st_mysql_const_lex_stringS4_(m, v10, v13, v14+int32(20), v14+int32(28))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v19 == int32(0) {
		v7 = v10
		goto L2
	} else {
		goto L7
	}
L7:
	;
	goto L3
}
func F__ZN14Item_sum_count7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 24, 4)))
		m.T0[v5].(func(*base.Module, int32))(m, v3)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int64(0)
		} else {
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
			return v10
		}
	} else {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
		return v10
	}
}
