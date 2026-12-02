package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509_ATTRIBUTE_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	v4 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8))) = int64(0)
			v13 = F_wolfSSL_Malloc(m, int32(176))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				if v13 != 0 {
					base.MemoryFill(m, v13, int32(0), int32(176))
					v18 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 1))) = uint8(v18)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 4))) = v13 + int32(80)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = v13
				v25 = F_wolfSSL_Malloc(m, int32(8))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if v25 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = int32(0)
						F_wolfSSL_X509_ATTRIBUTE_free(m, v4)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v39 = int32(0)
							return v39
						}
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v25
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
						if v34 != 0 {
							v39 = v4
							return v39
						} else {
							F_wolfSSL_X509_ATTRIBUTE_free(m, v4)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								v39 = int32(0)
								return v39
							}
						}
					}
				}
			}
		} else {
			v39 = int32(0)
			return v39
		}
	}
}
func F_wolfSSL_X509_CRL_free(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	if l0 != 0 {
		F_FreeCRL(m, l0, int32(1))
		v4 = m.ExcPending
		if v4 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_wolfSSL_X509_CRL_get_lastUpdate(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	if l0 == int32(0) {
		return int32(0)
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v4 == int32(0) {
			return int32(0)
		} else {
			v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 168, 1))))
			if v7 == int32(0) {
				return int32(0)
			} else {
				return v4 + int32(168)
			}
		}
	}
}
func F_wolfSSL_X509_CRL_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v131 int64
	_ = v131
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v191 int64
	_ = v191
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v251 int64
	_ = v251
	var v254 int32
	_ = v254
	var v255 int64
	_ = v255
	var v257 int64
	_ = v257
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v281 int64
	_ = v281
	var v284, v284__h uint64
	_, _ = v284, v284__h
	var v288, v288__h uint64
	_, _ = v288, v288__h
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	v1 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v12 = F_wolfSSL_Malloc(m, int32(44))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(48)
	return v304
L2:
	;
	return int32(0)
L3:
	;
	if v12 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v304 = v1
	goto L1
L5:
	;
	goto L6
L6:
	;
	v18 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = int64(0)
	v25 = v12 + int32(12)
	v29 = F_pthread_mutex_init(m, v25, v18)
	mBase = m.M
	goto L8
L7:
	;
	if v29 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	F_wolfSSL_Free(m, v12)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L2
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(0)
	v36 = F_wolfSSL_Malloc(m, int32(308))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L2
	} else {
		goto L15
	}
L14:
	;
	v304 = v1
	goto L1
L15:
	;
	if v36 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	if v41 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v73 = int32(0)
	base.MemoryFill(m, v36, v73, int32(308))
	v81 = F_pthread_mutex_init(m, v36+int32(16), v73)
	mBase = m.M
	goto L40
L19:
	;
	F_wolfSSL_sk_X509_NAME_pop_free(m, v41, int32(0))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L2
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v47 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(0)
	goto L21
L23:
	;
	F_wolfSSL_Free(m, v47)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L2
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
	if v40 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L25
L27:
	;
	v53 = v40
	goto L30
L28:
	;
	goto L29
L29:
	;
	v69 = F_pthread_mutex_destroy(m, v25)
	mBase = m.M
	goto L35
L30:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	F_CRL_Entry_free(m, v53)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L2
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	if v58 != 0 {
		v53 = v58
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	F_wolfSSL_Free(m, v12)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L2
	} else {
		goto L38
	}
L35:
	;
	goto L37
L37:
	;
	goto L34
L38:
	;
	v304 = v1
	goto L1
L39:
	;
	if v81 != 0 {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	F_wolfSSL_Free(m, v36)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L2
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v36
	v119 = int32(8)
	v124 = m.G0
	v126 = v124 - int32(16)
	m.G0 = v126
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8))) = int64(0)
	v131 = int64(1000000000)
	v134 = F___wasi_clock_time_get(m, int32(0), v131, v126+v119)
	mBase = m.M
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
	v137 = base.I64_div_u_s(v135, v131)
	goto L69
L46:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	if v86 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	F_wolfSSL_sk_X509_NAME_pop_free(m, v86, int32(0))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L2
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v92 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(0)
	goto L49
L51:
	;
	F_wolfSSL_Free(m, v92)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L2
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
	if v85 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L53
L55:
	;
	v98 = v85
	goto L58
L56:
	;
	goto L57
L57:
	;
	v114 = F_pthread_mutex_destroy(m, v25)
	mBase = m.M
	goto L63
L58:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
	F_CRL_Entry_free(m, v98)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L2
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	if v103 != 0 {
		v98 = v103
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	F_wolfSSL_Free(m, v12)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L2
	} else {
		goto L66
	}
L63:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	v304 = v1
	goto L1
L67:
	;
	v142 = int32(0)
	v144 = F_wolfSSL_ASN1_TIME_adj(m, v9+v119, v137, v142, v142)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L2
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	m.G0 = v126 + int32(16)
	goto L67
L71:
	;
	if v144 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	if v149 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v182 = v9 + int32(8)
	v183 = int32(0)
	if v12 == v183 {
		v203 = v183
		goto L96
	} else {
		goto L97
	}
L75:
	;
	F_wolfSSL_sk_X509_NAME_pop_free(m, v149, int32(0))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L2
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v155 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(0)
	goto L77
L79:
	;
	F_wolfSSL_Free(m, v155)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L2
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
	if v148 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	goto L81
L83:
	;
	v161 = v148
	goto L86
L84:
	;
	goto L85
L85:
	;
	v177 = F_pthread_mutex_destroy(m, v25)
	mBase = m.M
	goto L91
L86:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 4)))
	F_CRL_Entry_free(m, v161)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L2
	} else {
		goto L88
	}
L87:
	;
	goto L85
L88:
	;
	if v166 != 0 {
		v161 = v166
		goto L86
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	F_wolfSSL_Free(m, v12)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L2
	} else {
		goto L94
	}
L91:
	;
	goto L93
L93:
	;
	goto L90
L94:
	;
	v304 = v1
	goto L1
L95:
	;
	if v203 != int32(1) {
		goto L100
	} else {
		goto L101
	}
L96:
	;
	goto L95
