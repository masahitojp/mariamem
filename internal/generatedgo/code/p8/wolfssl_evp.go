package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EVP_CIPHER_CTX_flags(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		return v6
	}
}
func F_wolfSSL_EVP_CIPHER_CTX_set_iv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v4 = int32(0)
	if l0 == v4 {
		v32 = v4
		return v32
	} else {
		if l1 == int32(0) {
			v32 = v4
			return v32
		} else {
			if l2 == int32(0) {
				v32 = v4
				return v32
			} else {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
				switch v13 - int32(1) {
				case 0, 1, 2, 3, 4, 5, 38:
					v22 = int32(16)
				default:
					v22 = int32(0)
				case 9, 11:
					v22 = int32(8)
				case 20, 21, 22:
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
					if v16 != 0 {
						v18 = v16
					} else {
						v18 = int32(12)
					}
					v22 = v18
				case 37:
					v22 = int32(12)
				}
				if l2 != v22 {
					v32 = v4
					return v32
				} else {
					v24 = int32(0)
					v27 = F_wolfSSL_EVP_CipherInit(m, l0, v24, v24, l1, int32(-1))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						v32 = v27
						return v32
					}
				}
			}
		}
	}
}
func F_wolfSSL_EVP_CIPHER_CTX_set_padding(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if l1 != 0 {
			v12 = int32(0)
		} else {
			v12 = int32(256)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v7&int32(-257) | v12
		return int32(1)
	}
}
func F_wolfSSL_EVP_DigestVerifyInit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v6 = int32(0)
	if l0 == v6 {
		v17 = v6
		return v17
	} else {
		if l2 == int32(0) {
			v17 = v6
			return v17
		} else {
			if l4 == int32(0) {
				v17 = v6
				return v17
			} else {
				v13 = F_wolfSSL_evp_digest_pk_init(m, l0, l1, l2, l3, l4)
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					v17 = v13
					return v17
				}
			}
		}
	}
}
func F_wolfSSL_EVP_MD_pkey_type(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813334, 0, 1))))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v10 == int32(0) {
		v33 = v9
		v34 = v10
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v34-v33 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	goto L4
L6:
	;
	if v9 != v10 {
		v33 = v9
		v34 = v10
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v18 = l0 + int32(1)
	v19 = int32(8813335)
	goto L8
L8:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v23 == int32(0) {
		v33 = v22
		v34 = v23
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v33 = v22
	v34 = v23
	goto L5
L10:
	;
	v26 = int32(1)
	if v22 == v23 {
		v18 = v18 + v26
		v19 = v19 + v26
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	return int32(99)
L13:
	;
	goto L14
L14:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8819077, 0, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v44 == int32(0) {
		v67 = v43
		v68 = v44
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v68-v67 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L16:
	;
	goto L15
L17:
	;
	if v43 != v44 {
		v67 = v43
		v68 = v44
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v52 = l0 + int32(1)
	v53 = int32(8819078)
	goto L19
L19:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v57 == int32(0) {
		v67 = v56
		v68 = v57
		goto L16
	} else {
		goto L21
	}
L20:
	;
	v67 = v56
	v68 = v57
	goto L16
L21:
	;
	v60 = int32(1)
	if v56 == v57 {
		v52 = v52 + v60
		v53 = v53 + v60
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	return int32(65)
L24:
	;
	goto L25
L25:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814951, 0, 1))))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v78 == int32(0) {
		v101 = v77
		v102 = v78
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v102-v101 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L27:
	;
	goto L26
L28:
	;
	if v77 != v78 {
		v101 = v77
		v102 = v78
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v86 = l0 + int32(1)
	v87 = int32(8814952)
	goto L30
L30:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v91 == int32(0) {
		v101 = v90
		v102 = v91
		goto L27
	} else {
		goto L32
	}
L31:
	;
	v101 = v90
	v102 = v91
	goto L27
L32:
	;
	v94 = int32(1)
	if v90 == v91 {
		v86 = v86 + v94
		v87 = v87 + v94
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	return int32(671)
L35:
	;
	goto L36
L36:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812339, 0, 1))))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v112 == int32(0) {
		v135 = v111
		v136 = v112
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v136-v135 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L38:
	;
	goto L37
L39:
	;
	if v111 != v112 {
		v135 = v111
		v136 = v112
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v120 = l0 + int32(1)
	v121 = int32(8812340)
	goto L41
L41:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	if v125 == int32(0) {
		v135 = v124
		v136 = v125
		goto L38
	} else {
		goto L43
	}
L42:
	;
	v135 = v124
	v136 = v125
	goto L38
L43:
	;
	v128 = int32(1)
	if v124 == v125 {
		v120 = v120 + v128
		v121 = v121 + v128
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	return int32(668)
L46:
	;
	goto L47
L47:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8814540, 0, 1))))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v146 == int32(0) {
		v169 = v145
		v170 = v146
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v170-v169 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L49:
	;
	goto L48
L50:
	;
	if v145 != v146 {
		v169 = v145
		v170 = v146
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v154 = l0 + int32(1)
	v155 = int32(8814541)
	goto L52
L52:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if v159 == int32(0) {
		v169 = v158
		v170 = v159
		goto L49
	} else {
		goto L54
	}
L53:
	;
	v169 = v158
	v170 = v159
	goto L49
L54:
	;
	v162 = int32(1)
	if v158 == v159 {
		v154 = v154 + v162
		v155 = v155 + v162
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	return int32(669)
L57:
	;
	goto L58
L58:
	;
	v176 = int32(0)
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817854, 0, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v182 == v176 {
		v205 = v181
		v206 = v182
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if v206-v205 != 0 {
		goto L67
	} else {
		goto L68
	}
L60:
	;
	goto L59
L61:
	;
	if v181 != v182 {
		v205 = v181
		v206 = v182
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v190 = l0 + int32(1)
	v191 = int32(8817855)
	goto L63
L63:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	if v195 == int32(0) {
		v205 = v194
		v206 = v195
		goto L60
	} else {
		goto L65
	}
L64:
	;
	v205 = v194
	v206 = v195
	goto L60
L65:
	;
	v198 = int32(1)
	if v194 == v195 {
		v190 = v190 + v198
		v191 = v191 + v198
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v208 = v176
	goto L69
L68:
	;
	v208 = int32(670)
	goto L69
L69:
	;
	return v208
}
func F_wolfSSL_EVP_PKEY_CTX_new(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v3 = int32(0)
	if l0 == v3 {
		v35 = v3
		return v35
	} else {
		if l1 != 0 {
			v35 = v3
			return v35
		} else {
			v7 = F_wolfSSL_Malloc(m, int32(36))
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return int32(0)
			} else {
				if v7 == int32(0) {
					v35 = v3
				} else {
					v13, v13__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v7, int32(4), v13, v13__h)
					base.Simd_p_v128_store(m, v7, int32(20), v13, v13__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l0
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					if v20 == int32(0) {
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
						if v23 == int32(0) {
						} else {
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v26
						}
					}
					v33 = base.AtomicRmwAdd32(m, l0+int32(16), int32(0), int32(1))
					v35 = v7
				}
				return v35
			}
		}
	}
}
func F_wolfSSL_EVP_PKEY_encrypt_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	v2 = int32(0)
	if l0 == v2 {
		v15 = v2
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v6 == int32(0) {
			v15 = v2
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			if v9 != int32(16) {
				v15 = v2
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(64)
				v15 = int32(1)
			}
		}
	}
	return v15
}
func F_wolfSSL_EVP_PKEY_new_ex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	v4 = F_wolfSSL_Malloc(m, int32(92))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 == int32(0) {
			return int32(0)
		} else {
			base.MemoryFill(m, v4+int32(8), int32(0), int32(84))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = int32(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = l0
			v23 = F_wc_InitRng_ex(m, v4+int32(36), l0, int32(-2))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				if v23 != 0 {
					F_wolfSSL_Free(m, v4)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(16))), 0, 4))) = int32(1)
					return v4
				}
			}
		}
	}
}
func F_wolfSSL_EVP_PKEY_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	v2 = int32(0)
	if l0 == v2 {
		v198 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v198
L2:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v5 - int32(16) {
	case 0:
		goto L4
	default:
		v198 = v2
		goto L1
	case 2:
		goto L3
	}
L3:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v132 == int32(0) {
		v198 = v2
		goto L1
	} else {
		goto L67
	}
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v8 == int32(0) {
		v198 = v2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 1))))
	if v11&int32(1) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if v8 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L8
