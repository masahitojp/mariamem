package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL28check_legal_optimizer_switchP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v7 int64
	_ = v7
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v7 = v5 & int64(6144)
	if v7 == int64(0) {
		v11 = int32(0)
		F_my_error(m, int32(1923), v11, v11)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v7 == int64(0))
		}
	} else {
		return base.B2i32(v7 == int64(0))
	}
}
func F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int64
	_ = v221
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	if l2 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v239
L2:
	;
	v239 = v4
	goto L1
L3:
	;
	goto L4
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	if v17 != int32(3) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v239 = l2
	goto L1
L6:
	;
	goto L7
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2216, 4)))
	if v21 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v239 = l2
	goto L1
L9:
	;
	goto L10
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	if base.Ui32(v24) <= base.Ui32(v21) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v239 = l2
	goto L1
L12:
	;
	goto L13
L13:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v27 = int32(0)
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v32 == v27 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	if v157 == v24 {
		v239 = v155
		goto L1
	} else {
		goto L68
	}
L15:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	if v57 == v58 {
		v155 = v27
		v156 = v20
		v157 = v4
		goto L14
	} else {
		goto L31
	}
L16:
	;
	v57 = v31
	goto L15
L17:
	;
	goto L18
L18:
	;
	v35 = l2
	goto L19
L19:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	if v39 != int32(18558896) {
		v35 = v39
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v44 = v35
	v45 = v31
	goto L22
L21:
	;
	goto L20
L22:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4)))
	if v46 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v57 = v51
	goto L15
L24:
	;
	v47 = F__ZNK7SEL_ARG16get_max_key_partEv(m, v46)
	mBase = m.M
	if base.Ui32(v31) < base.Ui32(v47) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v51 = v45
	goto L26
L26:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
	if v52 != 0 {
		v44 = v52
		v45 = v51
		goto L22
	} else {
		goto L30
	}
L27:
	;
	v49 = v47
	goto L29
L28:
	;
	v49 = v31
	goto L29
L29:
	;
	v51 = v49
	goto L26
L30:
	;
	goto L23
L31:
	;
	v68 = v57
	goto L32
L32:
	;
	v71 = v68 - int32(1)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v75 != 0 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v155 = l2
	v156 = v115
	v157 = v114
	goto L14
L34:
	;
	goto L33
L35:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2216, 4)))
	if base.Ui32(v114) <= base.Ui32(v116) {
		goto L34
	} else {
		goto L50
	}
L36:
	;
	v78 = l2
	goto L39
L37:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 28, 4)))
	if v81 != int32(18558896) {
		v78 = v81
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v87 = v78
	goto L42
L41:
	;
	goto L40
L42:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 48, 4)))
	if v89 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L38
L44:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 36, 4)))
	if v108 != 0 {
		v87 = v108
		goto L42
	} else {
		goto L49
	}
L45:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 60, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 3, 1))))
	if base.Ui32(v71) < base.Ui32(v93) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))) = v95 - v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 48, 4))) = int32(0)
	goto L44
L47:
	;
	goto L48
L48:
	;
	F__Z19prune_sel_arg_graphP7SEL_ARGj(m, v89, v71)
	mBase = m.M
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 48, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))) = v101 + (v103 - v92)
	goto L44
L49:
	;
	goto L43
L50:
	;
	v118 = int32(0)
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v123 == v118 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	if v148 != v149 {
		v68 = v148
		goto L32
	} else {
		goto L67
	}
L52:
	;
	v148 = v122
	goto L51
L53:
	;
	goto L54
L54:
	;
	v126 = l2
	goto L55
L55:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 28, 4)))
	if v130 != int32(18558896) {
		v126 = v130
		goto L55
	} else {
		goto L57
	}
L56:
	;
	v135 = v126
	v136 = v122
	goto L58
L57:
	;
	goto L56
L58:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 4)))
	if v137 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v148 = v142
	goto L51
