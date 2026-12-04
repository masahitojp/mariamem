package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SSL_CtxResourceFree(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F_wolfSSL_Free(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v12 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return
L5:
	;
	goto L3
L6:
	;
	F_wolfSSL_Free(m, v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v17 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L8
L10:
	;
	F_wolfSSL_Free(m, v17)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v22 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L12
L14:
	;
	F_wolfSSL_Free(m, v22)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v25
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v29 == v25 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	F_FreeDer(m, l0+int32(88))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L45
	}
L19:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v32 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v36 = base.AtomicFence(m)
	if v32&int32(3) == int32(0) {
		v85 = v35
		v86 = v32
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v85) {
		goto L36
	} else {
		goto L37
	}
L22:
	;
	if v35 == int32(0) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v43)
	v45 = int32(1)
	v46 = v35 - v45
	v48 = v32 + v45
	if v48&int32(3) == v43 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v85 = v46
	v86 = v48
	goto L21
L25:
	;
	goto L26
L26:
	;
	if v46 == int32(0) {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v55)
	v57 = int32(2)
	v58 = v35 - v57
	v60 = v32 + v57
	if v60&int32(3) == v55 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v85 = v58
	v86 = v60
	goto L21
L29:
	;
	goto L30
L30:
	;
	if v58 == int32(0) {
		goto L18
	} else {
		goto L31
	}
L31:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 1))) = uint8(v67)
	v69 = int32(3)
	v70 = v35 - v69
	v72 = v32 + v69
	if v72&v69 == v67 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v85 = v70
	v86 = v72
	goto L21
L33:
	;
	goto L34
L34:
	;
	if v70 == int32(0) {
		goto L18
	} else {
		goto L35
	}
L35:
	;
	v79 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 3, 1))) = uint8(v79)
	v81 = int32(4)
	v85 = v35 - v81
	v86 = v32 + v81
	goto L21
L36:
	;
	v92 = v85 & int32(-4)
	if v92 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v98 = v85
	v99 = v86
	goto L38
L38:
	;
	if v98 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	base.MemoryFill(m, v86, int32(0), v92)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v98 = v85 & int32(3)
	v99 = v86 + v92
	goto L38
L42:
	;
	v107 = base.AtomicFence(m)
	goto L18
L43:
	;
	if v98 == int32(0) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	base.MemoryFill(m, v99, int32(0), v98)
	goto L42
L45:
	;
	F_FreeDer(m, l0+int32(52))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L4
	} else {
		goto L46
	}
L46:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v118 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	F_FreeDer(m, l0+int32(56))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L4
	} else {
		goto L51
	}
L48:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v121 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	F_wolfSSL_X509_free(m, v118)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L4
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(0)
	goto L47
L51:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	F_wolfSSL_CertManagerFree(m, v132)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L4
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(0)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	F_wolfSSL_X509_STORE_free(m, v137)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L4
	} else {
		goto L53
	}
L53:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v140, int32(0))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	v144 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v144
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v146, v144)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L4
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v152 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	F_wolfSSL_sk_X509_NAME_pop_free(m, v152, int32(0))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L4
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	F_TLSX_FreeAll(m, v158, v159)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L4
	} else {
		goto L60
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(0)
	goto L58
L60:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v162 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	F_wolfSSL_Free(m, v162)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L4
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	if v167 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(0)
	goto L63
L65:
	;
	F_wolfSSL_Free(m, v167)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L4
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = int32(0)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	if v172 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L67
L69:
	;
	F_wolfSSL_Free(m, v172)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L4
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	if v177 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = int32(0)
	goto L71
L73:
	;
	return
L74:
	;
	v184 = F_pthread_mutex_destroy(m, v177+int32(4))
	mBase = m.M
	goto L76
L75:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	if v186 == int32(0) {
		goto L73
	} else {
		goto L79
	}
L76:
	;
	goto L78
L78:
	;
	goto L75
L79:
	;
	F_wolfSSL_Free(m, v186)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L4
	} else {
		goto L80
	}
L80:
	;
	goto L73
}
func F_sslGetErrString(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 16020480, 4)))
	return v4
}
func F_ssl_external_passwd_cb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	v6 = int32(5)
	v8 = int32(8808517)
	goto L5
L1:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v212 = F_fwrite(m, int32(8952332), int32(93), int32(1), v211)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L53
	} else {
		goto L60
	}
