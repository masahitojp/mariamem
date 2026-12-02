package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	var v130 int32
	_ = v130
	v3 = int32(0)
	v8 = m.G0
	goto L1
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4)))
	v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 42, 1))))
	if v11 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L28
	} else {
		goto L29
	}
L4:
	;
	return v110
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v68 + v10
	v72 = int32(0)
	v75 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v72, int32(100), v72)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L3
	} else {
		goto L16
	}
L6:
	;
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 97, 2))))
	if v14 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 99, 2))))
	v48 = int32(8)
	v54 = (v47<<(uint(v48)%32) | int32(base.Ui32(v47)>>(uint(v48)%32))) & int32(65535)
	if base.Ui32(v54) < base.Ui32(int32(116)) {
		v110 = v3
		goto L4
	} else {
		goto L14
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L11
L11:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v23 = int32(8)
	v33 = (v20 - int32(1)) & (v10 + (v14<<(uint(v23)%32)|int32(base.Ui32(v14)>>(uint(v23)%32)))&int32(65535) + int32(99))
	if base.Ui32(v33) < base.Ui32(int32(112)) {
		v110 = v3
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(40))), 0, 2))))
	v39 = int32(8)
	if base.Ui32(v33) <= base.Ui32((v38<<(uint(v39)%32)|int32(base.Ui32(v38)>>(uint(v39)%32)))&int32(65535)) {
		v68 = v33
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v110 = v3
	goto L4
L14:
	;
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(40))), 0, 2))))
	v60 = int32(8)
	if base.Ui32((v59<<(uint(v60)%32)|int32(base.Ui32(v59)>>(uint(v60)%32)))&int32(65535)) < base.Ui32(v54) {
		v110 = v3
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v68 = v54
	goto L5
L16:
	;
	if v75 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = v75
	goto L19
L18:
	;
	goto L19
L19:
	;
	v86 = F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t(m, int32(0), v75, l1, l0)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	if v88 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v93 = v88
	goto L24
L22:
	;
	goto L23
L23:
	;
	v110 = base.B2i32(v86 != int32(0))
	goto L4
L24:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v75, v93)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L3
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	if v96 != 0 {
		v93 = v96
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	return int32(0)
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v7 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 42, 1))))
	if v7 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v11 = l1 - int32(5)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	v14 = v12 & int32(223)
	if v12 == v14 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v123 = l1 - int32(6)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m, l2, l0, v123, v124&int32(223))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L9
	} else {
		goto L31
	}
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v14)
	F__Z24page_zip_rec_set_deletedP11buf_block_tPhbP5mtr_t(m, l0, l1, int32(0), l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v14)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v27) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	return
L10:
	;
	return
L11:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v101&int32(1) != 0 {
		goto L1
	} else {
		goto L29
	}
L12:
	;
	v30 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v30))
	goto L11
L13:
	;
	goto L14
L14:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v35 = v33 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v35)
	if v33&int32(3) == int32(1) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	goto L11
L16:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v41 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v49 = v46
	v50 = v41 << (uint(int32(3)) % 32)
	goto L18
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v53 != l0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L15
L20:
	;
	v85 = int32(8)
	v88 = v50 - v85
	if v88 != 0 {
		v49 = v49 + v85
		v50 = v88
		goto L18
	} else {
		goto L28
	}
L21:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(4))), 0, 4)))
	if v57&int32(6) == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if v57&int32(16) != 0 {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(4))), 0, 4))) = v57 | int32(16)
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v69&int32(8) != 0 {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v73 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v73) < base.Ui64(int64(2)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v81 = int32(8)
	goto L27
L26:
	;
	v81 = int32(0)
	goto L27
L27:
	;
	v82 = v74&int32(247) | v81
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v82)
	goto L11
L28:
	;
	goto L19
L29:
	;
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v105 = int32(1)
	v107 = v11 - v22
	v110 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v104, l0, v105, v105, v107&int32(65535))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L9
	} else {
		goto L30
	}
L30:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v112)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 516, 4))) = v110 - v114 - int32(7)
	v120 = v107 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v120)
	return
L31:
	;
	goto L1
}
func F__Z19filesort_use_addonsP5TABLEjPjS1_S1_S1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int64
	_ = v41
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v7
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v29 = v20
	v30 = v19 + int32(4)
	goto L4
L2:
	;
	goto L3
L3:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v106 != 0 {
		goto L27
	} else {
		goto L28
	}
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 100, 2))))
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(base.Ui32(v35)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v41)>>(uint(base.I64_extend_i32_u(v35))%64))&int64(1)) != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 96, 1))))
	if v47&int32(16) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v93 != 0 {
		v29 = v93
		v30 = v30 + int32(4)
		goto L4
	} else {
		goto L26
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L11
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 152, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v29)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 420, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32, int32) int32)(m, v29, v54)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v60 + v62
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	if v65 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	if v77 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v74 + v60
	goto L15
L17:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 484, 4)))
	if v67 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 424, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v29)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	if v70 == int32(0) {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v88 + int32(1)
	goto L8
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 484, 4)))
	if v81 == int32(0) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v84 + int32(1)
	goto L21
L25:
	;
	goto L24
L26:
	;
	goto L5
L27:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v113 = v107 + int32(base.Ui32(v108+int32(7))>>(uint(int32(3))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2144, 4)))
	v120 = base.B2i32(base.Ui32(l1+v113) < base.Ui32(v116))
	goto L29
L28:
	;
	v120 = v7
	goto L29
L29:
	;
	return v120
}
func F__Z19fts_ast_string_freeP16fts_ast_string_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	if l0 != 0 {
		v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v2 == int32(0) {
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v6 == int32(0) {
			} else {
				v10 = F_malloc_usable_size(m, v2)
				mBase = m.M
				v13 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v10))
			}
		}
		F_dlfree(m, v2)
		mBase = m.M
		if l0 == int32(0) {
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v18 == int32(0) {
			} else {
				v22 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v25 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v22))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
	} else {
	}
	return
}
func F__Z19fts_get_next_doc_idPK12dict_table_tPy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v31 int32
	_ = v31
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 160, 8)))
	if v7 == int64(0) {
		F__Z15fts_init_doc_idPK12dict_table_t(m, l0)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
			if v14&int32(128) == int32(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
				return int32(0)
			} else {
				v24 = v6 + int32(84)
				v25 = F___pthread_mutex_lock(m, v24)
				mBase = m.M
				v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 8))) = v26 + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v26
				v31 = F___pthread_mutex_unlock(m, v24)
				mBase = m.M
				return int32(0)
			}
		}
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
		if v14&int32(128) == int32(0) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
			return int32(0)
		} else {
			v24 = v6 + int32(84)
			v25 = F___pthread_mutex_lock(m, v24)
			mBase = m.M
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 8))) = v26 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v26
			v31 = F___pthread_mutex_unlock(m, v24)
			mBase = m.M
			return int32(0)
		}
	}
}
func F__Z19get_date_from_daynrlPjS_S_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	v15 = base.B2i32(base.Ui32(l0-int32(3652425)) < base.Ui32(int32(-3652059)))
	if v15 == int32(0) {
		v18 = int32(100)
		v21 = base.I32_div_u_s(l0*v18, int32(36525))
		v26 = v21 - int32(1)
		v27 = int32(2)
		v33 = base.I32_div_u_s(v26&int32(65535), v18)
		v34 = int32(3)
		v40 = v21*int32(-365) + l0 - int32(base.Ui32(v26)>>(uint(v27)%32)) + int32(base.Ui32(v33*v34+v34)>>(uint(v27)%32))
		if v21&v34 != 0 {
			v54 = int32(365)
		} else {
			v45 = base.I32_rem_u_s(v21, int32(100))
			if v45 != 0 {
				v54 = int32(366)
			} else {
				v50 = base.I32_rem_u_s(v21, int32(400))
				if v50 != 0 {
					v51 = int32(365)
				} else {
					v51 = int32(366)
				}
				if v21 != 0 {
					v53 = v51
				} else {
					v53 = int32(365)
				}
				v54 = v53
			}
		}
		if base.Ui32(v54) < base.Ui32(v40) {
			v56 = v40
			v60 = v54
			v61 = v21
			for {
				v67 = v56 - v60
				v69 = v61 + int32(1)
				if v69&int32(3) != 0 {
					v83 = int32(365)
				} else {
					v74 = base.I32_rem_u_s(v69, int32(100))
					if v74 != 0 {
						v83 = int32(366)
					} else {
						v79 = base.I32_rem_u_s(v69, int32(400))
						if v79 != 0 {
							v80 = int32(365)
						} else {
							v80 = int32(366)
						}
						if v69 != 0 {
							v82 = v80
						} else {
							v82 = int32(365)
						}
						v83 = v82
					}
				}
				if base.Ui32(v83) < base.Ui32(v67) {
					v56 = v67
					v60 = v83
					v61 = v69
					continue
				} else {
					break
				}
				break
			}
			v85 = v67
			v89 = v83
			v90 = v69
		} else {
			v85 = v40
			v89 = v54
			v90 = v21
		}
		v96 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v96
		v100 = int32(59)
		v102 = base.B2i32(v89 == int32(366)) & base.B2i32(base.Ui32(v100) < base.Ui32(v85))
		v104 = v85 - v96
		if v102 != 0 {
			v108 = v104
		} else {
			v108 = v85
		}
		v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18548352, 0, 1))))
		if base.Ui32(v110) < base.Ui32(v108) {
			v113 = int32(1)
			v117 = v108
			v119 = v110
			for {
				v125 = v113 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v125
				v129 = v117 - v119
				v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(18548352))), 0, 1))))
				if base.Ui32(v130) < base.Ui32(v129) {
					v113 = v125
					v117 = v129
					v119 = v130
					continue
				} else {
					break
				}
				break
			}
			v136 = v129
		} else {
			v136 = v108
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v90
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v136 + v102&base.B2i32(v104 == v100)
	} else {
	}
	return v15
}
func F__Z19get_gtid_list_eventP11st_io_cachePP19Gtid_list_log_event(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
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
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	v9 = m.G0
	v11 = v9 - int32(208)
	m.G0 = v11
	v16 = F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg(m, v11+int32(8), int32(255))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	goto L4
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16749940)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v144 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L4:
	;
	v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27395768, 0, 1))))
	v26 = m.G1
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(372))), 0, 4)))
	goto L7
