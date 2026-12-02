package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_new_VioSSLConnectorFd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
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
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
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
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	v9 = int32(0)
	if l2 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v28 = m.G0
	v30 = v28 - int32(80)
	m.G0 = v30
	if l0 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	if l3 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v16 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v27 = int32(0)
	goto L1
L5:
	;
	v27 = int32(1932)
	goto L1
L6:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v22 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v27 = int32(0)
	goto L1
L8:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v33 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v35 = v9
	goto L10
L10:
	;
	if l1 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v34 = l0
	goto L13
L12:
	;
	v34 = int32(0)
	goto L13
L13:
	;
	v35 = v34
	goto L10
L14:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v37 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v39 = v9
	goto L16
L16:
	;
	v40 = int32(0)
	if l2 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v38 = l1
	goto L19
L18:
	;
	v38 = int32(0)
	goto L19
L19:
	;
	v39 = v38
	goto L16
L20:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v43 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v45 = v40
	goto L22
L22:
	;
	if l3 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v44 = l2
	goto L25
L24:
	;
	v44 = int32(0)
	goto L25
L25:
	;
	v45 = v44
	goto L22
L26:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v47 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v49 = v40
	goto L28
L28:
	;
	if l6 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v48 = l3
	goto L31
L30:
	;
	v48 = int32(0)
	goto L31
L31:
	;
	v49 = v48
	goto L28
L32:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	v54 = base.B2i32(v51 != int32(0))
	goto L34
L33:
	;
	v54 = v9
	goto L34
L34:
	;
	if l7 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 1))))
	v58 = base.B2i32(v55 != int32(0))
	goto L37
L36:
	;
	v58 = int32(0)
	goto L37
L37:
	;
	if l4 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v61 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v63 = int32(0)
	goto L40
L40:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456933, 0, 1))))
	if v65 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v62 = l4
	goto L43
L42:
	;
	v62 = int32(0)
	goto L43
L43:
	;
	v63 = v62
	goto L40
L44:
	;
	v69 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456933, 0, 1))) = uint8(v69)
	v73 = F_wolfSSL_OPENSSL_init_ssl(m, int64(0), int32(0))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456934, 0, 1))))
	if v78 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	return int32(0)
L48:
	;
	goto L46
L49:
	;
	v82 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456934, 0, 1))) = uint8(v82)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456916, 0, 4)))
	v88 = F_my_malloc(m, int32(4), int32(0))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L47
	} else {
		goto L53
	}
L52:
	;
	m.G0 = v30 + int32(80)
	if v220 != 0 {
		goto L115
	} else {
		goto L116
	}
L53:
	;
	if v88 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v90 = F_wolfSSLv23_client_method(m)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L47
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v220 = int32(0)
	goto L52
L57:
	;
	v92 = F_wolfSSL_CTX_new(m, v90)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L47
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v92
	if v92 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	F_my_free(m, v88)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L47
	} else {
		goto L114
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(6)
	goto L59
L61:
	;
	goto L62
L62:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v99 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v63 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L64:
	;
	goto L63
L65:
	;
	goto L66
L66:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 140, 4))) = v104 | int32(1073745920)
	goto L63
L67:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	F_wolfSSL_CTX_free(m, v207)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L47
	} else {
		goto L113
	}
L68:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v121 = F_wolfSSL_CTX_load_verify_locations_compat(m, v120, v45, v49)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L47
	} else {
		goto L74
	}
L69:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v112 = F_wolfSSL_CTX_set_cipher_list(m, v111, v63)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L47
	} else {
		goto L70
	}
L70:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v115 = F_wolfSSL_CTX_set_cipher_list(m, v114, v63)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L47
	} else {
		goto L71
	}
L71:
	;
	if v112|v115 != 0 {
		goto L68
	} else {
		goto L72
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(5)
	goto L67
L73:
	;
	if (v58|v54)&int32(1) != 0 {
		goto L67
	} else {
		goto L77
	}
L74:
	;
	if int32(0) < v121 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	if v45|v49 == int32(0) {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(4)
	goto L67
L77:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v35|v39 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v191 != 0 {
		goto L106
	} else {
		goto L107
	}
L79:
	;
	if v39 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v137 = v39
	goto L82
L81:
	;
	v137 = v35
	goto L82
L82:
	;
	v138 = F_wolfSSL_CTX_use_certificate_chain_file(m, v133, v137)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L47
	} else {
		goto L83
	}
L83:
	;
	if v138 <= int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(8623595)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v150 = F_fprintf(m, v148, int32(8950144), v30)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L47
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	if v35 != 0 {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	v152 = F_fflush(m, v148)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L47
	} else {
		goto L88
	}
L88:
	;
	goto L67
L89:
	;
	v154 = v35
	goto L91
L90:
	;
	v154 = v39
	goto L91
L91:
	;
	if v39 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v155 = v154
	goto L94
L93:
	;
	v155 = v35
	goto L94
L94:
	;
	v157 = F_wolfSSL_CTX_use_PrivateKey_file(m, v133, v155, int32(1))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L47
	} else {
		goto L95
	}
L95:
	;
	if v157 <= int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = int32(8416429)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v171 = F_fprintf(m, v167, int32(8950144), v30+int32(16))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L47
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v175 = F_wolfSSL_CTX_check_private_key(m, v133)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L47
	} else {
		goto L101
	}
L99:
	;
	v173 = F_fflush(m, v167)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L47
	} else {
		goto L100
	}
L100:
	;
	goto L67
L101:
	;
	if v175 != 0 {
		goto L78
	} else {
		goto L102
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4))) = int32(8416590)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v186 = F_fprintf(m, v182, int32(8933831), v30+int32(32))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L47
	} else {
		goto L103
	}
L103:
	;
	v188 = F_fflush(m, v182)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L47
	} else {
		goto L104
	}
L104:
	;
	goto L67
L105:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v198 != 0 {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 204, 4))) = int32(1934)
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 192, 1))))
	v196 = v194 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 192, 1))) = uint8(v196)
	goto L108
L107:
	;
	goto L108
L108:
	;
	goto L105
L109:
	;
	v220 = v88
	goto L52
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 208, 4))) = int32(1935)
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 192, 1))))
	v203 = v201 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 192, 1))) = uint8(v203)
	goto L112
L111:
	;
	goto L112
L112:
	;
	goto L109
L113:
	;
	goto L59
L114:
	;
	goto L56
L115:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	if v225 != 0 {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	goto L117
L117:
	;
	return v220
L118:
	;
	goto L117
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 212, 4))) = v27
	goto L123
L120:
	;
	goto L121
L121:
	;
	goto L118
L122:
	;
	v246 = int32(0)
	v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 125, 2))))
	v259 = v246 | (v246 | (int32(1) | (v251&int32(65520) | v246)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 125, 2))) = uint16(v259)
	goto L121
