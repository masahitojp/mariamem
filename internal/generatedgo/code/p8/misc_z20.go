package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z20ddl_log_create_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	v8 = m.G0
	v10 = v8 - int32(128)
	m.G0 = v10
	base.MemoryFill(m, v10+int32(16), int32(0), int32(112))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 120, 4))) = int32(12)
	if l1 != 0 {
		if l1 == int32(1) {
			v27 = int32(8722012)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22<<(uint(int32(2))%32))), 27458080, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v27 = v26
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v27
		v29 = F_strlen(m, v27)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v29
	} else {
	}
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v32
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v34
	if l5 != 0 {
		v38 = int32(4)
	} else {
		v38 = int32(0)
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 2))) = uint16(v38)
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v40
	v44 = F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m, l0, v10+int32(8))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		return int32(0)
	} else {
		m.G0 = v10 + int32(128)
		return v44
	}
}
func F__Z20fill_schema_charsetsP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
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
	var v147 int32
	_ = v147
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
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int64
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v188 int32
	_ = v188
	v4 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2384, 4)))
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v18 = v17
	goto L3
L2:
	;
	v18 = v4
	goto L3
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v26 = v4
	goto L5
L4:
	;
	return v188
L5:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 18917120, 4)))
	if v37 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v188 = int32(0)
	goto L4
L7:
	;
	if base.Ui32(v26) < base.Ui32(int32(16380)) {
		v26 = v26 + int32(4)
		goto L5
	} else {
		goto L42
	}
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	if v40&int32(2592) != int32(544) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v18 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 424, 4)))
	if v53 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v47 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v51 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, v22, v50, v18)
	mBase = m.M
	if v51 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4)))
	base.MemoryCopy(m, v54, v55, v53)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 116, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 48, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32, int32, int32, int32) int32)(m, v58, v59, v60, v22)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2640, 4)))
	if int32(0) < v67 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 116, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 24, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 28, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 48, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32, int32, int32, int32) int32)(m, v141, v142, v143, v22)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L17
	} else {
		goto L34
	}
L20:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v121 | int32(16)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v139 = v125
	goto L19
L21:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v75 = int32(0)
	v76 = v67 - int32(1)
	goto L24
L22:
	;
	goto L23
L23:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v117 | int32(16)
	v139 = v37
	goto L19
L24:
	;
	v89 = int32(base.Ui32(v75+v76) >> (uint(int32(1)) % 32))
	v92 = l0 + int32(2576) + v89<<(uint(int32(3))%32)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	if v94 == v70 {
		goto L20
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	v98 = base.B2i32(base.Ui32(v94) < base.Ui32(v70))
	if base.Ui32(v94) < base.Ui32(v70) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v99 = v89 + int32(1)
	goto L29
L28:
	;
	v99 = v75
	goto L29
L29:
	;
	if base.Ui32(v94) < base.Ui32(v70) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v102 = v76
	goto L32
L31:
	;
	v102 = v89 - int32(1)
	goto L32
L32:
	;
	if v99 <= v102 {
		v75 = v99
		v76 = v102
		goto L24
	} else {
		goto L33
	}
L33:
	;
	goto L25
L34:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 116, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4)))
	if v150 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v152 = v150
	goto L37
L36:
	;
	v152 = int32(8951523)
	goto L37
L37:
	;
	v153 = F_strlen(m, v152)
	mBase = m.M
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 48, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32, int32, int32, int32) int32)(m, v149, v152, v153, v22)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L17
	} else {
		goto L38
	}
L38:
	;
	v158 = int32(1)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 116, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
	v161 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 88, 4))))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 72, 4)))
	v165 = m.T0[v164].(func(*base.Module, int32, int64, int32) int32)(m, v160, v161, v158)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L17
	} else {
		goto L39
	}
L39:
	;
	v167 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v23)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L17
	} else {
		goto L40
	}
L40:
	;
	if v167 != 0 {
		v188 = v158
		goto L4
	} else {
		goto L41
	}
L41:
	;
	goto L7
