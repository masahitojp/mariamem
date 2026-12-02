package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	v8 = l0
	v10 = l2
	goto L2
L1:
	;
	return v79
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4)))
	if v15 != v16 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v79 = int32(0)
	goto L1
L4:
	;
	v27 = (v16 ^ int32(-1) + v15) << (uint(int32(2)) % 32)
	v30 = v16 - v15
	goto L7
L5:
	;
	goto L6
L6:
	;
	if v10&int32(1) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v27)), 0, 4)))
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
	v37 = int64(32)
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v35), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(v37)%64))), base.I32_wrap_i64(v40), base.I32_wrap_i64(int64(base.Ui64(v40)>>(uint(v37)%64))), int32(0))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	return int32(0)
L10:
	;
	if v49 == int32(0) {
		v79 = v34
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v58 = v30 + int32(1)
	if v58 != 0 {
		v27 = v27 - int32(4)
		v30 = v58
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L8
L13:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
	if v71 != 0 {
		v8 = v71
		v10 = int32(0)
		goto L2
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	goto L3
L16:
	;
	goto L15
}
func F__ZNK11sp_pcontext23check_duplicate_handlerEPK18sp_condition_value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v93 int32
	_ = v93
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v93
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v13 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v93 = int32(0)
	goto L1
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v13<<(uint(int32(2))%32))), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v27 = v23
	goto L7
L6:
	;
	goto L4
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v32 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v78 = v13 + int32(1)
	if v78 != v9 {
		v13 = v78
		goto L5
	} else {
		goto L29
	}
L9:
	;
	v33 = int32(1)
	if v32 == l1 {
		v93 = v33
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	if v35 != v36 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v27 = v76
	goto L7
L14:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v38&int32(1) != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 1))))
	if v41 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	switch v35 {
	case 0:
		goto L18
	case 1:
		goto L17
	default:
		v93 = v33
		goto L1
	}
L17:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v48 == int32(0) {
		v71 = v47
		v72 = v48
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	if v42 != v43 {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v93 = v33
	goto L1
L20:
	;
	if v72-v71 == int32(0) {
		v93 = v33
		goto L1
	} else {
		goto L28
	}
L21:
	;
	goto L20
L22:
	;
	if v47 != v48 {
		v71 = v47
		v72 = v48
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v52 = int32(1)
	v56 = l1 + v52
	v57 = v32 + v52
	goto L24
L24:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v61 == int32(0) {
		v71 = v60
		v72 = v61
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v71 = v60
	v72 = v61
	goto L21
L26:
	;
	v64 = int32(1)
	if v60 == v61 {
		v56 = v56 + v64
		v57 = v57 + v64
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	goto L13
L29:
	;
	goto L6
}
