package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RSA_flags(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		return v6
	}
}
func F_wolfSSL_RSA_new_ex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21 int32
	_ = v21
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	v7 = F_wolfSSL_Malloc(m, int32(16508))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(0) {
			return int32(0)
		} else {
			v16 = F_wolfSSL_Malloc(m, int32(60))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v16 != 0 {
					v18, v18__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v16, int32(32), v18, v18__h)
					v21 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = v21
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 8))) = int64(0)
					base.Simd_p_v128_store(m, v16, int32(16), v18, v18__h)
					base.Simd_p_v128_store(m, v16, v21, v18, v18__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = int32(18524860)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(44))), 0, 4))) = int32(1)
					if v7 == v21 {
						v78 = int32(-173)
					} else {
						v42 = int32(0)
						base.MemoryFill(m, v7, v42, int32(16508))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16480, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16488, 4))) = int32(-1)
						v49 = v7 + int32(2060)
						v54 = F_sp_init_multi(m, v7, v49, v42, v42, v42, v42)
						mBase = m.M
						if v54 != 0 {
							v73 = v54
						} else {
							v55 = int32(0)
							v68 = F_sp_init_multi(m, v7+int32(4120), v7+int32(6180), v7+int32(8240), v7+int32(10300), v7+int32(12360), v7+int32(14420))
							mBase = m.M
							if v68 == v55 {
								v73 = v55
							} else {
								F_sp_clear(m, v7)
								mBase = m.M
								F_sp_clear(m, v49)
								mBase = m.M
								v73 = v68
							}
						}
						v78 = v73
					}
					if v78 != 0 {
						F_wolfSSL_Free(m, v7)
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							return int32(0)
						} else {
							F_wolfSSL_Free(m, v16)
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					} else {
						v80 = F_wolfSSL_Malloc(m, int32(16))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							if v80 != 0 {
								v82 = F_wc_InitRng_ex(m, v80, l0, l1)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									if v82 == int32(0) {
										v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))))
										v112 = v110 | int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))) = uint8(v112)
										v114 = v80
										if v7 == int32(0) {
										} else {
											if v114 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16500, 4))) = v114
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v7
										v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))))
										v127 = v125 & int32(254)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))) = uint8(v127)
										return v16
									} else {
										F_wolfSSL_Free(m, v80)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											return int32(0)
										} else {
											v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))))
											v90 = v88 & int32(251)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))) = uint8(v90)
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
											if v93 == int32(0) {
												v101 = F_wc_FreeRsaKey(m, v7)
												mBase = m.M
												v102 = m.ExcPending
												if v102 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v7)
													mBase = m.M
													v105 = m.ExcPending
													if v105 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v16)
														mBase = m.M
														v107 = m.ExcPending
														if v107 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													}
												}
											} else {
												v114 = int32(18995684)
												if v7 == int32(0) {
												} else {
													if v114 == int32(0) {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16500, 4))) = v114
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v7
												v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))))
												v127 = v125 & int32(254)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))) = uint8(v127)
												return v16
											}
										}
									}
								}
							} else {
								v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))))
								v90 = v88 & int32(251)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))) = uint8(v90)
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
								if v93 == int32(0) {
									v101 = F_wc_FreeRsaKey(m, v7)
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v7)
										mBase = m.M
										v105 = m.ExcPending
										if v105 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v16)
											mBase = m.M
											v107 = m.ExcPending
											if v107 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										}
									}
								} else {
									v114 = int32(18995684)
									if v7 == int32(0) {
									} else {
										if v114 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16500, 4))) = v114
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v7
									v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))))
									v127 = v125 & int32(254)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 1))) = uint8(v127)
									return v16
								}
							}
						}
					}
				} else {
					F_wolfSSL_Free(m, v7)
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		}
	}
}
func F_wolfSSL_RSA_public_decrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	if l0 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v259
L2:
	;
	v259 = int32(-1)
	goto L1
L3:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if l1 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v13 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	switch l4 {
	case 0, 3:
		goto L7
	default:
		goto L2
	}
L7:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	if v16&int32(1) != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v241 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L9:
	;
	v129 = v16
	goto L11
L10:
	;
	if l3 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	if v129&int32(1) != 0 {
		goto L8
	} else {
		goto L66
	}
L12:
	;
	if v125 != int32(1) {
		goto L2
	} else {
		goto L65
	}
L13:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v24 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v21 != 0 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v125 = int32(-1)
	goto L12
L17:
	;
	goto L16
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16488, 4))) = int32(0)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v52 != 0 {
		goto L27
	} else {
		goto L28
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16488, 4))) = int32(0)
	v125 = int32(-1)
	goto L12
L20:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v34 == int32(0) {
		goto L18
	} else {
		goto L24
	}
L21:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v27 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v30 = F_sp_copy(m, v27, v21)
	mBase = m.M
	if v30 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v37 == int32(0) {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	v42 = F_sp_copy(m, v37, v21+int32(2060))
	mBase = m.M
	if v42 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	goto L19
L27:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	if v53 != 0 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	goto L29
L29:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v63 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16488, 4))) = int32(1)
	goto L29