L42:
	;
	goto L6
}
func F__Z20fsp_flags_try_adjustP11fil_space_tj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	v10 = m.G0
	v12 = v10 - int32(880)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if (v14|l1)&int32(16) != 0 {
		m.G0 = v12 + int32(880)
		return
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		if v18 == int32(0) {
			m.G0 = v12 + int32(880)
			return
		} else {
			v22 = v12 + int32(160)
			v23 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 688, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 160, 4))) = v23
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 8))) = int64(68719476736)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v23
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 704, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v12 + int32(192)
			v38 = v12 + int32(324)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 176, 4))) = v38
			v41 = v12 + int32(332)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 4))) = v41
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 164, 4))) = v41
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 4))) = v38
			v45 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 688, 4))) = v45
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 160, 4))) = v45
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 2))) = uint16(v45)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v45
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 696, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v45
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 712, 4))) = v45
			v62 = v12 + int32(324)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 176, 4))) = v62
			v65 = v12 + int32(332)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 164, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 4))) = v62
			v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 6, 1))))
			v71 = v69 & int32(192)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 6, 1))) = uint8(v71)
			v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
			if v76&int32(16) != 0 {
			} else {
			}
			v91 = int32(0)
			v94 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v73<<(uint(int64(32))%64), int32(2), v91, int32(10), v22, v91)
			mBase = m.M
			v95 = m.ExcPending
			if v95 != 0 {
				v186 = int32(m.ExcTag)
				v187 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				F__ZN5mtr_tD2Ev(m, v22)
				mBase = m.M
				v191 = m.ExcPending
				if v191 != 0 {
				} else {
					{
						m.ExcTag = uint32(v186)
						m.ExcVals[0] = uint64(v187)
						m.ExcPending = 1
					}
				}
				return
			} else {
				if v94 == int32(0) {
					F__ZN5mtr_t6commitEv(m, v22)
					mBase = m.M
					v181 = m.ExcPending
					if v181 != 0 {
						v186 = int32(m.ExcTag)
						v187 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						F__ZN5mtr_tD2Ev(m, v22)
						mBase = m.M
						v191 = m.ExcPending
						if v191 != 0 {
						} else {
							{
								m.ExcTag = uint32(v186)
								m.ExcVals[0] = uint64(v187)
								m.ExcPending = 1
							}
						}
						return
					} else {
						F__ZN5mtr_tD2Ev(m, v22)
						mBase = m.M
						v194 = m.ExcPending
						if v194 != 0 {
							return
						} else {
							m.G0 = v12 + int32(880)
							return
						}
					}
				} else {
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 168, 4)))
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(54))), 0, 4)))
					v102 = int32(16)
					v107 = int32(8)
					v111 = int32(base.Ui32((v101^base.I32_rotr(v101, v102))&int32(-16711936))>>(uint(v107)%32)) ^ base.I32_rotr(v101, v107)
					if v111&v102 != 0 {
						F__ZN5mtr_t6commitEv(m, v22)
						mBase = m.M
						v181 = m.ExcPending
						if v181 != 0 {
							v186 = int32(m.ExcTag)
							v187 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZN5mtr_tD2Ev(m, v22)
							mBase = m.M
							v191 = m.ExcPending
							if v191 != 0 {
							} else {
								{
									m.ExcTag = uint32(v186)
									m.ExcVals[0] = uint64(v187)
									m.ExcPending = 1
								}
							}
							return
						} else {
							F__ZN5mtr_tD2Ev(m, v22)
							mBase = m.M
							v194 = m.ExcPending
							if v194 != 0 {
								return
							} else {
								m.G0 = v12 + int32(880)
								return
							}
						}
					} else {
						if (l1^v111)&int32(-1025) == int32(0) {
							F__ZN5mtr_t6commitEv(m, v22)
							mBase = m.M
							v181 = m.ExcPending
							if v181 != 0 {
								v186 = int32(m.ExcTag)
								v187 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZN5mtr_tD2Ev(m, v22)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
								} else {
									{
										m.ExcTag = uint32(v186)
										m.ExcVals[0] = uint64(v187)
										m.ExcPending = 1
									}
								}
								return
							} else {
								F__ZN5mtr_tD2Ev(m, v22)
								mBase = m.M
								v194 = m.ExcPending
								if v194 != 0 {
									return
								} else {
									m.G0 = v12 + int32(880)
									return
								}
							}
						} else {
							v120 = v12 + int32(20)
							base.MemoryFill(m, v120, int32(0), int32(140))
							v126 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v120)
							mBase = m.M
							v127 = m.ExcPending
							if v127 != 0 {
								v186 = int32(m.ExcTag)
								v187 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZN5mtr_tD2Ev(m, v22)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
								} else {
									{
										m.ExcTag = uint32(v186)
										m.ExcVals[0] = uint64(v187)
										m.ExcPending = 1
									}
								}
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(8910541)
								v132 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v126, v12+int32(8))
								mBase = m.M
								v133 = m.ExcPending
								if v133 != 0 {
									v161 = int32(m.ExcTag)
									v162 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v165 = F__ZN2ib4warnD2Ev(m, v126)
									mBase = m.M
									v166 = m.ExcPending
									if v166 != 0 {
									} else {
										{
											m.ExcTag = uint32(v161)
											m.ExcVals[0] = uint64(v162)
											m.ExcPending = 1
										}
									}
									v186 = int32(m.ExcTag)
									v187 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZN5mtr_tD2Ev(m, v22)
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
									} else {
										{
											m.ExcTag = uint32(v186)
											m.ExcVals[0] = uint64(v187)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
									v137 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v132, v134+int32(4))
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										v161 = int32(m.ExcTag)
										v162 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v165 = F__ZN2ib4warnD2Ev(m, v126)
										mBase = m.M
										v166 = m.ExcPending
										if v166 != 0 {
										} else {
											{
												m.ExcTag = uint32(v161)
												m.ExcVals[0] = uint64(v162)
												m.ExcPending = 1
											}
										}
										v186 = int32(m.ExcTag)
										v187 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZN5mtr_tD2Ev(m, v22)
										mBase = m.M
										v191 = m.ExcPending
										if v191 != 0 {
										} else {
											{
												m.ExcTag = uint32(v186)
												m.ExcVals[0] = uint64(v187)
												m.ExcPending = 1
											}
										}
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(8920393)
										v143 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v137, v12+int32(8))
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											v161 = int32(m.ExcTag)
											v162 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v165 = F__ZN2ib4warnD2Ev(m, v126)
											mBase = m.M
											v166 = m.ExcPending
											if v166 != 0 {
											} else {
												{
													m.ExcTag = uint32(v161)
													m.ExcVals[0] = uint64(v162)
													m.ExcPending = 1
												}
											}
											v186 = int32(m.ExcTag)
											v187 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											F__ZN5mtr_tD2Ev(m, v22)
											mBase = m.M
											v191 = m.ExcPending
											if v191 != 0 {
											} else {
												{
													m.ExcTag = uint32(v186)
													m.ExcVals[0] = uint64(v187)
													m.ExcPending = 1
												}
											}
											return
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = base.I64_extend_i32_u(v111)
											v149 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v143, v12+int32(8))
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												v161 = int32(m.ExcTag)
												v162 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												v165 = F__ZN2ib4warnD2Ev(m, v126)
												mBase = m.M
												v166 = m.ExcPending
												if v166 != 0 {
												} else {
													{
														m.ExcTag = uint32(v161)
														m.ExcVals[0] = uint64(v162)
														m.ExcPending = 1
													}
												}
												v186 = int32(m.ExcTag)
												v187 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												F__ZN5mtr_tD2Ev(m, v22)
												mBase = m.M
												v191 = m.ExcPending
												if v191 != 0 {
												} else {
													{
														m.ExcTag = uint32(v186)
														m.ExcVals[0] = uint64(v187)
														m.ExcPending = 1
													}
												}
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8919348)
												v153 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v149, v12)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													v161 = int32(m.ExcTag)
													v162 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v12
													v165 = F__ZN2ib4warnD2Ev(m, v126)
													mBase = m.M
													v166 = m.ExcPending
													if v166 != 0 {
													} else {
														{
															m.ExcTag = uint32(v161)
															m.ExcVals[0] = uint64(v162)
															m.ExcPending = 1
														}
													}
													v186 = int32(m.ExcTag)
													v187 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v12
													F__ZN5mtr_tD2Ev(m, v22)
													mBase = m.M
													v191 = m.ExcPending
													if v191 != 0 {
													} else {
														{
															m.ExcTag = uint32(v186)
															m.ExcVals[0] = uint64(v187)
															m.ExcPending = 1
														}
													}
													return
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = base.I64_extend_i32_u(l1)
													v157 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v153, v12)
													mBase = m.M
													v158 = m.ExcPending
													if v158 != 0 {
														v161 = int32(m.ExcTag)
														v162 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v12
														v165 = F__ZN2ib4warnD2Ev(m, v126)
														mBase = m.M
														v166 = m.ExcPending
														if v166 != 0 {
														} else {
															{
																m.ExcTag = uint32(v161)
																m.ExcVals[0] = uint64(v162)
																m.ExcPending = 1
															}
														}
														v186 = int32(m.ExcTag)
														v187 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v12
														F__ZN5mtr_tD2Ev(m, v22)
														mBase = m.M
														v191 = m.ExcPending
														if v191 != 0 {
														} else {
															{
																m.ExcTag = uint32(v186)
																m.ExcVals[0] = uint64(v187)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v168 = F__ZN2ib4warnD2Ev(m, v126)
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															v186 = int32(m.ExcTag)
															v187 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v12
															F__ZN5mtr_tD2Ev(m, v22)
															mBase = m.M
															v191 = m.ExcPending
															if v191 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v186)
																	m.ExcVals[0] = uint64(v187)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
															if v170 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = l0
															} else {
															}
															v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 168, 4)))
															F__ZN5mtr_t5writeILj4ELNS_10write_typeE2EjEEbRK11buf_block_tPvT1_(m, v22, v94, v172+int32(54), l1)
															mBase = m.M
															v176 = m.ExcPending
															if v176 != 0 {
																v186 = int32(m.ExcTag)
																v187 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v12
																F__ZN5mtr_tD2Ev(m, v22)
																mBase = m.M
																v191 = m.ExcPending
																if v191 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v186)
																		m.ExcVals[0] = uint64(v187)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																F__ZN5mtr_t6commitEv(m, v22)
																mBase = m.M
																v181 = m.ExcPending
																if v181 != 0 {
																	v186 = int32(m.ExcTag)
																	v187 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v12
																	F__ZN5mtr_tD2Ev(m, v22)
																	mBase = m.M
																	v191 = m.ExcPending
																	if v191 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v186)
																			m.ExcVals[0] = uint64(v187)
																			m.ExcPending = 1
																		}
																	}
																	return
																} else {
																	F__ZN5mtr_tD2Ev(m, v22)
																	mBase = m.M
																	v194 = m.ExcPending
																	if v194 != 0 {
																		return
																	} else {
																		m.G0 = v12 + int32(880)
																		return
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
						}
					}
				}
			}
		}
	}
}
func F__Z20fts_ast_string_to_ulPK16fts_ast_string_ti(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = F_strtoul(m, v2, int32(0), int32(10))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int64
	_ = v45
	v8 = int32(0)
	base.MemoryFill(m, l1, v8, int32(848))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412704, 0, 4)))
	if l6 != 0 {
		v19 = int32(65536)
	} else {
		v19 = v8
	}
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v12, l1+int32(68), int32(8192), v8, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4))) = int32(3)
		v24 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4))) = l2
		v27 = F_strlen(m, l2)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4))) = l4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 348, 4))) = v27
		v32 = F_strlen(m, l4)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4))) = l5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 360, 4))) = l5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 356, 4))) = v32
		v36 = F_strlen(m, l5)
		mBase = m.M
		v37 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 732, 1))) = uint8(v37)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 723, 1))) = uint8(v24)
		v41 = int32(11)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 712, 1))) = uint8(v41)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 364, 4))) = v36
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 372, 4))) = v36
		v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 736, 8))) = v45
		return
	}
}
func F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = m.G1
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
	v18 = l3 + int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = v19 - l0
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	switch v22 + int32(8) {
	case 0:
		v55 = v16 + int32(5244)
		v56 = F___pthread_mutex_lock(m, v55)
		mBase = m.M
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10408, 4)))
		if v58 != 0 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
			v75 = v59
		} else {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10404, 4)))
			switch v61 - int32(4) {
			case 0, 1:
				v75 = int32(1317)
			default:
				v73 = int32(0)
				v75 = v73
			case 4, 5:
				v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10446, 1))))
				if v67 != 0 {
					v68 = int32(4192)
				} else {
					v68 = int32(1969)
				}
				v75 = v68
			case 6:
				v75 = int32(4052)
			case 8, 9, 10, 11:
				v73 = int32(1927)
				v75 = v73
			case 12, 13:
				v75 = int32(1053)
			case 14, 15:
				v75 = int32(1159)
			}
		}
		if v75 != 0 {
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10408, 4)))
			if v76 != 0 {
				v94 = v76 + int32(4)
			} else {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
				v80 = int32(1000)
				v83 = base.I32_div_s(v75-v80, v80)
				v84 = int32(2)
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v83<<(uint(v84)%32))), 0, 4)))
				v89 = base.I32_rem_s(v75, v80)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v89<<(uint(v84)%32))), 0, 4)))
				v94 = v93
			}
			F_my_message(m, v75, v94, int32(0))
			mBase = m.M
			v97 = m.ExcPending
			if v97 != 0 {
				return
			} else {
				v99 = F___pthread_mutex_unlock(m, v55)
				mBase = m.M
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v99 = F___pthread_mutex_unlock(m, v55)
			mBase = m.M
			m.G0 = v11 - int32(-64)
			return
		}
	case 1:
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(32)
			F_my_error(m, int32(4040), int32(0), v9+int32(-32))
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 160, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = int32(32)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, int32(4040), v43, v9+int32(-16))
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	case 2:
		v101 = int32(4039)
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
			F_my_error(m, v101, int32(0), v11)
			mBase = m.M
			v109 = m.ExcPending
			if v109 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
			v113 = base.I32_rem_u_s(v101, int32(1000))
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v113<<(uint(int32(2))%32))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v18
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, v101, v117, v9+int32(-48))
			mBase = m.M
			v124 = m.ExcPending
			if v124 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	case 3, 4:
		v101 = int32(4038)
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
			F_my_error(m, v101, int32(0), v11)
			mBase = m.M
			v109 = m.ExcPending
			if v109 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
			v113 = base.I32_rem_u_s(v101, int32(1000))
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v113<<(uint(int32(2))%32))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v18
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, v101, v117, v9+int32(-48))
			mBase = m.M
			v124 = m.ExcPending
			if v124 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	case 5:
		v101 = int32(4037)
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
			F_my_error(m, v101, int32(0), v11)
			mBase = m.M
			v109 = m.ExcPending
			if v109 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
			v113 = base.I32_rem_u_s(v101, int32(1000))
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v113<<(uint(int32(2))%32))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v18
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, v101, v117, v9+int32(-48))
			mBase = m.M
			v124 = m.ExcPending
			if v124 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	case 6:
		v101 = int32(4036)
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
			F_my_error(m, v101, int32(0), v11)
			mBase = m.M
			v109 = m.ExcPending
			if v109 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
			v113 = base.I32_rem_u_s(v101, int32(1000))
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v113<<(uint(int32(2))%32))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v18
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, v101, v117, v9+int32(-48))
			mBase = m.M
			v124 = m.ExcPending
			if v124 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	case 7:
		v101 = int32(4035)
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
			F_my_error(m, v101, int32(0), v11)
			mBase = m.M
			v109 = m.ExcPending
			if v109 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
			v113 = base.I32_rem_u_s(v101, int32(1000))
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v113<<(uint(int32(2))%32))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v18
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, v101, v117, v9+int32(-48))
			mBase = m.M
			v124 = m.ExcPending
			if v124 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	default:
		m.G0 = v11 - int32(-64)
		return
	}
}
func F__Z20trx_sys_create_rsegsv(m *base.Module) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v105 int32
	_ = v105
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v118 int32
	_ = v118
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v125, v125__h uint64
	_, _ = v125, v125__h
	var v128, v128__h uint64
	_, _ = v128, v128__h
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v150 int32
	_ = v150
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v213 int32
	_ = v213
	var v227 int32
	_ = v227
	var v228 int64
	_ = v228
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v438 int32
	_ = v438
	var v452 int32
	_ = v452
	var v453 int64
	_ = v453
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int64
	_ = v478
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v506 int32
	_ = v506
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v552 int64
	_ = v552
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	v14 = m.G0
	v16 = v14 - int32(736)
	m.G0 = v16
	v18 = int32(1)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v20 == v18 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(736)
	return v569
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742780, 0, 4))) = int32(0)
	v569 = v18
	goto L1
