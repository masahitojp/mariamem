package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_next_item(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v2
	return v2
}
func F_normalize_dirname(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	v6 = m.G0
	v8 = v6 - int32(1056)
	m.G0 = v8
	if l1 == v8 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L6
L2:
	;
	v37 = l1
	goto L3
L3:
	;
	v48 = v37 - int32(1)
	v50 = v37
	goto L13
L4:
	;
	v37 = v8 + int32(528)
	goto L3
L5:
	;
	goto L4
L6:
	;
	v17 = v8 + int32(528)
	v18 = l1
	v19 = int32(512)
	goto L7
L7:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v21)
	if v21 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L8:
	;
	goto L5
L9:
	;
	v25 = int32(1)
	v30 = v19 - v25
	if v30 != 0 {
		v17 = v17 + v25
		v18 = v18 + v25
		v19 = v30
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1052, 4)))
	v82 = int32(512) - v78
	if v82 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(1052))), 0, 4))) = v75 - v8
	goto L11
L13:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v51 != int32(47) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	if v65 == int32(47) {
		goto L26
	} else {
		goto L27
	}
L15:
	;
	goto L14
L16:
	;
	v48 = v66
	v50 = v50 + int32(1)
	goto L13
L17:
	;
	if v51 != 0 {
		v66 = v48
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v66 = v50
	goto L16
L20:
	;
	v54 = int32(510)
	v57 = v48 - v37 + int32(1)
	if v54 <= v57 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v60 = v54
	goto L23
L22:
	;
	v60 = v57
	goto L23
L23:
	;
	v61 = F_strmake(m, v8, v37, v60)
	mBase = m.M
	if v61 == v8 {
		v75 = v8
		goto L12
	} else {
		goto L24
	}
L24:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61-int32(1))), 0, 1))))
	if v65 != 0 {
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v75 = v61
	goto L12
L26:
	;
	v75 = v61
	goto L12
L27:
	;
	goto L28
L28:
	;
	v71 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v71)
	v75 = v61 + int32(1)
	goto L12
L29:
	;
	v104 = F_strlen(m, v8)
	mBase = m.M
	if v104 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L30:
	;
	goto L29
L31:
	;
	v86 = v8 + v78
	v87 = v37 + v57
	v88 = v82
	goto L32
L32:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v90)
	if v90 == int32(0) {
		goto L30
	} else {
		goto L34
	}
L33:
	;
	goto L30
L34:
	;
	v94 = int32(1)
	v99 = v88 - v94
	if v99 != 0 {
		v86 = v86 + v94
		v87 = v87 + v94
		v88 = v99
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v120 = F_cleanup_dirname(m, l0, v8)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v8-int32(1))), 0, 1))))
	if v110 == int32(47) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v113 = int32(511)
	if base.Ui32(v113) <= base.Ui32(v104) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v116 = v113
	goto L41
L40:
	;
	v116 = v104
	goto L41
L41:
	;
	v118 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v116)), 0, 2))) = uint16(v118)
	goto L36
L42:
	;
	return int32(0)
L43:
	;
	m.G0 = v8 + int32(1056)
	return v120
}
func F_not_json_chr(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-2)
	return int32(1)
}
func F_null_post_read_hook(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != int32(0))
}
