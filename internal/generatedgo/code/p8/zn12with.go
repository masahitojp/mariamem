package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12With_element31find_first_sq_rec_ref_in_selectEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v54 int32
	_ = v54
	var v67 int32
	_ = v67
	var v71 int64
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int64
	_ = v107
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v8 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = v8
	goto L4
L4:
	;
	v26 = v18 + int32(12)
	goto L7
L5:
	;
	return int32(0)
L6:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v150 != 0 {
		v18 = v150
		goto L4
	} else {
		goto L49
	}
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v31 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L8:
	;
	return v143
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 324, 4)))
	if v34 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v36 = v34
	goto L14
L12:
	;
	goto L13
L13:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if v67 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 180, 4)))
	if v42 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v54 != 0 {
		v36 = v54
		goto L14
	} else {
		goto L22
	}
L17:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 600, 4)))
	if v43 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 184, 4)))
	if v44 == int32(0) {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v47 != v14 {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 200, 8)))
	if v13&v49 != int64(0) {
		v143 = v36
		goto L10
	} else {
		goto L21
	}
L21:
	;
	goto L16
L22:
	;
	goto L15
L23:
	;
	if v139 == int32(0) {
		v26 = v31
		goto L7
	} else {
		goto L48
	}
L24:
	;
	v139 = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v76 = v67
	goto L27
L27:
	;
	v84 = v76 + int32(12)
	goto L30
L28:
	;
	v139 = int32(0)
	goto L23
L29:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v130 != 0 {
		v76 = v130
		goto L27
	} else {
		goto L47
	}
L30:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v89 == int32(0) {
		goto L29
	} else {
		goto L32
	}
L31:
	;
	v139 = v124
	goto L23
L32:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 324, 4)))
	if v92 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L31
L34:
	;
	v94 = v92
	goto L37
L35:
	;
	goto L36
L36:
	;
	v120 = F__ZN12With_element31find_first_sq_rec_ref_in_selectEP13st_select_lex(m, l0, v89)
	mBase = m.M
	if v120 == int32(0) {
		v84 = v89
		goto L30
	} else {
		goto L46
	}
L37:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 180, 4)))
	if v100 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L36
L39:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	if v112 != 0 {
		v94 = v112
		goto L37
	} else {
		goto L45
	}
L40:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 600, 4)))
	if v101 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 184, 4)))
	if v102 == int32(0) {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v105 != v72 {
		goto L39
	} else {
		goto L43
	}
L43:
	;
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 200, 8)))
	if v71&v107 != int64(0) {
		v124 = v94
		goto L33
	} else {
		goto L44
	}
L44:
	;
	goto L39
L45:
	;
	goto L38
L46:
	;
	v124 = v120
	goto L33
L47:
	;
	goto L28
L48:
	;
	v143 = v139
	goto L10
L49:
	;
	goto L5
}