L31:
	;
	v56 = F_sp_copy(m, v53, v21+int32(4120))
	mBase = m.M
	if v56 == int32(0) {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v125 = int32(-1)
	goto L12
L34:
	;
	goto L33
L35:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v74 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L36:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	if v66 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v69 = F_sp_copy(m, v66, v21+int32(6180))
	mBase = m.M
	if v69 == int32(0) {
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v125 = int32(-1)
	goto L12
L40:
	;
	goto L39
L41:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if v85 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L42:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if v77 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v80 = F_sp_copy(m, v77, v21+int32(8240))
	mBase = m.M
	if v80 == int32(0) {
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v125 = int32(-1)
	goto L12
L46:
	;
	goto L45
L47:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v96 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L48:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v88 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v91 = F_sp_copy(m, v88, v21+int32(10300))
	mBase = m.M
	if v91 == int32(0) {
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v125 = int32(-1)
	goto L12
L52:
	;
	goto L51
L53:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v107 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L54:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	if v99 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v102 = F_sp_copy(m, v99, v21+int32(12360))
	mBase = m.M
	if v102 == int32(0) {
		goto L53
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v125 = int32(-1)
	goto L12
L58:
	;
	goto L57
L59:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v119 = int32(1)
	v120 = v118 | v119
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))) = uint8(v120)
	v125 = v119
	goto L12
L60:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if v110 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v113 = F_sp_copy(m, v110, v21+int32(14420))
	mBase = m.M
	if v113 == int32(0) {
		goto L59
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v125 = int32(-1)
	goto L12
L64:
	;
	goto L63
L65:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v129 = v128
	goto L11
L66:
	;
	if l3 != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	if v238 == int32(1) {
		goto L8
	} else {
		goto L120
	}
L68:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v137 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L69:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v134 != 0 {
		goto L68
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v238 = int32(-1)
	goto L67
L72:
	;
	goto L71
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16488, 4))) = int32(0)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v165 != 0 {
		goto L82
	} else {
		goto L83
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16488, 4))) = int32(0)
	v238 = int32(-1)
	goto L67
L75:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v147 == int32(0) {
		goto L73
	} else {
		goto L79
	}
L76:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	if v140 == int32(0) {
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v143 = F_sp_copy(m, v140, v134)
	mBase = m.M
	if v143 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L74
L79:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
	if v150 == int32(0) {
		goto L74
	} else {
		goto L80
	}
L80:
	;
	v155 = F_sp_copy(m, v150, v134+int32(2060))
	mBase = m.M
	if v155 == int32(0) {
		goto L73
	} else {
		goto L81
	}
L81:
	;
	goto L74
L82:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 4)))
	if v166 != 0 {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L84
L84:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v176 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16488, 4))) = int32(1)
	goto L84
L86:
	;
	v169 = F_sp_copy(m, v166, v134+int32(4120))
	mBase = m.M
	if v169 == int32(0) {
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v238 = int32(-1)
	goto L67
L89:
	;
	goto L88
L90:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v187 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L91:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
	if v179 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v182 = F_sp_copy(m, v179, v134+int32(6180))
	mBase = m.M
	if v182 == int32(0) {
		goto L90
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v238 = int32(-1)
	goto L67
L95:
	;
	goto L94
L96:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if v198 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L97:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	if v190 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v193 = F_sp_copy(m, v190, v134+int32(8240))
	mBase = m.M
	if v193 == int32(0) {
		goto L96
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v238 = int32(-1)
	goto L67
L101:
	;
	goto L100
L102:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v209 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L103:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4)))
	if v201 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v204 = F_sp_copy(m, v201, v134+int32(10300))
	mBase = m.M
	if v204 == int32(0) {
		goto L102
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v238 = int32(-1)
	goto L67
L107:
	;
	goto L106
L108:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v220 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L109:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
	if v212 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v215 = F_sp_copy(m, v212, v134+int32(12360))
	mBase = m.M
	if v215 == int32(0) {
		goto L108
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v238 = int32(-1)
	goto L67
L113:
	;
	goto L112
L114:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v232 = int32(1)
	v233 = v231 | v232
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))) = uint8(v233)
	v238 = v232
	goto L67
L115:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	if v223 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v226 = F_sp_copy(m, v223, v134+int32(14420))
	mBase = m.M
	if v226 == int32(0) {
		goto L114
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v238 = int32(-1)
	goto L67
L119:
	;
	goto L118
L120:
	;
	goto L2
L121:
	;
	if v246 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	v246 = int32(-173)
	goto L121
L123:
	;
	goto L124
L124:
	;
	v245 = F_sp_unsigned_bin_size(m, v241)
	mBase = m.M
	v246 = v245
	goto L121
L125:
	;
	goto L2
L126:
	;
	goto L127
L127:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v250 = F_wc_RsaSSL_Verify_ex(m, l1, l0, l2, v246, v249, l4)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	return int32(0)
L129:
	;
	if int32(0) < v250 {
		v259 = v250
		goto L1
	} else {
		goto L130
	}
L130:
	;
	goto L2
}
func F_wolfSSL_RSA_set0_crt_params(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l1 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	return int32(0)
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if l1|v9 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if l2|v13 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if l3|v17 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L2
L7:
	;
	if v9 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	if l2 != 0 {
		goto L44
	} else {
		goto L45
	}
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v22 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l1
	goto L9
L13:
	;
	F_wolfSSL_Free(m, v9)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L42
	} else {
		goto L43
	}
