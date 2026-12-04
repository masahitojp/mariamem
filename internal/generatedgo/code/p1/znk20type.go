package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK20Type_collection_inet24aggregate_for_comparisonEPK12Type_handlerS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZNK20Type_collection_inet13find_in_arrayEPK12Type_handlerS2_i(m, l0, l1, l2, int32(6))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK20Type_handler_typelib31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v83 int32
	_ = v83
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l6 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v83
L2:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L8
	} else {
		goto L17
	}
L3:
	;
	v54 = int32(0)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v20 = int32(0)
	v26 = l5
	v28 = l6
	goto L6
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
	m.T0[v33].(func(*base.Module, int32, int32))(m, v13+int32(8), v31)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v54 = v49
	goto L2
L8:
	;
	return int32(0)
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	if v38 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v53 = v28 - int32(1)
	if v53 != 0 {
		v20 = v49
		v26 = v26 + int32(4)
		v28 = v53
		goto L6
	} else {
		goto L16
	}
L11:
	;
	v49 = v20
	goto L10
L12:
	;
	goto L13
L13:
	;
	if v20 == int32(0) {
		v49 = v38
		goto L10
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(18770064)
	v47 = F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj(m, l4+int32(4), l2, l5, l6)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v83 = v47
	goto L1
L16:
	;
	goto L7
L17:
	;
	if v66 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v54
	goto L20
L19:
	;
	goto L20
L20:
	;
	v71 = F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj(m, l4+int32(4), l2, l5, l6)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L8
	} else {
		goto L21
	}
L21:
	;
	v83 = v71
	goto L1
}