L123:
	;
	goto L126
L126:
	;
	goto L122
}
func F_nid2oid(m *base.Module, l0 int32, l1 int32) int32 {
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v218 int32
	_ = v218
	var v246 int32
	_ = v246
	switch l1 {
	case 0:
		if l0 <= int32(1095) {
			switch l0 - int32(672) {
			case 0:
				return int32(2092137211)
			case 1:
				return int32(2092137208)
			case 2:
				return int32(2092137209)
			case 3:
				return int32(2092137214)
			default:
				if l0 != int32(40) {
					if l0 != int32(64) {
						v246 = int32(-1)
						return v246
					} else {
						return int32(2097410353)
					}
				} else {
					return int32(55217117)
				}
			}
		} else {
			switch l0 - int32(1096) {
			case 0:
				return int32(2092137213)
			case 1:
				return int32(2092137202)
			case 2:
				return int32(2092137203)
			case 3:
				return int32(2092137200)
			default:
				v246 = int32(-1)
				return v246
			}
		}
	case 1:
		if l0 <= int32(415) {
			if l0 == int32(9) {
				return int32(2025223200)
			} else {
				if l0 == int32(65) {
					return int32(2025223207)
				} else {
					if l0 != int32(99) {
						v246 = int32(-1)
						return v246
					} else {
						return int32(2025223206)
					}
				}
			}
		} else {
			switch l0 - int32(668) {
			case 0:
				return int32(2025223209)
			case 1:
				return int32(2025223214)
			case 2:
				return int32(2025223215)
			case 3:
				return int32(2025223212)
			default:
				switch l0 - int32(793) {
				case 0:
					return int32(1330348567)
				case 1:
					return int32(1280016919)
				case 2:
					return int32(1296794135)
				case 3:
					return int32(1246462487)
				default:
					if l0 != int32(416) {
						v246 = int32(-1)
						return v246
					} else {
						return int32(826901015)
					}
				}
			}
		}
	case 2:
		if l0 == int32(18) {
			v78 = int32(826901527)
		} else {
			v78 = int32(-1)
		}
		if l0 == int32(16) {
			v81 = int32(2025223203)
		} else {
			v81 = v78
		}
		return v81
	case 3:
		switch l0 - int32(704) {
		case 0:
			return int32(2131000877)
		case 1:
			return int32(2131000876)
		case 2:
			return int32(2131000887)
		case 3:
			return int32(2131000886)
		case 4:
			return int32(2131000866)
		case 5:
			return int32(2131000867)
		case 6:
			return int32(2131000885)
		case 7:
			return int32(2131000884)
		case 8:
			return int32(2131000843)
		case 9:
			return int32(2131000842)
		case 10:
			return int32(2131000865)
		case 11:
			return int32(2131000841)
		case 12:
			return int32(2131000840)
		default:
			switch l0 - int32(409) {
			case 0:
				v246 = int32(1330218263)
				return v246
			case 1:
				return int32(1279886615)
			case 2:
				return int32(1296663831)
			case 3:
				return int32(1246332183)
			case 4:
				return int32(1263109399)
			case 5, 7, 8:
				v246 = int32(-1)
				return v246
			case 6:
				return int32(1229554967)
			case 9:
				return int32(1212777751)
			default:
				switch l0 - int32(921) {
				case 0:
					return int32(2113786839)
				default:
					v246 = int32(-1)
					return v246
				case 2:
					return int32(2113786837)
				case 4:
					return int32(2113786835)
				case 6:
					return int32(2113786833)
				case 8:
					return int32(2113786847)
				case 10:
					return int32(2113786845)
				case 12:
					return int32(2113786843)
				}
			}
		}
	case 4:
		switch l0 - int32(66) {
		case 0:
			return int32(2097410348)
		case 1:
			return int32(21728221)
		default:
			switch l0 - int32(2142468844) {
			case 0, 12:
				v246 = l0
			case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
				v246 = int32(-1)
			default:
				if l0 != int32(2142468816) {
					v246 = int32(-1)
				} else {
					v246 = l0
				}
			}
			return v246
		}
	default:
		v246 = int32(-1)
		return v246
	case 6:
		if l0 <= int32(2145394089) {
			if l0 <= int32(2145000873) {
				if l0 == int32(67109166) {
					return l0
				} else {
					if l0 != int32(2143886762) {
						v246 = int32(-1)
					} else {
						v246 = l0
					}
					return v246
				}
			} else {
				if l0 == int32(2145000874) {
					return l0
				} else {
					if l0 == int32(2145131946) {
						return l0
					} else {
						if l0 != int32(2145328554) {
							v246 = int32(-1)
						} else {
							v246 = l0
						}
						return v246
					}
				}
			}
		} else {
			if l0 <= int32(2146311593) {
				if l0 == int32(2145394090) {
					return l0
				} else {
					if l0 == int32(2145459626) {
						return l0
					} else {
						if l0 != int32(2146180522) {
							v246 = int32(-1)
						} else {
							v246 = l0
						}
						return v246
					}
				}
			} else {
				if l0 == int32(2146311594) {
					return l0
				} else {
					if l0 == int32(2146442666) {
						return l0
					} else {
						if l0 != int32(2146508202) {
							v246 = int32(-1)
						} else {
							v246 = l0
						}
						return v246
					}
				}
			}
		}
	case 7:
		if l0 == int32(179) {
			v192 = int32(120652078)
		} else {
			v192 = int32(-1)
		}
		if l0 == int32(178) {
			v195 = int32(70320430)
		} else {
			v195 = v192
		}
		return v195
	case 8:
		if l0 != int32(75) {
			v246 = int32(-1)
			return v246
		} else {
			return int32(14622122)
		}
	case 9:
		if l0 != int32(73) {
			v246 = int32(-1)
			return v246
		} else {
			return int32(17367342)
		}
	case 10:
		if l0 <= int32(117571885) {
			if l0 == int32(76) {
				return int32(14294442)
			} else {
				if l0 != int32(67240238) {
					v246 = int32(-1)
				} else {
					v246 = l0
				}
				return v246
			}
		} else {
			if l0 == int32(201457966) {
				return l0
			} else {
				if l0 != int32(117571886) {
					v246 = int32(-1)
				} else {
					v246 = l0
				}
				return v246
			}
		}
	case 11:
		v218 = int32(2092332078)
		if l0 != v218 {
			v246 = int32(-1)
		} else {
			v246 = v218
		}
		return v246
	case 12:
		switch l0 - int32(2142468823) {
		case 0, 12:
			v246 = l0
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
			v246 = int32(-1)
		default:
			if l0 != int32(2142468863) {
				v246 = int32(-1)
			} else {
				v246 = l0
			}
		}
		return v246
	case 13:
		if l0 <= int32(33260063) {
			if l0 == int32(33259552) {
				return l0
			} else {
				if l0 != int32(33259808) {
					v246 = int32(-1)
				} else {
					v246 = l0
				}
				return v246
			}
		} else {
			if l0 == int32(33260064) {
				return l0
			} else {
				if l0 == int32(33260320) {
					return l0
				} else {
					if l0 == int32(1875195472) {
						v246 = l0
					} else {
						v246 = int32(-1)
					}
					return v246
				}
			}
		}
	case 14:
		if base.Ui32(int32(3)) <= base.Ui32(l0-int32(1)) {
			v246 = int32(-1)
		} else {
			v246 = l0
		}
		return v246
	}
}
func F_number_to_datetime_or_date(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v51 int32
	_ = v51
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v71 int64
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v214 int64
	_ = v214
	var v225 int32
	_ = v225
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v243 int64
	_ = v243
	v6 = int32(0)
	v13, v13__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v6
	if base.B2i32(l0 != int64(0))&base.B2i32(l0 < int64(10000101000000)) == v6 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(1)
		v65 = l0
		v67 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v67)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = l1
		v71 = base.I64_div_u_s(v65, int64(1000000))
		v72 = base.I32_wrap_i64(v71)
		v73 = int32(10000)
		v74 = base.I32_div_s(v72, v73)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74
		v79 = base.I32_wrap_i64(v71*int64(4293967296) + v65)
		v81 = base.I32_div_s(v79, v73)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v81
		v85 = v72 - v74*v73
		v87 = int32(100)
		v88 = base.I32_div_s(base.I32_extend16_s(v85), v87)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = base.I32_extend16_s(v88)
		v93 = v79 - v81*v73
		v96 = base.I32_div_s(base.I32_extend16_s(v93), v87)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = base.I32_extend16_s(v96)
		v101 = v85 - v88*v87
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = base.I32_extend16_s(v101)
		v106 = v93 - v96*v87
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = base.I32_extend16_s(v106)
		if base.Ui32(int32(9999)) < base.Ui32(v74) {
			v214 = int64(0)
			if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
				v243 = int64(-1)
				return v243
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
				return int64(-1)
			}
		} else {
			if base.Ui32(int32(12)) < base.Ui32(v88&int32(65535)) {
				v214 = int64(0)
				if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
					v243 = int64(-1)
					return v243
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
					return int64(-1)
				}
			} else {
				if base.Ui32(int32(31)) < base.Ui32(v101&int32(65535)) {
					v214 = int64(0)
					if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
						v243 = int64(-1)
						return v243
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
						return int64(-1)
					}
				} else {
					if base.Ui32(int32(23)) < base.Ui32(v81) {
						v214 = int64(0)
						if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
							v243 = int64(-1)
							return v243
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
							return int64(-1)
						}
					} else {
						if base.Ui32(int32(59)) < base.Ui32(v96&int32(65535)) {
							v214 = int64(0)
							if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
								v243 = int64(-1)
								return v243
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
								return int64(-1)
							}
						} else {
							if base.Ui32(int32(999999)) < base.Ui32(l1) {
								v214 = int64(0)
								if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
									v243 = int64(-1)
									return v243
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
									return int64(-1)
								}
							} else {
								if base.Ui32(int32(59)) < base.Ui32(v106&int32(65535)) {
									v214 = int64(0)
									if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
										v243 = int64(-1)
										return v243
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
										return int64(-1)
									}
								} else {
									v131 = int32(0)
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
									if v139 == int32(2) {
										v201 = v131
									} else {
										if base.B2i32(l1 != v131)|base.B2i32(v65 != int64(0)) != 0 {
											if l3&int64(8388608) != int64(0) {
												v146 = int32(2)
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												if v147 == int32(0) {
													v193 = v146
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
													v201 = int32(1)
												} else {
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
													if v150 == int32(0) {
														v193 = v146
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
														v201 = int32(1)
													} else {
														v154 = int32(2)
														v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
														if v155 != 0 {
															v193 = v154
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
															v201 = int32(1)
														} else {
															if l3&int64(33554432) != int64(0) {
																v201 = v131
															} else {
																v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																if v160 == int32(0) {
																	v201 = v131
																} else {
																	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																	if base.Ui32(v163) <= base.Ui32(v166) {
																		v201 = v131
																	} else {
																		if v160 != int32(2) {
																			v193 = v154
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																			v201 = int32(1)
																		} else {
																			v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																			if v170&int32(3) != 0 {
																				v193 = v154
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																				v201 = int32(1)
																			} else {
																				v174 = base.I32_rem_u_s(v170, int32(100))
																				if v174 == int32(0) {
																					v178 = base.I32_rem_u_s(v170, int32(400))
																					if v163 != int32(29) {
																						v193 = v154
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																						v201 = int32(1)
																					} else {
																						if v170 == int32(0) {
																							v193 = v154
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																							v201 = int32(1)
																						} else {
																							if v178 != 0 {
																								v193 = v154
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																								v201 = int32(1)
																							} else {
																								v201 = v131
																							}
																						}
																					}
																				} else {
																					if v163 != int32(29) {
																						v193 = v154
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																						v201 = int32(1)
																					} else {
																						v201 = v131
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
											} else {
												v154 = int32(2)
												v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
												if v155 != 0 {
													v193 = v154
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
													v201 = int32(1)
												} else {
													if l3&int64(33554432) != int64(0) {
														v201 = v131
													} else {
														v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
														if v160 == int32(0) {
															v201 = v131
														} else {
															v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
															v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
															if base.Ui32(v163) <= base.Ui32(v166) {
																v201 = v131
															} else {
																if v160 != int32(2) {
																	v193 = v154
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																	v201 = int32(1)
																} else {
																	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																	if v170&int32(3) != 0 {
																		v193 = v154
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																		v201 = int32(1)
																	} else {
																		v174 = base.I32_rem_u_s(v170, int32(100))
																		if v174 == int32(0) {
																			v178 = base.I32_rem_u_s(v170, int32(400))
																			if v163 != int32(29) {
																				v193 = v154
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																				v201 = int32(1)
																			} else {
																				if v170 == int32(0) {
																					v193 = v154
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																					v201 = int32(1)
																				} else {
																					if v178 != 0 {
																						v193 = v154
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																						v201 = int32(1)
																					} else {
																						v201 = v131
																					}
																				}
																			}
																		} else {
																			if v163 != int32(29) {
																				v193 = v154
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																				v201 = int32(1)
																			} else {
																				v201 = v131
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										} else {
											if l3&int64(16777216) == int64(0) {
												v201 = v131
											} else {
												v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
												v193 = v189 | int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
												v201 = int32(1)
											}
										}
									}
									if v201 != 0 {
										v214 = int64(0)
										if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
											v243 = int64(-1)
											return v243
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
											return int64(-1)
										}
									} else {
										if l1 == int32(0) {
											return v65
										} else {
											v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
											if v206 != 0 {
												return v65
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(16)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(0)
												return v65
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
	} else {
		if l0 < int64(101) {
			v225 = v6
			v226, v226__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l2, int32(16), v226, v226__h)
			base.Simd_p_v128_store(m, l2, int32(0), v13, v13__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v225
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
			v243 = int64(-1)
			return v243
		} else {
			if base.Ui64(l0) <= base.Ui64(int64(691231)) {
				v65 = l0*int64(1000000) + int64(20000000000000)
				v67 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v67)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = l1
				v71 = base.I64_div_u_s(v65, int64(1000000))
				v72 = base.I32_wrap_i64(v71)
				v73 = int32(10000)
				v74 = base.I32_div_s(v72, v73)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74
				v79 = base.I32_wrap_i64(v71*int64(4293967296) + v65)
				v81 = base.I32_div_s(v79, v73)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v81
				v85 = v72 - v74*v73
				v87 = int32(100)
				v88 = base.I32_div_s(base.I32_extend16_s(v85), v87)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = base.I32_extend16_s(v88)
				v93 = v79 - v81*v73
				v96 = base.I32_div_s(base.I32_extend16_s(v93), v87)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = base.I32_extend16_s(v96)
				v101 = v85 - v88*v87
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = base.I32_extend16_s(v101)
				v106 = v93 - v96*v87
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = base.I32_extend16_s(v106)
				if base.Ui32(int32(9999)) < base.Ui32(v74) {
					v214 = int64(0)
					if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
						v243 = int64(-1)
						return v243
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
						return int64(-1)
					}
				} else {
					if base.Ui32(int32(12)) < base.Ui32(v88&int32(65535)) {
						v214 = int64(0)
						if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
							v243 = int64(-1)
							return v243
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
							return int64(-1)
						}
					} else {
						if base.Ui32(int32(31)) < base.Ui32(v101&int32(65535)) {
							v214 = int64(0)
							if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
								v243 = int64(-1)
								return v243
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
								return int64(-1)
							}
						} else {
							if base.Ui32(int32(23)) < base.Ui32(v81) {
								v214 = int64(0)
								if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
									v243 = int64(-1)
									return v243
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
									return int64(-1)
								}
							} else {
								if base.Ui32(int32(59)) < base.Ui32(v96&int32(65535)) {
									v214 = int64(0)
									if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
										v243 = int64(-1)
										return v243
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
										return int64(-1)
									}
								} else {
									if base.Ui32(int32(999999)) < base.Ui32(l1) {
										v214 = int64(0)
										if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
											v243 = int64(-1)
											return v243
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
											return int64(-1)
										}
									} else {
										if base.Ui32(int32(59)) < base.Ui32(v106&int32(65535)) {
											v214 = int64(0)
											if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
												v243 = int64(-1)
												return v243
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
												return int64(-1)
											}
										} else {
											v131 = int32(0)
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
											if v139 == int32(2) {
												v201 = v131
											} else {
												if base.B2i32(l1 != v131)|base.B2i32(v65 != int64(0)) != 0 {
													if l3&int64(8388608) != int64(0) {
														v146 = int32(2)
														v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
														if v147 == int32(0) {
															v193 = v146
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
															v201 = int32(1)
														} else {
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
															if v150 == int32(0) {
																v193 = v146
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																v201 = int32(1)
															} else {
																v154 = int32(2)
																v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
																if v155 != 0 {
																	v193 = v154
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																	v201 = int32(1)
																} else {
																	if l3&int64(33554432) != int64(0) {
																		v201 = v131
																	} else {
																		v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																		if v160 == int32(0) {
																			v201 = v131
																		} else {
																			v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																			v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																			if base.Ui32(v163) <= base.Ui32(v166) {
																				v201 = v131
																			} else {
																				if v160 != int32(2) {
																					v193 = v154
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																					v201 = int32(1)
																				} else {
																					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																					if v170&int32(3) != 0 {
																						v193 = v154
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																						v201 = int32(1)
																					} else {
																						v174 = base.I32_rem_u_s(v170, int32(100))
																						if v174 == int32(0) {
																							v178 = base.I32_rem_u_s(v170, int32(400))
																							if v163 != int32(29) {
																								v193 = v154
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																								v201 = int32(1)
																							} else {
																								if v170 == int32(0) {
																									v193 = v154
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																									v201 = int32(1)
																								} else {
																									if v178 != 0 {
																										v193 = v154
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																										v201 = int32(1)
																									} else {
																										v201 = v131
																									}
																								}
																							}
																						} else {
																							if v163 != int32(29) {
																								v193 = v154
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																								v201 = int32(1)
																							} else {
																								v201 = v131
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
													} else {
														v154 = int32(2)
														v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
														if v155 != 0 {
															v193 = v154
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
															v201 = int32(1)
														} else {
															if l3&int64(33554432) != int64(0) {
																v201 = v131
															} else {
																v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																if v160 == int32(0) {
																	v201 = v131
																} else {
																	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																	if base.Ui32(v163) <= base.Ui32(v166) {
																		v201 = v131
																	} else {
																		if v160 != int32(2) {
																			v193 = v154
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																			v201 = int32(1)
																		} else {
																			v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																			if v170&int32(3) != 0 {
																				v193 = v154
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																				v201 = int32(1)
																			} else {
																				v174 = base.I32_rem_u_s(v170, int32(100))
																				if v174 == int32(0) {
																					v178 = base.I32_rem_u_s(v170, int32(400))
																					if v163 != int32(29) {
																						v193 = v154
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																						v201 = int32(1)
																					} else {
																						if v170 == int32(0) {
																							v193 = v154
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																							v201 = int32(1)
																						} else {
																							if v178 != 0 {
																								v193 = v154
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																								v201 = int32(1)
																							} else {
																								v201 = v131
																							}
																						}
																					}
																				} else {
																					if v163 != int32(29) {
																						v193 = v154
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																						v201 = int32(1)
																					} else {
																						v201 = v131
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													if l3&int64(16777216) == int64(0) {
														v201 = v131
													} else {
														v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
														v193 = v189 | int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
														v201 = int32(1)
													}
												}
											}
											if v201 != 0 {
												v214 = int64(0)
												if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
													v243 = int64(-1)
													return v243
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
													return int64(-1)
												}
											} else {
												if l1 == int32(0) {
													return v65
												} else {
													v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
													if v206 != 0 {
														return v65
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(16)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(0)
														return v65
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
			} else {
				if base.Ui64(l0) < base.Ui64(int64(700101)) {
					v225 = v6
					v226, v226__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l2, int32(16), v226, v226__h)
					base.Simd_p_v128_store(m, l2, int32(0), v13, v13__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v225
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
					v243 = int64(-1)
					return v243
				} else {
					if base.Ui64(l0) <= base.Ui64(int64(991231)) {
						v65 = l0*int64(1000000) + int64(19000000000000)
						v67 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v67)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = l1
						v71 = base.I64_div_u_s(v65, int64(1000000))
						v72 = base.I32_wrap_i64(v71)
						v73 = int32(10000)
						v74 = base.I32_div_s(v72, v73)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74
						v79 = base.I32_wrap_i64(v71*int64(4293967296) + v65)
						v81 = base.I32_div_s(v79, v73)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v81
						v85 = v72 - v74*v73
						v87 = int32(100)
						v88 = base.I32_div_s(base.I32_extend16_s(v85), v87)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = base.I32_extend16_s(v88)
						v93 = v79 - v81*v73
						v96 = base.I32_div_s(base.I32_extend16_s(v93), v87)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = base.I32_extend16_s(v96)
						v101 = v85 - v88*v87
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = base.I32_extend16_s(v101)
						v106 = v93 - v96*v87
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = base.I32_extend16_s(v106)
						if base.Ui32(int32(9999)) < base.Ui32(v74) {
							v214 = int64(0)
							if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
								v243 = int64(-1)
								return v243
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
								return int64(-1)
							}
						} else {
							if base.Ui32(int32(12)) < base.Ui32(v88&int32(65535)) {
								v214 = int64(0)
								if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
									v243 = int64(-1)
									return v243
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
									return int64(-1)
								}
							} else {
								if base.Ui32(int32(31)) < base.Ui32(v101&int32(65535)) {
									v214 = int64(0)
									if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
										v243 = int64(-1)
										return v243
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
										return int64(-1)
									}
								} else {
									if base.Ui32(int32(23)) < base.Ui32(v81) {
										v214 = int64(0)
										if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
											v243 = int64(-1)
											return v243
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
											return int64(-1)
										}
									} else {
										if base.Ui32(int32(59)) < base.Ui32(v96&int32(65535)) {
											v214 = int64(0)
											if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
												v243 = int64(-1)
												return v243
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
												return int64(-1)
											}
										} else {
											if base.Ui32(int32(999999)) < base.Ui32(l1) {
												v214 = int64(0)
												if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
													v243 = int64(-1)
													return v243
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
													return int64(-1)
												}
											} else {
												if base.Ui32(int32(59)) < base.Ui32(v106&int32(65535)) {
													v214 = int64(0)
													if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
														v243 = int64(-1)
														return v243
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
														return int64(-1)
													}
												} else {
													v131 = int32(0)
													v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
													if v139 == int32(2) {
														v201 = v131
													} else {
														if base.B2i32(l1 != v131)|base.B2i32(v65 != int64(0)) != 0 {
															if l3&int64(8388608) != int64(0) {
																v146 = int32(2)
																v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																if v147 == int32(0) {
																	v193 = v146
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																	v201 = int32(1)
																} else {
																	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																	if v150 == int32(0) {
																		v193 = v146
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																		v201 = int32(1)
																	} else {
																		v154 = int32(2)
																		v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
																		if v155 != 0 {
																			v193 = v154
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																			v201 = int32(1)
																		} else {
																			if l3&int64(33554432) != int64(0) {
																				v201 = v131
																			} else {
																				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																				if v160 == int32(0) {
																					v201 = v131
																				} else {
																					v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																					v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																					if base.Ui32(v163) <= base.Ui32(v166) {
																						v201 = v131
																					} else {
																						if v160 != int32(2) {
																							v193 = v154
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																							v201 = int32(1)
																						} else {
																							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																							if v170&int32(3) != 0 {
																								v193 = v154
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																								v201 = int32(1)
																							} else {
																								v174 = base.I32_rem_u_s(v170, int32(100))
																								if v174 == int32(0) {
																									v178 = base.I32_rem_u_s(v170, int32(400))
																									if v163 != int32(29) {
																										v193 = v154
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																										v201 = int32(1)
																									} else {
																										if v170 == int32(0) {
																											v193 = v154
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																											v201 = int32(1)
																										} else {
																											if v178 != 0 {
																												v193 = v154
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																												v201 = int32(1)
																											} else {
																												v201 = v131
																											}
																										}
																									}
																								} else {
																									if v163 != int32(29) {
																										v193 = v154
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																										v201 = int32(1)
																									} else {
																										v201 = v131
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
															} else {
																v154 = int32(2)
																v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
																if v155 != 0 {
																	v193 = v154
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																	v201 = int32(1)
																} else {
																	if l3&int64(33554432) != int64(0) {
																		v201 = v131
																	} else {
																		v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																		if v160 == int32(0) {
																			v201 = v131
																		} else {
																			v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																			v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																			if base.Ui32(v163) <= base.Ui32(v166) {
																				v201 = v131
																			} else {
																				if v160 != int32(2) {
																					v193 = v154
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																					v201 = int32(1)
																				} else {
																					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																					if v170&int32(3) != 0 {
																						v193 = v154
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																						v201 = int32(1)
																					} else {
																						v174 = base.I32_rem_u_s(v170, int32(100))
																						if v174 == int32(0) {
																							v178 = base.I32_rem_u_s(v170, int32(400))
																							if v163 != int32(29) {
																								v193 = v154
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																								v201 = int32(1)
																							} else {
																								if v170 == int32(0) {
																									v193 = v154
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																									v201 = int32(1)
																								} else {
																									if v178 != 0 {
																										v193 = v154
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																										v201 = int32(1)
																									} else {
																										v201 = v131
																									}
																								}
																							}
																						} else {
																							if v163 != int32(29) {
																								v193 = v154
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																								v201 = int32(1)
																							} else {
																								v201 = v131
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														} else {
															if l3&int64(16777216) == int64(0) {
																v201 = v131
															} else {
																v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																v193 = v189 | int32(8)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																v201 = int32(1)
															}
														}
													}
													if v201 != 0 {
														v214 = int64(0)
														if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
															v243 = int64(-1)
															return v243
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
															return int64(-1)
														}
													} else {
														if l1 == int32(0) {
															return v65
														} else {
															v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
															if v206 != 0 {
																return v65
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(16)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(0)
																return v65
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
					} else {
						if base.Ui64(l0) < base.Ui64(int64(10000101)) {
							v225 = v6
							v226, v226__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l2, int32(16), v226, v226__h)
							base.Simd_p_v128_store(m, l2, int32(0), v13, v13__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v225
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
							v243 = int64(-1)
							return v243
						} else {
							if base.Ui64(l0) <= base.Ui64(int64(99991231)) {
								v65 = l0 * int64(1000000)
								v67 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v67)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = l1
								v71 = base.I64_div_u_s(v65, int64(1000000))
								v72 = base.I32_wrap_i64(v71)
								v73 = int32(10000)
								v74 = base.I32_div_s(v72, v73)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74
								v79 = base.I32_wrap_i64(v71*int64(4293967296) + v65)
								v81 = base.I32_div_s(v79, v73)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v81
								v85 = v72 - v74*v73
								v87 = int32(100)
								v88 = base.I32_div_s(base.I32_extend16_s(v85), v87)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = base.I32_extend16_s(v88)
								v93 = v79 - v81*v73
								v96 = base.I32_div_s(base.I32_extend16_s(v93), v87)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = base.I32_extend16_s(v96)
								v101 = v85 - v88*v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = base.I32_extend16_s(v101)
								v106 = v93 - v96*v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = base.I32_extend16_s(v106)
								if base.Ui32(int32(9999)) < base.Ui32(v74) {
									v214 = int64(0)
									if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
										v243 = int64(-1)
										return v243
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
										return int64(-1)
									}
								} else {
									if base.Ui32(int32(12)) < base.Ui32(v88&int32(65535)) {
										v214 = int64(0)
										if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
											v243 = int64(-1)
											return v243
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
											return int64(-1)
										}
									} else {
										if base.Ui32(int32(31)) < base.Ui32(v101&int32(65535)) {
											v214 = int64(0)
											if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
												v243 = int64(-1)
												return v243
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
												return int64(-1)
											}
										} else {
											if base.Ui32(int32(23)) < base.Ui32(v81) {
												v214 = int64(0)
												if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
													v243 = int64(-1)
													return v243
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
													return int64(-1)
												}
											} else {
												if base.Ui32(int32(59)) < base.Ui32(v96&int32(65535)) {
													v214 = int64(0)
													if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
														v243 = int64(-1)
														return v243
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
														return int64(-1)
													}
												} else {
													if base.Ui32(int32(999999)) < base.Ui32(l1) {
														v214 = int64(0)
														if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
															v243 = int64(-1)
															return v243
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
															return int64(-1)
														}
													} else {
														if base.Ui32(int32(59)) < base.Ui32(v106&int32(65535)) {
															v214 = int64(0)
															if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																v243 = int64(-1)
																return v243
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																return int64(-1)
															}
														} else {
															v131 = int32(0)
															v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
															if v139 == int32(2) {
																v201 = v131
															} else {
																if base.B2i32(l1 != v131)|base.B2i32(v65 != int64(0)) != 0 {
																	if l3&int64(8388608) != int64(0) {
																		v146 = int32(2)
																		v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																		if v147 == int32(0) {
																			v193 = v146
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																			v201 = int32(1)
																		} else {
																			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																			if v150 == int32(0) {
																				v193 = v146
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																				v201 = int32(1)
																			} else {
																				v154 = int32(2)
																				v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
																				if v155 != 0 {
																					v193 = v154
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																					v201 = int32(1)
																				} else {
																					if l3&int64(33554432) != int64(0) {
																						v201 = v131
																					} else {
																						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																						if v160 == int32(0) {
																							v201 = v131
																						} else {
																							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																							v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																							if base.Ui32(v163) <= base.Ui32(v166) {
																								v201 = v131
																							} else {
																								if v160 != int32(2) {
																									v193 = v154
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																									v201 = int32(1)
																								} else {
																									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																									if v170&int32(3) != 0 {
																										v193 = v154
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																										v201 = int32(1)
																									} else {
																										v174 = base.I32_rem_u_s(v170, int32(100))
																										if v174 == int32(0) {
																											v178 = base.I32_rem_u_s(v170, int32(400))
																											if v163 != int32(29) {
																												v193 = v154
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																												v201 = int32(1)
																											} else {
																												if v170 == int32(0) {
																													v193 = v154
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																													v201 = int32(1)
																												} else {
																													if v178 != 0 {
																														v193 = v154
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																														v201 = int32(1)
																													} else {
																														v201 = v131
																													}
																												}
																											}
																										} else {
																											if v163 != int32(29) {
																												v193 = v154
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																												v201 = int32(1)
																											} else {
																												v201 = v131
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
																	} else {
																		v154 = int32(2)
																		v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
																		if v155 != 0 {
																			v193 = v154
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																			v201 = int32(1)
																		} else {
																			if l3&int64(33554432) != int64(0) {
																				v201 = v131
																			} else {
																				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																				if v160 == int32(0) {
																					v201 = v131
																				} else {
																					v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																					v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																					if base.Ui32(v163) <= base.Ui32(v166) {
																						v201 = v131
																					} else {
																						if v160 != int32(2) {
																							v193 = v154
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																							v201 = int32(1)
																						} else {
																							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																							if v170&int32(3) != 0 {
																								v193 = v154
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																								v201 = int32(1)
																							} else {
																								v174 = base.I32_rem_u_s(v170, int32(100))
																								if v174 == int32(0) {
																									v178 = base.I32_rem_u_s(v170, int32(400))
																									if v163 != int32(29) {
																										v193 = v154
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																										v201 = int32(1)
																									} else {
																										if v170 == int32(0) {
																											v193 = v154
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																											v201 = int32(1)
																										} else {
																											if v178 != 0 {
																												v193 = v154
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																												v201 = int32(1)
																											} else {
																												v201 = v131
																											}
																										}
																									}
																								} else {
																									if v163 != int32(29) {
																										v193 = v154
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																										v201 = int32(1)
																									} else {
																										v201 = v131
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	if l3&int64(16777216) == int64(0) {
																		v201 = v131
																	} else {
																		v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																		v193 = v189 | int32(8)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																		v201 = int32(1)
																	}
																}
															}
															if v201 != 0 {
																v214 = int64(0)
																if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																	v243 = int64(-1)
																	return v243
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																	return int64(-1)
																}
															} else {
																if l1 == int32(0) {
																	return v65
																} else {
																	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
																	if v206 != 0 {
																		return v65
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(16)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(0)
																		return v65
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
							} else {
								if base.Ui64(l0) < base.Ui64(int64(101000000)) {
									v225 = v6
									v226, v226__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l2, int32(16), v226, v226__h)
									base.Simd_p_v128_store(m, l2, int32(0), v13, v13__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v225
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
									v243 = int64(-1)
									return v243
								} else {
									v51 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v51
									if base.Ui64(l0) <= base.Ui64(int64(691231235959)) {
										v65 = l0 + int64(20000000000000)
										v67 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v67)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = l1
										v71 = base.I64_div_u_s(v65, int64(1000000))
										v72 = base.I32_wrap_i64(v71)
										v73 = int32(10000)
										v74 = base.I32_div_s(v72, v73)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74
										v79 = base.I32_wrap_i64(v71*int64(4293967296) + v65)
										v81 = base.I32_div_s(v79, v73)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v81
										v85 = v72 - v74*v73
										v87 = int32(100)
										v88 = base.I32_div_s(base.I32_extend16_s(v85), v87)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = base.I32_extend16_s(v88)
										v93 = v79 - v81*v73
										v96 = base.I32_div_s(base.I32_extend16_s(v93), v87)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = base.I32_extend16_s(v96)
										v101 = v85 - v88*v87
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = base.I32_extend16_s(v101)
										v106 = v93 - v96*v87
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = base.I32_extend16_s(v106)
										if base.Ui32(int32(9999)) < base.Ui32(v74) {
											v214 = int64(0)
											if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
												v243 = int64(-1)
												return v243
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
												return int64(-1)
											}
										} else {
											if base.Ui32(int32(12)) < base.Ui32(v88&int32(65535)) {
												v214 = int64(0)
												if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
													v243 = int64(-1)
													return v243
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
													return int64(-1)
												}
											} else {
												if base.Ui32(int32(31)) < base.Ui32(v101&int32(65535)) {
													v214 = int64(0)
													if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
														v243 = int64(-1)
														return v243
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
														return int64(-1)
													}
												} else {
													if base.Ui32(int32(23)) < base.Ui32(v81) {
														v214 = int64(0)
														if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
															v243 = int64(-1)
															return v243
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
															return int64(-1)
														}
													} else {
														if base.Ui32(int32(59)) < base.Ui32(v96&int32(65535)) {
															v214 = int64(0)
															if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																v243 = int64(-1)
																return v243
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																return int64(-1)
															}
														} else {
															if base.Ui32(int32(999999)) < base.Ui32(l1) {
																v214 = int64(0)
																if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																	v243 = int64(-1)
																	return v243
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																	return int64(-1)
																}
															} else {
																if base.Ui32(int32(59)) < base.Ui32(v106&int32(65535)) {
																	v214 = int64(0)
																	if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																		v243 = int64(-1)
																		return v243
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																		return int64(-1)
																	}
																} else {
																	v131 = int32(0)
																	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
																	if v139 == int32(2) {
																		v201 = v131
																	} else {
																		if base.B2i32(l1 != v131)|base.B2i32(v65 != int64(0)) != 0 {
																			if l3&int64(8388608) != int64(0) {
																				v146 = int32(2)
																				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																				if v147 == int32(0) {
																					v193 = v146
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																					v201 = int32(1)
																				} else {
																					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																					if v150 == int32(0) {
																						v193 = v146
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																						v201 = int32(1)
																					} else {
																						v154 = int32(2)
																						v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
																						if v155 != 0 {
																							v193 = v154
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																							v201 = int32(1)
																						} else {
																							if l3&int64(33554432) != int64(0) {
																								v201 = v131
																							} else {
																								v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																								if v160 == int32(0) {
																									v201 = v131
																								} else {
																									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																									v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																									if base.Ui32(v163) <= base.Ui32(v166) {
																										v201 = v131
																									} else {
																										if v160 != int32(2) {
																											v193 = v154
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																											v201 = int32(1)
																										} else {
																											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																											if v170&int32(3) != 0 {
																												v193 = v154
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																												v201 = int32(1)
																											} else {
																												v174 = base.I32_rem_u_s(v170, int32(100))
																												if v174 == int32(0) {
																													v178 = base.I32_rem_u_s(v170, int32(400))
																													if v163 != int32(29) {
																														v193 = v154
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																														v201 = int32(1)
																													} else {
																														if v170 == int32(0) {
																															v193 = v154
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																															v201 = int32(1)
																														} else {
																															if v178 != 0 {
																																v193 = v154
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																																v201 = int32(1)
																															} else {
																																v201 = v131
																															}
																														}
																													}
																												} else {
																													if v163 != int32(29) {
																														v193 = v154
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																														v201 = int32(1)
																													} else {
																														v201 = v131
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
																			} else {
																				v154 = int32(2)
																				v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
																				if v155 != 0 {
																					v193 = v154
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																					v201 = int32(1)
																				} else {
																					if l3&int64(33554432) != int64(0) {
																						v201 = v131
																					} else {
																						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																						if v160 == int32(0) {
																							v201 = v131
																						} else {
																							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																							v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																							if base.Ui32(v163) <= base.Ui32(v166) {
																								v201 = v131
																							} else {
																								if v160 != int32(2) {
																									v193 = v154
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																									v201 = int32(1)
																								} else {
																									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																									if v170&int32(3) != 0 {
																										v193 = v154
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																										v201 = int32(1)
																									} else {
																										v174 = base.I32_rem_u_s(v170, int32(100))
																										if v174 == int32(0) {
																											v178 = base.I32_rem_u_s(v170, int32(400))
																											if v163 != int32(29) {
																												v193 = v154
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																												v201 = int32(1)
																											} else {
																												if v170 == int32(0) {
																													v193 = v154
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																													v201 = int32(1)
																												} else {
																													if v178 != 0 {
																														v193 = v154
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																														v201 = int32(1)
																													} else {
																														v201 = v131
																													}
																												}
																											}
																										} else {
																											if v163 != int32(29) {
																												v193 = v154
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																												v201 = int32(1)
																											} else {
																												v201 = v131
																											}
																										}
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			if l3&int64(16777216) == int64(0) {
																				v201 = v131
																			} else {
																				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																				v193 = v189 | int32(8)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																				v201 = int32(1)
																			}
																		}
																	}
																	if v201 != 0 {
																		v214 = int64(0)
																		if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																			v243 = int64(-1)
																			return v243
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																			return int64(-1)
																		}
																	} else {
																		if l1 == int32(0) {
																			return v65
																		} else {
																			v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
																			if v206 != 0 {
																				return v65
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(16)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(0)
																				return v65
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
									} else {
										if base.Ui64(l0) < base.Ui64(int64(700101000000)) {
											v225 = v51
											v226, v226__h = 0x0, 0x0
											base.Simd_p_v128_store(m, l2, int32(16), v226, v226__h)
											base.Simd_p_v128_store(m, l2, int32(0), v13, v13__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v225
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
											v243 = int64(-1)
											return v243
										} else {
											if base.Ui64(l0) < base.Ui64(int64(991231235960)) {
												v64 = l0 + int64(19000000000000)
											} else {
												v64 = l0
											}
											v65 = v64
											v67 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v67)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = l1
											v71 = base.I64_div_u_s(v65, int64(1000000))
											v72 = base.I32_wrap_i64(v71)
											v73 = int32(10000)
											v74 = base.I32_div_s(v72, v73)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74
											v79 = base.I32_wrap_i64(v71*int64(4293967296) + v65)
											v81 = base.I32_div_s(v79, v73)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v81
											v85 = v72 - v74*v73
											v87 = int32(100)
											v88 = base.I32_div_s(base.I32_extend16_s(v85), v87)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = base.I32_extend16_s(v88)
											v93 = v79 - v81*v73
											v96 = base.I32_div_s(base.I32_extend16_s(v93), v87)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = base.I32_extend16_s(v96)
											v101 = v85 - v88*v87
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = base.I32_extend16_s(v101)
											v106 = v93 - v96*v87
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = base.I32_extend16_s(v106)
											if base.Ui32(int32(9999)) < base.Ui32(v74) {
												v214 = int64(0)
												if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
													v243 = int64(-1)
													return v243
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
													return int64(-1)
												}
											} else {
												if base.Ui32(int32(12)) < base.Ui32(v88&int32(65535)) {
													v214 = int64(0)
													if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
														v243 = int64(-1)
														return v243
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
														return int64(-1)
													}
												} else {
													if base.Ui32(int32(31)) < base.Ui32(v101&int32(65535)) {
														v214 = int64(0)
														if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
															v243 = int64(-1)
															return v243
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
															return int64(-1)
														}
													} else {
														if base.Ui32(int32(23)) < base.Ui32(v81) {
															v214 = int64(0)
															if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																v243 = int64(-1)
																return v243
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																return int64(-1)
															}
														} else {
															if base.Ui32(int32(59)) < base.Ui32(v96&int32(65535)) {
																v214 = int64(0)
																if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																	v243 = int64(-1)
																	return v243
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																	return int64(-1)
																}
															} else {
																if base.Ui32(int32(999999)) < base.Ui32(l1) {
																	v214 = int64(0)
																	if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																		v243 = int64(-1)
																		return v243
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																		return int64(-1)
																	}
																} else {
																	if base.Ui32(int32(59)) < base.Ui32(v106&int32(65535)) {
																		v214 = int64(0)
																		if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																			v243 = int64(-1)
																			return v243
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																			return int64(-1)
																		}
																	} else {
																		v131 = int32(0)
																		v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
																		if v139 == int32(2) {
																			v201 = v131
																		} else {
																			if base.B2i32(l1 != v131)|base.B2i32(v65 != int64(0)) != 0 {
																				if l3&int64(8388608) != int64(0) {
																					v146 = int32(2)
																					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																					if v147 == int32(0) {
																						v193 = v146
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																						v201 = int32(1)
																					} else {
																						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																						if v150 == int32(0) {
																							v193 = v146
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																							v201 = int32(1)
																						} else {
																							v154 = int32(2)
																							v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
																							if v155 != 0 {
																								v193 = v154
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																								v201 = int32(1)
																							} else {
																								if l3&int64(33554432) != int64(0) {
																									v201 = v131
																								} else {
																									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																									if v160 == int32(0) {
																										v201 = v131
																									} else {
																										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																										v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																										if base.Ui32(v163) <= base.Ui32(v166) {
																											v201 = v131
																										} else {
																											if v160 != int32(2) {
																												v193 = v154
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																												v201 = int32(1)
																											} else {
																												v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																												if v170&int32(3) != 0 {
																													v193 = v154
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																													v201 = int32(1)
																												} else {
																													v174 = base.I32_rem_u_s(v170, int32(100))
																													if v174 == int32(0) {
																														v178 = base.I32_rem_u_s(v170, int32(400))
																														if v163 != int32(29) {
																															v193 = v154
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																															v201 = int32(1)
																														} else {
																															if v170 == int32(0) {
																																v193 = v154
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																																v201 = int32(1)
																															} else {
																																if v178 != 0 {
																																	v193 = v154
																																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																																	v201 = int32(1)
																																} else {
																																	v201 = v131
																																}
																															}
																														}
																													} else {
																														if v163 != int32(29) {
																															v193 = v154
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																															v201 = int32(1)
																														} else {
																															v201 = v131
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
																				} else {
																					v154 = int32(2)
																					v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
																					if v155 != 0 {
																						v193 = v154
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																						v201 = int32(1)
																					} else {
																						if l3&int64(33554432) != int64(0) {
																							v201 = v131
																						} else {
																							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																							if v160 == int32(0) {
																								v201 = v131
																							} else {
																								v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																								v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(18548351))), 0, 1))))
																								if base.Ui32(v163) <= base.Ui32(v166) {
																									v201 = v131
																								} else {
																									if v160 != int32(2) {
																										v193 = v154
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																										v201 = int32(1)
																									} else {
																										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																										if v170&int32(3) != 0 {
																											v193 = v154
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																											v201 = int32(1)
																										} else {
																											v174 = base.I32_rem_u_s(v170, int32(100))
																											if v174 == int32(0) {
																												v178 = base.I32_rem_u_s(v170, int32(400))
																												if v163 != int32(29) {
																													v193 = v154
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																													v201 = int32(1)
																												} else {
																													if v170 == int32(0) {
																														v193 = v154
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																														v201 = int32(1)
																													} else {
																														if v178 != 0 {
																															v193 = v154
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																															v201 = int32(1)
																														} else {
																															v201 = v131
																														}
																													}
																												}
																											} else {
																												if v163 != int32(29) {
																													v193 = v154
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																													v201 = int32(1)
																												} else {
																													v201 = v131
																												}
																											}
																										}
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				if l3&int64(16777216) == int64(0) {
																					v201 = v131
																				} else {
																					v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																					v193 = v189 | int32(8)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v193
																					v201 = int32(1)
																				}
																			}
																		}
																		if v201 != 0 {
																			v214 = int64(0)
																			if base.B2i32(v65 == v214)&base.B2i32(l3&int64(16777216) != v214) != 0 {
																				v243 = int64(-1)
																				return v243
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
																				return int64(-1)
																			}
																		} else {
																			if l1 == int32(0) {
																				return v65
																			} else {
																				v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
																				if v206 != 0 {
																					return v65
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(16)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(0)
																					return v65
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
		}
	}
}
func F_number_to_time_only(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v7 int32
	_ = v7
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	v1 = l0
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 1))) = uint8(v1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = l2
	v21 = int64(100)
	v22 = base.I64_div_u_s(l1, v21)
	v24 = base.I64_rem_u_s(v22, v21)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = uint32(v24)
	v27 = base.I64_div_u_s(l1, int64(10000))
	v28 = base.I32_wrap_i64(v27)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v28
	v32 = l1 - v22*v21
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4))) = uint32(v32)
	v34 = int32(-1)
	v35 = int32(1)
	if base.Ui64(int64(59)) < base.Ui64(v24) {
		v50 = v34
		v51 = v35
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v51
		v53 = v50
	} else {
		if base.Ui64(int64(59)) < base.Ui64(v32) {
			v50 = v34
			v51 = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v51
			v53 = v50
		} else {
			if base.Ui32(int32(999998)) < base.Ui32(l2) {
				v50 = v34
				v51 = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v51
				v53 = v50
			} else {
				v42 = int32(0)
				if base.Ui32(v28) <= base.Ui32(l3) {
					v53 = v42
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = int32(999999)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8))) = int64(253403070523)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = l3
					v50 = v42
					v51 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v51
					v53 = v50
				}
			}
		}
	}
	return v53
}