L3:
	;
	goto L4
L4:
	;
	goto L5
L5:
	;
	goto L8
L6:
	;
	F__ZN5mtr_tD2Ev(m, v27)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L27
	} else {
		goto L29
	}
L7:
	;
	v227 = int32(m.ExcTag)
	v228 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN5mtr_tD2Ev(m, v27)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L27
	} else {
		goto L28
	}
L8:
	;
	v27 = v16 + int32(8)
	v28 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 160, 4))) = v28
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v28
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v16 + int32(40)
	v43 = v16 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 176, 4))) = v43
	v46 = v16 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 168, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 164, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 172, 4))) = v43
	goto L11
L9:
	;
	v50 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 160, 4))) = v50
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 2))) = uint16(v50)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v50
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 712, 4))) = v50
	v67 = v16 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 176, 4))) = v67
	v70 = v16 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 168, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 164, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 172, 4))) = v67
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 6, 1))))
	v76 = v74 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 6, 1))) = uint8(v76)
	goto L12
L11:
	;
	goto L9
L12:
	;
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742780, 0, 4))) = v78
	v87 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, int64(5), int32(1), v78, int32(10), v27, v78)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	if v87 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 168, 4)))
	v91 = v89 + int32(60)
	v92 = int32(27742780)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742780, 0, 4)))
	if base.B2i32(base.Ui32(v91) < base.Ui32(int32(27742784)))&base.B2i32(base.Ui32(v92) < base.Ui32(v89+int32(1080))) != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	F__ZN5mtr_t6commitEv(m, v27)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L7
	} else {
		goto L26
	}