L97:
	;
	if v182 == int32(0) {
		v203 = v183
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v188 == int32(0) {
		v203 = v183
		goto L96
	} else {
		goto L99
	}
L99:
	;
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 200, 8))) = v191
	base.Simd_p_fx375(m, v182, v188)
	v203 = int32(1)
	goto L96
L100:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	if v207 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	goto L102
L102:
	;
	v239 = int32(8)
	v244 = m.G0
	v246 = v244 - int32(16)
	m.G0 = v246
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 8))) = int64(0)
	v251 = int64(1000000000)
	v254 = F___wasi_clock_time_get(m, int32(0), v251, v246+v239)
	mBase = m.M
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 8)))
	v257 = base.I64_div_u_s(v255, v251)
	goto L125
L103:
	;
	F_wolfSSL_sk_X509_NAME_pop_free(m, v207, int32(0))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L2
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v213 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(0)
	goto L105
L107:
	;
	F_wolfSSL_Free(m, v213)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L2
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
	if v206 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L109
L111:
	;
	v219 = v206
	goto L114
L112:
	;
	goto L113
L113:
	;
	v235 = F_pthread_mutex_destroy(m, v25)
	mBase = m.M
	goto L119
L114:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 12, 4)))
	F_CRL_Entry_free(m, v219)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L2
	} else {
		goto L116
	}
L115:
	;
	goto L113
L116:
	;
	if v224 != 0 {
		v219 = v224
		goto L114
	} else {
		goto L117
	}
L117:
	;
	goto L115
L118:
	;
	F_wolfSSL_Free(m, v12)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L2
	} else {
		goto L122
	}
L119:
	;
	goto L121
L121:
	;
	goto L118
L122:
	;
	v304 = v1
	goto L1
L123:
	;
	v264 = F_wolfSSL_ASN1_TIME_adj(m, v9+v239, v257, int32(500), int32(0))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L2
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	m.G0 = v246 + int32(16)
	goto L123
L127:
	;
	if v264 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	F_FreeCRL(m, v12, int32(1))
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L2
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v272 = v9 + int32(8)
	v273 = int32(0)
	if v12 == v273 {
		v293 = v273
		goto L133
	} else {
		goto L134
	}
L131:
	;
	v304 = v1
	goto L1
L132:
	;
	if v293 != int32(1) {
		goto L137
	} else {
		goto L138
	}
L133:
	;
	goto L132
L134:
	;
	if v272 == int32(0) {
		v293 = v273
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v278 == int32(0) {
		v293 = v273
		goto L133
	} else {
		goto L136
	}
L136:
	;
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 240, 8))) = v281
	base.Simd_p_fx376(m, v272, v278)
	v293 = int32(1)
	goto L133
L137:
	;
	F_FreeCRL(m, v12, int32(1))
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L2
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 256, 4))) = int32(2)
	v304 = v12
	goto L1
L140:
	;
	v304 = v1
	goto L1
}
func F_wolfSSL_X509_EXTENSION_set_critical(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_X509_EXTENSION_set_data(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v3 = int32(0)
	if l0 == v3 {
		v29 = v3
		return v29
	} else {
		if l1 == int32(0) {
			v29 = v3
			return v29
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			if v11 <= int32(0) {
				v27 = F_wolfSSL_ASN1_STRING_copy(m, l0+int32(8), l1)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v29 = v27
					return v29
				}
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				if v14 == int32(0) {
					v27 = F_wolfSSL_ASN1_STRING_copy(m, l0+int32(8), l1)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						v29 = v27
						return v29
					}
				} else {
					v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
					if v17&int32(1) == int32(0) {
						v27 = F_wolfSSL_ASN1_STRING_copy(m, l0+int32(8), l1)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							v29 = v27
							return v29
						}
					} else {
						F_wolfSSL_Free(m, v14)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return int32(0)
						} else {
							v27 = F_wolfSSL_ASN1_STRING_copy(m, l0+int32(8), l1)
							mBase = m.M
							v28 = m.ExcPending
							if v28 != 0 {
								return int32(0)
							} else {
								v29 = v27
								return v29
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_NAME_ENTRY_get_object(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	v2 = int32(0)
	if l0 == v2 {
		v15 = v2
		return v15
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = F_wolfSSL_OBJ_nid2obj_ex(m, v6, v7)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				v15 = v2
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v8
				v15 = v8
			}
			return v15
		}
	}
}
func F_wolfSSL_X509_NAME_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	v5 = int32(-2)
	if l0 == int32(0) {
		v81 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v81
L2:
	;
	if l1 == int32(0) {
		v81 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l0 == l1 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L6
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v13 != v14 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return v13 - v14
L8:
	;
	goto L9
L9:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v18 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v23 != 0 {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v19 != 0 {
		v22 = v18
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v22 = l0 + int32(12)
	goto L10
L14:
	;
	goto L13
L15:
	;
	if v13 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v24 != 0 {
		v27 = v23
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v27 = l1 + int32(12)
	goto L15
L19:
	;
	goto L18
L20:
	;
	v81 = v79
	goto L1
L21:
	;
	v79 = int32(0)
	goto L20
L22:
	;
	goto L23
L23:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v33 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v70 = F_tolower(m, v68)
	mBase = m.M
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v72 = F_tolower(m, v71)
	mBase = m.M
	v79 = v70 - v72
	goto L20
L25:
	;
	v34 = int32(1)
	v38 = v22 + v34
	v39 = v27
	v40 = v13 - v34
	v41 = v33
	goto L28
L26:
	;
	v60 = v27
	goto L27
L27:
	;
	v66 = v60
	v68 = int32(0)
	goto L24
L28:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v43 == int32(0) {
		v66 = v39
		v68 = v41
		goto L24
	} else {
		goto L30
	}
L29:
	;
	v60 = v55
	goto L27
L30:
	;
	if v40 == int32(0) {
		v66 = v39
		v68 = v41
		goto L24
	} else {
		goto L31
	}
L31:
	;
	if v41 != v43 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v49 = F_tolower(m, v41)
	mBase = m.M
	v50 = F_tolower(m, v43)
	mBase = m.M
	if v49 != v50 {
		v66 = v39
		v68 = v41
		goto L24
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v52 = int32(1)
	v55 = v39 + v52
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v56 != 0 {
		v38 = v38 + v52
		v39 = v55
		v40 = v40 - v52
		v41 = v56
		goto L28
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	goto L29
}
func F_wolfSSL_X509_NAME_entry_count(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
		return v6
	}
}
func F_wolfSSL_X509_NAME_get_entry(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v3 = int32(0)
	if l0 == v3 {
		v17 = v3
	} else {
		if base.Ui32(int32(15)) < base.Ui32(l1) {
			v17 = v3
		} else {
			v10 = l0 + l1*int32(20)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 608, 4)))
			if v14 != 0 {
				v15 = v10 + int32(596)
			} else {
				v15 = int32(0)
			}
			v17 = v15
		}
	}
	return v17
}
func F_wolfSSL_X509_NAME_oneline(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l0 == v4 {
		v52 = v4
		m.G0 = v9 + int32(16)
		return v52
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v13 != 0 {
			if l1 == int32(0) {
				v16 = F_wolfSSL_Malloc(m, v13)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					if v16 == int32(0) {
						v52 = v4
					} else {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v37 = v16
						v38 = v22
						v41 = v38 - int32(1)
						if v41 != 0 {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							base.MemoryCopy(m, v37, v42, v41)
						} else {
						}
						v45 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v41)), 0, 1))) = uint8(v45)
						v47 = v37
						v52 = v47
					}
					m.G0 = v9 + int32(16)
					return v52
				}
			} else {
				if base.Ui32(v13) <= base.Ui32(l2) {
					v26 = int32(-1)
				} else {
					v26 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v26
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v34 = v28&v13 | l2&(v30^int32(-1))
				if v34 <= int32(0) {
					v52 = l1
				} else {
					v37 = l1
					v38 = v34
					v41 = v38 - int32(1)
					if v41 != 0 {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						base.MemoryCopy(m, v37, v42, v41)
					} else {
					}
					v45 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v41)), 0, 1))) = uint8(v45)
					v47 = v37
					v52 = v47
				}
				m.G0 = v9 + int32(16)
				return v52
			}
		} else {
			v47 = l1
			v52 = v47
			m.G0 = v9 + int32(16)
			return v52
		}
	}
}
func F_wolfSSL_X509_STORE_CTX_get0_current_issuer(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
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
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	v2 = int32(0)
	if l0 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v113
L2:
	;
	v113 = int32(0)
	goto L1
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v9 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v12 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = v9
	goto L8
L6:
	;
	goto L7
L7:
	;
	v24 = v9
	goto L11
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	if v21 != 0 {
		v17 = v21
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v113 = v2
	goto L1
L11:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v28 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L2
L13:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	if v104 != 0 {
		v24 = v104
		goto L11
	} else {
		goto L39
	}
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 760, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2052, 4)))
	if v31 != v32 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 752, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2044, 4)))
	v36 = int32(0)
	if v31 == v36 {
		v60 = v36
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v60 != 0 {
		goto L13
	} else {
		goto L25
	}
L17:
	;
	goto L16
L18:
	;
	v41 = v34
	v42 = v35
	v43 = v31
	goto L19
L19:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v47 == v48 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v60 = v47 - v48
	goto L17
L21:
	;
	v50 = int32(1)
	v55 = v43 - v50
	if v55 != 0 {
		v41 = v41 + v50
		v42 = v42 + v50
		v43 = v55
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	v60 = v36
	goto L17
L25:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4)))
	if v63 == int32(0) {
		v113 = v28
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 176, 4)))
	if v66 == int32(0) {
		v113 = v28
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 328, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 336, 4)))
	if v69 != v70 {
		goto L13
	} else {
		goto L28
	}
