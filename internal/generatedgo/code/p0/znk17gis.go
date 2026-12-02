package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Gis_multi_polygon10geometry_nEjP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = v9 + int32(4)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v12) < base.Ui32(v11) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if base.Ui32(v17) <= base.Ui32(l1-int32(1)) {
		v88 = int32(-1)
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v88
L5:
	;
	v22 = l1
	v24 = v11
	goto L6
L6:
	;
	v30 = v24 + int32(9)
	if base.Ui32(v12) < base.Ui32(v30) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if base.Ui32(v12) < base.Ui32(v65) {
		v88 = int32(1)
		goto L4
	} else {
		goto L24
	}
L8:
	;
	return int32(1)
L9:
	;
	goto L10
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 4)))
	if v34 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v38 = v30
	v39 = v34
	goto L14
L12:
	;
	v65 = v30
	goto L13
L13:
	;
	v71 = v22 - int32(1)
	if v71 != 0 {
		v22 = v71
		v24 = v65
		goto L6
	} else {
		goto L23
	}
L14:
	;
	v44 = v38 + int32(4)
	if base.Ui32(v12) < base.Ui32(v44) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v65 = v59
	goto L13
L16:
	;
	return int32(1)
L17:
	;
	goto L18
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v12-v44)>>(uint(int32(4))%32))) < base.Ui32(v48) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(1)
L20:
	;
	goto L21
L21:
	;
	v55 = int32(4)
	v59 = v38 + v48<<(uint(v55)%32) + v55
	v61 = v39 - int32(1)
	if v61 != 0 {
		v38 = v59
		v39 = v61
		goto L14
	} else {
		goto L22
	}
L22:
	;
	goto L15
L23:
	;
	goto L7
L24:
	;
	v76 = F__ZN6String6appendEPKcjj(m, l2, v24, v65-v24, int32(0))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return int32(0)
L26:
	;
	v88 = v76
	goto L4
}
func F__ZNK17Gis_multi_polygon16get_data_as_jsonEP6StringjPPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v233 int32
	_ = v233
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = v12 + int32(4)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v15) < base.Ui32(v14) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v19 = int32(1)
	v21 = l1 + int32(4)
	v24 = F__ZN13Binary_string7reserveEmm(m, v21, v19, int32(512))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v233
L5:
	;
	return int32(0)
L6:
	;
	if v24 != 0 {
		v233 = v19
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v29 + int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v35 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v33)), 0, 1))) = uint8(v35)
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v215 + int32(1)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v221 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v215)), 0, 1))) = uint8(v221)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v209
	v233 = int32(0)
	goto L4
L9:
	;
	v42 = v14
	v46 = v28
	goto L12
L10:
	;
	goto L11
L11:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v209 = v14
	v215 = v203
	goto L8
L12:
	;
	v49 = v42 + int32(9)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v50) < base.Ui32(v49) {
		v233 = v19
		goto L4
	} else {
		goto L14
	}
L13:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v209 = v179
	v215 = v200 - int32(2)
	goto L8
L14:
	;
	v54 = F__ZN13Binary_string7reserveEmm(m, v21, int32(1), int32(512))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	if v54 != 0 {
		v233 = v19
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 5, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v57 + int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v63 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v61)), 0, 1))) = uint8(v63)
	if v56 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v69 = v49
	v75 = v56
	goto L20
L18:
	;
	v179 = v49
	goto L19
L19:
	;
	goto L43
L20:
	;
	v77 = v69 + int32(4)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v78) < base.Ui32(v77) {
		v233 = v19
		goto L4
	} else {
		goto L22
	}
L21:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v171 - int32(2)
	v179 = v143
	goto L19
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v78-v77)>>(uint(int32(4))%32))) < base.Ui32(v80) {
		v233 = v19
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v90 = F__ZN13Binary_string7reserveEmm(m, v21, v80*int32(74)+int32(2), int32(512))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	if v90 != 0 {
		v233 = v19
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v95 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v93)), 0, 1))) = uint8(v95)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v99 = v97 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v99
	if v80 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v105 = v80
	v106 = v77
	goto L29
L27:
	;
	v143 = v77
	v145 = v99
	goto L28
L28:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v151 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v145)), 0, 1))) = uint8(v151)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v153 + int32(1)
	goto L38
L29:
	;
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(8))), 0, 8)))
	F__ZL17append_json_pointP6StringjPKc(m, l1, l2, v112, v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L5
	} else {
		goto L31
	}