L5:
	;
	v139 = v40
	goto L3
L6:
	;
	v127 = int32(m.ExcTag)
	v128 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v131 = F__ZN9Log_eventD2Ev(m, v16)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L59
	}
L7:
	;
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10446, 1))))
	if v33 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v37 = int32(-1)
	goto L10
L10:
	;
	v38 = F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm(m, l0, v11+int32(4), v16, v25, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L6
	} else {
		goto L14
	}
L11:
	;
	v34 = int32(27395916)
	goto L13
L12:
	;
	v34 = v29 + int32(2136)
	goto L13
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v37 = v35
	goto L10
L14:
	;
	v40 = int32(8596070)
	if v38 == int32(0) {
		v139 = v40
		goto L3
	} else {
		goto L15
	}
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L6
	} else {
		goto L16
	}
L16:
	;
	if v45 == int32(15) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	goto L20
L18:
	;
	goto L19
L19:
	;
	goto L55
L20:
	;
	v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27395768, 0, 1))))
	v61 = m.G1
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
	goto L23
L21:
	;
	goto L51
L22:
	;
	goto L21
L23:
	;
	if v64 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 10446, 1))))
	if v68 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v72 = int32(-1)
	goto L26
L26:
	;
	v73 = F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm(m, l0, v11+int32(4), v38, v60, v72)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L6
	} else {
		goto L30
	}
L27:
	;
	v69 = int32(27395916)
	goto L29
L28:
	;
	v69 = v64 + int32(2136)
	goto L29
L29:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v72 = v70
	goto L26
L30:
	;
	if v73 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v107 = int32(0)
	v108 = int32(8595997)
	goto L22
L32:
	;
	goto L33
L33:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v73)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L6
	} else {
		goto L34
	}
L34:
	;
	v83 = int32(0)
	switch v81 - int32(163) {
	case 0:
		v107 = v73
		v108 = v83
		goto L22
	case 1:
		goto L36
	default:
		goto L35
	}
L35:
	;
	goto L43
L36:
	;
	v86 = F__ZN28Format_description_log_event16start_decryptionEP26Start_encryption_log_event(m, v38, v73)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	goto L38
L38:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 36, 4)))
	m.T0[v89].(func(*base.Module, int32))(m, v73)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v86 == int32(0) {
		goto L20
	} else {
		goto L42
	}
L40:
	;
	goto L6
L41:
	;
	goto L39
L42:
	;
	v107 = int32(0)
	v108 = int32(8843531)
	goto L22
L43:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 36, 4)))
	m.T0[v97].(func(*base.Module, int32))(m, v73)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v100 = int32(0)
	if base.Ui32(int32(15)) < base.Ui32(v81) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L6
L46:
	;
	goto L44
L47:
	;
	v107 = v100
	v108 = v83
	goto L22
L48:
	;
	goto L49
L49:
	;
	if int32(1)<<(uint(v81)%32)&int32(32792) != 0 {
		goto L20
	} else {
		goto L50
	}
L50:
	;
	v107 = v100
	v108 = v83
	goto L22
L51:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 36, 4)))
	m.T0[v111].(func(*base.Module, int32))(m, v38)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v107
	v139 = v108
	goto L3
L53:
	;
	goto L6
L54:
	;
	goto L52
L55:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 36, 4)))
	m.T0[v116].(func(*base.Module, int32))(m, v38)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L5
L57:
	;
	goto L6
L58:
	;
	goto L56
L59:
	;
	{
		m.ExcTag = uint32(v127)
		m.ExcVals[0] = uint64(v128)
		m.ExcPending = 1
	}
	goto L1
L60:
	;
	m.G0 = v11 + int32(208)
	return v139
L61:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 42, 1))))
	if v147&int32(1) == int32(0) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	goto L63
L63:
	;
	F_my_free(m, v144)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L60
L65:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L1
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z19innodb_binlog_closeb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int64
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v213 int32
	_ = v213
	var v214 int64
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v239 int64
	_ = v239
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int64
	_ = v268
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v288 int64
	_ = v288
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v301 int64
	_ = v301
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v380 int64
	_ = v380
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v507 int32
	_ = v507
	var v514 int32
	_ = v514
	v7 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612432, 0, 4)))
	if v9 < int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l0 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612392, 0, 4)))
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v15 = F___pthread_mutex_lock(m, int32(27587176))
	mBase = m.M
	v17 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27612436, 0, 1))) = uint8(v17)
	v19 = int32(27587204)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587204, 0, 4)))
	if v21 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	goto L5
L5:
	;
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587344, 0, 8)))
	if v51 == int64(-1) {
		goto L1
	} else {
		goto L18
	}
L6:
	;
	v46 = F___pthread_mutex_unlock(m, int32(27587176))
	mBase = m.M
	F__ZNSt3__26thread4joinEv(m, int32(27612392))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v25 = F___private_cond_signal(m, v19, int32(1))
	mBase = m.M
	goto L6
L8:
	;
	goto L9
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587204, 12, 4)))
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v28 = int32(27587212)
	goto L13
L11:
	;
	goto L12
L12:
	;
	goto L6
L13:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	v35 = base.AtomicRmwCmpxchg32(m, v28, int32(0), v31, v31+int32(1))
	if v31 != v35 {
		goto L13
	} else {
		goto L15
	}
L14:
	;
	F___wasilibc_futex_wake_wasix(m, v28, int32(1))
	mBase = m.M
	goto L12
L15:
	;
	goto L14
L16:
	;
	return
L17:
	;
	goto L5
L18:
	;
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
	if base.Ui64(v55) < base.Ui64(v51) {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	F__Z27fsp_binlog_tablespace_closey(m, v51)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
	if base.Ui64(v60) <= base.Ui64(v51) {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	F__Z27fsp_binlog_tablespace_closey(m, v51+int64(1))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	goto L1
L23:
	;
	return
L24:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612432, 0, 4)))
	if v70 <= int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v73 = int32(0)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612428, 0, 4)))
	if v75 == v73 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	F__ZN21rpl_binlog_state_base4freeEv(m, int32(27612324))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L16
	} else {
		goto L51
	}
L27:
	;
	v78 = v73
	goto L28
L28:
	;
	goto L30
L30:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4)))
	if base.Ui32(v84) <= base.Ui32(v78) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v78 = v78 + int32(1)
	goto L28
L32:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L16
	} else {
		goto L50
	}
L33:
	;
	F_my_hash_free(m, v75)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4)))
	if base.Ui32(v78) < base.Ui32(v109) {
		goto L46
	} else {
		goto L47
	}
L36:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75-int32(-64))), 0, 4)))
	goto L38
L37:
	;
	if v75 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	goto L26
L42:
	;
	F_dlfree(m, v75)
	mBase = m.M
	goto L41
