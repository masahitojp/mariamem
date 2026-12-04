package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Sys_var_timestamp23on_check_access_sessionEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(1056)
	m.G0 = v6
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398336, 0, 4)))
	switch v9 {
	case 0:
		v74 = v3
		goto L1
	case 1:
		goto L4
	case 2:
		goto L3
	default:
		goto L2
	}
L1:
	;
	m.G0 = v6 + int32(1056)
	return v74
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9<<(uint(int32(2))%32)+int32(18633776))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v14
	v22 = int32(16)
	v25 = m.G0
	v27 = v25 - v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v6 + v22
	goto L7
L3:
	;
	v74 = v3
	goto L1
L4:
	;
	v74 = v3
	goto L1
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v6 + int32(32)
	F_my_error(m, int32(1290), int32(0), v6)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	v62 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v62)
	goto L5
L7:
	;
	v31 = v6 + int32(1055)
	v32 = v6 + int32(32)
	v34 = int32(8801837)
	goto L8
L8:
	;
	if v32 == v31 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v57 = v38
	goto L6
L10:
	;
	v57 = v31
	goto L6
L11:
	;
	goto L12
L12:
	;
	v38 = v32
	v40 = v34
	goto L14
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v52 + int32(4)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v56 != 0 {
		v32 = v38
		v34 = v56
		goto L8
	} else {
		goto L18
	}
L14:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v43)
	if v43 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v57 = v31
	goto L6
L16:
	;
	v47 = int32(1)
	v50 = v38 + v47
	if v50 != v31 {
		v38 = v50
		v40 = v40 + v47
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	goto L9
L19:
	;
	return int32(0)
L20:
	;
	v74 = int32(1)
	goto L1
}
func F__ZNK17sys_var_pluginvar17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZNK17sys_var_pluginvar12do_value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string(m, l0, l1, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