L28:
	;
	v72 = int32(0)
	if v69 == v72 {
		v96 = v72
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v96 == int32(0) {
		v113 = v28
		goto L1
	} else {
		goto L38
	}
L30:
	;
	goto L29
L31:
	;
	v77 = v63
	v78 = v66
	v79 = v69
	goto L32
L32:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	if v83 == v84 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v96 = v83 - v84
	goto L30
L34:
	;
	v86 = int32(1)
	v91 = v79 - v86
	if v91 != 0 {
		v77 = v77 + v86
		v78 = v78 + v86
		v79 = v91
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v96 = v72
	goto L30
L38:
	;
	goto L13
L39:
	;
	goto L12
}
func F_wolfSSL_X509_STORE_set1_param(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v150 int32
	_ = v150
	v3 = int32(0)
	if l0 == v3 {
		v150 = v3
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v7 == int32(0) {
			v150 = v3
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v10 | int32(1)
			if v7 == int32(0) {
			} else {
				if l1 == int32(0) {
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
					v26 = v24 | v25
					if v26&int32(8) != 0 {
					} else {
						if v26&int32(16) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(0)
						} else {
						}
						v33 = int32(2)
						v34 = v26 & v33
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
						if v36&v33 != 0 {
							v39 = v34
						} else {
							v39 = int32(1)
						}
						if v39 != 0 {
							v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v36 & int32(-3)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = v40
							if v34 != 0 {
								v57 = int32(0)
								v59 = l1 + int32(24)
								v60 = F_strlen(m, v59)
								mBase = m.M
								if v60 == v57 {
									v92 = v57
								} else {
									v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v59-int32(1))), 0, 1))))
									if v66 != 0 {
										v67 = int32(255)
										if base.Ui32(v67) <= base.Ui32(v60) {
											v70 = v67
										} else {
											v70 = v60
										}
										v80 = v70
										v82 = v7 + int32(24)
										if v80 != 0 {
											base.MemoryCopy(m, v82, v59, v80)
										} else {
										}
										v85 = int32(256) - v80
										if v85 == int32(0) {
											v92 = v80
										} else {
											base.MemoryFill(m, v82+v80, int32(0), v85)
											v92 = v80
										}
									} else {
										v71 = int32(255)
										v73 = v60 - int32(1)
										if base.Ui32(v71) <= base.Ui32(v73) {
											v76 = v71
										} else {
											v76 = v73
										}
										if v73 == int32(0) {
											v92 = v76
										} else {
											v80 = v76
											v82 = v7 + int32(24)
											if v80 != 0 {
												base.MemoryCopy(m, v82, v59, v80)
											} else {
											}
											v85 = int32(256) - v80
											if v85 == int32(0) {
												v92 = v80
											} else {
												base.MemoryFill(m, v82+v80, int32(0), v85)
												v92 = v80
											}
										}
									}
								}
								v95 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v92)), 24, 1))) = uint8(v95)
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 280, 4))) = v97
								if v34 != 0 {
									v117 = int32(284)
									v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
									mBase = m.M
									v123 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
								} else {
									v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
									if v103 == int32(0) {
									} else {
										v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 284, 1))))
										if v106 == int32(0) {
											v117 = int32(284)
											v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
											mBase = m.M
											v123 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
										} else {
											if v26&int32(1) == int32(0) {
											} else {
												v117 = int32(284)
												v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
												mBase = m.M
												v123 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
											}
										}
									}
								}
							} else {
								v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
								if v46 == int32(0) {
									v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
									if v103 == int32(0) {
									} else {
										v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 284, 1))))
										if v106 == int32(0) {
											v117 = int32(284)
											v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
											mBase = m.M
											v123 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
										} else {
											if v26&int32(1) == int32(0) {
											} else {
												v117 = int32(284)
												v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
												mBase = m.M
												v123 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
											}
										}
									}
								} else {
									v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
									if v49 == int32(0) {
										v57 = int32(0)
										v59 = l1 + int32(24)
										v60 = F_strlen(m, v59)
										mBase = m.M
										if v60 == v57 {
											v92 = v57
										} else {
											v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v59-int32(1))), 0, 1))))
											if v66 != 0 {
												v67 = int32(255)
												if base.Ui32(v67) <= base.Ui32(v60) {
													v70 = v67
												} else {
													v70 = v60
												}
												v80 = v70
												v82 = v7 + int32(24)
												if v80 != 0 {
													base.MemoryCopy(m, v82, v59, v80)
												} else {
												}
												v85 = int32(256) - v80
												if v85 == int32(0) {
													v92 = v80
												} else {
													base.MemoryFill(m, v82+v80, int32(0), v85)
													v92 = v80
												}
											} else {
												v71 = int32(255)
												v73 = v60 - int32(1)
												if base.Ui32(v71) <= base.Ui32(v73) {
													v76 = v71
												} else {
													v76 = v73
												}
												if v73 == int32(0) {
													v92 = v76
												} else {
													v80 = v76
													v82 = v7 + int32(24)
													if v80 != 0 {
														base.MemoryCopy(m, v82, v59, v80)
													} else {
													}
													v85 = int32(256) - v80
													if v85 == int32(0) {
														v92 = v80
													} else {
														base.MemoryFill(m, v82+v80, int32(0), v85)
														v92 = v80
													}
												}
											}
										}
										v95 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v92)), 24, 1))) = uint8(v95)
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 280, 4))) = v97
										if v34 != 0 {
											v117 = int32(284)
											v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
											mBase = m.M
											v123 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
										} else {
											v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
											if v103 == int32(0) {
											} else {
												v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 284, 1))))
												if v106 == int32(0) {
													v117 = int32(284)
													v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
													mBase = m.M
													v123 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
												} else {
													if v26&int32(1) == int32(0) {
													} else {
														v117 = int32(284)
														v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
														mBase = m.M
														v123 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
													}
												}
											}
										}
									} else {
										if v26&int32(1) == int32(0) {
											v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
											if v103 == int32(0) {
											} else {
												v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 284, 1))))
												if v106 == int32(0) {
													v117 = int32(284)
													v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
													mBase = m.M
													v123 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
												} else {
													if v26&int32(1) == int32(0) {
													} else {
														v117 = int32(284)
														v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
														mBase = m.M
														v123 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
													}
												}
											}
										} else {
											v57 = int32(0)
											v59 = l1 + int32(24)
											v60 = F_strlen(m, v59)
											mBase = m.M
											if v60 == v57 {
												v92 = v57
											} else {
												v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v59-int32(1))), 0, 1))))
												if v66 != 0 {
													v67 = int32(255)
													if base.Ui32(v67) <= base.Ui32(v60) {
														v70 = v67
													} else {
														v70 = v60
													}
													v80 = v70
													v82 = v7 + int32(24)
													if v80 != 0 {
														base.MemoryCopy(m, v82, v59, v80)
													} else {
													}
													v85 = int32(256) - v80
													if v85 == int32(0) {
														v92 = v80
													} else {
														base.MemoryFill(m, v82+v80, int32(0), v85)
														v92 = v80
													}
												} else {
													v71 = int32(255)
													v73 = v60 - int32(1)
													if base.Ui32(v71) <= base.Ui32(v73) {
														v76 = v71
													} else {
														v76 = v73
													}
													if v73 == int32(0) {
														v92 = v76
													} else {
														v80 = v76
														v82 = v7 + int32(24)
														if v80 != 0 {
															base.MemoryCopy(m, v82, v59, v80)
														} else {
														}
														v85 = int32(256) - v80
														if v85 == int32(0) {
															v92 = v80
														} else {
															base.MemoryFill(m, v82+v80, int32(0), v85)
															v92 = v80
														}
													}
												}
											}
											v95 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v92)), 24, 1))) = uint8(v95)
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 280, 4))) = v97
											if v34 != 0 {
												v117 = int32(284)
												v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
												mBase = m.M
												v123 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
											} else {
												v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
												if v103 == int32(0) {
												} else {
													v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 284, 1))))
													if v106 == int32(0) {
														v117 = int32(284)
														v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
														mBase = m.M
														v123 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
													} else {
														if v26&int32(1) == int32(0) {
														} else {
															v117 = int32(284)
															v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
															mBase = m.M
															v123 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
							if v46 == int32(0) {
								v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
								if v103 == int32(0) {
								} else {
									v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 284, 1))))
									if v106 == int32(0) {
										v117 = int32(284)
										v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
										mBase = m.M
										v123 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
									} else {
										if v26&int32(1) == int32(0) {
										} else {
											v117 = int32(284)
											v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
											mBase = m.M
											v123 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
										}
									}
								}
							} else {
								v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 1))))
								if v49 == int32(0) {
									v57 = int32(0)
									v59 = l1 + int32(24)
									v60 = F_strlen(m, v59)
									mBase = m.M
									if v60 == v57 {
										v92 = v57
									} else {
										v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v59-int32(1))), 0, 1))))
										if v66 != 0 {
											v67 = int32(255)
											if base.Ui32(v67) <= base.Ui32(v60) {
												v70 = v67
											} else {
												v70 = v60
											}
											v80 = v70
											v82 = v7 + int32(24)
											if v80 != 0 {
												base.MemoryCopy(m, v82, v59, v80)
											} else {
											}
											v85 = int32(256) - v80
											if v85 == int32(0) {
												v92 = v80
											} else {
												base.MemoryFill(m, v82+v80, int32(0), v85)
												v92 = v80
											}
										} else {
											v71 = int32(255)
											v73 = v60 - int32(1)
											if base.Ui32(v71) <= base.Ui32(v73) {
												v76 = v71
											} else {
												v76 = v73
											}
											if v73 == int32(0) {
												v92 = v76
											} else {
												v80 = v76
												v82 = v7 + int32(24)
												if v80 != 0 {
													base.MemoryCopy(m, v82, v59, v80)
												} else {
												}
												v85 = int32(256) - v80
												if v85 == int32(0) {
													v92 = v80
												} else {
													base.MemoryFill(m, v82+v80, int32(0), v85)
													v92 = v80
												}
											}
										}
									}
									v95 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v92)), 24, 1))) = uint8(v95)
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 280, 4))) = v97
									if v34 != 0 {
										v117 = int32(284)
										v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
										mBase = m.M
										v123 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
									} else {
										v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
										if v103 == int32(0) {
										} else {
											v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 284, 1))))
											if v106 == int32(0) {
												v117 = int32(284)
												v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
												mBase = m.M
												v123 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
											} else {
												if v26&int32(1) == int32(0) {
												} else {
													v117 = int32(284)
													v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
													mBase = m.M
													v123 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
												}
											}
										}
									}
								} else {
									if v26&int32(1) == int32(0) {
										v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
										if v103 == int32(0) {
										} else {
											v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 284, 1))))
											if v106 == int32(0) {
												v117 = int32(284)
												v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
												mBase = m.M
												v123 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
											} else {
												if v26&int32(1) == int32(0) {
												} else {
													v117 = int32(284)
													v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
													mBase = m.M
													v123 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
												}
											}
										}
									} else {
										v57 = int32(0)
										v59 = l1 + int32(24)
										v60 = F_strlen(m, v59)
										mBase = m.M
										if v60 == v57 {
											v92 = v57
										} else {
											v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v59-int32(1))), 0, 1))))
											if v66 != 0 {
												v67 = int32(255)
												if base.Ui32(v67) <= base.Ui32(v60) {
													v70 = v67
												} else {
													v70 = v60
												}
												v80 = v70
												v82 = v7 + int32(24)
												if v80 != 0 {
													base.MemoryCopy(m, v82, v59, v80)
												} else {
												}
												v85 = int32(256) - v80
												if v85 == int32(0) {
													v92 = v80
												} else {
													base.MemoryFill(m, v82+v80, int32(0), v85)
													v92 = v80
												}
											} else {
												v71 = int32(255)
												v73 = v60 - int32(1)
												if base.Ui32(v71) <= base.Ui32(v73) {
													v76 = v71
												} else {
													v76 = v73
												}
												if v73 == int32(0) {
													v92 = v76
												} else {
													v80 = v76
													v82 = v7 + int32(24)
													if v80 != 0 {
														base.MemoryCopy(m, v82, v59, v80)
													} else {
													}
													v85 = int32(256) - v80
													if v85 == int32(0) {
														v92 = v80
													} else {
														base.MemoryFill(m, v82+v80, int32(0), v85)
														v92 = v80
													}
												}
											}
										}
										v95 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v92)), 24, 1))) = uint8(v95)
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 280, 4))) = v97
										if v34 != 0 {
											v117 = int32(284)
											v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
											mBase = m.M
											v123 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
										} else {
											v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
											if v103 == int32(0) {
											} else {
												v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 284, 1))))
												if v106 == int32(0) {
													v117 = int32(284)
													v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
													mBase = m.M
													v123 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
												} else {
													if v26&int32(1) == int32(0) {
													} else {
														v117 = int32(284)
														v122 = F_wc_strlcpy(m, v7+v117, l1+v117, int32(46))
														mBase = m.M
														v123 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 329, 1))) = uint8(v123)
													}
												}
											}
										}
									}
								}
							}
						}
						if v26&int32(4) == int32(0) {
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
							v137 = v133
						} else {
							v134 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v134
							v137 = v134
						}
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v137 | v138
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v10
			v150 = int32(1)
		}
	}
	return v150
}
func F_wolfSSL_X509_check_private_key(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v3 = int32(0)
	if l0 == v3 {
		v20 = v3
		return v20
	} else {
		if l1 == int32(0) {
			v20 = v3
			return v20
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v14 = F_wc_CheckPrivateKey(m, v8, v9, v10, v11, v12, v13)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				v20 = base.B2i32(v14 == int32(1))
				return v20
			}
		}
	}
}
func F_wolfSSL_X509_get1_ca_issuers(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
		v9 = F_x509_get1_aia_by_method(m, l0, int32(120652078), v7, v8)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v9
		}
	}
}
func F_wolfSSL_X509_get_ext_count(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v25 int32
	_ = v25
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v257 int32
	_ = v257
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v552 int32
	_ = v552
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v671 int32
	_ = v671
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(1440)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1436, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1432, 4))) = v2
	if l0 == v2 {
		v692 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(1440)
	return v692
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v16 == int32(0) {
		v692 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v19 == int32(0) {
		v692 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v23 = int32(0)
	v24, v24__h = 0x0, 0x0
	if v8 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v60 = int32(0)
	v62 = F_ParseCert(m, v8, int32(6), v60, v60)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v25 = int32(0)
	base.MemoryFill(m, v8, v25, int32(1420))
	v28, v28__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v8, int32(1272), v28, v28__h)
	v31 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1148, 1))) = uint8(v31)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1136, 1))) = uint8(v31)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1124, 1))) = uint8(v31)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1112, 1))) = uint8(v31)
	v39 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1100, 1))) = uint8(v39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1088, 1))) = uint8(v31)
	v43 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1006, 2))) = uint16(v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 856, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 852, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 844, 4))) = v19
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 1))) = uint8(v31)
	base.Simd_p_v128_store(m, v8, int32(1256), v24, v24__h)
	base.Simd_p_v128_store(m, v8, int32(1288), v24, v24__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1304, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1252, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1276, 4))) = int32(-2)
	goto L8
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	F_FreeDecodedCert(m, v8)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L10
	} else {
		goto L132
	}
