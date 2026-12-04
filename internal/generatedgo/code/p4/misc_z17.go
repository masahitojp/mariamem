package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z17binlog_gtid_stateP21rpl_binlog_state_baseP5mtr_tRP21fsp_binlog_page_entryRjS6_y(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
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
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v262 int64
	_ = v262
	var v274 int32
	_ = v274
	v7 = int32(0)
	v18 = m.G0
	v19 = int32(192)
	v20 = v18 - v19
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v7
	v25 = F__ZL20serialize_gtid_stateP21rpl_binlog_state_basePhm(m, l0, v20, v19)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v20 + int32(192)
	return v274
L2:
	;
	if v246 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L3:
	;
	v245 = int32(1)
	v246 = v55
	goto L2
L4:
	;
	return int32(0)
L5:
	;
	if v25 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v31 = int32(0)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v33 == v31 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v64 = v25
	v65 = v20
	v66 = v7
	goto L8
L8:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	v70 = int32(1)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+base.I32_wrap_i64(l5)&v70*int32(28))), 108, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	v80 = v78 - int32(4)
	v84 = base.I32_div_u_s(v64+v80-v70, v80)
	if base.Ui32(v75) <= base.Ui32(v76+v84) {
		v245 = v7
		v246 = v66
		goto L2
	} else {
		goto L22
	}
L9:
	;
	v54 = v50*int32(19) + int32(18)
	v55 = F___wrap_malloc(m, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L4
	} else {
		goto L16
	}
L10:
	;
	v50 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v38 = v31
	v39 = v31
	goto L13
L13:
	;
	v40 = F_my_hash_element(m, l0, v39)
	mBase = m.M
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v42 = v41 + v38
	v44 = v39 + int32(1)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v44) < base.Ui32(v45) {
		v38 = v42
		v39 = v44
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v50 = v42
	goto L9
L15:
	;
	goto L14
L16:
	;
	if v55 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v274 = int32(1)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v60 = F__ZL20serialize_gtid_stateP21rpl_binlog_state_basePhm(m, l0, v55, v54)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v60 < int32(0) {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v64 = v60
	v65 = v55
	v66 = v55
	goto L8
L22:
	;
	if v64 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v203 != v80 {
		v245 = v7
		v246 = v66
		goto L2
	} else {
		goto L61
	}
L24:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v203 = v89
	goto L23
L25:
	;
	goto L26
L26:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v90 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m, v68, v90, l1)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L4
	} else {
		goto L30
	}
L28:
	;
	v96 = v76
	v97 = v68
	goto L29
L29:
	;
	v98 = F__ZN20fsp_binlog_page_fifo11create_pageEyj(m, v97, l5, v96)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L4
	} else {
		goto L31
	}
L30:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v96 = v95
	v97 = v94
	goto L29
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
	if v98 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v274 = int32(1)
	goto L1
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v109 = v78 - int32(7)
	if base.Ui32(v109) < base.Ui32(v64) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v111 + int32(1)
	v116 = v109
	v117 = int32(2)
	goto L37
L36:
	;
	v116 = v64
	v117 = int32(66)
	goto L37
L37:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 9, 1))) = uint8(v116)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 1))) = uint8(v117)
	v121 = int32(base.Ui32(v116) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 1))) = uint8(v121)
	if v116 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	base.MemoryCopy(m, v107+int32(11), v65, v116)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v129 = v116 + int32(3)
	F__Z20fsp_log_binlog_writeP5mtr_tP21fsp_binlog_page_entryyjjj(m, l1, v126, l5, v96, v127, v129)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L4
	} else {
		goto L41
	}
L41:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v133 = v132 + v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v133
	v135 = v64 - v116
	if v135 <= int32(0) {
		v203 = v133
		goto L23
	} else {
		goto L42
	}
L42:
	;
	v146 = v135
	v147 = v116 + v65
	goto L43
L43:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v156 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v203 = v197
	goto L23
L45:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m, v158, v156, l1)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L4
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v164 = F__ZN20fsp_binlog_page_fifo11create_pageEyj(m, v162, l5, v163)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L4
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v164
	if v164 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v274 = int32(1)
	goto L1
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v109) < base.Ui32(v146) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v175 + int32(1)
	v180 = v109
	v181 = int32(130)
	goto L55
L54:
	;
	v180 = v146
	v181 = int32(194)
	goto L55