L43:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v99 == int32(0) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v103 = F_malloc_usable_size(m, v75)
	mBase = m.M
	v106 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v103))
	goto L42
L45:
	;
	F_my_free(m, v116)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L32
	} else {
		goto L49
	}
L46:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v78*int32(12))), 8, 4)))
	v116 = v115
	goto L48
L47:
	;
	v116 = int32(0)
	goto L48
L48:
	;
	goto L45
L49:
	;
	goto L31
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	F__ZN21rpl_binlog_state_base4freeEv(m, int32(27612256))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L16
	} else {
		goto L52
	}
L52:
	;
	v139 = m.G0
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 157, 1))))
	if v142 == int32(1) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L136
L54:
	;
	v145 = F___pthread_mutex_lock(m, v141)
	mBase = m.M
	v146 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 158, 1))) = uint8(v146)
	v149 = v141 + int32(28)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	if v151 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	v203 = v141
	goto L56
L56:
	;
	v208 = m.G0
	goto L76
L57:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 157, 1))))
	if v175 == int32(1) {
		goto L67
	} else {
		goto L68
	}
L58:
	;
	v155 = F___private_cond_signal(m, v149, int32(-1))
	mBase = m.M
	goto L57
L59:
	;
	goto L60
L60:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 12, 4)))
	if v156 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v158 = v141 + int32(36)
	goto L64
L62:
	;
	goto L63
L63:
	;
	goto L57
L64:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v165 = base.AtomicRmwCmpxchg32(m, v158, int32(0), v161, v161+int32(1))
	if v161 != v165 {
		goto L64
	} else {
		goto L66
	}
L65:
	;
	F___wasilibc_futex_wake_wasix(m, v158, int32(2147483647))
	mBase = m.M
	goto L63
L66:
	;
	goto L65
L67:
	;
	goto L70
L68:
	;
	goto L69
L69:
	;
	v193 = F___pthread_mutex_unlock(m, v141)
	mBase = m.M
	F__ZNSt3__26thread4joinEv(m, v141+int32(76))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L16
	} else {
		goto L74
	}
L70:
	;
	v185 = F___pthread_cond_timedwait(m, v149, v141, int32(0))
	mBase = m.M
	goto L72
L71:
	;
	goto L69
L72:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 157, 1))))
	if v186 != 0 {
		goto L70
	} else {
		goto L73
	}
L73:
	;
	goto L71
L74:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	if v199 == int32(0) {
		goto L53
	} else {
		goto L75
	}
L75:
	;
	v203 = v199
	goto L56
L76:
	;
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 80, 8)))
	if v209 != int64(-1) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v368 = F__ZNSt3__26threadD2Ev(m, v203+int32(76))
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L16
	} else {
		goto L131
	}
L78:
	;
	m.ExcPending = 0
	m.G0 = v208
	F__ZSt9terminatev(m)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L16
	} else {
		goto L130
	}
L79:
	;
	F__ZN20fsp_binlog_page_fifo14free_page_listEy(m, v203, v209)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L78
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 80, 8))) = int64(-1)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 148, 4)))
	if v221 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 80, 8)))
	F__ZN20fsp_binlog_page_fifo14free_page_listEy(m, v203, v214+int64(1))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L78
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v222 = v221
	goto L87
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 144, 4))) = int32(0)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 152, 4)))
	if v250 != 0 {
		goto L94
	} else {
		goto L95
	}
L87:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if v222 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	goto L86
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 148, 4))) = v228
	if v228 != 0 {
		v222 = v228
		goto L87
	} else {
		goto L93
	}
L90:
	;
	F_dlfree(m, v222)
	mBase = m.M
	goto L89
L91:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v232 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v236 = F_malloc_usable_size(m, v222)
	mBase = m.M
	v239 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v236))
	goto L90
L93:
	;
	goto L88
L94:
	;
	v251 = v250
	goto L97
L95:
	;
	goto L96
L96:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 88, 4)))
	if v277 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L97:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	if v251 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	goto L96
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 152, 4))) = v257
	if v257 != 0 {
		v251 = v257
		goto L97
	} else {
		goto L103
	}
L100:
	;
	F_dlfree(m, v251)
	mBase = m.M
	goto L99
L101:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v261 == int32(0) {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v265 = F_malloc_usable_size(m, v251)
	mBase = m.M
	v268 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v265))
	goto L100
L103:
	;
	goto L98
L104:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 116, 4)))
	if v290 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L105:
	;
	F_dlfree(m, v277)
	mBase = m.M
	goto L104
L106:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v281 == int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v285 = F_malloc_usable_size(m, v277)
	mBase = m.M
	v288 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v285))
	goto L105
L108:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	goto L113
L109:
	;
	F_dlfree(m, v290)
	mBase = m.M
	goto L108
L110:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v294 == int32(0) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v298 = F_malloc_usable_size(m, v290)
	mBase = m.M
	v301 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v298))
	goto L109
L112:
	;
	v310 = v203 + int32(28)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	if v313 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L113:
	;
	goto L115
L115:
	;
	goto L112
L116:
	;
	goto L77
L117:
	;
	goto L116
L118:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 12, 4)))
	if v316 == int32(0) {
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v320 = v203 + int32(40)
	goto L120
L120:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	v328 = base.AtomicRmwCmpxchg32(m, v320, int32(0), v324, v324|int32(-2147483648))
	if v324 != v328 {
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v331 = v203 + int32(36)
	goto L123
L122:
	;
	goto L121
L123:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v339 = base.AtomicRmwCmpxchg32(m, v331, int32(0), v335, v335+int32(1))
	if v335 != v339 {
		goto L123
	} else {
		goto L125
	}
L124:
	;
	v341 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v331, v341)
	mBase = m.M
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	if v343&v341 == int32(0) {
		goto L117
	} else {
		goto L126
	}
L125:
	;
	goto L124
L126:
	;
	v349 = v343
	goto L127
L127:
	;
	F___wait(m, v320, int32(0), v349)
	mBase = m.M
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	if v353&int32(2147483647) != 0 {
		v349 = v353
		goto L127
	} else {
		goto L129
	}
L128:
	;
	goto L117
L129:
	;
	goto L128
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L131:
	;
	if v203 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	goto L53
L133:
	;
	F_dlfree(m, v203)
	mBase = m.M
	goto L132
L134:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v373 == int32(0) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v377 = F_malloc_usable_size(m, v203)
	mBase = m.M
	v380 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v377))
	goto L133
L136:
	;
	F_lf_hash_destroy(m, int32(27587432))
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	v397 = int32(27587280)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587280, 0, 4)))
	if v400 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L138:
	;
	m.ExcPending = 0
	m.G0 = v139
	F__ZSt9terminatev(m)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L16
	} else {
		goto L140
	}
L139:
	;
	goto L137
L140:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L141:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587252, 0, 4)))
	goto L156
L142:
	;
	goto L141
L143:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587280, 12, 4)))
	if v403 == int32(0) {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	v407 = int32(27587292)
	goto L145
L145:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587292, 0, 4)))
	v415 = base.AtomicRmwCmpxchg32(m, v407, int32(0), v411, v411|int32(-2147483648))
	if v411 != v415 {
		goto L145
	} else {
		goto L147
	}
L146:
	;
	v418 = int32(27587288)
	goto L148
L147:
	;
	goto L146
L148:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587288, 0, 4)))
	v426 = base.AtomicRmwCmpxchg32(m, v418, int32(0), v422, v422+int32(1))
	if v422 != v426 {
		goto L148
	} else {
		goto L150
	}
L149:
	;
	v428 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v418, v428)
	mBase = m.M
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587292, 0, 4)))
	if v430&v428 == int32(0) {
		goto L142
	} else {
		goto L151
	}
L150:
	;
	goto L149
L151:
	;
	v436 = v430
	goto L152
L152:
	;
	F___wait(m, v407, int32(0), v436)
	mBase = m.M
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587292, 0, 4)))
	if v440&int32(2147483647) != 0 {
		v436 = v440
		goto L152
	} else {
		goto L154
	}
L153:
	;
	goto L142
L154:
	;
	goto L153
L155:
	;
	v454 = int32(27587204)
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587204, 0, 4)))
	if v457 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L156:
	;
	goto L158
L158:
	;
	goto L155
L159:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587176, 0, 4)))
	goto L174
L160:
	;
	goto L159
L161:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587204, 12, 4)))
	if v460 == int32(0) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v464 = int32(27587216)
	goto L163
L163:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587216, 0, 4)))
	v472 = base.AtomicRmwCmpxchg32(m, v464, int32(0), v468, v468|int32(-2147483648))
	if v468 != v472 {
		goto L163
	} else {
		goto L165
	}