L30:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v136 = v134 - int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v136
	v143 = v131
	v145 = v136
	goto L28
L31:
	;
	goto L33
L32:
	;
	v131 = v106 + int32(16)
	v133 = v105 - int32(1)
	if v133 != 0 {
		v105 = v133
		v106 = v131
		goto L29
	} else {
		goto L36
	}
L33:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	base.MemoryCopy(m, v123+v124, int32(8929302), int32(3))
	goto L35
L35:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v127 + int32(2)
	goto L32
L36:
	;
	goto L30
L37:
	;
	v170 = v75 - int32(1)
	if v170 != 0 {
		v69 = v143
		v75 = v170
		goto L20
	} else {
		goto L41
	}
L38:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	base.MemoryCopy(m, v162+v163, int32(8929302), int32(3))
	goto L40
L40:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v166 + int32(2)
	goto L37
L41:
	;
	goto L21
L42:
	;
	v199 = v46 - int32(1)
	if v199 != 0 {
		v42 = v179
		v46 = v199
		goto L12
	} else {
		goto L46
	}
L43:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	base.MemoryCopy(m, v191+v192, int32(8929278), int32(4))
	goto L45
L45:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v195 + int32(3)
	goto L42
L46:
	;
	goto L13
}
func F__ZNK17Gis_multi_polygon7get_mbrEP3MBRPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v74 float64
	_ = v74
	var v75 float64
	_ = v75
	var v76 float64
	_ = v76
	var v77 float64
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 float64
	_ = v86
	var v87 float64
	_ = v87
	var v88 float64
	_ = v88
	var v89 float64
	_ = v89
	var v96 float64
	_ = v96
	var v97 float64
	_ = v97
	var v100 float64
	_ = v100
	var v103 float64
	_ = v103
	var v106 float64
	_ = v106
	var v109 float64
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v180 int32
	_ = v180
	v17 = int32(1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v20 = v18 + int32(4)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v21) < base.Ui32(v20) {
		v180 = v17
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v180
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v23 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v27 = v20
	v37 = v23
	goto L6
L4:
	;
	v153 = v20
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v153
	v180 = int32(0)
	goto L1
L6:
	;
	v41 = v27 + int32(9)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v42) < base.Ui32(v41) {
		v180 = v17
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v153 = v135
	goto L5
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 5, 4)))
	if v44 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v149 = v37 - int32(1)
	if v149 != 0 {
		v27 = v135
		v37 = v149
		goto L6
	} else {
		goto L37
	}
L10:
	;
	v135 = v41
	goto L9
L11:
	;
	goto L12
L12:
	;
	v50 = v41
	v61 = v44
	goto L13
L13:
	;
	v64 = v50 + int32(4)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v65) < base.Ui32(v64) {
		v180 = v17
		goto L1
	} else {
		goto L15
	}
L14:
	;
	v135 = v117
	goto L9
L15:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v65-v64)>>(uint(int32(4))%32))) < base.Ui32(v67) {
		v180 = v17
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v67 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v131 = v61 - int32(1)
	if v131 != 0 {
		v50 = v117
		v61 = v131
		goto L13
	} else {
		goto L36
	}
L18:
	;
	v117 = v64
	goto L17
L19:
	;
	goto L20
L20:
	;
	v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v77 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v81 = v64
	v82 = v67
	v86 = v74
	v87 = v75
	v88 = v76
	v89 = v77
	goto L21
L21:
	;
	v96 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(8))), 0, 8)))
	v97 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
	if base.F64_gt(v89, v97) != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v117 = v111
	goto L17
L23:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v97
	v100 = v97
	goto L25
L24:
	;
	v100 = v89
	goto L25
L25:
	;
	if base.F64_gt(v97, v88) != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v97
	v103 = v97
	goto L28
L27:
	;
	v103 = v88
	goto L28
L28:
	;
	if base.F64_lt(v96, v87) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v96
	v106 = v96
	goto L31
L30:
	;
	v106 = v87
	goto L31
L31:
	;
	if base.F64_gt(v96, v86) != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v96
	v109 = v96
	goto L34
L33:
	;
	v109 = v86
	goto L34
L34:
	;
	v111 = v81 + int32(16)
	v113 = v82 - int32(1)
	if v113 != 0 {
		v81 = v111
		v82 = v113
		v86 = v109
		v87 = v106
		v88 = v103
		v89 = v100
		goto L21
	} else {
		goto L35
	}
L35:
	;
	goto L22
L36:
	;
	goto L14
L37:
	;
	goto L7
}
