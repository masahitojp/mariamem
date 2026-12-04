package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	v9 = m.G0
	v11 = v9 - int32(400)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))) = uint8(v15)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v20 = v11 + int32(13)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L5
L3:
	;
	v49 = v11 + int32(12)
	v52 = v44 + (v49 ^ int32(-1))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))) = uint16(v52)
	goto L14
L4:
	;
	goto L3
L5:
	;
	v24 = v20
	v25 = v21
	v26 = int32(192)
	goto L8
L7:
	;
	v42 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v42)
	v44 = v33
	goto L4
L8:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v28)
	if v28 == int32(0) {
		v44 = v24
		goto L4
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	v32 = int32(1)
	v33 = v24 + v32
	v37 = v26 - v32
	if v37 != 0 {
		v24 = v33
		v25 = v25 + v32
		v26 = v37
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v86 = int32(1)
	v87 = v81 - v49 + v86
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))) = uint16(v87)
	v94 = F_my_hash_sort(m, int32(18521900), v20, v87&int32(65535)-v86)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L1
	} else {
		goto L21
	}
L13:
	;
	goto L12
L14:
	;
	v61 = v49 + v52&int32(65535) + int32(2)
	v62 = v18
	v63 = int32(192)
	goto L17
L16:
	;
	v79 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v79)
	v81 = v70
	goto L13
L17:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v65)
	if v65 == int32(0) {
		v81 = v61
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	v69 = int32(1)
	v70 = v61 + v69
	v74 = v63 - v69
	if v74 != 0 {
		v61 = v70
		v62 = v62 + v69
		v63 = v74
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v94
	v100 = F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST(m, l1, l2, v11+int32(4), l0, int32(0))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v104
	m.G0 = v11 + int32(400)
	return
}
