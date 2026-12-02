package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncoll_euckr_korean_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v10)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v12 = l3 + l4
	v13 = l1 + l2
	v15 = l1
	v17 = l3
	goto L5
L4:
	;
	return v127
L5:
	;
	if base.Ui32(v15) < base.Ui32(v13) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v123 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v123)
	v127 = int32(0)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v75 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v77 = v75 & int32(255)
	if int32(0) <= v75 {
		goto L30
	} else {
		goto L31
	}
L9:
	;
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v26 = v24 & int32(255)
	if int32(0) <= v24 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	goto L11
L11:
	;
	v69 = int32(0)
	if base.Ui32(v12) <= base.Ui32(v17) {
		v127 = v69
		goto L4
	} else {
		goto L27
	}
L12:
	;
	if base.Ui32(v17) < base.Ui32(v12) {
		v73 = v64
		v74 = v63
		goto L8
	} else {
		goto L25
	}
L13:
	;
	v63 = v60
	v64 = int32(1)
	goto L12
L14:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 15156208, 1))))
	v60 = v29
	goto L13
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v13) < base.Ui32(v15+int32(2)) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v60 = v26 | int32(65280)
	goto L13
L18:
	;
	if v26 == int32(128) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if v26 == int32(255) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	if base.Ui32((v37+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32((v37&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L17
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v63 = v26<<(uint(int32(8))%32) | v37
	v64 = int32(2)
	goto L12
L24:
	;
	goto L23
L25:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L26
	}
L26:
	;
	return int32(1)
L27:
	;
	v73 = v69
	v74 = int32(32)
	goto L8
L28:
	;
	if v73 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L29:
	;
	v114 = v111
	v115 = int32(1)
	goto L28
L30:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 15156208, 1))))
	v111 = v80
	goto L29
L31:
	;
	goto L32
L32:
	;
	if base.Ui32(v12) < base.Ui32(v17+int32(2)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v111 = v77 | int32(65280)
	goto L29
L34:
	;
	if v77 == int32(128) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	if v77 == int32(255) {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.Ui32((v88+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if base.Ui32((v88&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L33
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v114 = v77<<(uint(int32(8))%32) | v88
	v115 = int32(2)
	goto L28
L40:
	;
	goto L39
L41:
	;
	return int32(-1)
L42:
	;
	goto L43
L43:
	;
	v120 = v74 - v114
	if v120 != 0 {
		v127 = v120
		goto L4
	} else {
		goto L44
	}
L44:
	;
	v15 = v15 + v73
	v17 = v115 + v17
	goto L5
}
func F_my_strnncoll_latin1_de(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v10)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v14 = int32(0)
	v17 = l1
	v18 = v14
	v19 = l3
	v20 = v14
	goto L6
L4:
	;
	return int32(0) - v30
L5:
	;
	if l5 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	v25 = int32(255)
	v26 = v18 & v25
	v27 = int32(0)
	v30 = base.B2i32(v26 != v27) | base.B2i32(base.Ui32(v19) < base.Ui32(l3+l4))
	if base.B2i32(v20&v25 == v27)&base.B2i32(base.Ui32(l1+l2) <= base.Ui32(v17)) != 0 {
		goto L4
	} else {
		goto L8
	}
L7:
	;
	v66 = int32(255)
	return v47&v66 - v59&v66
L8:
	;
	if v30 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if v20&int32(255) != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v26 != 0 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v47 = v20
	v48 = v17
	v50 = int32(0)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 15914864, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 15915120, 1))))
	v47 = v43
	v48 = v17 + int32(1)
	v50 = v46
	goto L10
L14:
	;
	v61 = int32(255)
	if v47&v61 == v59&v61 {
		v17 = v48
		v18 = v60
		v19 = v58
		v20 = v50
		goto L6
	} else {
		goto L18
	}
L15:
	;
	v58 = v19
	v59 = v18
	v60 = int32(0)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 15914864, 1))))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 15915120, 1))))
	v58 = v19 + int32(1)
	v59 = v53
	v60 = v56
	goto L14
L18:
	;
	goto L7
L19:
	;
	return int32(1)
L20:
	;
	goto L21