L14:
	;
	if v22 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	goto L13
L16:
	;
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	v30 = v28 << (uint(int32(2)) % 32)
	v31 = base.AtomicFence(m)
	v33 = v22 + int32(8)
	if v33&int32(3) == int32(0) {
		v76 = v30
		v77 = v33
		goto L20
	} else {
		goto L21
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v100 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v100
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v100)
	goto L18
L20:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v76) {
		goto L32
	} else {
		goto L33
	}
L21:
	;
	if v28 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 1))) = uint8(v40)
	v43 = v22 + int32(9)
	if v43&int32(3) == v40 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v76 = v30 - int32(1)
	v77 = v43
	goto L20
L24:
	;
	goto L25
L25:
	;
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 9, 1))) = uint8(v50)
	v53 = v22 + int32(10)
	if v53&int32(3) == v50 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v76 = v30 - int32(2)
	v77 = v53
	goto L20
L27:
	;
	goto L28
L28:
	;
	v60 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))) = uint8(v60)
	v63 = v22 + int32(11)
	if v63&int32(3) == v60 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v76 = v30 - int32(3)
	v77 = v63
	goto L20
L30:
	;
	goto L31
L31:
	;
	v70 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))) = uint8(v70)
	v76 = v30 - int32(4)
	v77 = v22 + int32(12)
	goto L20
L32:
	;
	v81 = v76 & int32(-4)
	if v81 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v87 = v76
	v88 = v77
	goto L34
L34:
	;
	if v87 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	base.MemoryFill(m, v77, int32(0), v81)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v87 = v76 & int32(3)
	v88 = v77 + v81
	goto L34
L38:
	;
	v96 = base.AtomicFence(m)
	goto L19
L39:
	;
	if v87 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	base.MemoryFill(m, v88, int32(0), v87)
	goto L38
L42:
	;
	return int32(0)
L43:
	;
	goto L12
L44:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v119 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	if l3 != 0 {
		goto L80
	} else {
		goto L81
	}
L47:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	if v120 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l2
	goto L46
L50:
	;
	F_wolfSSL_Free(m, v119)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L42
	} else {
		goto L79
	}
L51:
	;
	if v120 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	goto L50
L53:
	;
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 2, 2))))
	v128 = v126 << (uint(int32(2)) % 32)
	v129 = base.AtomicFence(m)
	v131 = v120 + int32(8)
	if v131&int32(3) == int32(0) {
		v174 = v128
		v175 = v131
		goto L57
	} else {
		goto L58
	}
L54:
	;
	goto L55
L55:
	;
	goto L52
L56:
	;
	v198 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))) = uint16(v198)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4))) = v198
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 1))) = uint8(v198)
	goto L55
L57:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v174) {
		goto L69
	} else {
		goto L70
	}
L58:
	;
	if v126 == int32(0) {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v138 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 1))) = uint8(v138)
	v141 = v120 + int32(9)
	if v141&int32(3) == v138 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v174 = v128 - int32(1)
	v175 = v141
	goto L57
L61:
	;
	goto L62
L62:
	;
	v148 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 9, 1))) = uint8(v148)
	v151 = v120 + int32(10)
	if v151&int32(3) == v148 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v174 = v128 - int32(2)
	v175 = v151
	goto L57
L64:
	;
	goto L65
L65:
	;
	v158 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 10, 1))) = uint8(v158)
	v161 = v120 + int32(11)
	if v161&int32(3) == v158 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v174 = v128 - int32(3)
	v175 = v161
	goto L57
L67:
	;
	goto L68
L68:
	;
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 11, 1))) = uint8(v168)
	v174 = v128 - int32(4)
	v175 = v120 + int32(12)
	goto L57
L69:
	;
	v179 = v174 & int32(-4)
	if v179 != 0 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v185 = v174
	v186 = v175
	goto L71
L71:
	;
	if v185 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	base.MemoryFill(m, v175, int32(0), v179)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v185 = v174 & int32(3)
	v186 = v175 + v179
	goto L71
L75:
	;
	v194 = base.AtomicFence(m)
	goto L56
L76:
	;
	if v185 == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	base.MemoryFill(m, v186, int32(0), v185)
	goto L75
L79:
	;
	goto L49
L80:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v216 != 0 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L82
L82:
	;
	if l0 != 0 {
		goto L119
	} else {
		goto L120
	}
L83:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4)))
	if v217 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l3
	goto L82
L86:
	;
	F_wolfSSL_Free(m, v216)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L42
	} else {
		goto L115
	}
L87:
	;
	if v217 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4)))
	goto L86