L17:
	;
	v150 = v93
	v162 = int32(0)
	goto L19
L18:
	;
	v105 = v78
	v111, v111__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v93)
	goto L20
L19:
	;
	v165 = v162 << (uint(int32(3)) % 32)
	v166 = v150
	goto L23
L20:
	;
	v118 = v105 + v91
	v120, v120__h = base.Simd_p_v128_load(m, v118, int32(0))
	__sv1, __sv1__h = base.Simd_p_i8x16_shuffle(v120, v120__h, v111, v111__h, 0xb0a090803020100, 0x302010003020100)
	v125, v125__h = base.Simd_p_v128_load32_lane(m, v118, int32(16), int32(2), __sv1, __sv1__h)
	v128, v128__h = base.Simd_p_v128_load32_lane(m, v118, int32(24), int32(3), v125, v125__h)
	__sv2, __sv2__h = base.Simd_p_i32x4_ne(v128, v128__h, 0xffffffffffffffff, 0xffffffffffffffff)
	v131, v131__h = base.Simd_p_i32x4_sub(v111, v111__h, __sv2, __sv2__h)
	v133 = v105 + int32(32)
	if v133 != int32(992) {
		v105 = v133
		v111, v111__h = v131, v131__h
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v136 = int32(0)
	v142, v142__h = base.Simd_p_fx476(m, v131, v131__h)
	base.Simd_p_v128_store32_lane(m, v136, int32(27742780), v136, v142, v142__h)
	v150 = base.Simd_p_i32x4_extract_lane(v142, v142__h, v136)
	v162 = int32(124)
	goto L19
L22:
	;
	goto L21
L23:
	;
	v178 = int32(27742780)
	v179 = v165 + v89
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(60))), 0, 4)))
	v183 = int32(-1)
	v185 = v166 + base.B2i32(v182 != v183)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742780, 0, 4))) = v185
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(68))), 0, 4)))
	v193 = v185 + base.B2i32(v190 != v183)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742780, 0, 4))) = v193
	v196 = v165 + int32(16)
	if v196 != int32(1024) {
		v165 = v196
		v166 = v193
		goto L23
	} else {
		goto L25
	}
