package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_casedn_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	if base.Ui32(l2) < base.Ui32(int32(2)) {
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
	v18 = l1
	v20 = l3
	goto L3
L3:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(1))), 0, 1))))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v30<<(uint(int32(2))%32))), 0, 4)))
	if v34 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L1
L5:
	;
	v46 = v20 + int32(2)
	if base.Ui32(l3+l4) < base.Ui32(v46) {
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v44 = v30<<(uint(int32(8))%32) | v28
	goto L5
L7:
	;
	goto L8
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v28<<(uint(int32(3))%32))), 4, 4)))
	v44 = v43
	goto L5
L9:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v44) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v50 = int32(8)
	v56 = v44<<(uint(v50)%32) | int32(base.Ui32(v44&int32(65280))>>(uint(v50)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))) = uint16(v56)
	v59 = v18 + int32(2)
	if base.Ui32(v13) <= base.Ui32(v59) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if base.Ui32(v18+int32(4)) <= base.Ui32(v13) {
		v18 = v59
		v20 = v46
		goto L3
	} else {
		goto L12
	}
L12:
	;
	goto L4
}
func F_my_casedn_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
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
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v37<<(uint(int32(3))%32))), 4, 4)))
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
	v74 = int32(8)
	v75 = int32(base.Ui32(v60) >> (uint(v74) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(2))), 0, 1))) = uint8(v75)
	v80 = int32(base.Ui32(v60) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(1))), 0, 1))) = uint8(v80)
	if base.Ui32(v16+v74) <= base.Ui32(l1+l2) {
		v16 = v16 + int32(4)
		v18 = v63
		goto L3
	} else {
		goto L11
	}
L11:
	;
	goto L4
}
