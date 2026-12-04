package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__mi_calc_static_key_length(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 32, 4))) = l5
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))))
	v10 = l1 + v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = v10
	return v10
}
func F__mi_calc_var_key_length(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 32, 4))) = l5
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v9&int32(40) == int32(0) {
		v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))))
		v87 = v14
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 1))))
		if v16 == int32(0) {
			v72 = l5
			v73 = v15
		} else {
			v21 = l5
			v22 = v15
			for {
				v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(14))), 0, 2))))
				if v28&int32(16) == int32(0) {
					v38 = v21
					if v28&int32(41) != 0 {
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
						if v42 != int32(255) {
							v52 = v42
							v53 = int32(1)
						} else {
							v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
							v52 = v46 | v47<<(uint(int32(8))%32)
							v53 = int32(3)
						}
						v64 = v38 + v53 + v52
					} else {
						v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(16))), 0, 2))))
						v64 = v38 + v58
					}
				} else {
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
					v35 = v21 + int32(1)
					if v33 == int32(0) {
						v64 = v35
					} else {
						v38 = v35
						if v28&int32(41) != 0 {
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
							if v42 != int32(255) {
								v52 = v42
								v53 = int32(1)
							} else {
								v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
								v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
								v52 = v46 | v47<<(uint(int32(8))%32)
								v53 = int32(3)
							}
							v64 = v38 + v53 + v52
						} else {
							v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(16))), 0, 2))))
							v64 = v38 + v58
						}
					}
				}
				v66 = v22 + int32(24)
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(44))), 0, 1))))
				if v69 != 0 {
					v21 = v64
					v22 = v66
					continue
				} else {
					break
				}
				break
			}
			v72 = v64
			v73 = v66
		}
		v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 2))))
		v87 = v77 + (v72 - l5)
	}
	v88 = v87 + l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = v88
	return v88
}
func F__mi_cmp_static_unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 268, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v10, v12, l3, int32(4))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v23 = int32(-1)
			return v23
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
			v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
			v21 = F_mi_unique_comp(m, l1, l2, v19, v20)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = v21
				return v23
			}
		}
	}
}
func F__mi_find_writepos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	v7 = m.G0
	v9 = v7 - int32(80)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8)))
	if v12 == int64(-1) {
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v58
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 40, 8)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 224, 8)))
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 284, 4)))
		v67 = l1 + base.B2i32(base.Ui32(int32(65516)) < base.Ui32(l1))
		if base.Ui32(v67+int32(3)) < base.Ui32(v64) {
			v75 = v64
		} else {
			v75 = (v67 + int32(6)) & int32(-4)
		}
		if base.Ui64(v63-base.I64_extend_i32_u(v75)) < base.Ui64(v61) {
			v79 = m.G1
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(135)
			v107 = int32(-1)
		} else {
			v86 = int32(16777212)
			if base.Ui32(v86) <= base.Ui32(v75) {
				v89 = v86
			} else {
				v89 = v75
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v89
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 40, 8))) = v92 + base.I64_extend_i32_u(v89)
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 80, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 80, 8))) = v97 + int64(1)
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v101 | int32(256)
			v107 = int32(0)
		}
		m.G0 = v9 + int32(80)
		return v107
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))))
		if v15 != 0 {
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v58
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 40, 8)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 224, 8)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 284, 4)))
			v67 = l1 + base.B2i32(base.Ui32(int32(65516)) < base.Ui32(l1))
			if base.Ui32(v67+int32(3)) < base.Ui32(v64) {
				v75 = v64
			} else {
				v75 = (v67 + int32(6)) & int32(-4)
			}
			if base.Ui64(v63-base.I64_extend_i32_u(v75)) < base.Ui64(v61) {
				v79 = m.G1
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(135)
				v107 = int32(-1)
			} else {
				v86 = int32(16777212)
				if base.Ui32(v86) <= base.Ui32(v75) {
					v89 = v86
				} else {
					v89 = v75
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v89
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 40, 8))) = v92 + base.I64_extend_i32_u(v89)
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 80, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 80, 8))) = v97 + int64(1)
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v101 | int32(256)
				v107 = int32(0)
			}
			m.G0 = v9 + int32(80)
			return v107
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v12
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
			v19 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v19
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 8)))
			v27 = F__mi_get_block_info(m, v9+int32(8), v24, v26)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				if v27&int32(4) == int32(0) {
					v35 = m.G1
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(127)
					v107 = int32(-1)
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = v43
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8))) = v46 - int64(1)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 8)))
					v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 8))) = v51 - v52
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v55
					v107 = v19
				}
				m.G0 = v9 + int32(80)
				return v107
			}
		}
	}
}
func F__mi_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v44 int32
	_ = v44
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v62 int64
	_ = v62
	var v65 int64
	_ = v65
	var v68 int64
	_ = v68
	var v72 int64
	_ = v72
	var v75 int64
	_ = v75
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v94 int32
	_ = v94
	var v107 int32
	_ = v107
	var v111 int64
	_ = v111
	v6 = int64(base.Ui64(l2) >> (uint(int64(10)) % 64))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 300, 4)))
	switch v8 - int32(1) {
	case 0:
		v111 = v6
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v111)
		return
	case 1:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v6)
		v79 = int64(base.Ui64(l2) >> (uint(int64(18)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v79)
		return
	case 2:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v6)
		v72 = int64(base.Ui64(l2) >> (uint(int64(18)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v72)
		v75 = int64(base.Ui64(l2) >> (uint(int64(26)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v75)
		return
	case 3:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v6)
		v62 = int64(base.Ui64(l2) >> (uint(int64(18)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v62)
		v65 = int64(base.Ui64(l2) >> (uint(int64(26)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v65)
		v68 = int64(base.Ui64(l2) >> (uint(int64(34)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v68)
		return
	case 4:
		v44 = int32(1)
		v55 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(int64(34)) % 64))))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, v44, base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(26))%64))))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(base.I32_wrap_i64(l2))>>(uint(int32(18))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), base.I32_wrap_i64(v6))
		base.Simd_p_v128_store32_lane(m, l1, v44, v55, __sv1, __sv1__h)
		v58 = int64(base.Ui64(l2) >> (uint(int64(42)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v58)
		return
	case 5:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v6)
		v19 = int32(1)
		v32 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(int64(42)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v19, base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(34))%64))))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(26))%64))))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(base.I32_wrap_i64(l2))>>(uint(int32(18))%32)))
		base.Simd_p_v128_store32_lane(m, l1, v19, v32, __sv5, __sv5__h)
		v35 = int64(base.Ui64(l2) >> (uint(int64(50)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v35)
		return
	case 6:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v6)
		v85 = int64(base.Ui64(l2) >> (uint(int64(18)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v85)
		v94 = int32(1)
		v107 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(int64(50)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, v94, base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(42))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(34))%64))))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(26))%64))))
		base.Simd_p_v128_store32_lane(m, l1, v94, v107, __sv9, __sv9__h)
		v111 = int64(base.Ui64(l2) >> (uint(int64(58)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v111)
		return
	default:
		F_abort(m)
		mBase = m.M
		v82 = m.ExcPending
		if v82 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__mi_mark_file_changed(m *base.Module, l0 int32) int32 {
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
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 200, 1))))
	v12 = v10 | int32(25)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 200, 1))) = uint8(v12)
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 640, 1))))
	if v10&int32(1) != 0 {
		if v14 == int32(0) {
			v20 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 640, 1))) = uint8(v20)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 196, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 196, 4))) = v22 + v20
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 642, 1))))
			if v27 != 0 {
				v46 = int32(0)
				m.G0 = v7 + int32(16)
				return v46
			} else {
				v28 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v28)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 196, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 1))) = uint8(v30)
				v33 = int32(base.Ui32(v30) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 13, 1))) = uint8(v33)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 4)))
				v41 = F_my_pwrite(m, v35, v7+int32(13), int32(3), int64(24), int32(4))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v46 = v41
					m.G0 = v7 + int32(16)
					return v46
				}
			}
		} else {
			v46 = int32(0)
			m.G0 = v7 + int32(16)
			return v46
		}
	} else {
		if v14 != 0 {
		} else {
			v20 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 640, 1))) = uint8(v20)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 196, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 196, 4))) = v22 + v20
		}
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 642, 1))))
		if v27 != 0 {
			v46 = int32(0)
			m.G0 = v7 + int32(16)
			return v46
		} else {
			v28 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v28)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 196, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 1))) = uint8(v30)
			v33 = int32(base.Ui32(v30) >> (uint(int32(8)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 13, 1))) = uint8(v33)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 4)))
			v41 = F_my_pwrite(m, v35, v7+int32(13), int32(3), int64(24), int32(4))
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				v46 = v41
				m.G0 = v7 + int32(16)
				return v46
			}
		}
	}
}
func F__mi_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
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
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242, v242__h uint64
	_, _ = v242, v242__h
	var v244, v244__h uint64
	_, _ = v244, v244__h
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v417 int32
	_ = v417
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 420, 4)))
	v20 = v17 + l1*int32(68)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 1))))
	if v22 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l5 != 0 {
		goto L111
	} else {
		goto L112
	}
