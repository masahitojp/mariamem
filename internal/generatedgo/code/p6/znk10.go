package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10__cxxabiv117__pbase_type_info9can_catchEPKNS_16__shim_type_infoERPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v5&int32(24) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v65
L2:
	;
	if l0 == l1 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v8 = int32(0)
	if l1 == v8 {
		v65 = v8
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v14 = F___dynamic_cast(m, l1, int32(8957532), int32(8957628), int32(0))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v14 == int32(0) {
		v65 = v8
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 1))))
	if v20&int32(24) != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	return base.B2i32(v23 == v24)
L9:
	;
	return int32(1)
L10:
	;
	goto L11
L11:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v37 == int32(0) {
		v60 = v36
		v61 = v37
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v65 = base.B2i32(v61-v60 == int32(0))
	goto L1
L13:
	;
	goto L12
L14:
	;
	if v36 != v37 {
		v60 = v36
		v61 = v37
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v41 = int32(1)
	v45 = v32 + v41
	v46 = v33 + v41
	goto L16
L16:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if v50 == int32(0) {
		v60 = v49
		v61 = v50
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v60 = v49
	v61 = v50
	goto L13
L18:
	;
	v53 = int32(1)
	if v49 == v50 {
		v45 = v45 + v53
		v46 = v46 + v53
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
}
func F__ZNK10__cxxabiv120__si_class_type_info27has_unambiguous_public_baseEPNS_19__dynamic_cast_infoEPvi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if v5 == v7 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
		if v9 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = int32(1)
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v16
			return
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			if v18 != v19 {
				v27 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 1))) = uint8(v27)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v9 + v27
				return
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				if v21 != l2 {
					v27 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 1))) = uint8(v27)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v9 + v27
					return
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
					if v23 != int32(2) {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = l3
						return
					}
				}
			}
		}
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
		m.T0[v36].(func(*base.Module, int32, int32, int32, int32))(m, v34, l1, l2, l3)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNK10__cxxabiv121__vmi_class_type_info16search_above_dstEPNS_19__dynamic_cast_infoEPKvS4_ib(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if l5 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return
L2:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 53, 1))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
	v90 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 2))) = uint16(v90)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v94 = v92 >> (uint(int32(8)) % 32)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v92&int32(1) != 0 {
		goto L33
	} else {
		goto L34
	}
L3:
	;
	v52 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 53, 1))) = uint8(v52)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if l3 != v54 {
		goto L1
	} else {
		goto L18
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v17 == v18 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if l0 == v14 {
		goto L3
	} else {
		goto L8
	}
L7:
	;
	goto L2
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v26 == int32(0) {
		v49 = v25
		v50 = v26
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v50-v49 != 0 {
		goto L2
	} else {
		goto L17
	}
L10:
	;
	goto L9
L11:
	;
	if v25 != v26 {
		v49 = v25
		v50 = v26
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v30 = int32(1)
	v34 = v21 + v30
	v35 = v22 + v30
	goto L13
L13:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v39 == int32(0) {
		v49 = v38
		v50 = v39
		goto L10
	} else {
		goto L15
	}
L14:
	;
	v49 = v38
	v50 = v39
	goto L10
L15:
	;
	v42 = int32(1)
	if v38 == v39 {
		v34 = v34 + v42
		v35 = v35 + v42
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	goto L3
L18:
	;
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))) = uint8(v56)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v58 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v86 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 1))) = uint8(v86)
	return
L20:
	;
	v61 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l2
	if l4 != v61 {
		goto L1
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if l2 == v58 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v67 == int32(1) {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	goto L1
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v71 == int32(2) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v81 + int32(1)
	goto L19
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = l4
	v75 = l4
	goto L30
L29:
	;
	v75 = v71
	goto L30
L30:
	;
	if v75 != int32(1) {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v78 == int32(1) {
		goto L19
	} else {
		goto L32
	}
L32:
	;
	goto L1
L33:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v94)), 0, 4)))
	v102 = v101
	goto L35
