package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_AllocDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	if l0 == int32(0) {
		return int32(-173)
	} else {
		if base.Ui32(l2) <= base.Ui32(int32(42)) {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(15943156))), 0, 1))))
			v18 = v17
		} else {
			v18 = int32(3)
		}
		v20 = l1 + int32(20)
		v21 = F_wolfSSL_Malloc(m, v20)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v21
			if v21 == int32(0) {
				return int32(-125)
			} else {
				if v20 != 0 {
					base.MemoryFill(m, v21, int32(0), v20)
				} else {
				}
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4))) = v18
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v32 + int32(20)
				return int32(0)
			}
		}
	}
}
func F_AllocateCtxSuites(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v2 != 0 {
		return int32(0)
	} else {
		v6 = F_wolfSSL_Malloc(m, int32(350))
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v6
			if v6 == int32(0) {
				return int32(-303)
			} else {
				v15 = int32(0)
				base.MemoryFill(m, v6, v15, int32(350))
				return v15
			}
		}
	}
}
func F_alloc_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	v12 = (l1 + int32(15)) & int32(-16)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v13 == int32(0) {
		v55 = l0
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v159
L2:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	v143 = v142 - v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v143
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	v147 = v135 + (v145 - v142)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v148) <= base.Ui32(v143) {
		v159 = v147
		goto L1
	} else {
		goto L30
	}
L3:
	;
	v60 = v12 + int32(16)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v71 = (v61+int32(255))&int32(-256)*int32(base.Ui32(v66)>>(uint(int32(2))%32)) - int32(32)
	if base.Ui32(v71) < base.Ui32(v60) {
		goto L14
	} else {
		goto L15
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if base.Ui32(v12) <= base.Ui32(v16) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v36 = l0
	goto L9
L6:
	;
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))))
	v20 = v18 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))) = uint16(v20)
	if base.Ui32(v18) < base.Ui32(int32(10)) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if base.Ui32(int32(4095)) < base.Ui32(v24) {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v29
	v31 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))) = uint16(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13
	goto L5
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v43 == int32(0) {
		v55 = v36
		goto L3
	} else {
		goto L11
	}
L10:
	;
	if l0 != v36 {
		v135 = v43
		v138 = v36
		goto L2
	} else {
		goto L13
	}
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if base.Ui32(v46) < base.Ui32(v12) {
		v36 = v43
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v49 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))) = uint16(v49)
	v135 = v43
	v138 = v36
	goto L2
L14:
	;
	v73 = v60
	goto L16
L15:
	;
	v73 = v71
	goto L16
L16:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 2))))
	if v74&int32(2) != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v123 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4))) = v120 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v119
	v135 = v119
	v138 = v55
	goto L2
L18:
	;
	v113 = int32(0)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v114 == v113 {
		v159 = v113
		goto L1
	} else {
		goto L28
	}
L19:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521864, 0, 4)))
	v82 = int32(0)
	v84 = (v73 + v78 - int32(1)) & (v82 - v78)
	v86 = F_my_virtual_mem_commit(m, v82, v84)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v107 = F_my_malloc(m, v73, v74<<(uint(int32(16))%32)&int32(65536)|int32(4112))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L22
	} else {
		goto L26
	}
L22:
	;
	return int32(0)
L23:
	;
	if v86 == int32(0) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 2))))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
	m.T0[v97].(func(*base.Module, int64, int32))(m, base.I64_extend_i32_u(v84), v93&int32(1))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v119 = v86
	v120 = v84
	goto L17
L26:
	;
	if v107 != 0 {
		v119 = v107
		v120 = v73
		goto L17
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	m.T0[v114].(func(*base.Module))(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L22
	} else {
		goto L29
	}
L29:
	;
	v159 = v113
	goto L1
L30:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = v150
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v135
	return v147
}