L55:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 9, 1))) = uint8(v180)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 1))) = uint8(v181)
	v185 = int32(base.Ui32(v180) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 10, 1))) = uint8(v185)
	if v180 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	base.MemoryCopy(m, v173+int32(11), v147, v180)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v193 = v180 + int32(3)
	F__Z20fsp_log_binlog_writeP5mtr_tP21fsp_binlog_page_entryyjjj(m, l1, v190, l5, v163, v191, v193)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L4
	} else {
		goto L59
	}
L59:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v197 = v196 + v193
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v197
	v200 = v146 - v180
	if int32(0) < v200 {
		v146 = v200
		v147 = v180 + v147
		goto L43
	} else {
		goto L60
	}
L60:
	;
	goto L44
L61:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v221 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m, v223, v221, l1)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L4
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v226 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v226
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v226
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v230 + int32(1)
	v245 = v7
	v246 = v66
	goto L2
L65:
	;
	goto L64
L66:
	;
	v274 = v245
	goto L1
L67:
	;
	F_dlfree(m, v246)
	mBase = m.M
	goto L66
L68:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v255 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v259 = F_malloc_usable_size(m, v246)
	mBase = m.M
	v262 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v259))
	goto L67
}
func F__Z17calculate_key_lenP5TABLEjPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	v4 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v8 = v5 + l1*int32(120)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1867, 1))))
	if v12&int32(8) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v45
L2:
	;
	v15 = int32(24)
	goto L4
L3:
	;
	v15 = int32(16)
	goto L4
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v15)), 0, 4)))
	if v17 == int32(0) {
		v45 = v4
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l2 == int32(0) {
		v45 = v4
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4)))
	v29 = v22 + int32(16)
	v31 = l2
	v32 = int32(0)
	goto L7
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v34 = v33 + v32
	if base.Ui32(v22+v17*int32(28)) <= base.Ui32(v29+int32(12)) {
		v45 = v34
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v45 = v34
	goto L1
L9:
	;
	v41 = int32(base.Ui32(v31) >> (uint(int32(1)) % 32))
	if v41 != 0 {
		v29 = v29 + int32(28)
		v31 = v41
		v32 = v34
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
}
func F__Z17fill_i_s_keywordsP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	v4 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18586304, 0, 4)))
	if v10 == v4 {
		v70 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v70
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v18 = int32(18574400)
	v19 = v4
	goto L3
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v23 = F_strlen(m, v22)
	mBase = m.M
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 424, 4)))
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v70 = int32(1)
	goto L1
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 288, 4)))
	base.MemoryCopy(m, v26, v27, v25)
	goto L7
L6:
	;
	goto L7
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	if v31 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 102, 1))))
	v36 = v32 & (v33 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v36)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v40 = v39
	goto L10
L9:
	;
	v40 = v30
	goto L10
L10:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 48, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32, int32, int32) int32)(m, v40, v22, v23, v42)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	v50 = F__Z25schema_table_store_recordP3THDP5TABLE(m, v49, v13)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v50 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v58 = v19 + int32(1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18586304, 0, 4)))
	if base.Ui32(v60) <= base.Ui32(v58) {
		v70 = int32(0)
		goto L1
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L4
L17:
	;
	v18 = v18 + int32(16)
	v19 = v58
	goto L3
}
func F__Z17flagset_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(672)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(18522012)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(2748779069440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(32)
	v23 = l1
	v26 = v4
	goto L1
L1:
	;
	goto L5
L2:
	;
	m.G0 = v9 + int32(672)
	return v41
L3:
	;
	goto L2
L4:
	;
	v23 = int64(base.Ui64(v23) >> (uint(int64(1)) % 64))
	v26 = v29
	goto L1
L5:
	;
	v29 = v26 + int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v29<<(uint(int32(2))%32))), 0, 4)))
	if v33 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L4
L7:
	;
	v82 = int32(m.ExcTag)
	v83 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
	if v86 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v41 = F_strmake_root(m, v36, v37, v38-int32(1))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v26<<(uint(int32(2))%32))), 0, 4)))
	v63 = F_strlen(m, v62)
	mBase = m.M
	v64 = F__ZN6String6appendEPKcm(m, v9+int32(8), v62, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L7
	} else {
		goto L18
	}
L11:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
	if v43 != int32(1) {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v46 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v46)
	goto L13
L13:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	F_my_free(m, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L7
	} else {
		goto L17
	}
