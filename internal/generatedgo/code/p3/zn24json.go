package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN24Json_schema_prefix_items8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	base.MemoryCopy(m, v11+int32(8), l1, int32(104))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	if v19 != int32(2) {
		v92 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(112)
	return v92
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if base.Ui32(v23) <= base.Ui32(v22) {
		v92 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v31 = l0 + int32(32)
	goto L4
L4:
	;
	v37 = F_json_scan_next(m, v11+int32(8))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v92 = int32(0)
	goto L1
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	if v37 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	if v41 < v13 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v43 = int32(1)
	v46 = F_json_read_value(m, v11+int32(8))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	if v46 != 0 {
		v92 = v43
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v50 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if base.Ui32(v83) < base.Ui32(v84) {
		v31 = v49
		goto L4
	} else {
		goto L27
	}
L14:
	;
	v55 = int32(0)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v11+int32(8), l2, v55, v55)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v11+int32(8), l2, v50)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L7
	} else {
		goto L22
	}
L17:
	;
	if v58 != 0 {
		v92 = v43
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	if int32(2) < v60 {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	v66 = F_json_skip_to_level(m, v11+int32(8), v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	if v66 == int32(0) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v92 = v43
	goto L1
L22:
	;
	if v73 != 0 {
		v92 = v43
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	if int32(2) < v75 {
		goto L13
	} else {
		goto L24
	}
L24:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	v81 = F_json_skip_to_level(m, v11+int32(8), v80)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	if v81 != 0 {
		v92 = v43
		goto L1
	} else {
		goto L26
	}
L26:
	;
	goto L13
L27:
	;
	goto L6
}