L164:
	;
	v475 = int32(27587212)
	goto L166
L165:
	;
	goto L164
L166:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	v483 = base.AtomicRmwCmpxchg32(m, v475, int32(0), v479, v479+int32(1))
	if v479 != v483 {
		goto L166
	} else {
		goto L168
	}
L167:
	;
	v485 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v475, v485)
	mBase = m.M
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587216, 0, 4)))
	if v487&v485 == int32(0) {
		goto L160
	} else {
		goto L169
	}
L168:
	;
	goto L167
L169:
	;
	v493 = v487
	goto L170
L170:
	;
	F___wait(m, v464, int32(0), v493)
	mBase = m.M
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587216, 0, 4)))
	if v497&int32(2147483647) != 0 {
		v493 = v497
		goto L170
	} else {
		goto L172
	}
L171:
	;
	goto L160
L172:
	;
	goto L171
L173:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612396, 0, 4)))
	goto L178
L174:
	;
	goto L176
L176:
	;
	goto L173
L177:
	;
	goto L23
L178:
	;
	goto L180
L180:
	;
	goto L177
}
func F__Z19is_secure_file_pathPc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(1040)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395744, 0, 4)))
	v12 = F_strlen(m, l0)
	mBase = m.M
	if base.Ui32(int32(511)) < base.Ui32(v12) {
		v157 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(1040)
	return v157
L2:
	;
	v17 = F_my_realpath(m, v8+int32(528), l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v27 = l0
	v28 = l0 - int32(1)
	goto L9
L6:
	;
	goto L7
L7:
	;
	v57 = v8 + int32(16)
	v59 = v8 + int32(528)
	v63 = F_strmake(m, v57, v59, v8+int32(1038)-v59)
	mBase = m.M
	if v63 == v57 {
		goto L23
	} else {
		goto L24
	}
L8:
	;
	if v35 != 0 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v30 != int32(47) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v27 = v27 + int32(1)
	v28 = v36
	goto L9
L12:
	;
	if v30 != 0 {
		v36 = v28
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v36 = v27
	goto L11
L15:
	;
	v35 = v28 - l0 + int32(1)
	goto L8
L16:
	;
	base.MemoryCopy(m, v8+int32(16), l0, v35)
	goto L18
L17:
	;
	goto L18
L18:
	;
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(16)+v35)), 0, 1))) = uint8(v45)
	if v35 == v45 {
		v157 = v2
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v53 = F_my_realpath(m, v8+int32(528), v8+int32(16))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	if v53 != 0 {
		v157 = v2
		goto L1
	} else {
		goto L21
	}
L21:
	;
	goto L7
L22:
	;
	if v11 != 0 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	goto L22
L24:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63-int32(1))), 0, 1))))
	if v67 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	if v67 == int32(47) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v72 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))) = uint16(v72)
	goto L23
L27:
	;
	v79 = v11
	goto L29
L28:
	;
	v79 = int32(8825192)
	goto L29
L29:
	;
	v80 = F_strlen(m, v79)
	mBase = m.M
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395748, 0, 1))))
	if v82 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v149 = int32(0)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395744, 0, 4)))
	v157 = base.B2i32(v148 == v149) ^ base.B2i32(v152 == v149)
	goto L1
L31:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403948, 0, 4)))
	v86 = v8 + int32(16)
	v89 = F_strlen(m, v86)
	mBase = m.M
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 108, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v84, v86, v89, v79, v80, v8+int32(15))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L3
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v97 = v8 + int32(16)
	if v80 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v148 = v94
	goto L30
L35:
	;
	v148 = v146
	goto L30
L36:
	;
	v146 = int32(0)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v103 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	v146 = v137 - v139
	goto L35
L40:
	;
	v135 = v97
	v137 = int32(0)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v107 = int32(1)
	v111 = v79 + v107
	v112 = v97
	v113 = v80 - v107
	v114 = v103
	goto L44
L43:
	;
	v135 = v131
	v137 = v133
	goto L39
L44:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	if v114 != v116 {
		v131 = v112
		v133 = v114
		goto L43
	} else {
		goto L46
	}
L45:
	;
	v131 = v125
	v133 = int32(0)
	goto L43
L46:
	;
	if v116 == int32(0) {
		v131 = v112
		v133 = v114
		goto L43
	} else {
		goto L47
	}
L47:
	;
	if v113 == int32(0) {
		v131 = v112
		v133 = v114
		goto L43
	} else {
		goto L48
	}
L48:
	;
	v122 = int32(1)
	v125 = v112 + v122
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	if v126 != 0 {
		v111 = v111 + v122
		v112 = v125
		v113 = v113 - v122
		v114 = v126
		goto L44
	} else {
		goto L49
	}
L49:
	;
	goto L45
}
func F__Z19mhnsw_uses_distancePK5TABLEP6st_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 4)))
	return base.B2i32(v3 != int32(0))
}
func F__Z19mysql_explain_unionP3THDP18st_select_lex_unitP13select_result(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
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
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v114 int64
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int64
	_ = v163
	var v168 int64
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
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
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int64
	_ = v312
	var v313 int64
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v338 int32
	_ = v338
	v7 = int64(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v17 = v13
	goto L1
L1:
	;
	F__ZN13st_select_lex16set_explain_typeEb(m, v17, int32(0))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v33 != 0 {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	return int32(0)
L4:
	;
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 8))) = v27 | int64(4)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v31 != 0 {
		v17 = v31
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L2
L6:
	;
	m.G0 = v11 + int32(16)
	return v338
L7:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 556, 4)))
	v338 = base.B2i32(v331 == int32(5))
	goto L6
L8:
	;
	if v218 == int32(0) {
		goto L7
	} else {
		goto L134
	}
L9:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 2320, 4))) = v13
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	if v294 != 0 {
		v297 = v294
		goto L128
	} else {
		goto L129
	}
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1420, 4)))
	if v46 != 0 {
		goto L22
	} else {
		goto L23
	}
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	if v40 == int32(0) {
		goto L9
	} else {
		goto L17
	}
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v34-int32(1)) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 152, 4)))
	if v39 != 0 {
		goto L10
	} else {
		goto L16
	}
L15:
	;
	goto L10
L16:
	;
	goto L11
L17:
	;
	goto L10
L18:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1412, 4)))
	v172 = F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m, l1, v170, l2, int64(2199023255556))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L3
	} else {
		goto L76
	}
L19:
	;
	if v106 == int32(0) {
		v168 = v7
		goto L18
	} else {
		goto L51
	}
L20:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1480, 1))))
	v98 = int32(1)
	v99 = v97 | v98
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1480, 1))) = uint8(v99)
	v106 = v98
	goto L19
L21:
	;
	v106 = v96
	goto L19
L22:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 128, 1))))
	if v48 != 0 {
		v96 = int32(1)
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1480, 1))))
	if v49&int32(1) != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L24
L26:
	;
	v106 = int32(1)
	goto L19
L27:
	;
	goto L28
L28:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v53 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v55 = v53
	v56 = v53
	goto L32
L30:
	;
	goto L31
L31:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
	if v76 != 0 {
		goto L44
	} else {
		goto L45
	}
L32:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 152, 4)))
	if v58 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v68 = int32(1)
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1480, 1))))
	if v69&v68 != 0 {
		v96 = v68
		goto L21
	} else {
		goto L43
	}
L34:
	;
	v59 = F__ZN18table_value_constr26to_be_wrapped_as_with_tailEv(m, v58)
	mBase = m.M
	if v59 != 0 {
		goto L20
	} else {
		goto L37
	}
L35:
	;
	v61 = v56
	goto L36
L36:
	;
	if v55 != v61 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v61 = v60
	goto L36
L38:
	;
	v63 = int32(1)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4)))
	if v64 != v63 {
		v96 = v63
		goto L21
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v67 != 0 {
		v55 = v67
		v56 = v61
		goto L32
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	goto L33
L43:
	;
	goto L31
L44:
	;
	v106 = int32(1)
	goto L19
L45:
	;
	goto L46
L46:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	if v78 != 0 {
		v81 = v78
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 396, 4)))
	if v83 != 0 {
		v96 = int32(1)
		goto L21
	} else {
		goto L50
	}
L48:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1436, 4)))
	if v79 != 0 {
		v81 = v79
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v81 = v80
	goto L47
L50:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 48, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	v96 = base.B2i32(v86 == int32(6)) | base.B2i32(v86 == int32(41))
	goto L21
L51:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	if v109 == int32(0) {
		v168 = v7
		goto L18
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 588, 4))) = int32(-1)
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 8)))
	v115 = int32(0)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v119 == v115 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156<<(uint(int32(2))%32))), 18767392, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 168, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 32, 8))) = v163 | int64(4)
	v168 = v114
	goto L18
