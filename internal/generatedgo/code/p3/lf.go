package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_lf_hash_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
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
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v168 int32
	_ = v168
	var v178 int32
	_ = v178
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, v17, l2, l3)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v24 = v19 & int32(2147483647)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v26 = base.I32_rem_u_s(v24, v25)
	v32 = v26
	goto L4
L3:
	;
	m.G0 = v15 + int32(16)
	return v178
L4:
	;
	v39 = F_lf_dynarray_lvalue(m, l0, v32)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	v65 = int32(1)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v67 = int32(24)
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v24)>>(uint(v67)%32)))), 16001104, 1))))
	v70 = int32(255)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19&v70)), 16001104, 1))))
	v75 = int32(8)
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v19)>>(uint(v75)%32))&v70)), 16001104, 1))))
	v80 = int32(16)
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v19)>>(uint(v80)%32))&v70)), 16001104, 1))))
	v93 = v69 | (v72<<(uint(v67)%32) | v79<<(uint(v80)%32) | v87<<(uint(v75)%32)) | v65
	v97 = F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E(m, v39, v66, v93, l2, l3, v15+int32(4), l1, int32(0))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L1
	} else {
		goto L18
	}
L6:
	;
	goto L5
L7:
	;
	if v39 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v41 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if v32 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v42 = F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS(m, l0, v39, v32, l1)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if v42 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	v48 = int32(2)
	v50 = int32(base.Ui32(v32)>>(uint(int32(1))%32)) | int32(base.Ui32(v32)>>(uint(v48)%32))
	v53 = int32(base.Ui32(v50)>>(uint(v48)%32)) | v50
	v56 = int32(base.Ui32(v53)>>(uint(int32(4))%32)) | v53
	v59 = int32(base.Ui32(v56)>>(uint(int32(8))%32)) | v56
	v32 = (int32(base.Ui32(v59)>>(uint(int32(16))%32)) | v59) & v32
	goto L4
L15:
	;
	v178 = int32(1)
	goto L3
L17:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v147 = base.AtomicRmwCmpxchg32(m, v145, int32(0), v112, v111)
	if v112 != v147 {
		goto L28
	} else {
		goto L29
	}
L18:
	;
	if v97 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	goto L22
L20:
	;
	goto L21
L21:
	;
	v136 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(0), 4))), uint32(v136))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(4), 4))), uint32(v136))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(8), 4))), uint32(v136))
	v178 = v65
	goto L3
L22:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v116 = base.AtomicRmwCmpxchg32(m, v112, int32(0), v111, v111|int32(1))
	if v111 == v116 {
		goto L17
	} else {
		goto L24
	}
L23:
	;
	goto L21
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v116
	v122 = F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E(m, v39, v66, v93, l2, l3, v15+int32(4), l1, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	if v122 != 0 {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	v156 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(0), 4))), uint32(v156))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(4), 4))), uint32(v156))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(8), 4))), uint32(v156))
	v168 = base.AtomicRmwAdd32(m, l0, int32(116), int32(-1))
	v178 = v156
	goto L3
L28:
	;
	v152 = F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E(m, v39, v66, v93, l2, l3, v15+int32(4), l1, int32(0))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	F_lf_pinbox_free(m, l1, v112)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L1
	} else {
		goto L32
	}
L31:
	;
	goto L27
L32:
	;
	goto L27
}
func F_lf_pinbox_get_pins(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v7 = v5
	goto L2
L1:
	;
	return v134
L2:
	;
	v11 = v7 & int32(65535)
	if v11 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 28, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4))) = l0
	v134 = v128
	goto L1
L4:
	;
	goto L3
L5:
	;
	v14 = int32(0)
	v15 = int32(1)
	v17 = base.AtomicRmwAdd32(m, l0, int32(36), v15)
	v19 = v17 + v15
	if base.Ui32(int32(65535)) < base.Ui32(v19) {
		v134 = v14
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v35 = int32(0)
	v36 = int32(4)
	goto L13
L8:
	;
	v22 = F_lf_dynarray_lvalue(m, l0, v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v22 != 0 {
		v128 = v22
		v129 = v19
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v134 = v14
	goto L1
L12:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 4)))
	v125 = base.AtomicRmwCmpxchg32(m, l0, int32(32), v7, v118+v7&int32(-65536)+int32(65536))
	if v7 != v125 {
		v7 = v125
		goto L2
	} else {
		goto L27
	}
L13:
	;
	v40 = v36 - int32(1)
	v44 = v35 - int32(4)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(16001084))), 0, 4)))
	if base.Ui32(v11) < base.Ui32(v45) {
		v35 = v44
		v36 = v40
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v47 = v11 - v45
	v50 = l0 + v44 + int32(16)
	if v40 <= int32(0) {
		v95 = v47
		v99 = v50
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L14
L16:
	;
	v117 = v107
	goto L12
L17:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	if v100 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L18:
	;
	v53 = int32(0)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v54 == v53 {
		v107 = v53
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(16001104))), 0, 4)))
	v60 = base.I32_div_u_s(v47, v59)
	v62 = v47 - v60*v59
	v65 = v54 + v60<<(uint(int32(2))%32)
	if v44 == int32(-12) {
		v95 = v62
		v99 = v65
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v68 == int32(0) {
		v107 = v53
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(16001100))), 0, 4)))
	v74 = base.I32_div_u_s(v62, v73)
	v76 = v62 - v74*v73
	v79 = v68 + v74<<(uint(int32(2))%32)
	if v40 < int32(3) {
		v95 = v76
		v99 = v79
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v82 == int32(0) {
		v107 = v53
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(16001096))), 0, 4)))
	v88 = base.I32_div_u_s(v76, v87)
	v95 = v76 - v88*v87
	v99 = v82 + v88<<(uint(int32(2))%32)
	goto L17
L24:
	;
	v117 = int32(0)
	goto L12
L25:
	;
	goto L26
L26:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v107 = v100 + v104*v95
	goto L16
L27:
	;
	v128 = v117
	v129 = v11
	goto L4
}
