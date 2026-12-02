package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK22Type_handler_composite16make_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v10 int32
	_ = v10
	F_abort(m)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNK22Type_handler_long_blob10field_typeEv(m *base.Module, l0 int32) int32 {
	return int32(251)
}
func F__ZNK22Type_handler_timestamp25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int64
	_ = v74
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v108 int32
	_ = v108
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v143 int64
	_ = v143
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v177 int32
	_ = v177
	v12 = m.G0
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v17 != 0 {
		v18 = int32(1) << (uint(v14) % 32)
	} else {
		v18 = int32(0)
	}
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 8)))
	if base.Ui64(int64(20)) <= base.Ui64(v21) {
		v26 = base.I32_wrap_i64(v21) - int32(20)
		if v26&int32(65535) != 0 {
			v42 = F_alloc_root(m, l2, int32(144))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				m.ExcPending = 0
				m.G0 = v12
				F__ZSt9terminatev(m)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v42 == int32(0) {
					return int32(0)
				} else {
					if base.Ui32(int32(30)) < base.Ui32(v26&int32(65535)) {
						v59 = int32(6)
					} else {
						v59 = v26
					}
					v65 = v18 & int32(255)
					v66 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v66
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v17
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v20
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(16038456)
					v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 8))) = v74
					v76, v76__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v42, int32(40), v76, v76__h)
					base.Simd_p_v128_store(m, v42, int32(56), v76, v76__h)
					base.Simd_p_v128_store(m, v42, int32(72), v76, v76__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 103, 1))) = uint8(v66)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 102, 1))) = uint8(v65)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 92, 4))) = (v59 + int32(20)) & int32(65535)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 89, 1))) = uint8(v66)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 1))) = uint8(v19)
					base.Simd_p_v128_store(m, v42, int32(116), v76, v76__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 132, 4))) = v66
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 112, 4))) = v66
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 104, 8))) = int64(4607182418800017408)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 100, 2))) = uint16(v66)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v66
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = int32(8951523)
					v108 = base.B2i32(v17 == v66)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 96, 4))) = v108 | int32(160)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(16944712)
					if v19 == v66 {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 96, 4))) = v108 | int32(1184)
						if v19 == int32(21) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 96, 4))) = v108 | int32(9376)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(16047280)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 136, 2))) = uint16(v59)
					return v42
				}
			}
		} else {
			v31 = F_alloc_root(m, l2, int32(136))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				m.ExcPending = 0
				m.G0 = v12
				F__ZSt9terminatev(m)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v31 == int32(0) {
					return int32(0)
				} else {
					v134 = v18 & int32(255)
					v135 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v135
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))) = v17
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v20
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16038456)
					v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 8))) = v143
					v145, v145__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v31, int32(40), v145, v145__h)
					base.Simd_p_v128_store(m, v31, int32(56), v145, v145__h)
					base.Simd_p_v128_store(m, v31, int32(72), v145, v145__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 103, 1))) = uint8(v135)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 102, 1))) = uint8(v134)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 92, 4))) = int32(19)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 89, 1))) = uint8(v135)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 1))) = uint8(v19)
					base.Simd_p_v128_store(m, v31, int32(116), v145, v145__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4))) = v135
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4))) = v135
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 8))) = int64(4607182418800017408)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 100, 2))) = uint16(v135)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4))) = v135
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4))) = int32(8951523)
					v177 = base.B2i32(v17 == v135)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4))) = v177 | int32(160)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16944712)
					if v19 == v135 {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4))) = v177 | int32(1184)
						if v19 == int32(21) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4))) = v177 | int32(9376)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16046612)
					return v31
				}
			}
		}
	} else {
		v31 = F_alloc_root(m, l2, int32(136))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			m.ExcPending = 0
			m.G0 = v12
			F__ZSt9terminatev(m)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v31 == int32(0) {
				return int32(0)
			} else {
				v134 = v18 & int32(255)
				v135 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v135
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))) = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16038456)
				v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 8))) = v143
				v145, v145__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v31, int32(40), v145, v145__h)
				base.Simd_p_v128_store(m, v31, int32(56), v145, v145__h)
				base.Simd_p_v128_store(m, v31, int32(72), v145, v145__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 103, 1))) = uint8(v135)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 102, 1))) = uint8(v134)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 92, 4))) = int32(19)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 89, 1))) = uint8(v135)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 1))) = uint8(v19)
				base.Simd_p_v128_store(m, v31, int32(116), v145, v145__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4))) = v135
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4))) = v135
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 100, 2))) = uint16(v135)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4))) = v135
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4))) = int32(8951523)
				v177 = base.B2i32(v17 == v135)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4))) = v177 | int32(160)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16944712)
				if v19 == v135 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4))) = v177 | int32(1184)
					if v19 == int32(21) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4))) = v177 | int32(9376)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16046612)
				return v31
			}
		}
	}
}
