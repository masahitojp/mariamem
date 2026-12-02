package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK28Type_handler_datetime_common25Item_func_min_max_val_strEP17Item_func_min_maxP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int64
	_ = v100
	var v105 int64
	_ = v105
	var v106 int64
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v13 = m.G1
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
	v17 = F__ZN8DatetimeC2EP3THDP4Item(m, v8+int32(12), v16, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
		if v21 == int32(1) {
			v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519836)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if base.Ui32(v27) <= base.Ui32(int32(29)) {
				v33 = F__ZN13Binary_string10real_allocEm(m, l2+int32(4), int32(30))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					if v33 != 0 {
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
						v39 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))) = uint8(v39)
						v41 = int32(100)
						v42 = base.I32_div_u_s(v38, v41)
						v45 = int32(1)
						v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42&int32(255)<<(uint(v45)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))) = uint16(v47)
						v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v38-v42*v41)&int32(65535)<<(uint(v45)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 2))) = uint16(v56)
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 7, 1))) = uint8(v39)
						v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58<<(uint(v45)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 5, 2))) = uint16(v63)
						v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 1))))
						v66 = int32(32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 10, 1))) = uint8(v66)
						v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65<<(uint(v45)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 2))) = uint16(v70)
						v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
						v73 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 13, 1))) = uint8(v73)
						v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(v45)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 11, 2))) = uint16(v77)
						if v24 == int32(39) {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
							if v83 != 0 {
								v84 = int32(6)
							} else {
								v84 = int32(0)
							}
							v85 = v84
						} else {
							v85 = v24
						}
						v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))))
						v87 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v87)
						v89 = int32(1)
						v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86<<(uint(v89)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 14, 2))) = uint16(v91)
						v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))))
						v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93<<(uint(v89)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 17, 2))) = uint16(v96)
						if v85 != 0 {
							v98 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 19, 1))) = uint8(v98)
							v100 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))))
							v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v85)<<(uint(int32(3))%32))), 18548192, 8)))
							v106 = base.I64_div_s(v100, v105)
							v110 = F_fmt_usec(m, base.I32_wrap_i64(v106), v35+int32(20), v85)
							mBase = m.M
							v113 = v110
						} else {
							v113 = v35 + int32(19)
						}
						v114 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v114)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v113 - v35
					}
					v118 = l2
					m.G0 = v8 + int32(48)
					return v118
				}
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
				v39 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))) = uint8(v39)
				v41 = int32(100)
				v42 = base.I32_div_u_s(v38, v41)
				v45 = int32(1)
				v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42&int32(255)<<(uint(v45)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))) = uint16(v47)
				v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v38-v42*v41)&int32(65535)<<(uint(v45)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2, 2))) = uint16(v56)
				v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 7, 1))) = uint8(v39)
				v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58<<(uint(v45)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 5, 2))) = uint16(v63)
				v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 1))))
				v66 = int32(32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 10, 1))) = uint8(v66)
				v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65<<(uint(v45)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 2))) = uint16(v70)
				v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
				v73 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 13, 1))) = uint8(v73)
				v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(v45)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 11, 2))) = uint16(v77)
				if v24 == int32(39) {
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
					if v83 != 0 {
						v84 = int32(6)
					} else {
						v84 = int32(0)
					}
					v85 = v84
				} else {
					v85 = v24
				}
				v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 1))))
				v87 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v87)
				v89 = int32(1)
				v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86<<(uint(v89)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 14, 2))) = uint16(v91)
				v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))))
				v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93<<(uint(v89)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 17, 2))) = uint16(v96)
				if v85 != 0 {
					v98 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 19, 1))) = uint8(v98)
					v100 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))))
					v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v85)<<(uint(int32(3))%32))), 18548192, 8)))
					v106 = base.I64_div_s(v100, v105)
					v110 = F_fmt_usec(m, base.I32_wrap_i64(v106), v35+int32(20), v85)
					mBase = m.M
					v113 = v110
				} else {
					v113 = v35 + int32(19)
				}
				v114 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v114)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v113 - v35
				v118 = l2
				m.G0 = v8 + int32(48)
				return v118
			}
		} else {
			v118 = int32(0)
			m.G0 = v8 + int32(48)
			return v118
		}
	}
}
func F__ZNK28Type_handler_multilinestring21make_constructor_itemEP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v4 = int32(0)
	v5 = m.G0
	if l2 == v4 {
		v31 = v4
		return v31
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v11 = F_alloc_root(m, v9, int32(136))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v11 == int32(0) {
				v31 = v4
				return v31
			} else {
				v23 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v11, l1, l2)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 8))) = int64(8589934597)
					v27 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 2))) = uint16(v27)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(17004016)
					v31 = v23
					return v31
				}
			}
		}
	}
}
func F__ZNK28Type_handler_temporal_result33Item_func_plus_fix_length_and_decEP14Item_func_plus(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18767708)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 10, 1))))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 1))))
	v10 = v7 & v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v10)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 912, 4)))
	m.T0[v13].(func(*base.Module, int32))(m, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
		if v18 == int32(39) {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if base.Ui32(int32(39)) < base.Ui32(v21) {
			} else {
				v25 = v21 - int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v25)
				v27 = v25
				if v27&int32(65535) != 0 {
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4)))
					v35 = base.I32_div_u_s(v32, v34)
					v37 = base.B2i32(base.Ui32(v35) < base.Ui32(int32(10)))
					if base.Ui32(v35) < base.Ui32(int32(10)) {
						v38 = int32(18767612)
					} else {
						v38 = int32(18767636)
					}
					if base.Ui32(v35) < base.Ui32(int32(10)) {
						v41 = int32(18767540)
					} else {
						v41 = int32(18767576)
					}
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
					if v42 != 0 {
						v43 = v38
					} else {
						v43 = v41
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v43
				}
			}
		} else {
			v27 = v18
			if v27&int32(65535) != 0 {
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4)))
				v35 = base.I32_div_u_s(v32, v34)
				v37 = base.B2i32(base.Ui32(v35) < base.Ui32(int32(10)))
				if base.Ui32(v35) < base.Ui32(int32(10)) {
					v38 = int32(18767612)
				} else {
					v38 = int32(18767636)
				}
				if base.Ui32(v35) < base.Ui32(int32(10)) {
					v41 = int32(18767540)
				} else {
					v41 = int32(18767576)
				}
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
				if v42 != 0 {
					v43 = v38
				} else {
					v43 = v41
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v43
			}
		}
		return int32(0)
	}
}
func F__ZNK28Type_handler_temporal_result34Item_sum_hybrid_fix_length_and_decEP15Item_sum_hybrid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = int32(4)
	base.Simd_p_fx113(m, v4, l1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v13
		return int32(0)
	}
}
func F__ZNK28Type_handler_temporal_result36Item_func_between_fix_length_and_decEP17Item_func_between(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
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
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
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
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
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
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	goto L3
L1:
	;
	return v166
L2:
	;
	v166 = int32(0)
	goto L1
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4162, 1))))
	if v11&int32(11) != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v15 = v9 + int32(184)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 284, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 284, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, v66)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L6
	} else {
		goto L21
	}