L16:
	;
	goto L3
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	if base.I32_wrap_i64(v23&int64(1)) != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v73 = F__ZN6String6appendEPKcm(m, v9+int32(8), int32(8864457), int32(4))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L7
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v79 = F__ZN6String6appendEPKcm(m, v9+int32(8), int32(8864469), int32(5))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L7
	} else {
		goto L23
	}
L22:
	;
	goto L4
L23:
	;
	goto L6
L24:
	;
	v89 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v89)
	goto L27
L25:
	;
	goto L26
L26:
	;
	{
		m.ExcTag = uint32(v82)
		m.ExcVals[0] = uint64(v83)
		m.ExcPending = 1
	}
	goto L31
L27:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	F_my_free(m, v91)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	return int32(0)
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z17get_table_def_keyPK10TABLE_LISTPPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l0 + int32(785)
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 2))))
	return v6 - int32(1)
}
func F__Z17ha_rollback_transP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	if l1 != 0 {
		goto L10
	} else {
		goto L11
	}
L1:
	;
	m.G0 = v14 + int32(32)
	return v255
L2:
	;
	v247 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10449, 1))) = uint8(v247)
	v255 = v116
	goto L1
L3:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10449, 1))))
	if v200 != int32(1) {
		goto L58
	} else {
		goto L59
	}
L4:
	;
	v185 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = v185
	if v57 == v185 {
		goto L2
	} else {
		goto L57
	}
L5:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	if v178&int32(1) == int32(0) {
		goto L53
	} else {
		goto L54
	}
L6:
	;
	v62 = v53
	goto L24
L7:
	;
	v53 = v47
	v55 = v49
	v56 = v50
	v57 = int32(1)
	goto L6
L8:
	;
	v42 = v28 + int32(24)
	v44 = v28 + int32(20)
	if v29 != 0 {
		v53 = v30
		v55 = v44
		v56 = v42
		v57 = int32(0)
		goto L6
	} else {
		goto L21
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v34 != 0 {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v16 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v27 != 0 {
		v255 = v3
		goto L1
	} else {
		goto L16
	}
L13:
	;
	v20 = int32(0)
	F_my_error(m, int32(1422), v20, v20)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	v255 = int32(1)
	goto L1
L16:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4)))
	if v30 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v173 = v3
	v174 = base.B2i32(v29 == int32(0))
	goto L5
L18:
	;
	v47 = v34
	v49 = v33 + int32(4)
	v50 = v33 + int32(8)
	goto L7
L19:
	;
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
	v195 = v3
	goto L3
L21:
	;
	v47 = v30
	v49 = v44
	v50 = v42
	goto L7
L22:
	;
	v94 = v53
	v97 = v90
	goto L31
L23:
	;
	v76 = F__Z15binlog_rollbackP3THDb(m, l0, l1)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L14
	} else {
		goto L28
	}
L24:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v69 == int32(27471048) {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v73 = int32(0)
	v89 = v73
	v90 = v73
	goto L22
L26:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v72 != 0 {
		v62 = v72
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	if v76 == int32(0) {
		v89 = v62
		v90 = int32(0)
		goto L22
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v76
	F_my_error(m, int32(1181), int32(0), v14+int32(16))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L14
	} else {
		goto L30
	}
L30:
	;
	v89 = v62
	v90 = int32(1)
	goto L22
L31:
	;
	if v94 == v89 {
		v116 = v97
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v126 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v126
	if v69 == int32(27471048) {
		goto L39
	} else {
		goto L40
	}
L33:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3552, 4))) = v117 + int32(1)
	v121 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 1))) = uint8(v121)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 8))) = int64(0)
	if v123 != 0 {
		v94 = v123
		v97 = v116
		goto L31
	} else {
		goto L38
	}
L34:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 36, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L14
	} else {
		goto L35
	}
L35:
	;
	if v105 == int32(0) {
		v116 = v97
		goto L33
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v105
	F_my_error(m, int32(1181), int32(0), v14)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L14
	} else {
		goto L37
	}
L37:
	;
	v116 = int32(1)
	goto L33
L38:
	;
	goto L32
L39:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v133 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	if l1 != 0 {
		goto L4
	} else {
		goto L52
	}
L42:
	;
	goto L41
L43:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v137<<(uint(int32(5))%32))), 7552, 4)))
	goto L44
L44:
	;
	if v141 == int32(0) {
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 1227, 1))))
	if v144 != int32(1) {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 480, 1))))
	if v147 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(40))), 0, 4)))
	goto L50
