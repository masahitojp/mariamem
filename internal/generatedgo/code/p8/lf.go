package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_lf_dynarray_lvalue(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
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
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	v15 = int32(5)
	v18 = int32(16)
	goto L1
L1:
	;
	v24 = v15 - int32(1)
	v28 = v18 - int32(4)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(16003196))), 0, 4)))
	if base.Ui32(l1) < base.Ui32(v29) {
		v15 = v24
		v18 = v28
		goto L1
	} else {
		goto L3
	}
L2:
	;
	v31 = l1 - v29
	v32 = l0 + v28
	if int32(0) < v24-int32(1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L2
L4:
	;
	return v138
L5:
	;
	v41 = v24
	v43 = v28 + int32(16003216)
	v44 = v31
	v45 = v32
	goto L8
L6:
	;
	v89 = v31
	v90 = v32
	goto L7
L7:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if v94 != 0 {
		v130 = v94
		goto L20
	} else {
		goto L21
	}
L8:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v49 != 0 {
		v68 = v49
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v89 = v76
	v90 = v79
	goto L7
L10:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v74 = base.I32_div_u_s(v44, v73)
	v76 = v44 - v74*v73
	v79 = v68 + v74<<(uint(int32(2))%32)
	v80 = int32(1)
	v81 = v41 - v80
	if v80 < v81 {
		v41 = v81
		v43 = v43 - int32(4)
		v44 = v76
		v45 = v79
		goto L8
	} else {
		goto L19
	}
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895588, 0, 4)))
	v55 = F_my_malloc(m, int32(1024), int32(48))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	if v55 == int32(0) {
		v138 = int32(0)
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v61 = int32(0)
	v63 = base.AtomicRmwCmpxchg32(m, v45, v61, v61, v55)
	if v63 == v61 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v68 = v55
	goto L10
L16:
	;
	goto L17
L17:
	;
	F_my_free(m, v55)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v68 = v63
	goto L10
L19:
	;
	goto L9
L20:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v138 = v130 + v134*v89
	goto L4
L21:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895588, 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v101 = int32(4)
	if base.Ui32(v98) <= base.Ui32(v101) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v104 = v101
	goto L24
L23:
	;
	v104 = v98
	goto L24
L24:
	;
	v107 = F_my_malloc(m, v98<<(uint(int32(8))%32)+v104, int32(48))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L12
	} else {
		goto L25
	}
L25:
	;
	if v107 == int32(0) {
		v138 = int32(0)
		goto L4
	} else {
		goto L26
	}
L26:
	;
	v112 = v107 + int32(4)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v114 = base.I32_rem_u_s(v112, v113)
	if v114 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v117 = v113 - v114
	goto L29
L28:
	;
	v117 = int32(0)
	goto L29
L29:
	;
	v118 = v112 + v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118-int32(4))), 0, 4))) = v107
	v122 = int32(0)
	v124 = base.AtomicRmwCmpxchg32(m, v90, v122, v122, v118)
	if v124 == v122 {
		v130 = v118
		goto L20
	} else {
		goto L30
	}
L30:
	;
	F_my_free(m, v107)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L12
	} else {
		goto L31
	}
L31:
	;
	v130 = v124
	goto L20
}
