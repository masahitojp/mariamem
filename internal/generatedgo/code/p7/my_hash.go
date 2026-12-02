package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hash_first(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if l2 != 0 {
		v10 = l2
		v11 = l2
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v10 = int32(0)
		v11 = v9
	}
	v12 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, v7, l1, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = F_my_hash_first_from_hash_value(m, l0, v12, l1, v10, l3)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			return
		}
	}
}
func F_my_hash_sort(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	base.Simd_p_fx328(m, v7)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	m.T0[v20].(func(*base.Module, int32, int32, int32, int32))(m, v7, l0, l1, l2)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		m.G0 = v7 + int32(32)
		return v25
	}
}
func F_my_hash_sort_latin1_de(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v124 int32
	_ = v124
	v7 = l2 + l3
	if base.Ui32(l3) < base.Ui32(int32(21)) {
		v55 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v55) <= base.Ui32(l2) {
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v11 = v7 & int32(-4)
	if base.Ui32(v11) <= base.Ui32(l2) {
		v55 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(v7) <= base.Ui32(v11) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v35 = (l2 + int32(3)) & int32(-4)
	if base.Ui32(v11) <= base.Ui32(v35) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v29 = v7
	goto L4
L6:
	;
	goto L7
L7:
	;
	v15 = v7
	goto L8
L8:
	;
	v21 = v15 - int32(1)
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v22 != int32(32) {
		v55 = v15
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v29 = v21
	goto L4
L10:
	;
	if base.Ui32(v11) < base.Ui32(v21) {
		v15 = v21
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v55 = v29
	goto L1
L13:
	;
	goto L14
L14:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29-int32(1))), 0, 1))))
	if v39 != int32(32) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v55 = v29
	goto L1
L16:
	;
	goto L17
L17:
	;
	v45 = v29
	goto L18
L18:
	;
	if base.Ui32(v45) <= base.Ui32(v35) {
		v55 = v45
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v55 = v45
	goto L1
L20:
	;
	v50 = v45 - int32(4)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v51 == int32(538976288) {
		v45 = v50
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	return
L23:
	;
	v62 = v55
	goto L24
L24:
	;
	v68 = v62 - int32(1)
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if v69 == int32(32) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v75 = l2
	goto L30
L26:
	;
	if base.Ui32(l2) < base.Ui32(v68) {
		v62 = v68
		goto L24
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	goto L25
L29:
	;
	goto L22
L30:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 15914864, 1))))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v81 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L22
L32:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 15915120, 1))))
	if v101 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L33:
	;
	m.T0[v81].(func(*base.Module, int32, int32))(m, l0, v80)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v84 + int32(3)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v84+v88&int32(63))*v80 + v88<<(uint(int32(8))%32) ^ v88
	goto L32
L36:
	;
	return
L37:
	;
	goto L32
L38:
	;
	v124 = v75 + int32(1)
	if base.Ui32(v124) < base.Ui32(v62) {
		v75 = v124
		goto L30
	} else {
		goto L44
	}
L39:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v104 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	m.T0[v104].(func(*base.Module, int32, int32))(m, l0, v101)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L36
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v107 + int32(3)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v107+v111&int32(63))*v101 + v111<<(uint(int32(8))%32) ^ v111
	goto L38
L43:
	;
	goto L38