L48:
	;
	goto L49
L49:
	;
	v163 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 1227, 1))) = uint8(v163)
	goto L42
L50:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 224, 4)))
	m.T0[v160].(func(*base.Module, int32, int32))(m, v153+int32(12), v141+int32(448))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L14
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v173 = v116
	v174 = v57
	goto L5
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
	goto L55
L54:
	;
	goto L55
L55:
	;
	if v174 != 0 {
		v195 = v173
		goto L3
	} else {
		goto L56
	}
L56:
	;
	v255 = v173
	goto L1
L57:
	;
	v195 = v116
	goto L3
L58:
	;
	v216 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10467, 1))) = uint8(v216)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 44, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 264, 4))) = v216
	F_free_root(m, v218+int32(268), int32(1))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L14
	} else {
		goto L64
	}
L59:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 40, 4)))
	if v204 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 8, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(40))), 0, 4)))
	if v211 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4))) = v208
	goto L63
L62:
	;
	goto L63
L63:
	;
	goto L58
L64:
	;
	if l1 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v230 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10449, 1))) = uint8(v230)
	goto L67
L66:
	;
	goto L67
L67:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 12, 1))))
	if v233 != int32(1) {
		v255 = v195
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v236 != 0 {
		v255 = v195
		goto L1
	} else {
		goto L69
	}
L69:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if base.Ui32(int32(11)) < base.Ui32(v237) {
		v255 = v195
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 784, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(1), int32(1196), v244)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L14
	} else {
		goto L71
	}
L71:
	;
	v255 = v195
	goto L1
}
func F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	switch v12 - int32(1) {
	case 0:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v11
		F__Z15sql_print_errorPKcz(m, int32(8601416), v9+int32(32))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v21
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1082), int32(8916791), v9+int32(16))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				m.G0 = v9 + int32(112)
				return
			}
		}
	case 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4))) = v11
		F__Z15sql_print_errorPKcz(m, int32(8850908), v9-int32(-64))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = v36
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1082), int32(8916873), v9+int32(48))
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return
			} else {
				m.G0 = v9 + int32(112)
				return
			}
		}
	case 2:
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 644, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4))) = v46
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v11
		F__Z15sql_print_errorPKcz(m, int32(8601644), v9+int32(96))
		mBase = m.M
		v54 = m.ExcPending
		if v54 != 0 {
			return
		} else {
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 644, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v57
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v55
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1082), int32(8928025), v9+int32(80))
			mBase = m.M
			v67 = m.ExcPending
			if v67 != 0 {
				return
			} else {
				m.G0 = v9 + int32(112)
				return
			}
		}
	default:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v11
		F__Z15sql_print_errorPKcz(m, int32(8850000), v9)
		mBase = m.M
		v75 = m.ExcPending
		if v75 != 0 {
			return
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706166), int32(21790))
			mBase = m.M
			v80 = m.ExcPending
			if v80 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__Z17init_mdl_requestsP10TABLE_LIST(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v2 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 20, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 28, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 556, 4)))
	if int32(6) < v10 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v13 = int32(4)
	goto L8
L7:
	;
	v13 = int32(3)
	goto L8
