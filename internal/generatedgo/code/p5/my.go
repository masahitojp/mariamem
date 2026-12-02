package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_aes_crypt_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	if l1 == int32(2) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(15918372)
		v12 = F_wolfSSL_EVP_CIPHER_CTX_new(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v12
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32))), 18520396, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l4)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, v31, l2&int32(1), l3, l4, l5, l6)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v37 != 0 {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						F_wolfSSL_EVP_CIPHER_CTX_free(m, v39)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return v37
						}
					} else {
						return v37
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(15918372)
		v19 = F_wolfSSL_EVP_CIPHER_CTX_new(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v19
			if l2&int32(2) == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(15918416)
			}
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32))), 18520396, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l4)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, v31, l2&int32(1), l3, l4, l5, l6)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v37 != 0 {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						F_wolfSSL_EVP_CIPHER_CTX_free(m, v39)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return v37
						}
					} else {
						return v37
					}
				}
			}
		}
	}
}
func F_my_base64_decode_max_arg_length(m *base.Module) int32 {
	return int32(2147483647)
}
func F_my_bitmap_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	if l1 == int32(0) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893376, 0, 4)))
		v14 = l2 + int32(63)
		v20 = F_my_malloc(m, int32(base.Ui32(v14)>>(uint(int32(3))%32))&int32(536870904), int32(16))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 != 0 {
				v24 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v24)
				v34 = v20
				v35 = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v34
				if l2&int32(63) != 0 {
					v46 = int64(-1) << (uint(base.I64_extend_i32_u(l2)) % 64)
				} else {
					v46 = int64(0)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v46
				v48 = int32(127)
				if base.Ui32(v35) <= base.Ui32(v48) {
					v51 = v48
				} else {
					v51 = v35
				}
				v58 = v34 + int32(base.Ui32(v51)>>(uint(int32(3))%32))&int32(536870904) - int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v58
				if l2 != 0 {
					v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = v61 & (v46 ^ int64(-1))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v74 = v73
					v75 = int32(base.Ui32(v66+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
				} else {
					v74 = v34
					v75 = int32(0)
				}
				if v75 != 0 {
					base.MemoryFill(m, v74, int32(0), v75)
				} else {
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
				return int32(1)
			}
		}
	} else {
		v30 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v30)
		v34 = l1
		v35 = l2 + int32(63)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v34
		if l2&int32(63) != 0 {
			v46 = int64(-1) << (uint(base.I64_extend_i32_u(l2)) % 64)
		} else {
			v46 = int64(0)
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v46
		v48 = int32(127)
		if base.Ui32(v35) <= base.Ui32(v48) {
			v51 = v48
		} else {
			v51 = v35
		}
		v58 = v34 + int32(base.Ui32(v51)>>(uint(int32(3))%32))&int32(536870904) - int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v58
		if l2 != 0 {
			v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = v61 & (v46 ^ int64(-1))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v74 = v73
			v75 = int32(base.Ui32(v66+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
		} else {
			v74 = v34
			v75 = int32(0)
		}
		if v75 != 0 {
			base.MemoryFill(m, v74, int32(0), v75)
		} else {
		}
		return int32(0)
	}
}
func F_my_bytes_to_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v103 int32
	_ = v103
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v108, v108__h uint64
	_, _ = v108, v108__h
	v8 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	if l6 == v8 {
		switch l5 {
		case 0:
			v18 = F_wolfSSL_EVP_get_digestbyname(m, int32(8817347))
			mBase = m.M
			v27 = v18
		case 1:
			v20 = F_wolfSSL_EVP_get_digestbyname(m, int32(8813221))
			mBase = m.M
			v27 = v20
		case 2:
			v22 = F_wolfSSL_EVP_get_digestbyname(m, int32(8810609))
			mBase = m.M
			v27 = v22
		case 3:
			v24 = F_wolfSSL_EVP_get_digestbyname(m, int32(8812810))
			mBase = m.M
			v27 = v24
		case 4:
			v26 = F_wolfSSL_EVP_get_digestbyname(m, int32(8816124))
			mBase = m.M
			v27 = v26
		default:
			v27 = int32(0)
		}
		v30 = int32(0)
		v31 = m.G0
		v33 = v31 - int32(144)
		m.G0 = v33
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 140, 4))) = v30
		base.MemoryFill(m, v33, v30, int32(140))
		v40 = F_wc_EncryptedInfoGet(m, v33, int32(15927337))
		mBase = m.M
		if v30 <= v40 {
			if l1 == int32(0) {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
				v62 = v45
				if int32(0) <= v62 {
				} else {
				}
			} else {
				v46 = int32(0)
				v50 = F_wolfSSL_EVP_get_hashinfo(m, v27, v33+int32(140), v46)
				mBase = m.M
				if v50 == v46 {
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 140, 4)))
					v58 = F_wc_PBKDF1_ex(m, l3, v53, l4, v54, l1, l2, l0, int32(8), int32(1), v56, int32(0))
					mBase = m.M
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
					if v58 != 0 {
						v60 = v58
					} else {
						v60 = v59
					}
					v62 = v60
					if int32(0) <= v62 {
					} else {
					}
				}
			}
		} else {
		}
		m.G0 = v33 + int32(144)
	} else {
		switch l5 {
		case 0:
			v72 = F_wolfSSL_EVP_get_digestbyname(m, int32(8817347))
			mBase = m.M
			v81 = v72
		case 1:
			v74 = F_wolfSSL_EVP_get_digestbyname(m, int32(8813221))
			mBase = m.M
			v81 = v74
		case 2:
			v76 = F_wolfSSL_EVP_get_digestbyname(m, int32(8810609))
			mBase = m.M
			v81 = v76
		case 3:
			v78 = F_wolfSSL_EVP_get_digestbyname(m, int32(8812810))
			mBase = m.M
			v81 = v78
		case 4:
			v80 = F_wolfSSL_EVP_get_digestbyname(m, int32(8816124))
			mBase = m.M
			v81 = v80
		default:
			v81 = v8
		}
		if l1 == int32(0) {
			v93 = int32(8951523)
			v94 = int32(0)
		} else {
			if l2 != int32(-1) {
				v93 = l1
				v94 = l2
			} else {
				v92 = F_strlen(m, l1)
				mBase = m.M
				v93 = l1
				v94 = v92
			}
		}
		v95 = F_EvpMd2MacType(m, v81)
		mBase = m.M
		v96 = F_wc_PBKDF2(m, v12, v93, v94, l0, int32(8), l6, int32(48), v95)
		mBase = m.M
		v99 = int32(16)
		v103 = int32(0)
		base.Simd_p_fx724(m, v12, l3, l4)
	}
	m.G0 = v12 + int32(48)
	return
}
func F_my_coll_init_simple(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v339 int32
	_ = v339
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	v3 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v15 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v20 = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v21 == v20 {
		v360 = v20
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v360 | v361
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v364)), 0, 1))))
	v369 = v366
	v372 = int32(-256)
	goto L138
L5:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 65, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 97, 1))))
	if base.Ui32(v24) < base.Ui32(v25) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 66, 1))))
	if base.Ui32(v25) < base.Ui32(v29) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v32 = v3
	goto L8
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v33&int32(28311552) != 0 {
		v360 = v32
		goto L4
	} else {
		goto L12
	}
L9:
	;
	v31 = int32(1024)
	goto L11
L10:
	;
	v31 = int32(0)
	goto L11
L11:
	;
	v32 = v31
	goto L8
L12:
	;
	v37 = v33 & int32(131072)
	if v37 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v82 = v32 | v78
	if v32 != 0 {
		v339 = v82
		goto L39
	} else {
		goto L40
	}
L14:
	;
	v44 = int32(0)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 49, 1))))
	if base.Ui32(v45) <= base.Ui32(v43) {
		v78 = v44
		v81 = v43
		goto L13
	} else {
		goto L19
	}
L15:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 1))))
	v43 = v38
	goto L14
L16:
	;
	goto L17
L17:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 1))))
	if base.Ui32(v40) < base.Ui32(v39) {
		v43 = v39
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v78 = int32(0)
	v81 = v39
	goto L13
L19:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 50, 1))))
	if base.Ui32(v47) <= base.Ui32(v45) {
		v78 = v44
		v81 = v43
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 51, 1))))
	if base.Ui32(v49) <= base.Ui32(v47) {
		v78 = v44
		v81 = v43
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 1))))
	if base.Ui32(v51) <= base.Ui32(v49) {
		v78 = v44
		v81 = v43
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 53, 1))))
	if base.Ui32(v53) <= base.Ui32(v51) {
		v78 = v44
		v81 = v43
		goto L13
	} else {
		goto L23
	}
L23:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 54, 1))))
	if base.Ui32(v55) <= base.Ui32(v53) {
		v78 = v44
		v81 = v43
		goto L13
	} else {
		goto L24
	}
L24:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 55, 1))))
	if base.Ui32(v57) <= base.Ui32(v55) {
		v78 = v44
		v81 = v43
		goto L13
	} else {
		goto L25
	}
L25:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 1))))
	if base.Ui32(v59) <= base.Ui32(v57) {
		v78 = v44
		v81 = v43
		goto L13
	} else {
		goto L26
	}
L26:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 57, 1))))
	if base.Ui32(v61) <= base.Ui32(v59) {
		v78 = v44
		v81 = v43
		goto L13
	} else {
		goto L27
	}
L27:
	;
	if v37 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 46, 1))))
	if base.Ui32(v71) <= base.Ui32(v68&int32(255)) {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 45, 1))))
	v68 = v63
	goto L28
L30:
	;
	goto L31
