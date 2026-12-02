package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z21append_create_optionsP3THDP6StringP19engine_option_valuebP25st_ha_create_table_option(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return
L2:
	;
	if l3 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v21 = l2
	goto L6
L4:
	;
	goto L5
L5:
	;
	v59 = l2
	v60 = int32(0)
	goto L17
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v30 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 1))) = uint8(v30)
	v35 = F__ZN6String6appendEPKcm(m, l1, v13+int32(14), int32(1))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	if v55 != 0 {
		v21 = v55
		goto L6
	} else {
		goto L16
	}
L11:
	;
	return
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4)))
	v41 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l1, v37, v40)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v43 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v43)
	v48 = F__ZN6String6appendEPKcm(m, l1, v13+int32(15), int32(1))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	F__Z16append_unescapedP6StringPKcmb(m, l1, v50, v51, int32(0))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L10
L16:
	;
	goto L1
L17:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	if v67 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v161&int32(1) == int32(0) {
		goto L1
	} else {
		goto L43
	}
L19:
	;
	v68 = int32(0)
	if l4 == v68 {
		v116 = v68
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v161 = v60
	goto L21
L21:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
	if v168 != 0 {
		v59 = v168
		v60 = v161
		goto L17
	} else {
		goto L42
	}
L22:
	;
	v132 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 1))) = uint8(v132)
	v137 = F__ZN6String6appendEPKcm(m, l1, v13+int32(14), int32(1))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L11
	} else {
		goto L38
	}
L23:
	;
	v130 = F__ZN6String6appendEPKcm(m, l1, v128, int32(3))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L11
	} else {
		goto L37
	}
L24:
	;
	if v116 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v71 == int32(0) {
		v116 = v68
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v82 = l4 + int32(60)
	v83 = v71
	goto L27
L27:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82-int32(52))), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v87), base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))), v83, v94, int32(0))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L11
	} else {
		goto L29
	}
L28:
	;
	v116 = v102
	goto L24
L29:
	;
	v102 = base.B2i32(v99 == int32(0))
	if v99 == int32(0) {
		v116 = v102
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	if v105 != 0 {
		v82 = v82 + int32(56)
		v83 = v105
		goto L27
	} else {
		goto L31
	}
L31:
	;
	goto L28
L32:
	;
	if v60&int32(1) != 0 {
		goto L22
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	if v60&int32(1) == int32(0) {
		goto L22
	} else {
		goto L36
	}
L35:
	;
	v128 = int32(8863501)
	goto L23
L36:
	;
	v128 = int32(8825483)
	goto L23
L37:
	;
	goto L22
L38:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(4))), 0, 4)))
	v143 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l1, v139, v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L11
	} else {
		goto L39
	}
L39:
	;
	v145 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v145)
	v150 = F__ZN6String6appendEPKcm(m, l1, v13+int32(15), int32(1))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L11
	} else {
		goto L40
	}
L40:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	v155 = v116 ^ int32(1)
	F__Z16append_unescapedP6StringPKcmb(m, l1, v152, v153, v155)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L11
	} else {
		goto L41
	}
L41:
	;
	v161 = v155
	goto L21
L42:
	;
	goto L18
L43:
	;
	v175 = F__ZN6String6appendEPKcm(m, l1, int32(8825483), int32(3))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L11
	} else {
		goto L44
	}
