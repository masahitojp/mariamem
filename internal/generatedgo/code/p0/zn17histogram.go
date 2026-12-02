package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Histogram_json_hb11find_bucketEPK5FieldPKhPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v11 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v11
	v15 = (v10 - v9) >> (uint(int32(5)) % 32)
	v17 = v15 - v11
	if int32(3) <= v15 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v144
	return v141
L2:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if (v101-v102)>>(uint(int32(5))%32)-int32(1) != v57 {
		goto L39
	} else {
		goto L40
	}
L3:
	;
	v25 = v17
	v26 = int32(0)
	goto L6
L4:
	;
	v63 = v17
	goto L5
L5:
	;
	v67 = int32(0)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 11, 1))))
	if v70 < v67 {
		goto L24
	} else {
		goto L25
	}
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v32 = int32(base.Ui32(v25+v26) >> (uint(int32(1)) % 32))
	v35 = v29 + v32<<(uint(int32(5))%32)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v37 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 11, 1))))
	if v37 < int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v54 != 0 {
		goto L2
	} else {
		goto L23
	}
L8:
	;
	v40 = v36
	goto L10
L9:
	;
	v40 = v35
	goto L10
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 284, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32, int32) int32)(m, l1, v40, l2)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v43 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	return v32
L14:
	;
	goto L15
L15:
	;
	v53 = base.B2i32(v43 < int32(0))
	if v43 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v54 = v32
	goto L18
L17:
	;
	v54 = v26
	goto L18
L18:
	;
	if v43 < int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v57 = v25
	goto L21
L20:
	;
	v57 = v32
	goto L21
L21:
	;
	if v54+int32(1) < v57 {
		v25 = v57
		v26 = v54
		goto L6
	} else {
		goto L22
	}
L22:
	;
	goto L7
L23:
	;
	v63 = v57
	goto L5
L24:
	;
	v73 = v69
	goto L26
L25:
	;
	v73 = v68
	goto L26
L26:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 284, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, v73)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L11
	} else {
		goto L27
	}
L27:
	;
	if v76 <= int32(0) {
		v141 = v67
		v144 = v76
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v83 = v80 + v63<<(uint(int32(5))%32)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 11, 1))))
	if v85 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v88 = v84
	goto L31
L30:
	;
	v88 = v83
	goto L31
L31:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 284, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, v88)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L11
	} else {
		goto L32
	}
L32:
	;
	v95 = base.B2i32(int32(0) <= v91)
	if int32(0) <= v91 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v96 = v91
	goto L35
L34:
	;
	v96 = int32(1)
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v96
	if int32(0) <= v91 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v99 = v63
	goto L38
L37:
	;
	v99 = int32(0)
	goto L38
L38:
	;
	return v99
L39:
	;
	return v54
L40:
	;
	goto L41
L41:
	;
	v112 = v102 + v57<<(uint(int32(5))%32)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 11, 1))))
	if v114 < int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v117 = v113
	goto L44
L43:
	;
	v117 = v112
	goto L44
L44:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 284, 4)))
	v120 = m.T0[v119].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, v117)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L11
	} else {
		goto L45
	}
L45:
	;
	if int32(0) <= v120 {
		v141 = v57
		v144 = v120
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v127 = v124 + v54<<(uint(int32(5))%32)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 11, 1))))
	if v129 < int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v132 = v128
	goto L49
L48:
	;
	v132 = v127
	goto L49
L49:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 284, 4)))
	v135 = m.T0[v134].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, v132)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L11
	} else {
		goto L50
	}
L50:
	;
	v141 = v54
	v144 = v135
	goto L1
}
func F__ZN17Histogram_json_hb19init_for_collectionEP11st_mem_root19enum_histogram_typey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = l3
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = uint32(v4)
	return
}