L31:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 45, 1))))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 1))))
	if base.Ui32(v65) < base.Ui32(v64) {
		v68 = v64
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v78 = int32(8388608)
	v81 = v43
	goto L13
L33:
	;
	v78 = int32(8388608)
	v81 = v43
	goto L13
L34:
	;
	goto L35
L35:
	;
	if base.Ui32(v71) < base.Ui32(v43) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v77 = int32(25165824)
	goto L38
L37:
	;
	v77 = int32(8388608)
	goto L38
L38:
	;
	v78 = v77
	v81 = v43
	goto L13
L39:
	;
	v360 = v339
	goto L4
L40:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 90, 1))))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 95, 1))))
	if base.Ui32(v84) <= base.Ui32(v83) {
		v339 = v82
		goto L39
	} else {
		goto L41
	}
L41:
	;
	if v37 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 1))))
	if base.Ui32(v81) <= base.Ui32(v88) {
		v339 = v82
		goto L39
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 57, 1))))
	if base.Ui32(v24) <= base.Ui32(v90) {
		v339 = v82
		goto L39
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 49, 1))))
	if base.Ui32(v92) <= base.Ui32(v81) {
		v339 = v82
		goto L39
	} else {
		goto L47
	}
L47:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 50, 1))))
	if base.Ui32(v94) <= base.Ui32(v92) {
		v339 = v82
		goto L39
	} else {
		goto L48
	}
L48:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 51, 1))))
	if base.Ui32(v96) <= base.Ui32(v94) {
		v339 = v82
		goto L39
	} else {
		goto L49
	}
L49:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 1))))
	if base.Ui32(v98) <= base.Ui32(v96) {
		v339 = v82
		goto L39
	} else {
		goto L50
	}
L50:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 53, 1))))
	if base.Ui32(v100) <= base.Ui32(v98) {
		v339 = v82
		goto L39
	} else {
		goto L51
	}
L51:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 54, 1))))
	if base.Ui32(v102) <= base.Ui32(v100) {
		v339 = v82
		goto L39
	} else {
		goto L52
	}
L52:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 55, 1))))
	if base.Ui32(v104) <= base.Ui32(v102) {
		v339 = v82
		goto L39
	} else {
		goto L53
	}
L53:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 1))))
	if base.Ui32(v106) <= base.Ui32(v104) {
		v339 = v82
		goto L39
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(v90) <= base.Ui32(v106) {
		v339 = v82
		goto L39
	} else {
		goto L55
	}
L55:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 66, 1))))
	if base.Ui32(v109) <= base.Ui32(v24) {
		v339 = v82
		goto L39
	} else {
		goto L56
	}
L56:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 67, 1))))
	if base.Ui32(v111) <= base.Ui32(v109) {
		v339 = v82
		goto L39
	} else {
		goto L57
	}
L57:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 1))))
	if base.Ui32(v113) <= base.Ui32(v111) {
		v339 = v82
		goto L39
	} else {
		goto L58
	}
L58:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 69, 1))))
	if base.Ui32(v115) <= base.Ui32(v113) {
		v339 = v82
		goto L39
	} else {
		goto L59
	}
L59:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 1))))
	if base.Ui32(v117) <= base.Ui32(v115) {
		v339 = v82
		goto L39
	} else {
		goto L60
	}
L60:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 71, 1))))
	if base.Ui32(v119) <= base.Ui32(v117) {
		v339 = v82
		goto L39
	} else {
		goto L61
	}
L61:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 1))))
	if base.Ui32(v121) <= base.Ui32(v119) {
		v339 = v82
		goto L39
	} else {
		goto L62
	}
L62:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 73, 1))))
	if base.Ui32(v123) <= base.Ui32(v121) {
		v339 = v82
		goto L39
	} else {
		goto L63
	}
L63:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
	if base.Ui32(v125) <= base.Ui32(v123) {
		v339 = v82
		goto L39
	} else {
		goto L64
	}
L64:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 75, 1))))
	if base.Ui32(v127) <= base.Ui32(v125) {
		v339 = v82
		goto L39
	} else {
		goto L65
	}
L65:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 1))))
	if base.Ui32(v129) <= base.Ui32(v127) {
		v339 = v82
		goto L39
	} else {
		goto L66
	}
L66:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 77, 1))))
	if base.Ui32(v131) <= base.Ui32(v129) {
		v339 = v82
		goto L39
	} else {
		goto L67
	}
L67:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 78, 1))))
	if base.Ui32(v133) <= base.Ui32(v131) {
		v339 = v82
		goto L39
	} else {
		goto L68
	}
L68:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 79, 1))))
	if base.Ui32(v135) <= base.Ui32(v133) {
		v339 = v82
		goto L39
	} else {
		goto L69
	}
L69:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 1))))
	if base.Ui32(v137) <= base.Ui32(v135) {
		v339 = v82
		goto L39
	} else {
		goto L70
	}
L70:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 81, 1))))
	if base.Ui32(v139) <= base.Ui32(v137) {
		v339 = v82
		goto L39
	} else {
		goto L71
	}
L71:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 82, 1))))
	if base.Ui32(v141) <= base.Ui32(v139) {
		v339 = v82
		goto L39
	} else {
		goto L72
	}
L72:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 83, 1))))
	if base.Ui32(v143) <= base.Ui32(v141) {
		v339 = v82
		goto L39
	} else {
		goto L73
	}
L73:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 1))))
	if base.Ui32(v145) <= base.Ui32(v143) {
		v339 = v82
		goto L39
	} else {
		goto L74
	}
L74:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 85, 1))))
	if base.Ui32(v147) <= base.Ui32(v145) {
		v339 = v82
		goto L39
	} else {
		goto L75
	}
L75:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 86, 1))))
	if base.Ui32(v149) <= base.Ui32(v147) {
		v339 = v82
		goto L39
	} else {
		goto L76
	}
L76:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 87, 1))))
	if base.Ui32(v151) <= base.Ui32(v149) {
		v339 = v82
		goto L39
	} else {
		goto L77
	}
L77:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 1))))
	if base.Ui32(v153) <= base.Ui32(v151) {
		v339 = v82
		goto L39
	} else {
		goto L78
	}
L78:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 89, 1))))
	if base.Ui32(v155) <= base.Ui32(v153) {
		v339 = v82
		goto L39
	} else {
		goto L79
	}
L79:
	;
	if base.Ui32(v83) <= base.Ui32(v155) {
		v339 = v82
		goto L39
	} else {
		goto L80
	}
L80:
	;
	v158 = int32(1)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 65, 1))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 97, 1))))
	if v160 != v161 {
		v238 = v158
		goto L81
	} else {
		goto L82
	}
L81:
	;
	if v238 != 0 {
		v339 = v82
		goto L39
	} else {
		goto L107
	}
L82:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 66, 1))))
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 98, 1))))
	if v163 != v164 {
		v238 = v158
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 67, 1))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 99, 1))))
	if v166 != v167 {
		v238 = v158
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 68, 1))))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 100, 1))))
	if v169 != v170 {
		v238 = v158
		goto L81
	} else {
		goto L85
	}
L85:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 69, 1))))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 101, 1))))
	if v172 != v173 {
		v238 = v158
		goto L81
	} else {
		goto L86
	}
L86:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 70, 1))))
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 102, 1))))
	if v175 != v176 {
		v238 = v158
		goto L81
	} else {
		goto L87
	}
L87:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 71, 1))))
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 103, 1))))
	if v178 != v179 {
		v238 = v158
		goto L81
	} else {
		goto L88
	}
L88:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 72, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 104, 1))))
	if v181 != v182 {
		v238 = v158
		goto L81
	} else {
		goto L89
	}
L89:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 73, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 105, 1))))
	if v184 != v185 {
		v238 = v158
		goto L81
	} else {
		goto L90
	}
L90:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 74, 1))))
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 106, 1))))
	if v187 != v188 {
		v238 = v158
		goto L81
	} else {
		goto L91
	}
L91:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 75, 1))))
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 107, 1))))
	if v190 != v191 {
		v238 = v158
		goto L81
	} else {
		goto L92
	}
L92:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 76, 1))))
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 108, 1))))
	if v193 != v194 {
		v238 = v158
		goto L81
	} else {
		goto L93
	}
L93:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 77, 1))))
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 109, 1))))
	if v196 != v197 {
		v238 = v158
		goto L81
	} else {
		goto L94
	}
L94:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 78, 1))))
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 110, 1))))
	if v199 != v200 {
		v238 = v158
		goto L81
	} else {
		goto L95
	}
L95:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 79, 1))))
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 111, 1))))
	if v202 != v203 {
		v238 = v158
		goto L81
	} else {
		goto L96
	}
L96:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 80, 1))))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 112, 1))))
	if v205 != v206 {
		v238 = v158
		goto L81
	} else {
		goto L97
	}
L97:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 81, 1))))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 113, 1))))
	if v208 != v209 {
		v238 = v158
		goto L81
	} else {
		goto L98
	}
L98:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 82, 1))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 114, 1))))
	if v211 != v212 {
		v238 = v158
		goto L81
	} else {
		goto L99
	}
L99:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 83, 1))))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 115, 1))))
	if v214 != v215 {
		v238 = v158
		goto L81
	} else {
		goto L100
	}
L100:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 84, 1))))
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 116, 1))))
	if v217 != v218 {
		v238 = v158
		goto L81
	} else {
		goto L101
	}
L101:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 85, 1))))
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 117, 1))))
	if v220 != v221 {
		v238 = v158
		goto L81
	} else {
		goto L102
	}
L102:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 86, 1))))
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 118, 1))))
	if v223 != v224 {
		v238 = v158
		goto L81
	} else {
		goto L103
	}
L103:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 87, 1))))
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 119, 1))))
	if v226 != v227 {
		v238 = v158
		goto L81
	} else {
		goto L104
	}
L104:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 88, 1))))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 120, 1))))
	if v229 != v230 {
		v238 = v158
		goto L81
	} else {
		goto L105
	}
