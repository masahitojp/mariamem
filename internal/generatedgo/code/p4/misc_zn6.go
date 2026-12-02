package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v5
	if l1 == l2 {
		v30 = v5
	} else {
		if l2 == int32(0) {
			v30 = v5
		} else {
			if l2 == int32(18519724) {
				v30 = v5
			} else {
				v13 = int32(16)
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13)), 0, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v13)), 0, 4)))
				if v15 == v18 {
					v30 = v5
				} else {
					if l1 == int32(18519724) {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
						v23 = base.I32_rem_u_s(l0, v22)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v23
						if v23 == int32(0) {
							v30 = v5
						} else {
							v30 = int32(1)
						}
					} else {
						v30 = int32(1)
					}
				}
			}
		}
	}
	return v30
}
func F__ZN6in_rowD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16213612)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(16213792)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v94 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12-int32(4))), 0, 4)))
	if v17 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v29 = v12 + v17<<(uint(int32(4))%32)
	goto L4
L4:
	;
	v33 = v29 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16213792)
	v37 = v29 - int32(8)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v38 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	if v12 != v33 {
		v29 = v33
		goto L4
	} else {
		goto L17
	}
L7:
	;
	v42 = v29 - int32(4)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v43 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v46 = int32(0)
	v49 = v46
	v50 = v43
	v51 = v46
	goto L9
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v49)), 0, 4)))
	if v59 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L6
L11:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	m.T0[v61].(func(*base.Module, int32))(m, v59)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v67 = v50
	goto L13
L13:
	;
	v71 = v51 + int32(1)
	if base.Ui32(v71) < base.Ui32(v67) {
		v49 = v49 + int32(4)
		v50 = v67
		v51 = v71
		goto L9
	} else {
		goto L16
	}
L14:
	;
	return int32(0)
L15:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v67 = v66
	goto L13
L16:
	;
	goto L10
L17:
	;
	goto L5
L18:
	;
	return l0
L19:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v97 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v100 = int32(0)
	v103 = v100
	v104 = v97
	v105 = v100
	goto L21
L21:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v103)), 0, 4)))
	if v113 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L18
L23:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	m.T0[v115].(func(*base.Module, int32))(m, v113)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L14
	} else {
		goto L26
	}
L24:
	;
	v119 = v104
	goto L25
L25:
	;
	v123 = v105 + int32(1)
	if base.Ui32(v123) < base.Ui32(v119) {
		v103 = v103 + int32(4)
		v104 = v119
		v105 = v123
		goto L21
	} else {
		goto L27
	}
L26:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v119 = v118
	goto L25
L27:
	;
	goto L22
}