L89:
	;
	v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 2))))
	v225 = v223 << (uint(int32(2)) % 32)
	v226 = base.AtomicFence(m)
	v228 = v217 + int32(8)
	if v228&int32(3) == int32(0) {
		v271 = v225
		v272 = v228
		goto L93
	} else {
		goto L94
	}
L90:
	;
	goto L91
L91:
	;
	goto L88
L92:
	;
	v295 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v295)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = v295
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v295)
	goto L91
L93:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v271) {
		goto L105
	} else {
		goto L106
	}
L94:
	;
	if v223 == int32(0) {
		goto L92
	} else {
		goto L95
	}
L95:
	;
	v235 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 1))) = uint8(v235)
	v238 = v217 + int32(9)
	if v238&int32(3) == v235 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v271 = v225 - int32(1)
	v272 = v238
	goto L93
L97:
	;
	goto L98
L98:
	;
	v245 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 9, 1))) = uint8(v245)
	v248 = v217 + int32(10)
	if v248&int32(3) == v245 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v271 = v225 - int32(2)
	v272 = v248
	goto L93
L100:
	;
	goto L101
L101:
	;
	v255 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 10, 1))) = uint8(v255)
	v258 = v217 + int32(11)
	if v258&int32(3) == v255 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v271 = v225 - int32(3)
	v272 = v258
	goto L93
L103:
	;
	goto L104
L104:
	;
	v265 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 11, 1))) = uint8(v265)
	v271 = v225 - int32(4)
	v272 = v217 + int32(12)
	goto L93
L105:
	;
	v276 = v271 & int32(-4)
	if v276 != 0 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v282 = v271
	v283 = v272
	goto L107
L107:
	;
	if v282 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	base.MemoryFill(m, v272, int32(0), v276)
	goto L110
L109:
	;
	goto L110
L110:
	;
	v282 = v271 & int32(3)
	v283 = v272 + v276
	goto L107
L111:
	;
	v291 = base.AtomicFence(m)
	goto L92
L112:
	;
	if v282 == int32(0) {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	base.MemoryFill(m, v283, int32(0), v282)
	goto L111
L115:
	;
	goto L85
L116:
	;
	return v432
L117:
	;
	if v420 == int32(1) {
		v432 = int32(1)
		goto L116
	} else {
		goto L170
	}
L118:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v319 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L119:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v316 != 0 {
		goto L118
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v420 = int32(-1)
	goto L117
L122:
	;
	goto L121
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16488, 4))) = int32(0)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v347 != 0 {
		goto L132
	} else {
		goto L133
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16488, 4))) = int32(0)
	v420 = int32(-1)
	goto L117
L125:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v329 == int32(0) {
		goto L123
	} else {
		goto L129
	}
L126:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4)))
	if v322 == int32(0) {
		goto L124
	} else {
		goto L127
	}
L127:
	;
	v325 = F_sp_copy(m, v322, v316)
	mBase = m.M
	if v325 == int32(0) {
		goto L125
	} else {
		goto L128
	}
L128:
	;
	goto L124
L129:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
	if v332 == int32(0) {
		goto L124
	} else {
		goto L130
	}
L130:
	;
	v337 = F_sp_copy(m, v332, v316+int32(2060))
	mBase = m.M
	if v337 == int32(0) {
		goto L123
	} else {
		goto L131
	}
L131:
	;
	goto L124
L132:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 4, 4)))
	if v348 != 0 {
		goto L136
	} else {
		goto L137
	}
L133:
	;
	goto L134
L134:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v358 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16488, 4))) = int32(1)
	goto L134
L136:
	;
	v351 = F_sp_copy(m, v348, v316+int32(4120))
	mBase = m.M
	if v351 == int32(0) {
		goto L135
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	v420 = int32(-1)
	goto L117
L139:
	;
	goto L138
L140:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v369 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L141:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 4, 4)))
	if v361 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v364 = F_sp_copy(m, v361, v316+int32(6180))
	mBase = m.M
	if v364 == int32(0) {
		goto L140
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v420 = int32(-1)
	goto L117
L145:
	;
	goto L144
L146:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v380 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L147:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	if v372 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v375 = F_sp_copy(m, v372, v316+int32(8240))
	mBase = m.M
	if v375 == int32(0) {
		goto L146
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v420 = int32(-1)
	goto L117
L151:
	;
	goto L150
L152:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v391 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L153:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 4, 4)))
	if v383 != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v386 = F_sp_copy(m, v383, v316+int32(10300))
	mBase = m.M
	if v386 == int32(0) {
		goto L152
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v420 = int32(-1)
	goto L117
L157:
	;
	goto L156
L158:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v402 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L159:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 4)))
	if v394 != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v397 = F_sp_copy(m, v394, v316+int32(12360))
	mBase = m.M
	if v397 == int32(0) {
		goto L158
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v420 = int32(-1)
	goto L117
L163:
	;
	goto L162
L164:
	;
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v414 = int32(1)
	v415 = v413 | v414
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v415)
	v420 = v414
	goto L117