L21:
	;
	v76 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v76)
	return int32(0)
}
func F_my_strnncoll_tis620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	v14 = m.G0
	v16 = v14 - int32(80)
	m.G0 = v16
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(base.Ui32(l4) < base.Ui32(l2)))
	if base.Ui32(l2) < base.Ui32(l4) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v22 = l2
	goto L3
L3:
	;
	v25 = v22 + l4 + int32(2)
	if base.Ui32(int32(81)) <= base.Ui32(v25) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v21 = l2
	goto L6
L5:
	;
	v21 = l4
	goto L6
L6:
	;
	v22 = v21
	goto L3
L7:
	;
	v29 = F_my_malloc(m, v25, int32(8))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v33 = v16
	goto L9
L9:
	;
	if v22 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	v33 = v29
	goto L9
L12:
	;
	base.MemoryCopy(m, v33, l1, v22)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v35 = v33 + v22
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))) = uint8(v36)
	v39 = v35 + int32(1)
	if l4 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	base.MemoryCopy(m, v39, l3, l4)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v41 = l4 + v39
	v42 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v42)
	if v22 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v48 = v33
	v49 = v22
	v50 = int32(248)
	goto L21
L19:
	;
	goto L20
L20:
	;
	if l4 != 0 {
		goto L40
	} else {
		goto L41
	}
L21:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	v61 = base.I32_extend8_s(v60)
	if v61 < int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L20
L23:
	;
	v128 = int32(1)
	v131 = v122 - v128
	if v131 != 0 {
		v48 = v127 + v128
		v49 = v131
		v50 = v123
		goto L21
	} else {
		goto L39
	}
L24:
	;
	v122 = v49
	v123 = v120
	v127 = v48
	goto L23
L25:
	;
	if base.Ui32((v61+int32(49))&int32(255)) < base.Ui32(int32(210)) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18506352, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v116)
	v120 = v50 - int32(8)
	goto L24
L28:
	;
	v72 = v50
	goto L30
L29:
	;
	v72 = v50 - int32(8)
	goto L30
L30:
	;
	if v49 == int32(1) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if base.Ui32(int32(5)) < base.Ui32((v61+int32(25))&int32(255)) {
		v120 = v72
		goto L24
	} else {
		goto L35
	}
L32:
	;
	if base.Ui32(int32(4)) < base.Ui32((v61+int32(32))&int32(255)) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	if base.Ui32((v81+int32(49))&int32(255)) < base.Ui32(int32(210)) {
		v120 = v72
		goto L24
	} else {
		goto L34
	}
L34:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))) = uint8(v61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v81)
	v90 = int32(1)
	v122 = v49 - v90
	v123 = v72
	v127 = v48 + v90
	goto L23
L35:
	;
	v105 = v49 - int32(1)
	if v105 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	base.MemoryCopy(m, v48, v48+int32(1), v105)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60*int32(20)+int32(15844464))), 4, 1))))
	v112 = v72 + v109 - int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35-int32(1))), 0, 1))) = uint8(v112)
	v122 = v49
	v123 = v72
	v127 = v48 - int32(1)
	goto L23
L39:
	;
	goto L22
L40:
	;
	v149 = v39
	v150 = int32(248)
	v152 = l4
	goto L43
L41:
	;
	goto L42
L42:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v249 == int32(0) {
		v272 = v248
		v273 = v249
		goto L63
	} else {
		goto L64
	}
L43:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v162 = base.I32_extend8_s(v161)
	if v162 < int32(0) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	goto L42
L45:
	;
	v229 = int32(1)
	v232 = v225 - v229
	if v232 != 0 {
		v149 = v228 + v229
		v150 = v223
		v152 = v232
		goto L43
	} else {
		goto L61
	}
L46:
	;
	v223 = v221
	v225 = v152
	v228 = v149
	goto L45
L47:
	;
	if base.Ui32((v162+int32(49))&int32(255)) < base.Ui32(int32(210)) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 18506352, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v217)
	v221 = v150 - int32(8)
	goto L46
L50:
	;
	v173 = v150
	goto L52
L51:
	;
	v173 = v150 - int32(8)
	goto L52