L44:
	;
	goto L1
}
func F__Z21btr_level_list_removeRK11buf_block_tRK12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v34 int64
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v133 int32
	_ = v133
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	v11 = m.G0
	v12 = int32(16)
	v13 = v11 - v12
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v23 = int32(8)
	v27 = int32(base.Ui32((v17^base.I32_rotr(v17, v12))&int32(-16711936))>>(uint(v23)%32)) ^ base.I32_rotr(v17, v23)
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v17 == int32(-1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v201
L2:
	;
	v96 = int32(8)
	v100 = int32(base.Ui32((v16^base.I32_rotr(v16, int32(16)))&int32(-16711936))>>(uint(v96)%32)) ^ base.I32_rotr(v16, v96)
	if v16 == int32(-1) {
		goto L19
	} else {
		goto L20
	}
L3:
	;
	v86 = int32(0)
	v87 = v28
	goto L2
L4:
	;
	goto L5
L5:
	;
	v34 = base.I64_extend_i32_u(v27) | v28&int64(-4294967296)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v35 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v37 = v35
	v40 = v36
	goto L9
L7:
	;
	goto L8
L8:
	;
	v76 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, l1, v27, int32(2), l2, v13+int32(12), int32(0))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(4))), 0, 4)))
	if v49&int32(-17) == int32(2) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8)))
	if v55 == v34 {
		v86 = v54
		v87 = v34
		goto L2
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v61 = v37 - int32(1)
	if v61 != 0 {
		v37 = v61
		v40 = v40 + int32(8)
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	goto L10
L16:
	;
	return int32(0)
L17:
	;
	if v76 != 0 {
		v86 = v76
		v87 = v34
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v201 = v80
	goto L1
L19:
	;
	v183 = int32(0)
	if v86 == v183 {
		v201 = v183
		goto L1
	} else {
		goto L37
	}
L20:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v103 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 168, 4)))
	v163 = v161 + int32(8)
	v164 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l2, v155, v163, v27)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L16
	} else {
		goto L34
	}
L22:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v109 = v103
	v112 = v108
	goto L25
L23:
	;
	goto L24
L24:
	;
	v148 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, l1, v100, int32(2), l2, v13+int32(12), int32(0))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L16
	} else {
		goto L32
	}
L25:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(4))), 0, 4)))
	if v121&int32(-17) == int32(2) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
	if v127 == base.I64_extend_i32_u(v100)|v87&int64(-4294967296) {
		v155 = v126
		goto L21
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v133 = v109 - int32(1)
	if v133 != 0 {
		v109 = v133
		v112 = v112 + int32(8)
		goto L25
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	goto L26
L32:
	;
	if v148 != 0 {
		v155 = v148
		goto L21
	} else {
		goto L33
	}
L33:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v201 = v150
	goto L1
L34:
	;
	if v164 == int32(0) {
		goto L19
	} else {
		goto L35
	}
L35:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 172, 4)))
	if v168 == int32(0) {
		goto L19
	} else {
		goto L36
	}
L36:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4))) = v171
	goto L19
L37:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 168, 4)))
	v188 = v186 + int32(12)
	v189 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l2, v86, v188, v100)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L16
	} else {
		goto L38
	}
L38:
	;
	if v189 == int32(0) {
		v201 = v183
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 172, 4)))
	if v193 == int32(0) {
		v201 = v183
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 12, 4))) = v196
	v201 = v183
	goto L1
}
func F__Z21buf_LRU_truncate_tempj(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	v7 = m.G0
	v9 = v7 - int32(720)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739428, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v18 = v13 & (int32(0) - v16)
	if base.Ui32(l0) <= base.Ui32(v18) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = v18
	goto L4
L2:
	;
	goto L3
L3:
	;
	v115 = int32(18740096)
	v116 = F___pthread_mutex_lock(m, v115)
	mBase = m.M
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740680, 0, 4)))
	if v118 != 0 {
		goto L23
	} else {
		goto L24
	}
L4:
	;
	goto L6
L5:
	;
	goto L3
L6:
	;
	goto L9
L7:
	;
	F__ZN5mtr_tD2Ev(m, v9)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L19
	} else {
		goto L21
	}
L8:
	;
	v98 = int32(m.ExcTag)
	v99 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	F__ZN5mtr_tD2Ev(m, v9)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L19
	} else {
		goto L20
	}
L9:
	;
	v26 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 688, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4))) = v26
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v26
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v9 + int32(32)
	v41 = v9 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 176, 4))) = v41
	v44 = v9 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = v41
	goto L12
L10:
	;
	v48 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 688, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4))) = v48
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 2))) = uint16(v48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v48
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 712, 4))) = v48
	v65 = v9 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 176, 4))) = v65
	v68 = v9 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = v65
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 1))))
	v74 = v72 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 1))) = uint8(v74)
	goto L13
L12:
	;
	goto L10
