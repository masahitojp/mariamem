package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Json_schema_max_prop8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v73 float64
	_ = v73
	var v74 float64
	_ = v74
	var v79 int32
	_ = v79
	v8 = m.G0
	v10 = v8 - int32(112)
	m.G0 = v10
	base.MemoryCopy(m, v10+int32(8), l1, int32(104))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	if v17 != int32(1) {
		v79 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(112)
	return v79
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v23 = F_json_scan_next(m, v10+int32(8))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v73 = float64(0)
	goto L7
L6:
	;
	v32 = int32(0)
	goto L8
L7:
	;
	v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v79 = base.F64_gt(v73, v74)
	goto L1
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if v20 <= v35 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v73 = base.F64_convert_i32_u(v64)
	goto L7
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	if v37 != int32(1) {
		v56 = v32
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v64 = v32
	goto L12
L12:
	;
	goto L9
L13:
	;
	v59 = F_json_scan_next(m, v10+int32(8))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L3
	} else {
		goto L20
	}
L14:
	;
	v40 = int32(1)
	v43 = F_json_read_value(m, v10+int32(8))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	if v43 != 0 {
		v79 = v40
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v46 = v32 + int32(1)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	if int32(2) < v47 {
		v56 = v46
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 4)))
	v53 = F_json_skip_to_level(m, v10+int32(8), v52)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	if v53 != 0 {
		v79 = v40
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v56 = v46
	goto L13
L20:
	;
	if v59 == int32(0) {
		v32 = v56
		goto L8
	} else {
		goto L21
	}
L21:
	;
	v64 = v56
	goto L12
}
