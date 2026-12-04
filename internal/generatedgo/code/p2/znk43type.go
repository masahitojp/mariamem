package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK43Type_handler_general_purpose_string_to_jsonI19Type_handler_stringL_Z19type_handler_stringEE31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v8 = F__ZNK26Type_handler_string_result31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m, l0, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v15 == int32(18770124) {
				v34 = int32(18770432)
			} else {
				if v15 == int32(18770064) {
					v34 = int32(18770384)
				} else {
					if v15 == int32(18770136) {
						v34 = int32(18770408)
					} else {
						if v15 == int32(18770100) {
							v34 = int32(18770396)
						} else {
							if v15 == int32(18770112) {
								v34 = int32(18770420)
							} else {
								if v15 == int32(18770040) {
									v33 = int32(18770372)
								} else {
									v33 = v15
								}
								v34 = v33
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v34
		} else {
		}
		return v8
	}
}
func F__ZNK43Type_handler_general_purpose_string_to_jsonI22Type_handler_tiny_blobL_Z22type_handler_tiny_blobEE17type_handler_baseEv(m *base.Module, l0 int32) int32 {
	return int32(18770100)
}