L8:
	;
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v2+int32(756), int32(2), v6, v7, v13, int32(1), int32(8705231), int32(9434))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return
L10:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	if v19 != 0 {
		v2 = v19
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L5
}
func F__Z17negate_expressionP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v115 int64
	_ = v115
	var v147 int64
	_ = v147
	var v149 int64
	_ = v149
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v164, v164__h uint64
	_, _ = v164, v164__h
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v203 int64
	_ = v203
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v228 int64
	_ = v228
	var v233 int64
	_ = v233
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != int32(1) {
			v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 716, 4)))
			v180 = m.T0[v179].(func(*base.Module, int32, int32) int32)(m, l1, l0)
			mBase = m.M
			v181 = m.ExcPending
			if v181 != 0 {
				return int32(0)
			} else {
				if v180 != 0 {
					v241 = v180
					return v241
				} else {
					v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v184 = F_alloc_root(m, v182, int32(136))
					mBase = m.M
					v185 = m.ExcPending
					if v185 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v191 = m.ExcPending
						if v191 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v184 == int32(0) {
							return int32(0)
						} else {
							v196 = F__ZN4ItemC2EP3THD(m, v184, l0)
							mBase = m.M
							v197 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 96, 4))) = v197
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 80, 4))) = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 112, 1))) = uint8(v197)
							v203 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 104, 8))) = v203
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 88, 4))) = l1
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 120, 8))) = v203
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(16362360)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 84, 4))) = v196 + int32(88)
							v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 68, 2))))
							v215 = v213 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 68, 2))) = uint16(v215)
							v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 4))) = int32(18522012)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(16363304)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 70, 2))) = uint16(v217)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 128, 4))) = int32(16227604)
							v228 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(16226704)
							v233 = v228 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v233)>>(uint(int64(32))%64))) != 0 {
								v238 = int32(-1)
							} else {
								v238 = base.I32_wrap_i64(v233)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v238
							v241 = v196
							return v241
						}
					}
				}
			}
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 872, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				if v20 != int32(36) {
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 716, 4)))
					v180 = m.T0[v179].(func(*base.Module, int32, int32) int32)(m, l1, l0)
					mBase = m.M
					v181 = m.ExcPending
					if v181 != 0 {
						return int32(0)
					} else {
						if v180 != 0 {
							v241 = v180
							return v241
						} else {
							v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v184 = F_alloc_root(m, v182, int32(136))
							mBase = m.M
							v185 = m.ExcPending
							if v185 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v184 == int32(0) {
									return int32(0)
								} else {
									v196 = F__ZN4ItemC2EP3THD(m, v184, l0)
									mBase = m.M
									v197 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 96, 4))) = v197
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 80, 4))) = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 112, 1))) = uint8(v197)
									v203 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 104, 8))) = v203
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 88, 4))) = l1
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 120, 8))) = v203
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(16362360)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 84, 4))) = v196 + int32(88)
									v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 68, 2))))
									v215 = v213 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 68, 2))) = uint16(v215)
									v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(16363304)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 70, 2))) = uint16(v217)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 128, 4))) = int32(16227604)
									v228 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(16226704)
									v233 = v228 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v233)>>(uint(int64(32))%64))) != 0 {
										v238 = int32(-1)
									} else {
										v238 = base.I32_wrap_i64(v233)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v238
									v241 = v196
									return v241
								}
							}
						}
					}
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
					v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v25)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2320, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 560, 4)))
						if v28 != 0 {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 232, 4)))
							v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v28)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								if v35 != 0 {
									v241 = v25
									return v241
								} else {
									switch v32 - int32(1) {
									case 0, 2:
										v241 = v25
										return v241
									default:
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v43 = F_alloc_root(m, v41, int32(440))
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v50 = m.ExcPending
											if v50 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v43 == int32(0) {
												return int32(0)
											} else {
												v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v57 = F_alloc_root(m, v55, int32(96))
												mBase = m.M
												v58 = m.ExcPending
												if v58 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v64 = m.ExcPending
													if v64 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v57 != 0 {
														v65 = F__ZN4ItemC2EP3THD(m, v57, l0)
														mBase = m.M
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 8))) = int64(957777707015)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = int32(18522012)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 8))) = int64(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 80, 4))) = int32(16267728)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(16266852)
														v76 = int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4))) = v76
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 52, 4))) = int32(8826259)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v76
													} else {
													}
													v83 = F__ZN4ItemC2EP3THD(m, v43, l0)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 96, 4))) = int32(2)
													v86 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 80, 4))) = v86
													v88 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 112, 1))) = uint8(v88)
													v90 = int64(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 104, 8))) = v90
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 92, 4))) = v57
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 88, 4))) = v25
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 120, 8))) = v90
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(16362360)
													v99 = v83 + int32(88)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 84, 4))) = v99
													v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 68, 2))))
													v103 = v101 & int32(65531)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 68, 2))) = uint16(v103)
													v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 70, 2))))
													v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 70, 2))))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 8))) = int64(957777707015)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = int32(18522012)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(16363304)
													v113 = v106 | v105
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 70, 2))) = uint16(v113)
													v115 = int64(80)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 200, 8))) = v115
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 192, 4))) = v83 + int32(210)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 184, 8))) = v90
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 168, 4))) = v86
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 164, 1))) = uint8(v88)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 148, 4))) = int32(18521900)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 144, 4))) = int32(18769668)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 140, 4))) = v83 + int32(92)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 136, 4))) = v99
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 208, 2))) = uint16(v86)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 300, 8))) = v115
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 309, 1))) = uint8(v86)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 292, 4))) = v83 + int32(310)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 196, 4))) = v86
													v147 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
													v149 = v147 * int64(21)
													if base.I32_wrap_i64(int64(base.Ui64(v149)>>(uint(int64(32))%64))) != 0 {
														v154 = int32(-1)
													} else {
														v154 = base.I32_wrap_i64(v149)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4))) = v154
													v156 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 308, 1))) = uint8(v156)
													v158 = int32(18521900)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 392, 4))) = v158
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 296, 4))) = v156
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 412, 2))) = uint16(v156)
													v164, v164__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v83, int32(396), v164, v164__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 416, 4))) = v158
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 436, 2))) = uint16(v156)
													base.Simd_p_v128_store(m, v83, int32(420), v8, v8__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 128, 4))) = int32(16760772)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(16759860)
													return v83
												}
											}
										}
									}
								}
							}
						} else {
							switch v32 - int32(1) {
							case 0, 2:
								v241 = v25
								return v241
							default:
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v43 = F_alloc_root(m, v41, int32(440))
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v43 == int32(0) {
										return int32(0)
									} else {
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v57 = F_alloc_root(m, v55, int32(96))
										mBase = m.M
										v58 = m.ExcPending
										if v58 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v57 != 0 {
												v65 = F__ZN4ItemC2EP3THD(m, v57, l0)
												mBase = m.M
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 8))) = int64(957777707015)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = int32(18522012)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 80, 4))) = int32(16267728)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(16266852)
												v76 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4))) = v76
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 52, 4))) = int32(8826259)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v76
											} else {
											}
											v83 = F__ZN4ItemC2EP3THD(m, v43, l0)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 96, 4))) = int32(2)
											v86 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 80, 4))) = v86
											v88 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 112, 1))) = uint8(v88)
											v90 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 104, 8))) = v90
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 92, 4))) = v57
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 88, 4))) = v25
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 120, 8))) = v90
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(16362360)
											v99 = v83 + int32(88)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 84, 4))) = v99
											v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 68, 2))))
											v103 = v101 & int32(65531)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 68, 2))) = uint16(v103)
											v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 70, 2))))
											v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 70, 2))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4))) = int32(18522012)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(16363304)
											v113 = v106 | v105
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 70, 2))) = uint16(v113)
											v115 = int64(80)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 200, 8))) = v115
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 192, 4))) = v83 + int32(210)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 184, 8))) = v90
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 168, 4))) = v86
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 164, 1))) = uint8(v88)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 148, 4))) = int32(18521900)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 144, 4))) = int32(18769668)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 140, 4))) = v83 + int32(92)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 136, 4))) = v99
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 208, 2))) = uint16(v86)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 300, 8))) = v115
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 309, 1))) = uint8(v86)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 292, 4))) = v83 + int32(310)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 196, 4))) = v86
											v147 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
											v149 = v147 * int64(21)
											if base.I32_wrap_i64(int64(base.Ui64(v149)>>(uint(int64(32))%64))) != 0 {
												v154 = int32(-1)
											} else {
												v154 = base.I32_wrap_i64(v149)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4))) = v154
											v156 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 308, 1))) = uint8(v156)
											v158 = int32(18521900)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 392, 4))) = v158
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 296, 4))) = v156
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 412, 2))) = uint16(v156)
											v164, v164__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v83, int32(396), v164, v164__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 416, 4))) = v158
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 436, 2))) = uint16(v156)
											base.Simd_p_v128_store(m, v83, int32(420), v8, v8__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 128, 4))) = int32(16760772)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(16759860)
											return v83
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z17parse_option_listP3THDPvPP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	v7 = int32(0)
	if l3 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
		if v10 == int32(0) {
			v52 = v7
		} else {
			v19 = l3
			v20 = v7
			for {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22<<(uint(int32(2))%32))), 16946144, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(12))), 0, 4)))
				v29 = v25 + v28
				if base.Ui32(v29) < base.Ui32(v20) {
					v31 = v20
				} else {
					v31 = v29
				}
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(60))), 0, 4)))
				if v36 != 0 {
					v19 = v19 + int32(56)
					v20 = v31
					continue
				} else {
					break
				}
				break
			}
			v52 = v31
		}
		v54 = F_alloc_root(m, l5, v52)
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v58 = F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root(m, l0, v54, v57, l3, l4, l5)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				return v58
			}
		}
	} else {
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v40 = F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root(m, l0, v37, v38, int32(0), l4, l5)
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return int32(0)
		} else {
			return v40
		}
	}
}
