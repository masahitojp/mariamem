package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z28check_fk_parent_table_accessP3THDP14HA_CREATE_INFOP10Alter_infoRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v55 int32
	_ = v55
	var v71 int32
	_ = v71
	var v75 int64
	_ = v75
	var v92 int64
	_ = v92
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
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
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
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
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v206 int64
	_ = v206
	var v208 int64
	_ = v208
	var v219 int32
	_ = v219
	var v222 int64
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v288 int32
	_ = v288
	v16 = m.G0
	v18 = v16 - int32(1376)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v18 + int32(1376)
	return v288
L2:
	;
	v288 = int32(1)
	goto L1
L3:
	;
	v29 = v18 + int32(576)
	v33 = v18 + int32(92)
	v35 = v21
	v40 = v20
	goto L6
L4:
	;
	goto L5
L5:
	;
	v288 = int32(0)
	goto L1
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	if v49 != int32(6) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4)))
	if v252 != 0 {
		v35 = v252
		v40 = v251
		goto L6
	} else {
		goto L60
	}
L9:
	;
	v52 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 8))) = v52
	v54, v54__h = 0x0, 0x0
	v55 = int32(0)
	base.Simd_p_v128_store(m, v29, v55, v54, v54__h)
	base.Simd_p_v128_store(m, v33, v55, v54, v54__h)
	base.Simd_p_v128_store(m, v33, int32(16), v54, v54__h)
	base.Simd_p_v128_store(m, v18+int32(452), v55, v54, v54__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 760, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 772, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 756, 4))) = v18 + int32(752)
	v71 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 752, 4))) = v71
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1340, 8))) = v52
	v75 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1332, 8))) = v75
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1324, 8))) = v75
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1292, 8))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1284, 8))) = v75
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1276, 8))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 844, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 828, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 768, 4))) = v18 + int32(764)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 764, 4))) = v71
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 100, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 8))) = v92
	v97 = F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m, v18+int32(56), v55)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v97 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v101
	F_my_error(m, int32(1103), int32(0), v18)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v109 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v288 = int32(1)
	goto L1
L16:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 100, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 4)))
	F_lex_string_casedn_root(m, v18+int32(48), v112, v113, v114)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4)))
	if v124 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4))) = v119
	if v119 == int32(0) {
		goto L2
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	base.MemoryFill(m, v18+int32(72), int32(0), int32(1304))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 628, 4))) = int32(-1)
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 8))) = v206
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 8))) = v208
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 100, 8))) = v208
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v18+int32(828), int32(2), base.I32_wrap_i64(v206), base.I32_wrap_i64(v208), int32(3), int32(1), int32(8595233), int32(2687))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L10
	} else {
		goto L57
	}
L22:
	;
	v127 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, v35+int32(92))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L10
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v148 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L25:
	;
	if v127 != 0 {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v133 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4))) = v144
	if v144 != 0 {
		goto L21
	} else {
		goto L36
	}
L28:
	;
	F_lex_string_casedn_root(m, v18+int32(48), v131, v130, v129)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L10
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v141 = F_strmake_root(m, v131, v130, v129)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L10
	} else {
		goto L32
	}
L31:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	v144 = v138
	v145 = v139
	goto L27
L32:
	;
	if v141 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v143 = v129
	goto L35
L34:
	;
	v143 = int32(0)
	goto L35
L35:
	;
	v144 = v141
	v145 = v143
	goto L27
L36:
	;
	goto L2
L37:
	;
	v151 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, l2)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L10
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v177 = F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string(m, v174, v18-int32(-64))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L10
	} else {
		goto L52
	}
L40:
	;
	if v151 != 0 {
		goto L2
	} else {
		goto L41
	}
L41:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v157 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4))) = v168
	if v168 == int32(0) {
		goto L2
	} else {
		goto L51
	}
L43:
	;
	F_lex_string_casedn_root(m, v18+int32(48), v155, v154, v153)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L10
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v165 = F_strmake_root(m, v155, v154, v153)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L10
	} else {
		goto L47
	}
L46:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	v168 = v162
	v169 = v163
	goto L42
L47:
	;
	if v165 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v167 = v153
	goto L50
L49:
	;
	v167 = int32(0)
	goto L50
L50:
	;
	v168 = v165
	v169 = v167
	goto L42
L51:
	;
	goto L21
L52:
	;
	if v177 != 0 {
		goto L2
	} else {
		goto L53
	}
L53:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v180 == int32(0) {
		goto L21
	} else {
		goto L54
	}