L44:
	;
	goto L31
}
func F_my_hash_sort_utf16_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v12 == int32(0) {
			if v10 != 0 {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v19 = v17
				v20 = l2
				v21 = v16
				for {
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
					v27 = v21 + int32(3)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v27
					v36 = v25*(v21+v19&int32(63)) + v19<<(uint(int32(8))%32) ^ v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v36
					v39 = v20 + int32(1)
					if base.Ui32(v39) < base.Ui32(v10+l2) {
						v19 = v36
						v20 = v39
						v21 = v27
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			return
		} else {
			m.T0[v12].(func(*base.Module, int32, int32, int32))(m, l0, l2, v10)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F_my_hash_sort_utf16_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v118 int32
	_ = v118
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return
L2:
	;
	v18 = l2 + l3
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v24 = l2
	goto L3
L3:
	;
	v35 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v14+int32(12), v24, v18)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	return
L6:
	;
	if v35 <= int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if base.Ui32(v40) <= base.Ui32(v41) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v61 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(base.Ui32(v40)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v49 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v58 = int32(65533)
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v58
	v60 = v58
	goto L8
L12:
	;
	v60 = v40
	goto L8
L13:
	;
	goto L14
L14:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v40&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v58 = v57
	goto L11
L15:
	;
	v118 = v24 + v35
	if base.Ui32(v118) < base.Ui32(v18) {
		v24 = v118
		goto L3
	} else {
		goto L23
	}
L16:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v99 + int32(3)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v99+v103&int32(63))*(v96&int32(255)) + v103<<(uint(int32(8))%32) ^ v103
	goto L15
L17:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v64 + int32(3)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v75 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v64+v68&int32(63))*(v60&int32(255)) + v68<<(uint(v75)%32) ^ v68
	v96 = int32(base.Ui32(v60) >> (uint(v75) % 32))
	goto L16
L18:
	;
	goto L19
L19:
	;
	m.T0[v61].(func(*base.Module, int32, int32))(m, l0, v60&int32(255))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v88 = int32(base.Ui32(v86) >> (uint(int32(8)) % 32))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v89 == int32(0) {
		v96 = v88
		goto L16
	} else {
		goto L21
	}
L21:
	;
	m.T0[v89].(func(*base.Module, int32, int32))(m, l0, v88&int32(255))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	goto L15
L23:
	;
	goto L4
}
func F_my_hash_sort_utf8mb3_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	v9 = l2 + l3
	if base.Ui32(l3) < base.Ui32(int32(21)) {
		v67 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v67) <= base.Ui32(l2) {
		v90 = v67
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v13 = v9 & int32(-4)
	if base.Ui32(v13) <= base.Ui32(l2) {
		v67 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(v9) <= base.Ui32(v13) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v41 = (l2 + int32(3)) & int32(-4)
	if base.Ui32(v13) <= base.Ui32(v41) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v33 = v9
	goto L4
L6:
	;
	goto L7
L7:
	;
	v21 = v9
	goto L8
L8:
	;
	v25 = v21 - int32(1)
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v26 != int32(32) {
		v67 = v21
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v33 = v25
	goto L4
L10:
	;
	if base.Ui32(v13) < base.Ui32(v25) {
		v21 = v25
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v67 = v33
	goto L1
L13:
	;
	goto L14
L14:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-int32(1))), 0, 1))))
	if v45 != int32(32) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v67 = v33
	goto L1
L16:
	;
	goto L17
L17:
	;
	v51 = v33
	goto L18
L18:
	;
	if base.Ui32(v51) <= base.Ui32(v41) {
		v67 = v51
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v67 = v51
	goto L1
L20:
	;
	v58 = v51 - int32(4)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v59 == int32(538976288) {
		v51 = v58
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	if l2 == v90 {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v76 = v67
	goto L24
L24:
	;
	v80 = v76 - int32(1)
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v81 != int32(32) {
		v90 = v76
		goto L22
	} else {
		goto L26
	}
L25:
	;
	v90 = v80
	goto L22
L26:
	;
	if base.Ui32(l2) < base.Ui32(v80) {
		v76 = v80
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	return
L29:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(68))), 0, 4)))
	v99 = l2
	goto L30
L30:
	;
	v105 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	v107 = v105 & int32(255)
	if int32(0) <= v105 {
		v161 = v107
		v164 = int32(1)
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L28
L32:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	if base.Ui32(v165) < base.Ui32(v161) {
		v182 = v161
		goto L45
	} else {
		goto L46
	}
L33:
	;
	if base.Ui32(v105) < base.Ui32(int32(-62)) {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(v105) <= base.Ui32(int32(-33)) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if base.Ui32(v90) < base.Ui32(v99+int32(2)) {
		goto L28
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v105) {
		goto L28
	} else {
		goto L40
	}
L38:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1, 1))))
	v122 = (v118 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v122) {
		goto L28
	} else {
		goto L39
	}
L39:
	;
	v161 = v107<<(uint(int32(6))%32)&int32(1984) | v122
	v164 = int32(2)
	goto L32
