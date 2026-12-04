package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK15Gis_line_string15get_data_as_wktEP6StringPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v48 float64
	_ = v48
	var v49 float64
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v10 + int32(4)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) < base.Ui32(v12) {
		v83 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v83
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v15 == int32(0) {
		v83 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(int32(base.Ui32(v13-v12)>>(uint(int32(4))%32))) < base.Ui32(v15) {
		v83 = v9
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = l1 + int32(4)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v27 = v24 + v15*int32(71)
	v30 = F__ZN13Binary_string11realloc_rawEm(m, v23, v27+int32(1))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v30 != 0 {
		v83 = v9
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v27)), 0, 1))) = uint8(v36)
	v38 = v15
	v41 = v12
	goto L8
L8:
	;
	v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(8))), 0, 8)))
	v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
	F__ZN13Binary_string9qs_appendEd(m, v23, v49)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v73
	v83 = int32(0)
	goto L1
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v55 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v53)), 0, 1))) = uint8(v55)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v57 + int32(1)
	F__ZN13Binary_string9qs_appendEd(m, v23, v48)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v66 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v64)), 0, 1))) = uint8(v66)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v69 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v68 + v69
	v73 = v41 + int32(16)
	v75 = v38 - v69
	if v75 != 0 {
		v38 = v75
		v41 = v73
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
}
func F__ZNK15Gis_multi_point16get_data_as_jsonEP6StringjPPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v10 + int32(4)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) < base.Ui32(v12) {
		v116 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v116
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if base.Ui32(int32(204522251)) < base.Ui32(v15) {
		v116 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = base.I32_div_u_s(v13-v12, int32(21))
	if base.Ui32(v20) < base.Ui32(v15) {
		v116 = v9
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = l1 + int32(4)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v27 = v24 + v15*int32(74)
	v30 = F__ZN13Binary_string11realloc_rawEm(m, v23, v27+int32(3))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v30 != 0 {
		v116 = v9
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v34 = int32(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+(v27+int32(2)))), 0, 1))) = uint8(v34)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v45 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v43)), 0, 1))) = uint8(v45)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v49 = v47 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v49
	if v15 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v53 = v41 + int32(9)
	v57 = v15
	goto L11
L9:
	;
	v96 = v49
	v99 = v41 + int32(4)
	goto L10
L10:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v102 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v96)), 0, 1))) = uint8(v102)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v104 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v99
	v116 = v34
	goto L1
L11:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(8))), 0, 8)))
	F__ZL17append_json_pointP6StringjPKc(m, l1, l2, v61, v64)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L5
	} else {
		goto L13
	}
L12:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v85 = v83 - int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v85
	v96 = v85
	v99 = v80 - int32(5)
	goto L10
L13:
	;
	goto L15
L14:
	;
	v80 = v53 + int32(21)
	v82 = v57 - int32(1)
	if v82 != 0 {
		v53 = v80
		v57 = v82
		goto L11
	} else {
		goto L18
	}
L15:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	base.MemoryCopy(m, v72+v73, int32(8930938), int32(3))
	goto L17
L17:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v76 + int32(2)
	goto L14
L18:
	;
	goto L12
}