L165:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 4, 4)))
	if v405 != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v408 = F_sp_copy(m, v405, v316+int32(14420))
	mBase = m.M
	if v408 == int32(0) {
		goto L164
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v420 = int32(-1)
	goto L117
L169:
	;
	goto L168
L170:
	;
	if l1 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	goto L173
L172:
	;
	goto L173
L173:
	;
	if l2 != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	goto L176
L175:
	;
	goto L176
L176:
	;
	v427 = int32(0)
	if l3 == v427 {
		v432 = v427
		goto L116
	} else {
		goto L177
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
	v432 = v427
	goto L116
}
func F_wolfSSL_RSA_verify_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v9 = F_wolfSSL_RSA_verify_mgf(m, l0, l1, l2, l3, l4, l5, l6, l0, int32(-1))
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F_wolfSSL_RSA_verify_mgf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v139 int32
	_ = v139
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v231 int32
	_ = v231
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v404 int32
	_ = v404
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v469 int32
	_ = v469
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	v13 = m.G0
	v15 = v13 - int32(1040)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(1024)
	if l1 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 + int32(1040)
	return v478
L2:
	;
	v24 = F_wolfSSL_Malloc(m, l4)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v478 = int32(0)
	goto L1
L4:
	;
	if l3 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	if l5 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	if v24 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v478 = int32(0)
	goto L1
L10:
	;
	goto L11
L11:
	;
	if l6 == int32(2) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	F_wolfSSL_Free(m, v24)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L7
	} else {
		goto L260
	}
L13:
	;
	v469 = int32(0)
	goto L12
L14:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	switch v193 - int32(2092137208) {
	case 0:
		goto L116
	case 1:
		goto L115
	case 2, 4, 5:
		goto L114
	case 3:
		goto L117
	case 6:
		goto L118
	default:
		goto L119
	}
L15:
	;
	v193 = int32(2097410353)
	goto L14
L16:
	;
	if l0 <= int32(1095) {
		goto L29
	} else {
		goto L30
	}
L17:
	;
	goto L18
L18:
	;
	v54 = v15 + int32(16)
	v56 = v15 + int32(12)
	v57 = int32(0)
	v66 = base.B2i32(l1 != v57) & base.B2i32(v54 != v57) & base.B2i32(v56 != v57)
	if l6 != 0 {
		v94 = v66
		v95 = v57
		goto L37
	} else {
		goto L38
	}
L19:
	;
	v193 = int32(-1)
	goto L14
L20:
	;
	if l0 == int32(64) {
		goto L15
	} else {
		goto L34
	}
L21:
	;
	v193 = int32(2092137200)
	goto L14
L22:
	;
	v193 = int32(2092137203)
	goto L14
L23:
	;
	v193 = int32(2092137202)
	goto L14
L24:
	;
	v193 = int32(2092137213)
	goto L14
L25:
	;
	v193 = int32(2092137209)
	goto L14
L26:
	;
	v193 = int32(2092137208)
	goto L14
L27:
	;
	v193 = int32(2092137211)
	goto L14
L28:
	;
	v193 = int32(2092137214)
	goto L14