L13:
	;
	v80 = int32(0)
	v83 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v23)|int64(-8589934592), int32(2), v80, int32(12), v9, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	if v83 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v85 = int32(180)
	v86 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v83, int32(180), 4)))))
	v92 = base.AtomicRmwSub32(m, v83, v85, v86&int32(-536870912)-int32(3))
	goto L17
L16:
	;
	goto L17
L17:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	F__ZN5mtr_t6commitEv(m, v9)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	goto L7
L19:
	;
	return
L20:
	;
	{
		m.ExcTag = uint32(v98)
		m.ExcVals[0] = uint64(v99)
		m.ExcPending = 1
	}
	goto L19
L21:
	;
	v107 = v23 - v94
	if base.Ui32(l0) <= base.Ui32(v107) {
		v23 = v107
		goto L4
	} else {
		goto L22
	}
L22:
	;
	goto L5
L23:
	;
	v123 = v118
	goto L26
L24:
	;
	goto L25
L25:
	;
	v140 = F___pthread_mutex_unlock(m, v115)
	mBase = m.M
	m.G0 = v9 + int32(720)
	return
L26:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 196, 4)))
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8)))
	if base.Ui64(base.I64_extend_i32_u(l0)|int64(-8589934592)) <= base.Ui64(v129) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L25
L28:
	;
	v132 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v123, int32(1))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L19
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if v128 != 0 {
		v123 = v128
		goto L26
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	goto L27
}
func F__Z21ha_delete_table_forceP3THDPKcPK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 1))) = uint8(v10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(16071520)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(0)
	v24 = v8 + int32(12)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v26 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v26
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v24
	v34 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(3302), int32(1), int32(8), v8+int32(28))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		return int32(0)
	} else {
		if v34 == int32(0) {
			v40 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 1))) = uint8(v40)
			v47 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(3302), int32(1), int32(8), v8+int32(28))
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				if v47 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = int32(0)
				}
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v54
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
				m.G0 = v8 + int32(48)
				return v56
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = int32(0)
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v54
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
			m.G0 = v8 + int32(48)
			return v56
		}
	}
}
func F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v35 int64
	_ = v35
	var v42 int64
	_ = v42
	var v45 int64
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v70 int32
	_ = v70
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v80 int64
	_ = v80
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v93 int64
	_ = v93
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v106 int64
	_ = v106
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v325 int32
	_ = v325
	var v326 int64
	_ = v326
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v338 int64
	_ = v338
	var v339 int32
	_ = v339
	var v341 int64
	_ = v341
	var v348 int64
	_ = v348
	var v351 int64
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int64
	_ = v359
	var v365 int32
	_ = v365
	var v368 int64
	_ = v368
	var v371 int64
	_ = v371
	var v372 int64
	_ = v372
	var v376 int32
	_ = v376
	var v378 int64
	_ = v378
	var v379 int64
	_ = v379
	var v381 int64
	_ = v381
	var v386 int64
	_ = v386
	var v393 int64
	_ = v393
	var v394 int64
	_ = v394
	var v399 int64
	_ = v399
	var v406 int64
	_ = v406
	var v407 int64
	_ = v407
	var v412 int64
	_ = v412
	var v419 int64
	_ = v419
	var v420 int64
	_ = v420
	var v422 int32
	_ = v422
	var v427 int64
	_ = v427
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v541 int32
	_ = v541
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	v15 = base.I64_extend_i32_u(int32(-1))
	v16 = l1 + l2
	v20 = (l1 + int32(15)) & int32(-16)
	if base.Ui32(v16) < base.Ui32(v20) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v435 = base.I32_rem_u_s(base.I32_wrap_i64(v427)^int32(-1), v434)
	v438 = v433 + v435<<(uint(int32(2))%32)
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4)))
	if v439 != 0 {
		goto L46
	} else {
		goto L47
	}
L2:
	;
	v124 = v16 - v120
	if int32(16) <= v124 {
		goto L20
	} else {
		goto L21
	}
L3:
	;
	v120 = l1
	v121 = v15
	goto L2
L4:
	;
	goto L5
