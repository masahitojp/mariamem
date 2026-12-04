package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_casedn_str_8bit(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522056, 0, 4)))
	v9 = int32(0)
	for {
		v11 = l0 + v9
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v12)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v14)
		if v14 != 0 {
			v9 = v9 + int32(1)
			continue
		} else {
			break
		}
		break
	}
	return
}
func F_my_casedn_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v84&int32(255)<<(uint(int32(3))%32))), 4, 4)))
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