L52:
	;
	if v152 == int32(1) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	if base.Ui32(int32(5)) < base.Ui32((v162+int32(25))&int32(255)) {
		v221 = v173
		goto L46
	} else {
		goto L57
	}
L54:
	;
	if base.Ui32(int32(4)) < base.Ui32((v162+int32(32))&int32(255)) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 1, 1))))
	if base.Ui32((v182+int32(49))&int32(255)) < base.Ui32(int32(210)) {
		v221 = v173
		goto L46
	} else {
		goto L56
	}
L56:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 1, 1))) = uint8(v162)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v182)
	v191 = int32(1)
	v223 = v173
	v225 = v152 - v191
	v228 = v149 + v191
	goto L45
L57:
	;
	v206 = v152 - int32(1)
	if v206 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	base.MemoryCopy(m, v149, v149+int32(1), v206)
	goto L60
L59:
	;
	goto L60
L60:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161*int32(20)+int32(15844464))), 4, 1))))
	v213 = v173 + v210 - int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41-int32(1))), 0, 1))) = uint8(v213)
	v223 = v173
	v225 = v152
	v228 = v149 - int32(1)
	goto L45
L61:
	;
	goto L44
L62:
	;
	if v33 != v16 {
		goto L70
	} else {
		goto L71
	}
L63:
	;
	v274 = v273 - v272
	goto L62
L64:
	;
	if v248 != v249 {
		v272 = v248
		v273 = v249
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v257 = v33 + int32(1)
	v258 = v35 + int32(2)
	goto L66
L66:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))))
	if v262 == int32(0) {
		v272 = v261
		v273 = v262
		goto L63
	} else {
		goto L68
	}
L67:
	;
	v272 = v261
	v273 = v262
	goto L63
L68:
	;
	v265 = int32(1)
	if v261 == v262 {
		v257 = v257 + v265
		v258 = v258 + v265
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	F_my_free(m, v33)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L10
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	if l5 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L72
L74:
	;
	m.G0 = v16 + int32(80)
	return v274
L75:
	;
	if v274 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v282)
	goto L74
}
func F_my_strnncoll_utf8mb4_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v114 int32
	_ = v114
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v241 int32
	_ = v241
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v281 int32
	_ = v281
	var v314 int32
	_ = v314
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v362 int32
	_ = v362
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v416 int32
	_ = v416
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v456 int32
	_ = v456
	var v489 int32
	_ = v489
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v17)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v19 = l3 + l4
	if l2 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v15 + int32(16)
	return v504
L5:
	;
	v20 = l1 + l2
	v22 = l1
	v24 = l3
	goto L8
L6:
	;
	v350 = l3
	goto L7
L7:
	;
	v362 = v15 + int32(12)
	if base.Ui32(v19) <= base.Ui32(v350) {
		goto L74
	} else {
		goto L75
	}
L8:
	;
	v33 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v35 = v33 & int32(255)
	if v33 < int32(0) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v350 = v340
	goto L7
L10:
	;
	if base.Ui32(v345) < base.Ui32(v20) {
		v22 = v345
		v24 = v340
		goto L8
	} else {
		goto L72
	}
L11:
	;
	v187 = v15 + int32(12)
	if base.Ui32(v19) <= base.Ui32(v24) {
		goto L40
	} else {
		goto L41
	}
L12:
	;
	if base.Ui32(v33) < base.Ui32(int32(-62)) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v139 = v35
	goto L14
L14:
	;
	v143 = int32(1)
	v145 = v22 + int32(4)
	if base.Ui32(v20) < base.Ui32(v145) {
		v181 = v139
		v182 = v143
		goto L11
	} else {
		goto L34
	}
L15:
	;
	v139 = v35 | int32(16711680)
	goto L14
L16:
	;
	v41 = v22 + int32(2)
	if base.Ui32(v20) < base.Ui32(v41) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v33) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v60 = v22 + int32(3)
	if base.Ui32(v20) < base.Ui32(v60) {
		goto L15
	} else {
		goto L21
	}
L19:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	v49 = (v45 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v49) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v181 = v35<<(uint(int32(6))%32)&int32(1984) | v49
	v182 = int32(2)
	goto L11