L2:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	v172 = m.T0[v171].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v168+l3)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L53
	} else {
		goto L54
	}
L3:
	;
	if v49-v51 == int32(0) {
		v168 = v6
		v169 = int32(16020528)
		goto L2
	} else {
		goto L18
	}
L5:
	;
	goto L6
L6:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v15 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	goto L3
L8:
	;
	v47 = v8
	v49 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v23 = l3 + int32(1)
	v24 = v8
	v25 = int32(4)
	v26 = v15
	goto L12
L11:
	;
	v47 = v43
	v49 = v45
	goto L7
L12:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v26 != v28 {
		v43 = v24
		v45 = v26
		goto L11
	} else {
		goto L14
	}
L13:
	;
	v43 = v37
	v45 = int32(0)
	goto L11
L14:
	;
	if v28 == int32(0) {
		v43 = v24
		v45 = v26
		goto L11
	} else {
		goto L15
	}
L15:
	;
	if v25 == int32(0) {
		v43 = v24
		v45 = v26
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v34 = int32(1)
	v37 = v24 + v34
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v38 != 0 {
		v23 = v23 + v34
		v24 = v37
		v25 = v25 - v34
		v26 = v38
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v62 = int32(8808863)
	goto L21
L19:
	;
	if v103-v105 == int32(0) {
		v168 = v6
		v169 = int32(16020540)
		goto L2
	} else {
		goto L34
	}
L21:
	;
	goto L22
L22:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v69 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	goto L19
L24:
	;
	v101 = v62
	v103 = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v77 = l3 + int32(1)
	v78 = v62
	v79 = int32(4)
	v80 = v69
	goto L28
L27:
	;
	v101 = v97
	v103 = v99
	goto L23
L28:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	if v80 != v82 {
		v97 = v78
		v99 = v80
		goto L27
	} else {
		goto L30
	}
L29:
	;
	v97 = v91
	v99 = int32(0)
	goto L27
L30:
	;
	if v82 == int32(0) {
		v97 = v78
		v99 = v80
		goto L27
	} else {
		goto L31
	}
L31:
	;
	if v79 == int32(0) {
		v97 = v78
		v99 = v80
		goto L27
	} else {
		goto L32
	}
L32:
	;
	v88 = int32(1)
	v91 = v78 + v88
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v92 != 0 {
		v77 = v77 + v88
		v78 = v91
		v79 = v79 - v88
		v80 = v92
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L29
L34:
	;
	v116 = int32(8808270)
	goto L37
L35:
	;
	if v157-v159 != 0 {
		goto L1
	} else {
		goto L50
	}
L37:
	;
	goto L38
L38:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v123 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	goto L35
L40:
	;
	v155 = v116
	v157 = int32(0)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v131 = l3 + int32(1)
	v132 = v116
	v133 = int32(3)
	v134 = v123
	goto L44
L43:
	;
	v155 = v151
	v157 = v153
	goto L39
L44:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	if v134 != v136 {
		v151 = v132
		v153 = v134
		goto L43
	} else {
		goto L46
	}
L45:
	;
	v151 = v145
	v153 = int32(0)
	goto L43
L46:
	;
	if v136 == int32(0) {
		v151 = v132
		v153 = v134
		goto L43
	} else {
		goto L47
	}
L47:
	;
	if v133 == int32(0) {
		v151 = v132
		v153 = v134
		goto L43
	} else {
		goto L48
	}
L48:
	;
	v142 = int32(1)
	v145 = v132 + v142
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	if v146 != 0 {
		v131 = v131 + v142
		v132 = v145
		v133 = v133 - v142
		v134 = v146
		goto L44
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	v168 = int32(4)
	v169 = int32(16020552)
	goto L2
L51:
	;
	return v201
L52:
	;
	v201 = v199
	goto L51
L53:
	;
	return int32(0)
L54:
	;
	if v172 <= int32(0) {
		v199 = v172
		goto L52
	} else {
		goto L55
	}
L55:
	;
	v183 = v172
	goto L56
L56:
	;
	v185 = l0 - int32(1) + v183
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	switch v186 - int32(10) {
	case 0, 3:
		goto L58
	default:
		v199 = v183
		goto L52
	}
L57:
	;
	v201 = v189
	goto L51
L58:
	;
	v189 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))) = uint8(v189)
	v192 = int32(1)
	if v192 < v183 {
		v183 = v183 - v192
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	return int32(0)
}