L5:
	;
	if l1 == v20 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v120 = l1
	v121 = v15
	goto L2
L7:
	;
	goto L8
L8:
	;
	v23 = int32(0)
	v26 = (v23 - l1) & int32(3)
	if v26 == v23 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if base.Ui32(int32(-4)) < base.Ui32(l1-v20) {
		v120 = v20
		v121 = v53
		goto L2
	} else {
		goto L16
	}
L10:
	;
	v50 = l1
	v53 = v15
	goto L9
L11:
	;
	goto L12
L12:
	;
	v29 = l1
	v32 = v15
	v33 = v26
	goto L13
L13:
	;
	v35 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v42 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v35^v32&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v45 = v42 ^ int64(base.Ui64(v32)>>(uint(int64(8))%64))
	v46 = int32(1)
	v47 = v29 + v46
	v49 = v33 - v46
	if v49 != 0 {
		v29 = v47
		v32 = v45
		v33 = v49
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v50 = v47
	v53 = v45
	goto L9
L15:
	;
	goto L14
L16:
	;
	v59 = v50
	v62 = v53
	goto L17
L17:
	;
	v65 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	v66 = int64(255)
	v70 = int32(2)
	v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v65^v62&v66)<<(uint(v70)%32))), 16320896, 4))))
	v73 = int64(8)
	v75 = v72 ^ int64(base.Ui64(v62)>>(uint(v73)%64))
	v80 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(1))), 0, 1))))
	v87 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v80^v75&v66)<<(uint(v70)%32))), 16320896, 4))))
	v88 = int64(base.Ui64(v75)>>(uint(v73)%64)) ^ v87
	v93 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v70)), 0, 1))))
	v100 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v93^v88&v66)<<(uint(v70)%32))), 16320896, 4))))
	v101 = int64(base.Ui64(v88)>>(uint(v73)%64)) ^ v100
	v106 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(3))), 0, 1))))
	v113 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v106^v101&v66)<<(uint(v70)%32))), 16320896, 4))))
	v114 = int64(base.Ui64(v101)>>(uint(v73)%64)) ^ v113
	v116 = v59 + int32(4)
	if v116 != v20 {
		v59 = v116
		v62 = v114
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v120 = v20
	v121 = v114
	goto L2
L19:
	;
	goto L18
L20:
	;
	v129 = base.I32_wrap_i64(v121)
	v131 = v120
	v133 = v16 - v120
	goto L23
L21:
	;
	v250 = v120
	v251 = v121
	v252 = v124
	goto L22
L22:
	;
	if int32(8) <= v252 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(12))), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(8))), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(4))), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v145 = v144 ^ v129
	v146 = int32(6)
	v148 = int32(1020)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v145)>>(uint(v146)%32))&v148)), 16322944, 4)))
	v151 = int32(255)
	v153 = int32(2)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145&v151<<(uint(v153)%32))), 16321920, 4)))
	v157 = int32(14)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v145)>>(uint(v157)%32))&v148)), 16323968, 4)))
	v163 = int32(22)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v145)>>(uint(v163)%32))&v148)), 16320896, 4)))
	v169 = v143 ^ (v150 ^ v155 ^ v161 ^ v167)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v169)>>(uint(v146)%32))&v148)), 16322944, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169&v151<<(uint(v153)%32))), 16321920, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v169)>>(uint(v157)%32))&v148)), 16323968, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v169)>>(uint(v163)%32))&v148)), 16320896, 4)))
	v193 = v140 ^ (v174 ^ v179 ^ v185 ^ v191)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v193)>>(uint(v146)%32))&v148)), 16322944, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193&v151<<(uint(v153)%32))), 16321920, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v193)>>(uint(v157)%32))&v148)), 16323968, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v193)>>(uint(v163)%32))&v148)), 16320896, 4)))
	v217 = v137 ^ (v198 ^ v203 ^ v209 ^ v215)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v217)>>(uint(v146)%32))&v148)), 16322944, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217&v151<<(uint(v153)%32))), 16321920, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v217)>>(uint(v157)%32))&v148)), 16323968, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v217)>>(uint(v163)%32))&v148)), 16320896, 4)))
	v240 = v222 ^ v227 ^ v233 ^ v239
	v241 = int32(16)
	v242 = v131 + v241
	v244 = v133 - v241
	if int32(15) < v244 {
		v129 = v240
		v131 = v242
		v133 = v244
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v250 = v242
	v251 = base.I64_extend_i32_u(v240)
	v252 = v244
	goto L22
L25:
	;
	goto L24
L26:
	;
	v258 = base.I32_wrap_i64(v251)
	v260 = v250
	v262 = v16 - v250
	goto L29
L27:
	;
	v325 = v250
	v326 = v251
	goto L28
L28:
	;
	if v325 == v16 {
		v427 = v326
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(4))), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	v268 = v267 ^ v258
	v269 = int32(6)
	v271 = int32(1020)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v268)>>(uint(v269)%32))&v271)), 16322944, 4)))
	v274 = int32(255)
	v276 = int32(2)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268&v274<<(uint(v276)%32))), 16321920, 4)))
	v280 = int32(14)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v268)>>(uint(v280)%32))&v271)), 16323968, 4)))
	v286 = int32(22)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v268)>>(uint(v286)%32))&v271)), 16320896, 4)))
	v292 = v266 ^ (v273 ^ v278 ^ v284 ^ v290)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v292)>>(uint(v269)%32))&v271)), 16322944, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292&v274<<(uint(v276)%32))), 16321920, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v292)>>(uint(v280)%32))&v271)), 16323968, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v292)>>(uint(v286)%32))&v271)), 16320896, 4)))
	v315 = v297 ^ v302 ^ v308 ^ v314
	v316 = int32(8)
	v317 = v260 + v316
	v319 = v262 - v316
	if int32(7) < v319 {
		v258 = v315
		v260 = v317
		v262 = v319
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v325 = v317
	v326 = base.I64_extend_i32_u(v315)
	goto L28
L31:
	;
	goto L30
L32:
	;
	goto L1
L33:
	;
	v332 = (v16 - v325) & int32(3)
	if v332 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v325-v16) {
		v427 = v359
		goto L32
	} else {
		goto L41
	}