L2:
	;
	v410 = v21
	v417 = l2
	goto L1
L3:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 1))))
	if v26 == int32(2) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v29 = int32(15)
	goto L6
L5:
	;
	v29 = l4
	goto L6
L6:
	;
	if v29 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v35 = v21
	v37 = l3
	v41 = l2
	v43 = v22
	v45 = v29
	goto L8
L8:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 2))))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 21, 1))))
	if v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	v410 = v400
	v417 = v391
	goto L1
L10:
	;
	v400 = v35 + int32(24)
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 44, 1))))
	if v401 == int32(0) {
		v410 = v400
		v417 = v391
		goto L1
	} else {
		goto L109
	}
L11:
	;
	v298 = v288 & int32(3)
	if v298 != 0 {
		goto L97
	} else {
		goto L98
	}
L12:
	;
	v280 = v65
	v286 = v211
	v288 = v50
	goto L11
L13:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 14, 1))))
	if v276&int32(40) != 0 {
		goto L94
	} else {
		goto L95
	}
L14:
	;
	v52 = int32(1)
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v54 = v52 - v53
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v54)
	v57 = v41 + v52
	v59 = v37 + v52
	if v53 == v52 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	v63 = v37
	v65 = v41
	goto L16
L16:
	;
	if v26 == int32(4) {
		v73 = v50
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v63 = v59
	v65 = v57
	goto L16
L18:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 14, 2))))
	if v74&int32(1) != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	if v49 == int32(0) {
		v73 = v50
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 88, 4)))
	if base.Ui32(v68) < base.Ui32(int32(2)) {
		v73 = v50
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v71 = base.I32_div_u_s(v50, v68)
	v73 = v71
	goto L18
L22:
	;
	switch v43&int32(255) - int32(2) {
	case 0:
		v127 = v63
		v131 = v50
		goto L25
	default:
		goto L26
	case 5:
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	if v74&int32(40) != 0 {
		goto L50
	} else {
		goto L51
	}
L25:
	;
	if base.Ui32(v73) < base.Ui32(v131) {
		goto L37
	} else {
		goto L38
	}
L26:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 12, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32, int32, int32) int32)(m, v49, v63, v50)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L34
	} else {
		goto L35
	}
L27:
	;
	v81 = v63 + v50
	if v50 == int32(0) {
		v105 = v63
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v127 = v105
	v131 = v81 - v105
	goto L25
L29:
	;
	v84 = v63
	goto L30
L30:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v99 != int32(32) {
		v105 = v84
		goto L28
	} else {
		goto L32
	}
L31:
	;
	v105 = v103
	goto L28
L32:
	;
	v103 = v84 + int32(1)
	if base.Ui32(v103) < base.Ui32(v81) {
		v84 = v103
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	return int32(0)
L35:
	;
	v127 = v63
	v131 = v123
	goto L25
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v166)
	if v150 != 0 {
		goto L47
	} else {
		goto L48
	}
L37:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32, int32, int32, int32) int32)(m, v49, v127, v127+v131, v73)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L34
	} else {
		goto L40
	}
L38:
	;
	v148 = v73
	goto L39
L39:
	;
	if base.Ui32(v148) < base.Ui32(v131) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v148 = v146
	goto L39
L41:
	;
	v150 = v148
	goto L43
L42:
	;
	v150 = v131
	goto L43
L43:
	;
	if base.Ui32(v150) < base.Ui32(int32(255)) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v166 = v150
	v167 = v65 + int32(1)
	goto L36
L45:
	;
	goto L46
L46:
	;
	v155 = int32(8)
	v161 = v150<<(uint(v155)%32) | int32(base.Ui32(v150&int32(65280))>>(uint(v155)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 2))) = uint16(v161)
	v166 = int32(255)
	v167 = v65 + int32(3)
	goto L36
L47:
	;
	base.MemoryCopy(m, v167, v127, v150)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v387 = v63
	v391 = v150 + v167
	goto L10
L50:
	;
	v174 = v63 + int32(2)
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))))
	if base.Ui32(v50) < base.Ui32(v175) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	goto L52
L52:
	;
	if v74&int32(64) != 0 {
		goto L70
	} else {
		goto L71
	}
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v202)
	if v186 != 0 {
		goto L67
	} else {
		goto L68
	}
L54:
	;
	v177 = v50
	goto L56
L55:
	;
	v177 = v175
	goto L56
L56:
	;
	if base.Ui32(v73) < base.Ui32(v177) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4)))
	v182 = m.T0[v181].(func(*base.Module, int32, int32, int32, int32) int32)(m, v49, v174, v174+v177, v73)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L34
	} else {
		goto L60
	}
L58:
	;
	v184 = v73
	goto L59
L59:
	;
	if base.Ui32(v184) < base.Ui32(v177) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v184 = v182
	goto L59
L61:
	;
	v186 = v184
	goto L63
L62:
	;
	v186 = v177
	goto L63
