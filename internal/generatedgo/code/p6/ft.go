package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FT_SUPERDOC_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	return base.B2i32(base.Ui64(v7) < base.Ui64(v6)) - base.B2i32(base.Ui64(v6) < base.Ui64(v7))
}
func F_FT_WORD_cmp_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v4, v5, v6, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_ft_linearize(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 float64
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 float64
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 float64
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v12 = int32(24)
	v16 = F_alloc_root(m, l1, v11*v12+v12)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v16
			v26 = F_tree_walk(m, l0, int32(839), v9)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v29 = F_delete_tree(m, l0, int32(0))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
					v32 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v32
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					if v34 == v32 {
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
						v42 = v16 + int32(24)
						for {
							v49 = v42 - int32(16)
							v50 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = base.F64_mul(base.F64_div(v50, v41), base.F64_convert_i32_u(v39))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
							if v54 != 0 {
								v42 = v42 + int32(24)
								continue
							} else {
								break
							}
							break
						}
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
						if v57 == int32(0) {
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							v68 = v16 + int32(24)
							for {
								v75 = v68 - int32(16)
								v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8))) = base.F64_div(v76, base.F64_add(base.F64_mul(base.F64_convert_i32_u(v62), float64(0.0115)), float64(1)))
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
								if v79 != 0 {
									v68 = v68 + int32(24)
									continue
								} else {
									break
								}
								break
							}
						}
					}
					m.G0 = v9 + int32(16)
					return v16
				}
			}
		} else {
			v83 = F_delete_tree(m, l0, int32(0))
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 + int32(16)
				return v16
			}
		}
	}
}
func F_ft_nlq_close_search(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	F_my_free(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F_ft_parse_internal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = l1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	goto L2
L1:
	;
	m.G0 = v8 + int32(32)
	return v38
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 284, 4)))
	v23 = F_ft_simple_get_word(m, v19, v8+int32(28), l1+l2, v8, int32(1))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v38 = int32(1)
	goto L1
L4:
	;
	return int32(0)
L5:
	;
	if v23 == int32(0) {
		v38 = int32(0)
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v29, v30, int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if v33 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L3
}
func F_sort_ft_buf_flush(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
	v13 = v11 + int32(12)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
	if v16 != int32(255) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v29 = v28 + v13
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v30 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v28 = v16 + int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 1))))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 13, 1))))
	v28 = v21 | v22<<(uint(int32(8))%32) + int32(3)
	goto L1
L5:
	;
	return v122
L6:
	;
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 366, 2))))
	v32 = int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
	v35 = F_sort_insert_key_1(m, l0, v33, v13, int64(-1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v63 = F_flush_pending_blocks(m, l0)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L9
	} else {
		goto L22
	}
L9:
	;
	return int32(0)
L10:
	;
	if v35 != 0 {
		v122 = v32
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v44 = v31 + v28 + v11 + int32(12)
	goto L12
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if base.Ui32(v52) <= base.Ui32(v44) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v122 = v32
	goto L5
L14:
	;
	return int32(0)
L15:
	;
	goto L16
L16:
	;
	if v31 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	base.MemoryCopy(m, v29, v44, v31)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v59 = F_sort_insert_key_1(m, l0, v33, v13, int64(-1))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L9
	} else {
		goto L20
	}
L20:
	;
	if v59 == int32(0) {
		v44 = v44 + v31
		goto L12
	} else {
		goto L21
	}
L21:
	;
	goto L13
L22:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v67 = int32(0) - v66
	v73 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(base.Ui32((v67^base.I32_rotr(v67, int32(16)))&int32(-16711936))>>(uint(v73)%32)) ^ base.I32_rotr(v67, v73)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v83<<(uint(int32(3))%32))), 0, 8)))
	F__mi_dpointer(m, v79, v29+int32(4), v87)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L9
	} else {
		goto L23
	}
L23:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 2872, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4))) = v90 + v92*int32(-1052)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 420, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v97 + v98*int32(68)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v98<<(uint(int32(3))%32))), 0, 8))) = int64(-1)
	if v63 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	return int32(1)
L25:
	;
	goto L26
L26:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
	v113 = F_sort_insert_key_1(m, l0, v111, v13, int64(-1))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L9
	} else {
		goto L27
	}
L27:
	;
	v122 = v113
	goto L5
}