L24:
	;
	goto L16
L25:
	;
	goto L24
L26:
	;
	goto L6
L27:
	;
	return int32(0)
L28:
	;
	{
		m.ExcTag = uint32(v227)
		m.ExcVals[0] = uint64(v228)
		m.ExcPending = 1
	}
	goto L27
L29:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742780, 0, 4)))
	if v239 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	F__ZN2ib5errorD2Ev(m, v469)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L27
	} else {
		goto L110
	}
L31:
	;
	F__ZN2ib4infoD2Ev(m, v521)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L27
	} else {
		goto L109
	}
L32:
	;
	if base.Ui32(v239) <= base.Ui32(int32(127)) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822420), int32(8702512), int32(311))
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L27
	} else {
		goto L108
	}
L35:
	;
	v252 = int32(0)
	goto L38
L36:
	;
	v506 = v239
	goto L37
L37:
	;
	goto L92
L38:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619032, 0, 4)))
	if v257 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v506 = v500
	goto L37
L40:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	v260 = base.I32_rem_u_s(v252, v257)
	v262 = v259 + v260
	goto L42
L41:
	;
	v262 = int32(0)
	goto L42
L42:
	;
	goto L43
L43:
	;
	goto L46
L44:
	;
	F__ZN5mtr_tD2Ev(m, v264)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L27
	} else {
		goto L78
	}
