package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_X509NameHash(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(80)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 76, 4))) = v2
	if l0 == v2 {
		v41 = v2
		m.G0 = v6 + int32(80)
		return v41
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v12 == int32(0) {
			v41 = v2
			m.G0 = v6 + int32(80)
			return v41
		} else {
			v17 = F_wolfSSL_i2d_X509_NAME_canon(m, l0, v6+int32(76))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				if int32(0) < v17 {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 76, 4)))
					if v23 != 0 {
						v30 = F_wc_Hash_ex(m, int32(4), v23, v17, v6, int32(64), int32(0), int32(-2))
						mBase = m.M
						if v30 != int32(-232) {
							if v30 == int32(0) {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
								v37 = v35
							} else {
								v37 = int32(0)
							}
						} else {
							v37 = int32(0)
						}
						F_wolfSSL_Free(m, v23)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							v41 = v37
							m.G0 = v6 + int32(80)
							return v41
						}
					} else {
						v41 = int32(0)
						m.G0 = v6 + int32(80)
						return v41
					}
				} else {
					v41 = int32(0)
					m.G0 = v6 + int32(80)
					return v41
				}
			}
		}
	}
}
func F_X509StoreLoadFile(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(1056)
	m.G0 = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1048, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1044, 4))) = v3
	v23 = F_wolfssl_read_file_static(m, l1, v8+int32(4), v8+int32(1052))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if v183 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L2:
	;
	return int32(0)
L3:
	;
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v180 = v27
	v181 = v3
	goto L1
L5:
	;
	goto L6
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1052, 4)))
	v31 = v8 + int32(1048)
	v33 = v8 + int32(1044)
	switch int32(5) {
	case 0, 6, 17, 42:
		goto L23
	case 1, 13:
		goto L17
	default:
		v131 = int32(-173)
		goto L8
	case 3:
		goto L21
	case 5:
		goto L22
	case 7, 12:
		goto L19
	case 14, 16:
		goto L15
	case 15:
		goto L14
	case 18, 19:
		goto L16
	case 22, 25:
		goto L13
	case 23:
		goto L12
	case 26:
		goto L20
	case 41:
		goto L18
	case 44:
		goto L11
	}
L7:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v131 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L8:
	;
	goto L7
L9:
	;
	v131 = v130
	goto L8
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v128
	v130 = v127
	goto L9
L11:
	;
	if v31 != 0 {
		goto L72
	} else {
		goto L73
	}
L12:
	;
	if v31 != 0 {
		goto L68
	} else {
		goto L69
	}
L13:
	;
	if v31 != 0 {
		goto L64
	} else {
		goto L65
	}
L14:
	;
	if v31 != 0 {
		goto L60
	} else {
		goto L61
	}
L15:
	;
	if v31 != 0 {
		goto L56
	} else {
		goto L57
	}
L16:
	;
	if v31 != 0 {
		goto L52
	} else {
		goto L53
	}
L17:
	;
	if v31 != 0 {
		goto L48
	} else {
		goto L49
	}
L18:
	;
	if v31 != 0 {
		goto L44
	} else {
		goto L45
	}
L19:
	;
	if v31 != 0 {
		goto L40
	} else {
		goto L41
	}
L20:
	;
	if v31 != 0 {
		goto L36
	} else {
		goto L37
	}
L21:
	;
	if v31 != 0 {
		goto L32
	} else {
		goto L33
	}
L22:
	;
	if v31 != 0 {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	if v31 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15938736)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v38 = int32(0)
	if v33 == v38 {
		v130 = v38
		goto L9
	} else {
		goto L27
	}
L27:
	;
	v127 = v38
	v128 = int32(15938768)
	goto L10
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15938800)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v45 = int32(0)
	if v33 == v45 {
		v130 = v45
		goto L9
	} else {
		goto L31
	}
L31:
	;
	v127 = v45
	v128 = int32(15938832)
	goto L10
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15938864)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v52 = int32(0)
	if v33 == v52 {
		v130 = v52
		goto L9
	} else {
		goto L35
	}
