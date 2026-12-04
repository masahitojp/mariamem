package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK43Type_handler_general_purpose_string_to_jsonI19Type_handler_stringL_Z19type_handler_stringEE43Column_definition_validate_check_constraintEP3THDP17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int64
	_ = v54
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v86 int64
	_ = v86
	var v91 int64
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	v4 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	if v9 != 0 {
		v114 = F__ZNK12Type_handler43Column_definition_validate_check_constraintEP3THDP17Column_definition(m, l0, l1, l2)
		mBase = m.M
		v115 = m.ExcPending
		if v115 != 0 {
			return int32(0)
		} else {
			return v114
		}
	} else {
		v10 = m.G0
		v12 = v10 - int32(32)
		m.G0 = v12
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(40))), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = v16
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v19 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v19
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v19
		v29 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, v18, l1, v12+int32(16), v12+int32(8), v12+int32(24))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			if v29 == int32(0) {
				v100 = v4
				m.G0 = v12 + int32(32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4))) = v100
				if v100 != 0 {
					v114 = F__ZNK12Type_handler43Column_definition_validate_check_constraintEP3THDP17Column_definition(m, l0, l1, l2)
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
						return int32(0)
					} else {
						return v114
					}
				} else {
					return int32(1)
				}
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v37 = F_alloc_root(m, v35, int32(264))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					m.ExcPending = 0
					m.G0 = v12
					F__ZSt9terminatev(m)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v37 == int32(0) {
						v100 = v4
						m.G0 = v12 + int32(32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4))) = v100
						if v100 != 0 {
							v114 = F__ZNK12Type_handler43Column_definition_validate_check_constraintEP3THDP17Column_definition(m, l0, l1, l2)
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
								return int32(0)
							} else {
								return v114
							}
						} else {
							return int32(1)
						}
					} else {
						v47 = F__ZN4ItemC2EP3THD(m, v37, l1)
						mBase = m.M
						v48 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 96, 4))) = v48
						v50 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 80, 4))) = v50
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 112, 1))) = uint8(v48)
						v54 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 104, 8))) = v54
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 88, 4))) = v29
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 120, 8))) = v54
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16362360)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 4))) = v47 + int32(88)
						v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 2))))
						v66 = v64 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 2))) = uint16(v66)
						v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 70, 2))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = int32(18522012)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16363304)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 70, 2))) = uint16(v68)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 132, 4))) = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 128, 4))) = int32(16717148)
						v80, v80__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v47, int32(136), v80, v80__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 152, 2))) = uint16(v50)
						v86 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16716248)
						v91 = v86 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v91)>>(uint(int64(32))%64))) != 0 {
							v96 = int32(-1)
						} else {
							v96 = base.I32_wrap_i64(v91)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v96
						v98 = F__Z22add_virtual_expressionP3THDP4Item(m, l1, v47)
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
							return int32(0)
						} else {
							v100 = v98
							m.G0 = v12 + int32(32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4))) = v100
							if v100 != 0 {
								v114 = F__ZNK12Type_handler43Column_definition_validate_check_constraintEP3THDP17Column_definition(m, l0, l1, l2)
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									return int32(0)
								} else {
									return v114
								}
							} else {
								return int32(1)
							}
						}
					}
				}
			}
		}
	}
}
