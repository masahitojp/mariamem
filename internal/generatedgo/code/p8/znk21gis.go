package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK21Gis_multi_line_string11geom_lengthEPdPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v37 float64
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v81 int32
	_ = v81
	var v83 float64
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v92 int32
	_ = v92
	var v94 float64
	_ = v94
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v107 int32
	_ = v107
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v124 float64
	_ = v124
	var v128 int32
	_ = v128
	var v136 float64
	_ = v136
	var v143 float64
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v181 int32
	_ = v181
	v15 = int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = v16 + int32(4)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v19) < base.Ui32(v18) {
		v181 = v15
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v181
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v27 = v18
	v34 = v21
	v37 = float64(0)
	goto L6
L4:
	;
	v159 = v18
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v159
	v181 = int32(0)
	goto L1
L6:
	;
	v39 = v27 + int32(5)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v40) < base.Ui32(v39) {
		v181 = v15
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v159 = v153
	goto L5
L8:
	;
	v43 = v27 + int32(9)
	if base.Ui32(v40) < base.Ui32(v43) {
		v181 = v15
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v45 == int32(0) {
		v181 = v15
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v50 = int32(base.Ui32(v40-v43) >> (uint(int32(4)) % 32))
	if base.Ui32(v50) < base.Ui32(v45) {
		v181 = v15
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v53 = v45 - int32(1)
	if v53 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v143 = base.F64_add(v136, v37)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v143
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v147 = int32(4)
	if base.Ui32(v50) < base.Ui32(v146) {
		goto L24
	} else {
		goto L25
	}
L13:
	;
	v136 = float64(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v58, v58__h = base.Simd_p_v128_load(m, v27, int32(9))
	if v53&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v45 == int32(2) {
		v136 = v83
		goto L12
	} else {
		goto L20
	}
L17:
	;
	v80, v80__h = v58, v58__h
	v81 = v53
	v83 = float64(0)
	v84 = v27 + int32(25)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v67, v67__h = base.Simd_p_v128_load(m, v27, int32(25))
	v68, v68__h = base.Simd_p_f64x2_sub(v58, v58__h, v67, v67__h)
	v69, v69__h = base.Simd_p_f64x2_mul(v68, v68__h, v68, v68__h)
	v80, v80__h = v67, v67__h
	v81 = v45 - int32(2)
	v83 = base.F64_sqrt(base.F64_add(base.Simd_p_f64x2_extract_lane(v69, v69__h, int32(0)), base.Simd_p_f64x2_extract_lane(v69, v69__h, int32(1))))
	v84 = v27 + int32(41)
	goto L16
L20:
	;
	v90 = v84
	v91, v91__h = v80, v80__h
	v92 = v81
	v94 = v83
	goto L21
L21:
	;
	v101 = int32(0)
	v102, v102__h = base.Simd_p_v128_load_rng(m, v90, v101, int32(0), int32(32))
	v103, v103__h = base.Simd_p_f64x2_sub(v91, v91__h, v102, v102__h)
	v104, v104__h = base.Simd_p_f64x2_mul(v103, v103__h, v103, v103__h)
	v107 = int32(1)
	v115, v115__h = base.Simd_p_v128_load_nc(m, v90+int32(16), v101)
	v116, v116__h = base.Simd_p_f64x2_sub(v102, v102__h, v115, v115__h)
	v117, v117__h = base.Simd_p_f64x2_mul(v116, v116__h, v116, v116__h)
	v124 = base.F64_add(base.F64_add(v94, base.F64_sqrt(base.F64_add(base.Simd_p_f64x2_extract_lane(v104, v104__h, v101), base.Simd_p_f64x2_extract_lane(v104, v104__h, v107)))), base.F64_sqrt(base.F64_add(base.Simd_p_f64x2_extract_lane(v117, v117__h, v101), base.Simd_p_f64x2_extract_lane(v117, v117__h, v107))))
	v128 = v92 - int32(2)
	if v128 != 0 {
		v90 = v90 + int32(32)
		v91, v91__h = v115, v115__h
		v92 = v128
		v94 = v124
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v136 = v124
	goto L12
L23:
	;
	goto L22
L24:
	;
	v152 = int32(-1)
	goto L26
L25:
	;
	v152 = v146<<(uint(v147)%32) | v147
	goto L26
L26:
	;
	v153 = v39 + v152
	v155 = v34 - int32(1)
	if v155 != 0 {
		v27 = v153
		v34 = v155
		v37 = v143
		goto L6
	} else {
		goto L27
	}
L27:
	;
	goto L7
}
func F__ZNK21Gis_multi_line_string9is_closedEPi(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 float64
	_ = v36
	var v39 int32
	_ = v39
	var v42 float64
	_ = v42
	var v44 float64
	_ = v44
	var v47 float64
	_ = v47
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v87 int32
	_ = v87
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v10 + int32(9)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) < base.Ui32(v12) {
		v87 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v87
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v15 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v87 = int32(0)
	goto L1
L4:
	;
	v22 = v12
	v24 = v15
	goto L5
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v26) < base.Ui32(v22) {
		v87 = v9
		goto L1
	} else {
		goto L7
	}
L6:
	;
	goto L3
L7:
	;
	v29 = v22 + int32(4)
	if base.Ui32(v26) < base.Ui32(v29) {
		v87 = v9
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	switch v31 {
	case 0:
		v87 = v9
		goto L1
	case 1:
		goto L10
	default:
		goto L11
	}
L9:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v62 = int32(4)
	if base.Ui32(v59) < base.Ui32(v61) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	v59 = int32(base.Ui32(v26-v29) >> (uint(int32(4)) % 32))
	goto L9
L11:
	;
	v34 = int32(base.Ui32(v26-v29) >> (uint(int32(4)) % 32))
	if base.Ui32(v34) < base.Ui32(v31) {
		v87 = v9
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v36 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 8)))
	v39 = v29 + v31<<(uint(int32(4))%32)
	v42 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39-int32(16))), 0, 8)))
	v44 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 8)))
	v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39-int32(8))), 0, 8)))
	v49 = base.F64_eq(v36, v42) & base.F64_eq(v44, v47)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
	if v49 == int32(1) {
		v59 = v34
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L3
L14:
	;
	v67 = int32(-1)
	goto L16
L15:
	;
	v67 = v61<<(uint(v62)%32) | v62
	goto L16
L16:
	;
	v72 = v24 - int32(1)
	if v72 != 0 {
		v22 = v22 + v67 + int32(5)
		v24 = v72
		goto L5
	} else {
		goto L17
	}
L17:
	;
	goto L6
}
