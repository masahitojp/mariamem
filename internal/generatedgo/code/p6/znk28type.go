package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK28Type_handler_blob_compressed27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v61 int64
	_ = v61
	var v81 int32
	_ = v81
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int64
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = l3 & int32(255)
	if base.Ui32(v12-int32(5)) < base.Ui32(int32(-4)) {
		v152 = int32(0)
		m.G0 = v9 + int32(16)
		return v152
	} else {
		v18 = F_alloc_root(m, l1, int32(208))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v18 == int32(0) {
				v152 = v18
				m.G0 = v9 + int32(16)
				return v152
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 444, 4)))
				v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, l4)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v33
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 13, 1))))
					if v40&int32(16) != 0 {
						v43 = int32(223)
					} else {
						v43 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v43
					v45 = int32(0)
					v46 = int32(8953159)
					v47 = int32(1)
					v50 = int32(4)
					v51 = v9 + v50
					v52, v52__h = 0x0, 0x0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v45
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16040584)
					v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = v61
					base.Simd_p_v128_store(m, v18, int32(40), v52, v52__h)
					base.Simd_p_v128_store(m, v18, int32(56), v52, v52__h)
					base.Simd_p_v128_store(m, v18, int32(72), v52, v52__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 103, 1))) = uint8(v45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 102, 1))) = uint8(v47)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 89, 1))) = uint8(v45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 1))) = uint8(v45)
					base.Simd_p_v128_store(m, v18, int32(116), v52, v52__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4))) = v45
					v81 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4))) = v45
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = int64(4607182418800017408)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 100, 2))) = uint16(v45)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v46
					if base.Ui32(v50) <= base.Ui32(v12) {
						v97 = v50
					} else {
						v97 = v12
					}
					v98 = int32(3)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v97<<(uint(v98)%32)))%64)) ^ int32(-1)
					v106 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 4))) = v106
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16041176)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 8))) = int64(1095216660481)
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 144, 4))) = v112
					v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 8))) = v114
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 152, 4))) = v106
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 4))) = v12
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16041772)
					base.Simd_p_v128_store(m, v18, int32(156), v52, v52__h)
					v125 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 2))) = uint16(v125)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 176, 4))) = v106
					base.Simd_p_v128_store(m, v18, int32(180), v52, v52__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 196, 2))) = uint16(v125)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v117<<(uint(v98)%32)&int32(128) | v81 | int32(16)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 608, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 608, 4))) = v141 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 200, 4))) = int32(18551312)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16057764)
					v152 = v18
					m.G0 = v9 + int32(16)
					return v152
				}
			}
		}
	}
}
func F__ZNK28Type_handler_datetime_common20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int64
	_ = v40
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	v6 = m.G0
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	if base.Ui64(int64(7)) <= base.Ui64(v7) {
		F__ZL21wrong_precision_errorjP4Itemj(m, int32(1426), l2, int32(6))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v20 = F_alloc_root(m, v18, int32(128))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v20 == int32(0) {
				return int32(0)
			} else {
				v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
				v33 = F__ZN4ItemC2EP3THD(m, v20, l1)
				mBase = m.M
				v34 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 96, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4))) = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 112, 1))) = uint8(v34)
				v40 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 104, 8))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 120, 8))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 84, 4))) = v33 + int32(88)
				v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))))
				v52 = v50 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))) = uint16(v52)
				v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 2))) = uint16(v32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16675576)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 70, 2))) = uint16(v54)
				return v33
			}
		}
	}
}
func F__ZNK28Type_handler_datetime_common22Item_decimal_precisionEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = int32(6)
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	if base.Ui32(v3) <= base.Ui32(v4) {
		v7 = v3
	} else {
		v7 = v4
	}
	return v7 + int32(14)
}
func F__ZNK28Type_handler_datetime_common25Item_func_min_max_val_intEP17Item_func_min_max(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v44 int64
	_ = v44
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v14 = F__ZN8DatetimeC2EP3THDP4Item(m, v6+int32(12), v13, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int64(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
		if v18 == int32(1) {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
			v23 = int32(100)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			v26 = int32(10000)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v44 = base.I64_extend_i32_u(v21+(v22*v23+v25*v26)) + base.I64_extend_i32_u(v31+(v32*v23+v35*v26))*int64(1000000)
		} else {
			v44 = int64(0)
		}
		m.G0 = v6 + int32(48)
		return v44
	}
}
func F__ZNK28Type_handler_datetime_common31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v55 int32
	_ = v55
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v118 int64
	_ = v118
	var v127 int64
	_ = v127
	var v129 int64
	_ = v129
	if l6 == int32(0) {
		v127 = int64(0)
		v129 = int64(19)
	} else {
		v14 = int32(0)
		if base.Ui32(int32(4)) <= base.Ui32(l6) {
			v19 = l6 & int32(-4)
			v20 = l5
			v21 = v19
			v27, v27__h = 0x0, 0x0
			for {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 2))))
				v33 = int32(4)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v33)), 0, 4)))
				v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 2))))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(8))), 0, 4)))
				v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 2))))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(12))), 0, 4)))
				v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 2))))
				__sv4, __sv4__h = base.Simd_p_i16x8_splat(v31)
				__sv3, __sv3__h = base.Simd_p_i16x8_replace_lane(__sv4, __sv4__h, int32(1), v36)
				__sv2, __sv2__h = base.Simd_p_i16x8_replace_lane(__sv3, __sv3__h, int32(2), v42)
				__sv1, __sv1__h = base.Simd_p_i16x8_replace_lane(__sv2, __sv2__h, int32(3), v48)
				v51, v51__h = base.Simd_p_i16x8_max_u(v27, v27__h, __sv1, __sv1__h)
				v55 = v21 - v33
				if v55 != 0 {
					v20 = v20 + int32(16)
					v21 = v55
					v27, v27__h = v51, v51__h
					continue
				} else {
					break
				}
				break
			}
			v58, v58__h = base.Simd_p_fx606(m, v51, v51__h)
			__sv5, __sv5__h = base.Simd_p_fx607(m, v58, v58__h)
			v63 = base.Simd_p_i16x8_extract_lane_u(__sv5, __sv5__h, int32(0))
			if v19 == l6 {
				v100 = v63
			} else {
				v66 = v63
				v67 = v19
				v79 = l5 + v67<<(uint(int32(2))%32)
				v80 = v66
				v85 = l6 - v67
				for {
					v90 = v80 & int32(65535)
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
					v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 2))))
					if base.Ui32(v92) < base.Ui32(v90) {
						v94 = v90
					} else {
						v94 = v92
					}
					v98 = v85 - int32(1)
					if v98 != 0 {
						v79 = v79 + int32(4)
						v80 = v94
						v85 = v98
						continue
					} else {
						break
					}
					break
				}
				v100 = v94
			}
		} else {
			v66 = v14
			v67 = v14
			v79 = l5 + v67<<(uint(int32(2))%32)
			v80 = v66
			v85 = l6 - v67
			for {
				v90 = v80 & int32(65535)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
				v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 2))))
				if base.Ui32(v92) < base.Ui32(v90) {
					v94 = v90
				} else {
					v94 = v92
				}
				v98 = v85 - int32(1)
				if v98 != 0 {
					v79 = v79 + int32(4)
					v80 = v94
					v85 = v98
					continue
				} else {
					break
				}
				break
			}
			v100 = v94
		}
		v109 = int32(6)
		v111 = v100 & int32(65535)
		if base.Ui32(v109) <= base.Ui32(v111) {
			v114 = v109
		} else {
			v114 = v111
		}
		if v111 != 0 {
			v118 = int64(20)
		} else {
			v118 = int64(19)
		}
		v127 = base.I64_extend_i32_u(v114)
		v129 = v118
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(18522012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 8))) = v127 + v129 | v127<<(uint(int64(32))%64)
	return int32(0)
}
func F__ZNK28Type_handler_datetime_common32Column_definition_fix_attributesEP17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN17Column_definition33fix_attributes_temporal_with_timeEj(m, l1, int32(19))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK28Type_handler_datetime_common34Item_func_round_fix_length_and_decEP15Item_func_round(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v80 int64
	_ = v80
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 1))))
	if v5 == int32(0) {
		v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))))
		v10 = v8 | int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v10)
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18770004)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 284, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 == int32(0) {
			v68 = int32(6)
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
			v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 2))))
			if base.Ui32(v68) <= base.Ui32(v71) {
				v74 = v68
			} else {
				v74 = v71
			}
			v75 = base.I64_extend_i32_u(v74)
			if v71 != 0 {
				v80 = int64(20)
			} else {
				v80 = int64(19)
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v75<<(uint(int64(32))%64) | (v80 + v75)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 800, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v15)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v26 != 0 {
					v68 = int32(6)
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
					v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 2))))
					if base.Ui32(v68) <= base.Ui32(v71) {
						v74 = v68
					} else {
						v74 = v71
					}
					v75 = base.I64_extend_i32_u(v74)
					if v71 != 0 {
						v80 = int64(20)
					} else {
						v80 = int64(19)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v75<<(uint(int64(32))%64) | (v80 + v75)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
					return int32(0)
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 132, 4)))
					v32 = m.T0[v31].(func(*base.Module, int32) int64)(m, v29)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 74, 1))))
						if v35 == int32(1) {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 2))))
							v53 = v40
						} else {
							v41 = int64(6)
							if base.Ui64(v41) <= base.Ui64(v32) {
								v44 = v41
							} else {
								v44 = v32
							}
							v45 = base.I32_wrap_i64(v44)
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10, 1))))
							if v47 != 0 {
								v48 = v45
							} else {
								v48 = int32(0)
							}
							if int64(0) <= v32 {
								v51 = v45
							} else {
								v51 = v48
							}
							v53 = v51
						}
						v55 = v53 & int32(65535)
						if base.Ui32(int32(6)) <= base.Ui32(v55) {
							v58 = int32(6)
						} else {
							v58 = v55
						}
						v59 = base.I64_extend_i32_u(v58)
						if v55 != 0 {
							v64 = int64(20)
						} else {
							v64 = int64(19)
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v59<<(uint(int64(32))%64) | (v64 + v59)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZNK28Type_handler_datetime_common9Item_sendEP4ItemP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v34 int32
	_ = v34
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v8 = l3 + int32(8)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1880, 8)))
	if v11&int64(17179869184) == int64(0) {
		v16 = int32(32)
	} else {
		v16 = int32(64)
	}
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 332, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v6, v8, v16|base.I32_wrap_i64(v11)&int32(58720256))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v27 == int32(0) {
			v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4)))
			v33 = m.T0[v32].(func(*base.Module, int32, int32, int32) int32)(m, l2, v8, v30)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v39 = v33
				return v39
			}
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				v39 = v37
				return v39
			}
		}
	}
}