L63:
	;
	if base.Ui32(v186) < base.Ui32(int32(255)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v202 = v186
	v203 = v65 + int32(1)
	goto L53
L65:
	;
	goto L66
L66:
	;
	v191 = int32(8)
	v197 = v186<<(uint(v191)%32) | int32(base.Ui32(v186&int32(65280))>>(uint(v191)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 2))) = uint16(v197)
	v202 = int32(255)
	v203 = v65 + int32(3)
	goto L53
L67:
	;
	base.MemoryCopy(m, v203, v174, v186)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v387 = v174
	v391 = v186 + v203
	goto L10
L70:
	;
	if v50 == int32(0) {
		v387 = v63
		v391 = v65
		goto L10
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	if base.Ui32(v73) < base.Ui32(v50) {
		goto L80
	} else {
		goto L81
	}
L73:
	;
	v211 = v63 + v50
	if base.Ui32(v50) < base.Ui32(int32(16)) {
		goto L12
	} else {
		goto L74
	}
L74:
	;
	if base.B2i32(base.Ui32(v63) < base.Ui32(v50+v65))&base.B2i32(base.Ui32(v65) < base.Ui32(v211)) != 0 {
		goto L12
	} else {
		goto L75
	}
L75:
	;
	v223 = v50 & int32(65520)
	v225 = v65 + v223
	v233 = v65
	v235 = v211 - int32(16)
	v238 = v223
	goto L76
L76:
	;
	v241 = int32(0)
	base.Simd_p_fx196(m, v235, v233, 0x0, 0x0)
	v247 = int32(16)
	v252 = v238 - v247
	if v252 != 0 {
		v233 = v233 + v247
		v235 = v235 - v247
		v238 = v252
		goto L76
	} else {
		goto L78
	}
L77:
	;
	if v50 != v223 {
		v280 = v225
		v286 = v211 - v223
		v288 = v50 & int32(15)
		goto L11
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v387 = v63
	v391 = v225
	goto L10
L80:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 4)))
	v258 = m.T0[v257].(func(*base.Module, int32, int32, int32, int32) int32)(m, v49, v63, v63+v50, v73)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L34
	} else {
		goto L83
	}
L81:
	;
	v263 = v73
	goto L82
L82:
	;
	if v263 != 0 {
		goto L87
	} else {
		goto L88
	}
L83:
	;
	if base.Ui32(v258) < base.Ui32(v50) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v261 = v258
	goto L86
L85:
	;
	v261 = v50
	goto L86
L86:
	;
	v263 = v261
	goto L82
L87:
	;
	base.MemoryCopy(m, v65, v63, v263)
	goto L89
L88:
	;
	goto L89
L89:
	;
	if base.Ui32(v263) < base.Ui32(v50) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 52, 4)))
	m.T0[v270].(func(*base.Module, int32, int32, int32, int32))(m, v49, v263+v65, v50-v263, int32(32))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L34
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v387 = v63
	v391 = v50 + v65
	goto L10
L93:
	;
	goto L92
L94:
	;
	v279 = v37 + int32(3)
	goto L96
L95:
	;
	v279 = v59
	goto L96
L96:
	;
	v387 = v279
	v391 = v57
	goto L10
L97:
	;
	v301 = v280
	v305 = v298
	v307 = v286
	goto L100
L98:
	;
	v324 = v280
	v330 = v286
	v332 = v288
	goto L99
L99:
	;
	if base.Ui32(v288-int32(1)) < base.Ui32(int32(3)) {
		goto L103
	} else {
		goto L104
	}
L100:
	;
	v316 = int32(1)
	v317 = v307 - v316
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))) = uint8(v318)
	v321 = v301 + v316
	v323 = v305 - v316
	if v323 != 0 {
		v301 = v321
		v305 = v323
		v307 = v317
		goto L100
	} else {
		goto L102
	}
L101:
	;
	v324 = v321
	v330 = v317
	v332 = v288 & int32(65532)
	goto L99
L102:
	;
	goto L101
L103:
	;
	v387 = v63
	v391 = v324
	goto L10
L104:
	;
	goto L105
L105:
	;
	v343 = v324
	v347 = v330 - int32(4)
	v351 = v332
	goto L106
L106:
	;
	v358 = int32(3)
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+v358)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))) = uint8(v360)
	v362 = int32(1)
	v364 = int32(2)
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+v364)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v362)), 0, 1))) = uint8(v366)
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+v362)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v364)), 0, 1))) = uint8(v372)
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v358)), 0, 1))) = uint8(v376)
	v378 = int32(4)
	v381 = v343 + v378
	v383 = v351 - v378
	if v383 != 0 {
		v343 = v381
		v347 = v347 - v378
		v351 = v383
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v387 = v63
	v391 = v381
	goto L10
L108:
	;
	goto L107
L109:
	;
	v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 2))))
	v407 = int32(base.Ui32(v45) >> (uint(int32(1)) % 32))
	if v407 != 0 {
		v35 = v400
		v37 = v387 + v404
		v41 = v391
		v43 = v401
		v45 = v407
		goto L8
	} else {
		goto L110
	}
L110:
	;
	goto L9
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v410
	goto L113
L112:
	;
	goto L113
