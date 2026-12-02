package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_xml_leave(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	v10 = m.G0
	v12 = v10 - int32(96)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if base.Ui32(v15) < base.Ui32(v14) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	if l1 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v61 = v35
	v66 = int32(0)
	v67 = v14 - v35
	goto L1
L3:
	;
	v61 = v47
	v66 = int32(1)
	v67 = v47 ^ int32(-1) + v14
	goto L1
L4:
	;
	v20 = v14
	goto L7
L5:
	;
	v35 = v14
	goto L6
L6:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v41 != int32(47) {
		goto L2
	} else {
		goto L11
	}
L7:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v26 == int32(47) {
		v47 = v20
		goto L3
	} else {
		goto L9
	}
L8:
	;
	v35 = v15
	goto L6
L9:
	;
	v30 = v20 - int32(1)
	if base.Ui32(v15) < base.Ui32(v30) {
		v20 = v30
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v47 = v35
	goto L3
L12:
	;
	m.G0 = v12 + int32(96)
	return v174
L13:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v154&int32(1) != 0 {
		goto L47
	} else {
		goto L48
	}
L14:
	;
	v70 = v61 + v66
	if l2 == v67 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v72 = int32(0)
	if l2 == v72 {
		v96 = v72
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v101 = int32(31)
	if base.Ui32(v101) <= base.Ui32(l2) {
		goto L28
	} else {
		goto L29
	}
L18:
	;
	if v96 == int32(0) {
		goto L13
	} else {
		goto L27
	}
L19:
	;
	goto L18
L20:
	;
	v77 = l1
	v78 = v70
	v79 = l2
	goto L21
L21:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	if v83 == v84 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v96 = v83 - v84
	goto L19
L23:
	;
	v86 = int32(1)
	v91 = v79 - v86
	if v91 != 0 {
		v77 = v77 + v86
		v78 = v78 + v86
		v79 = v91
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	v96 = v72
	goto L19
L27:
	;
	goto L17
L28:
	;
	v104 = v101
	goto L30
L29:
	;
	v104 = l2
	goto L30
L30:
	;
	if v104 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	base.MemoryCopy(m, v12-int32(-64), l1, v104)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v111 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(-64)+v104)), 0, 1))) = uint8(v111)
	if v67 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v113 = int32(31)
	if base.Ui32(v113) <= base.Ui32(v67) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v12 - int32(-64)
	v149 = F_snprintf(m, l0+int32(8), int32(128), int32(8879997), v12)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L43
	} else {
		goto L45
	}
L37:
	;
	v116 = v113
	goto L39
L38:
	;
	v116 = v67
	goto L39
L39:
	;
	if v116 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	base.MemoryCopy(m, v12+int32(32), v70, v116)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v121 = v12 + int32(32)
	v123 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v116)), 0, 1))) = uint8(v123)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v12 - int32(-64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v121
	v137 = F_snprintf(m, l0+int32(8), int32(128), int32(8880038), v12+int32(16))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	return int32(0)
L44:
	;
	v174 = int32(1)
	goto L12
L45:
	;
	v174 = int32(1)
	goto L12
L46:
	;
	v169 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v169)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v61
	v174 = v168
	goto L12
L47:
	;
	v157 = int32(0)
	if v153 == v157 {
		v168 = v157
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v162 = int32(0)
	if v153 == v162 {
		v168 = v162
		goto L46
	} else {
		goto L52
	}
L50:
	;
	v160 = m.T0[v153].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	v168 = v160
	goto L46
L52:
	;
	v166 = m.T0[v153].(func(*base.Module, int32, int32, int32) int32)(m, l0, v15, v14-v15)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L43
	} else {
		goto L53
	}
L53:
	;
	v168 = v166
	goto L46
}
