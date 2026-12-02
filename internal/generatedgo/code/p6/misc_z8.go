package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z8key_copyPhPKhPK6st_keyjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	if l3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v14 = v13
	goto L3
L2:
	;
	v14 = l3
	goto L3
L3:
	;
	if int32(0) < v14 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v18 = l0
	v21 = v14
	v25 = v17
	goto L7
L5:
	;
	goto L6
L6:
	;
	return
L7:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(27))), 0, 1))))
	if v30 == int32(0) {
		v61 = v18
		v62 = v21
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	v132 = v124 - v125
	if int32(0) < v132 {
		v18 = v123 + v125
		v21 = v132
		v25 = v25 + int32(28)
		goto L7
	} else {
		goto L37
	}
L10:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 36, 4)))
	v69 = l1 + (v65 - v67)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(24))), 0, 1))))
	if v72&int32(40) != 0 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(8))), 0, 4)))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v35)), 0, 1))))
	v38 = v37 & v30
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(base.B2i32(v38 != v39))
	v42 = int32(1)
	v43 = v21 - v42
	v45 = v18 + v42
	if v38 == v39 {
		v61 = v45
		v62 = v43
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(16))), 0, 4)))
	v52 = v50 - int32(1)
	if base.Ui32(v43) < base.Ui32(v52) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v54 = v43
	goto L15
L14:
	;
	v54 = v52
	goto L15
L15:
	;
	if l4 == int32(0) {
		v123 = v45
		v124 = v43
		v125 = v54
		goto L9
	} else {
		goto L16
	}
L16:
	;
	if v54 == int32(0) {
		v123 = v45
		v124 = v43
		v125 = v54
		goto L9
	} else {
		goto L17
	}
L17:
	;
	base.MemoryFill(m, v45, int32(0), v54)
	v123 = v45
	v124 = v43
	v125 = v54
	goto L9
L18:
	;
	v76 = v62 - int32(2)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(12))), 0, 4)))
	if base.Ui32(v76) < base.Ui32(v79) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(12))), 0, 4)))
	if base.Ui32(v62) < base.Ui32(v103) {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v81 = v76
	goto L23
L22:
	;
	v81 = v79
	goto L23
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 396, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v64, v61, v81, v69, base.B2i32(v82 == int32(2)))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	return
L25:
	;
	if l4 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v123 = v61 + int32(2)
	v124 = v76
	v125 = v81
	goto L9
L27:
	;
	if base.Ui32(v81) <= base.Ui32(v87) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v92 = v81 - v87
	if v92 == int32(0) {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	base.MemoryFill(m, v61+v87, int32(0), v92)
	goto L26
L30:
	;
	v105 = v62
	goto L32
L31:
	;
	v105 = v103
	goto L32
L32:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 444, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32) int32)(m, v64)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L24
	} else {
		goto L33
	}
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 396, 4)))
	v113 = m.T0[v112].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v64, v61, v105, v69, int32(0))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L24
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(v105) <= base.Ui32(v113) {
		v123 = v61
		v124 = v62
		v125 = v105
		goto L9
	} else {
		goto L35
	}
L35:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 104, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 52, 4)))
	m.T0[v120].(func(*base.Module, int32, int32, int32, int32))(m, v108, v61+v113, v105-v113, int32(32))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L24
	} else {
		goto L36
	}
L36:
	;
	v123 = v61
	v124 = v62
	v125 = v105
	goto L9
L37:
	;
	goto L8
}
