package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CTX_GetCertManager(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		return v6
	}
}
func F_wolfSSL_CTX_SetMinEccKey_Sz(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v4 = int32(-173)
	if l0 == int32(0) {
		v19 = v4
	} else {
		if l1 < int32(0) {
			v19 = v4
		} else {
			v14 = int32(base.Ui32((l1+int32(7))&int32(65528)) >> (uint(int32(3)) % 32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 2))) = uint16(v14)
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 2))) = uint16(v14)
			v19 = int32(1)
		}
	}
	return v19
}
func F_wolfSSL_CTX_SetTmpEC_DHE_Sz(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	if l0 == int32(0) {
		return int32(-173)
	} else {
		if l1 != 0 {
			v14 = l1
			if base.Ui32((v14-int32(67))&int32(65535)) < base.Ui32(int32(65497)) {
				v25 = int32(-173)
			} else {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 2))) = uint16(v14)
				v25 = int32(1)
			}
			return v25
		} else {
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
			if v8 != int32(3) {
				v25 = int32(1)
				return v25
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
				if v11 != 0 {
					v14 = v11
					if base.Ui32((v14-int32(67))&int32(65535)) < base.Ui32(int32(65497)) {
						v25 = int32(-173)
					} else {
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 2))) = uint16(v14)
						v25 = int32(1)
					}
					return v25
				} else {
					return int32(-173)
				}
			}
		}
	}
}
func F_wolfSSL_CTX_get_min_proto_version(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	if l0 == int32(0) {
		return int32(769)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
		if v6&int32(64) != 0 {
			return int32(0)
		} else {
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
			v15 = (v11 - int32(1)) & int32(255)
			if base.Ui32(v15) < base.Ui32(int32(4)) {
				v21 = v15 + int32(769)
			} else {
				v21 = int32(0)
			}
			return v21
		}
	}
}
func F_wolfSSL_CTX_mutual_auth(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 1))))
		if v8 != 0 {
			return int32(-344)
		} else {
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
			v18 = v11&int32(247) | l1<<(uint(int32(3))%32)&int32(8)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v18)
			return int32(0)
		}
	}
}
func F_wolfSSL_CTX_no_ticket_TLSv13(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(-173)
	if l0 == int32(0) {
		v32 = v8
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 14, 2))) = uint16(v12)
		v15 = v6 + int32(14)
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		v17 = int32(3)
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
		if base.B2i32(v16 == v17)&base.B2i32(base.Ui32(v17) < base.Ui32(v19)) == int32(0) {
			v32 = v8
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2, 1))))
			if v28 == int32(1) {
				v31 = int32(-344)
			} else {
				v31 = int32(0)
			}
			v32 = v31
		}
	}
	m.G0 = v6 + int32(16)
	return v32
}
func F_wolfSSL_CTX_set_group_messages(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))))
		v8 = v6 | int32(16)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))) = uint8(v8)
		return int32(1)
	}
}
func F_wolfSSL_CTX_set_groups(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v163 int32
	_ = v163
	v3 = l2
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v163 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v163
L2:
	;
	if l1 == int32(0) {
		v163 = v13
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(10) < v3 {
		v163 = v13
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v21)
	v24 = v11 + int32(14)
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
	goto L5
L5:
	;
	if base.B2i32(v25 == int32(3))&base.B2i32(v28 != int32(0)) == int32(0) {
		v163 = v13
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v34 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 1))) = uint8(v34)
	v37 = l0 + int32(344)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v38 == v34 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	if int32(0) < v3 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v41 == int32(10) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v63 = v38
	v68 = v37
	goto L11
L10:
	;
	v47 = v38
	goto L12
L11:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v63, l1)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	if v52 == int32(0) {
		goto L7
	} else {
		goto L14
	}
L13:
	;
	v63 = v52
	v68 = v47 + int32(16)
	goto L11
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v55 != int32(10) {
		v47 = v52
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	return int32(0)
L17:
	;
	goto L7
L18:
	;
	v90 = l1
	v92 = l0 + int32(244)
	v93 = v3
	goto L21
L19:
	;
	goto L20
L20:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 1))) = uint8(v3)
	v163 = int32(1)
	goto L1
L21:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))))
	v98 = F_wolfSSL_CTX_UseSupportedCurve(m, l0, v97)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L16
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	if v98 != int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v102 == int32(0) {
		v163 = v98
		goto L1
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))) = uint16(v139)
	v146 = v93 - int32(1)
	if v146 != 0 {
		v90 = v90 + int32(4)
		v92 = v92 + int32(2)
		v93 = v146
		goto L21
	} else {
		goto L36
	}
L27:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v105 != int32(10) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v109 = v102
	goto L31
L29:
	;
	v125 = v102
	v132 = v37
	goto L30
L30:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v125, v125)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L16
	} else {
		goto L35
	}
L31:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 4)))
	if v116 == int32(0) {
		v163 = v98
		goto L1
	} else {
		goto L33
	}
L32:
	;
	v125 = v116
	v132 = v109 + int32(16)
	goto L30
L33:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	if v119 != int32(10) {
		v109 = v116
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v163 = v98
	goto L1
L36:
	;
	goto L22
}
func F_wolfSSL_CTX_set_timeout(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		if l1 != 0 {
			v8 = l1
		} else {
			v8 = int32(500)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v8
		return int32(1)
	}
}