L10:
	;
	return int32(0)
L11:
	;
	if v62 < int32(0) {
		v685 = v2
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 896, 4)))
	if v68 == int32(0) {
		v685 = v2
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 900, 4)))
	if v71 == int32(0) {
		v685 = v2
		goto L9
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1432, 4))) = int32(1)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if v76 != int32(163) {
		v685 = v2
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v80 = v8 + int32(1432)
	v82 = v8 + int32(1436)
	v83 = int32(0)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v83
	v94 = int32(-132)
	v96 = v91 + int32(1)
	if base.Ui32(v71) < base.Ui32(v96) {
		v257 = v94
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v275 < int32(0) {
		v685 = v2
		goto L9
	} else {
		goto L53
	}
L17:
	;
	v275 = v257
	goto L16
L18:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v91)), 0, 1))))
	v100 = base.I32_extend8_s(v99)
	if int32(0) <= v100 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if base.Ui32(v71) < base.Ui32(v235+v238) {
		v257 = int32(-132)
		goto L17
	} else {
		goto L49
	}
L20:
	;
	v235 = v99
	v238 = v96
	goto L19
L21:
	;
	goto L22
L22:
	;
	v104 = v99 & int32(127)
	if v100 != int32(-128) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v227 = int32(-140)
	if v219 < int32(0) {
		v257 = v227
		goto L17
	} else {
		goto L47
	}
