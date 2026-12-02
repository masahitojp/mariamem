package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11Gis_polygon12store_shapesEP23Gcalc_shape_transporter(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 float64
	_ = v59
	var v60 float64
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 float64
	_ = v79
	var v83 int32
	_ = v83
	var v84 float64
	_ = v84
	var v86 float64
	_ = v86
	var v90 float64
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 float64
	_ = v110
	var v111 int32
	_ = v111
	var v112 float64
	_ = v112
	var v116 int32
	_ = v116
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = int32(1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v183
L2:
	;
	return int32(0)
L3:
	;
	if v20 != 0 {
		v183 = v17
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = v16 + int32(4)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v26) < base.Ui32(v25) {
		v183 = v17
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v28 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v31 = v25
	v40 = v28
	v41 = int32(0)
	goto L9
L7:
	;
	goto L8
L8:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 16, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L2
	} else {
		goto L44
	}
L9:
	;
	v45 = v31 + int32(4)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v46) < base.Ui32(v45) {
		v183 = v17
		goto L1
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v48 == int32(0) {
		v183 = v17
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if base.Ui32(int32(base.Ui32(v46-v45)>>(uint(int32(4))%32))) < base.Ui32(v48) {
		v183 = v17
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v59 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 8)))
	v60 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 8)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32, float64, float64) int32)(m, l1, v59, v60)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	if v63 != 0 {
		v183 = v17
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v66 = v31 + int32(20)
	if v48 != int32(1) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v70 = v48 - int32(2)
	if v70 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v139 = v66
	v149 = v41
	goto L19
L19:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 24, 4)))
	v154 = m.T0[v153].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L2
	} else {
		goto L42
	}
L20:
	;
	v73 = v66
	v75 = v70
	v79 = v60
	v83 = v41
	v84 = v59
	goto L23
L21:
	;
	v131 = v41
	v134 = v66
	goto L22
L22:
	;
	v139 = v134 + int32(16)
	v149 = v131
	goto L19
L23:
	;
	v86 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
	v90 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(8))), 0, 8)))
	if base.F64_eq(v84, v86)&base.F64_eq(v90, v79) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v131 = v111
	v134 = v73 + int32(16)
	goto L22
L25:
	;
	if v83 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v110 = v79
	v111 = v83
	v112 = v84
	goto L27
L27:
	;
	v116 = v75 - int32(1)
	if v116 != 0 {
		v73 = v73 + int32(16)
		v75 = v116
		v79 = v110
		v83 = v111
		v84 = v112
		goto L23
	} else {
		goto L41
	}
L28:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 28, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32, float64, float64) int32)(m, l1, v59, v60)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L2
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if base.F64_ne(v59, v86) != 0 {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	if v97 != 0 {
		v183 = v17
		goto L1
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v110 = v90
	v111 = v109
	v112 = v86
	goto L27
L34:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 28, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32, float64, float64) int32)(m, l1, v86, v90)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L2
	} else {
		goto L37
	}
L35:
	;
	if base.F64_ne(v60, v90) != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v109 = int32(1)
	goto L33
L37:
	;
	if v104 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	return int32(1)
L39:
	;
	goto L40
L40:
	;
	v109 = int32(0)
	goto L33
L41:
	;
	goto L24
L42:
	;
	v157 = v40 - int32(1)
	if v157 != 0 {
		v31 = v139
		v40 = v157
		v41 = v149
		goto L9
	} else {
		goto L43
	}
L43:
	;
	goto L10
L44:
	;
	v183 = int32(0)
	goto L1
}
func F__ZNK11Gis_polygon7get_mbrEP3MBRPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v39 = v26 + int32(4)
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
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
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
