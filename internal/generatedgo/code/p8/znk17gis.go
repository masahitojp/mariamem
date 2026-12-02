package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Gis_multi_polygon4areaEPdPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 float64
	_ = v4
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 float64
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v69 float64
	_ = v69
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 float64
	_ = v101
	var v102 float64
	_ = v102
	var v103 float64
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 float64
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 float64
	_ = v115
	var v116 float64
	_ = v116
	var v128 float64
	_ = v128
	var v132 float64
	_ = v132
	var v135 float64
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 float64
	_ = v145
	var v147 int32
	_ = v147
	var v151 float64
	_ = v151
	var v152 float64
	_ = v152
	var v168 int32
	_ = v168
	var v171 float64
	_ = v171
	var v173 int32
	_ = v173
	var v177 float64
	_ = v177
	var v178 float64
	_ = v178
	var v190 float64
	_ = v190
	var v194 float64
	_ = v194
	var v198 float64
	_ = v198
	var v201 float64
	_ = v201
	var v205 float64
	_ = v205
	var v208 float64
	_ = v208
	var v213 float64
	_ = v213
	var v217 float64
	_ = v217
	var v227 float64
	_ = v227
	var v231 int32
	_ = v231
	var v235 float64
	_ = v235
	var v263 float64
	_ = v263
	var v282 int32
	_ = v282
	var v286 float64
	_ = v286
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v313 float64
	_ = v313
	var v314 float64
	_ = v314
	var v316 int32
	_ = v316
	var v320 float64
	_ = v320
	var v321 int32
	_ = v321
	var v354 int32
	_ = v354
	v4 = float64(0)
	v23 = int32(1)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v26 = v24 + int32(4)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v27) < base.Ui32(v26) {
		v354 = v23
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v354
L2:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v29 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v320
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v321
	v354 = int32(0)
	goto L1
L4:
	;
	v320 = v4
	v321 = v26
	goto L3
L5:
	;
	goto L6
L6:
	;
	v35 = v4
	v36 = v26
	v45 = v29
	goto L7
L7:
	;
	v55 = v36 + int32(5)
	if base.Ui32(v27) < base.Ui32(v55) {
		v354 = v23
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v320 = v314
	v321 = v295
	goto L3
L9:
	;
	v58 = v36 + int32(9)
	if base.Ui32(v27) < base.Ui32(v58) {
		v354 = v23
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v60 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v66 = v58
	v69 = float64(-1)
	v76 = v60
	goto L14
L12:
	;
	v295 = v58
	v313 = float64(1)
	goto L13
L13:
	;
	v314 = base.F64_add(v35, v313)
	v316 = v45 - int32(1)
	if v316 != 0 {
		v35 = v314
		v36 = v295
		v45 = v316
		goto L7
	} else {
		goto L39
	}
L14:
	;
	v85 = v66 + int32(4)
	if base.Ui32(v27) < base.Ui32(v85) {
		v354 = v23
		goto L1
	} else {
		goto L16
	}
L15:
	;
	v295 = v282
	v313 = base.F64_abs(v286)
	goto L13
L16:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v87 == int32(0) {
		v354 = v23
		goto L1
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(int32(base.Ui32(v27-v66)>>(uint(int32(4))%32))) < base.Ui32(v87) {
		v354 = v23
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v95 = v66 + int32(20)
	v97 = v87 - int32(1)
	if v97 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if base.F64_eq(v69, float64(-1)) != 0 {
		goto L35
	} else {
		goto L36
	}
L20:
	;
	v263 = float64(0)
	v282 = v95
	goto L19
L21:
	;
	goto L22
L22:
	;
	v101 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
	v102 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 8)))
	v103 = float64(0)
	v105 = v97 & int32(3)
	if v105 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v106 = v95
	v109 = v103
	v110 = v105
	v111 = v97
	v115 = v101
	v116 = v102
	goto L26
L24:
	;
	v142 = v95
	v145 = v103
	v147 = v97
	v151 = v101
	v152 = v102
	goto L25
L25:
	;
	if base.Ui32(int32(3)) <= base.Ui32(v87-int32(2)) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v128 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
	v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(8))), 0, 8)))
	v135 = base.F64_add(base.F64_mul(base.F64_add(v115, v128), base.F64_sub(v116, v132)), v109)
	v137 = v106 + int32(16)
	v138 = int32(1)
	v139 = v111 - v138
	v141 = v110 - v138
	if v141 != 0 {
		v106 = v137
		v109 = v135
		v110 = v141
		v111 = v139
		v115 = v128
		v116 = v132
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v142 = v137
	v145 = v135
	v147 = v139
	v151 = v128
	v152 = v132
	goto L25
L28:
	;
	goto L27
L29:
	;
	v168 = v142
	v171 = v145
	v173 = v147
	v177 = v151
	v178 = v152
	goto L32
L30:
	;
	v235 = v145
	goto L31
L31:
	;
	v263 = base.F64_mul(base.F64_abs(v235), float64(0.5))
	v282 = v85 + v87<<(uint(int32(4))%32)
	goto L19
L32:
	;
	v190 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8)))
	v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(8))), 0, 8)))
	v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(32))), 0, 8)))
	v201 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(48))), 0, 8)))
	v205 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(40))), 0, 8)))
	v208 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(56))), 0, 8)))
	v213 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(16))), 0, 8)))
	v217 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(24))), 0, 8)))
	v227 = base.F64_add(base.F64_mul(base.F64_add(v198, v201), base.F64_sub(v205, v208)), base.F64_add(base.F64_mul(base.F64_add(v213, v198), base.F64_sub(v217, v205)), base.F64_add(base.F64_mul(base.F64_add(v190, v213), base.F64_sub(v194, v217)), base.F64_add(base.F64_mul(base.F64_add(v177, v190), base.F64_sub(v178, v194)), v171))))
	v231 = v173 - int32(4)
	if v231 != 0 {
		v168 = v168 - int32(-64)
		v171 = v227
		v173 = v231
		v177 = v201
		v178 = v208
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v235 = v227
	goto L31
L34:
	;
	goto L33
L35:
	;
	v286 = v263
	goto L37
L36:
	;
	v286 = base.F64_sub(v69, v263)
	goto L37
L37:
	;
	v288 = v76 - int32(1)
	if v288 != 0 {
		v66 = v282
		v69 = v286
		v76 = v288
		goto L14
	} else {
		goto L38
	}
L38:
	;
	goto L15
L39:
	;
	goto L8
}