L45:
	;
	v452 = int32(m.ExcTag)
	v453 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN5mtr_tD2Ev(m, v264)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L27
	} else {
		goto L77
	}
L46:
	;
	v264 = v16 + int32(8)
	v265 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 688, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 160, 4))) = v265
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 12, 4))) = v265
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 20, 4))) = v16 + int32(40)
	v280 = v16 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 176, 4))) = v280
	v283 = v16 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 168, 4))) = v283
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 164, 4))) = v283
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 172, 4))) = v280
	goto L49
L47:
	;
	v287 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 688, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 160, 4))) = v287
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 4, 2))) = uint16(v287)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4))) = v287
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 712, 4))) = v287
	v304 = v16 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 176, 4))) = v304
	v307 = v16 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 168, 4))) = v307
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 164, 4))) = v307
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 172, 4))) = v304
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 6, 1))))
	v313 = v311 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 6, 1))) = uint8(v313)
	goto L50
L49:
	;
	goto L47
L50:
	;
	v315 = F__ZN5mtr_t12x_lock_spaceEj(m, v264, v262)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L45
	} else {
		goto L51
	}
L51:
	;
	v317 = int32(1)
	if v315 == int32(0) {
		v424 = v317
		goto L52
	} else {
		goto L53
	}
L52:
	;
	F__ZN5mtr_t6commitEv(m, v264)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L45
	} else {
		goto L76
	}
