package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hash_reset(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v4 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	return
L2:
	;
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v9 == v7 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v18 = v12
	goto L4
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(8))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	m.T0[v22].(func(*base.Module, int32))(m, v21)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	return
L7:
	;
	v26 = v18 + int32(12)
	if base.Ui32(v26) < base.Ui32(v12+v4*int32(12)) {
		v18 = v26
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
func F_my_hash_sort_mb_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v124 int32
	_ = v124
	v8 = l2 + l3
	if base.Ui32(l3) < base.Ui32(int32(21)) {
		v59 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v59) <= base.Ui32(l2) {
		v80 = v59
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v12 = v8 & int32(-4)
	if base.Ui32(v12) <= base.Ui32(l2) {
		v59 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(v8) <= base.Ui32(v12) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v38 = (l2 + int32(3)) & int32(-4)
	if base.Ui32(v12) <= base.Ui32(v38) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v31 = v8
	goto L4
L6:
	;
	goto L7
L7:
	;
	v16 = v8
	goto L8
L8:
	;
	v23 = v16 - int32(1)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v24 != int32(32) {
		v59 = v16
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v31 = v23
	goto L4
L10:
	;
	if base.Ui32(v12) < base.Ui32(v23) {
		v16 = v23
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v59 = v31
	goto L1
L13:
	;
	goto L14
L14:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(1))), 0, 1))))
	if v42 != int32(32) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v59 = v31
	goto L1
L16:
	;
	goto L17
L17:
	;
	v48 = v31
	goto L18
L18:
	;
	if base.Ui32(v48) <= base.Ui32(v38) {
		v59 = v48
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v59 = v48
	goto L1
L20:
	;
	v54 = v48 - int32(4)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v55 == int32(538976288) {
		v48 = v54
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v86 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v67 = v59
	goto L24
L24:
	;
	v74 = v67 - int32(1)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v75 != int32(32) {
		v80 = v67
		goto L22
	} else {
		goto L26
	}
L25:
	;
	v80 = v74
	goto L22
L26:
	;
	if base.Ui32(l2) < base.Ui32(v74) {
		v67 = v74
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	if v80 != l2 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	m.T0[v86].(func(*base.Module, int32, int32, int32))(m, l0, l2, v80-l2)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L37
	} else {
		goto L38
	}
L31:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v94 = l2
	v95 = v91
	v96 = v90
	goto L34
L32:
	;
	goto L33
L33:
	;
	return
L34:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v101 = v96 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v101
	v110 = v99*(v96+v95&int32(63)) + v95<<(uint(int32(8))%32) ^ v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v110
	v113 = v94 + int32(1)
	if base.Ui32(v113) < base.Ui32(v80) {
		v94 = v113
		v95 = v110
		v96 = v101
		goto L34
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	goto L35
L37:
	;
	return
L38:
	;
	return
}