L35:
	;
	v127 = v52
	v128 = int32(15938896)
	goto L10
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15938928)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v59 = int32(0)
	if v33 == v59 {
		v130 = v59
		goto L9
	} else {
		goto L39
	}
L39:
	;
	v127 = v59
	v128 = int32(15938976)
	goto L10
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15939024)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v66 = int32(0)
	if v33 == v66 {
		v130 = v66
		goto L9
	} else {
		goto L43
	}
L43:
	;
	v127 = v66
	v128 = int32(15939056)
	goto L10
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15939088)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v73 = int32(0)
	if v33 == v73 {
		v130 = v73
		goto L9
	} else {
		goto L47
	}
L47:
	;
	v127 = v73
	v128 = int32(15939120)
	goto L10
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15939152)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v80 = int32(0)
	if v33 == v80 {
		v130 = v80
		goto L9
	} else {
		goto L51
	}
L51:
	;
	v127 = v80
	v128 = int32(15939184)
	goto L10
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15939216)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v87 = int32(0)
	if v33 == v87 {
		v130 = v87
		goto L9
	} else {
		goto L55
	}
L55:
	;
	v127 = v87
	v128 = int32(15939264)
	goto L10
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15939296)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v94 = int32(0)
	if v33 == v94 {
		v130 = v94
		goto L9
	} else {
		goto L59
	}
L59:
	;
	v127 = v94
	v128 = int32(15939328)
	goto L10
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15939360)
	goto L62
L61:
	;
	goto L62
L62:
	;
	v101 = int32(0)
	if v33 == v101 {
		v130 = v101
		goto L9
	} else {
		goto L63
	}
L63:
	;
	v127 = v101
	v128 = int32(15939392)
	goto L10
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15939424)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v108 = int32(0)
	if v33 == v108 {
		v130 = v108
		goto L9
	} else {
		goto L67
	}
L67:
	;
	v127 = v108
	v128 = int32(15939456)
	goto L10
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15939488)
	goto L70
L69:
	;
	goto L70
L70:
	;
	v115 = int32(0)
	if v33 == v115 {
		v130 = v115
		goto L9
	} else {
		goto L71
	}
L71:
	;
	v127 = v115
	v128 = int32(15939536)
	goto L10
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(15939584)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v122 = int32(0)
	if v33 == v122 {
		v130 = v122
		goto L9
	} else {
		goto L75
	}
L75:
	;
	v127 = v122
	v128 = int32(15939632)
	goto L10
L76:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 48, 4)))
	v178 = F_BufferLoadCRL(m, v175, v132, v28, int32(1), int32(0))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L2
	} else {
		goto L95
	}
L77:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1048, 4)))
	v138 = F_strlen(m, v135)
	mBase = m.M
	if v138 == int32(0) {
		v166 = v132
		goto L81
	} else {
		goto L82
	}
L78:
	;
	goto L79
L79:
	;
	v172 = F_X509StoreLoadCertBuffer(m, l0, v132, v28, int32(1))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L2
	} else {
		goto L94
	}
L80:
	;
	if v166 != 0 {
		goto L76
	} else {
		goto L93
	}
L81:
	;
	goto L80
L82:
	;
	if base.Ui32(v28) < base.Ui32(v138) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v166 = int32(0)
	goto L81
L84:
	;
	v142 = v132
	v144 = v28
	goto L85
L85:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	if v147 == int32(0) {
		goto L83
	} else {
		goto L87
	}
L86:
	;
	goto L83