L53:
	;
	v322 = int32(0)
	v325 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, int64(5), int32(2), v322, int32(10), v264, v322)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L45
	} else {
		goto L54
	}
L54:
	;
	if v325 == int32(0) {
		v424 = v317
		goto L52
	} else {
		goto L55
	}
L55:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 168, 4)))
	v334 = int32(-1024)
	v337 = int32(3)
	v338 = int32(0)
	goto L61
L56:
	;
	v396 = F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t(m, v315, int64(0), v264, v16+int32(732))
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L45
	} else {
		goto L68
	}
L57:
	;
	v390 = v337
	v392 = v334 + int32(1048)
	goto L56
L58:
	;
	v390 = v337 - int32(1)
	v392 = v353 | int32(16)
	goto L56
L59:
	;
	v390 = v337 - int32(2)
	v392 = v353 | int32(8)
	goto L56
L60:
	;
	v376 = int32(3)
	v390 = v337 - v376
	v392 = v338 << (uint(v376) % 32)
	goto L56
L61:
	;
	v346 = v334 + v329
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(1084))), 0, 4)))
	if v349 == int32(-1) {
		goto L60
	} else {
		goto L63
	}
L62:
	;
	v424 = int32(1)
	goto L52
L63:
	;
	v353 = v338 << (uint(int32(3)) % 32)
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(1092))), 0, 4)))
	if v356 == int32(-1) {
		goto L59
	} else {
		goto L64
	}
L64:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(1100))), 0, 4)))
	if v361 == int32(-1) {
		goto L58
	} else {
		goto L65
	}
L65:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(1108))), 0, 4)))
	if v366 == int32(-1) {
		goto L57
	} else {
		goto L66
	}
