package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Gis_read_stream17check_next_symbolEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v51 int64
	_ = v51
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	v2 = l1
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v14) <= base.Ui32(v13) {
		v39 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v39) < base.Ui32(v14) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v18 = v13
	goto L3
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v26)), 1, 1))))
	if v28&int32(8) == int32(0) {
		v39 = v18
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v39 = v34
	goto L1
L5:
	;
	v34 = v18 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v34
	if v34 != v14 {
		v18 = v34
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	m.G0 = v11 + int32(32)
	return v78
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v39 + int32(1)
	v78 = int32(0)
	goto L7
L9:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v46 == v2&int32(255) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8674472, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v51
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8674477, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 5, 8))) = v54
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 1))) = uint8(v2)
	v57 = int32(1)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414688, 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v61 = F_strlen(m, v11)
	mBase = m.M
	v63 = v61 + v57
	v65 = F_my_realloc(m, v60, v63, int32(64))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L11
L13:
	;
	return int32(0)
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v65
	if v63 == int32(0) {
		v78 = v57
		goto L7
	} else {
		goto L15
	}
L15:
	;
	base.MemoryCopy(m, v65, v11, v63)
	v78 = v57
	goto L7
}