L87:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if v150 == v147 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v152 = F_memcmp(m, v142, v135, v138)
	mBase = m.M
	if v152 == int32(0) {
		v166 = v142
		goto L81
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v155 = int32(1)
	v158 = v144 - v155
	if base.Ui32(v138) <= base.Ui32(v158) {
		v142 = v142 + v155
		v144 = v158
		goto L85
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	goto L86
L93:
	;
	goto L79
L94:
	;
	v180 = v132
	v181 = v172
	goto L1
L95:
	;
	v180 = v132
	v181 = v178
	goto L1
L96:
	;
	m.G0 = v8 + int32(1056)
	return v181
L97:
	;
	if v180 == int32(0) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	F_wolfSSL_Free(m, v180)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L2
	} else {
		goto L99
	}
L99:
	;
	goto L96
}
func F_X509StoreVerifyCert(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int64
	_ = v56
	var v61 int32
	_ = v61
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v7 == v2 {
		v124 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v124
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
	if v10 == int32(0) {
		v124 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = int32(-173)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v15 == int32(0) {
		v82 = v13
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v87 != 0 {
		goto L29
	} else {
		goto L30
	}
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v18 == int32(0) {
		v82 = v13
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	if v21 <= int32(0) {
		v82 = v13
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v26 = F_CM_VerifyBuffer_ex(m, v15, v18, v21, int32(2), int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.B2i32(v26 != int32(1))&base.B2i32(base.Ui32(int32(2)) <= base.Ui32(v26+int32(151))) != 0 {
		v82 = v26
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v38 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v41 == int32(0) {
		v82 = v26
		goto L4
	} else {
		goto L14
	}
L12:
	;
	v47 = v38
	goto L13
L13:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4)))
	if v48&int32(2097152) != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
	if v44 == int32(0) {
		v82 = v26
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v47 = v44
	goto L13
L16:
	;
	v82 = int32(1)
	goto L4
L17:
	;
	goto L18
L18:
	;
	if v48&int32(2) == int32(0) {
		v82 = v26
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8)))
	if v56 == int64(0) {
		v82 = v26
		goto L4
	} else {
		goto L20
	}
L20:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100, 1))))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 96, 4)))
	v64 = F_wc_ValidateDateWithTime(m, v30-int32(-64), v61, int32(1), v56, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L21
	}
L21:
	;
	if v64 <= int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v82 = int32(-151)
	goto L4
L23:
	;
	goto L24
L24:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 60, 1))))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 4)))
	v77 = F_wc_ValidateDateWithTime(m, v30+int32(24), v74, int32(0), v56, v76)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L8
	} else {
		goto L25
	}
L25:
	;
	if v77 <= int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v81 = int32(-150)
	goto L28
L27:
	;
	v81 = int32(1)
	goto L28
L28:
	;
	v82 = v81
	goto L4
L29:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v90 = v88
	goto L31
L30:
	;
	v90 = int32(0)
	goto L31
L31:
	;
	if v82 <= int32(-239) {
		goto L40
	} else {
		goto L41
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v90
	v124 = v82
	goto L1
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(18)
	goto L32
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v118
	goto L32
L35:
	;
	v118 = v82
	goto L34
L36:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v82) {
		goto L35
	} else {
		goto L49
	}
L37:
	;
	if v82 == int32(-275) {
		goto L33
	} else {
		goto L48
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(3)
	goto L32
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(23)
	goto L32
L40:
	;
	switch v82 + int32(362) {
	case 0:
		goto L38
	case 1:
		goto L39
	default:
		goto L37
	}
L41:
	;
	goto L42
L42:
	;
	switch v82 + int32(238) {
	case 0, 1:
		goto L45
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 51, 52, 53, 54, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 84, 85:
		goto L35
	case 50:
		goto L46
	case 59:
		goto L43
	case 81, 82, 83, 86:
		goto L44
	case 87:
		goto L47
	case 88:
		v118 = int32(9)
		goto L34
	default:
		goto L36
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(12)
	goto L32
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(7)
	goto L32
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(25)
	goto L32
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(20)
	goto L32
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(10)
	goto L32
L48:
	;
	goto L35
L49:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v116 != 0 {
		v124 = v82
		goto L1
	} else {
		goto L50
	}
L50:
	;
	goto L32
}
