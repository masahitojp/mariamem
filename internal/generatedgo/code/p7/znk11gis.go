package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11Gis_polygon4areaEPdPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 float64
	_ = v35
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 float64
	_ = v66
	var v67 float64
	_ = v67
	var v68 float64
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 float64
	_ = v75
	var v76 int32
	_ = v76
	var v78 float64
	_ = v78
	var v79 float64
	_ = v79
	var v91 float64
	_ = v91
	var v95 float64
	_ = v95
	var v98 float64
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 float64
	_ = v109
	var v110 int32
	_ = v110
	var v112 float64
	_ = v112
	var v113 float64
	_ = v113
	var v129 int32
	_ = v129
	var v133 float64
	_ = v133
	var v134 int32
	_ = v134
	var v136 float64
	_ = v136
	var v137 float64
	_ = v137
	var v149 float64
	_ = v149
	var v153 float64
	_ = v153
	var v157 float64
	_ = v157
	var v160 float64
	_ = v160
	var v164 float64
	_ = v164
	var v167 float64
	_ = v167
	var v172 float64
	_ = v172
	var v176 float64
	_ = v176
	var v186 float64
	_ = v186
	var v190 int32
	_ = v190
	var v195 float64
	_ = v195
	var v221 float64
	_ = v221
	var v237 int32
	_ = v237
	var v241 float64
	_ = v241
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v266 float64
	_ = v266
	var v280 int32
	_ = v280
	v21 = int32(1)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = v22 + int32(4)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v25) < base.Ui32(v24) {
		v280 = v21
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v280
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v27 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v32 = v24
	v35 = float64(-1)
	v41 = v27
	goto L6
L4:
	;
	v249 = v24
	v266 = float64(1)
	goto L5
L5:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v249
	v280 = int32(0)
	goto L1
L6:
	;
	v50 = v32 + int32(4)
	if base.Ui32(v25) < base.Ui32(v50) {
		v280 = v21
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v249 = v237
	v266 = base.F64_abs(v241)
	goto L5
L8:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v52 == int32(0) {
		v280 = v21
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if base.Ui32(int32(base.Ui32(v25-v32)>>(uint(int32(4))%32))) < base.Ui32(v52) {
		v280 = v21
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v60 = v32 + int32(20)
	v62 = v52 - int32(1)
	if v62 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if base.F64_eq(v35, float64(-1)) != 0 {
		goto L27
	} else {
		goto L28
	}
L12:
	;
	v221 = float64(0)
	v237 = v60
	goto L11
L13:
	;
	goto L14
L14:
	;
	v66 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8)))
	v67 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 8)))
	v68 = float64(0)
	v70 = v62 & int32(3)
	if v70 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v71 = v60
	v74 = v70
	v75 = v68
	v76 = v62
	v78 = v66
	v79 = v67
	goto L18
L16:
	;
	v105 = v60
	v109 = v68
	v110 = v62
	v112 = v66
	v113 = v67
	goto L17
L17:
	;
	if base.Ui32(int32(3)) <= base.Ui32(v52-int32(2)) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v91 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 8)))
	v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(8))), 0, 8)))
	v98 = base.F64_add(base.F64_mul(base.F64_add(v78, v91), base.F64_sub(v79, v95)), v75)
	v100 = v71 + int32(16)
	v101 = int32(1)
	v102 = v76 - v101
	v104 = v74 - v101
	if v104 != 0 {
		v71 = v100
		v74 = v104
		v75 = v98
		v76 = v102
		v78 = v91
		v79 = v95
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v105 = v100
	v109 = v98
	v110 = v102
	v112 = v91
	v113 = v95
	goto L17
L20:
	;
	goto L19
L21:
	;
	v129 = v105
	v133 = v109
	v134 = v110
	v136 = v112
	v137 = v113
	goto L24
L22:
	;
	v195 = v109
	goto L23
L23:
	;
	v221 = base.F64_mul(base.F64_abs(v195), float64(0.5))
	v237 = v50 + v52<<(uint(int32(4))%32)
	goto L11
L24:
	;
	v149 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8)))
	v153 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(8))), 0, 8)))
	v157 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(32))), 0, 8)))
	v160 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(48))), 0, 8)))
	v164 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(40))), 0, 8)))
	v167 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(56))), 0, 8)))
	v172 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(16))), 0, 8)))
	v176 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(24))), 0, 8)))
	v186 = base.F64_add(base.F64_mul(base.F64_add(v157, v160), base.F64_sub(v164, v167)), base.F64_add(base.F64_mul(base.F64_add(v172, v157), base.F64_sub(v176, v164)), base.F64_add(base.F64_mul(base.F64_add(v149, v172), base.F64_sub(v153, v176)), base.F64_add(base.F64_mul(base.F64_add(v136, v149), base.F64_sub(v137, v153)), v133))))
	v190 = v134 - int32(4)
	if v190 != 0 {
		v129 = v129 - int32(-64)
		v133 = v186
		v134 = v190
		v136 = v160
		v137 = v167
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v195 = v186
	goto L23
L26:
	;
	goto L25
L27:
	;
	v241 = v221
	goto L29
L28:
	;
	v241 = base.F64_sub(v35, v221)
	goto L29
L29:
	;
	v243 = v41 - int32(1)
	if v243 != 0 {
		v32 = v237
		v35 = v241
		v41 = v243
		goto L6
	} else {
		goto L30
	}
L30:
	;
	goto L7
}
func F__ZNK11Gis_polygon9dimensionEPjPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(2)
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v6
	return v6
}