L6:
	;
	return int32(0)
L7:
	;
	if v20 == int32(0) {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 116, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v30)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	if v34 == v36 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v38 = int32(1)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 508, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32, int32) int32)(m, v36, v9, v40)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	if v43 == int32(0) {
		v166 = v38
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 860, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32, int32, int32) int32)(m, v43, v9, v48)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L6
	} else {
		goto L14
	}
L14:
	;
	if v51 != 0 {
		v166 = v38
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 9964, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	if v55 != int32(3) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v15, v53, v58, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L6
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v43
	goto L5
L19:
	;
	goto L18
L20:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 284, 4)))
	v118 = m.T0[v117].(func(*base.Module, int32) int32)(m, v115)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L6
	} else {
		goto L34
	}
L21:
	;
	if v69 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 116, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v77)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	if v81 == v83 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v85 = int32(1)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 508, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32, int32, int32) int32)(m, v83, v9, v87)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	if v90 == int32(0) {
		v166 = v85
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 860, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32, int32, int32) int32)(m, v90, v9, v95)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	if v98 != 0 {
		v166 = v85
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v102 = v100 + int32(4)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 9964, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
	if v104 != int32(3) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v15, v102, v107, v108)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L6
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v90
	goto L20
L33:
	;
	goto L32
L34:
	;
	if v118 == int32(0) {
		goto L2
	} else {
		goto L35
	}
L35:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 92, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32) int32)(m, v123)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L6
	} else {
		goto L36
	}
L36:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 116, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32) int32)(m, v126)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	if v130 == v132 {
		goto L2
	} else {
		goto L38
	}
L38:
	;
	v134 = int32(1)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 508, 4)))
	v139 = m.T0[v138].(func(*base.Module, int32, int32, int32) int32)(m, v132, v9, v136)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L6
	} else {
		goto L39
	}
L39:
	;
	if v139 == int32(0) {
		v166 = v134
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 860, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32, int32, int32) int32)(m, v139, v9, v144)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L6
	} else {
		goto L41
	}
L41:
	;
	if v147 != 0 {
		v166 = v134
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v151 = v149 + int32(8)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 9964, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4)))
	if v153 != int32(3) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v15, v151, v156, v157)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L6
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = v139
	goto L2
L46:
	;
	goto L45
}
