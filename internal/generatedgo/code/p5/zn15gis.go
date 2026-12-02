package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Gis_multi_point18init_from_opresultEP6StringPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 float64
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 float64
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	v5 = int32(0)
	v11 = int32(4)
	v12 = l1 + v11
	v14 = base.I32_div_u_s(l3, int32(20))
	v20 = F__ZN13Binary_string7reserveEmm(m, v12, v14*int32(21)+v11, int32(512))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v94
L2:
	;
	return int32(0)
L3:
	;
	if v20 != 0 {
		v94 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v25)), 0, 4))) = v14
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v30 = v28 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v30
	if l3 == int32(0) {
		v94 = v5
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v37 = l2
	v39 = v30
	goto L6
L6:
	;
	v44 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v39 + v44
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v39)), 0, 1))) = uint8(v44)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v52)), 0, 4))) = v44
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v58 = v56 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v58
	v62 = F__ZN13Binary_string11realloc_rawEm(m, v12, v56+int32(21))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	v94 = l3
	goto L1
L8:
	;
	if v62 != 0 {
		v94 = v5
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v68 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v58+int32(16))), 0, 1))) = uint8(v68)
	v72 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(12))), 0, 8)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v78 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(4))), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v74)), 0, 8))) = v78
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v81 = int32(8)
	v82 = v80 + v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v82
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v82)), 0, 8))) = v72
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v89 = v87 + v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v89
	v92 = v37 + int32(20)
	if base.Ui32(v92) < base.Ui32(l2+l3) {
		v37 = v92
		v39 = v89
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L7
}
func F__ZN15Gis_read_stream15get_next_numberEPd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v73 int32
	_ = v73
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 float64
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	v9 = m.G0
	v11 = v9 - int32(16)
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
	if base.Ui32(v14) <= base.Ui32(v39) {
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
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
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
	m.G0 = v11 + int32(16)
	return v96
L8:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 104, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 72, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v78, v39, v14-v39, v11+int32(12), v11+int32(8))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L12
	} else {
		goto L14
	}
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412512, 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v61 = F_my_realloc(m, v58, int32(26), int32(64))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if base.Ui32(int32(245)) < base.Ui32((v46-int32(58))&int32(255)) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	switch v46 - int32(43) {
	case 0, 2:
		goto L8
	default:
		goto L9
	}
L12:
	;
	return int32(0)
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v61
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8674263, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 2))) = uint16(v67)
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8674255, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 8))) = v70
	v73 = int32(0)
	base.Simd_p_fx763(m, v61)
	v96 = int32(1)
	goto L7
L14:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v86
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v90 != 0 {
		v96 = int32(1)
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v91 = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v92 == v91 {
		v96 = v91
		goto L7
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v92
	v96 = v91
	goto L7
}