L29:
	;
	switch l0 - int32(672) {
	case 0:
		goto L27
	case 1:
		goto L26
	case 2:
		goto L25
	case 3:
		goto L28
	default:
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	switch l0 - int32(1096) {
	case 0:
		goto L24
	case 1:
		goto L23
	case 2:
		goto L22
	case 3:
		goto L21
	default:
		goto L19
	}
L32:
	;
	if l0 != int32(40) {
		goto L20
	} else {
		goto L33
	}
L33:
	;
	v193 = int32(55217117)
	goto L14
L34:
	;
	goto L19
L35:
	;
	if v115 == int32(0) {
		goto L13
	} else {
		goto L69
	}
L36:
	;
	v115 = v111
	goto L35
L37:
	;
	if l6 != 0 {
		goto L58
	} else {
		goto L59
	}
L38:
	;
	if l0 == int32(0) {
		v94 = v66
		v95 = v57
		goto L37
	} else {
		goto L39
	}
L39:
	;
	if v66 == int32(0) {
		v94 = v66
		v95 = v57
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v71 = int32(0)
	if l0 <= int32(1095) {
		goto L51
	} else {
		goto L52
	}
L41:
	;
	v94 = int32(1)
	v95 = v92
	goto L37
L42:
	;
	v92 = int32(2092137200)
	goto L41
L43:
	;
	v92 = int32(2092137203)
	goto L41
L44:
	;
	v92 = int32(2092137202)
	goto L41
L45:
	;
	v92 = int32(2092137213)
	goto L41
L46:
	;
	v92 = int32(2092137209)
	goto L41
L47:
	;
	v92 = int32(2092137208)
	goto L41
L48:
	;
	v92 = int32(2092137211)
	goto L41
L49:
	;
	v92 = int32(2092137214)
	goto L41
L50:
	;
	if l0 != int32(64) {
		v111 = v71
		goto L36
	} else {
		goto L56
	}
L51:
	;
	switch l0 - int32(672) {
	case 0:
		goto L48
	case 1:
		goto L47
	case 2:
		goto L46
	case 3:
		goto L49
	default:
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	switch l0 - int32(1096) {
	case 0:
		goto L45
	case 1:
		goto L44
	case 2:
		goto L43
	case 3:
		goto L42
	default:
		v111 = v71
		goto L36
	}
L54:
	;
	if l0 != int32(40) {
		goto L50
	} else {
		goto L55
	}
L55:
	;
	v92 = int32(55217117)
	goto L41
L56:
	;
	v92 = int32(2097410353)
	goto L41
L57:
	;
	v111 = int32(1)
	goto L36
L58:
	;
	if l6 == int32(0) {
		v111 = v94
		goto L36
	} else {
		goto L64
	}
L59:
	;
	if v94 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v98 = F_wc_EncodeSignature(m, v54, l1, l2, v95)
	mBase = m.M
	if v98 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v115 = int32(0)
	goto L35
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v98
	goto L57
L64:
	;
	if v94 == int32(0) {
		v111 = v94
		goto L36
	} else {
		goto L65
	}
L65:
	;
	if l2 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	base.MemoryCopy(m, v54, l1, l2)
	goto L68
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = l2
	goto L57
L69:
	;
	if l0 <= int32(1095) {
		goto L82
	} else {
		goto L83
	}
L70:
	;
	switch v139 - int32(2092137208) {
	case 0:
		goto L91
	case 1:
		goto L90
	case 2, 4, 5:
		goto L89
	case 3:
		goto L92
	case 6:
		goto L93
	default:
		goto L94
	}
L71:
	;
	v139 = int32(2097410353)
	goto L70
L72:
	;
	v139 = int32(-1)
	goto L70
L73:
	;
	if l0 == int32(64) {
		goto L71
	} else {
		goto L87
	}
L74:
	;
	v139 = int32(2092137200)
	goto L70
L75:
	;
	v139 = int32(2092137203)
	goto L70
L76:
	;
	v139 = int32(2092137202)
	goto L70
L77:
	;
	v139 = int32(2092137213)
	goto L70
L78:
	;
	v139 = int32(2092137209)
	goto L70
L79:
	;
	v139 = int32(2092137208)
	goto L70
L80:
	;
	v139 = int32(2092137211)
	goto L70
L81:
	;
	v139 = int32(2092137214)
	goto L70
L82:
	;
	switch l0 - int32(672) {
	case 0:
		goto L80
	case 1:
		goto L79
	case 2:
		goto L78
	case 3:
		goto L81
	default:
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	switch l0 - int32(1096) {
	case 0:
		goto L77
	case 1:
		goto L76
	case 2:
		goto L75
	case 3:
		goto L74
	default:
		goto L72
	}
L85:
	;
	if l0 != int32(40) {
		goto L73
	} else {
		goto L86
	}
L86:
	;
	v139 = int32(55217117)
	goto L70
L87:
	;
	goto L72
L88:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	v156 = F_wc_RsaSSL_Verify_ex2(m, l3, l4, v24, l4, v155, l6, v153)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L7
	} else {
		goto L99
	}
L89:
	;
	v153 = int32(0)
	goto L88
L90:
	;
	v153 = int32(8)
	goto L88
L91:
	;
	v153 = int32(7)
	goto L88
L92:
	;
	v153 = int32(6)
	goto L88
L93:
	;
	v153 = int32(5)
	goto L88
L94:
	;
	if v139 == int32(55217117) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v153 = int32(3)
	goto L88
L96:
	;
	goto L97
L97:
	;
	if v139 != int32(2097410353) {
		goto L89
	} else {
		goto L98
	}
L98:
	;
	v153 = int32(4)
	goto L88
L99:
	;
	if v156 <= int32(0) {
		v469 = int32(0)
		goto L12
	} else {
		goto L100
	}
L100:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v160 != v156 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	goto L13
L102:
	;
	v164 = int32(0)
	if v156 == v164 {
		v188 = v164
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if v188 != 0 {
		goto L101
	} else {
		goto L112
	}
L104:
	;
	goto L103
L105:
	;
	v169 = v15 + int32(16)
	v170 = v24
	v171 = v156
	goto L106
L106:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))))
	if v175 == v176 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v188 = v175 - v176
	goto L104
