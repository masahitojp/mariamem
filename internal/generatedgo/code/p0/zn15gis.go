package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Gis_line_string14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v85 int32
	_ = v85
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v8 != int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v85 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v85
	return v85
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v13 = int32(4)
	v14 = l3 + v13
	v17 = F__ZN13Binary_string7reserveEmm(m, v14, v13, int32(512))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return v70
L4:
	;
	return int32(0)
L5:
	;
	if v17 != 0 {
		v70 = int32(1)
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v21 + int32(4)
	v25 = F_json_scan_next(m, l1)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L8
	}
L7:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v11)), 0, 4))) = v54
	v70 = int32(0)
	goto L3
L8:
	;
	if v25 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v33 = int32(0)
	goto L12
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(2)
	return int32(1)
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v36 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if v54 != 0 {
		goto L7
	} else {
		goto L26
	}
L14:
	;
	goto L13
L15:
	;
	if v36 != int32(5) {
		goto L1
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v39 = int32(1)
	v40 = F_json_read_value(m, l1)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L19
	}
L18:
	;
	v54 = v33
	goto L14
L19:
	;
	if v40 != 0 {
		v70 = v39
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v42 != int32(2) {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v45 = F__ZN9Gis_point14init_from_jsonEP16st_json_engine_tbP6String(m, l1, l1, l2, l3)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	if v45 != 0 {
		v70 = v39
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v48 = v33 + int32(1)
	v49 = F_json_scan_next(m, l1)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	if v49 == int32(0) {
		v33 = v48
		goto L12
	} else {
		goto L25
	}
L25:
	;
	v54 = v48
	goto L14
L26:
	;
	goto L11
}