L113:
	;
	return v417 - l2
}
func F__mi_rec_pos(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v72 int64
	_ = v72
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v104 int64
	_ = v104
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v121 int64
	_ = v121
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	var v138 int64
	_ = v138
	var v143 int64
	_ = v143
	var v144 int64
	_ = v144
	var v148 int64
	_ = v148
	var v151 int64
	_ = v151
	var v156 int64
	_ = v156
	var v157 int64
	_ = v157
	var v160 int64
	_ = v160
	var v168 int32
	_ = v168
	var v177 int64
	_ = v177
	var v196 int64
	_ = v196
	var v200 int32
	_ = v200
	var v203 int64
	_ = v203
	var v206 int64
	_ = v206
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	switch v7 - int32(2) {
	case 0:
		v156 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v157 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v160 = v156 | v157<<(uint(int64(8))%64)
		if v160 != int64(65535) {
			v196 = v160
			v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 1))))
			if v200&int32(5) != 0 {
				v206 = v196
			} else {
				v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))))
				v206 = v196 * v203
			}
			return v206
		} else {
			return int64(-1)
		}
	case 1:
		v143 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
		v144 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v148 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v151 = v143 | v144<<(uint(int64(8))%64) | v148<<(uint(int64(16))%64)
		if v151 != int64(16777215) {
			v196 = v151
			v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 1))))
			if v200&int32(5) != 0 {
				v206 = v196
			} else {
				v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))))
				v206 = v196 * v203
			}
			return v206
		} else {
			return int64(-1)
		}
	case 2:
		v126 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
		v127 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
		v131 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v135 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v138 = v126 | v127<<(uint(int64(8))%64) | v131<<(uint(int64(16))%64) | v135<<(uint(int64(24))%64)
		if v138 != int64(4294967295) {
			v196 = v138
			v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 1))))
			if v200&int32(5) != 0 {
				v206 = v196
			} else {
				v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))))
				v206 = v196 * v203
			}
			return v206
		} else {
			return int64(-1)
		}
	case 3:
		v104 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(1))), 0, 4)))
		v115 = int32(8)
		v121 = v104<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v109^base.I32_rotr(v109, int32(16)))&int32(-16711936))>>(uint(v115)%32))^base.I32_rotr(v109, v115))
		if v121 != int64(1099511627775) {
			v196 = v121
			v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 1))))
			if v200&int32(5) != 0 {
				v206 = v196
			} else {
				v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))))
				v206 = v196 * v203
			}
			return v206
		} else {
			return int64(-1)
		}
	case 4:
		v66 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 2))))
		v68 = v66 << (uint(int64(48)) % 64)
		v69 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
		v72 = v68 | v69<<(uint(int64(16))%64)
		if v72 != int64(-65536) {
			v79 = int64(4278190080)
			v81 = int64(8)
			v196 = v69<<(uint(int64(40))%64)&int64(280375465082880) | v72&v79<<(uint(v81)%64) | (v69<<(uint(v81)%64)&v79 | int64(base.Ui64(v69)>>(uint(v81)%64))&int64(16711680) | (v66<<(uint(v81)%64)&int64(65280) | int64(base.Ui64(v68)>>(uint(int64(56))%64))))
			v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 1))))
			if v200&int32(5) != 0 {
				v206 = v196
			} else {
				v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))))
				v206 = v196 * v203
			}
			return v206
		} else {
			return int64(-1)
		}
	case 5:
		v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
		v52 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
		v56 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
		v59 = v49<<(uint(int64(8))%64) | v52<<(uint(int64(56))%64) | v56<<(uint(int64(40))%64)
		if v59 != int64(-256) {
			v177 = int64(4278190080)
			v196 = v49<<(uint(int64(48))%64)&int64(71776119061217280) | (v49<<(uint(int64(32))%64)&int64(280375465082880) | v59&v177<<(uint(int64(8))%64)) | (v49&v177 | v56<<(uint(int64(16))%64)&int64(16711680) | (v56&int64(65280) | v52))
			v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 1))))
			if v200&int32(5) != 0 {
				v206 = v196
			} else {
				v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))))
				v206 = v196 * v203
			}
			return v206
		} else {
			return int64(-1)
		}
	case 6:
		v10 = int64(-1)
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		if v11 == v10 {
			v206 = v10
		} else {
			v14 = int64(56)
			v16 = int64(65280)
			v18 = int64(40)
			v21 = int64(16711680)
			v23 = int64(24)
			v25 = int64(4278190080)
			v27 = int64(8)
			v196 = v11<<(uint(v14)%64) | v11&v16<<(uint(v18)%64) | (v11&v21<<(uint(v23)%64) | v11&v25<<(uint(v27)%64)) | (int64(base.Ui64(v11)>>(uint(v27)%64))&v25 | int64(base.Ui64(v11)>>(uint(v23)%64))&v21 | (int64(base.Ui64(v11)>>(uint(v18)%64))&v16 | int64(base.Ui64(v11)>>(uint(v14)%64))))
			v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 1))))
			if v200&int32(5) != 0 {
				v206 = v196
			} else {
				v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))))
				v206 = v196 * v203
			}
		}
		return v206
	default:
		F_abort(m)
		mBase = m.M
		v168 = m.ExcPending
		if v168 != 0 {
			return int64(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__mi_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int64
	_ = v89
	var v96 int64
	_ = v96
	var v104 int64
	_ = v104
	var v110 int64
	_ = v110
	var v118 int64
	_ = v118
	var v128 int64
	_ = v128
	var v139 int64
	_ = v139
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v169 int64
	_ = v169
	var v173 int64
	_ = v173
	var v176 int64
	_ = v176
	var v180 int64
	_ = v180
	var v184 int64
	_ = v184
	var v188 int64
	_ = v188
	var v191 int64
	_ = v191
	var v195 int64
	_ = v195
	var v199 int64
	_ = v199
	var v202 int64
	_ = v202
	var v206 int64
	_ = v206
	var v209 int64
	_ = v209
	var v212 int64
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v256 int64
	_ = v256
	var v263 int64
	_ = v263
	var v271 int64
	_ = v271
	var v277 int64
	_ = v277
	var v285 int64
	_ = v285
	var v295 int64
	_ = v295
	var v306 int64
	_ = v306
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v336 int64
	_ = v336
	var v340 int64
	_ = v340
	var v343 int64
	_ = v343
	var v347 int64
	_ = v347
	var v351 int64
	_ = v351
	var v355 int64
	_ = v355
	var v358 int64
	_ = v358
	var v362 int64
	_ = v362
	var v366 int64
	_ = v366
	var v369 int64
	_ = v369
	var v373 int64
	_ = v373
	var v376 int64
	_ = v376
	var v379 int64
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v395 int64
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v443 int32
	_ = v443
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v558 int64
	_ = v558
	var v559 int64
	_ = v559
	var v561 int64
	_ = v561
	var v563 int64
	_ = v563
	var v566 int64
	_ = v566
	var v568 int64
	_ = v568
	var v570 int64
	_ = v570
	var v572 int64
	_ = v572
	var v594 int64
	_ = v594
	var v603 int64
	_ = v603
	var v611 int64
	_ = v611
	var v617 int64
	_ = v617
	var v623 int64
	_ = v623
	var v633 int64
	_ = v633
	var v644 int64
	_ = v644
	var v656 int64
	_ = v656
	var v661 int32
	_ = v661
	var v667 int32
	_ = v667
	var v674 int64
	_ = v674
	var v675 int64
	_ = v675
	var v679 int64
	_ = v679
	var v683 int64
	_ = v683
	var v687 int64
	_ = v687
	var v688 int64
	_ = v688
	var v692 int64
	_ = v692
	var v696 int64
	_ = v696
	var v697 int64
	_ = v697
	var v702 int64
	_ = v702
	var v703 int32
	_ = v703
	var v706 int64
	_ = v706
	var v708 int64
	_ = v708
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v721 int64
	_ = v721
	var v723 int32
	_ = v723
	var v743 int32
	_ = v743
	var v755 int32
	_ = v755
	v17 = m.G0
	v19 = v17 - int32(1248)
	m.G0 = v19
	if l5 == int64(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v19 + int32(1248)
	return v755
L2:
	;
	v23 = m.G1
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(368))), 0, 4)))
	goto L5
L3:
	;
	goto L4
L4:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v42 = int32(base.Ui32(l4^int32(-1))>>(uint(int32(5))%32)) & int32(1)
	v43 = F__mi_fetch_keypage(m, l0, l1, l5, v36, v42)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(120)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	if l4&int32(280) != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v35 = int32(1)
	goto L8
L7:
	;
	v35 = int32(-1)
	goto L8
L8:
	;
	v755 = v35
	goto L1
L9:
	;
	v743 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v743)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v755 = int32(-1)
	goto L1
L10:
	;
	return int32(0)
L11:
	;
	if v43 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, v43, l2, l3, l4, v19+int32(1236), v19+int32(16), v19+int32(1243))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	if v56 == int32(2147483647) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v60 = m.G1
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(368))), 0, 4)))
	goto L17
L15:
	;
	goto L16
L16:
	;
	v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v66 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(126)
	goto L9
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 300, 4)))
	v73 = v72
	goto L20
L19:
	;
	v73 = int32(0)
	goto L20