L54:
	;
	v156 = int32(0)
	goto L53
L55:
	;
	goto L56
L56:
	;
	v124 = v119
	v125 = v115
	v126 = int32(1)
	goto L57
L57:
	;
	if v124 != v119 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v156 = v147
	goto L53
L59:
	;
	v131 = int32(3)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 24, 4)))
	if v133 == v131 {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v147 = v125
	v148 = v126
	goto L61
L61:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v150 != 0 {
		v124 = v150
		v125 = v147
		v126 = v148
		goto L57
	} else {
		goto L74
	}
L62:
	;
	v136 = v131
	goto L64
L63:
	;
	v136 = int32(1)
	goto L64
L64:
	;
	if v133 == int32(2) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v139 = int32(2)
	goto L67
L66:
	;
	v139 = v136
	goto L67
L67:
	;
	if base.B2i32(v125 == v139)|v126 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v156 = int32(0)
	goto L53
L69:
	;
	goto L70
L70:
	;
	if v126 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v145 = v139
	goto L73
L72:
	;
	v145 = v125
	goto L73
L73:
	;
	v147 = v145
	v148 = int32(0)
	goto L61
L74:
	;
	goto L58
L75:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1420, 4)))
	if v222 != 0 {
		goto L96
	} else {
		goto L97
	}
L76:
	;
	if v172 != 0 {
		v218 = int32(1)
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1412, 4)))
	if v174 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v185 != 0 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1476, 4)))
	v185 = v182
	v186 = base.B2i32(v182 != int32(0))
	goto L78
L80:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 220, 4)))
	if v177 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1476, 4)))
	v185 = v180
	v186 = int32(1)
	goto L78
L82:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root(m, v187, v188)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L3
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	if v186 != 0 {
		v218 = int32(0)
		goto L75
	} else {
		goto L91
	}
L85:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1472, 1))))
	if v191&int32(8) == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 2352, 4)))
	F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query(m, l1, v197)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L3
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(0)
	v205 = v11 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v205
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 16, 4)))
	v211 = m.T0[v210].(func(*base.Module, int32, int32, int32) int32)(m, l2, v205, l1)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L3
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	goto L84
L91:
	;
	v214 = F__ZN18st_select_lex_unit4execEv(m, l1)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L3
	} else {
		goto L92
	}
L92:
	;
	v218 = v214
	goto L75
L93:
	;
	if v282 == int32(0) {
		goto L8
	} else {
		goto L125
	}
L94:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1480, 1))))
	v274 = int32(1)
	v275 = v273 | v274
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1480, 1))) = uint8(v275)
	v282 = v274
	goto L93
L95:
	;
	v282 = v272
	goto L93
L96:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 128, 1))))
	if v224 != 0 {
		v272 = int32(1)
		goto L95
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1480, 1))))
	if v225&int32(1) != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L98
L100:
	;
	v282 = int32(1)
	goto L93
L101:
	;
	goto L102
L102:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v229 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v231 = v229
	v232 = v229
	goto L106
L104:
	;
	goto L105
L105:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
	if v252 != 0 {
		goto L118
	} else {
		goto L119
	}
L106:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 152, 4)))
	if v234 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v244 = int32(1)
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1480, 1))))
	if v245&v244 != 0 {
		v272 = v244
		goto L95
	} else {
		goto L117
	}
L108:
	;
	v235 = F__ZN18table_value_constr26to_be_wrapped_as_with_tailEv(m, v234)
	mBase = m.M
	if v235 != 0 {
		goto L94
	} else {
		goto L111
	}
L109:
	;
	v237 = v232
	goto L110
L110:
	;
	if v231 != v237 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v237 = v236
	goto L110
L112:
	;
	v239 = int32(1)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 24, 4)))
	if v240 != v239 {
		v272 = v239
		goto L95
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	if v243 != 0 {
		v231 = v243
		v232 = v237
		goto L106
	} else {
		goto L116
	}
L115:
	;
	goto L114
L116:
	;
	goto L107
L117:
	;
	goto L105
L118:
	;
	v282 = int32(1)
	goto L93
L119:
	;
	goto L120
L120:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	if v254 != 0 {
		v257 = v254
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 396, 4)))
	if v259 != 0 {
		v272 = int32(1)
		goto L95
	} else {
		goto L124
	}
L122:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1436, 4)))
	if v255 != 0 {
		v257 = v255
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v257 = v256
	goto L121
L124:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 48, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4)))
	v272 = base.B2i32(v262 == int32(6)) | base.B2i32(v262 == int32(41))
	goto L95
L125:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	if v285 == int32(0) {
		goto L8
	} else {
		goto L126
	}
L126:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 32, 8))) = v168
	if v218 == int32(0) {
		goto L7
	} else {
		goto L127
	}
L127:
	;
	v338 = int32(1)
	goto L6
L128:
	;
	F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m, l1, v297)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L3
	} else {
		goto L131
	}
L129:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1436, 4)))
	if v295 != 0 {
		v297 = v295
		goto L128
	} else {
		goto L130
	}
L130:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v297 = v296
	goto L128
L131:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 324, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 332, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 396, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 400, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 336, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 3072, 4)))
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8)))
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v317 = F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex(m, l0, v300, v13+int32(360), v303, v304+v305, v307, v308, v309, v311, v312|v313|int64(4), l2, l1, v13)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L3
	} else {
		goto L132
	}
L132:
	;
	if v317 == int32(0) {
		goto L7
	} else {
		goto L133
	}
L133:
	;
	v338 = int32(1)
	goto L6
L134:
	;
	v338 = int32(1)
	goto L6
}
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	v4 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547848, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547852, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = v22
	v27 = v4
	v29 = v21
	goto L4
L2:
	;
	v65 = v4
	goto L3
L3:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v71 != 0 {
		goto L13
	} else {
		goto L14
	}
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 492, 4)))
	if v34 == int32(2) {
		v55 = v27
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v65 = v55
	goto L3
L6:
	;
	v60 = v29 - int32(1)
	if v60 != 0 {
		v26 = v26 + int32(4)
		v27 = v55
		v29 = v60
		goto L4
	} else {
		goto L12
	}
L7:
	;
	v37 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 492, 4))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v42 = F__ZN7handler16ha_external_lockEP3THDi(m, v40, l0, v37)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v42 == int32(0) {
		v55 = v27
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 4)))
	m.T0[v52].(func(*base.Module, int32, int32, int32))(m, v49, v42, int32(0))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v55 = v42
	goto L6
L12:
	;
	goto L5
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	F_thr_multi_unlock(m, v72, v71)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L8
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if l2 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L15
L17:
	;
	F_my_free(m, l1)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L8
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if v13 == int32(5) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L19
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4))) = v11
	return v65
L22:
	;
	if v65 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 556, 4)))
	if v80 == int32(5) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v83 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 544, 8))) = v83
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8))) = v83
	v87 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 17, 2))) = uint16(v87)
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 564, 1))))
	if v89 == v87 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v106 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v106)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v108 == int32(2) {
		goto L34
	} else {
		goto L35
	}
L27:
	;
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 536, 8))) = int64(0)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 688, 4)))
	v97 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 80, 4))) = v97
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 1))) = uint8(v97)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 560, 4)))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 564, 1))))
	if v103 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v104 = v101
	goto L33
L32:
	;
	v104 = v97
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 556, 4))) = v104
	goto L27
L34:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L8
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v113 = m.G1
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(368))), 0, 4)))
	goto L38
L37:
	;
	goto L36
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(0)
	goto L21
}
func F__Z19rtr_node_ptr_deleteP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	v5 = m.G0
	v6 = int32(16)
	v7 = v5 - v6
	m.G0 = v7
	v14 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v7+int32(12), int32(1), l0, v6, int32(0), l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		if v16 == int32(0) {
			if v14 == int32(0) {
				v22 = F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m, l0, int32(0), l1)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return
				} else {
					m.G0 = v7 + int32(16)
					return
				}
			} else {
				m.G0 = v7 + int32(16)
				return
			}
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8732964), int32(8705321), int32(1851))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__Z19store_schema_paramsP3THDP5TABLES2_P22st_lookup_field_valuesbPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v36 int32
	_ = v36
	var v38 int64
	_ = v38
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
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
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int64
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v549 int32
	_ = v549
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v563 int32
	_ = v563
	var v564 int64
	_ = v564
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v641 int32
	_ = v641
	var v642 int64
	_ = v642
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v673 int32
	_ = v673
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v711 int32
	_ = v711
	var v712 int64
	_ = v712
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v767 int32
	_ = v767
	var v768 int64
	_ = v768
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v786 int32
	_ = v786
	var v795 int32
	_ = v795
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v822 int32
	_ = v822
	v22 = m.G0
	v24 = v22 - int32(3200)
	m.G0 = v24
	v26, v26__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v24, int32(2344), v26, v26__h)
	base.Simd_p_v128_store(m, v24, int32(2368), v26, v26__h)
	base.Simd_p_v128_store(m, v24, int32(1904), v26, v26__h)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 824, 8))) = v38
	base.MemoryFill(m, v24+int32(848), int32(0), int32(712))
	goto L2
