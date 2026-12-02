package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hash_replace(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v4 != int32(-1) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v4*int32(12))), 8, 4))) = l2
	} else {
	}
	return
}
func F_my_hash_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if l2 != 0 {
		v13 = l2
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v13 = v12
	}
	v14 = m.T0[v10].(func(*base.Module, int32, int32, int32) int32)(m, v11, l1, v13)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v20 = F_my_hash_first_from_hash_value(m, l0, v14, l1, l2, v8+int32(12))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(16)
			return v20
		}
	}
}
func F_my_hash_sort_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	if l3 < int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v13 = l3
	goto L3
L3:
	;
	v17 = l2 + v13
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(1))), 0, 1))))
	if v20 != int32(32) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v37 = l2
	goto L9
L5:
	;
	goto L4
L6:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(2))), 0, 1))))
	if v25 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if base.B2i32(v13 < int32(4)) == int32(0) {
		v13 = v13 - int32(2)
		goto L3
	} else {
		goto L8
	}
L8:
	;
	goto L1
L9:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(1))), 0, 1))))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(8))), 0, 4)))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v46<<(uint(int32(2))%32))), 0, 4)))
	if v50 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L1
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v61 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	v60 = v46<<(uint(int32(8))%32) | v44
	goto L11
L13:
	;
	goto L14
L14:
	;
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v44<<(uint(int32(1))%32))), 0, 2))))
	v60 = v59
	goto L11
L15:
	;
	v111 = v37 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v111) {
		goto L1
	} else {
		goto L25
	}
L16:
	;
	m.T0[v86].(func(*base.Module, int32, int32))(m, l0, v85)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L21
	} else {
		goto L24
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v92 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v89&int32(63)+v92)*v90 + v89<<(uint(int32(8))%32) ^ v89
	goto L15
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v72 = int32(8)
	v89 = (v64+v65&int32(63))*(v60&int32(255)) + v65<<(uint(v72)%32) ^ v65
	v90 = int32(base.Ui32(v60) >> (uint(v72) % 32))
	v92 = v64 + int32(3)
	goto L17
L19:
	;
	goto L20
L20:
	;
	m.T0[v61].(func(*base.Module, int32, int32))(m, l0, v60&int32(255))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	return
L22:
	;
	v85 = int32(base.Ui32(v60) >> (uint(int32(8)) % 32))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v86 != 0 {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v89 = v87
	v90 = v85
	v92 = v88
	goto L17
L24:
	;
	goto L15
L25:
	;
	if base.Ui32(v37+int32(4)) <= base.Ui32(v17) {
		v37 = v111
		goto L9
	} else {
		goto L26
	}
L26:
	;
	goto L10
}
func F_my_hash_sort_utf8mb3_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v153 int32
	_ = v153
	if l3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v11 = l2 + l3
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v15 = l2
	goto L3
L3:
	;
	v21 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v23 = v21 & int32(255)
	if int32(0) <= v21 {
		v77 = v23
		v80 = int32(1)
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if base.Ui32(v82) < base.Ui32(v77) {
		v100 = int32(65533)
		goto L18
	} else {
		goto L19
	}
L6:
	;
	if base.Ui32(v21) < base.Ui32(int32(-62)) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if base.Ui32(v21) <= base.Ui32(int32(-33)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if base.Ui32(v11) < base.Ui32(v15+int32(2)) {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v21) {
		goto L1
	} else {
		goto L13
	}
L11:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	v38 = (v34 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v38) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v77 = v23<<(uint(int32(6))%32)&int32(1984) | v38
	v80 = int32(2)
	goto L5
L13:
	;
	if base.Ui32(v11) < base.Ui32(v15+int32(3)) {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if int32(-65) < v52 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 1))))
	if int32(-65) < v55 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if base.B2i32(v21 == int32(-32))&base.B2i32(base.Ui32(v52) < base.Ui32(int32(-96))) != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v63 = int32(63)
	v77 = v55&v63 | (v23<<(uint(int32(12))%32)&int32(61440) | v52&v63<<(uint(int32(6))%32))
	v80 = int32(3)
	goto L5
L18:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v101 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(base.Ui32(v77)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v90 == int32(0) {
		v100 = v77
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v77&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v100 = v98
	goto L18
L21:
	;
	v153 = v15 + v80
	if base.Ui32(v153) < base.Ui32(v11) {
		v15 = v153
		goto L3
	} else {
		goto L30
	}
L22:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v136 + int32(3)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v136+v140&int32(63))*v134 + v140<<(uint(int32(8))%32) ^ v140
	goto L21
L23:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v104 + int32(3)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v115 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v104+v108&int32(63))*(v100&int32(255)) + v108<<(uint(v115)%32) ^ v108
	v134 = int32(base.Ui32(v100) >> (uint(v115) % 32))
	goto L22
L24:
	;
	goto L25
L25:
	;
	m.T0[v101].(func(*base.Module, int32, int32))(m, l0, v100&int32(255))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	return
L27:
	;
	v127 = int32(base.Ui32(v100) >> (uint(int32(8)) % 32))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v128 == int32(0) {
		v134 = v127
		goto L22
	} else {
		goto L28
	}
L28:
	;
	m.T0[v128].(func(*base.Module, int32, int32))(m, l0, v127)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L21
L30:
	;
	goto L4
}
