package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL16index_stats_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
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
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int64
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
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v161 int32
	_ = v161
	v12 = m.G0
	v14 = v12 - int32(1312)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v18 = F___pthread_mutex_lock(m, int32(27406612))
	mBase = m.M
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27501532, 0, 4)))
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v14 + int32(1312)
	return v161
L2:
	;
	v148 = F___pthread_mutex_unlock(m, int32(27406612))
	mBase = m.M
	v161 = int32(1)
	goto L1
L3:
	;
	v22 = v14 + int32(512)
	v29 = int32(0)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v145 = F___pthread_mutex_unlock(m, int32(27406612))
	mBase = m.M
	v161 = int32(0)
	goto L1
L6:
	;
	v34 = int32(27501520)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27501520, 12, 4)))
	if base.Ui32(v29) < base.Ui32(v36) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L5
L8:
	;
	base.MemoryFill(m, v14+int32(8), int32(0), int32(1304))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v43
	v50 = F_strlen(m, v43)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v50
	v54 = v43 + v50 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v54
	v56 = F_strlen(m, v54)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 512, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v56
	if v22 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27501520, 20, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v29*int32(12))), 8, 4)))
	v43 = v42
	goto L11
L10:
	;
	v43 = int32(0)
	goto L11
L11:
	;
	goto L8
L12:
	;
	goto L16
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = int64(1099511627775)
	goto L15
L14:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 580, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 48, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32, int32, int32) int32)(m, v69, v70, v71, v73)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v129 = v29 + int32(1)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27501532, 0, 4)))
	if base.Ui32(v129) < base.Ui32(v131) {
		v29 = v129
		goto L6
	} else {
		goto L27
	}
L19:
	;
	return int32(0)
L20:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 48, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32, int32, int32, int32) int32)(m, v81, v82, v83, v85)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 48, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32, int32, int32, int32) int32)(m, v91, v66+v67+int32(1), v65-(v66+v71)-int32(3), v100)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 584, 8)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 72, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int64, int32) int32)(m, v106, v107, int32(1))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 4)))
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 592, 8)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 72, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int64, int32) int32)(m, v114, v115, int32(1))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	v121 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v16)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	if v121 != 0 {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	goto L18
L27:
	;
	goto L7
}
func F__ZL16rtr_page_cal_mbrPK12dict_index_tPK11buf_block_tP7rtr_mbrP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 float64
	_ = v89
	var v90 float64
	_ = v90
	var v91 float64
	_ = v91
	var v92 float64
	_ = v92
	var v96 int32
	_ = v96
	var v103 float64
	_ = v103
	var v104 float64
	_ = v104
	var v105 float64
	_ = v105
	var v106 float64
	_ = v106
	var v110 float64
	_ = v110
	var v111 float64
	_ = v111
	var v114 float64
	_ = v114
	var v117 float64
	_ = v117
	var v118 float64
	_ = v118
	var v119 float64
	_ = v119
	var v122 float64
	_ = v122
	var v125 float64
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	v5 = int32(0)
	v18 = m.G0
	v19 = int32(16)
	v20 = v18 - v19
	m.G0 = v20
	v22, v22__h = 0x7fefffffffffffff, 0xffefffffffffffff
	base.Simd_p_v128_store(m, l2, v19, v22, v22__h)
	base.Simd_p_v128_store(m, l2, v5, v22, v22__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l3
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 42, 1))))
	if v5 <= v31 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v34 = int32(101)
	goto L3
L2:
	;
	v34 = int32(99)
	goto L3
L3:
	;
	v35 = v28 + v34
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35-int32(2))), 0, 2))))
	v39 = int32(8)
	v45 = (v38<<(uint(v39)%32) | int32(base.Ui32(v38)>>(uint(v39)%32))) & int32(65535)
	v47 = int32(0)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v51 = v35 & (v47 - v49)
	v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 42, 1))))
	if v52 < v47 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v20 + int32(16)
	return
L5:
	;
	if v38 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	v62 = v45
	v63 = int32(116)
	goto L7
L7:
	;
	if base.Ui32(v62) < base.Ui32(v63) {
		goto L4
	} else {
		goto L9
	}
L8:
	;
	v62 = (v49 - int32(1)) & (v45 + v35)
	v63 = int32(112)
	goto L7