L1:
	;
	v809 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1032, 1))))
	if v809 == int32(1) {
		goto L195
	} else {
		goto L196
	}
L2:
	;
	v47 = int32(8951523)
	F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m, l0, v24+int32(1560), v47, int32(0), v47, v47, int32(1))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v767 = int32(m.ExcTag)
	v768 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v771 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1032, 1))))
	if v771 == int32(1) {
		goto L186
	} else {
		goto L187
	}
L5:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v59 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v55, v56, v24+int32(816))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v66 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v62, v63, v24+int32(808))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 444, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, v69)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v74 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v113 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L10:
	;
	v77 = int32(137)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 820, 4)))
	if v78 != v79 {
		v795 = v77
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if v78 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 816, 4)))
	v84 = int32(0)
	if v78 == v84 {
		v108 = v84
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v108 != 0 {
		v795 = v77
		goto L1
	} else {
		goto L22
	}
L14:
	;
	goto L13
L15:
	;
	v89 = v74
	v90 = v83
	v91 = v78
	goto L16
L16:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	if v95 == v96 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v108 = v95 - v96
	goto L14
L18:
	;
	v98 = int32(1)
	v103 = v91 - v98
	if v103 != 0 {
		v89 = v89 + v98
		v90 = v90 + v98
		v91 = v103
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	v108 = v84
	goto L14
L22:
	;
	goto L9
L23:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 44, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v135 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v131, v132, v24+int32(840))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L4
	} else {
		goto L30
	}
L24:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 808, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 812, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 108, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v72, v113, v116, v117, v118, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v122 == int32(0) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v128 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v129 = int32(137)
	goto L29
L28:
	;
	v129 = int32(0)
	goto L29
L29:
	;
	v795 = v129
	goto L1
L30:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 56, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 116, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32) int64)(m, v138)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L4
	} else {
		goto L31
	}
L31:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 116, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32) int64)(m, v144)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L4
	} else {
		goto L32
	}
L32:
	;
	v149 = int32(0)
	v152 = base.I32_wrap_i64(v147) - int32(1)
	if base.Ui32(int32(4)) < base.Ui32(v152) {
		v795 = v149
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(int32(2))%32))), 16835820, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 48, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32) int32)(m, v157)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L4
	} else {
		goto L34
	}
L34:
	;
	if v160 == int32(0) {
		v795 = v149
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 24, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v160)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	if v166 == int32(3) {
		v795 = v149
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 24, 4)))
	v172 = m.T0[v171].(func(*base.Module, int32) int32)(m, v160)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L4
	} else {
		goto L38
	}
L38:
	;
	if v172 == int32(4) {
		v795 = v149
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 32, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v181 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v177, v178, v24+int32(832))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 24, 4)))
	v185 = m.T0[v184].(func(*base.Module, int32) int32)(m, v160)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L4
	} else {
		goto L41
	}
L41:
	;
	if v185 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 36, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v194 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v190, v191, v24+int32(824))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L4
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v206 = F__ZNK10Sp_handler30sp_load_for_information_schemaEP3THDP5TABLERK25st_mysql_const_lex_stringS6_S6_S6_yPb(m, v160, l0, l2, v24+int32(816), v24+int32(808), v24+int32(832), v24+int32(824), v141, v24+int32(807))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L4
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	if v206 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v141
	goto L51
L48:
	;
	v741 = int32(0)
	goto L49
L49:
	;
	F__ZN11TABLE_SHARE7destroyEv(m, v24+int32(1560))
	mBase = m.M
	v745 = m.ExcPending
	if v745 != 0 {
		goto L4
	} else {
		goto L185
	}
L50:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v208
	v741 = base.B2i32(base.Ui32(v312) < base.Ui32(v307))
	goto L49
L51:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 24, 4)))
	v212 = m.T0[v211].(func(*base.Module, int32) int32)(m, v160)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L53
	} else {
		goto L55
	}
L52:
	;
	goto L50
L53:
	;
	v711 = int32(m.ExcTag)
	v712 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v208
	{
		m.ExcTag = uint32(v711)
		m.ExcVals[0] = uint64(v712)
		m.ExcPending = 1
	}
	goto L4
L54:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2328, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 64, 4)))
	v312 = int32(0)
	goto L74
L55:
	;
	if v212 != int32(1) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 424, 4)))
	if v217 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 288, 4)))
	base.MemoryCopy(m, v218, v219, v217)
	goto L59
L58:
	;
	goto L59
L59:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 48, 4)))
	v227 = m.T0[v226].(func(*base.Module, int32, int32, int32, int32) int32)(m, v222, int32(8609833), int32(3), v36)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L53
	} else {
		goto L60
	}
L60:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 4, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 816, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 820, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 48, 4)))
	v235 = m.T0[v234].(func(*base.Module, int32, int32, int32, int32) int32)(m, v230, v231, v232, v36)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L53
	} else {
		goto L61
	}
L61:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 808, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 812, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 48, 4)))
	v243 = m.T0[v242].(func(*base.Module, int32, int32, int32, int32) int32)(m, v238, v239, v240, v36)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L53
	} else {
		goto L62
	}
L62:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 72, 4)))
	v251 = m.T0[v250].(func(*base.Module, int32, int64, int32) int32)(m, v246, int64(0), int32(1))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L53
	} else {
		goto L63
	}
L63:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v258 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v254, v255, v24+int32(796))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L53
	} else {
		goto L64
	}
L64:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 60, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 796, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 800, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 48, 4)))
	v266 = m.T0[v265].(func(*base.Module, int32, int32, int32, int32) int32)(m, v261, v262, v263, v36)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L53
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2412, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2408, 4))) = int32(8951523)
	F__ZL19store_variable_typeP3THDRK16Spvar_definitionRK16Lex_ident_columnP5TABLEP11TABLE_SHAREPK15charset_info_stS8_j(m, l0, v206+int32(88), v24+int32(2408), v24+int32(848), v24+int32(1560), v36, l1, int32(6))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L53
	} else {
		goto L66
	}
L66:
	;
	v283 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l1)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L53
	} else {
		goto L67
	}
L67:
	;
	if v283 == int32(0) {
		goto L54
	} else {
		goto L68
	}
L68:
	;
	F__ZN11TABLE_SHARE7destroyEv(m, v24+int32(1560))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L53
	} else {
		goto L69
	}
L69:
	;
	v291 = int32(1)
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 807, 1))))
	if v292 == v291 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	F__ZN7sp_head7destroyEPS_(m, v206)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L53
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v208
	v795 = v291
	goto L1
L73:
	;
	goto L72
L74:
	;
	if base.Ui32(v312) < base.Ui32(v307) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v685 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 807, 1))))
	if v685 != int32(1) {
		goto L50
	} else {
		goto L183
	}
L76:
	;
	v334 = v306
	goto L80
L77:
	;
	goto L78
L78:
	;
	goto L75
L79:
	;
	v378 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v378
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 2))) = uint16(v378)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v24 + int32(30)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v36
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 8, 4)))
	if base.Ui32(v387) <= base.Ui32(int32(2)) {
		goto L93
	} else {
		goto L94
	}
L80:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 44, 4)))
	if base.Ui32(v312) < base.Ui32(v339) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v377 = int32(0)
	goto L79
L82:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 36, 4)))
	if v370 != 0 {
		v334 = v370
		goto L80
	} else {
		goto L92
	}
L83:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 64, 4)))
	if v341 == int32(0) {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 60, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344+v341<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 12, 4)))
	if base.Ui32(v351) < base.Ui32(v312) {
		goto L82
	} else {
		goto L85
	}
L85:
	;
	v355 = v341
	v356 = v344
	goto L86
L86:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 12, 4)))
	if v312 != v359 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v377 = v358
	goto L79