L21:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v33) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if base.Ui32(v20) < base.Ui32(v22+int32(4)) {
		goto L15
	} else {
		goto L27
	}
L23:
	;
	v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if int32(-65) < v64 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v67 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if int32(-65) < v67 {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	if base.B2i32(base.Ui32(v64) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v33) <= base.Ui32(int32(-32))) != 0 {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v75 = int32(63)
	v181 = v67&v75 | (v64&v75<<(uint(int32(6))%32) | v33&int32(15)<<(uint(int32(12))%32))
	v182 = int32(3)
	goto L11
L27:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v33) {
		goto L15
	} else {
		goto L28
	}
L28:
	;
	v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if int32(-65) < v95 {
		goto L15
	} else {
		goto L29
	}
L29:
	;
	v98 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if int32(-65) < v98 {
		goto L15
	} else {
		goto L30
	}
L30:
	;
	v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if int32(-65) < v101 {
		goto L15
	} else {
		goto L31
	}
L31:
	;
	if base.B2i32(base.Ui32(v95) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v33) <= base.Ui32(int32(-16))) != 0 {
		goto L15
	} else {
		goto L32
	}
L32:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v95))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v33)) != 0 {
		goto L15
	} else {
		goto L33
	}
L33:
	;
	v114 = int32(63)
	v181 = v101&v114 | (v95&v114<<(uint(int32(12))%32) | v33&int32(7)<<(uint(int32(18))%32) | v98&v114<<(uint(int32(6))%32))
	v182 = int32(4)
	goto L11
L34:
	;
	v148 = v24 + int32(4)
	if base.Ui32(v19) < base.Ui32(v148) {
		v181 = v139
		v182 = v143
		goto L11
	} else {
		goto L35
	}
L35:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v150&int32(-2139062144) != 0 {
		v181 = v139
		v182 = v143
		goto L11
	} else {
		goto L36
	}
L36:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v153&int32(-2139062144) != 0 {
		v181 = v139
		v182 = v143
		goto L11
	} else {
		goto L37
	}
L37:
	;
	if v150 == v153 {
		v340 = v148
		v345 = v145
		goto L10
	} else {
		goto L38
	}
L38:
	;
	v157 = int32(16)
	v160 = int32(-16711936)
	v162 = int32(8)
	v166 = int32(base.Ui32((v153^base.I32_rotr(v153, v157))&v160)>>(uint(v162)%32)) ^ base.I32_rotr(v153, v162)
	v176 = int32(base.Ui32((v150^base.I32_rotr(v150, v157))&v160)>>(uint(v162)%32)) ^ base.I32_rotr(v150, v162)
	v504 = base.B2i32(base.Ui32(v176) < base.Ui32(v166)) - base.B2i32(base.Ui32(v166) < base.Ui32(v176))
	goto L4
L39:
	;
	if v325 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = int32(32)
	v325 = int32(0)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v198 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v200 = v198 & int32(255)
	if v198 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if base.Ui32(v198) < base.Ui32(int32(-62)) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v314 = v200
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v314
	v325 = int32(1)
	goto L39
L46:
	;
	v314 = v200 | int32(16711680)
	goto L45
L47:
	;
	v206 = v24 + int32(2)
	if base.Ui32(v19) < base.Ui32(v206) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v198) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v226 = v24 + int32(3)
	if base.Ui32(v19) < base.Ui32(v226) {
		goto L46
	} else {
		goto L52
	}
L50:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
	v214 = (v210 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v214) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v200<<(uint(int32(6))%32)&int32(1984) | v214
	v325 = int32(2)
	goto L39
L52:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v198) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	if base.Ui32(v19) < base.Ui32(v24+int32(4)) {
		goto L46
	} else {
		goto L58
	}
