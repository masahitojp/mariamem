package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK12Field_string12type_handlerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v3 != int32(1) {
		v25 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v25 != 0 {
				v29 = int32(18770372)
			} else {
				v29 = int32(18770040)
			}
			v31 = v29
			return v31
		}
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v6 == int32(0) {
			v25 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					v29 = int32(18770372)
				} else {
					v29 = int32(18770040)
				}
				v31 = v29
				return v31
			}
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 668, 4)))
			if v10&int32(1) == int32(0) {
				v25 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					if v25 != 0 {
						v29 = int32(18770372)
					} else {
						v29 = int32(18770040)
					}
					v31 = v29
					return v31
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				if base.Ui32(v15) < base.Ui32(int32(4)) {
					v25 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						if v25 != 0 {
							v29 = int32(18770372)
						} else {
							v29 = int32(18770040)
						}
						v31 = v29
						return v31
					}
				} else {
					v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 712, 1))))
					if base.Ui32(v19) < base.Ui32(int32(10)) {
						v31 = int32(18770052)
						return v31
					} else {
						v25 = F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m, l0)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							if v25 != 0 {
								v29 = int32(18770372)
							} else {
								v29 = int32(18770040)
							}
							v31 = v29
							return v31
						}
					}
				}
			}
		}
	}
}
func F__ZNK12Field_string25pack_length_from_metadataEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	if l1 == int32(0) {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		return v5
	} else {
		v9 = int32(768)
		return int32(base.Ui32(l1)>>(uint(int32(4))%32))&v9 | l1&int32(255) ^ v9
	}
}
func F__ZNK12Field_vector8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	F__ZN6String9set_asciiEPKcm(m, l1, int32(8519687), int32(6))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		F__ZN6String20append_parenthesizedEli(m, l1, int32(base.Ui32(v7)>>(uint(int32(2))%32)))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			return
		}
	}
}