L105:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 89, 1))))
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 121, 1))))
	if v232 != v233 {
		v238 = v158
		goto L81
	} else {
		goto L106
	}
L106:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 90, 1))))
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 122, 1))))
	v238 = base.B2i32(v235 != v236)
	goto L81
L107:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 47, 1))))
	if base.Ui32(v81) <= base.Ui32(v239) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v339 = v78 | int32(2097152)
	goto L39
L109:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 58, 1))))
	if base.Ui32(v241) <= base.Ui32(v90) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 1))))
	if base.Ui32(v24) <= base.Ui32(v243) {
		goto L108
	} else {
		goto L111
	}
L111:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 91, 1))))
	if base.Ui32(v245) <= base.Ui32(v83) {
		goto L108
	} else {
		goto L112
	}
L112:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 1))))
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 123, 1))))
	if base.Ui32(v248) <= base.Ui32(v247) {
		goto L108
	} else {
		goto L113
	}
L113:
	;
	v256 = int32(0)
	goto L114
L114:
	;
	v265 = v21 + v256
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))))
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(1))), 0, 1))))
	if base.Ui32(v269) <= base.Ui32(v266) {
		goto L108
	} else {
		goto L116
	}
L115:
	;
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 59, 1))))
	if base.Ui32(v287) <= base.Ui32(v241) {
		goto L108
	} else {
		goto L123
	}
L116:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(2))), 0, 1))))
	if base.Ui32(v273) <= base.Ui32(v269) {
		goto L108
	} else {
		goto L117
	}
L117:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(3))), 0, 1))))
	if base.Ui32(v277) <= base.Ui32(v273) {
		goto L108
	} else {
		goto L118
	}
L118:
	;
	if v256 != int32(44) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v281 = int32(4)
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+v281)), 0, 1))))
	if base.Ui32(v285) <= base.Ui32(v277) {
		goto L108
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	goto L115
L122:
	;
	v256 = v256 + v281
	goto L114
L123:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 1))))
	if base.Ui32(v289) <= base.Ui32(v287) {
		goto L108
	} else {
		goto L124
	}
L124:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 61, 1))))
	if base.Ui32(v291) <= base.Ui32(v289) {
		goto L108
	} else {
		goto L125
	}
L125:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 62, 1))))
	if base.Ui32(v293) <= base.Ui32(v291) {
		goto L108
	} else {
		goto L126
	}
L126:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 63, 1))))
	if base.Ui32(v295) <= base.Ui32(v293) {
		goto L108
	} else {
		goto L127
	}
L127:
	;
	if base.Ui32(v243) <= base.Ui32(v295) {
		goto L108
	} else {
		goto L128
	}
L128:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 1))))
	if base.Ui32(v298) <= base.Ui32(v245) {
		goto L108
	} else {
		goto L129
	}
L129:
	;
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 93, 1))))
	if base.Ui32(v300) <= base.Ui32(v298) {
		goto L108
	} else {
		goto L130
	}
L130:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 94, 1))))
	if base.Ui32(v302) <= base.Ui32(v300) {
		goto L108
	} else {
		goto L131
	}
L131:
	;
	if base.Ui32(v84) <= base.Ui32(v302) {
		goto L108
	} else {
		goto L132
	}
L132:
	;
	if base.Ui32(v247) <= base.Ui32(v84) {
		goto L108
	} else {
		goto L133
	}
L133:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 124, 1))))
	if base.Ui32(v306) <= base.Ui32(v248) {
		goto L108
	} else {
		goto L134
	}
L134:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 125, 1))))
	if base.Ui32(v308) <= base.Ui32(v306) {
		goto L108
	} else {
		goto L135
	}
L135:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 126, 1))))
	if base.Ui32(v310) <= base.Ui32(v308) {
		goto L108
	} else {
		goto L136
	}
L136:
	;
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 127, 1))))
	if base.Ui32(v312) <= base.Ui32(v310) {
		goto L108
	} else {
		goto L137
	}
L137:
	;
	v360 = v78 | int32(1048576)
	goto L4
L138:
	;
	v382 = v372 + v15
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(256))), 0, 1))))
	if base.Ui32(v369&int32(255)) < base.Ui32(v385) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	return int32(0)
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v372 + int32(256)
	v392 = v385
	goto L142
L141:
	;
	v392 = v369
	goto L142
L142:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(257))), 0, 1))))
	if base.Ui32(v392&int32(255)) < base.Ui32(v395) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v372 + int32(257)
	v402 = v395
	goto L145
L144:
	;
	v402 = v392
	goto L145
L145:
	;
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(258))), 0, 1))))
	if base.Ui32(v402&int32(255)) < base.Ui32(v405) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v372 + int32(258)
	v412 = v405
	goto L148
L147:
	;
	v412 = v402
	goto L148
L148:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(259))), 0, 1))))
	if base.Ui32(v412&int32(255)) < base.Ui32(v415) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v372 + int32(259)
	v422 = v415
	goto L151
L150:
	;
	v422 = v412
	goto L151
L151:
	;
	v424 = v372 + int32(4)
	if v424 != 0 {
		v369 = v422
		v372 = v424
		goto L138
	} else {
		goto L152
	}
L152:
	;
	goto L139
}
func F_my_convert_using_func(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = l0 + l1
	v20 = l4 + l5
	v26 = l4
	v27 = int32(0)
	v32 = l0
	goto L1
L1:
	;
	v38 = m.T0[l7].(func(*base.Module, int32, int32, int32, int32) int32)(m, l6, v17+int32(12), v26, v20)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v26 = v62
	v27 = v120
	v32 = v116 + v32
	goto L1
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v100
	m.G0 = v17 + int32(16)
	return v32 - l0
L5:
	;
	v65 = m.T0[l3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v64, v32, v19)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L6
	} else {
		goto L19
	}
L6:
	;
	return int32(0)
L7:
	;
	if int32(0) < v38 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v62 = v38 + v26
	v63 = v27
	v64 = v45
	goto L5
L9:
	;
	goto L10
L10:
	;
	if v38 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v62 = v59
	v63 = v27 + int32(1)
	v64 = v58
	goto L5
L12:
	;
	if base.Ui32(int32(-100)) <= base.Ui32(v38) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v53 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v53
	v58 = v53
	v59 = v26 + int32(1)
	goto L11
L15:
	;
	v48 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v48
	v58 = v48
	v59 = v26 - v38
	goto L11
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(v20) <= base.Ui32(v26) {
		v100 = v27
		goto L4
	} else {
		goto L18
	}
L18:
	;
	goto L14
L19:
	;
	if int32(0) < v65 {
		v116 = v65
		v120 = v63
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v70 = v65
	v74 = v63
	goto L21
L21:
	;
	if v70 != 0 {
		v100 = v74
		goto L4
	} else {
		goto L23
	}
L22:
	;
	v116 = v91
	v120 = v89
	goto L3
L23:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if v83 == int32(63) {
		v100 = v74
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v86 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v86
	v89 = v74 + int32(1)
	v91 = m.T0[l3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v86, v32, v19)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	if v91 <= int32(0) {
		v70 = v91
		v74 = v89
		goto L21
	} else {
		goto L26
	}
L26:
	;
	goto L22
}
func F_my_fill_mb2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	v11 = l1 + l2
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, v9+int32(6), v9+v8)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return
	} else {
		if int32(0) <= l2-v18 {
			v25 = l1
			for {
				if v18 != 0 {
					base.MemoryCopy(m, v25, v9+int32(6), v18)
				} else {
				}
				v33 = v18 + v25
				if base.Ui32(v33) <= base.Ui32(v11-v18) {
					v25 = v33
					continue
				} else {
					break
				}
				break
			}
			v36 = v33
		} else {
			v36 = l1
		}
		if v36 == v11 {
		} else {
			v42 = v11 - v36
			if v42 == int32(0) {
			} else {
				base.MemoryFill(m, v36, int32(0), v42)
			}
		}
		m.G0 = v9 + int32(16)
		return
	}
}
func F_my_get_stack_bounds(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v47 int64
	_ = v47
	var v51 int64
	_ = v51
	var v55 int64
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	v16 = m.G1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
	v20 = m.G0
	v22 = v20 - int32(48)
	v24 = v22 + int32(16)
	v25 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v25
	v28 = v22 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v25
	v32 = v22 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8))) = v25
	v36 = v22 + int32(40)
	v37 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8))) = v25
	v42 = v14 + int32(4)
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8))) = v43
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(12))), 0, 8))) = v47
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 8))) = v51
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(28))), 0, 8))) = v55
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(36))), 0, 4))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = base.B2i32(int32(2) < v61)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v65
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4)))
	v70 = base.B2i32(v68 == v37)
	if v68 == v37 {
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v68
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v72
	}
	if v68 == v37 {
		v107 = v14 + int32(44)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v107
		v110 = l2 + int32(-8192)
		if base.Ui32(v110) <= base.Ui32(l2) {
			v113 = v110
		} else {
			v113 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v107 - v113
	} else {
		v82 = v14 + int32(4)
		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4)))
		if v83 == int32(0) {
			v92 = int32(28)
		} else {
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(40))), 0, 4))) = v86
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(44))), 0, 4))) = v83 - v86
			v92 = int32(0)
		}
		if v92 == int32(0) {
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v95 + v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v95
			if v95 == int32(0) {
				v107 = v14 + int32(44)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v107
				v110 = l2 + int32(-8192)
				if base.Ui32(v110) <= base.Ui32(l2) {
					v113 = v110
				} else {
					v113 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v107 - v113
			} else {
			}
		} else {
			v107 = v14 + int32(44)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v107
			v110 = l2 + int32(-8192)
			if base.Ui32(v110) <= base.Ui32(l2) {
				v113 = v110
			} else {
				v113 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v107 - v113
		}
	}
	m.G0 = v14 + int32(48)
	return
}
func F_my_instr_mb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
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
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	v8 = int32(0)
	if base.Ui32(l2) < base.Ui32(l4) {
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
	if l4 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return v100
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+l5)), 0, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+l5)), 0, 4))) = int32(0)
	v100 = v84
	goto L4