L35:
	;
	v356 = v325
	v359 = v326
	goto L34
L36:
	;
	goto L37
L37:
	;
	v335 = v325
	v338 = v326
	v339 = v332
	goto L38
L38:
	;
	v341 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
	v348 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v341^v338&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v351 = v348 ^ int64(base.Ui64(v338)>>(uint(int64(8))%64))
	v352 = int32(1)
	v353 = v335 + v352
	v355 = v339 - v352
	if v355 != 0 {
		v335 = v353
		v338 = v351
		v339 = v355
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v356 = v353
	v359 = v351
	goto L34
L40:
	;
	goto L39
L41:
	;
	v365 = v356
	v368 = v359
	goto L42
L42:
	;
	v371 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 1))))
	v372 = int64(255)
	v376 = int32(2)
	v378 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v371^v368&v372)<<(uint(v376)%32))), 16320896, 4))))
	v379 = int64(8)
	v381 = v378 ^ int64(base.Ui64(v368)>>(uint(v379)%64))
	v386 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(1))), 0, 1))))
	v393 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v386^v381&v372)<<(uint(v376)%32))), 16320896, 4))))
	v394 = int64(base.Ui64(v381)>>(uint(v379)%64)) ^ v393
	v399 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+v376)), 0, 1))))
	v406 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v399^v394&v372)<<(uint(v376)%32))), 16320896, 4))))
	v407 = int64(base.Ui64(v394)>>(uint(v379)%64)) ^ v406
	v412 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(3))), 0, 1))))
	v419 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v412^v407&v372)<<(uint(v376)%32))), 16320896, 4))))
	v420 = int64(base.Ui64(v407)>>(uint(v379)%64)) ^ v419
	v422 = v365 + int32(4)
	if v422 != v16 {
		v365 = v422
		v368 = v420
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v427 = v420
	goto L32
L44:
	;
	goto L43
L45:
	;
	return v556
L46:
	;
	v445 = v439
	goto L49
L47:
	;
	v491 = v438
	goto L48
L48:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l3 != 0 {
		goto L65
	} else {
		goto L66
	}
L49:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	if l2 == v448 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v491 = v445 + int32(8)
	goto L48
L51:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 4, 4)))
	v451 = int32(0)
	if l2 == v451 {
		v475 = v451
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4)))
	if v481 != 0 {
		v445 = v481
		goto L49
	} else {
		goto L64
	}