L20:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	v78 = v66 & int32(255) << (uint(int32(8)) % 32) & int32(32512)
	v82 = v74 + (v43 + v78) - int32(1)
	if v56 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v395 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8)))
	if v395 == l5 {
		goto L63
	} else {
		goto L64
	}
L22:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1236, 4)))
	v85 = v83 - v73
	switch v73 - int32(1) {
	case 0:
		goto L27
	case 1:
		goto L28
	case 2:
		goto L29
	case 3:
		goto L30
	case 4:
		goto L31
	case 5:
		goto L32
	case 6:
		goto L33
	default:
		v209 = int64(-1)
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	if l4&int32(1) == int32(0) {
		goto L21
	} else {
		goto L43
	}
L25:
	;
	v213 = F__mi_search(m, l0, l1, l2, l3, l4, v212)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L10
	} else {
		goto L34
	}
L26:
	;
	v212 = v209
	goto L25
L27:
	;
	v206 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v209 = v206 << (uint(int64(10)) % 64)
	goto L26
L28:
	;
	v199 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v202 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1, 1))))
	v212 = v199<<(uint(int64(18))%64) | v202<<(uint(int64(10))%64)
	goto L25
L29:
	;
	v188 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1, 1))))
	v191 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2, 1))))
	v195 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v212 = v188<<(uint(int64(18))%64) | v191<<(uint(int64(10))%64) | v195<<(uint(int64(26))%64)
	goto L25
L30:
	;
	v173 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2, 1))))
	v176 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 3, 1))))
	v180 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1, 1))))
	v184 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v212 = v173<<(uint(int64(18))%64) | v176<<(uint(int64(10))%64) | v180<<(uint(int64(26))%64) | v184<<(uint(int64(34))%64)
	goto L25
L31:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(1))), 0, 4)))
	v161 = int32(8)
	v169 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v212 = base.I64_extend_i32_u(int32(base.Ui32((v155^base.I32_rotr(v155, int32(16)))&int32(-16711936))>>(uint(v161)%32))^base.I32_rotr(v155, v161))<<(uint(int64(10))%64) | v169<<(uint(int64(42))%64)
	goto L25
L32:
	;
	v118 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))))
	v128 = int64(8)
	v139 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(4))), 0, 2))))
	v212 = (v118<<(uint(int64(40))%64)&int64(280375465082880) | v118<<(uint(int64(24))%64)&int64(1095216660480) | (v118<<(uint(v128)%64)&int64(4278190080) | int64(base.Ui64(v118)>>(uint(v128)%64))&int64(16711680) | (v139<<(uint(v128)%64)&int64(65280) | int64(base.Ui64(v139<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L25
L33:
	;
	v89 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))))
	v96 = int64(16)
	v104 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 2))))
	v110 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 6, 1))))
	v212 = (v89<<(uint(int64(48))%64) | (v89<<(uint(int64(32))%64)&int64(280375465082880) | v89<<(uint(v96)%64)&int64(1095216660480)) | (v89&int64(4278190080) | v104<<(uint(v96)%64)&int64(16711680) | (v110 | v104&int64(65280)))) << (uint(int64(10)) % 64)
	goto L25
L34:
	;
	if v213 <= int32(0) {
		v755 = v213
		goto L1
	} else {
		goto L35
	}
L35:
	;
	if int32(0) < v56 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if l4&int32(272) == int32(0) {
		goto L21
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if l4&int32(8) == int32(0) {
		goto L21
	} else {
		goto L41
	}
L39:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1236, 4)))
	if v223 != v43+v73+int32(2) {
		goto L21
	} else {
		goto L40
	}
L40:
	;
	v755 = int32(1)
	goto L1
L41:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1236, 4)))
	if base.Ui32(v233) < base.Ui32(v82) {
		goto L21
	} else {
		goto L42
	}
L42:
	;
	v755 = int32(1)
	goto L1
L43:
	;
	if v73 == int32(0) {
		goto L21
	} else {
		goto L44
	}
L44:
	;
	if l3 == int32(2416) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 2))))
	if v244&int32(17) == int32(1) {
		goto L21
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v249 = int32(1)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1236, 4)))
	v252 = v250 - v73
	switch v73 - v249 {
	case 0:
		goto L51
	case 1:
		goto L52
	case 2:
		goto L53
	case 3:
		goto L54
	case 4:
		goto L55
	case 5:
		goto L56
	case 6:
		goto L57
	default:
		v376 = int64(-1)
		goto L50
	}
L48:
	;
	goto L47
L49:
	;
	v380 = F__mi_search(m, l0, l1, l2, l3, v249, v379)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L10
	} else {
		goto L58
	}
L50:
	;
	v379 = v376
	goto L49
L51:
	;
	v373 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	v376 = v373 << (uint(int64(10)) % 64)
	goto L50
L52:
	;
	v366 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	v369 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1, 1))))
	v379 = v366<<(uint(int64(18))%64) | v369<<(uint(int64(10))%64)
	goto L49
L53:
	;
	v355 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1, 1))))
	v358 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 2, 1))))
	v362 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	v379 = v355<<(uint(int64(18))%64) | v358<<(uint(int64(10))%64) | v362<<(uint(int64(26))%64)
	goto L49
L54:
	;
	v340 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 2, 1))))
	v343 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 3, 1))))
	v347 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1, 1))))
	v351 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	v379 = v340<<(uint(int64(18))%64) | v343<<(uint(int64(10))%64) | v347<<(uint(int64(26))%64) | v351<<(uint(int64(34))%64)
	goto L49
L55:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+int32(1))), 0, 4)))
	v328 = int32(8)
	v336 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	v379 = base.I64_extend_i32_u(int32(base.Ui32((v322^base.I32_rotr(v322, int32(16)))&int32(-16711936))>>(uint(v328)%32))^base.I32_rotr(v322, v328))<<(uint(int64(10))%64) | v336<<(uint(int64(42))%64)
	goto L49
L56:
	;
	v285 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))))
	v295 = int64(8)
	v306 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+int32(4))), 0, 2))))
	v379 = (v285<<(uint(int64(40))%64)&int64(280375465082880) | v285<<(uint(int64(24))%64)&int64(1095216660480) | (v285<<(uint(v295)%64)&int64(4278190080) | int64(base.Ui64(v285)>>(uint(v295)%64))&int64(16711680) | (v306<<(uint(v295)%64)&int64(65280) | int64(base.Ui64(v306<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L49
L57:
	;
	v256 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))))
	v263 = int64(16)
	v271 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 4, 2))))
	v277 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 6, 1))))
	v379 = (v256<<(uint(int64(48))%64) | (v256<<(uint(int64(32))%64)&int64(280375465082880) | v256<<(uint(v263)%64)&int64(1095216660480)) | (v256&int64(4278190080) | v271<<(uint(v263)%64)&int64(16711680) | (v277 | v271&int64(65280)))) << (uint(int64(10)) % 64)
	goto L49
L58:
	;
	if int32(0) <= v380 {
		v755 = v380
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v385 = m.G1
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(368))), 0, 4)))
	goto L60
