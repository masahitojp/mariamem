package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK21Gis_multi_line_string10geometry_nEjP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	v8 = int32(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = v9 + int32(4)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v12) < base.Ui32(v11) {
		v73 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v73
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if base.Ui32(v14) <= base.Ui32(l1-int32(1)) {
		v73 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = v9 + int32(13)
	if base.Ui32(v12) < base.Ui32(v19) {
		v73 = v8
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v22 = l1
	v24 = v19
	v25 = v11
	goto L5
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 5, 4)))
	if base.Ui32(int32(base.Ui32(v12-v24)>>(uint(int32(4))%32))) < base.Ui32(v28) {
		v73 = v8
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v44 = v43 + v36
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v45) < base.Ui32(v44) {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v36 = v28<<(uint(int32(4))%32) | int32(9)
	v38 = v22 - int32(1)
	if v38 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v39 = v36 + v25
	v41 = v39 + int32(9)
	if base.Ui32(v41) <= base.Ui32(v12) {
		v22 = v38
		v24 = v41
		v25 = v39
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L6
L11:
	;
	v73 = v8
	goto L1
L12:
	;
	v51 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(4), v44+int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v60 = v43
	goto L14
L14:
	;
	if v36 != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	return int32(0)
L16:
	;
	if v51 != 0 {
		v73 = v8
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v57 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v44)), 0, 1))) = uint8(v57)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v60 = v59
	goto L14
L18:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	base.MemoryCopy(m, v61+v60, v25, v36)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v64 + v36
	v73 = int32(0)
	goto L1
}
func F__ZNK21Gis_multi_line_string14get_class_infoEv(m *base.Module, l0 int32) int32 {
	return int32(18561328)
}
func F__ZNK21Gis_multi_line_string7get_mbrEP3MBRPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 float64
	_ = v49
	var v50 float64
	_ = v50
	var v51 float64
	_ = v51
	var v52 float64
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 float64
	_ = v61
	var v62 float64
	_ = v62
	var v63 float64
	_ = v63
	var v64 float64
	_ = v64
	var v70 float64
	_ = v70
	var v71 float64
	_ = v71
	var v74 float64
	_ = v74
	var v77 float64
	_ = v77
	var v80 float64
	_ = v80
	var v83 float64
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v134 int32
	_ = v134
	v16 = int32(1)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v19 = v17 + int32(4)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v20) < base.Ui32(v19) {
		v134 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v134
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v26 = v19
	v36 = v22
	goto L6
L4:
	;
	v108 = v19
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v108
	v134 = int32(0)
	goto L1
L6:
	;
	v39 = v26 + int32(9)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v40) < base.Ui32(v39) {
		v134 = v16
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v108 = v91
	goto L5
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 5, 4)))
	if base.Ui32(int32(base.Ui32(v40-v39)>>(uint(int32(4))%32))) < base.Ui32(v42) {
		v134 = v16
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if v42 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v104 = v36 - int32(1)
	if v104 != 0 {
		v26 = v91
		v36 = v104
		goto L6
	} else {
		goto L29
	}
L11:
	;
	v91 = v39
	goto L10
L12:
	;
	goto L13
L13:
	;
	v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v50 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v51 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v56 = v39
	v58 = v42
	v61 = v49
	v62 = v50
	v63 = v51
	v64 = v52
	goto L14
L14:
	;
	v70 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(8))), 0, 8)))
	v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
	if base.F64_gt(v64, v71) != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v91 = v85
	goto L10
L16:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v71
	v74 = v71
	goto L18
L17:
	;
	v74 = v64
	goto L18
L18:
	;
	if base.F64_gt(v71, v63) != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v71
	v77 = v71
	goto L21
L20:
	;
	v77 = v63
	goto L21
L21:
	;
	if base.F64_lt(v70, v62) != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v70
	v80 = v70
	goto L24
L23:
	;
	v80 = v62
	goto L24
L24:
	;
	if base.F64_gt(v70, v61) != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v70
	v83 = v70
	goto L27
L26:
	;
	v83 = v61
	goto L27
L27:
	;
	v85 = v56 + int32(16)
	v87 = v58 - int32(1)
	if v87 != 0 {
		v56 = v85
		v58 = v87
		v61 = v83
		v62 = v80
		v63 = v77
		v64 = v74
		goto L14
	} else {
		goto L28
	}
L28:
	;
	goto L15
L29:
	;
	goto L7
}
