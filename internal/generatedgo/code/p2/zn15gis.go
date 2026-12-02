package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Gis_line_string13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	v6 = int32(0)
	if base.Ui32(l2) < base.Ui32(int32(4)) {
		v77 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v77
L2:
	;
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v24 == int32(0) {
		v77 = v6
		goto L1
	} else {
		goto L7
	}
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = v11
	goto L3
L5:
	;
	goto L6
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = int32(8)
	v24 = int32(base.Ui32((v12^base.I32_rotr(v12, int32(16)))&int32(-16711936))>>(uint(v18)%32)) ^ base.I32_rotr(v12, v18)
	goto L3
L7:
	;
	v27 = int32(4)
	if base.Ui32(int32(base.Ui32(l2-v27)>>(uint(v27)%32))) < base.Ui32(v24) {
		v77 = v6
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v32 = int32(4)
	v35 = v24<<(uint(v32)%32) | v32
	if base.Ui32(l2) < base.Ui32(v35) {
		v77 = v6
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v40 = v39 + v35
	v43 = F__ZN13Binary_string11realloc_rawEm(m, l4+int32(4), v40+int32(1))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v43 != 0 {
		v77 = v6
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v40)), 0, 1))) = uint8(v49)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v52)), 0, 4))) = v24
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v56 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v55 + v56
	v64 = l1 + v56
	goto L13
L13:
	;
	v70 = F__ZN9Gis_point13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m, v64, v64, int32(16), l3, l4)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L10
	} else {
		goto L15
	}
L14:
	;
	v77 = v35
	goto L1
L15:
	;
	if v70 == int32(0) {
		v77 = v6
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v75 = v64 + int32(16)
	if base.Ui32(v75) < base.Ui32(l1+v35) {
		v64 = v75
		goto L13
	} else {
		goto L17
	}
L17:
	;
	goto L14
}
func F__ZN15Gis_multi_point13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	v6 = int32(0)
	if base.Ui32(l2) < base.Ui32(int32(4)) {
		v97 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v97
L2:
	;
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if base.Ui32(int32(204522251)) < base.Ui32(v23) {
		v97 = v6
		goto L1
	} else {
		goto L7
	}
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = v10
	goto L3
L5:
	;
	goto L6
L6:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = int32(8)
	v23 = int32(base.Ui32((v11^base.I32_rotr(v11, int32(16)))&int32(-16711936))>>(uint(v17)%32)) ^ base.I32_rotr(v11, v17)
	goto L3
L7:
	;
	v29 = v23*int32(21) + int32(4)
	if base.Ui32(l2) < base.Ui32(v29) {
		v97 = v6
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v34 = v33 + v29
	v37 = F__ZN13Binary_string11realloc_rawEm(m, l4+int32(4), v34+int32(1))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v37 != 0 {
		v97 = v6
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v34)), 0, 1))) = uint8(v43)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v46)), 0, 4))) = v23
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v49 + int32(4)
	if v23 == v43 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return v29
L13:
	;
	goto L14
L14:
	;
	v61 = l1 + int32(4)
	goto L15
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v66 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v65 + v66
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v69)), 0, 1))) = uint8(v66)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v74)), 0, 4))) = v66
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v78 + int32(4)
	v82 = int32(0)
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if base.Ui32(v66) < base.Ui32(v83) {
		v97 = v82
		goto L1
	} else {
		goto L17
	}
L16:
	;
	return v29
L17:
	;
	v89 = F__ZN9Gis_point13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m, l4, v61+int32(5), int32(16), v83, l4)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	if v89 == int32(0) {
		v97 = v82
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v94 = v61 + int32(21)
	if base.Ui32(v94) < base.Ui32(l1+v29) {
		v61 = v94
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
}