L6:
	;
	v71 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v71
	v77 = v71
	v81 = int32(4)
	v84 = int32(1)
	v87 = int32(8)
	goto L5
L7:
	;
	if l6 != 0 {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v18 = l2 - l4
	if v18 < int32(0) {
		v100 = v8
		goto L4
	} else {
		goto L11
	}
L10:
	;
	return int32(1)
L11:
	;
	v23 = l1 + v18 + int32(1)
	v26 = l1
	v32 = v8
	goto L12
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v26, l4, l3, l4, int32(0))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	return int32(0)
L14:
	;
	return int32(0)
L15:
	;
	if v37 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v43 = int32(2)
	if l6 == int32(0) {
		v100 = v43
		goto L4
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v57 = int32(1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 88, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32, int32, int32) int32)(m, l0, v26, v23)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L14
	} else {
		goto L21
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v49 = v26 - l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v49
	if l6 == int32(1) {
		v100 = v43
		goto L4
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4))) = v49
	v77 = v49 + l4
	v81 = int32(16)
	v84 = v43
	v87 = int32(20)
	goto L5
L21:
	;
	if v62 <= int32(1) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v66 = v57
	goto L24
L23:
	;
	v66 = v62
	goto L24
L24:
	;
	v67 = v26 + v66
	if base.Ui32(v67) < base.Ui32(v23) {
		v26 = v67
		v32 = v32 + v57
		goto L12
	} else {
		goto L25
	}
L25:
	;
	goto L13
}
func F_my_large_malloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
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
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v131 int32
	_ = v131
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v242 int64
	_ = v242
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v13 = m.G1
	v15 = l1 & int32(16)
	if l1&int32(524288) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v11 + int32(48)
	return v250
L2:
	;
	if v234 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L3:
	;
	v23 = int32(0)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v213 = int32(0)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v218 = F___wrap_mmap(m, v214, int32(3), int32(34), int32(-1))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L66
	} else {
		goto L81
	}
L6:
	;
	v27 = base.B2i32(v23 == int32(1))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916940, 0, 4)))
	v30 = int32(0)
	v32 = v27 | base.B2i32(v29 == v30)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.B2i32(v32 == v30)&base.B2i32(base.Ui32(v29) <= base.Ui32(v35)) == v30 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	if v167 == int32(0) {
		v234 = v173
		goto L2
	} else {
		goto L80
	}
L8:
	;
	v173 = F___wrap_mmap(m, v168, int32(3), v169, int32(-1))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L66
	} else {
		goto L67
	}
L9:
	;
	v167 = int32(0)
	v168 = v35
	v169 = int32(34)
	v170 = v32 ^ int32(1) | v27
	goto L8
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(int32(65536)) <= base.Ui32(v29) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v167 = v29
	v168 = (v29 + v35 - int32(1)) & (int32(0) - v29)
	v169 = v161<<(uint(int32(26))%32) | int32(262178)
	v170 = int32(1)
	goto L8
L13:
	;
	if base.Ui32(int32(16777216)) <= base.Ui32(v29) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	if base.Ui32(int32(256)) <= base.Ui32(v29) {
		goto L41
	} else {
		goto L42
	}
L16:
	;
	if int32(0) <= v29 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(v29) < base.Ui32(int32(8388608)) {
		goto L30
	} else {
		goto L31
	}
L19:
	;
	v61 = int32(2)
	goto L21
L20:
	;
	v61 = int32(3)
	goto L21
L21:
	;
	if base.Ui32(v29) < base.Ui32(int32(1073741824)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v64 = int32(base.Ui32(v29) >> (uint(int32(29)) % 32))
	goto L24
L23:
	;
	v64 = v61
	goto L24
L24:
	;
	if base.Ui32(int32(268435456)) <= base.Ui32(v29) {
		v161 = v64 | int32(4) + int32(24)
		goto L12
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32(v29) < base.Ui32(int32(134217728)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v75 = int32(26)
	goto L28
L27:
	;
	v75 = int32(27)
	goto L28
L28:
	;
	if base.Ui32(int32(67108864)) <= base.Ui32(v29) {
		v161 = v75
		goto L12
	} else {
		goto L29
	}
L29:
	;
	v161 = int32(base.Ui32(v29)>>(uint(int32(25))%32)) + int32(24)
	goto L12
L30:
	;
	v88 = int32(2)
	goto L32
L31:
	;
	v88 = int32(3)
	goto L32
L32:
	;
	if base.Ui32(v29) < base.Ui32(int32(4194304)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v91 = int32(base.Ui32(v29) >> (uint(int32(21)) % 32))
	goto L35
L34:
	;
	v91 = v88
	goto L35
L35:
	;
	if base.Ui32(int32(1048576)) <= base.Ui32(v29) {
		v161 = v91 | int32(4) + int32(16)
		goto L12
	} else {
		goto L36
	}
L36:
	;
	if base.Ui32(v29) < base.Ui32(int32(524288)) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v102 = int32(18)
	goto L39
L38:
	;
	v102 = int32(19)
	goto L39
L39:
	;
	if base.Ui32(int32(262144)) <= base.Ui32(v29) {
		v161 = v102
		goto L12
	} else {
		goto L40
	}
L40:
	;
	v161 = int32(base.Ui32(v29)>>(uint(int32(17))%32)) + int32(16)
	goto L12
L41:
	;
	if base.Ui32(v29) < base.Ui32(int32(32768)) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	if base.Ui32(v29) < base.Ui32(int32(128)) {
		goto L55
	} else {
		goto L56
	}
L44:
	;
	v117 = int32(2)
	goto L46
L45:
	;
	v117 = int32(3)
	goto L46
L46:
	;
	if base.Ui32(v29) < base.Ui32(int32(16384)) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v120 = int32(base.Ui32(v29) >> (uint(int32(13)) % 32))
	goto L49
L48:
	;
	v120 = v117
	goto L49
L49:
	;
	if base.Ui32(int32(4096)) <= base.Ui32(v29) {
		v161 = v120 | int32(4) + int32(8)
		goto L12
	} else {
		goto L50
	}
L50:
	;
	if base.Ui32(v29) < base.Ui32(int32(2048)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v131 = int32(10)
	goto L53
L52:
	;
	v131 = int32(11)
	goto L53
L53:
	;
	if base.Ui32(int32(1024)) <= base.Ui32(v29) {
		v161 = v131
		goto L12
	} else {
		goto L54
	}
L54:
	;
	v161 = int32(base.Ui32(v29)>>(uint(int32(9))%32)) + int32(8)
	goto L12
L55:
	;
	v144 = int32(2)
	goto L57
L56:
	;
	v144 = int32(3)
	goto L57
L57:
	;
	if base.Ui32(v29) < base.Ui32(int32(64)) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v147 = int32(base.Ui32(v29) >> (uint(int32(5)) % 32))
	goto L60
L59:
	;
	v147 = v144
	goto L60
L60:
	;
	if base.Ui32(int32(16)) <= base.Ui32(v29) {
		v161 = v147 | int32(4)
		goto L12
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(v29) < base.Ui32(int32(8)) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v156 = int32(2)
	goto L64
L63:
	;
	v156 = int32(3)
	goto L64
L64:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v29) {
		v161 = v156
		goto L12
	} else {
		goto L65
	}
L65:
	;
	v161 = int32(base.Ui32(v29) >> (uint(int32(1)) % 32))
	goto L12
L66:
	;
	return int32(0)
L67:
	;
	if v173 == int32(-1) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	if v15 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	goto L7
L71:
	;
	v204 = int32(0)
	if v167 == v204 {
		v250 = v204
		goto L1
	} else {
		goto L78
	}
L72:
	;
	if v167 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v168
	F_my_error(m, int32(5), int32(68), v11+int32(32))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L66
	} else {
		goto L77
	}
L74:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v183 != int32(48) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v168
	F_my_printf_error(m, int32(5), int32(8612762), int32(2176), v11+int32(16))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L66
	} else {
		goto L76
	}
L76:
	;
	goto L71
L77:
	;
	goto L71
L78:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v207 == int32(48) {
		v23 = v170
		goto L6
	} else {
		goto L79
	}
L79:
	;
	v250 = v204
	goto L1
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v168
	v234 = v173
	goto L2
L81:
	;
	if v15 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	if v218 != int32(-1) {
		v234 = v218
		goto L2
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	if v218 != int32(-1) {
		v234 = v218
		goto L2
	} else {
		goto L86
	}
L85:
	;
	v250 = v213
	goto L1
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v214
	F_my_error(m, int32(5), int32(68), v11)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L66
	} else {
		goto L87
	}
L87:
	;
	v250 = v213
	goto L1
L88:
	;
	v250 = int32(0)
	goto L1
L89:
	;
	goto L90
L90:
	;
	v242 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519720, 0, 4)))
	m.T0[v245].(func(*base.Module, int64, int32))(m, v242, int32(0))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L66
	} else {
		goto L91
	}
L91:
	;
	v250 = v234
	goto L1
}
func F_my_ll10tostr_mb2_or_mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v66 int64
	_ = v66
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	v6 = int32(0)
	v9 = int64(0)
	v12 = m.G0
	v14 = v12 - int32(80)
	m.G0 = v14
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 1))) = uint8(v6)
	v24 = base.B2i32(v6 <= l3) | base.B2i32(v9 <= l4)
	if v24 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v24 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v25 = l4
	goto L4
L3:
	;
	v25 = v9 - l4
	goto L4