L88:
	;
	v364 = v355 - int32(1)
	if v364 != 0 {
		v355 = v364
		v356 = v356 + int32(4)
		goto L86
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	goto L87
L91:
	;
	goto L82
L92:
	;
	goto L81
L93:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387<<(uint(int32(2))%32))), 16835808, 4)))
	v393 = v392
	goto L95
L94:
	;
	v393 = int32(8951523)
	goto L95
L95:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 424, 4)))
	if v395 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 288, 4)))
	base.MemoryCopy(m, v396, v397, v395)
	goto L98
L97:
	;
	goto L98
L98:
	;
	goto L99
L99:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 48, 4)))
	v405 = m.T0[v404].(func(*base.Module, int32, int32, int32, int32) int32)(m, v400, int32(8609833), int32(3), v36)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v660 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 1))))
	if v660 == int32(1) {
		goto L174
	} else {
		goto L175
	}
L101:
	;
	v641 = int32(m.ExcTag)
	v642 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 1))))
	if v645 == int32(1) {
		goto L166
	} else {
		goto L167
	}
L102:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 4, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 816, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 820, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 48, 4)))
	v413 = m.T0[v412].(func(*base.Module, int32, int32, int32, int32) int32)(m, v408, v409, v410, v36)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 8, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 808, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 812, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 48, 4)))
	v421 = m.T0[v420].(func(*base.Module, int32, int32, int32, int32) int32)(m, v416, v417, v418, v36)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L101
	} else {
		goto L104
	}
L104:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 12, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 72, 4)))
	v431 = m.T0[v430].(func(*base.Module, int32, int64, int32) int32)(m, v424, base.I64_extend_i32_u(v312)+int64(1), int32(1))
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L101
	} else {
		goto L105
	}
L105:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 16, 4)))
	v435 = F_strlen(m, v393)
	mBase = m.M
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 48, 4)))
	v438 = m.T0[v437].(func(*base.Module, int32, int32, int32, int32) int32)(m, v434, v393, v435, v36)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L101
	} else {
		goto L106
	}
L106:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 16, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 8, 4)))
	if v442 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 1))))
	v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 102, 1))))
	v447 = v443 & (v444 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 1))) = uint8(v447)
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v450 = v449
	goto L109
L108:
	;
	v450 = v440
	goto L109
L109:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 20, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 4, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 48, 4)))
	v456 = m.T0[v455].(func(*base.Module, int32, int32, int32, int32) int32)(m, v451, v452, v453, v36)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L101
	} else {
		goto L110
	}
L110:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 20, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 8, 4)))
	if v460 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))))
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 102, 1))))
	v465 = v461 & (v462 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))) = uint8(v465)
	goto L113
L112:
	;
	goto L113
L113:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 8, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v472 = F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m, v468, v469, v24+int32(796))
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L101
	} else {
		goto L114
	}
L114:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 60, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 796, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 800, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 48, 4)))
	v480 = m.T0[v479].(func(*base.Module, int32, int32, int32, int32) int32)(m, v475, v476, v477, v36)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L101
	} else {
		goto L115
	}
L115:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 4)))
	v483 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2424, 4))) = v483
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2412, 4))) = v24 + int32(2430)
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2408, 4))) = v487
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2428, 2))) = uint16(v483)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2416, 8))) = int64(3289944948736)
	if v482 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	goto L120
L117:
	;
	goto L118
L118:
	;
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2428, 1))))
	if v587 == int32(1) {
		goto L152
	} else {
		goto L153
	}
L119:
	;
	goto L118
L120:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 368, 4)))
	v495 = m.T0[v494].(func(*base.Module, int32) int32)(m, v482)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L119
L122:
	;
	v563 = int32(m.ExcTag)
	v564 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2428, 1))))
	if v567 == int32(1) {
		goto L144
	} else {
		goto L145
	}
L123:
	;
	if v495 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v497 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3199, 1))) = uint8(v497)
	v504 = F__ZN6String6appendEPKcm(m, v24+int32(8), v24+int32(3199), int32(1))
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L122
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v482, v24+int32(2408), int32(41625), int32(0))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L122
	} else {
		goto L128
	}
L127:
	;
	goto L126
L128:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2416, 4)))
	if v512 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	if v495 == int32(0) {
		goto L119
	} else {
		goto L142
	}
L130:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2412, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v517 = v516 + v512
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	if base.Ui32(v518) <= base.Ui32(v517) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	if base.Ui32(v520) <= base.Ui32(int32(4095)) {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	goto L133
L133:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v535 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533+v517)), 0, 1))) = uint8(v535)
	if v512 != 0 {
		goto L139
	} else {
		goto L140
	}
L134:
	;
	v526 = v520<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v526
	v528 = v526
	goto L136
L135:
	;
	v528 = v520
	goto L136
L136:
	;
	v530 = F__ZN13Binary_string11realloc_rawEm(m, v24+int32(12), v528+v517)
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L122
	} else {
		goto L137
	}
L137:
	;
	if v530 != 0 {
		goto L129
	} else {
		goto L138
	}
L138:
	;
	goto L133
L139:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	base.MemoryCopy(m, v537+v538, v515, v512)
	goto L141
L140:
	;
	goto L141
L141:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v541 + v512
	goto L129
L142:
	;
	v549 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3199, 1))) = uint8(v549)
	v556 = F__ZN6String6appendEPKcm(m, v24+int32(8), v24+int32(3199), int32(1))
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L122
	} else {
		goto L143
	}
L143:
	;
	goto L121
L144:
	;
	v570 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2428, 1))) = uint8(v570)
	goto L147
L145:
	;
	goto L146
L146:
	;
	{
		m.ExcTag = uint32(v563)
		m.ExcVals[0] = uint64(v564)
		m.ExcPending = 1
	}
	goto L101
L147:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2412, 4)))
	F_my_free(m, v572)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	goto L146
L149:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L101
	} else {
		goto L151
	}
L150:
	;
	goto L148
L151:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L152:
	;
	v590 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2428, 1))) = uint8(v590)
	goto L155
L153:
	;
	goto L154
L154:
	;
	if v482 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L155:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2412, 4)))
	F_my_free(m, v592)
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	goto L154
L157:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L101
	} else {
		goto L159
	}
L158:
	;
	goto L156
L159:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L160:
	;
	F__ZL19store_variable_typeP3THDRK16Spvar_definitionRK16Lex_ident_columnP5TABLEP11TABLE_SHAREPK15charset_info_stS8_j(m, l0, v377+int32(24), v377, v24+int32(848), v24+int32(1560), v36, l1, int32(6))
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L101
	} else {
		goto L164
	}
L161:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 64, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 48, 4)))
	v609 = m.T0[v608].(func(*base.Module, int32, int32, int32, int32) int32)(m, v604, v605, v606, v36)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L101
	} else {
		goto L162
	}
L162:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 64, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 8, 4)))
	if v613 == int32(0) {
		goto L160
	} else {
		goto L163
	}
L163:
	;
	v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	v617 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 102, 1))))
	v620 = v616 & (v617 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))) = uint8(v620)
	goto L160
L164:
	;
	v633 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l1)
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L101
	} else {
		goto L165
	}
L165:
	;
	goto L100
L166:
	;
	v648 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 1))) = uint8(v648)
	goto L169
L167:
	;
	goto L168
L168:
	;
	{
		m.ExcTag = uint32(v641)
		m.ExcVals[0] = uint64(v642)
		m.ExcPending = 1
	}
	goto L53
L169:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	F_my_free(m, v650)
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	goto L168
L171:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v658 = m.ExcPending
	if v658 != 0 {
		goto L53
	} else {
		goto L173
	}
L172:
	;
	goto L170
L173:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L174:
	;
	v663 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 1))) = uint8(v663)
	goto L177
L175:
	;
	goto L176
L176:
	;
	if v633 == int32(0) {
		v312 = v312 + int32(1)
		goto L74
	} else {
		goto L182
	}
L177:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	F_my_free(m, v665)
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	goto L176
L179:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v673 = m.ExcPending
	if v673 != 0 {
		goto L53
	} else {
		goto L181
	}
L180:
	;
	goto L178
L181:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L182:
	;
	goto L78
L183:
	;
	F__ZN7sp_head7destroyEPS_(m, v206)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L53
	} else {
		goto L184
	}
L184:
	;
	goto L52
L185:
	;
	v795 = v741
	goto L1
L186:
	;
	v774 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1032, 1))) = uint8(v774)
	goto L189
L187:
	;
	goto L188
L188:
	;
	{
		m.ExcTag = uint32(v767)
		m.ExcVals[0] = uint64(v768)
		m.ExcPending = 1
	}
	goto L193