L60:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	if v389 != int32(120) {
		v755 = int32(-1)
		goto L1
	} else {
		goto L61
	}
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = int64(-1)
	goto L21
L62:
	;
	if l4&int32(272) == int32(0) {
		goto L70
	} else {
		goto L71
	}
L63:
	;
	v410 = v43
	v411 = v82
	goto L62
L64:
	;
	goto L65
L65:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v398 = F__mi_fetch_keypage(m, l0, l1, l5, v397, v42)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L10
	} else {
		goto L66
	}
L66:
	;
	if v398 == int32(0) {
		goto L9
	} else {
		goto L67
	}
L67:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1236, 4))) = v398 + (v402 - v43)
	v410 = v398
	v411 = v398 + v78 + v74 - int32(1)
	goto L62
L68:
	;
	v545 = int32(0)
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 576, 4)))
	v555 = v547 + v548 - (v545 + v553)
	switch v553 - int32(2) {
	case 0:
		goto L96
	case 1:
		goto L97
	case 2:
		goto L98
	case 3:
		goto L99
	case 4:
		goto L100
	case 5:
		goto L101
	case 6:
		goto L102
	default:
		v702 = int64(0)
		goto L95
	}
L69:
	;
	if l4&int32(16) != 0 {
		goto L68
	} else {
		goto L90
	}
L70:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v485 = m.T0[v484].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v73, v19+int32(1236), v19+int32(16))
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L10
	} else {
		goto L87
	}
L71:
	;
	if v56 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v418 = int32(0)
	v419 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 1))))
	if v419 < v418 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 300, 4)))
	v424 = v423
	goto L75
L74:
	;
	v424 = v418
	goto L75
L75:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1236, 4)))
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v427&int32(40) == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v432 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v432
	if v432 == int32(0) {
		goto L69
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1244, 4))) = v424 + v410 + int32(2)
	v443 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 1))) = uint8(v443)
	goto L80
L79:
	;
	base.MemoryCopy(m, v425, v426-v432-v424, v432)
	goto L69
L80:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1244, 4)))
	if base.Ui32(v426) <= base.Ui32(v461) {
		goto L69
	} else {
		goto L82
	}
L81:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 464, 4)))
	F_mi_report_error(m, int32(126), v471)
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L10
	} else {
		goto L85
	}
L82:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v466 = m.T0[v465].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v424, v19+int32(1244), v425)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L10
	} else {
		goto L83
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v466
	if v466 != 0 {
		goto L80
	} else {
		goto L84
	}
L84:
	;
	goto L81
L85:
	;
	v474 = m.G1
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(368))), 0, 4)))
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = int32(126)
	goto L9
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v485
	if v485 == int32(0) {
		goto L9
	} else {
		goto L88
	}
L88:
	;
	if v485 == int32(0) {
		goto L68
	} else {
		goto L89
	}
L89:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryCopy(m, v492, v19+int32(16), v485)
	goto L68
L90:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v519 = F_ha_key_cmp(m, v514, v515, l2, l3, int32(1), v19+int32(8))
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L10
	} else {
		goto L91
	}
L91:
	;
	if v519 == int32(0) {
		goto L68
	} else {
		goto L92
	}
L92:
	;
	v523 = m.G1
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523+int32(368))), 0, 4)))
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4))) = int32(120)
	goto L9
L94:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v708
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v73
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v711 + (v411 - v410)
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v711 + (v715 - v410)
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v719
	v721 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 8))) = v721
	v723 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v723)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(base.B2i32(v711 != v410))
	v755 = v545
	goto L1
L95:
	;
	v703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 560, 1))))
	if v703&int32(5) != 0 {
		goto L103
	} else {
		goto L104
	}
L96:
	;
	v696 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 1, 1))))
	v697 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 1))))
	v702 = v696 | v697<<(uint(int64(8))%64)
	goto L95
L97:
	;
	v687 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 2, 1))))
	v688 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 1, 1))))
	v692 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 1))))
	v702 = v687 | v688<<(uint(int64(8))%64) | v692<<(uint(int64(16))%64)
	goto L95
L98:
	;
	v674 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 3, 1))))
	v675 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 2, 1))))
	v679 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 1, 1))))
	v683 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 1))))
	v702 = v674 | v675<<(uint(int64(8))%64) | v679<<(uint(int64(16))%64) | v683<<(uint(int64(24))%64)
	goto L95
L99:
	;
	v656 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 1))))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555+int32(1))), 0, 4)))
	v667 = int32(8)
	v702 = v656<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v661^base.I32_rotr(v661, int32(16)))&int32(-16711936))>>(uint(v667)%32))^base.I32_rotr(v661, v667))
	goto L95
L100:
	;
	v623 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4))))
	v633 = int64(8)
	v644 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555+int32(4))), 0, 2))))
	v702 = v623<<(uint(int64(40))%64)&int64(280375465082880) | v623<<(uint(int64(24))%64)&int64(1095216660480) | (v623<<(uint(v633)%64)&int64(4278190080) | int64(base.Ui64(v623)>>(uint(v633)%64))&int64(16711680) | (v644<<(uint(v633)%64)&int64(65280) | int64(base.Ui64(v644<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L95
L101:
	;
	v594 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4))))
	v603 = int64(16)
	v611 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 4, 2))))
	v617 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 6, 1))))
	v702 = v594<<(uint(int64(48))%64)&int64(71776119061217280) | (v594<<(uint(int64(32))%64)&int64(280375465082880) | v594<<(uint(v603)%64)&int64(1095216660480)) | (v594&int64(4278190080) | v611<<(uint(v603)%64)&int64(16711680) | (v617 | v611&int64(65280)))
	goto L95
L102:
	;
	v558 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 8)))
	v559 = int64(56)
	v561 = int64(65280)
	v563 = int64(40)
	v566 = int64(16711680)
	v568 = int64(24)
	v570 = int64(4278190080)
	v572 = int64(8)
	v702 = v558<<(uint(v559)%64) | v558&v561<<(uint(v563)%64) | (v558&v566<<(uint(v568)%64) | v558&v570<<(uint(v572)%64)) | (int64(base.Ui64(v558)>>(uint(v572)%64))&v570 | int64(base.Ui64(v558)>>(uint(v568)%64))&v566 | (int64(base.Ui64(v558)>>(uint(v563)%64))&v561 | int64(base.Ui64(v558)>>(uint(v559)%64))))
	goto L95
L103:
	;
	v708 = v702
	goto L105
L104:
	;
	v706 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 272, 4))))
	v708 = v702 * v706
	goto L105