L60:
	;
	v138 = F__ZNK7SEL_ARG16get_max_key_partEv(m, v137)
	mBase = m.M
	if base.Ui32(v122) < base.Ui32(v138) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	v142 = v136
	goto L62
L62:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 36, 4)))
	if v143 != 0 {
		v135 = v143
		v136 = v142
		goto L58
	} else {
		goto L66
	}
L63:
	;
	v140 = v138
	goto L65
L64:
	;
	v140 = v122
	goto L65
L65:
	;
	v142 = v140
	goto L62
L66:
	;
	goto L59
L67:
	;
	v155 = v27
	v156 = v115
	v157 = v118
	goto L14
L68:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 10300, 4)))
	if v162 == int32(0) {
		v239 = v155
		goto L1
	} else {
		goto L69
	}
L69:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 36, 4)))
	if v165 != 0 {
		v239 = v155
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v166 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v166)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(16257352)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v170
	if v170 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	F__ZN11Json_writer12start_objectEv(m, v170)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v178 = v156
	goto L73
L73:
	;
	goto L76
L74:
	;
	return int32(0)
L75:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v178 = v177
	goto L73
L76:
	;
	v180 = F__ZN18Json_writer_objectC2EP3THDPKc(m, v13, v178, int32(8450282))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v229 = F__ZN18Json_writer_objectD2Ev(m, v180)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L74
	} else {
		goto L93
	}
L78:
	;
	v220 = int32(m.ExcTag)
	v221 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v226 = F__ZN18Json_writer_objectD2Ev(m, v13+int32(16))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L74
	} else {
		goto L92
	}
L79:
	;
	goto L80
L80:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	if v182 == int32(1) {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	goto L77
L82:
	;
	v212 = int32(m.ExcTag)
	v213 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v216 = F__ZN18Json_writer_objectD2Ev(m, v180)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L78
	} else {
		goto L91
	}
L83:
	;
	v206 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v180, int32(8452768), base.I64_extend_i32_u(v24))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L82
	} else {
		goto L89
	}
L84:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 112, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+l1<<(uint(int32(2))%32))), 64, 4)))
	v197 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v180, int32(8421124), v187+v191*int32(120)+int32(56))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L82
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v202 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v180, int32(8419522), v26+int32(24))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L82
	} else {
		goto L88
	}
L87:
	;
	goto L83
L88:
	;
	goto L83
L89:
	;
	v210 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v206, int32(8452728), base.I64_extend_i32_u(v157))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L82
	} else {
		goto L90
	}
L90:
	;
	goto L81
L91:
	;
	{
		m.ExcTag = uint32(v212)
		m.ExcVals[0] = uint64(v213)
		m.ExcPending = 1
	}
	goto L78
L92:
	;
	{
		m.ExcTag = uint32(v220)
		m.ExcVals[0] = uint64(v221)
		m.ExcPending = 1
	}
	goto L74
L93:
	;
	v233 = F__ZN18Json_writer_objectD2Ev(m, v13+int32(16))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L74
	} else {
		goto L94
	}
L94:
	;
	v239 = v155
	goto L1
}
func F__ZL28page_rec_distance_is_at_mostILb1EEbPKhS1_S1_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v16 = l1
	v18 = l3
	goto L1
L1:
	;
	v23 = base.B2i32(v16 == l2)
	if v16 == l2 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return v23
L3:
	;
	goto L2
L4:
	;
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-int32(2))), 0, 2))))
	if v26 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v29 = int32(8)
	v37 = (v10 - int32(1)) & (v16 + (v26<<(uint(v29)%32)|int32(base.Ui32(v26)>>(uint(v29)%32)))&int32(65535))
	if base.Ui32(v37) < base.Ui32(int32(112)) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 2))))
	v41 = int32(8)
	if base.Ui32((v40<<(uint(v41)%32)|int32(base.Ui32(v40)>>(uint(v41)%32)))&int32(65535)) < base.Ui32(v37) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v18 != 0 {
		v16 = l0 + v37
		v18 = v18 - int32(1)
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L3
}
