package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17JOIN_CACHE_HASHED18equal_keys_complexEPhS0_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v180 int32
	_ = v180
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v180 ^ int32(1)
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
	v19 = l1
	v20 = l2
	v22 = v14
	goto L5
L3:
	;
	goto L4
L4:
	;
	v180 = int32(0)
	goto L1
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v30 = v20 + v29
	v31 = v19 + v29
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 27, 1))))
	if v32 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L4
L7:
	;
	v155 = v22 + int32(28)
	if base.Ui32(v155) < base.Ui32(v14+v13*int32(28)) {
		v19 = v153
		v20 = v144
		v22 = v155
		goto L5
	} else {
		goto L39
	}
L8:
	;
	v74 = int32(0)
	v75 = int32(18519724)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 26, 1))))
	switch v76 - int32(1) {
	case 0:
		goto L23
	case 1:
		v129 = v29
		v130 = v74
		v131 = v75
		v132 = v29
		goto L22
	default:
		goto L26
	case 14, 16:
		goto L25
	case 15, 17:
		v119 = v75
		goto L24
	}
L9:
	;
	v68 = v30
	v69 = v19
	v70 = v20
	v71 = v31
	goto L8
L10:
	;
	goto L11
L11:
	;
	v35 = int32(1)
	v36 = v30 + v35
	v38 = v31 + v35
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v40 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v39&int32(255) != v40 {
		v180 = int32(1)
		goto L1
	} else {
		goto L21
	}
L13:
	;
	if v39&int32(255) == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 26, 1))))
	v55 = base.B2i32(base.Ui32((v49-int32(15))&int32(255)) < base.Ui32(int32(4)))
	if base.Ui32((v49-int32(15))&int32(255)) < base.Ui32(int32(4)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v56 = v30 + int32(3)
	goto L17
L16:
	;
	v56 = v36
	goto L17
L17:
	;
	if base.Ui32((v49-int32(15))&int32(255)) < base.Ui32(int32(4)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v59 = v31 + int32(3)
	goto L20
L19:
	;
	v59 = v38
	goto L20
L20:
	;
	v144 = v56
	v153 = v59
	goto L7
L21:
	;
	v64 = int32(1)
	v68 = v36
	v69 = v19 + v64
	v70 = v20 + v64
	v71 = v38
	goto L8
L22:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 108, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v131, v69+v130, v129, v70+v130, v132)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L34
	} else {
		goto L37
	}
L23:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 444, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32) int32)(m, v123)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L34
	} else {
		goto L36
	}
L24:
	;
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))))
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 2))))
	v129 = v121
	v130 = int32(2)
	v131 = v119
	v132 = v120
	goto L22
L25:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 444, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32) int32)(m, v111)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L34
	} else {
		goto L35
	}
L26:
	;
	if base.Ui32(v69) < base.Ui32(v71) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v81 = v69
	v82 = v70
	goto L30
L28:
	;
	goto L29
L29:
	;
	v144 = v68
	v153 = v71
	goto L7
L30:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v92 != v93 {
		v180 = int32(1)
		goto L1
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v95 = int32(1)
	v98 = v81 + v95
	if v98 != v71 {
		v81 = v98
		v82 = v82 + v95
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	return int32(0)
L35:
	;
	v119 = v114
	goto L24
L36:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v129 = v128
	v130 = v74
	v131 = v126
	v132 = v128
	goto L22
L37:
	;
	if v138 != 0 {
		v180 = int32(1)
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v144 = v68 + v130
	v153 = v130 + v71
	goto L7
L39:
	;
	goto L6
}
func F__ZN17JOIN_CACHE_HASHED19get_hash_idx_simpleEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	if l2 == int32(0) {
		v33 = int32(1)
	} else {
		v13 = l1
		v14 = int32(1)
		v15 = int32(4)
		for {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
			v25 = v17*(v15+v14&int32(63)) + v14<<(uint(int32(8))%32) ^ v14
			v29 = v13 + int32(1)
			if base.Ui32(v29) < base.Ui32(l1+l2) {
				v13 = v29
				v14 = v25
				v15 = v15 + int32(3)
				continue
			} else {
				break
			}
			break
		}
		v33 = v25
	}
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v37 = base.I32_rem_u_s(v33, v36)
	return v37
}
func F__ZN17JOIN_CACHE_HASHED5resetEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v3
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v6
	if l1 == v3 {
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v6
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
		v13 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v13)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v6
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
		if v16 == v13 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v16
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v22 = v6 + v20 - v16
			if v22 != 0 {
				base.MemoryFill(m, v16, int32(0), v22)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = int32(0)
		}
	}
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v29
	return
}
func F__ZN17JOIN_TAB_SCAN_MRR4openEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var __phi37 int32
	_ = __phi37
	var v38 int32
	_ = v38
	var __phi38 int32
	_ = __phi38
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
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
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	v2 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 506, 1))) = uint8(v2)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v17 + int64(1)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 4)))
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 24, 4)))
	m.T0[v106].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v34 = v21 - int32(824)
	if v32 == v34 {
		goto L1
	} else {
		goto L6
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v32 = v24
	goto L2
L4:
	;
	goto L5
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 664, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
	v32 = v26 + v27*int32(824)
	goto L2
L6:
	;
	__phi37 = v34
	__phi38 = v21
	v37 = __phi37
	v38 = __phi38
	goto L7
L7:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38-int32(176))), 0, 4)))
	if v47 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	goto L1
L9:
	;
	v49 = v38 - int32(752)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v50 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38-int32(328))), 0, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 472, 4))) = int32(0)
	v94 = v37 - int32(824)
	if v94 != v32 {
		__phi37 = v94
		__phi38 = v37
		v37 = __phi37
		v38 = __phi38
		goto L7
	} else {
		goto L16
	}
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v53 == v54 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v59 = v53
	goto L13
L13:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38-int32(328))), 0, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 472, 4))) = int32(0)
	v73 = v59 + int32(824)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if v73 != v75 {
		v59 = v73
		goto L13
	} else {
		goto L15
	}
L14:
	;
	goto L10
L15:
	;
	goto L14
L16:
	;
	goto L8
L17:
	;
	return int32(0)
L18:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 404, 4)))
	if v111 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 572, 4)))
	v117 = F__ZN7handler13ha_index_initEjb(m, v14, v115, int32(1))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 44, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v122
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 652, 4)))
	if v126 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 240, 4)))
	v139 = m.T0[v138].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v14, l0+int32(20), v133, v122, v134, l0+int32(48))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	return v139
}