L54:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	F_lex_string_casedn_root(m, v18+int32(48), v185, v186, v187)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L10
	} else {
		goto L55
	}
L55:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4))) = v190
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4))) = v192
	if v192 == int32(0) {
		goto L2
	} else {
		goto L56
	}
L56:
	;
	goto L21
L57:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 576, 8))) = int64(2063)
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 584, 8)))
	if v222 == int64(0) {
		goto L8
	} else {
		goto L58
	}
L58:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1688, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(32))), 0, 4))) = v229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(8738001)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v225 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v226
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v237
	F_my_error(m, int32(1142), int32(0), v18+int32(16))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L10
	} else {
		goto L59
	}
L59:
	;
	v288 = int32(1)
	goto L1
L60:
	;
	goto L7
}
func F__Z28join_read_always_key_or_nullP13st_join_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	v2 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v2)
	v9 = F__ZL20join_read_always_keyP13st_join_table(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if int32(0) <= v9 {
			v45 = v9
			return v45
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v16)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
			if v23 != 0 {
				v25 = int32(1)
				v36 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v23-v25))%64))^int32(-1))<<(uint(v25)%32) | v25
			} else {
				v36 = v2
			}
			v38 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v21, v19, v22, v36, int32(0))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				if v38 == int32(0) {
					v45 = int32(0)
					return v45
				} else {
					v42 = F__Z12report_errorP5TABLEi(m, v18, v38)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v45 = v42
						return v45
					}
				}
			}
		}
	}
}
func F__Z28row_fts_start_parallel_mergeP11fts_psort_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v181 int64
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	v2 = int32(0)
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v2
	v11 = F__Znwm(m, int32(100))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		v165 = v2
		v167 = int32(m.ExcTag)
		v168 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		if v165 == int32(0) {
		} else {
			v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v174 == int32(0) {
			} else {
				v178 = F_malloc_usable_size(m, v165)
				mBase = m.M
				v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
			}
		}
		F_dlfree(m, v165)
		mBase = m.M
		{
			m.ExcTag = uint32(v167)
			m.ExcVals[0] = uint64(v168)
			m.ExcPending = 1
		}
		return
	} else {
		v14 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(12414)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16856024)
		base.MemoryFill(m, v11+int32(16), v14, int32(84))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v11
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
		m.T0[v29].(func(*base.Module, int32, int32))(m, v27, v11)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			v165 = v27
			v167 = int32(m.ExcTag)
			v168 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v5
			if v165 == int32(0) {
			} else {
				v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v174 == int32(0) {
				} else {
					v178 = F_malloc_usable_size(m, v165)
					mBase = m.M
					v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
				}
			}
			F_dlfree(m, v165)
			mBase = m.M
			{
				m.ExcTag = uint32(v167)
				m.ExcVals[0] = uint64(v168)
				m.ExcPending = 1
			}
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(1)
			v37 = F__Znwm(m, int32(100))
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				v165 = v27
				v167 = int32(m.ExcTag)
				v168 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v5
				if v165 == int32(0) {
				} else {
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v174 == int32(0) {
					} else {
						v178 = F_malloc_usable_size(m, v165)
						mBase = m.M
						v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
					}
				}
				F_dlfree(m, v165)
				mBase = m.M
				{
					m.ExcTag = uint32(v167)
					m.ExcVals[0] = uint64(v168)
					m.ExcPending = 1
				}
				return
			} else {
				v42 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4))) = v42
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = l0 + int32(168)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = int32(12414)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16856024)
				base.MemoryFill(m, v37+int32(16), v42, int32(84))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4))) = v37
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
				m.T0[v57].(func(*base.Module, int32, int32))(m, v55, v37)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					v165 = v55
					v167 = int32(m.ExcTag)
					v168 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v5
					if v165 == int32(0) {
					} else {
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v174 == int32(0) {
						} else {
							v178 = F_malloc_usable_size(m, v165)
							mBase = m.M
							v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
						}
					}
					F_dlfree(m, v165)
					mBase = m.M
					{
						m.ExcTag = uint32(v167)
						m.ExcVals[0] = uint64(v168)
						m.ExcPending = 1
					}
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = int32(2)
					v65 = F__Znwm(m, int32(100))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						v165 = v55
						v167 = int32(m.ExcTag)
						v168 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v5
						if v165 == int32(0) {
						} else {
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v174 == int32(0) {
							} else {
								v178 = F_malloc_usable_size(m, v165)
								mBase = m.M
								v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
							}
						}
						F_dlfree(m, v165)
						mBase = m.M
						{
							m.ExcTag = uint32(v167)
							m.ExcVals[0] = uint64(v168)
							m.ExcPending = 1
						}
						return
					} else {
						v70 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = v70
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = l0 + int32(336)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = int32(12414)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(16856024)
						base.MemoryFill(m, v65+int32(16), v70, int32(84))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4))) = v65
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
						m.T0[v85].(func(*base.Module, int32, int32))(m, v83, v65)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							v165 = v83
							v167 = int32(m.ExcTag)
							v168 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v5
							if v165 == int32(0) {
							} else {
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v174 == int32(0) {
								} else {
									v178 = F_malloc_usable_size(m, v165)
									mBase = m.M
									v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
								}
							}
							F_dlfree(m, v165)
							mBase = m.M
							{
								m.ExcTag = uint32(v167)
								m.ExcVals[0] = uint64(v168)
								m.ExcPending = 1
							}
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 4))) = int32(3)
							v93 = F__Znwm(m, int32(100))
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								v165 = v83
								v167 = int32(m.ExcTag)
								v168 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v5
								if v165 == int32(0) {
								} else {
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v174 == int32(0) {
									} else {
										v178 = F_malloc_usable_size(m, v165)
										mBase = m.M
										v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
									}
								}
								F_dlfree(m, v165)
								mBase = m.M
								{
									m.ExcTag = uint32(v167)
									m.ExcVals[0] = uint64(v168)
									m.ExcPending = 1
								}
								return
							} else {
								v98 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = v98
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4))) = l0 + int32(504)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = int32(12414)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(16856024)
								base.MemoryFill(m, v93+int32(16), v98, int32(84))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4))) = v93
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
								m.T0[v113].(func(*base.Module, int32, int32))(m, v111, v93)
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									v165 = v111
									v167 = int32(m.ExcTag)
									v168 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v5
									if v165 == int32(0) {
									} else {
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v174 == int32(0) {
										} else {
											v178 = F_malloc_usable_size(m, v165)
											mBase = m.M
											v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
										}
									}
									F_dlfree(m, v165)
									mBase = m.M
									{
										m.ExcTag = uint32(v167)
										m.ExcVals[0] = uint64(v168)
										m.ExcPending = 1
									}
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 4))) = int32(4)
									v121 = F__Znwm(m, int32(100))
									mBase = m.M
									v122 = m.ExcPending
									if v122 != 0 {
										v165 = v111
										v167 = int32(m.ExcTag)
										v168 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v5
										if v165 == int32(0) {
										} else {
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v174 == int32(0) {
											} else {
												v178 = F_malloc_usable_size(m, v165)
												mBase = m.M
												v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
											}
										}
										F_dlfree(m, v165)
										mBase = m.M
										{
											m.ExcTag = uint32(v167)
											m.ExcVals[0] = uint64(v168)
											m.ExcPending = 1
										}
										return
									} else {
										v126 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 12, 4))) = v126
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4))) = l0 + int32(672)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = int32(12414)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = int32(16856024)
										base.MemoryFill(m, v121+int32(16), v126, int32(84))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v121
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
										v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
										m.T0[v141].(func(*base.Module, int32, int32))(m, v139, v121)
										mBase = m.M
										v143 = m.ExcPending
										if v143 != 0 {
											v165 = v139
											v167 = int32(m.ExcTag)
											v168 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v5
											if v165 == int32(0) {
											} else {
												v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v174 == int32(0) {
												} else {
													v178 = F_malloc_usable_size(m, v165)
													mBase = m.M
													v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
												}
											}
											F_dlfree(m, v165)
											mBase = m.M
											{
												m.ExcTag = uint32(v167)
												m.ExcVals[0] = uint64(v168)
												m.ExcPending = 1
											}
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 840, 4))) = int32(5)
											v149 = F__Znwm(m, int32(100))
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												v165 = v139
												v167 = int32(m.ExcTag)
												v168 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v5
												if v165 == int32(0) {
												} else {
													v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v174 == int32(0) {
													} else {
														v178 = F_malloc_usable_size(m, v165)
														mBase = m.M
														v181 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v178))
													}
												}
												F_dlfree(m, v165)
												mBase = m.M
												{
													m.ExcTag = uint32(v167)
													m.ExcVals[0] = uint64(v168)
													m.ExcPending = 1
												}
												return
											} else {
												v154 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 12, 4))) = v154
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4))) = l0 + int32(840)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4))) = int32(12414)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = int32(16856024)
												base.MemoryFill(m, v149+int32(16), v154, int32(84))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 968, 4))) = v149
												v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
												v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
												v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
												m.T0[v188].(func(*base.Module, int32, int32))(m, v186, v149)
												mBase = m.M
												v190 = m.ExcPending
												if v190 != 0 {
													return
												} else {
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
func F__Z28row_import_update_index_rootP5trx_tP12dict_table_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v110 int64
	_ = v110
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(48)
	m.G0 = v13
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 8))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v17 == v5 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8876190), int32(8702013), int32(3834))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L13
	} else {
		goto L42
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8592406), int32(8702013), int32(3828))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L13
	} else {
		goto L41
	}