L40:
	;
	if base.Ui32(v90) < base.Ui32(v99+int32(3)) {
		goto L28
	} else {
		goto L41
	}
L41:
	;
	v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1, 1))))
	if int32(-65) < v136 {
		goto L28
	} else {
		goto L42
	}
L42:
	;
	v139 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 2, 1))))
	if int32(-65) < v139 {
		goto L28
	} else {
		goto L43
	}
L43:
	;
	if base.B2i32(v105 == int32(-32))&base.B2i32(base.Ui32(v136) < base.Ui32(int32(-96))) != 0 {
		goto L28
	} else {
		goto L44
	}
L44:
	;
	v147 = int32(63)
	v161 = v139&v147 | (v107<<(uint(int32(12))%32)&int32(61440) | v136&v147<<(uint(int32(6))%32))
	v164 = int32(3)
	goto L32
L45:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v184 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(base.Ui32(v161)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v173 == int32(0) {
		v182 = v161
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v161&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v182 = v181
	goto L45
L48:
	;
	v237 = v99 + v164
	if base.Ui32(v237) < base.Ui32(v90) {
		v99 = v237
		goto L30
	} else {
		goto L58
	}
L49:
	;
	m.T0[v209].(func(*base.Module, int32, int32))(m, l0, v208&int32(255))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L54
	} else {
		goto L57
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v215 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v214&int32(63)+v215)*(v213&int32(255)) + v214<<(uint(int32(8))%32) ^ v214
	goto L48
L51:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v195 = int32(8)
	v213 = int32(base.Ui32(v182) >> (uint(v195) % 32))
	v214 = (v187+v188&int32(63))*(v182&int32(255)) + v188<<(uint(v195)%32) ^ v188
	v215 = v187 + int32(3)
	goto L50
L52:
	;
	goto L53
L53:
	;
	m.T0[v184].(func(*base.Module, int32, int32))(m, l0, v182&int32(255))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	return
L55:
	;
	v208 = int32(base.Ui32(v182) >> (uint(int32(8)) % 32))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v209 != 0 {
		goto L49
	} else {
		goto L56
	}
L56:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v213 = v208
	v214 = v210
	v215 = v211
	goto L50
L57:
	;
	goto L48
L58:
	;
	goto L31
}
func F_my_hash_sort_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	v8 = l2 + l3
	if base.Ui32(l3) < base.Ui32(int32(21)) {
		v62 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v62) <= base.Ui32(l2) {
		v83 = v62
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v12 = v8 & int32(-4)
	if base.Ui32(v12) <= base.Ui32(l2) {
		v62 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(v8) <= base.Ui32(v12) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v38 = (l2 + int32(3)) & int32(-4)
	if base.Ui32(v12) <= base.Ui32(v38) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v31 = v8
	goto L4
L6:
	;
	goto L7
L7:
	;
	v19 = v8
	goto L8
L8:
	;
	v23 = v19 - int32(1)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v24 != int32(32) {
		v62 = v19
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v31 = v23
	goto L4
L10:
	;
	if base.Ui32(v12) < base.Ui32(v23) {
		v19 = v23
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v62 = v31
	goto L1
L13:
	;
	goto L14
L14:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(1))), 0, 1))))
	if v42 != int32(32) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v62 = v31
	goto L1
L16:
	;
	goto L17
L17:
	;
	v48 = v31
	goto L18
L18:
	;
	if base.Ui32(v48) <= base.Ui32(v38) {
		v62 = v48
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v62 = v48
	goto L1
L20:
	;
	v54 = v48 - int32(4)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v55 == int32(538976288) {
		v48 = v54
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	F_my_hash_sort_utf8mb4_nopad(m, l0, l1, l2, v83-l2)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v70 = v62
	goto L24
L24:
	;
	v74 = v70 - int32(1)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v75 != int32(32) {
		v83 = v70
		goto L22
	} else {
		goto L26
	}
L25:
	;
	v83 = v74
	goto L22
L26:
	;
	if base.Ui32(l2) < base.Ui32(v74) {
		v70 = v74
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	return
L29:
	;
	return
}