L24:
	;
	v128 = int32(3)
	v129 = v99 & v128
	if base.Ui32(v128) <= base.Ui32(v104-int32(1)) {
		goto L37
	} else {
		goto L38
	}
L25:
	;
	v124 = v91 + int32(2)
	if base.Ui32(v71) < base.Ui32(v124) {
		v257 = v94
		goto L17
	} else {
		goto L35
	}
L26:
	;
	if v104 == int32(1) {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	v118 = v83
	goto L28
L28:
	;
	v119 = v96 + v104
	if base.Ui32(v71) < base.Ui32(v119) {
		v257 = v94
		goto L17
	} else {
		goto L33
	}
L29:
	;
	if base.Ui32(int32(4)) < base.Ui32(v104) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v275 = int32(-140)
	goto L16
L31:
	;
	goto L32
L32:
	;
	v118 = int32(1) << (uint(v104<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L28
L33:
	;
	if v104 != 0 {
		v126 = v118
		v127 = v119
		goto L24
	} else {
		goto L34
	}
L34:
	;
	v219 = int32(0)
	v222 = v96
	v225 = v118
	goto L23
L35:
	;
	v126 = int32(128)
	v127 = v124
	goto L24
L36:
	;
	v219 = v207
	v222 = v127
	v225 = v126
	goto L23
L37:
	;
	v136 = v99 & int32(124)
	v139 = v91 + v136 + int32(1)
	v144 = v136
	goto L40
L38:
	;
	v174 = int32(0)
	v177 = v96
	goto L39
L39:
	;
	v187 = v174
	v188 = v68 + v177
	v189 = v129
	goto L44
L40:
	;
	v153 = v144 - int32(4)
	if v153 != 0 {
		v144 = v153
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v139-int32(4))), 0, 4)))
	v163 = int32(8)
	v167 = int32(base.Ui32((v157^base.I32_rotr(v157, int32(16)))&int32(-16711936))>>(uint(v163)%32)) ^ base.I32_rotr(v157, v163)
	if v129 == int32(0) {
		v207 = v167
		goto L36
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	v174 = v167
	v177 = v139
	goto L39
L44:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))))
	v198 = v195 | v187<<(uint(int32(8))%32)
	v199 = int32(1)
	v202 = v189 - v199
	if v202 != 0 {
		v187 = v198
		v188 = v188 + v199
		v189 = v202
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v207 = v198
	goto L36
L46:
	;
	goto L45
L47:
	;
	if base.Ui32(v219) < base.Ui32(v225) {
		v257 = v227
		goto L17
	} else {
		goto L48
	}
L48:
	;
	v235 = v219
	v238 = v222
	goto L19
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v238
	if v235 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v275 = int32(0)
	goto L16
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v235
	v257 = v235
	goto L17
L53:
	;
	v279 = v8 + int32(1432)
	v282 = int32(0)
	v291 = int32(-140)
	if v68 == v282 {
		v469 = v291
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v469 < int32(0) {
		v685 = v2
		goto L9
	} else {
		goto L89
	}
L55:
	;
	goto L54
L56:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
	v296 = v294 + int32(1)
	if base.Ui32(v71) < base.Ui32(v296) {
		v469 = v291
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v294)), 0, 1))))
	if v299 != int32(48) {
		v469 = v291
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v303 = v294 + int32(2)
	if base.Ui32(v71) < base.Ui32(v303) {
		v469 = v291
		goto L55
	} else {
		goto L59
	}
L59:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v296)), 0, 1))))
	v307 = base.I32_extend8_s(v306)
	if int32(0) <= v307 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if base.Ui32(v71) < base.Ui32(v445+v447) {
		v469 = v291
		goto L55
	} else {
		goto L88
	}