L108:
	;
	v178 = int32(1)
	v183 = v171 - v178
	if v183 != 0 {
		v169 = v169 + v178
		v170 = v170 + v178
		v171 = v183
		goto L106
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	goto L107
L111:
	;
	v188 = v164
	goto L104
L112:
	;
	v469 = int32(1)
	goto L12
L113:
	;
	if l7 != 0 {
		goto L136
	} else {
		goto L137
	}
L114:
	;
	v208 = int32(0)
	goto L113
L115:
	;
	v208 = int32(8)
	goto L113
L116:
	;
	v208 = int32(7)
	goto L113
L117:
	;
	v208 = int32(6)
	goto L113
L118:
	;
	v208 = int32(5)
	goto L113
L119:
	;
	if v193 == int32(55217117) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v208 = int32(3)
	goto L113
L121:
	;
	goto L122
L122:
	;
	if v193 != int32(2097410353) {
		goto L114
	} else {
		goto L123
	}
L123:
	;
	v208 = int32(4)
	goto L113
L124:
	;
	switch v231 - int32(2092137208) {
	case 0:
		goto L148
	case 1:
		goto L147
	case 2, 4, 5:
		goto L146
	case 3:
		goto L149
	case 6:
		goto L150
	default:
		goto L151
	}
L125:
	;
	v231 = int32(2097410353)
	goto L124
L126:
	;
	v231 = int32(-1)
	goto L124
L127:
	;
	if v209 == int32(64) {
		goto L125
	} else {
		goto L144
	}
L128:
	;
	v231 = int32(2092137200)
	goto L124
L129:
	;
	v231 = int32(2092137203)
	goto L124
L130:
	;
	v231 = int32(2092137202)
	goto L124
L131:
	;
	v231 = int32(2092137213)
	goto L124
L132:
	;
	v231 = int32(2092137209)
	goto L124
L133:
	;
	v231 = int32(2092137208)
	goto L124
L134:
	;
	v231 = int32(2092137211)
	goto L124
L135:
	;
	v231 = int32(2092137214)
	goto L124
L136:
	;
	v209 = l7
	goto L138
L137:
	;
	v209 = l0
	goto L138
L138:
	;
	if v209 <= int32(1095) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	switch v209 - int32(672) {
	case 0:
		goto L134
	case 1:
		goto L133
	case 2:
		goto L132
	case 3:
		goto L135
	default:
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	switch v209 - int32(1096) {
	case 0:
		goto L131
	case 1:
		goto L130
	case 2:
		goto L129
	case 3:
		goto L128
	default:
		goto L126
	}
L142:
	;
	if v209 != int32(40) {
		goto L127
	} else {
		goto L143
	}
L143:
	;
	v231 = int32(55217117)
	goto L124
L144:
	;
	goto L126
L145:
	;
	v249 = v208 - int32(1)
	if base.Ui32(v249) <= base.Ui32(int32(19)) {
		goto L157
	} else {
		goto L158
	}
L146:
	;
	v245 = int32(0)
	goto L145
L147:
	;
	v245 = int32(8)
	goto L145
L148:
	;
	v245 = int32(7)
	goto L145
L149:
	;
	v245 = int32(6)
	goto L145
L150:
	;
	v245 = int32(5)
	goto L145
L151:
	;
	if v231 == int32(55217117) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v245 = int32(3)
	goto L145
L153:
	;
	goto L154
L154:
	;
	if v231 != int32(2097410353) {
		goto L146
	} else {
		goto L155
	}
L155:
	;
	v245 = int32(4)
	goto L145
L156:
	;
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 56, 1))))
	if v258&int32(1) == int32(0) {
		goto L161
	} else {
		goto L162
	}
L157:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v257 = v256
	goto L159
L158:
	;
	v257 = int32(-173)
	goto L159
L159:
	;
	goto L156
L160:
	;
	if base.Ui32(int32(-4)) < base.Ui32(l8) {
		goto L222
	} else {
		goto L223
	}
L161:
	;
	if l5 != 0 {
		goto L166
	} else {
		goto L167
	}
L162:
	;
	goto L163
L163:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	if v372 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L164:
	;
	if v369 != int32(1) {
		goto L160
	} else {
		goto L217
	}
L165:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v268 == int32(0) {
		goto L172
	} else {
		goto L173
	}
L166:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 36, 4)))
	if v265 != 0 {
		goto L165
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v369 = int32(-1)
	goto L164
L169:
	;
	goto L168
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 16488, 4))) = int32(0)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	if v296 != 0 {
		goto L179
	} else {
		goto L180
	}
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 16488, 4))) = int32(0)
	v369 = int32(-1)
	goto L164
L172:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v278 == int32(0) {
		goto L170
	} else {
		goto L176
	}
L173:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 4)))
	if v271 == int32(0) {
		goto L171
	} else {
		goto L174
	}
L174:
	;
	v274 = F_sp_copy(m, v271, v265)
	mBase = m.M
	if v274 == int32(0) {
		goto L172
	} else {
		goto L175
	}
L175:
	;
	goto L171
L176:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4)))
	if v281 == int32(0) {
		goto L171
	} else {
		goto L177
	}
L177:
	;
	v286 = F_sp_copy(m, v281, v265+int32(2060))
	mBase = m.M
	if v286 == int32(0) {
		goto L170
	} else {
		goto L178
	}
L178:
	;
	goto L171
L179:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
	if v297 != 0 {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	goto L181
L181:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	if v307 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 16488, 4))) = int32(1)
	goto L181