L105:
	;
	goto L94
}
func F__mi_store_blob_length(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	v3 = l2
	switch l1 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v3)
		return
	case 1:
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v3)
		return
	case 2:
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v3)
		v10 = int32(base.Ui32(v3) >> (uint(int32(16)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v10)
		return
	case 3:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v3
		return
	default:
		return
	}
}
func F__mi_store_var_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v6 != 0 {
		if v5 == int32(128) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v6)
			v19 = l1 + int32(1)
		} else {
			v13 = int32(base.Ui32(v6) >> (uint(int32(8)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v13)
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v15)
			v19 = l1 + int32(2)
		}
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
		if v20 == v21 {
			v53 = v19
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			if base.Ui32(v23) <= base.Ui32(int32(254)) {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v23)
				v53 = v19 + int32(1)
			} else {
				v29 = int32(255)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v29)
				v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
				v32 = int32(8)
				v36 = v31<<(uint(v32)%32) | int32(base.Ui32(v31)>>(uint(v32)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 2))) = uint16(v36)
				v53 = v19 + int32(3)
			}
		}
	} else {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		if v5 == int32(128) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v40)
			v53 = l1 + int32(1)
		} else {
			v47 = int32(base.Ui32(v40) >> (uint(int32(8)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v47)
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v49)
			v53 = l1 + int32(2)
		}
	}
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v57 = v55 + (l1 - v53)
	if v57 != 0 {
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		base.MemoryCopy(m, v53, v58, v57)
	} else {
	}
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	if v60 == int32(0) {
		return
	} else {
		v63 = v53 + v57
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
		if v64 != 0 {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
			if v65 != 0 {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
				if v66 == int32(128) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v65)
					v79 = v63 + int32(1)
				} else {
					v73 = int32(base.Ui32(v65) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v73)
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))) = uint8(v75)
					v79 = v63 + int32(2)
				}
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				if base.Ui32(v80) <= base.Ui32(int32(254)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v80)
					v116 = v79 + int32(1)
				} else {
					v86 = int32(255)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v86)
					v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 2))))
					v89 = int32(8)
					v93 = v88<<(uint(v89)%32) | int32(base.Ui32(v88)>>(uint(v89)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1, 2))) = uint16(v93)
					v116 = v79 + int32(3)
				}
			} else {
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				v98 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 1))))
				v99 = v97 + v98
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v99
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
				if v101 == int32(128) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v99)
					v116 = v63 + int32(1)
				} else {
					v108 = int32(base.Ui32(v99) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v108)
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))) = uint8(v110)
					v116 = v63 + int32(2)
				}
			}
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
			if v117 == int32(0) {
				return
			} else {
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
				base.MemoryCopy(m, v116, v120, v117)
				return
			}
		} else {
			v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v122 != 0 {
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
				if v123 == int32(128) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v122)
					v136 = v63 + int32(1)
				} else {
					v130 = int32(base.Ui32(v122) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v130)
					v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))) = uint8(v132)
					v136 = v63 + int32(2)
				}
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
				if v137 == v138 {
					return
				} else {
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
					if base.Ui32(v140) <= base.Ui32(int32(254)) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v140)
						return
					} else {
						v144 = int32(255)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v144)
						v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 2))))
						v147 = int32(8)
						v151 = v146<<(uint(v147)%32) | int32(base.Ui32(v146)>>(uint(v147)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 1, 2))) = uint16(v151)
						return
					}
				}
			} else {
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				if v153 == int32(0) {
					return
				} else {
					v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 1))))
					v157 = v153 + v156
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v157
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
					if v159 == int32(128) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v157)
						return
					} else {
						v164 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v164)
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))) = uint8(v166)
						return
					}
				}
			}
		}
	}
}
func F_mi_check_print_info(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m, l0, int32(16002088), l1, l2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100859, 1))) = uint8(v13)
		m.G0 = v7 + int32(16)
		return
	}
}
func F_mi_close(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int64
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int64
	_ = v168
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = F___pthread_mutex_lock(m, int32(18968660))
	mBase = m.M
	goto L3
L2:
	;
	goto L3
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	switch v11 + int32(1) {
	case 0:
		goto L6
	default:
		goto L5
	case 3:
		v28 = v2
		goto L4
	}
L4:
	;
	v30 = v7 + int32(764)
	v31 = F___pthread_mutex_lock(m, v30)
	mBase = m.M
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 562, 1))))
	if v32&int32(1) != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v17 = F_mi_lock_database(m, l0, int32(2))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = int32(2)
	v28 = v2
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v17 == int32(0) {
		v28 = v2
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v23 = m.G1
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(368))), 0, 4)))
	goto L10
L10:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v28 = v27
	goto L4
L11:
	;
	v35 = int32(616)
	v36, v36__h = base.Simd_p_v128_load64_zero(m, v7, v35)
	v40 = int32(0)
	__sv1, __sv1__h = base.Simd_p_i32x4_add(v36, v36__h, 0xffffffffffffffff, 0xffffffffffffffff)
	base.Simd_p_v128_store64_lane(m, v7, v35, v40, __sv1, __sv1__h)
	goto L13
L12:
	;
	goto L13
L13:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v42&int32(18) != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v47 = F_end_io_cache(m, l0+int32(376))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L7
	} else {
		goto L17
	}
L15:
	;
	v59 = v28
	goto L16
L16:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 608, 4)))
	v62 = v60 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 608, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	if v64 != 0 {
		goto L22
	} else {
		goto L23
	}
L17:
	;
	if v47 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v49 = m.G1
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(368))), 0, 4)))
	goto L21
L19:
	;
	v54 = v28
	goto L20
L20:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v55 & int32(-19)
	v59 = v54
	goto L16
L21:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = v53
	goto L20
L22:
	;
	v65 = int32(18999636)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999636, 0, 4)))
	v69 = l0 + int32(364)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v74 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	v80 = F___pthread_mutex_unlock(m, v30)
	mBase = m.M
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v81 != 0 {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999636, 0, 4))) = v76
	goto L24
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v73
	v76 = v67
	goto L28
L27:
	;
	v76 = v73
	goto L28
L28:
	;
	if v73 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v77
	goto L31
L30:
	;
	goto L31
L31:
	;
	goto L25
L32:
	;
	v85 = v81 - int32(24)
	goto L34
L33:
	;
	v85 = int32(0)
	goto L34
L34:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 560, 4)))
	if v87&int32(1) != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v90 = v85
	goto L37
L36:
	;
	v90 = v81
	goto L37
L37:
	;
	F_my_free(m, v90)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L7
	} else {
		goto L38
	}
L38:
	;
	F_ftparser_call_deinitializer(m, l0)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L7
	} else {
		goto L39
	}
L39:
	;
	if v62 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 592, 4)))
	if v97 < int32(0) {
		v148 = v59
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v230 = v59
	goto L42
L42:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	if v233 != 0 {
		goto L93
	} else {
		goto L94
	}
L43:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 468, 4)))
	if v149 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L44:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 472, 4)))
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 645, 1))))
	if v105 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v106 = int32(2)
	goto L47
L46:
	;
	v106 = int32(1)
	goto L47
L47:
	;
	v107 = F_flush_key_blocks(m, v100, v97, v7+int32(480), v106)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	if v107 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v109 = m.G1
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(368))), 0, 4)))
	goto L52
L50:
	;
	v114 = v59
	goto L51
L51:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 592, 4)))
	if v115 < int32(0) {
		v148 = v114
		goto L43
	} else {
		goto L53
	}
L52:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = v113
	goto L51
L53:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 600, 4)))
	if v118 == int32(67108864) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	F__mi_decrement_open_count(m, l0)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L7
	} else {
		goto L62
	}
