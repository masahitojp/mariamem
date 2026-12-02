package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_caseup_mb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = l1 + l2
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v15 = l1
	v18 = l3
	goto L4
L2:
	;
	v85 = l3
	goto L3
L3:
	;
	return v85 - l3
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, l0, v15, v10)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v85 = v76
	goto L3
L6:
	;
	if base.Ui32(v79) < base.Ui32(v10) {
		v15 = v79
		v18 = v76
		goto L4
	} else {
		goto L18
	}
L7:
	;
	return int32(0)
L8:
	;
	if int32(2) <= v25 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	if v32 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v68)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v70)
	v72 = int32(1)
	v76 = v18 + v72
	v79 = v15 + v72
	goto L6
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v31)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v62)
	v64 = int32(2)
	v76 = v18 + v64
	v79 = v15 + v64
	goto L6
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v31<<(uint(int32(2))%32))), 0, 4)))
	if v39 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v42<<(uint(int32(3))%32))), 0, 4)))
	if int32(256) <= v46 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v50 = int32(base.Ui32(v46) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v50)
	v54 = v18 + int32(1)
	goto L17
L16:
	;
	v54 = v18
	goto L17
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v46)
	v76 = v54 + int32(1)
	v79 = v15 + int32(2)
	goto L6
L18:
	;
	goto L5
}
func F_my_caseup_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	if base.Ui32(l2) < base.Ui32(int32(4)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l2
L2:
	;
	v13 = l1 + l2
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v16 = l1
	v18 = l3
	goto L3
L3:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(1))), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v32 = v26<<(uint(int32(16))%32) | v29<<(uint(int32(24))%32)
	if base.Ui32(int32(1114111)) < base.Ui32(v32) {
		goto L1
	} else {
		goto L5
	}
L4:
	;
	goto L1
L5:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(3))), 0, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(2))), 0, 1))))
	v44 = v37 | v40<<(uint(int32(8))%32) | v32
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if base.Ui32(v45) < base.Ui32(v44) {
		v60 = v44
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v63 = v18 + int32(4)
	if base.Ui32(l3+l4) < base.Ui32(v63) {
		goto L1
	} else {
		goto L9
	}
L7:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(base.Ui32(v44)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v53 == int32(0) {
		v60 = v44
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v37<<(uint(int32(3))%32))), 0, 4)))
	v60 = v59
	goto L6
L9:
	;
	if base.Ui32(int32(1114111)) < base.Ui32(v60) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v67)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(3))), 0, 1))) = uint8(v60)
	v75 = int32(base.Ui32(v60) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(2))), 0, 1))) = uint8(v75)
	v80 = int32(base.Ui32(v60) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(1))), 0, 1))) = uint8(v80)
	v83 = v16 + int32(4)
	if base.Ui32(v13) <= base.Ui32(v83) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if base.Ui32(v16+int32(8)) <= base.Ui32(v13) {
		v16 = v83
		v18 = v63
		goto L3
	} else {
		goto L12
	}
L12:
	;
	goto L4
}
func F_my_caseup_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	if l2 == int32(0) {
		v155 = l3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v155 - l3
L2:
	;
	v13 = l4 + l3
	v14 = l1 + l2
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v19 = l1
	v23 = l3
	goto L3
L3:
	;
	v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v30 = v28 & int32(255)
	if int32(0) <= v28 {
		v84 = v30
		v87 = int32(1)
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v155 = v147
	goto L1
L5:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(4))), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(base.Ui32(v84)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v94 != 0 {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	if base.Ui32(v28) < base.Ui32(int32(-62)) {
		v155 = v23
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if base.Ui32(v28) <= base.Ui32(int32(-33)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(2)) {
		v155 = v23
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v28) {
		v155 = v23
		goto L1
	} else {
		goto L13
	}
L11:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v45 = (v41 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v45) {
		v155 = v23
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v84 = v30<<(uint(int32(6))%32)&int32(1984) | v45
	v87 = int32(2)
	goto L5
L13:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(3)) {
		v155 = v23
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v59 {
		v155 = v23
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 1))))
	if int32(-65) < v62 {
		v155 = v23
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if base.B2i32(v28 == int32(-32))&base.B2i32(base.Ui32(v59) < base.Ui32(int32(-96))) != 0 {
		v155 = v23
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v70 = int32(63)
	v84 = v62&v70 | (v30<<(uint(int32(12))%32)&int32(61440) | v59&v70<<(uint(int32(6))%32))
	v87 = int32(3)
	goto L5
L18:
	;
	v147 = v146 + v23
	v148 = v87 + v19
	if base.Ui32(v148) < base.Ui32(v14) {
		v19 = v148
		v23 = v147
		goto L3
	} else {
		goto L32
	}
L19:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v84&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v101 = v100
	goto L21
L20:
	;
	v101 = v84
	goto L21
L21:
	;
	if base.Ui32(v101) <= base.Ui32(int32(127)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if base.Ui32(v13) <= base.Ui32(v23) {
		v155 = v23
		goto L1
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v101) <= base.Ui32(int32(2047)) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v101)
	v146 = int32(1)
	goto L18
L26:
	;
	if base.Ui32(v13) < base.Ui32(v23+int32(2)) {
		v155 = v23
		goto L1
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v101) {
		v155 = v23
		goto L1
	} else {
		goto L30
	}
L29:
	;
	v115 = v101&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))) = uint8(v115)
	v120 = int32(base.Ui32(v101)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v120)
	v146 = int32(2)
	goto L18
L30:
	;
	if base.Ui32(v13) < base.Ui32(v23+int32(3)) {
		v155 = v23
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v128 = int32(63)
	v130 = int32(128)
	v131 = v101&v128 | v130
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 1))) = uint8(v131)
	v136 = int32(base.Ui32(v101)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v136)
	v143 = int32(base.Ui32(v101)>>(uint(int32(6))%32))&v128 | v130
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))) = uint8(v143)
	v146 = int32(3)
	goto L18
L32:
	;
	goto L4
}