L34:
	;
	v102 = v94
	goto L35
L35:
	;
	v104 = int32(2)
	if v92&v104 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v107 = l4
	goto L38
L37:
	;
	v107 = v104
	goto L38
L38:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 20, 4)))
	m.T0[v109].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v96, l1, l2, v102+l3, v107, l5)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	return
L40:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
	v113 = v112 | v89
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 53, 1))))
	v115 = v114 | v88
	if base.Ui32(v95) < base.Ui32(int32(2)) {
		v199 = v115
		v200 = v113
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v203 = int32(1)
	v204 = v199 & v203
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 53, 1))) = uint8(v204)
	v207 = v200 & v203
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))) = uint8(v207)
	goto L1
L42:
	;
	v131 = l0 + int32(24)
	v132 = v112
	v133 = v114
	v134 = v115
	v135 = v113
	goto L43
L43:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 1))))
	if v138 != 0 {
		v199 = v134
		v200 = v135
		goto L41
	} else {
		goto L45
	}
L44:
	;
	v199 = v182
	v200 = v186
	goto L41
L45:
	;
	if v132&int32(1) != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v156 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 2))) = uint16(v156)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(4))), 0, 4)))
	v162 = v160 >> (uint(int32(8)) % 32)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if v160&int32(1) != 0 {
		goto L54
	} else {
		goto L55
	}
L47:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v141 == int32(1) {
		v199 = v134
		v200 = v135
		goto L41
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if v133&int32(1) == int32(0) {
		goto L46
	} else {
		goto L52
	}
L50:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v144&int32(2) != 0 {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	v199 = v134
	v200 = v135
	goto L41
L52:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v151&int32(1) == int32(0) {
		v199 = v134
		v200 = v135
		goto L41
	} else {
		goto L53
	}
L53:
	;
	goto L46
L54:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v162)), 0, 4)))
	v169 = v168
	goto L56
L55:
	;
	v169 = v162
	goto L56
L56:
	;
	v171 = int32(2)
	if v160&v171 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v174 = l4
	goto L59
L58:
	;
	v174 = v171
	goto L59
L59:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 20, 4)))
	m.T0[v176].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v163, l1, l2, v169+l3, v174, l5)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L39
	} else {
		goto L60
	}
L60:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 53, 1))))
	v181 = int32(1)
	v182 = (v179 | v134) & v181
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
	v186 = (v183 | v135) & v181
	v188 = v131 + int32(8)
	if base.Ui32(v188) < base.Ui32(l0+v95<<(uint(int32(3))%32)+int32(16)) {
		v131 = v188
		v132 = v183
		v133 = v179
		v134 = v182
		v135 = v186
		goto L43
	} else {
		goto L61
	}
