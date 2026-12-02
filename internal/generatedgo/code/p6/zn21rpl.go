package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21rpl_binlog_state_base13is_before_posEP22slave_connection_state(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v118
L2:
	;
	v18 = v3
	goto L5
L3:
	;
	goto L4
L4:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v74 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v18) < base.Ui32(v27) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L4
L7:
	;
	v61 = v18 + int32(1)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v61) < base.Ui32(v62) {
		v18 = v61
		goto L5
	} else {
		goto L20
	}
L8:
	;
	v36 = F_my_hash_search(m, l0, v34, int32(4))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v18*int32(12))), 8, 4)))
	v34 = v33
	goto L11
L10:
	;
	v34 = int32(0)
	goto L11
L11:
	;
	goto L8
L12:
	;
	return int32(0)
L13:
	;
	if v36 == int32(0) {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	v42 = int32(4)
	v47 = F_my_hash_search(m, v36+v42, v34+v42, v42)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	if v47 == int32(0) {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8)))
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8)))
	if base.Ui64(v52) < base.Ui64(v51) {
		v118 = v3
		goto L1
	} else {
		goto L17
	}
L17:
	;
	if v51 != v52 {
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 68, 4)))
	if v47 != v55 {
		v118 = v3
		goto L1
	} else {
		goto L19
	}
L19:
	;
	goto L7
L20:
	;
	goto L6
L21:
	;
	v118 = int32(1)
	goto L1
L22:
	;
	goto L23
L23:
	;
	v81 = int32(0)
	goto L24
L24:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v81) < base.Ui32(v90) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v118 = v109
	goto L1
L26:
	;
	v109 = int32(1)
	v111 = v81 + v109
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v111) < base.Ui32(v112) {
		v81 = v111
		goto L24
	} else {
		goto L34
	}
L27:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
	if v98 == int32(0) {
		goto L26
	} else {
		goto L31
	}
L28:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v81*int32(12))), 8, 4)))
	v97 = v96
	goto L30
L29:
	;
	v97 = int32(0)
	goto L30
L30:
	;
	goto L27
L31:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v101
	v106 = F_my_hash_search(m, l1, v13+int32(12), int32(4))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L12
	} else {
		goto L32
	}
L32:
	;
	if v106 != 0 {
		goto L26
	} else {
		goto L33
	}
L33:
	;
	v118 = int32(0)
	goto L1
L34:
	;
	goto L25
}
func F__ZN21rpl_binlog_state_base4freeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v6 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v8 = int32(0)
	goto L7
L5:
	;
	goto L6
L6:
	;
	F_my_hash_reset(m, l0)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L13
	} else {
		goto L16
	}
L7:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v8) < base.Ui32(v10) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	F_my_hash_free(m, v17+int32(4))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v8*int32(12))), 8, 4)))
	v17 = v16
	goto L12
L11:
	;
	v17 = int32(0)
	goto L12
L12:
	;
	goto L9
L13:
	;
	return
L14:
	;
	v23 = v8 + int32(1)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v23) < base.Ui32(v24) {
		v8 = v23
		goto L7
	} else {
		goto L15
	}
L15:
	;
	goto L8
L16:
	;
	F_my_hash_free(m, l0)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	goto L3
}