L4:
	;
	if v25 != int64(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v29 = v14 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v25) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v93 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 63, 1))) = uint8(v93)
	v100 = v14 + int32(63)
	goto L1
L8:
	;
	v35 = v29
	v40 = v25
	goto L11
L9:
	;
	v61 = v29
	v66 = v25
	goto L10
L10:
	;
	v73 = v61
	v75 = base.I32_wrap_i64(v66)
	goto L15
L11:
	;
	v44 = v35 - int32(1)
	v46 = base.I64_div_u_s(v40, int64(10))
	v52 = base.I32_wrap_i64(v40+v46*int64(246)) + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v52)
	if base.Ui64(int64(21474836479)) < base.Ui64(v40) {
		v35 = v44
		v40 = v46
		goto L11
	} else {
		goto L13
	}
L12:
	;
	if base.Ui64(v40) < base.Ui64(int64(10)) {
		v100 = v44
		goto L1
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	v61 = v44
	v66 = v46
	goto L10
L15:
	;
	v82 = v73 - int32(1)
	v84 = base.I32_div_u_s(v75, int32(10))
	v89 = v84*int32(246) + v75 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))) = uint8(v89)
	if base.Ui32(int32(9)) < base.Ui32(v75) {
		v73 = v82
		v75 = v84
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v100 = v82
	goto L1
L17:
	;
	goto L16
L18:
	;
	v111 = v100 - int32(1)
	v112 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v112)
	v114 = v111
	goto L20
L19:
	;
	v114 = v100
	goto L20
L20:
	;
	if l2 == int32(0) {
		v149 = l1
		goto L21
	} else {
		goto L22
	}
L21:
	;
	m.G0 = v14 + int32(80)
	return v149 - l1
L22:
	;
	v117 = l2 + l1
	v121 = v114
	v123 = l1
	goto L23
L23:
	;
	v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v129 == int32(0) {
		v149 = v123
		goto L21
	} else {
		goto L25
	}
L24:
	;
	v149 = v142
	goto L21
L25:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 24, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v129, v123, v117)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	return int32(0)
L27:
	;
	if v134 <= int32(0) {
		v149 = v123
		goto L21
	} else {
		goto L28
	}
L28:
	;
	v142 = v123 + v134
	if base.Ui32(v142) < base.Ui32(v117) {
		v121 = v121 + int32(1)
		v123 = v142
		goto L23
	} else {
		goto L29
	}
L29:
	;
	goto L24
}
func F_my_max_str_mb_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v51 int32
	_ = v51
	var v65 int32
	_ = v65
	v5 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v10 = l1 + l2
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v9, l1, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l3 == int32(0) {
		v65 = v5
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return v65
L4:
	;
	if v13 <= int32(0) {
		v65 = v5
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v21 = l1 + v13
	if l3 == int32(1) {
		v51 = v21
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v65 = v51 - l1
	goto L3
L7:
	;
	if base.Ui32(l2) < base.Ui32(v13<<(uint(int32(1))%32)) {
		v51 = v21
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v31 = l1
	v34 = l3 - int32(2)
	goto L9
L9:
	;
	v39 = v31 + v13
	if v13 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v51 = v13 + v39
	goto L6
L11:
	;
	base.MemoryCopy(m, v39, l1, v13)
	goto L13
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(v31+v13*int32(3)) <= base.Ui32(v10) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v34 != int32(0) {
		v31 = v39
		v34 = v34 - int32(1)
		goto L9
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L10
L17:
	;
	goto L16
}
func F_my_md5(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	v9 = F_wc_InitMd5(m, v7)
	v12 = F_wc_Md5Update(m, v7, l1, l2)
	v15 = F_wc_Md5Final(m, v7, l0)
	m.G0 = v7 + int32(112)
	return
}
func F_my_md5_multi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	v5 = m.G0
	v7 = v5 - int32(128)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = l1
	v12 = F_wc_InitMd5(m, v7+int32(12))
	mBase = m.M
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = v15 + int32(4)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v19 != 0 {
		v21 = v15
		v23 = v19
		for {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = v21 + int32(8)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
			v30 = F_wc_Md5Update(m, v7+int32(12), v23, v29)
			mBase = m.M
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = v33 + int32(4)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			if v37 != 0 {
				v21 = v33
				v23 = v37
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v44 = F_wc_Md5Final(m, v7+int32(12), l0)
	mBase = m.M
	m.G0 = v7 + int32(128)
	return
}
func F_my_msync(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int64
	_ = v194
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v208 int64
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v272 int32
	_ = v272
	var v287 int32
	_ = v287
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	if l1&int32(65535) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v301 = F_my_sync(m, l0, int32(0))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L71
	} else {
		goto L72
	}
L2:
	;
	v15 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(28)
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l2 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v23 = (l2 + int32(65535)) & int32(-65536)
	if base.Ui32(l2) <= base.Ui32(v23) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v32 = F___pthread_mutex_lock(m, int32(18916904))
	mBase = m.M
	v33 = int32(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916932, 0, 4)))
	if v35 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v25 = v23 + l1
	if base.Ui32(v23) <= base.Ui32(v25) {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v28 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(48)
	goto L1
L10:
	;
	goto L9
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916928, 0, 4)))
	v40 = v35
	v42 = v33
	goto L14
L12:
	;
	v70 = v33
	goto L13
L13:
	;
	if base.Ui32(l1) < base.Ui32(v25) {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	v51 = int32(1)
	v53 = int32(base.Ui32(v40-v42)>>(uint(v51)%32)) + v42
	v58 = v37 + v53*int32(48)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v62 = base.B2i32(base.Ui32(l1) < base.Ui32(v59+v60))
	if base.Ui32(l1) < base.Ui32(v59+v60) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v70 = v63
	goto L13
L16:
	;
	v63 = v42
	goto L18
L17:
	;
	v63 = v53 + v51
	goto L18
L18:
	;
	if base.Ui32(l1) < base.Ui32(v59+v60) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v64 = v53
	goto L21
L20:
	;
	v64 = v40
	goto L21
L21:
	;
	if base.Ui32(v63) < base.Ui32(v64) {
		v40 = v64
		v42 = v63
		goto L14
	} else {
		goto L22
	}
L22:
	;
	goto L15
L23:
	;
	v79 = v35 - v70
	if base.Ui32(v79) <= base.Ui32(v35) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v35) <= base.Ui32(v70) {
		goto L37
	} else {
		goto L38
	}
L26:
	;
	v82 = v79
	goto L28
L27:
	;
	v82 = int32(0)
	goto L28
L28:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916928, 0, 4)))
	v91 = l1
	v92 = v86 + v70*int32(48)
	v95 = v82 + int32(1)
	goto L29
L29:
	;
	v103 = v95 - int32(1)
	if v103 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L25
L31:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(4))), 0, 4)))
	v124 = v123 + v111
	if base.Ui32(v124) < base.Ui32(v25) {
		v91 = v124
		v92 = v92 + int32(48)
		v95 = v103
		goto L29
	} else {
		goto L36
	}
L32:
	;
	v115 = F___pthread_mutex_unlock(m, int32(18916904))
	mBase = m.M
	v116 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(48)
	goto L1
L33:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(8))), 0, 4)))
	if v108 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	if base.Ui32(v111) <= base.Ui32(v91) {
		goto L31
	} else {
		goto L35
	}
L35:
	;
	goto L32
L36:
	;
	goto L30
L37:
	;
	v287 = F___pthread_mutex_unlock(m, int32(18916904))
	mBase = m.M
	goto L1
L38:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916928, 0, 4)))
	v146 = v142
	v147 = v70
	v148 = v70 * int32(48)
	v150 = v35
	goto L39
L39:
	;
	v155 = v146 + v148
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	if base.Ui32(v25) <= base.Ui32(v156) {
		goto L37
	} else {
		goto L41
	}
L40:
	;
	goto L37
L41:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(8))), 0, 4)))
	if v160 != int32(2) {
		v260 = v146
		v264 = v150
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v272 = v147 + int32(1)
	if base.Ui32(v272) < base.Ui32(v264) {
		v146 = v260
		v147 = v272
		v148 = v148 + int32(48)
		v150 = v264
		goto L39
	} else {
		goto L70
	}
L43:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(24))), 0, 4)))
	if v165 == int32(0) {
		v260 = v146
		v264 = v150
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(16))), 0, 1))))
	if v170&int32(2) == int32(0) {
		v260 = v146
		v264 = v150
		goto L42
	} else {
		goto L45
	}
L45:
	;
	if base.Ui32(l1) < base.Ui32(v156) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L67
L47:
	;
	goto L46
L48:
	;
	v177 = v156
	goto L50
L49:
	;
	v177 = l1
	goto L50
L50:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(4))), 0, 4)))
	v181 = v180 + v156
	if base.Ui32(v181) < base.Ui32(v25) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v183 = v181
	goto L53
L52:
	;
	v183 = v25
	goto L53
L53:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 40, 4)))
	v186 = v184 + v185
	if base.Ui32(v183) < base.Ui32(v186) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v188 = v183
	goto L56
L55:
	;
	v188 = v186
	goto L56
L56:
	;
	if base.Ui32(v188) <= base.Ui32(v177) {
		goto L47
	} else {
		goto L57
	}
L57:
	;
	v190 = m.G1
	v191 = v188 - v177
	if v191 == int32(0) {
		goto L47
	} else {
		goto L58
	}
L58:
	;
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 32, 8)))
	v201 = v191
	v204 = v177
	v208 = v194 + base.I64_extend_i32_u(v177-v184)
	goto L59
L59:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 24, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	v212 = F___wrap_pwrite(m, v211, v204, v201, v208)
	mBase = m.M
	if v212 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L47
