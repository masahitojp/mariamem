package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z7key_cmpP16st_key_part_infoPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v13 = l0
	v14 = l1
	goto L7
L4:
	;
	if v22&int32(128) != 0 {
		goto L36
	} else {
		goto L37
	}
L5:
	;
	if v22&int32(128) != 0 {
		goto L33
	} else {
		goto L34
	}
L6:
	;
	if v22&int32(128) != 0 {
		goto L30
	} else {
		goto L31
	}
L7:
	;
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 2))))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(27))), 0, 1))))
	if v28 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	return int32(0)
L9:
	;
	v74 = v68 + v69
	if base.Ui32(v74) < base.Ui32(l1+l2) {
		v13 = v13 + int32(28)
		v14 = v74
		goto L7
	} else {
		goto L29
	}
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	if v30 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v52 = v14
	v53 = v25
	goto L12
L12:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(12))), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 288, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32, int32, int32) int32)(m, v56, v52, v59)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if v37 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 102, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v36 = v31 & v32
	goto L13
L15:
	;
	goto L16
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 506, 1))))
	v36 = v35
	goto L13
L17:
	;
	if v36&int32(255) != 0 {
		v68 = v14
		v69 = v25
		goto L9
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if v36&int32(255) != 0 {
		goto L6
	} else {
		goto L24
	}
L20:
	;
	if v22&int32(128) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v44 = int32(-1)
	goto L23
L22:
	;
	v44 = int32(1)
	goto L23
L23:
	;
	return v44
L24:
	;
	v48 = int32(1)
	v52 = v14 + v48
	v53 = v25 - v48
	goto L12
L25:
	;
	return int32(0)
L26:
	;
	if v62 < int32(0) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	if v62 != 0 {
		goto L4
	} else {
		goto L28
	}
L28:
	;
	v68 = v52
	v69 = v53
	goto L9
L29:
	;
	goto L8
L30:
	;
	v82 = int32(1)
	goto L32
L31:
	;
	v82 = int32(-1)
	goto L32
L32:
	;
	return v82
L33:
	;
	v88 = int32(1)
	goto L35
L34:
	;
	v88 = int32(-1)
	goto L35
L35:
	;
	return v88
L36:
	;
	v94 = int32(-1)
	goto L38
L37:
	;
	v94 = int32(1)
	goto L38
L38:
	;
	return v94
}
func F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, v4, v5, v6, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