L9:
	;
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(40))), 0, 2))))
	v68 = int32(8)
	if base.Ui32((v67<<(uint(v68)%32)|int32(base.Ui32(v67)>>(uint(v68)%32)))&int32(65535)) < base.Ui32(v62) {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v76 = v62 + v51
	v77 = int32(0)
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 2))))
	if v79 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v83 = v77
	goto L13
L12:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v83 = v80 & int32(1023)
	goto L13
L13:
	;
	v87 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v76, l0, v77, v83, int32(-1), v20+int32(12))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return
L15:
	;
	v89 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
	v90 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v91 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v92 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v96 = v76
	v103 = v89
	v104 = v90
	v105 = v91
	v106 = v92
	goto L16
L16:
	;
	v110 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 8)))
	v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	if base.F64_lt(v111, v106) != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L4
L18:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v111
	v114 = v111
	goto L20
L19:
	;
	v114 = v106
	goto L20
L20:
	;
	if base.F64_gt(v110, v105) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8))) = v110
	v117 = v110
	goto L23
L22:
	;
	v117 = v105
	goto L23
L23:
	;
	v118 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 24, 8)))
	v119 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 8)))
	if base.F64_lt(v119, v104) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v119
	v122 = v119
	goto L26
L25:
	;
	v122 = v104
	goto L26
L26:
	;
	if base.F64_gt(v118, v103) != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8))) = v118
	v125 = v118
	goto L29
L28:
	;
	v125 = v103
	goto L29
L29:
	;
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96-int32(2))), 0, 2))))
	v129 = int32(8)
	v135 = (v128<<(uint(v129)%32) | int32(base.Ui32(v128)>>(uint(v129)%32))) & int32(65535)
	v137 = int32(0)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v141 = (v137 - v139) & v96
	v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 42, 1))))
	if v142 < v137 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	if v128 == int32(0) {
		goto L4
	} else {
		goto L33
	}
L31:
	;
	v152 = v135
	v153 = int32(116)
	goto L32
L32:
	;
	if base.Ui32(v152) < base.Ui32(v153) {
		goto L4
	} else {
		goto L34
	}
L33:
	;
	v152 = (v139 - int32(1)) & (v135 + v96)
	v153 = int32(112)
	goto L32
L34:
	;
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(40))), 0, 2))))
	v158 = int32(8)
	if base.Ui32((v157<<(uint(v158)%32)|int32(base.Ui32(v157)>>(uint(v158)%32)))&int32(65535)) < base.Ui32(v152) {
		goto L4
	} else {
		goto L35
	}
L35:
	;
	v166 = v152 + v141
	if v166&(v139-int32(1))&int32(65531) != int32(112) {
		v96 = v166
		v103 = v125
		v104 = v122
		v105 = v117
		v106 = v114
		goto L16
	} else {
		goto L36
	}
L36:
	;
	goto L17
}
func F__ZL16yy_create_bufferP8_IO_FILEi(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v88 int32
	_ = v88
	v7 = F___wrap_malloc(m, int32(48))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(16384)
			v14 = F___wrap_malloc(m, int32(16386))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v14
				if v14 == int32(0) {
					if v7 == int32(0) {
					} else {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v77 == int32(0) {
						} else {
							v81 = F_malloc_usable_size(m, v7)
							mBase = m.M
							v84 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v81))
						}
					}
					F_dlfree(m, v7)
					mBase = m.M
					F__ZL14yy_fatal_errorPKc(m, int32(8894680))
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v19 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v19
					v21 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v21
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))) = uint16(v21)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4))) = v21
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v14
					v30 = m.G1
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586840, 0, 4)))
					if v32 == v21 {
						v55 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v55
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = v55
						v62 = int32(0)
						v63 = int32(36)
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						if v7 != v35 {
							v55 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = v55
							v62 = int32(0)
							v63 = int32(36)
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586876, 0, 4))) = v38
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586844, 0, 4))) = v41
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586860, 0, 4))) = v41
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586832, 0, 4))) = v46
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l0
							v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 1))) = uint8(v50)
							v62 = int32(1)
							v63 = int32(40)
						}
					}
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v7)), 0, 4))) = v62
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v64
					return v7
				}
			}
		} else {
			F__ZL14yy_fatal_errorPKc(m, int32(8894680))
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
