package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_OBJ_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	v8 = int32(-1)
	if l0 == int32(0) {
		v116 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v116
L2:
	;
	if l1 == int32(0) {
		v116 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v13 == int32(0) {
		v116 = v8
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v16 == int32(0) {
		v116 = v8
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v19 == v20 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v22 = int32(0)
	if v19 == v22 {
		v46 = v22
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v50 != int32(2145000874) {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	return v46
L10:
	;
	goto L9
L11:
	;
	v27 = v13
	v28 = v16
	v29 = v19
	goto L12
L12:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v33 == v34 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v46 = v33 - v34
	goto L10
L14:
	;
	v36 = int32(1)
	v41 = v29 - v36
	if v41 != 0 {
		v27 = v27 + v36
		v28 = v28 + v36
		v29 = v41
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v46 = v22
	goto L10
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v53 != int32(2145000874) {
		v116 = v8
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v58 = base.B2i32(base.Ui32(v20) < base.Ui32(v19))
	if base.Ui32(v20) < base.Ui32(v19) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L20
L22:
	;
	v59 = v19 - v20
	goto L24
L23:
	;
	v59 = v20 - v19
	goto L24
L24:
	;
	if base.Ui32(v19) < base.Ui32(v20) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v61 = v19
	goto L27
L26:
	;
	v61 = v20
	goto L27
L27:
	;
	v62 = int32(4)
	v63 = l1 + v62
	v65 = l0 + v62
	if base.Ui32(v20) < base.Ui32(v19) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v66 = v63
	goto L30
L29:
	;
	v66 = v65
	goto L30
L30:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if base.Ui32(v20) < base.Ui32(v19) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v68 = v65
	goto L33
L32:
	;
	v68 = v63
	goto L33
L33:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v71 = int32(0)
	goto L34
L34:
	;
	v79 = int32(0)
	if v61 == v79 {
		v103 = v79
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v116 = int32(0)
	goto L1
L36:
	;
	if v103 != 0 {
		goto L45
	} else {
		goto L46
	}
L37:
	;
	goto L36
L38:
	;
	v84 = v71 + v69
	v85 = v67
	v86 = v61
	goto L39
L39:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v90 == v91 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v103 = v90 - v91
	goto L37
L41:
	;
	v93 = int32(1)
	v98 = v86 - v93
	if v98 != 0 {
		v84 = v84 + v93
		v85 = v85 + v93
		v86 = v98
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L40
L44:
	;
	v103 = v79
	goto L37
L45:
	;
	v107 = v71 + int32(1)
	if base.Ui32(v107) <= base.Ui32(v59) {
		v71 = v107
		goto L34
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	goto L35
L48:
	;
	v116 = v8
	goto L1
}
func F_wolfSSL_OBJ_ln2nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	v2 = int32(0)
	if l0 == v2 {
		v95 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v95
L2:
	;
	v8 = F_strlen(m, l0)
	mBase = m.M
	if v8 == int32(0) {
		v95 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v13 = base.B2i32(v11 == int32(47))
	v14 = v8 - v13
	if v14 == int32(0) {
		v95 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v17 = l0 + v13
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v14-int32(1))), 0, 1))))
	v24 = v14 - base.B2i32(v21 == int32(61))
	v26 = int32(-2180)
	goto L5
L5:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(18531588))), 0, 4)))
	v34 = F_strlen(m, v33)
	mBase = m.M
	if v34 == v24 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(18531572))), 0, 4)))
	v95 = v91
	goto L1
L7:
	;
	goto L6
L8:
	;
	if v24 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	v88 = v26 + int32(20)
	if v88 != 0 {
		v26 = v88
		goto L5
	} else {
		goto L27
	}
L11:
	;
	if v84 == int32(0) {
		goto L7
	} else {
		goto L26
	}
L12:
	;
	v84 = int32(0)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v41 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v84 = v75 - v77
	goto L11
L16:
	;
	v73 = v33
	v75 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v45 = int32(1)
	v49 = v17 + v45
	v50 = v33
	v51 = v24 - v45
	v52 = v41
	goto L20
L19:
	;
	v73 = v69
	v75 = v71
	goto L15
L20:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v52 != v54 {
		v69 = v50
		v71 = v52
		goto L19
	} else {
		goto L22
	}
L21:
	;
	v69 = v63
	v71 = int32(0)
	goto L19
L22:
	;
	if v54 == int32(0) {
		v69 = v50
		v71 = v52
		goto L19
	} else {
		goto L23
	}
L23:
	;
	if v51 == int32(0) {
		v69 = v50
		v71 = v52
		goto L19
	} else {
		goto L24
	}
L24:
	;
	v60 = int32(1)
	v63 = v50 + v60
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v64 != 0 {
		v49 = v49 + v60
		v50 = v63
		v51 = v51 - v60
		v52 = v64
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	goto L10
L27:
	;
	v95 = v2
	goto L1
}