L61:
	;
	if v223 != 0 {
		v201 = v223
		v204 = v224
		v208 = v225
		goto L59
	} else {
		goto L66
	}
L62:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	if v215 == int32(27) {
		v223 = v201
		v224 = v204
		v225 = v208
		goto L61
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v223 = v201 - v212
	v224 = v212 + v204
	v225 = v208 + base.I64_extend_i32_u(v212)
	goto L61
L65:
	;
	goto L46
L66:
	;
	goto L60
L67:
	;
	goto L69
L69:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916932, 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18916928, 0, 4)))
	v260 = v256
	v264 = v254
	goto L42
L70:
	;
	goto L40
L71:
	;
	return int32(0)
L72:
	;
	return v301
}
func F_my_net_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v14 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v14
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548368, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v19
	F_my_net_set_read_timeout(m, l0, int32(31536000))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		F_my_net_set_write_timeout(m, l0, int32(31536000))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(1)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548368, 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548372, 0, 4)))
			if base.Ui32(v34) < base.Ui32(v32) {
				v36 = v32
			} else {
				v36 = v34
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v36
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470968, 0, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v45 = F_my_malloc(m, v40+int32(8), l3|int32(16))
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return int32(0)
			} else {
				if v45 == int32(0) {
					v106 = int32(1)
					m.G0 = v11 + int32(16)
					return v106
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v45
					v52 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v52)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v52
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 95, 1))) = uint8(v52)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v52)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v52
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 82, 1))) = uint8(v52)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = l2
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v45 + v74
					v80 = int32(1)
					__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(0x0, 0x0, v80, int32(base.Ui32(l3)>>(uint(int32(16))%32))&v80)
					base.Simd_p_v128_store32_lane(m, l0, int32(78), v52, __sv1, __sv1__h)
					if l1 == v52 {
						v106 = v5
						m.G0 = v11 + int32(16)
						return v106
					} else {
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v89
						v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395944, 0, 1))))
						if v92&int32(8) == int32(0) {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
							v101 = m.T0[v100].(func(*base.Module, int32, int32, int32) int32)(m, l1, int32(0), v11+int32(15))
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								return int32(0)
							} else {
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
								v104 = m.T0[v103].(func(*base.Module, int32) int32)(m, l1)
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									return int32(0)
								} else {
									v106 = v5
									m.G0 = v11 + int32(16)
									return v106
								}
							}
						} else {
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
							v104 = m.T0[v103].(func(*base.Module, int32) int32)(m, l1)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								return int32(0)
							} else {
								v106 = v5
								m.G0 = v11 + int32(16)
								return v106
							}
						}
					}
				}
			}
		}
	}
}
func F_my_numchars_utf16(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	v4 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if int32(2) <= v8 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v15 = l1
	v17 = v4
	v18 = v8
	goto L6
L4:
	;
	v31 = v4
	goto L5
L5:
	;
	return v31
L6:
	;
	v20 = v17 + int32(1)
	v21 = v15 + v18
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32, int32) int32)(m, l0, v21, l2)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v31 = v20
	goto L5