L54:
	;
	if v475 == int32(0) {
		v556 = v450
		goto L45
	} else {
		goto L63
	}
L55:
	;
	goto L54
L56:
	;
	v456 = v450
	v457 = l1
	v458 = l2
	goto L57
L57:
	;
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 1))))
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 1))))
	if v462 == v463 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v475 = v462 - v463
	goto L55
L59:
	;
	v465 = int32(1)
	v470 = v458 - v465
	if v470 != 0 {
		v456 = v456 + v465
		v457 = v457 + v465
		v458 = v470
		goto L57
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	goto L58
L62:
	;
	v475 = v451
	goto L55
L63:
	;
	goto L53
L64:
	;
	goto L50
L65:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492+int32(28))), 0, 4)))
	if base.Ui32(l3) < base.Ui32(v496+(l2+v434<<(uint(int32(2))%32))+int32(8)) {
		v556 = int32(0)
		goto L45
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 8, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+int32(24))), 0, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+int32(36))), 0, 4)))
	v515 = (l2 + int32(19)) & int32(-8)
	v516 = v511 + v515
	if base.Ui32(v508) < base.Ui32(v516) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L67
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 4))) = l2
	v546 = v541 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 4, 4))) = v546
	if l2 != 0 {
		goto L76
	} else {
		goto L77
	}
L70:
	;
	v521 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v492, l2+int32(12))
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	v531 = v516
	v532 = v505
	v533 = v511
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532+int32(36))), 0, 4))) = v531
	v541 = v532 + v533
	goto L69
L73:
	;
	return int32(0)
L74:
	;
	if v521 == int32(0) {
		v541 = int32(0)
		goto L69
	} else {
		goto L75
	}
L75:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521+int32(36))), 0, 4)))
	v531 = v529 + v515
	v532 = v521
	v533 = v529
	goto L72