L61:
	;
	goto L44
}
func F__ZNK10__cxxabiv121__vmi_class_type_info16search_below_dstEPNS_19__dynamic_cast_infoEPKvib(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	v6 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if l4 == v6 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	return
L2:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v224 = v222 >> (uint(int32(8)) % 32)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v222&int32(1) != 0 {
		goto L76
	} else {
		goto L77
	}
L3:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v94 != l2 {
		goto L34
	} else {
		goto L35
	}
L4:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if l0 == v60 {
		goto L3
	} else {
		goto L23
	}
L5:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if l2 != v54 {
		goto L1
	} else {
		goto L21
	}
L6:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v15 == v16 {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	if l0 == v12 {
		goto L5
	} else {
		goto L11
	}
L9:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v15 == v19 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	goto L2
L11:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v27 == int32(0) {
		v50 = v26
		v51 = v27
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v51-v50 != 0 {
		goto L4
	} else {
		goto L20
	}
L13:
	;
	goto L12
L14:
	;
	if v26 != v27 {
		v50 = v26
		v51 = v27
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v31 = int32(1)
	v35 = v22 + v31
	v36 = v23 + v31
	goto L16
L16:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v40 == int32(0) {
		v50 = v39
		v51 = v40
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v50 = v39
	v51 = v40
	goto L13
L18:
	;
	v43 = int32(1)
	if v39 == v40 {
		v35 = v35 + v43
		v36 = v36 + v43
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	goto L5
L21:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v56 == int32(1) {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = l3
	return
L23:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v66 == int32(0) {
		v89 = v65
		v90 = v66
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v90-v89 != 0 {
		goto L2
	} else {
		goto L32
	}
L25:
	;
	goto L24
L26:
	;
	if v65 != v66 {
		v89 = v65
		v90 = v66
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v70 = int32(1)
	v74 = v22 + v70
	v75 = v62 + v70
	goto L28
L28:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v79 == int32(0) {
		v89 = v78
		v90 = v79
		goto L25
	} else {
		goto L30
	}
L29:
	;
	v89 = v78
	v90 = v79
	goto L25
L30:
	;
	v82 = int32(1)
	if v78 == v79 {
		v74 = v74 + v82
		v75 = v75 + v82
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	goto L3
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = l3
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v103 == int32(4) {
		goto L39
	} else {
		goto L40
	}
L34:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if l2 != v96 {
		goto L33
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	if l3 != int32(1) {
		goto L1
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = int32(1)
	return
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = l2
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v209 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v208 + v209
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v212 != v209 {
		goto L1
	} else {
		goto L74
	}
L40:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v106 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = int32(4)
	goto L39
L42:
	;
	goto L43
L43:
	;
	v114 = int32(16)
	v123 = l0 + v114
	v127 = v6
	v128 = v6
	goto L45
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = int32(3)
	if v127 != 0 {
		goto L1
	} else {
		goto L73
	}
L45:
	;
	v129 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 2))) = uint16(v129)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(4))), 0, 4)))
	v135 = v133 >> (uint(int32(8)) % 32)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	if v133&int32(1) != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v187 != 0 {
		goto L69
	} else {
		goto L70
	}
L47:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v135)), 0, 4)))
	v142 = v141
	goto L49
L48:
	;
	v142 = v135
	goto L49
L49:
	;
	v145 = int32(2)
	if v133&v145 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v148 = int32(1)
	goto L52
L51:
	;
	v148 = v145
	goto L52
L52:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 20, 4)))
	m.T0[v150].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v136, l1, l2, v142+l2, v148, l4)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	return
L54:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 1))))
	if v153 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 53, 1))))
	if v156 != int32(1) {
		v180 = v127
		v181 = v128
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v186 = v127
	v187 = v128
	goto L57
L57:
	;
	goto L46
L58:
	;
	v183 = v123 + int32(8)
	if base.Ui32(v183) < base.Ui32(l0+v106<<(uint(int32(3))%32)+v114) {
		v123 = v183
		v127 = v180
		v128 = v181
		goto L45
	} else {
		goto L68
	}
L59:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
	if v159 == int32(1) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v162 != int32(1) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	v174 = int32(1)
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v175&v174 == int32(0) {
		goto L44
	} else {
		goto L67
	}
L63:
	;
	v165 = int32(1)
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v167&int32(2) != 0 {
		v180 = v165
		v181 = v165
		goto L58
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = int32(3)
	return
L66:
	;
	goto L65
L67:
	;
	v180 = v127
	v181 = v174
	goto L58
L68:
	;
	v186 = v180
	v187 = v181
	goto L57
L69:
	;
	v190 = int32(3)
	goto L71
L70:
	;
	v190 = int32(4)
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v190
	if v186 == int32(0) {
		goto L39
	} else {
		goto L72
	}
L72:
	;
	goto L1
L73:
	;
	goto L39
L74:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v215 != int32(2) {
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v218 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 1))) = uint8(v218)
	return
L76:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v224)), 0, 4)))
	v232 = v231
	goto L78
L77:
	;
	v232 = v224
	goto L78
L78:
	;
	v234 = int32(2)
	if v222&v234 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v237 = l3
	goto L81
L80:
	;
	v237 = v234
	goto L81