L54:
	;
	v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
	if int32(-65) < v230 {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	if int32(-65) < v233 {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	if base.B2i32(base.Ui32(v230) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v198) <= base.Ui32(int32(-32))) != 0 {
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v241 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v233&v241 | (v230&v241<<(uint(int32(6))%32) | v198&int32(15)<<(uint(int32(12))%32))
	v325 = int32(3)
	goto L39
L58:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v198) {
		goto L46
	} else {
		goto L59
	}
L59:
	;
	v262 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
	if int32(-65) < v262 {
		goto L46
	} else {
		goto L60
	}
L60:
	;
	v265 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	if int32(-65) < v265 {
		goto L46
	} else {
		goto L61
	}
L61:
	;
	v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	if int32(-65) < v268 {
		goto L46
	} else {
		goto L62
	}
L62:
	;
	if base.B2i32(base.Ui32(v262) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v198) <= base.Ui32(int32(-16))) != 0 {
		goto L46
	} else {
		goto L63
	}
L63:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v262))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v198)) != 0 {
		goto L46
	} else {
		goto L64
	}
L64:
	;
	v281 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v268&v281 | (v262&v281<<(uint(int32(12))%32) | v198&int32(7)<<(uint(int32(18))%32) | v265&v281<<(uint(int32(6))%32))
	v325 = int32(4)
	goto L39
L65:
	;
	if l5 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v335 = v181 - v334
	if v335 != 0 {
		v504 = v335
		goto L4
	} else {
		goto L71
	}
L68:
	;
	v504 = int32(1)
	goto L4
L69:
	;
	goto L70
L70:
	;
	v331 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v331)
	v504 = int32(0)
	goto L4
L71:
	;
	v340 = v325 + v24
	v345 = v22 + v182
	goto L10
L72:
	;
	goto L9
L73:
	;
	if v500 != 0 {
		goto L99
	} else {
		goto L100
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = int32(32)
	v500 = int32(0)
	goto L73
L75:
	;
	goto L76
L76:
	;
	v373 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))))
	v375 = v373 & int32(255)
	if v373 < int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	if base.Ui32(v373) < base.Ui32(int32(-62)) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v489 = v375
	goto L79
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = v489
	v500 = int32(1)
	goto L73
L80:
	;
	v489 = v375 | int32(16711680)
	goto L79
L81:
	;
	v381 = v350 + int32(2)
	if base.Ui32(v19) < base.Ui32(v381) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v373) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v401 = v350 + int32(3)
	if base.Ui32(v19) < base.Ui32(v401) {
		goto L80
	} else {
		goto L86
	}
L84:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 1, 1))))
	v389 = (v385 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v389) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = v375<<(uint(int32(6))%32)&int32(1984) | v389
	v500 = int32(2)
	goto L73
L86:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v373) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	if base.Ui32(v19) < base.Ui32(v350+int32(4)) {
		goto L80
	} else {
		goto L92
	}
L88:
	;
	v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 1, 1))))
	if int32(-65) < v405 {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v408 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
	if int32(-65) < v408 {
		goto L87
	} else {
		goto L90
	}
L90:
	;
	if base.B2i32(base.Ui32(v405) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v373) <= base.Ui32(int32(-32))) != 0 {
		goto L87
	} else {
		goto L91
	}
L91:
	;
	v416 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = v408&v416 | (v405&v416<<(uint(int32(6))%32) | v373&int32(15)<<(uint(int32(12))%32))
	v500 = int32(3)
	goto L73
L92:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v373) {
		goto L80
	} else {
		goto L93
	}
L93:
	;
	v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 1, 1))))
	if int32(-65) < v437 {
		goto L80
	} else {
		goto L94
	}
L94:
	;
	v440 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
	if int32(-65) < v440 {
		goto L80
	} else {
		goto L95
	}
L95:
	;
	v443 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))))
	if int32(-65) < v443 {
		goto L80
	} else {
		goto L96
	}
L96:
	;
	if base.B2i32(base.Ui32(v437) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v373) <= base.Ui32(int32(-16))) != 0 {
		goto L80
	} else {
		goto L97
	}
L97:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v437))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v373)) != 0 {
		goto L80
	} else {
		goto L98
	}
L98:
	;
	v456 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = v443&v456 | (v437&v456<<(uint(int32(12))%32) | v373&int32(7)<<(uint(int32(18))%32) | v440&v456<<(uint(int32(6))%32))
	v500 = int32(4)
	goto L73
L99:
	;
	v501 = int32(-1)
	goto L101
L100:
	;
	v501 = int32(0)
	goto L101
L101:
	;
	v504 = v501
	goto L4
}
