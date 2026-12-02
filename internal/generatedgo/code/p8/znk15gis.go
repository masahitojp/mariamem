package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK15Gis_multi_point12store_shapesEP23Gcalc_shape_transporter(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 float64
	_ = v36
	var v39 float64
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v7) < base.Ui32(v8+int32(4)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, l1, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v15 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v12 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	goto L8
L8:
	;
	v27 = v8 + int32(25)
	v28 = v12
	goto L9
L9:
	;
	v32 = v27 - int32(16)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v33) < base.Ui32(v32) {
		goto L1
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if base.Ui32(v33) < base.Ui32(v27) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v36 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
	v39 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27-int32(8))), 0, 8)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32, float64, float64) int32)(m, l1, v36, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	if v42 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v47 = v28 - int32(1)
	if v47 != 0 {
		v27 = v27 + int32(21)
		v28 = v47
		goto L9
	} else {
		goto L15
	}
L15:
	;
	goto L10
}
func F__ZNK15Gis_multi_point15get_data_as_wktEP6StringPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v52 float64
	_ = v52
	var v53 float64
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v10 + int32(4)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) < base.Ui32(v12) {
		v103 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v103
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if base.Ui32(int32(204522251)) < base.Ui32(v15) {
		v103 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = base.I32_div_u_s(v13-v12, int32(21))
	if base.Ui32(v20) < base.Ui32(v15) {
		v103 = v9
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
		v103 = v9
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v34 = int32(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v27)), 0, 1))) = uint8(v34)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v15 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v42 = v39 + int32(9)
	v45 = v15
	goto L11
L9:
	;
	v92 = v39 + int32(4)
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v92
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v94 - int32(1)
	v103 = v34
	goto L1
L11:
	;
	v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(8))), 0, 8)))
	v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	F__ZN13Binary_string9qs_appendEd(m, v23, v53)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L13
	}
L12:
	;
	v92 = v77 - int32(5)
	goto L10
L13:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v59 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v57)), 0, 1))) = uint8(v59)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v61 + int32(1)
	F__ZN13Binary_string9qs_appendEd(m, v23, v52)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v70 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v68)), 0, 1))) = uint8(v70)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v73 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v72 + v73
	v77 = v42 + int32(21)
	v79 = v45 - v73
	if v79 != 0 {
		v42 = v77
		v45 = v79
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L12
}