L189:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1016, 4)))
	F_my_free(m, v776)
	mBase = m.M
	v778 = m.ExcPending
	if v778 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	goto L188
L191:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	goto L190
L193:
	;
	return int32(0)
L194:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L195:
	;
	v812 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1032, 1))) = uint8(v812)
	goto L198
L196:
	;
	goto L197
L197:
	;
	m.G0 = v24 + int32(3200)
	return v795
L198:
	;
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1016, 4)))
	F_my_free(m, v814)
	mBase = m.M
	v816 = m.ExcPending
	if v816 != 0 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	goto L197
L200:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v822 = m.ExcPending
	if v822 != 0 {
		goto L193
	} else {
		goto L202
	}
L201:
	;
	goto L199
L202:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z19trx_undo_read_v_idxPK12dict_table_tPKhbPbPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int64
	_ = v182
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v324 int64
	_ = v324
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v340 int32
	_ = v340
	var v353 int32
	_ = v353
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	v6 = int32(0)
	if l2 == v6 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v367 - int32(1023)
	return v364
L2:
	;
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(-1)
	v29 = v22 + int32(2)
	v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 1))))
	if int32(0) <= v30 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v14 != 0 {
		v22 = l1
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v16 = int32(241)
	v17 = base.B2i32(v15 == v16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v17)
	v19 = l1 + v17
	if v15 != v16 {
		v364 = v19
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v364 = l1
	goto L1
L7:
	;
	v22 = v19
	goto L2
L8:
	;
	if v89 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	v89 = v30 & int32(255)
	v90 = int32(1)
	goto L8
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v30) <= base.Ui32(int32(-65)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 2))))
	v39 = int32(8)
	v89 = (v38<<(uint(v39)%32) | int32(base.Ui32(v38)>>(uint(v39)%32))) & int32(16383)
	v90 = int32(2)
	goto L8
L13:
	;
	goto L14
L14:
	;
	if base.Ui32(v30) <= base.Ui32(int32(-33)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(4))), 0, 1))))
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	v89 = v51 | (v52<<(uint(int32(16))%32)|v52)&int32(2096896)
	v90 = int32(3)
	goto L8
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(v30) <= base.Ui32(int32(-17)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v64 = v62 & int32(-241)
	v70 = int32(8)
	v89 = int32(base.Ui32((v62^base.I32_rotr(v64, int32(16)))&int32(-16711936))>>(uint(v70)%32)) ^ base.I32_rotr(v64, v70)
	v90 = int32(4)
	goto L8
L19:
	;
	goto L20
L20:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 3, 4)))
	v82 = int32(8)
	v89 = int32(base.Ui32((v76^base.I32_rotr(v76, int32(16)))&int32(-16711936))>>(uint(v82)%32)) ^ base.I32_rotr(v76, v82)
	v90 = int32(5)
	goto L8
L21:
	;
	v353 = int32(8)
	return v22 + (v25<<(uint(v353)%32)|int32(base.Ui32(v25&int32(65280))>>(uint(v353)%32)))&int32(65535)
L22:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v97 = v29 + v90
	v104 = v6
	goto L23
L23:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if v107 == int32(255) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L21
L25:
	;
	v247 = v244 + v179
	v248 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	if int32(0) <= v248 {
		goto L55
	} else {
		goto L56
	}
L26:
	;
	v111 = v97 + int32(1)
	v112 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 1))))
	if int32(0) <= v112 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v179 = v97
	v180 = v107
	v182 = int64(0)
	goto L28
L28:
	;
	if int32(0) <= base.I32_extend8_s(v180) {
		goto L42
	} else {
		goto L43
	}
L29:
	;
	v176 = v111 + v171
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	v179 = v176
	v180 = v177
	v182 = base.I64_extend_i32_u(v172) << (uint(int64(32)) % 64)
	goto L28
L30:
	;
	v171 = int32(1)
	v172 = v112 & int32(255)
	goto L29
L31:
	;
	goto L32
L32:
	;
	if base.Ui32(v112) <= base.Ui32(int32(-65)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 2))))
	v122 = int32(8)
	v171 = int32(2)
	v172 = (v121<<(uint(v122)%32) | int32(base.Ui32(v121)>>(uint(v122)%32))) & int32(16383)
	goto L29
L34:
	;
	goto L35
L35:
	;
	if base.Ui32(v112) <= base.Ui32(int32(-33)) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v131 = int32(3)
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v131)), 0, 1))))
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 2))))
	v171 = v131
	v172 = v134 | (v135<<(uint(int32(16))%32)|v135)&int32(2096896)
	goto L29
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(v112) <= base.Ui32(int32(-17)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v147 = v145 & int32(-241)
	v153 = int32(8)
	v171 = int32(4)
	v172 = int32(base.Ui32((v145^base.I32_rotr(v147, int32(16)))&int32(-16711936))>>(uint(v153)%32)) ^ base.I32_rotr(v147, v153)
	goto L29
L40:
	;
	goto L41
L41:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 4)))
	v165 = int32(8)
	v171 = int32(5)
	v172 = int32(base.Ui32((v159^base.I32_rotr(v159, int32(16)))&int32(-16711936))>>(uint(v165)%32)) ^ base.I32_rotr(v159, v165)
	goto L29
L42:
	;
	v243 = v180 & int32(255)
	v244 = int32(1)
	goto L25
L43:
	;
	goto L44
L44:
	;
	v190 = v180 & int32(255)
	if base.Ui32(v190) <= base.Ui32(int32(191)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 2))))
	v194 = int32(8)
	v243 = (v193<<(uint(v194)%32) | int32(base.Ui32(v193)>>(uint(v194)%32))) & int32(16383)
	v244 = int32(2)
	goto L25
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v190) <= base.Ui32(int32(223)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(2))), 0, 1))))
	v207 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 2))))
	v243 = v206 | (v207<<(uint(int32(16))%32)|v207)&int32(2096896)
	v244 = int32(3)
	goto L25
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v190) <= base.Ui32(int32(239)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v219 = v217 & int32(-241)
	v225 = int32(8)
	v243 = int32(base.Ui32((v217^base.I32_rotr(v219, int32(16)))&int32(-16711936))>>(uint(v225)%32)) ^ base.I32_rotr(v219, v225)
	v244 = int32(4)
	goto L25
L52:
	;
	goto L53
L53:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 1, 4)))
	v237 = int32(8)
	v243 = int32(base.Ui32((v231^base.I32_rotr(v231, int32(16)))&int32(-16711936))>>(uint(v237)%32)) ^ base.I32_rotr(v231, v237)
	v244 = int32(5)
	goto L25
L54:
	;
	v313 = v93
	goto L68
L55:
	;
	v306 = v248 & int32(255)
	v308 = int32(1)
	goto L54
L56:
	;
	goto L57
L57:
	;
	if base.Ui32(v248) <= base.Ui32(int32(-65)) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 2))))
	v257 = int32(8)
	v306 = (v256<<(uint(v257)%32) | int32(base.Ui32(v256)>>(uint(v257)%32))) & int32(16383)
	v308 = int32(2)
	goto L54
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(v248) <= base.Ui32(int32(-33)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+int32(2))), 0, 1))))
	v270 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 2))))
	v306 = v269 | (v270<<(uint(int32(16))%32)|v270)&int32(2096896)
	v308 = int32(3)
	goto L54
L62:
	;
	goto L63
L63:
	;
	if base.Ui32(v248) <= base.Ui32(int32(-17)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v282 = v280 & int32(-241)
	v288 = int32(8)
	v306 = int32(base.Ui32((v280^base.I32_rotr(v282, int32(16)))&int32(-16711936))>>(uint(v288)%32)) ^ base.I32_rotr(v282, v288)
	v308 = int32(4)
	goto L54
L65:
	;
	goto L66
L66:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 1, 4)))
	v300 = int32(8)
	v306 = int32(base.Ui32((v294^base.I32_rotr(v294, int32(16)))&int32(-16711936))>>(uint(v300)%32)) ^ base.I32_rotr(v294, v300)
	v308 = int32(5)
	goto L54
L67:
	;
	v340 = v104 + int32(1)
	if v340 != v89 {
		v97 = v308 + v247
		v104 = v340
		goto L23
	} else {
		goto L72
	}
L68:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 60, 4)))
	if v321 == int32(0) {
		goto L67
	} else {
		goto L70
	}
L69:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(40))), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+v306*int32(12))), 0, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(base.Ui32(v333)>>(uint(int32(10))%32)) & int32(1023)
	goto L21
L70:
	;
	v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 8)))
	if v324 != base.I64_extend_i32_u(v243)|v182 {
		v313 = v321
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	goto L24
}