L8:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
	if v125 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L9:
	;
	if v122 != int32(1) {
		v198 = v2
		goto L1
	} else {
		goto L62
	}
L10:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v21 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L11:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
	if v18 != 0 {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v122 = int32(-1)
	goto L9
L14:
	;
	goto L13
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16488, 4))) = int32(0)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	if v49 != 0 {
		goto L24
	} else {
		goto L25
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16488, 4))) = int32(0)
	v122 = int32(-1)
	goto L9
L17:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v31 == int32(0) {
		goto L15
	} else {
		goto L21
	}
L18:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v24 == int32(0) {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v27 = F_sp_copy(m, v24, v18)
	mBase = m.M
	if v27 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if v34 == int32(0) {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v39 = F_sp_copy(m, v34, v18+int32(2060))
	mBase = m.M
	if v39 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	goto L16
L24:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v50 != 0 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if v60 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16488, 4))) = int32(1)
	goto L26
L28:
	;
	v53 = F_sp_copy(m, v50, v18+int32(4120))
	mBase = m.M
	if v53 == int32(0) {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v122 = int32(-1)
	goto L9
L31:
	;
	goto L30
L32:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if v71 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L33:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v63 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v66 = F_sp_copy(m, v63, v18+int32(6180))
	mBase = m.M
	if v66 == int32(0) {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v122 = int32(-1)
	goto L9
L37:
	;
	goto L36
L38:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	if v82 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if v74 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v77 = F_sp_copy(m, v74, v18+int32(8240))
	mBase = m.M
	if v77 == int32(0) {
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v122 = int32(-1)
	goto L9
L43:
	;
	goto L42
L44:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
	if v93 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	if v85 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v88 = F_sp_copy(m, v85, v18+int32(10300))
	mBase = m.M
	if v88 == int32(0) {
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v122 = int32(-1)
	goto L9
L49:
	;
	goto L48
L50:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
	if v104 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L51:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v96 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v99 = F_sp_copy(m, v96, v18+int32(12360))
	mBase = m.M
	if v99 == int32(0) {
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v122 = int32(-1)
	goto L9
L55:
	;
	goto L54
L56:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 1))))
	v116 = int32(1)
	v117 = v115 | v116
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 1))) = uint8(v117)
	v122 = v116
	goto L9