L61:
	;
	v445 = v306
	v447 = v303
	goto L60
L62:
	;
	goto L63
L63:
	;
	v311 = v306 & int32(127)
	if v307 != int32(-128) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	if v429 < int32(0) {
		v469 = v291
		goto L55
	} else {
		goto L86
	}
L65:
	;
	v334 = int32(3)
	v335 = v306 & v334
	if base.Ui32(v334) <= base.Ui32(v311-int32(1)) {
		goto L76
	} else {
		goto L77
	}
L66:
	;
	v330 = v294 + int32(3)
	if base.Ui32(v71) < base.Ui32(v330) {
		v469 = v291
		goto L55
	} else {
		goto L74
	}
L67:
	;
	if v311 == int32(1) {
		goto L66
	} else {
		goto L70
	}
L68:
	;
	v324 = v282
	goto L69
L69:
	;
	v325 = v303 + v311
	if base.Ui32(v71) < base.Ui32(v325) {
		v469 = v291
		goto L55
	} else {
		goto L72
	}
L70:
	;
	if base.Ui32(int32(4)) < base.Ui32(v311) {
		v469 = v291
		goto L55
	} else {
		goto L71
	}
L71:
	;
	v324 = int32(1) << (uint(v311<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L69
L72:
	;
	if v311 != 0 {
		v332 = v324
		v333 = v325
		goto L65
	} else {
		goto L73
	}
L73:
	;
	v429 = int32(0)
	v431 = v303
	v434 = v324
	goto L64
L74:
	;
	v332 = int32(128)
	v333 = v330
	goto L65
L75:
	;
	v429 = v416
	v431 = v333
	v434 = v332
	goto L64
L76:
	;
	v342 = v306 & int32(124)
	v345 = v294 + v342 + int32(2)
	v350 = v342
	goto L79
L77:
	;
	v381 = int32(0)
	v383 = v303
	goto L78
L78:
	;
	v391 = v68 + v383
	v395 = v381
	v401 = v335
	goto L83
L79:
	;
	v360 = v350 - int32(4)
	if v360 != 0 {
		v350 = v360
		goto L79
	} else {
		goto L81
	}
L80:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v345-int32(4))), 0, 4)))
	v370 = int32(8)
	v374 = int32(base.Ui32((v364^base.I32_rotr(v364, int32(16)))&int32(-16711936))>>(uint(v370)%32)) ^ base.I32_rotr(v364, v370)
	if v335 == int32(0) {
		v416 = v374
		goto L75
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	v381 = v374
	v383 = v345
	goto L78
L83:
	;
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	v407 = v404 | v395<<(uint(int32(8))%32)
	v408 = int32(1)
	v411 = v401 - v408
	if v411 != 0 {
		v391 = v391 + v408
		v395 = v407
		v401 = v411
		goto L83
	} else {
		goto L85
	}
L84:
	;
	v416 = v407
	goto L75
L85:
	;
	goto L84
L86:
	;
	if base.Ui32(v429) < base.Ui32(v434) {
		v469 = v291
		goto L55
	} else {
		goto L87
	}
L87:
	;
	v445 = v429
	v447 = v431
	goto L60
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(1436))), 0, 4))) = v445
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v447
	v469 = v445
	goto L55
