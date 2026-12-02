package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_myrg_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	v7 = int32(0)
	v14 = F__myrg_init_queue(m, l0, l2, l5)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v18 = m.G1
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v24 != v25 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	return v22
L7:
	;
	return v111
L8:
	;
	v36 = v24
	v39 = v7
	v40 = v7
	v41 = v7
	goto L11
L9:
	;
	goto L10
L10:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v88 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v43 == v36 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L10
L13:
	;
	v67 = v36 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v67
	if v62 != int32(120) {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v46 = F_mi_rkey(m, v42, int32(0), l2, l3, l4, l5)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 336, 2))) = uint16(v40)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 304, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 304, 4))) = v55 | int32(1)
	v60 = F_mi_rkey(m, v42, int32(0), l2, v39, v41, l5)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L18
	}
L17:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 168, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 324, 4)))
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 336, 2))))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 332, 4)))
	v62 = v46
	v63 = v48 + v50
	v64 = v52
	v65 = v53
	goto L13
L18:
	;
	v62 = v60
	v63 = v39
	v64 = v40
	v65 = v41
	goto L13
L19:
	;
	if v62 != 0 {
		v111 = v62
		goto L7
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v67 != v73 {
		v36 = v67
		v39 = v63
		v40 = v64
		v41 = v65
		goto L11
	} else {
		goto L24
	}
L22:
	;
	F_queue_insert(m, l0+int32(84), v36)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	goto L12
L25:
	;
	return int32(120)
L26:
	;
	goto L27
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 304, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 304, 4))) = v97 | int32(2)
	v101 = F__myrg_mi_read_record(m, v96, l1)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v111 = v101
	goto L7
}