L57:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	if v107 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v110 = F_sp_copy(m, v107, v18+int32(14420))
	mBase = m.M
	if v110 == int32(0) {
		goto L56
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v122 = int32(-1)
	goto L9
L61:
	;
	goto L60
L62:
	;
	goto L8
L63:
	;
	return v130
L64:
	;
	v130 = int32(-173)
	goto L63
L65:
	;
	goto L66
L66:
	;
	v129 = F_sp_unsigned_bin_size(m, v125)
	mBase = m.M
	v130 = v129
	goto L63
L67:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4)))
	if v135 == int32(0) {
		v198 = v2
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v138 = int32(0)
	v140, v140__h = 0x0, 0x0
	v141 = m.G0
	v143 = v141 - int32(208)
	m.G0 = v143
	if v135 == v138 {
		v193 = v138
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v198 = v193
	goto L1
L70:
	;
	m.G0 = v143 + int32(208)
	goto L69
L71:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4)))
	if v147 == int32(0) {
		v193 = v138
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 32, 8))) = int64(0)
	v153, v153__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v143, int32(16), v153, v153__h)
	v156 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 40, 4))) = v156
	base.Simd_p_v128_store(m, v143, v156, v140, v140__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 32, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 28, 4))) = v143 + int32(48)
	v166 = F_wc_ecc_curve_load(m, v147, v143, int32(8))
	mBase = m.M
	if v166 == v156 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 16, 4)))
	v170 = F_sp_count_bits(m, v169)
	mBase = m.M
	F_wc_ecc_curve_free(m, v143)
	mBase = m.M
	v172 = v170
	goto L75
L74:
	;
	v172 = v166
	goto L75
L75:
	;
	v175 = int32(3)
	if v150<<(uint(v175)%32) < v172 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v180 = (v172 + int32(7)) >> (uint(v175) % 32)
	goto L78
L77:
	;
	v180 = v150
	goto L78
L78:
	;
	v183 = int32(7)
	if v172&v183 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v187 = v183
	goto L81
L80:
	;
	v187 = int32(9)
	goto L81
L81:
	;
	v188 = v180<<(uint(int32(1))%32) + v187
	v193 = v188 - base.B2i32(v188 < int32(130))
	goto L70
}
func F_wolfSSL_EVP_aes_192_cbc(m *base.Module) int32 {
	return int32(15929453)
}
func F_wolfSSL_EVP_aes_192_gcm(m *base.Module) int32 {
	return int32(15921905)
}
func F_wolfSSL_EVP_aes_256_ctr(m *base.Module) int32 {
	return int32(15921953)
}
func F_wolfSSL_EVP_des_cbc(m *base.Module) int32 {
	return int32(15929477)
}
func F_wolfSSL_EVP_sha512_3(m *base.Module) int32 {
	var v2 int32
	_ = v2
	v2 = F_wolfSSL_EVP_get_digestbyname(m, int32(8812438))
	return v2
}