L89:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1432, 4)))
	if base.Ui32(v71) <= base.Ui32(v473) {
		v685 = v2
		goto L9
	} else {
		goto L90
	}
L90:
	;
	v477 = v2
	goto L91
L91:
	;
	v481 = v8 + int32(1432)
	v484 = int32(0)
	v493 = int32(-140)
	if v68 == v484 {
		v671 = v493
		goto L94
	} else {
		goto L95
	}
L92:
	;
	v685 = v677
	goto L9
L93:
	;
	if v671 < int32(0) {
		goto L128
	} else {
		goto L129
	}
L94:
	;
	goto L93
L95:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4)))
	v498 = v496 + int32(1)
	if base.Ui32(v71) < base.Ui32(v498) {
		v671 = v493
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v496)), 0, 1))))
	if v501 != int32(48) {
		v671 = v493
		goto L94
	} else {
		goto L97
	}
L97:
	;
	v505 = v496 + int32(2)
	if base.Ui32(v71) < base.Ui32(v505) {
		v671 = v493
		goto L94
	} else {
		goto L98
	}
L98:
	;
	v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v498)), 0, 1))))
	v509 = base.I32_extend8_s(v508)
	if int32(0) <= v509 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	if base.Ui32(v71) < base.Ui32(v647+v649) {
		v671 = v493
		goto L94
	} else {
		goto L127
	}
L100:
	;
	v647 = v508
	v649 = v505
	goto L99
L101:
	;
	goto L102
L102:
	;
	v513 = v508 & int32(127)
	if v509 != int32(-128) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	if v631 < int32(0) {
		v671 = v493
		goto L94
	} else {
		goto L125
	}
L104:
	;
	v536 = int32(3)
	v537 = v508 & v536
	if base.Ui32(v536) <= base.Ui32(v513-int32(1)) {
		goto L115
	} else {
		goto L116
	}
L105:
	;
	v532 = v496 + int32(3)
	if base.Ui32(v71) < base.Ui32(v532) {
		v671 = v493
		goto L94
	} else {
		goto L113
	}
L106:
	;
	if v513 == int32(1) {
		goto L105
	} else {
		goto L109
	}
L107:
	;
	v526 = v484
	goto L108
L108:
	;
	v527 = v505 + v513
	if base.Ui32(v71) < base.Ui32(v527) {
		v671 = v493
		goto L94
	} else {
		goto L111
	}
L109:
	;
	if base.Ui32(int32(4)) < base.Ui32(v513) {
		v671 = v493
		goto L94
	} else {
		goto L110
	}
L110:
	;
	v526 = int32(1) << (uint(v513<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L108
L111:
	;
	if v513 != 0 {
		v534 = v526
		v535 = v527
		goto L104
	} else {
		goto L112
	}
L112:
	;
	v631 = int32(0)
	v633 = v505
	v636 = v526
	goto L103
L113:
	;
	v534 = int32(128)
	v535 = v532
	goto L104
L114:
	;
	v631 = v618
	v633 = v535
	v636 = v534
	goto L103
L115:
	;
	v544 = v508 & int32(124)
	v547 = v496 + v544 + int32(2)
	v552 = v544
	goto L118
L116:
	;
	v583 = int32(0)
	v585 = v505
	goto L117
L117:
	;
	v593 = v68 + v585
	v597 = v583
	v603 = v537
	goto L122
L118:
	;
	v562 = v552 - int32(4)
	if v562 != 0 {
		v552 = v562
		goto L118
	} else {
		goto L120
	}
L119:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v547-int32(4))), 0, 4)))
	v572 = int32(8)
	v576 = int32(base.Ui32((v566^base.I32_rotr(v566, int32(16)))&int32(-16711936))>>(uint(v572)%32)) ^ base.I32_rotr(v566, v572)
	if v537 == int32(0) {
		v618 = v576
		goto L114
	} else {
		goto L121
	}
L120:
	;
	goto L119
L121:
	;
	v583 = v576
	v585 = v547
	goto L117
L122:
	;
	v606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 1))))
	v609 = v606 | v597<<(uint(int32(8))%32)
	v610 = int32(1)
	v613 = v603 - v610
	if v613 != 0 {
		v593 = v593 + v610
		v597 = v609
		v603 = v613
		goto L122
	} else {
		goto L124
	}