L8:
	;
	if int32(1) < v24 {
		v15 = v21
		v17 = v20
		v18 = v24
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
}
func F_my_once_strdup(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v4 = F_strlen(m, l0)
	v6 = v4 + int32(1)
	v8 = F_my_once_alloc(m, v6, int32(16))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
		} else {
			if v6 == int32(0) {
			} else {
				base.MemoryCopy(m, v8, l0, v6)
			}
		}
		return v8
	}
}
func F_my_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892812, 0, 4)))
	if l2&int32(25) != 0 {
		v16 = int32(0)
	} else {
		v16 = v13
	}
	v17 = v16 | l2
	if v17&int32(512) != 0 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126856, 0, 4)))
		v24 = F_my_open_parent_dir_nosymlinks(m, l0, v9+int32(28))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v24 == int32(0) {
				v48 = int32(-1)
				v53 = F_my_register_filename(m, v48, l0, int32(1), int32(29), v17)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(32)
					return v53
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v21
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				v35 = F_openat(m, v32, v24, l1|int32(1090519040))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
					if v37 < int32(0) {
						v48 = v35
					} else {
						v40 = F___wrap_close(m, v37)
						mBase = m.M
						v48 = v35
					}
					v53 = F_my_register_filename(m, v48, l0, int32(1), int32(29), v17)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(32)
						return v53
					}
				}
			}
		}
	} else {
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126856, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v42
		v46 = F___wrap_open(m, l0, l1|int32(1073741824), v9)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return int32(0)
		} else {
			v48 = v46
			v53 = F_my_register_filename(m, v48, l0, int32(1), int32(29), v17)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 + int32(32)
				return v53
			}
		}
	}
}
func F_my_printf_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	v6 = m.G0
	v8 = v6 - int32(528)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 524, 4))) = l3
	v13 = F_my_vsnprintf_ex(m, int32(18482912), v8, int32(512), l1, l3)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126884, 0, 4)))
		m.T0[v16].(func(*base.Module, int32, int32, int32))(m, l0, v8, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			m.G0 = v8 + int32(528)
			return
		}
	}
}
func F_my_rnd_init(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(4742290407612743680)
	v6 = int32(1073741823)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v6
	v9 = base.I32_rem_u_s(l2, v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v9
	v12 = base.I32_rem_u_s(l1, v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12
	return
}
func F_my_scan_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v47 int32
	_ = v47
	if l3 == int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = l1
	goto L4
L2:
	;
	v47 = int32(0)
	goto L3
L3:
	;
	return v47
L4:
	;
	if base.Ui32(l2) <= base.Ui32(v12) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v47 = v12 - l1
	goto L3
L6:
	;
	goto L5
L7:
	;
	if base.Ui32(l2) < base.Ui32(v12+int32(4)) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v26 = v20<<(uint(int32(16))%32) | v23<<(uint(int32(24))%32)
	if base.Ui32(v26) <= base.Ui32(int32(1114111)) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v29 = int32(4)
	goto L11
L10:
	;
	v29 = int32(0)
	goto L11
L11:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))))
	if v31|v32<<(uint(int32(8))%32)|v26 == int32(32) {
		v12 = v12 + v29
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L6
}
func F_my_scan_weight_utf8mb4_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v216 int32
	_ = v216
	if base.Ui32(l2) <= base.Ui32(l1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(32)
		return int32(0)
	} else {
		v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v17 = v15 & int32(255)
		if int32(0) <= v15 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
			if base.Ui32(v21) < base.Ui32(v17) {
				v216 = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
				return int32(1)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				if v25 == int32(0) {
					v216 = v17
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
					return int32(1)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v17<<(uint(int32(3))%32))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v31
					return int32(1)
				}
			}
		} else {
			if base.Ui32(v15) < base.Ui32(int32(-62)) {
				v216 = v17 | int32(16711680)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
				return int32(1)
			} else {
				v38 = l1 + int32(2)
				if base.Ui32(l2) < base.Ui32(v38) {
					v216 = v17 | int32(16711680)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
					return int32(1)
				} else {
					if base.Ui32(int32(-33)) < base.Ui32(v15) {
						v78 = l1 + int32(3)
						if base.Ui32(l2) < base.Ui32(v78) {
							v216 = v17 | int32(16711680)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
							return int32(1)
						} else {
							if base.Ui32(int32(-17)) < base.Ui32(v15) {
								if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
									v216 = v17 | int32(16711680)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
									return int32(1)
								} else {
									if base.Ui32(int32(-12)) < base.Ui32(v15) {
										v216 = v17 | int32(16711680)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
										return int32(1)
									} else {
										v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
										if int32(-65) < v140 {
											v216 = v17 | int32(16711680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
											return int32(1)
										} else {
											v143 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
											if int32(-65) < v143 {
												v216 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
												return int32(1)
											} else {
												v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
												if int32(-65) < v146 {
													v216 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
													return int32(1)
												} else {
													if base.B2i32(base.Ui32(v140) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
														v216 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
														return int32(1)
													} else {
														if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v140))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
															v216 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
															return int32(1)
														} else {
															v159 = int32(255)
															v161 = int32(128)
															v176 = (v140&v159^v161)<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | (v143&v159^v161)<<(uint(int32(6))%32)
															v181 = v176 | (v146&v159 ^ v161)
															v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
															if base.Ui32(v183) < base.Ui32(v181) {
																v202 = v181
															} else {
																v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
																v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(base.Ui32(v176)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
																if v192 == int32(0) {
																	v202 = v181
																} else {
																	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v181&int32(255)<<(uint(int32(3))%32))), 0, 4)))
																	v202 = v200
																}
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v202
															return int32(4)
														}
													}
												}
											}
										}
									}
								}
							} else {
								v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
								if int32(-65) < v82 {
									if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
										v216 = v17 | int32(16711680)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
										return int32(1)
									} else {
										if base.Ui32(int32(-12)) < base.Ui32(v15) {
											v216 = v17 | int32(16711680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
											return int32(1)
										} else {
											v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
											if int32(-65) < v140 {
												v216 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
												return int32(1)
											} else {
												v143 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
												if int32(-65) < v143 {
													v216 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
													return int32(1)
												} else {
													v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
													if int32(-65) < v146 {
														v216 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
														return int32(1)
													} else {
														if base.B2i32(base.Ui32(v140) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
															v216 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
															return int32(1)
														} else {
															if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v140))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																v216 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																return int32(1)
															} else {
																v159 = int32(255)
																v161 = int32(128)
																v176 = (v140&v159^v161)<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | (v143&v159^v161)<<(uint(int32(6))%32)
																v181 = v176 | (v146&v159 ^ v161)
																v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
																if base.Ui32(v183) < base.Ui32(v181) {
																	v202 = v181
																} else {
																	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
																	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(base.Ui32(v176)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
																	if v192 == int32(0) {
																		v202 = v181
																	} else {
																		v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v181&int32(255)<<(uint(int32(3))%32))), 0, 4)))
																		v202 = v200
																	}
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v202
																return int32(4)
															}
														}
													}
												}
											}
										}
									}
								} else {
									v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
									if int32(-65) < v85 {
										if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
											v216 = v17 | int32(16711680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
											return int32(1)
										} else {
											if base.Ui32(int32(-12)) < base.Ui32(v15) {
												v216 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
												return int32(1)
											} else {
												v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
												if int32(-65) < v140 {
													v216 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
													return int32(1)
												} else {
													v143 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
													if int32(-65) < v143 {
														v216 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
														return int32(1)
													} else {
														v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
														if int32(-65) < v146 {
															v216 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
															return int32(1)
														} else {
															if base.B2i32(base.Ui32(v140) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
																v216 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																return int32(1)
															} else {
																if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v140))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																	v216 = v17 | int32(16711680)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																	return int32(1)
																} else {
																	v159 = int32(255)
																	v161 = int32(128)
																	v176 = (v140&v159^v161)<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | (v143&v159^v161)<<(uint(int32(6))%32)
																	v181 = v176 | (v146&v159 ^ v161)
																	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
																	if base.Ui32(v183) < base.Ui32(v181) {
																		v202 = v181
																	} else {
																		v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
																		v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(base.Ui32(v176)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
																		if v192 == int32(0) {
																			v202 = v181
																		} else {
																			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v181&int32(255)<<(uint(int32(3))%32))), 0, 4)))
																			v202 = v200
																		}
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v202
																	return int32(4)
																}
															}
														}
													}
												}
											}
										}
									} else {
										if base.B2i32(base.Ui32(v82) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-32))) != 0 {
											if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
												v216 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
												return int32(1)
											} else {
												if base.Ui32(int32(-12)) < base.Ui32(v15) {
													v216 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
													return int32(1)
												} else {
													v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
													if int32(-65) < v140 {
														v216 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
														return int32(1)
													} else {
														v143 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
														if int32(-65) < v143 {
															v216 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
															return int32(1)
														} else {
															v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
															if int32(-65) < v146 {
																v216 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																return int32(1)
															} else {
																if base.B2i32(base.Ui32(v140) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
																	v216 = v17 | int32(16711680)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																	return int32(1)
																} else {
																	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v140))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																		v216 = v17 | int32(16711680)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																		return int32(1)
																	} else {
																		v159 = int32(255)
																		v161 = int32(128)
																		v176 = (v140&v159^v161)<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | (v143&v159^v161)<<(uint(int32(6))%32)
																		v181 = v176 | (v146&v159 ^ v161)
																		v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
																		if base.Ui32(v183) < base.Ui32(v181) {
																			v202 = v181
																		} else {
																			v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
																			v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(base.Ui32(v176)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
																			if v192 == int32(0) {
																				v202 = v181
																			} else {
																				v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v181&int32(255)<<(uint(int32(3))%32))), 0, 4)))
																				v202 = v200
																			}
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v202
																		return int32(4)
																	}
																}
															}
														}
													}
												}
											}
										} else {
											v93 = int32(255)
											v95 = int32(128)
											v103 = (v82&v93^v95)<<(uint(int32(6))%32) | v15&int32(15)<<(uint(int32(12))%32)
											v108 = v103 | (v85&v93 ^ v95)
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
											if base.Ui32(v110) < base.Ui32(v108) {
												v129 = v108
											} else {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(base.Ui32(v103)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
												if v119 == int32(0) {
													v129 = v108
												} else {
													v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v108&int32(255)<<(uint(int32(3))%32))), 0, 4)))
													v129 = v127
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v129
											return int32(3)
										}
									}
								}
							}
						}
					} else {
						v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
						if int32(-65) < v42 {
							v78 = l1 + int32(3)
							if base.Ui32(l2) < base.Ui32(v78) {
								v216 = v17 | int32(16711680)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
								return int32(1)
							} else {
								if base.Ui32(int32(-17)) < base.Ui32(v15) {
									if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
										v216 = v17 | int32(16711680)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
										return int32(1)
									} else {
										if base.Ui32(int32(-12)) < base.Ui32(v15) {
											v216 = v17 | int32(16711680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
											return int32(1)
										} else {
											v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
											if int32(-65) < v140 {
												v216 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
												return int32(1)
											} else {
												v143 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
												if int32(-65) < v143 {
													v216 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
													return int32(1)
												} else {
													v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
													if int32(-65) < v146 {
														v216 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
														return int32(1)
													} else {
														if base.B2i32(base.Ui32(v140) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
															v216 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
															return int32(1)
														} else {
															if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v140))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																v216 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																return int32(1)
															} else {
																v159 = int32(255)
																v161 = int32(128)
																v176 = (v140&v159^v161)<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | (v143&v159^v161)<<(uint(int32(6))%32)
																v181 = v176 | (v146&v159 ^ v161)
																v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
																if base.Ui32(v183) < base.Ui32(v181) {
																	v202 = v181
																} else {
																	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
																	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(base.Ui32(v176)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
																	if v192 == int32(0) {
																		v202 = v181
																	} else {
																		v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v181&int32(255)<<(uint(int32(3))%32))), 0, 4)))
																		v202 = v200
																	}
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v202
																return int32(4)
															}
														}
													}
												}
											}
										}
									}
								} else {
									v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
									if int32(-65) < v82 {
										if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
											v216 = v17 | int32(16711680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
											return int32(1)
										} else {
											if base.Ui32(int32(-12)) < base.Ui32(v15) {
												v216 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
												return int32(1)
											} else {
												v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
												if int32(-65) < v140 {
													v216 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
													return int32(1)
												} else {
													v143 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
													if int32(-65) < v143 {
														v216 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
														return int32(1)
													} else {
														v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
														if int32(-65) < v146 {
															v216 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
															return int32(1)
														} else {
															if base.B2i32(base.Ui32(v140) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
																v216 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																return int32(1)
															} else {
																if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v140))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																	v216 = v17 | int32(16711680)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																	return int32(1)
																} else {
																	v159 = int32(255)
																	v161 = int32(128)
																	v176 = (v140&v159^v161)<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | (v143&v159^v161)<<(uint(int32(6))%32)
																	v181 = v176 | (v146&v159 ^ v161)
																	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
																	if base.Ui32(v183) < base.Ui32(v181) {
																		v202 = v181
																	} else {
																		v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
																		v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(base.Ui32(v176)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
																		if v192 == int32(0) {
																			v202 = v181
																		} else {
																			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v181&int32(255)<<(uint(int32(3))%32))), 0, 4)))
																			v202 = v200
																		}
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v202
																	return int32(4)
																}
															}
														}
													}
												}
											}
										}
									} else {
										v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
										if int32(-65) < v85 {
											if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
												v216 = v17 | int32(16711680)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
												return int32(1)
											} else {
												if base.Ui32(int32(-12)) < base.Ui32(v15) {
													v216 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
													return int32(1)
												} else {
													v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
													if int32(-65) < v140 {
														v216 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
														return int32(1)
													} else {
														v143 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
														if int32(-65) < v143 {
															v216 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
															return int32(1)
														} else {
															v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
															if int32(-65) < v146 {
																v216 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																return int32(1)
															} else {
																if base.B2i32(base.Ui32(v140) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
																	v216 = v17 | int32(16711680)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																	return int32(1)
																} else {
																	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v140))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																		v216 = v17 | int32(16711680)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																		return int32(1)
																	} else {
																		v159 = int32(255)
																		v161 = int32(128)
																		v176 = (v140&v159^v161)<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | (v143&v159^v161)<<(uint(int32(6))%32)
																		v181 = v176 | (v146&v159 ^ v161)
																		v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
																		if base.Ui32(v183) < base.Ui32(v181) {
																			v202 = v181
																		} else {
																			v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
																			v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(base.Ui32(v176)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
																			if v192 == int32(0) {
																				v202 = v181
																			} else {
																				v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v181&int32(255)<<(uint(int32(3))%32))), 0, 4)))
																				v202 = v200
																			}
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v202
																		return int32(4)
																	}
																}
															}
														}
													}
												}
											}
										} else {
											if base.B2i32(base.Ui32(v82) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-32))) != 0 {
												if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
													v216 = v17 | int32(16711680)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
													return int32(1)
												} else {
													if base.Ui32(int32(-12)) < base.Ui32(v15) {
														v216 = v17 | int32(16711680)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
														return int32(1)
													} else {
														v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
														if int32(-65) < v140 {
															v216 = v17 | int32(16711680)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
															return int32(1)
														} else {
															v143 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
															if int32(-65) < v143 {
																v216 = v17 | int32(16711680)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																return int32(1)
															} else {
																v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
																if int32(-65) < v146 {
																	v216 = v17 | int32(16711680)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																	return int32(1)
																} else {
																	if base.B2i32(base.Ui32(v140) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v15) <= base.Ui32(int32(-16))) != 0 {
																		v216 = v17 | int32(16711680)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																		return int32(1)
																	} else {
																		if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v140))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v15)) != 0 {
																			v216 = v17 | int32(16711680)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
																			return int32(1)
																		} else {
																			v159 = int32(255)
																			v161 = int32(128)
																			v176 = (v140&v159^v161)<<(uint(int32(12))%32) | v15&int32(7)<<(uint(int32(18))%32) | (v143&v159^v161)<<(uint(int32(6))%32)
																			v181 = v176 | (v146&v159 ^ v161)
																			v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
																			if base.Ui32(v183) < base.Ui32(v181) {
																				v202 = v181
																			} else {
																				v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
																				v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(base.Ui32(v176)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
																				if v192 == int32(0) {
																					v202 = v181
																				} else {
																					v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v181&int32(255)<<(uint(int32(3))%32))), 0, 4)))
																					v202 = v200
																				}
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v202
																			return int32(4)
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v93 = int32(255)
												v95 = int32(128)
												v103 = (v82&v93^v95)<<(uint(int32(6))%32) | v15&int32(15)<<(uint(int32(12))%32)
												v108 = v103 | (v85&v93 ^ v95)
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
												if base.Ui32(v110) < base.Ui32(v108) {
													v129 = v108
												} else {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(base.Ui32(v103)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
													if v119 == int32(0) {
														v129 = v108
													} else {
														v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v108&int32(255)<<(uint(int32(3))%32))), 0, 4)))
														v129 = v127
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v129
												return int32(3)
											}
										}
									}
								}
							}
						} else {
							v50 = v15 & int32(31)
							v53 = v42&int32(255) ^ int32(128) | v50<<(uint(int32(6))%32)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
							if base.Ui32(v55) < base.Ui32(v53) {
								v71 = v53
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v50&int32(28))), 0, 4)))
								if v62 == int32(0) {
									v71 = v53
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v53&int32(255)<<(uint(int32(3))%32))), 0, 4)))
									v71 = v70
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v71
							return int32(2)
						}
					}
				}
			}
		}
	}
}
func F_my_sha1(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v15 int32
	_ = v15
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	v10 = v7 + int32(12)
	if v10 == int32(0) {
	} else {
		v14, v14__h = 0xefcdab8967452301, 0x1032547698badcfe
		v15 = int32(76)
		base.Simd_p_v128_store(m, v10, v15, v14, v14__h)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 8))) = int64(3285377520)
		base.MemoryFill(m, v10, int32(0), v15)
	}
	v25 = v7 + int32(12)
	v26 = F_wc_ShaUpdate(m, v25, l1, l2)
	mBase = m.M
	v29 = F_wc_ShaFinal(m, v25, l0)
	mBase = m.M
	m.G0 = v7 + int32(112)
	return
}
func F_my_sha224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v91 int32
	_ = v91
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v116 int64
	_ = v116
	var v118 int32
	_ = v118
	var v119, v119__h uint64
	_, _ = v119, v119__h
	var v127, v127__h uint64
	_, _ = v127, v127__h
	var v130, v130__h uint64
	_, _ = v130, v130__h
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	if v7 == int32(0) {
	} else {
		v12, v12__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
		base.Simd_p_v128_store(m, v7, int32(16), v12, v12__h)
		v15, v15__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
		base.Simd_p_v128_store(m, v7, int32(0), v15, v15__h)
		v18, v18__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v7, int32(96), v18, v18__h)
	}
	v23 = F_wc_Sha256Update(m, v7, l1, l2)
	mBase = m.M
	if v7 == int32(0) {
	} else {
		if l0 == int32(0) {
		} else {
			v30 = F_Sha256Final(m, v7)
			mBase = m.M
			if v30 != 0 {
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				v32 = int32(16)
				v35 = int32(-16711936)
				v37 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(base.Ui32((v31^base.I32_rotr(v31, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v31, v37)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(base.Ui32((v43^base.I32_rotr(v43, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v43, v37)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(base.Ui32((v55^base.I32_rotr(v55, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v55, v37)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(base.Ui32((v67^base.I32_rotr(v67, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v67, v37)
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(base.Ui32((v79^base.I32_rotr(v79, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v79, v37)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = int32(base.Ui32((v91^base.I32_rotr(v91, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v91, v37)
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
				v113 = int32(base.Ui32((v103^base.I32_rotr(v103, v32))&v35)>>(uint(v37)%32)) ^ base.I32_rotr(v103, v37)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v113
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v113
				v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v116
				v118 = int32(0)
				base.Simd_p_fx0(m, v7, l0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4))) = v118
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 8))) = int64(0)
				v127, v127__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
				base.Simd_p_v128_store(m, v7, v118, v127, v127__h)
				v130, v130__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
				base.Simd_p_v128_store(m, v7, v32, v130, v130__h)
			}
		}
	}
	m.G0 = v7 + int32(112)
	return
}
func F_my_sha512_input(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v4 int32
	_ = v4
	v4 = F_wc_Sha512Update(m, l0, l1, l2)
	return
}
func F_my_sha512_result(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			v9 = F_Sha512Final(m, l0)
			mBase = m.M
			if v9 != 0 {
			} else {
				v10 = int32(48)
				v14 = int32(32)
				v18 = int32(16)
				v22 = int32(0)
				v26, v26__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
				v29, v29__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
				v32, v32__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
				v35, v35__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
				base.Simd_p_fx122(m, l0, l1, v26, v26__h, v29, v29__h, v32, v32__h, v35, v35__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v22
				v41, v41__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(200), v41, v41__h)
			}
		}
	}
	return
}
func F_my_strnxfrmlen_unicode_full_bin(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v3 = int32(3)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v6 = base.I32_div_u_s(l1+v3, v5)
	return v6 * v3
}
func F_my_thread_end(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v121 int64
	_ = v121
	v1 = int32(0)
	v3 = m.G1
	v5 = v3 + int32(368)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v1
	if v6 == v1 {
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 1))))
		if v11 == int32(0) {
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(56))), 0, 4)))
			v23 = v6 + int32(4)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			if v26 == int32(0) {
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
				if v29 == int32(0) {
				} else {
					v33 = v6 + int32(16)
					for {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
						v41 = base.AtomicRmwCmpxchg32(m, v33, int32(0), v37, v37|int32(-2147483648))
						if v37 != v41 {
							continue
						} else {
							break
						}
						break
					}
					v44 = v6 + int32(12)
					for {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
						v52 = base.AtomicRmwCmpxchg32(m, v44, int32(0), v48, v48+int32(1))
						if v48 != v52 {
							continue
						} else {
							break
						}
						break
					}
					v54 = int32(2147483647)
					F___wasilibc_futex_wake_wasix(m, v44, v54)
					mBase = m.M
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					if v56&v54 == int32(0) {
					} else {
						v62 = v56
						for {
							F___wait(m, v33, int32(0), v62)
							mBase = m.M
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
							if v66&int32(2147483647) != 0 {
								v62 = v66
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
			v74 = F___pthread_mutex_lock(m, int32(18966624))
			mBase = m.M
			v75 = int32(18966424)
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4)))
			v79 = v77 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4))) = v79
			if v79 == int32(0) {
				v83 = int32(18966680)
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966680, 0, 4)))
				if v85 == int32(0) {
					v89 = F___private_cond_signal(m, v83, int32(1))
					mBase = m.M
				} else {
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966680, 12, 4)))
					if v90 != 0 {
						v92 = int32(18966688)
						for {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966688, 0, 4)))
							v99 = base.AtomicRmwCmpxchg32(m, v92, int32(0), v95, v95+int32(1))
							if v95 != v99 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v92, int32(1))
						mBase = m.M
					} else {
					}
				}
			} else {
			}
			v110 = F___pthread_mutex_unlock(m, int32(18966624))
			mBase = m.M
			if v6 == int32(0) {
			} else {
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v114 == int32(0) {
				} else {
					v118 = F_malloc_usable_size(m, v6)
					mBase = m.M
					v121 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v118))
				}
			}
			F_dlfree(m, v6)
			mBase = m.M
		}
	}
	return
}
func F_my_thread_init(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v56 int64
	_ = v56
	var v60 int64
	_ = v60
	var v64 int64
	_ = v64
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v104 int64
	_ = v104
	var v108 int64
	_ = v108
	var v112 int64
	_ = v112
	var v116 int64
	_ = v116
	var v120 int64
	_ = v120
	var v124 int64
	_ = v124
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18966732, 0, 1))))
	if v12 == int32(0) {
		v156 = int32(1)
		m.G0 = v8 + int32(16)
		return v156
	} else {
		v16 = m.G1
		v18 = v16 + int32(368)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		if v19 != 0 {
			v156 = int32(0)
			m.G0 = v8 + int32(16)
			return v156
		} else {
			v20 = int32(1)
			v23 = F___wrap_calloc(m, v20, int32(152))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v23
				if v23 == int32(0) {
					v156 = v20
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v23
					v31 = m.G1
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(4))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 116, 4))) = v34
					v43 = m.G0
					v45 = v43 - int32(32)
					v47 = v45 + int32(16)
					v48 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v48
					v51 = v45 + int32(24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = v48
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8))) = v48
					v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(56))), 0, 8))) = v56
					v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(64))), 0, 8))) = v60
					v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(72))), 0, 8))) = v64
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))) = int32(0)
					v79 = m.G0
					v81 = v79 - int32(48)
					v83 = v81 + int32(8)
					v84 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8))) = v84
					v87 = v81 + int32(16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8))) = v84
					v91 = v81 + int32(24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 8))) = v84
					v95 = v81 + int32(32)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8))) = v84
					v99 = v81 + int32(40)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8))) = v84
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8))) = v84
					v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(4))), 0, 8))) = v104
					v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 8))) = v108
					v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(20))), 0, 8))) = v112
					v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(28))), 0, 8))) = v116
					v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(36))), 0, 8))) = v120
					v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(44))), 0, 8))) = v124
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 108, 4))) = v8 + int32(12) - v130
					v133 = int32(18966624)
					v134 = F___pthread_mutex_lock(m, v133)
					mBase = m.M
					v135 = int32(18966736)
					v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966736, 0, 8)))
					v139 = v137 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966736, 0, 8))) = v139
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 128, 8))) = v139
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 120, 8))) = v139
					v144 = int32(18966424)
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4)))
					v147 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4))) = v146 + v147
					v151 = F___pthread_mutex_unlock(m, v133)
					mBase = m.M
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 144, 1))) = uint8(v147)
					v156 = int32(0)
				}
				m.G0 = v8 + int32(16)
				return v156
			}
		}
	}
}