L55:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 200, 1))))
	if v122&int32(2) == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 642, 1))))
	if v127 == int32(0) {
		goto L54
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v132 = F_mi_state_info_write(m, v115, v7, int32(1))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L7
	} else {
		goto L61
	}
L59:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 645, 1))))
	if v130 != 0 {
		goto L54
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	goto L54
L62:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 592, 4)))
	v138 = F_my_close(m, v136, int32(0))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L7
	} else {
		goto L63
	}
L63:
	;
	if v138 == int32(0) {
		v148 = v114
		goto L43
	} else {
		goto L64
	}
L64:
	;
	v142 = m.G1
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(368))), 0, 4)))
	goto L65
L65:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v148 = v146
	goto L43
L66:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 488, 4)))
	if v178 != 0 {
		goto L76
	} else {
		goto L77
	}
L67:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 560, 1))))
	if v152&int32(4) != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 468, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 796, 4)))
	v158 = F___wrap_munmap(m, v156, v157)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L7
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	F_mi_munmap_file(m, l0)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L7
	} else {
		goto L75
	}
L71:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18544336, 0, 8)))
	if v161 != int64(4294967295) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v164 = int32(18968688)
	v165 = F___pthread_mutex_lock(m, v164)
	mBase = m.M
	v166 = int32(18999648)
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999648, 0, 8)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v170 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 796, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999648, 0, 8))) = v168 - v170
	v174 = F___pthread_mutex_unlock(m, v164)
	mBase = m.M
	goto L74
L73:
	;
	goto L74
L74:
	;
	goto L66
L75:
	;
	goto L66
L76:
	;
	F_my_free(m, v178)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L7
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v186 = int32(18968632)
	v187 = F___pthread_mutex_lock(m, v186)
	mBase = m.M
	v188 = int32(18999864)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999864, 0, 4)))
	v191 = F_list_delete(m, v190, v7+int32(648))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999864, 0, 4))) = v191
	v194 = F___pthread_mutex_unlock(m, v186)
	mBase = m.M
	v197 = F_pthread_mutex_destroy(m, v7+int32(660))
	mBase = m.M
	goto L81
L79:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 492, 4)))
	F_my_free(m, v181)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L7
	} else {
		goto L80
	}
L80:
	;
	goto L78
L81:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	goto L83
L82:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 18, 1))))
	if v204 != 0 {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L85
L85:
	;
	goto L82
L86:
	;
	v210 = int32(0)
	goto L89
L87:
	;
	goto L88
L88:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F_my_free(m, v224)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L7
	} else {
		goto L92
	}
L89:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 792, 4)))
	v216 = v210 + int32(36)
	if v204*int32(36) != v216 {
		v210 = v216
		goto L89
	} else {
		goto L91
	}
L90:
	;
	goto L88
L91:
	;
	goto L90
L92:
	;
	v230 = v148
	goto L42
L93:
	;
	v235 = F___pthread_mutex_unlock(m, int32(18968660))
	mBase = m.M
	goto L95
L94:
	;
	goto L95
L95:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v236 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	F_my_free(m, v236)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L7
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	if v241 < int32(0) {
		v254 = v230
		goto L100
	} else {
		goto L101
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
	goto L98
L100:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
	if int32(0) <= v256 {
		goto L105
	} else {
		goto L106
	}
L101:
	;
	v245 = F_my_close(m, v241, int32(0))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L7
	} else {
		goto L102
	}
L102:
	;
	if v245 == int32(0) {
		v254 = v230
		goto L100
	} else {
		goto L103
	}
L103:
	;
	v249 = m.G1
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(368))), 0, 4)))
	goto L104
L104:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v254 = v253
	goto L100
L105:
	;
	v260 = int32(0)
	F__myisam_log_command(m, int32(4), l0, v260, v260, v254)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L7
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	F_my_free(m, l0)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L7
	} else {
		goto L109
	}
L108:
	;
	goto L107
L109:
	;
	if v254 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v266 = m.G1
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(368))), 0, 4)))
	goto L113
L111:
	;
	goto L112
L112:
	;
	return v254
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = v254
	goto L112
}
func F_mi_copy_status(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1 + int32(8)
	return
}
func F_mi_dynmap_file(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	if base.Ui64(int64(-4294967295)) <= base.Ui64(l1-int64(4294967296)) {
		v10 = base.I32_wrap_i64(l1)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 600, 4)))
		if v14 == int32(67108864) {
			v17 = int32(1)
		} else {
			v17 = int32(3)
		}
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
		v20 = F___wrap_mmap(m, v10, v17, int32(16385), v19)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 468, 4))) = v20
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 468, 4)))
			if v27 == int32(-1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 468, 4))) = int32(0)
				return int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 796, 4))) = v10
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 532, 4))) = int32(806)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 536, 4))) = int32(807)
				v44 = int32(0)
				return v44
			}
		}
	} else {
		v44 = int32(1)
		return v44
	}
}
func F_mi_fix_status(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	if l1 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l0 + int32(8)
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v8
		return
	}
}
func F_mi_munmap_file(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 468, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 796, 4)))
	v6 = F___wrap_munmap(m, v4, v5)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		if v6 == int32(0) {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 532, 4))) = int32(808)
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 536, 4))) = int32(809)
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v17 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 468, 4))) = v17
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 796, 4))) = v17
		} else {
		}
		return
	}
}
func F_mi_open_datafile(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 460, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 604, 4)))
	v13 = F_my_open(m, v3, v4|int32(1073741824), int32(base.Ui32(v4)>>(uint(int32(15))%32))&int32(512)|int32(16))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4))) = v13
		return int32(base.Ui32(v13) >> (uint(int32(31)) % 32))
	}
}
func F_mi_restore_status(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))) = uint8(v2)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v4 + int32(24)
	return
}
func F_mi_set_index_cond_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = l1
	if l1 != 0 {
		v10 = int32(1)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		v10 = base.B2i32(v7 != int32(0))
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 551, 1))) = uint8(v10)
	return
}
func F_mi_set_rowid_filter_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = l1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 551, 1))) = uint8(base.B2i32(l1|v6 != int32(0)))
	return
}
func F_mi_setup_functions(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v74 int32
	_ = v74
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	if v4&int32(4) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(889)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = int32(890)
		if v4&int32(1025) == int32(0) {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 638, 1))))
			if v18 != 0 {
				v19 = int32(891)
			} else {
				v19 = int32(892)
			}
			v20 = v19
		} else {
			v20 = int32(891)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = v20
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = v20
		if v4&int32(32768) != 0 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = int32(0)
		}
	} else {
		if v4&int32(1) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(893)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = int32(894)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4))) = int32(895)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(896)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(897)
			v39 = int32(891)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = v39
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = v39
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = v43 + v44
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
			if v47 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = int32(898)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 4))) = int32(899)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 4))) = int32(900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = int32(901)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = int32(902)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = int32(903)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(904)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(905)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 4))) = int32(906)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4))) = int32(907)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = int32(908)
			if v4&int32(1024) != 0 {
				v74 = int32(891)
			} else {
				v74 = int32(892)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = v74
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = v74
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4))) = int32(809)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = int32(808)
	if v4&int32(32) == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = int32(0)
	} else {
	}
	return
}
