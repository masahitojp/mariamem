package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10__cxxabiv129__pointer_to_member_type_info9can_catchEPKNS_16__shim_type_infoERPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v6 == int32(8960152) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v9 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v24&int32(24) != 0 {
		goto L13
	} else {
		goto L14
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v20
	return int32(1)
L5:
	;
	v14 = F___dynamic_cast(m, v9, int32(8959668), int32(8959860), int32(0))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v20 = int32(8959980)
	goto L4
L8:
	;
	return int32(0)
L9:
	;
	if v14 != 0 {
		v20 = int32(8959972)
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	return v107
L12:
	;
	v77 = int32(0)
	v81 = F___dynamic_cast(m, l1, int32(8959668), int32(8959912), v77)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L8
	} else {
		goto L29
	}
L13:
	;
	v42 = int32(1)
	if l0 == l1 {
		v107 = v42
		goto L11
	} else {
		goto L19
	}
L14:
	;
	v30 = F___dynamic_cast(m, l1, int32(8959668), int32(8959764), int32(0))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	if v30 == int32(0) {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 1))))
	if v34&int32(24) != 0 {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v37 != v6 {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	return int32(1)
L19:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if v48 == int32(0) {
		v71 = v47
		v72 = v48
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v72-v71 == int32(0) {
		v107 = v42
		goto L11
	} else {
		goto L28
	}
L21:
	;
	goto L20
L22:
	;
	if v47 != v48 {
		v71 = v47
		v72 = v48
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v52 = int32(1)
	v56 = v44 + v52
	v57 = v6 + v52
	goto L24
L24:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v61 == int32(0) {
		v71 = v60
		v72 = v61
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v71 = v60
	v72 = v61
	goto L21
L26:
	;
	v64 = int32(1)
	if v60 == v61 {
		v56 = v56 + v64
		v57 = v57 + v64
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	goto L12
L29:
	;
	if v81 == int32(0) {
		v107 = v77
		goto L11
	} else {
		goto L30
	}
L30:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	if v85&(v24^int32(-1))&int32(7) != 0 {
		v107 = v77
		goto L11
	} else {
		goto L31
	}
L31:
	;
	if v24&(v85^int32(-1))&int32(96) != 0 {
		v107 = v77
		goto L11
	} else {
		goto L32
	}
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	if v97 != v99 {
		v107 = v77
		goto L11
	} else {
		goto L33
	}
L33:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	v107 = base.B2i32(v102 == v104)
	goto L11
}