L66:
	;
	v369 = int32(4)
	v374 = v334 + int32(32)
	if v374 != 0 {
		v334 = v374
		v337 = v337 + v369
		v338 = v338 + v369
		goto L61
	} else {
		goto L67
	}
L67:
	;
	goto L62
L68:
	;
	if v396 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v424 = int32(1)
	goto L52
L70:
	;
	goto L71
L71:
	;
	v404 = v390<<(uint(int32(7))%32) + int32(18654400)
	F__ZN10trx_rseg_t7destroyEv(m, v404)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L45
	} else {
		goto L72
	}
L72:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	F__ZN10trx_rseg_t4initEP11fil_space_tj(m, v404, v315, v407)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L45
	} else {
		goto L73
	}
L73:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 168, 4)))
	v414 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v264, v325, v410+v392+int32(56), v262)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L45
	} else {
		goto L74
	}
L74:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 168, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 36, 4)))
	v421 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v264, v325, v416+v392+int32(60), v420)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L45
	} else {
		goto L75
	}
L75:
	;
	v424 = int32(0)
	goto L52
L76:
	;
	goto L44
L77:
	;
	{
		m.ExcTag = uint32(v452)
		m.ExcVals[0] = uint64(v453)
		m.ExcPending = 1
	}
	goto L27
L78:
	;
	if v424 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v461 = int32(0)
	v463 = v16 + int32(8)
	base.MemoryFill(m, v463, v461, int32(140))
	v469 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v463)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L27
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619040, 0, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(v485+v487-int32(1)) < base.Ui32(v262) {
		goto L88
	} else {
		goto L89
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 732, 4))) = int32(8480989)
	goto L83
L83:
	;
	v475 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v469, v16+int32(732))
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v477 = int32(m.ExcTag)
	v478 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN2ib5errorD2Ev(m, v469)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L27
	} else {
		goto L87
	}
L86:
	;
	goto L30
L87:
	;
	{
		m.ExcTag = uint32(v477)
		m.ExcVals[0] = uint64(v478)
		m.ExcPending = 1
	}
	goto L27
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619040, 0, 4))) = v485 + int32(1)
	goto L90
L89:
	;
	goto L90
L90:
	;
	v496 = int32(27742780)
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742780, 0, 4)))
	v499 = int32(1)
	v500 = v498 + v499
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742780, 0, 4))) = v500
	if base.Ui32(v500) < base.Ui32(int32(128)) {
		v252 = v252 + v499
		goto L38
	} else {
		goto L91
	}
L91:
	;
	goto L39
L92:
	;
	goto L95
L94:
	;
	v551 = int32(m.ExcTag)
	v552 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN2ib4infoD2Ev(m, v549)
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L27
	} else {
		goto L107
	}
L95:
	;
	v521 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v16+int32(8))
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v524 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v521, int32(27742780))
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		v549 = v521
		goto L94
	} else {
		goto L99
	}
L97:
	;
	v549 = v506
	goto L94
L98:
	;
	goto L96
L99:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619040, 0, 4)))
	if v527 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 732, 4))) = int32(8920183)
	v532 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v521, v16+int32(732))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		v549 = v521
		goto L94
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 732, 4))) = int32(8844640)
	v547 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v521, v16+int32(732))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		v549 = v521
		goto L94
	} else {
		goto L106
	}
L103:
	;
	v535 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v532, int32(27619040))
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		v549 = v521
		goto L94
	} else {
		goto L104
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 732, 4))) = int32(8844671)
	v541 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v535, v16+int32(732))
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		v549 = v521
		goto L94
	} else {
		goto L105
	}
L105:
	;
	goto L31
L106:
	;
	goto L31
L107:
	;
	{
		m.ExcTag = uint32(v551)
		m.ExcVals[0] = uint64(v552)
		m.ExcPending = 1
	}
	goto L27
L108:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L109:
	;
	v569 = int32(1)
	goto L1
L110:
	;
	v569 = v461
	goto L1
}
func F__Z20unique_write_to_ptrsPvjS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 544, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 780, 4)))
		base.MemoryCopy(m, v5, l0, v4)
	} else {
	}
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 780, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 780, 4))) = v7 + v8
	return int32(0)
}