L76:
	;
	base.MemoryCopy(m, v546, l1, l2)
	goto L78
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4))) = v541
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 4, 4)))
	v556 = v550
	goto L45
}
func F__Z21trx_start_for_ddl_lowP5trx_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	v2 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1594, 1))) = uint8(v2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1438, 1))) = uint8(v2)
	F__ZL13trx_start_lowP5trx_tb(m, l0, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__Z21trx_undo_rec_get_parsPKhPhS1_PbPyS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v251 int64
	_ = v251
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v288 int64
	_ = v288
	var v289 int32
	_ = v289
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v477 int64
	_ = v477
	var v479 int32
	_ = v479
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	v13 = int32(7)
	v14 = int32(base.Ui32(v12) >> (uint(v13) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v14)
	v17 = v12 & int32(15)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v17)
	v22 = int32(base.Ui32(v12)>>(uint(int32(4))%32)) & v13
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0 + int32(3)
	v28 = v10 + int32(12)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if int32(0) <= v35 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v34 + int32(1)
		v251 = base.I64_extend_i32_u(v35) & int64(255)
	} else {
		if base.Ui32(v35) <= base.Ui32(int32(-65)) {
			v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v34 + int32(2)
			v50 = int32(8)
			v251 = base.I64_extend_i32_u(v46<<(uint(v50)%32)|int32(base.Ui32(v46)>>(uint(v50)%32))) & int64(16383)
		} else {
			if base.Ui32(v35) <= base.Ui32(int32(-33)) {
				v62 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(2))), 0, 1))))
				v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v34 + int32(3)
				v251 = v62 | base.I64_extend_i32_u(v63|v63<<(uint(int32(16))%32))&int64(2096896)
			} else {
				if base.Ui32(v35) <= base.Ui32(int32(-17)) {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v34 + int32(4)
					v81 = v76 & int32(-241)
					v87 = int32(8)
					v251 = base.I64_extend_i32_u(int32(base.Ui32((v76^base.I32_rotr(v81, int32(16)))&int32(-16711936))>>(uint(v87)%32)) ^ base.I32_rotr(v81, v87))
				} else {
					if v35 == int32(-16) {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v34 + int32(5)
						v104 = int32(8)
						v251 = base.I64_extend_i32_u(int32(base.Ui32((v95^base.I32_rotr(v95, int32(16)))&int32(-16711936))>>(uint(v104)%32)) ^ base.I32_rotr(v95, v104))
					} else {
						v111 = v34 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v111
						v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
						if int32(0) <= v113 {
							v173 = int32(1)
							v174 = v113 & int32(255)
						} else {
							if base.Ui32(v113) <= base.Ui32(int32(-65)) {
								v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 2))))
								v123 = int32(8)
								v173 = int32(2)
								v174 = (v122<<(uint(v123)%32) | int32(base.Ui32(v122)>>(uint(v123)%32))) & int32(16383)
							} else {
								if base.Ui32(v113) <= base.Ui32(int32(-33)) {
									v132 = int32(3)
									v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v132)), 0, 1))))
									v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 2))))
									v173 = v132
									v174 = v135 | (v136<<(uint(int32(16))%32)|v136)&int32(2096896)
								} else {
									if base.Ui32(v113) <= base.Ui32(int32(-17)) {
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
										v148 = v146 & int32(-241)
										v154 = int32(8)
										v173 = int32(4)
										v174 = int32(base.Ui32((v146^base.I32_rotr(v148, int32(16)))&int32(-16711936))>>(uint(v154)%32)) ^ base.I32_rotr(v148, v154)
									} else {
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 4)))
										v166 = int32(8)
										v173 = int32(5)
										v174 = int32(base.Ui32((v160^base.I32_rotr(v160, int32(16)))&int32(-16711936))>>(uint(v166)%32)) ^ base.I32_rotr(v160, v166)
									}
								}
							}
						}
						v175 = v111 + v173
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v175
						v180 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
						if int32(0) <= v180 {
							v239 = int32(1)
							v240 = v180 & int32(255)
						} else {
							if base.Ui32(v180) <= base.Ui32(int32(-65)) {
								v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 2))))
								v190 = int32(8)
								v239 = int32(2)
								v240 = (v189<<(uint(v190)%32) | int32(base.Ui32(v189)>>(uint(v190)%32))) & int32(16383)
							} else {
								if base.Ui32(v180) <= base.Ui32(int32(-33)) {
									v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+int32(2))), 0, 1))))
									v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 2))))
									v239 = int32(3)
									v240 = v202 | (v203<<(uint(int32(16))%32)|v203)&int32(2096896)
								} else {
									if base.Ui32(v180) <= base.Ui32(int32(-17)) {
										v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
										v215 = v213 & int32(-241)
										v221 = int32(8)
										v239 = int32(4)
										v240 = int32(base.Ui32((v213^base.I32_rotr(v215, int32(16)))&int32(-16711936))>>(uint(v221)%32)) ^ base.I32_rotr(v215, v221)
									} else {
										v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 1, 4)))
										v233 = int32(8)
										v239 = int32(5)
										v240 = int32(base.Ui32((v227^base.I32_rotr(v227, int32(16)))&int32(-16711936))>>(uint(v233)%32)) ^ base.I32_rotr(v227, v233)
									}
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v175 + v239
						v251 = base.I64_extend_i32_u(v174)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v240)
					}
				}
			}
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v251
	v254 = v10 + int32(12)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v261 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))))
	if int32(0) <= v261 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v260 + int32(1)
		v477 = base.I64_extend_i32_u(v261) & int64(255)
	} else {
		if base.Ui32(v261) <= base.Ui32(int32(-65)) {
			v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v260 + int32(2)
			v276 = int32(8)
			v477 = base.I64_extend_i32_u(v272<<(uint(v276)%32)|int32(base.Ui32(v272)>>(uint(v276)%32))) & int64(16383)
		} else {
			if base.Ui32(v261) <= base.Ui32(int32(-33)) {
				v288 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(2))), 0, 1))))
				v289 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v260 + int32(3)
				v477 = v288 | base.I64_extend_i32_u(v289|v289<<(uint(int32(16))%32))&int64(2096896)
			} else {
				if base.Ui32(v261) <= base.Ui32(int32(-17)) {
					v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v260 + int32(4)
					v307 = v302 & int32(-241)
					v313 = int32(8)
					v477 = base.I64_extend_i32_u(int32(base.Ui32((v302^base.I32_rotr(v307, int32(16)))&int32(-16711936))>>(uint(v313)%32)) ^ base.I32_rotr(v307, v313))
				} else {
					if v261 == int32(-16) {
						v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 1, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v260 + int32(5)
						v330 = int32(8)
						v477 = base.I64_extend_i32_u(int32(base.Ui32((v321^base.I32_rotr(v321, int32(16)))&int32(-16711936))>>(uint(v330)%32)) ^ base.I32_rotr(v321, v330))
					} else {
						v337 = v260 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v337
						v339 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
						if int32(0) <= v339 {
							v399 = int32(1)
							v400 = v339 & int32(255)
						} else {
							if base.Ui32(v339) <= base.Ui32(int32(-65)) {
								v348 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 2))))
								v349 = int32(8)
								v399 = int32(2)
								v400 = (v348<<(uint(v349)%32) | int32(base.Ui32(v348)>>(uint(v349)%32))) & int32(16383)
							} else {
								if base.Ui32(v339) <= base.Ui32(int32(-33)) {
									v358 = int32(3)
									v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+v358)), 0, 1))))
									v362 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 1, 2))))
									v399 = v358
									v400 = v361 | (v362<<(uint(int32(16))%32)|v362)&int32(2096896)
								} else {
									if base.Ui32(v339) <= base.Ui32(int32(-17)) {
										v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
										v374 = v372 & int32(-241)
										v380 = int32(8)
										v399 = int32(4)
										v400 = int32(base.Ui32((v372^base.I32_rotr(v374, int32(16)))&int32(-16711936))>>(uint(v380)%32)) ^ base.I32_rotr(v374, v380)
									} else {
										v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 2, 4)))
										v392 = int32(8)
										v399 = int32(5)
										v400 = int32(base.Ui32((v386^base.I32_rotr(v386, int32(16)))&int32(-16711936))>>(uint(v392)%32)) ^ base.I32_rotr(v386, v392)
									}
								}
							}
						}
						v401 = v337 + v399
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v401
						v406 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))))
						if int32(0) <= v406 {
							v465 = int32(1)
							v466 = v406 & int32(255)
						} else {
							if base.Ui32(v406) <= base.Ui32(int32(-65)) {
								v415 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 2))))
								v416 = int32(8)
								v465 = int32(2)
								v466 = (v415<<(uint(v416)%32) | int32(base.Ui32(v415)>>(uint(v416)%32))) & int32(16383)
							} else {
								if base.Ui32(v406) <= base.Ui32(int32(-33)) {
									v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+int32(2))), 0, 1))))
									v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 2))))
									v465 = int32(3)
									v466 = v428 | (v429<<(uint(int32(16))%32)|v429)&int32(2096896)
								} else {
									if base.Ui32(v406) <= base.Ui32(int32(-17)) {
										v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4)))
										v441 = v439 & int32(-241)
										v447 = int32(8)
										v465 = int32(4)
										v466 = int32(base.Ui32((v439^base.I32_rotr(v441, int32(16)))&int32(-16711936))>>(uint(v447)%32)) ^ base.I32_rotr(v441, v447)
									} else {
										v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 1, 4)))
										v459 = int32(8)
										v465 = int32(5)
										v466 = int32(base.Ui32((v453^base.I32_rotr(v453, int32(16)))&int32(-16711936))>>(uint(v459)%32)) ^ base.I32_rotr(v453, v459)
									}
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v401 + v465
						v477 = base.I64_extend_i32_u(v400)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v466)
					}
				}
			}
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v477
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	m.G0 = v10 + int32(16)
	return v479
}