L81:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 24, 4)))
	m.T0[v239].(func(*base.Module, int32, int32, int32, int32, int32))(m, v226, l1, v232+l2, v237, l4)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L53
	} else {
		goto L82
	}
L82:
	;
	if base.Ui32(v225) < base.Ui32(int32(2)) {
		goto L1
	} else {
		goto L83
	}
L83:
	;
	v248 = l0 + v225<<(uint(int32(3))%32) + int32(16)
	v250 = l0 + int32(24)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v251&int32(2) == int32(0) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	if v251&int32(1) == int32(0) {
		goto L100
	} else {
		goto L101
	}
L85:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v256 != int32(1) {
		goto L84
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v264 = v250
	goto L89
L88:
	;
	goto L87
L89:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 1))))
	if v270 != 0 {
		goto L1
	} else {
		goto L91
	}
L90:
	;
	goto L1
L91:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(4))), 0, 4)))
	v275 = v273 >> (uint(int32(8)) % 32)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	if v273&int32(1) != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+v275)), 0, 4)))
	v282 = v281
	goto L94
L93:
	;
	v282 = v275
	goto L94
L94:
	;
	v284 = int32(2)
	if v273&v284 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v287 = l3
	goto L97
L96:
	;
	v287 = v284
	goto L97
L97:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 24, 4)))
	m.T0[v289].(func(*base.Module, int32, int32, int32, int32, int32))(m, v276, l1, v282+l2, v287, l4)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L53
	} else {
		goto L98
	}
L98:
	;
	v293 = v264 + int32(8)
	if base.Ui32(v293) < base.Ui32(v248) {
		v264 = v293
		goto L89
	} else {
		goto L99
	}
L99:
	;
	goto L90
L100:
	;
	v304 = v250
	goto L103
L101:
	;
	goto L102
L102:
	;
	v343 = v250
	goto L115
L103:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 1))))
	if v310 != 0 {
		goto L1
	} else {
		goto L105
	}
L105:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v311 == int32(1) {
		goto L1
	} else {
		goto L106
	}
L106:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(4))), 0, 4)))
	v318 = v316 >> (uint(int32(8)) % 32)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	if v316&int32(1) != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+v318)), 0, 4)))
	v325 = v324
	goto L109
L108:
	;
	v325 = v318
	goto L109
L109:
	;
	v327 = int32(2)
	if v316&v327 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v330 = l3
	goto L112
L111:
	;
	v330 = v327
	goto L112
L112:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 24, 4)))
	m.T0[v332].(func(*base.Module, int32, int32, int32, int32, int32))(m, v319, l1, v325+l2, v330, l4)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L53
	} else {
		goto L113
	}
L113:
	;
	v336 = v304 + int32(8)
	if base.Ui32(v336) < base.Ui32(v248) {
		v304 = v336
		goto L103
	} else {
		goto L114
	}
L114:
	;
	goto L1
L115:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 1))))
	if v349 != 0 {
		goto L1
	} else {
		goto L117
	}
L116:
	;
	goto L1
L117:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v350 == int32(1) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v353 == int32(1) {
		goto L1
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(4))), 0, 4)))
	v360 = v358 >> (uint(int32(8)) % 32)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	if v358&int32(1) != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L120
L122:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v360)), 0, 4)))
	v367 = v366
	goto L124
L123:
	;
	v367 = v360
	goto L124
L124:
	;
	v369 = int32(2)
	if v358&v369 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v372 = l3
	goto L127
L126:
	;
	v372 = v369
	goto L127
L127:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 24, 4)))
	m.T0[v374].(func(*base.Module, int32, int32, int32, int32, int32))(m, v361, l1, v367+l2, v372, l4)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L53
	} else {
		goto L128
	}
L128:
	;
	v378 = v343 + int32(8)
	if base.Ui32(v378) < base.Ui32(v248) {
		v343 = v378
		goto L115
	} else {
		goto L129
	}
L129:
	;
	goto L116
}