L123:
	;
	v618 = v609
	goto L114
L124:
	;
	goto L123
L125:
	;
	if base.Ui32(v631) < base.Ui32(v636) {
		v671 = v493
		goto L94
	} else {
		goto L126
	}
L126:
	;
	v647 = v631
	v649 = v633
	goto L99
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(1436))), 0, 4))) = v647
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4))) = v649
	v671 = v647
	goto L94
L128:
	;
	v685 = int32(0)
	goto L9
L129:
	;
	goto L130
L130:
	;
	v677 = v477 + int32(1)
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1432, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1436, 4)))
	v680 = v678 + v679
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1432, 4))) = v680
	if base.Ui32(v680) < base.Ui32(v71) {
		v477 = v677
		goto L91
	} else {
		goto L131
	}
L131:
	;
	goto L92
L132:
	;
	v692 = v685
	goto L1
}
func F_wolfSSL_X509_gmtime_adj(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfSSL_X509_time_adj(m, l0, l1, int32(0))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_wolfSSL_X509_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	v3 = F_wolfSSL_Malloc(m, int32(3420))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			v7 = int32(1)
			v8 = int32(0)
			if v3 != 0 {
				v9 = int32(0)
				base.MemoryFill(m, v3, v9, int32(3420))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 156, 4))) = v8
				v16 = int32(1280)
				base.MemoryFill(m, v3+int32(760), v9, v16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 2040, 4))) = v8
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 752, 4))) = v3 + int32(764)
				base.MemoryFill(m, v3+int32(2052), v9, v16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 3332, 4))) = v8
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 2044, 4))) = v3 + int32(2056)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 160, 1))) = uint8(v7)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(164))), 0, 4))) = int32(1)
			} else {
			}
		} else {
		}
		return v3
	}
}
func F_wolfSSL_X509_pubkey_digest(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l0 == v5 {
		v101 = v5
	} else {
		if l1 == int32(0) {
			v101 = v5
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			if v16 == int32(0) {
				v101 = v5
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				if v19 == int32(0) {
					v101 = v5
				} else {
					v22 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v22
					if l2 == v22 {
						v101 = v5
					} else {
						v27 = v10 + int32(12)
						v29 = v10 + int32(8)
						v30 = int32(0)
						v32 = F_strlen(m, l1)
						mBase = m.M
						if base.Ui32(v32) < base.Ui32(int32(3)) {
							v87 = v30
						} else {
							v35 = int32(4)
							v37 = F_strcmp(m, int32(8799805), l1)
							mBase = m.M
							if v37 == int32(0) {
								v77 = v35
								if v27 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
								} else {
								}
								v79 = F_wc_HashGetDigestSize(m, v77)
								mBase = m.M
								if v29 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v79
								} else {
								}
								v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
							} else {
								v41 = F_strcmp(m, int32(8817347), l1)
								mBase = m.M
								if v41 == int32(0) {
									v77 = v35
									if v27 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
									} else {
									}
									v79 = F_wc_HashGetDigestSize(m, v77)
									mBase = m.M
									if v29 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v79
									} else {
									}
									v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
								} else {
									v45 = F_strcmp(m, int32(8813221), l1)
									mBase = m.M
									if v45 == int32(0) {
										v77 = int32(5)
										if v27 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
										} else {
										}
										v79 = F_wc_HashGetDigestSize(m, v77)
										mBase = m.M
										if v29 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v79
										} else {
										}
										v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
									} else {
										v50 = F_strcmp(m, int32(8810609), l1)
										mBase = m.M
										if v50 == int32(0) {
											v77 = int32(6)
											if v27 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
											} else {
											}
											v79 = F_wc_HashGetDigestSize(m, v77)
											mBase = m.M
											if v29 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v79
											} else {
											}
											v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
										} else {
											v55 = F_strcmp(m, int32(8812810), l1)
											mBase = m.M
											if v55 == int32(0) {
												v77 = int32(7)
												if v27 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
												} else {
												}
												v79 = F_wc_HashGetDigestSize(m, v77)
												mBase = m.M
												if v29 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v79
												} else {
												}
												v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
											} else {
												v60 = F_strcmp(m, int32(8816124), l1)
												mBase = m.M
												if v60 == int32(0) {
													v77 = int32(8)
													if v27 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
													} else {
													}
													v79 = F_wc_HashGetDigestSize(m, v77)
													mBase = m.M
													if v29 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v79
													} else {
													}
													v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
												} else {
													v65 = F_strcmp(m, int32(8813249), l1)
													mBase = m.M
													if v65 == int32(0) {
														v77 = int32(16)
														if v27 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
														} else {
														}
														v79 = F_wc_HashGetDigestSize(m, v77)
														mBase = m.M
														if v29 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v79
														} else {
														}
														v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
													} else {
														v70 = F_strcmp(m, int32(8810708), l1)
														mBase = m.M
														if v70 == int32(0) {
															v77 = int32(17)
															if v27 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
															} else {
															}
															v79 = F_wc_HashGetDigestSize(m, v77)
															mBase = m.M
															if v29 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v79
															} else {
															}
															v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
														} else {
															v75 = F_strcmp(m, int32(8811604), l1)
															mBase = m.M
															if v75 != 0 {
																v87 = v30
															} else {
																v77 = int32(3)
																if v27 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v77
																} else {
																}
																v79 = F_wc_HashGetDigestSize(m, v77)
																mBase = m.M
																if v29 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v79
																} else {
																}
																v87 = int32(base.Ui32(v79^int32(-1)) >> (uint(int32(31)) % 32))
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
						if v87 == int32(0) {
							v101 = v5
						} else {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v94 = F_wc_Hash_ex(m, v90, v16, v19, l2, v91, int32(0), int32(-2))
							mBase = m.M
							if v94 != 0 {
								v101 = v5
							} else {
								v95 = int32(1)
								if l3 == int32(0) {
									v101 = v95
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v91
									v101 = v95
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(16)
	return v101
}
func F_wolfSSL_X509_up_ref(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = int32(1)
		v10 = base.AtomicRmwAdd32(m, l0+int32(164), int32(0), v8)
		return v8
	}
}
func F_wolfSSL_write_X509_CRL(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_StoreCRL(m, l0, l1, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