L3:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v216)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L13
	} else {
		goto L40
	}
L4:
	;
	v214 = v5
	v216 = v5
	goto L3
L5:
	;
	goto L6
L6:
	;
	v26 = v17
	v27 = v5
	goto L7
L7:
	;
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v214 = int32(0)
	v216 = v180
	goto L3
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v36 << (uint(int32(18)) % 32) & int32(-16777216)
	v42 = int32(-1)
	if l2 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
	v35 = v30
	goto L9
L11:
	;
	goto L12
L12:
	;
	v31 = F__Z16pars_info_createv(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v35 = v31
	goto L9
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
	v48 = int32(16)
	v51 = int32(-16711936)
	v53 = int32(8)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	v69 = int32(base.Ui32((v58^base.I32_rotr(v58, v48))&v51)>>(uint(v53)%32)) ^ base.I32_rotr(v58, v53)
	v70 = int32(base.Ui32((v47^base.I32_rotr(v47, v48))&v51)>>(uint(v53)%32)) ^ base.I32_rotr(v47, v53)
	goto L17
L16:
	;
	v69 = v42
	v70 = v42
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = v69
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	v74 = int64(56)
	v76 = int64(65280)
	v78 = int64(40)
	v81 = int64(16711680)
	v83 = int64(24)
	v85 = int64(4278190080)
	v87 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v73<<(uint(v74)%64) | v73&v76<<(uint(v78)%64) | (v73&v81<<(uint(v83)%64) | v73&v85<<(uint(v87)%64)) | (int64(base.Ui64(v73)>>(uint(v87)%64))&v85 | int64(base.Ui64(v73)>>(uint(v83)%64))&v81 | (int64(base.Ui64(v73)>>(uint(v78)%64))&v76 | int64(base.Ui64(v73)>>(uint(v74)%64))))
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v110<<(uint(v74)%64) | v110&v76<<(uint(v78)%64) | (v110&v81<<(uint(v83)%64) | v110&v85<<(uint(v87)%64)) | (int64(base.Ui64(v110)>>(uint(v87)%64))&v85 | int64(base.Ui64(v110)>>(uint(v83)%64))&v81 | (int64(base.Ui64(v110)>>(uint(v78)%64))&v76 | int64(base.Ui64(v110)>>(uint(v74)%64))))
	F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj(m, v35, int32(8631775), v13+int32(36))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj(m, v35, int32(8659849), v13+int32(40))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj(m, v35, int32(8654473), v13+int32(44))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	F__Z26pars_info_bind_ull_literalP11pars_info_tPKcPKy(m, v35, int32(8666866), v13+int32(24))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	F__Z26pars_info_bind_ull_literalP11pars_info_tPKcPKy(m, v35, int32(8667088), v13+int32(16))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	if v27 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v175 = F__Z8pars_sqlP11pars_info_tPKc(m, v35, int32(16856736))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L13
	} else {
		goto L26
	}
L24:
	;
	v180 = v27
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 76, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 44, 4))) = int32(1)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 56, 4)))
	if v185 != 0 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	if v175 == int32(0) {
		goto L2
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 40, 4))) = l0
	v180 = v175
	goto L25
L28:
	;
	if v185 == int32(0) {
		goto L1
	} else {
		goto L32
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 44, 4))) = int32(1)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 52, 4))) = v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 48, 4))) = v185
	goto L31
L30:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	F__Z15que_run_threadsP9que_thr_t(m, v185)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L13
	} else {
		goto L33
	}
L33:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4)))
	if v195 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v198 = F__Z9ut_strerr7dberr_t(m, v195)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L13
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 4)))
	if v207 != 0 {
		v26 = v207
		v27 = v180
		goto L7
	} else {
		goto L39
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v197
	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v196, int32(2), int32(1815), int32(8518414), v13)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L13
	} else {
		goto L38
	}
L38:
	;
	v214 = v195
	v216 = v180
	goto L3
L39:
	;
	goto L8
L40:
	;
	m.G0 = v13 + int32(48)
	return v214
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