L183:
	;
	v300 = F_sp_copy(m, v297, v265+int32(4120))
	mBase = m.M
	if v300 == int32(0) {
		goto L182
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	v369 = int32(-1)
	goto L164
L186:
	;
	goto L185
L187:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	if v318 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L188:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 4, 4)))
	if v310 != 0 {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v313 = F_sp_copy(m, v310, v265+int32(6180))
	mBase = m.M
	if v313 == int32(0) {
		goto L187
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	v369 = int32(-1)
	goto L164
L192:
	;
	goto L191
L193:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	if v329 == int32(0) {
		goto L199
	} else {
		goto L200
	}
L194:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
	if v321 != 0 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v324 = F_sp_copy(m, v321, v265+int32(8240))
	mBase = m.M
	if v324 == int32(0) {
		goto L193
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	v369 = int32(-1)
	goto L164
L198:
	;
	goto L197
L199:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v340 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L200:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
	if v332 != 0 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v335 = F_sp_copy(m, v332, v265+int32(10300))
	mBase = m.M
	if v335 == int32(0) {
		goto L199
	} else {
		goto L204
	}
L202:
	;
	goto L203
L203:
	;
	v369 = int32(-1)
	goto L164
L204:
	;
	goto L203
L205:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4)))
	if v351 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L206:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4)))
	if v343 != 0 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v346 = F_sp_copy(m, v343, v265+int32(12360))
	mBase = m.M
	if v346 == int32(0) {
		goto L205
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	v369 = int32(-1)
	goto L164
L210:
	;
	goto L209
L211:
	;
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 56, 1))))
	v363 = int32(1)
	v364 = v362 | v363
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 56, 1))) = uint8(v364)
	v369 = v363
	goto L164
L212:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 4, 4)))
	if v354 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v357 = F_sp_copy(m, v354, v265+int32(14420))
	mBase = m.M
	if v357 == int32(0) {
		goto L211
	} else {
		goto L216
	}
L214:
	;
	goto L215
L215:
	;
	v369 = int32(-1)
	goto L164
L216:
	;
	goto L215
L217:
	;
	goto L163
L218:
	;
	goto L160
L219:
	;
	goto L218
L220:
	;
	goto L221
L221:
	;
	v376 = F_sp_unsigned_bin_size(m, v372)
	mBase = m.M
	goto L218
L222:
	;
	v380 = v257
	goto L224
L223:
	;
	v380 = l8
	goto L224
L224:
	;
	if v380 < int32(0) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v384 = int32(-3)
	goto L227
L226:
	;
	v384 = v380
	goto L227
L227:
	;
	v386 = int32(4)
	v387 = v245 - v386
	if base.Ui32(v387) <= base.Ui32(v386) {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	v394 = F_wc_RsaPSS_Verify_ex(m, l3, l4, v24, l4, v208, v393, v384, v194)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L7
	} else {
		goto L232
	}
L229:
	;
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387+int32(15987152))), 0, 1))))
	v393 = v392
	goto L231
L230:
	;
	v393 = int32(0)
	goto L231
L231:
	;
	goto L228
L232:
	;
	if int32(0) < v394 {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	if v194 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L234:
	;
	goto L235
L235:
	;
	goto L13
L236:
	;
	v456 = F_wc_RsaPSS_CheckPadding_ex2(m, l1, l2, v24, v394, v208, v384, v455, v455)
	mBase = m.M
	goto L257
L237:
	;
	v455 = int32(0)
	goto L236
L238:
	;
	goto L239
L239:
	;
	v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 2))))
	if v404 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v455 = int32(0)
	goto L236
L241:
	;
	goto L242
L242:
	;
	v417 = v404<<(uint(int32(2))%32) + v194 + int32(4)
	v419 = v404 << (uint(int32(5)) % 32)
	v420 = v404 + int32(1)
	goto L244
L243:
	;
	if base.Ui32(v421) <= base.Ui32(int32(65535)) {
		goto L248
	} else {
		goto L249
	}
L244:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	if v421 != 0 {
		goto L243
	} else {
		goto L246
	}
L245:
	;
	v455 = int32(0)
	goto L236
L246:
	;
	v427 = v420 - int32(1)
	if int32(2) <= v427 {
		v417 = v417 - int32(4)
		v419 = v419 - int32(32)
		v420 = v427
		goto L244
	} else {
		goto L247
	}
L247:
	;
	goto L245
L248:
	;
	v455 = v419 - base.I32_clz(v421)
	goto L236
L249:
	;
	goto L250
L250:
	;
	if int32(0) <= v421 {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v438 = v421
	v439 = v419
	goto L254
L252:
	;
	v449 = v419
	goto L253
L253:
	;
	v455 = v449
	goto L236
L254:
	;
	v441 = int32(1)
	v442 = v439 - v441
	v444 = v438 << (uint(v441) % 32)
	if int32(0) <= v444 {
		v438 = v444
		v439 = v442
		goto L254
	} else {
		goto L256
	}
L255:
	;
	v449 = v442
	goto L253
L256:
	;
	goto L255
L257:
	;
	if v456 != 0 {
		goto L13
	} else {
		goto L258
	}
L258:
	;
	F_wolfSSL_Free(m, v24)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L7
	} else {
		goto L259
	}
L259:
	;
	v478 = int32(1)
	goto L1
L260:
	;
	v478 = v469
	goto L1
}
