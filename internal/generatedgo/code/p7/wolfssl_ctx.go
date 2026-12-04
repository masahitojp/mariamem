package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CTX_DisableCRL(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	v3 = int32(-173)
	if l0 == int32(0) {
		v15 = v3
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		if v6 == int32(0) {
			v15 = v3
		} else {
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 116, 1))))
			v11 = v9 & int32(252)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 116, 1))) = uint8(v11)
			v15 = int32(1)
		}
	}
	return v15
}
func F_wolfSSL_CTX_LoadCRLBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	v7, v7__h = 0x0, 0x0
	v8 = int32(-173)
	if l0 == int32(0) {
		v74 = v8
		return v74
	} else {
		if l2 <= int32(0) {
			v74 = v8
			return v74
		} else {
			if l1 == int32(0) {
				v74 = v8
				return v74
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				if v15 == int32(0) {
					v74 = v8
					return v74
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
					if v18 != 0 {
						v69 = v18
						v71 = F_BufferLoadCRL(m, v69, l1, l2, l3, int32(1))
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							v74 = v71
							return v74
						}
					} else {
						v20 = F_wolfSSL_Malloc(m, int32(44))
						mBase = m.M
						v23 = m.ExcPending
						if v23 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v20
							if v20 == int32(0) {
								v74 = int32(-1)
								return v74
							} else {
								v28 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v28
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 8))) = int64(0)
								v32, v32__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v20, int32(16), v32, v32__h)
								base.Simd_p_v128_store(m, v20, v28, v7, v7__h)
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
								if v15 != 0 {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
									v41 = v39
								} else {
									v41 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v15
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 40, 4))) = v41
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 8))) = int64(0)
								v49 = F_wc_InitMutex(m, v37+int32(12))
								mBase = m.M
								if v49 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4))) = int32(0)
								}
								if v49 != 0 {
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
									F_FreeCRL(m, v54, int32(1))
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = int32(0)
										return int32(-1)
									}
								} else {
									v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 1))))
									v64 = v62 | int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 1))) = uint8(v64)
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
									v69 = v66
									v71 = F_BufferLoadCRL(m, v69, l1, l2, l3, int32(1))
									mBase = m.M
									v72 = m.ExcPending
									if v72 != 0 {
										return int32(0)
									} else {
										v74 = v71
										return v74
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
func F_wolfSSL_CTX_clear_mode(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	switch l1 - int32(2) {
	case 0:
		v8 = int32(253)
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))))
		v10 = v9 & v8
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))) = uint8(v10)
	case 1:
		v8 = int32(251)
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))))
		v10 = v9 & v8
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))) = uint8(v10)
	default:
	}
	return int32(0)
}
func F_wolfSSL_CTX_get0_CA_list(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		return v6
	}
}
func F_wolfSSL_CTX_get_verify_mode(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	v2 = int32(0)
	if l0 == v2 {
		v21 = v2
	} else {
		v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		if v5&int32(2) != 0 {
			v21 = v2
		} else {
			v8 = int32(1)
			v21 = v5<<(uint(v8)%32)&int32(16) | (int32(base.Ui32(v5)>>(uint(v8)%32))&int32(2) | v5&v8)
		}
	}
	return v21
}
func F_wolfSSL_CTX_new_ex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
	if v6 != 0 {
		if l0 == int32(0) {
			return v3
		} else {
			v18 = F_wolfSSL_Malloc(m, int32(364))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v18 == int32(0) {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						return v3
					}
				} else {
					v22 = F_InitSSL_Ctx(m, v18, l0, l1)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if int32(0) <= v22 {
							return v18
						} else {
							F_FreeSSL_Ctx(m, v18)
							mBase = m.M
							v28 = m.ExcPending
							if v28 != 0 {
								return int32(0)
							} else {
								return v3
							}
						}
					}
				}
			}
		}
	} else {
		v7 = F_wolfSSL_Init(m)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(1) {
				if l0 == int32(0) {
					return v3
				} else {
					v18 = F_wolfSSL_Malloc(m, int32(364))
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						if v18 == int32(0) {
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return int32(0)
							} else {
								return v3
							}
						} else {
							v22 = F_InitSSL_Ctx(m, v18, l0, l1)
							mBase = m.M
							v23 = m.ExcPending
							if v23 != 0 {
								return int32(0)
							} else {
								if int32(0) <= v22 {
									return v18
								} else {
									F_FreeSSL_Ctx(m, v18)
									mBase = m.M
									v28 = m.ExcPending
									if v28 != 0 {
										return int32(0)
									} else {
										return v3
									}
								}
							}
						}
					}
				}
			} else {
				if l0 == int32(0) {
					return v3
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						return v3
					}
				}
			}
		}
	}
}
func F_wolfSSL_CTX_no_dhe_psk(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	if l0 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v8)
		v13 = v5 + int32(14)
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
		v15 = int32(3)
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
		if base.B2i32(v14 == v15)&base.B2i32(base.Ui32(v15) < base.Ui32(v17)) != 0 {
			v21 = int32(0)
		} else {
			v21 = int32(-173)
		}
		v23 = v21
	} else {
		v23 = int32(-173)
	}
	m.G0 = v5 + int32(16)
	return v23
}
func F_wolfSSL_CTX_sess_get_cache_size(m *base.Module, l0 int32) int32 {
	return int32(33)
}
func F_wolfSSL_CTX_set1_groups(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v196 int32
	_ = v196
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	if l2 == v4 {
		v267 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(48)
	return v267
L2:
	;
	if int32(10) < l2 {
		v267 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(0) < l2 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v20 = l1
	v23 = v11
	v26 = l2
	goto L7
L5:
	;
	goto L6
L6:
	;
	v255 = F_wolfSSL_CTX_set_groups(m, l0, v11, l2)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L187
	} else {
		goto L188
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v28 = int32(65535)
	v34 = (v27&v28 - int32(15)) & v28
	if base.Ui32(v34) <= base.Ui32(int32(245)) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	if v40 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(15930416))), 0, 1))))
	v40 = v39
	goto L12
L11:
	;
	v40 = int32(0)
	goto L12
L12:
	;
	goto L9
L13:
	;
	switch int32(3) {
	case 0:
		goto L32
	case 1:
		goto L31
	case 2:
		goto L30
	case 3:
		goto L29
	case 4:
		goto L28
	default:
		v221 = int32(-1)
		goto L17
	case 6:
		goto L27
	case 7:
		goto L26
	case 8:
		goto L25
	case 9:
		goto L24
	case 10:
		goto L23
	case 11:
		goto L22
	case 12:
		goto L20
	case 13:
		goto L19
	case 14:
		goto L21
	}
L14:
	;
	v239 = v27
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v239
	v241 = int32(4)
	v246 = v26 - int32(1)
	if v246 != 0 {
		v20 = v20 + v241
		v23 = v23 + v241
		v26 = v246
		goto L7
	} else {
		goto L186
	}
L16:
	;
	switch v223 - int32(2131000840) {
	case 0:
		goto L181
	case 1:
		goto L182
	case 2:
		v234 = int32(21)
		goto L179
	default:
		goto L183
	}
L17:
	;
	v223 = v221
	goto L16
L18:
	;
	v221 = int32(-1)
	goto L17
L19:
	;
	if v27 <= int32(33260063) {
		goto L164
	} else {
		goto L165
	}
L20:
	;
	switch v27 - int32(2142468823) {
	case 0, 12:
		v221 = v27
		goto L17
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L18
	default:
		goto L162
	}
L21:
	;
	if base.Ui32(int32(3)) <= base.Ui32(v27-int32(1)) {
		goto L18
	} else {
		goto L161
	}
L22:
	;
	v196 = int32(2092332078)
	if v27 != v196 {
		goto L18
	} else {
		goto L160
	}
L23:
	;
	if v27 <= int32(117571885) {
		goto L149
	} else {
		goto L150
	}
L24:
	;
	if v27 != int32(73) {
		goto L18
	} else {
		goto L148
	}
L25:
	;
	if v27 != int32(75) {
		goto L18
	} else {
		goto L147
	}
L26:
	;
	if v27 == int32(179) {
		goto L141
	} else {
		goto L142
	}
L27:
	;
	if v27 <= int32(2145394089) {
		goto L107
	} else {
		goto L108
	}
L28:
	;
	switch v27 - int32(66) {
	case 0:
		goto L103
	case 1:
		goto L102
	default:
		goto L104
	}
L29:
	;
	switch v27 - int32(704) {
	case 0:
		goto L93
	case 1:
		goto L92
	case 2:
		goto L91
	case 3:
		goto L90
	case 4:
		goto L84
	case 5:
		goto L89
	case 6:
		goto L88
	case 7:
		goto L83
	case 8:
		goto L82
	case 9:
		goto L87
	case 10:
		goto L81
	case 11:
		goto L86
	case 12:
		goto L85
	default:
		goto L94
	}
L30:
	;
	if v27 == int32(18) {
		goto L68
	} else {
		goto L69
	}
L31:
	;
	if v27 <= int32(415) {
		goto L58
	} else {
		goto L59
	}
L32:
	;
	if v27 <= int32(1095) {
		goto L42
	} else {
		goto L43
	}
L33:
	;
	v223 = int32(2092137200)
	goto L16
L34:
	;
	v223 = int32(2092137203)
	goto L16
L35:
	;
	v223 = int32(2092137202)
	goto L16
L36:
	;
	v223 = int32(2092137213)
	goto L16
L37:
	;
	v223 = int32(2092137209)
	goto L16
L38:
	;
	v223 = int32(2092137208)
	goto L16
L39:
	;
	v223 = int32(2092137211)
	goto L16
L40:
	;
	v223 = int32(2092137214)
	goto L16
L41:
	;
	if v27 != int32(64) {
		goto L18
	} else {
		goto L47
	}
L42:
	;
	switch v27 - int32(672) {
	case 0:
		goto L39
	case 1:
		goto L38
	case 2:
		goto L37
	case 3:
		goto L40
	default:
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	switch v27 - int32(1096) {
	case 0:
		goto L36
	case 1:
		goto L35
	case 2:
		goto L34
	case 3:
		goto L33
	default:
		goto L18
	}
L45:
	;
	if v27 != int32(40) {
		goto L41
	} else {
		goto L46
	}
L46:
	;
	v223 = int32(55217117)
	goto L16
L47:
	;
	v223 = int32(2097410353)
	goto L16
L48:
	;
	v223 = int32(1246462487)
	goto L16
L49:
	;
	v223 = int32(1296794135)
	goto L16
L50:
	;
	v223 = int32(1280016919)
	goto L16
L51:
	;
	v223 = int32(1330348567)
	goto L16
L52:
	;
	if v27 != int32(416) {
		goto L18
	} else {
		goto L67
	}
L53:
	;
	v223 = int32(2025223215)
	goto L16
L54:
	;
	v223 = int32(2025223214)
	goto L16
L55:
	;
	v223 = int32(2025223209)
	goto L16
L56:
	;
	v223 = int32(2025223212)
	goto L16
L57:
	;
	v223 = int32(2025223207)
	goto L16
L58:
	;
	if v27 == int32(9) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	switch v27 - int32(668) {
	case 0:
		goto L55
	case 1:
		goto L54
	case 2:
		goto L53
	case 3:
		goto L56
	default:
		goto L66
	}
L61:
	;
	v223 = int32(2025223200)
	goto L16
L62:
	;
	goto L63
L63:
	;
	if v27 == int32(65) {
		goto L57
	} else {
		goto L64
	}
L64:
	;
	if v27 != int32(99) {
		goto L18
	} else {
		goto L65
	}
L65:
	;
	v223 = int32(2025223206)
	goto L16
L66:
	;
	switch v27 - int32(793) {
	case 0:
		goto L51
	case 1:
		goto L50
	case 2:
		goto L49
	case 3:
		goto L48
	default:
		goto L52
	}
L67:
	;
	v223 = int32(826901015)
	goto L16
L68:
	;
	v97 = int32(826901527)
	goto L70
L69:
	;
	v97 = int32(-1)
	goto L70
L70:
	;
	if v27 == int32(16) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v100 = int32(2025223203)
	goto L73
L72:
	;
	v100 = v97
	goto L73
L73:
	;
	v223 = v100
	goto L16
L74:
	;
	v223 = int32(2113786843)
	goto L16
L75:
	;
	v223 = int32(2113786845)
	goto L16
L76:
	;
	v223 = int32(2113786847)
	goto L16
L77:
	;
	v223 = int32(2113786833)
	goto L16
L78:
	;
	v223 = int32(2113786835)
	goto L16
L79:
	;
	v223 = int32(2113786837)
	goto L16
L80:
	;
	v223 = int32(2113786839)
	goto L16
L81:
	;
	v223 = int32(2131000865)
	goto L16
L82:
	;
	v223 = int32(2131000843)
	goto L16
L83:
	;
	v223 = int32(2131000884)
	goto L16
L84:
	;
	v223 = int32(2131000866)
	goto L16
L85:
	;
	v223 = int32(2131000840)
	goto L16
L86:
	;
	v223 = int32(2131000841)
	goto L16
L87:
	;
	v223 = int32(2131000842)
	goto L16
L88:
	;
	v223 = int32(2131000885)
	goto L16
L89:
	;
	v223 = int32(2131000867)
	goto L16
L90:
	;
	v223 = int32(2131000886)
	goto L16
L91:
	;
	v223 = int32(2131000887)
	goto L16
L92:
	;
	v223 = int32(2131000876)
	goto L16
L93:
	;
	v223 = int32(2131000877)
	goto L16
L94:
	;
	switch v27 - int32(409) {
	case 0:
		v221 = int32(1330218263)
		goto L17
	case 1:
		goto L100
	case 2:
		goto L99
	case 3:
		goto L98
	case 4:
		goto L97
	case 5, 7, 8:
		goto L18
	case 6:
		goto L95
	case 9:
		goto L96
	default:
		goto L101
	}
L95:
	;
	v223 = int32(1229554967)
	goto L16
L96:
	;
	v223 = int32(1212777751)
	goto L16
L97:
	;
	v223 = int32(1263109399)
	goto L16
L98:
	;
	v223 = int32(1246332183)
	goto L16
L99:
	;
	v223 = int32(1296663831)
	goto L16
L100:
	;
	v223 = int32(1279886615)
	goto L16
L101:
	;
	switch v27 - int32(921) {
	case 0:
		goto L80
	default:
		goto L18
	case 2:
		goto L79
	case 4:
		goto L78
	case 6:
		goto L77
	case 8:
		goto L76
	case 10:
		goto L75
	case 12:
		goto L74
	}
L102:
	;
	v223 = int32(21728221)
	goto L16
L103:
	;
	v223 = int32(2097410348)
	goto L16
L104:
	;
	switch v27 - int32(2142468844) {
	case 0, 12:
		v221 = v27
		goto L17
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L18
	default:
		goto L105
	}
L105:
	;
	if v27 != int32(2142468816) {
		goto L18
	} else {
		goto L106
	}
L106:
	;
	v221 = v27
	goto L17
L107:
	;
	if v27 <= int32(2145000873) {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	goto L109
L109:
	;
	if v27 <= int32(2146311593) {
		goto L124
	} else {
		goto L125
	}
L110:
	;
	if v27 == int32(67109166) {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	goto L112
L112:
	;
	if v27 == int32(2145000874) {
		goto L117
	} else {
		goto L118
	}
L113:
	;
	v223 = v27
	goto L16
L114:
	;
	goto L115
L115:
	;
	if v27 != int32(2143886762) {
		goto L18
	} else {
		goto L116
	}
L116:
	;
	v221 = v27
	goto L17
L117:
	;
	v223 = v27
	goto L16
L118:
	;
	goto L119
L119:
	;
	if v27 == int32(2145131946) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v223 = v27
	goto L16
L121:
	;
	goto L122
L122:
	;
	if v27 != int32(2145328554) {
		goto L18
	} else {
		goto L123
	}
L123:
	;
	v221 = v27
	goto L17
L124:
	;
	if v27 == int32(2145394090) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	goto L126
L126:
	;
	if v27 == int32(2146311594) {
		goto L134
	} else {
		goto L135
	}
L127:
	;
	v223 = v27
	goto L16
L128:
	;
	goto L129
L129:
	;
	if v27 == int32(2145459626) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v223 = v27
	goto L16
L131:
	;
	goto L132
L132:
	;
	if v27 != int32(2146180522) {
		goto L18
	} else {
		goto L133
	}
L133:
	;
	v221 = v27
	goto L17
L134:
	;
	v223 = v27
	goto L16
L135:
	;
	goto L136
L136:
	;
	if v27 == int32(2146442666) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v223 = v27
	goto L16
L138:
	;
	goto L139
L139:
	;
	if v27 != int32(2146508202) {
		goto L18
	} else {
		goto L140
	}
L140:
	;
	v221 = v27
	goto L17
L141:
	;
	v175 = int32(120652078)
	goto L143
L142:
	;
	v175 = int32(-1)
	goto L143
L143:
	;
	if v27 == int32(178) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v178 = int32(70320430)
	goto L146
L145:
	;
	v178 = v175
	goto L146
L146:
	;
	v223 = v178
	goto L16
L147:
	;
	v223 = int32(14622122)
	goto L16
L148:
	;
	v223 = int32(17367342)
	goto L16
L149:
	;
	if v27 == int32(76) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	goto L151
L151:
	;
	if v27 == int32(201457966) {
		goto L156
	} else {
		goto L157
	}
L152:
	;
	v223 = int32(14294442)
	goto L16
L153:
	;
	goto L154
L154:
	;
	if v27 != int32(67240238) {
		goto L18
	} else {
		goto L155
	}
L155:
	;
	v221 = v27
	goto L17
L156:
	;
	v223 = v27
	goto L16
L157:
	;
	goto L158
L158:
	;
	if v27 != int32(117571886) {
		goto L18
	} else {
		goto L159
	}
L159:
	;
	v221 = v27
	goto L17
L160:
	;
	v221 = v196
	goto L17
L161:
	;
	v221 = v27
	goto L17
L162:
	;
	if v27 != int32(2142468863) {
		goto L18
	} else {
		goto L163
	}
L163:
	;
	v221 = v27
	goto L17
L164:
	;
	if v27 == int32(33259552) {
		goto L167
	} else {
		goto L168
	}
L165:
	;
	goto L166
L166:
	;
	if v27 == int32(33260064) {
		goto L171
	} else {
		goto L172
	}
L167:
	;
	v223 = v27
	goto L16
L168:
	;
	goto L169
L169:
	;
	if v27 != int32(33259808) {
		goto L18
	} else {
		goto L170
	}
L170:
	;
	v221 = v27
	goto L17
L171:
	;
	v223 = v27
	goto L16
L172:
	;
	goto L173
L173:
	;
	if v27 == int32(33260320) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v223 = v27
	goto L16
L175:
	;
	goto L176
L176:
	;
	if v27 == int32(1875195472) {
		v221 = v27
		goto L17
	} else {
		goto L177
	}
L177:
	;
	goto L18
L178:
	;
	if v236 == int32(0) {
		v267 = v4
		goto L1
	} else {
		goto L185
	}
L179:
	;
	v236 = v234
	goto L178
L180:
	;
	v234 = int32(0)
	goto L179
L181:
	;
	v236 = int32(25)
	goto L178
L182:
	;
	v236 = int32(24)
	goto L178
L183:
	;
	if v223 != int32(1229554967) {
		goto L180
	} else {
		goto L184
	}
L184:
	;
	v236 = int32(23)
	goto L178
L185:
	;
	v239 = v236
	goto L15
L186:
	;
	goto L8
L187:
	;
	return int32(0)
L188:
	;
	v267 = base.B2i32(v255 == int32(1))
	goto L1
}
func F_wolfSSL_CTX_set1_param(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v155 int32
	_ = v155
	v5 = int32(1)
	if l0 == int32(0) {
		v155 = v5
		return v155
	} else {
		if l1 == int32(0) {
			v155 = v5
			return v155
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
			if v10 == int32(0) {
				return int32(0)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v15 | int32(1)
				if v10 == int32(0) {
				} else {
					if l1 == int32(0) {
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
						v31 = v29 | v30
						if v31&int32(8) != 0 {
						} else {
							if v31&int32(16) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(0)
							} else {
							}
							v38 = int32(2)
							v39 = v31 & v38
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
							if v41&v38 != 0 {
								v44 = v39
							} else {
								v44 = int32(1)
							}
							if v44 != 0 {
								v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v41 & int32(-3)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v45
								if v39 != 0 {
									v62 = int32(0)
									v64 = l1 + int32(24)
									v65 = F_strlen(m, v64)
									mBase = m.M
									if v65 == v62 {
										v97 = v62
									} else {
										v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v64-int32(1))), 0, 1))))
										if v71 != 0 {
											v72 = int32(255)
											if base.Ui32(v72) <= base.Ui32(v65) {
												v75 = v72
											} else {
												v75 = v65
											}
											v85 = v75
											v87 = v10 + int32(24)
											if v85 != 0 {
												base.MemoryCopy(m, v87, v64, v85)
											} else {
											}
											v90 = int32(256) - v85
											if v90 == int32(0) {
												v97 = v85
											} else {
												base.MemoryFill(m, v87+v85, int32(0), v90)
												v97 = v85
											}
										} else {
											v76 = int32(255)
											v78 = v65 - int32(1)
											if base.Ui32(v76) <= base.Ui32(v78) {
												v81 = v76
											} else {
												v81 = v78
											}
											if v78 == int32(0) {
												v97 = v81
											} else {
												v85 = v81
												v87 = v10 + int32(24)
												if v85 != 0 {
													base.MemoryCopy(m, v87, v64, v85)
												} else {
												}
												v90 = int32(256) - v85
												if v90 == int32(0) {
													v97 = v85
												} else {
													base.MemoryFill(m, v87+v85, int32(0), v90)
													v97 = v85
												}
											}
										}
									}
									v100 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v97)), 24, 1))) = uint8(v100)
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 280, 4))) = v102
									if v39 != 0 {
										v122 = int32(284)
										v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
										mBase = m.M
										v128 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
									} else {
										v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
										if v108 == int32(0) {
										} else {
											v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 1))))
											if v111 == int32(0) {
												v122 = int32(284)
												v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
												mBase = m.M
												v128 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
											} else {
												if v31&int32(1) == int32(0) {
												} else {
													v122 = int32(284)
													v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
													mBase = m.M
													v128 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
												}
											}
										}
									}
								} else {
									v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
									if v51 == int32(0) {
										v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
										if v108 == int32(0) {
										} else {
											v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 1))))
											if v111 == int32(0) {
												v122 = int32(284)
												v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
												mBase = m.M
												v128 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
											} else {
												if v31&int32(1) == int32(0) {
												} else {
													v122 = int32(284)
													v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
													mBase = m.M
													v128 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
												}
											}
										}
									} else {
										v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
										if v54 == int32(0) {
											v62 = int32(0)
											v64 = l1 + int32(24)
											v65 = F_strlen(m, v64)
											mBase = m.M
											if v65 == v62 {
												v97 = v62
											} else {
												v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v64-int32(1))), 0, 1))))
												if v71 != 0 {
													v72 = int32(255)
													if base.Ui32(v72) <= base.Ui32(v65) {
														v75 = v72
													} else {
														v75 = v65
													}
													v85 = v75
													v87 = v10 + int32(24)
													if v85 != 0 {
														base.MemoryCopy(m, v87, v64, v85)
													} else {
													}
													v90 = int32(256) - v85
													if v90 == int32(0) {
														v97 = v85
													} else {
														base.MemoryFill(m, v87+v85, int32(0), v90)
														v97 = v85
													}
												} else {
													v76 = int32(255)
													v78 = v65 - int32(1)
													if base.Ui32(v76) <= base.Ui32(v78) {
														v81 = v76
													} else {
														v81 = v78
													}
													if v78 == int32(0) {
														v97 = v81
													} else {
														v85 = v81
														v87 = v10 + int32(24)
														if v85 != 0 {
															base.MemoryCopy(m, v87, v64, v85)
														} else {
														}
														v90 = int32(256) - v85
														if v90 == int32(0) {
															v97 = v85
														} else {
															base.MemoryFill(m, v87+v85, int32(0), v90)
															v97 = v85
														}
													}
												}
											}
											v100 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v97)), 24, 1))) = uint8(v100)
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 280, 4))) = v102
											if v39 != 0 {
												v122 = int32(284)
												v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
												mBase = m.M
												v128 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
											} else {
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
												if v108 == int32(0) {
												} else {
													v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 1))))
													if v111 == int32(0) {
														v122 = int32(284)
														v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
														mBase = m.M
														v128 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
													} else {
														if v31&int32(1) == int32(0) {
														} else {
															v122 = int32(284)
															v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
															mBase = m.M
															v128 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
														}
													}
												}
											}
										} else {
											if v31&int32(1) == int32(0) {
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
												if v108 == int32(0) {
												} else {
													v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 1))))
													if v111 == int32(0) {
														v122 = int32(284)
														v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
														mBase = m.M
														v128 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
													} else {
														if v31&int32(1) == int32(0) {
														} else {
															v122 = int32(284)
															v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
															mBase = m.M
															v128 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
														}
													}
												}
											} else {
												v62 = int32(0)
												v64 = l1 + int32(24)
												v65 = F_strlen(m, v64)
												mBase = m.M
												if v65 == v62 {
													v97 = v62
												} else {
													v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v64-int32(1))), 0, 1))))
													if v71 != 0 {
														v72 = int32(255)
														if base.Ui32(v72) <= base.Ui32(v65) {
															v75 = v72
														} else {
															v75 = v65
														}
														v85 = v75
														v87 = v10 + int32(24)
														if v85 != 0 {
															base.MemoryCopy(m, v87, v64, v85)
														} else {
														}
														v90 = int32(256) - v85
														if v90 == int32(0) {
															v97 = v85
														} else {
															base.MemoryFill(m, v87+v85, int32(0), v90)
															v97 = v85
														}
													} else {
														v76 = int32(255)
														v78 = v65 - int32(1)
														if base.Ui32(v76) <= base.Ui32(v78) {
															v81 = v76
														} else {
															v81 = v78
														}
														if v78 == int32(0) {
															v97 = v81
														} else {
															v85 = v81
															v87 = v10 + int32(24)
															if v85 != 0 {
																base.MemoryCopy(m, v87, v64, v85)
															} else {
															}
															v90 = int32(256) - v85
															if v90 == int32(0) {
																v97 = v85
															} else {
																base.MemoryFill(m, v87+v85, int32(0), v90)
																v97 = v85
															}
														}
													}
												}
												v100 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v97)), 24, 1))) = uint8(v100)
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 280, 4))) = v102
												if v39 != 0 {
													v122 = int32(284)
													v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
													mBase = m.M
													v128 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
												} else {
													v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
													if v108 == int32(0) {
													} else {
														v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 1))))
														if v111 == int32(0) {
															v122 = int32(284)
															v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
															mBase = m.M
															v128 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
														} else {
															if v31&int32(1) == int32(0) {
															} else {
																v122 = int32(284)
																v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
																mBase = m.M
																v128 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
								if v51 == int32(0) {
									v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
									if v108 == int32(0) {
									} else {
										v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 1))))
										if v111 == int32(0) {
											v122 = int32(284)
											v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
											mBase = m.M
											v128 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
										} else {
											if v31&int32(1) == int32(0) {
											} else {
												v122 = int32(284)
												v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
												mBase = m.M
												v128 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
											}
										}
									}
								} else {
									v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
									if v54 == int32(0) {
										v62 = int32(0)
										v64 = l1 + int32(24)
										v65 = F_strlen(m, v64)
										mBase = m.M
										if v65 == v62 {
											v97 = v62
										} else {
											v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v64-int32(1))), 0, 1))))
											if v71 != 0 {
												v72 = int32(255)
												if base.Ui32(v72) <= base.Ui32(v65) {
													v75 = v72
												} else {
													v75 = v65
												}
												v85 = v75
												v87 = v10 + int32(24)
												if v85 != 0 {
													base.MemoryCopy(m, v87, v64, v85)
												} else {
												}
												v90 = int32(256) - v85
												if v90 == int32(0) {
													v97 = v85
												} else {
													base.MemoryFill(m, v87+v85, int32(0), v90)
													v97 = v85
												}
											} else {
												v76 = int32(255)
												v78 = v65 - int32(1)
												if base.Ui32(v76) <= base.Ui32(v78) {
													v81 = v76
												} else {
													v81 = v78
												}
												if v78 == int32(0) {
													v97 = v81
												} else {
													v85 = v81
													v87 = v10 + int32(24)
													if v85 != 0 {
														base.MemoryCopy(m, v87, v64, v85)
													} else {
													}
													v90 = int32(256) - v85
													if v90 == int32(0) {
														v97 = v85
													} else {
														base.MemoryFill(m, v87+v85, int32(0), v90)
														v97 = v85
													}
												}
											}
										}
										v100 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v97)), 24, 1))) = uint8(v100)
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 280, 4))) = v102
										if v39 != 0 {
											v122 = int32(284)
											v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
											mBase = m.M
											v128 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
										} else {
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
											if v108 == int32(0) {
											} else {
												v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 1))))
												if v111 == int32(0) {
													v122 = int32(284)
													v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
													mBase = m.M
													v128 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
												} else {
													if v31&int32(1) == int32(0) {
													} else {
														v122 = int32(284)
														v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
														mBase = m.M
														v128 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
													}
												}
											}
										}
									} else {
										if v31&int32(1) == int32(0) {
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
											if v108 == int32(0) {
											} else {
												v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 1))))
												if v111 == int32(0) {
													v122 = int32(284)
													v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
													mBase = m.M
													v128 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
												} else {
													if v31&int32(1) == int32(0) {
													} else {
														v122 = int32(284)
														v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
														mBase = m.M
														v128 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
													}
												}
											}
										} else {
											v62 = int32(0)
											v64 = l1 + int32(24)
											v65 = F_strlen(m, v64)
											mBase = m.M
											if v65 == v62 {
												v97 = v62
											} else {
												v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v64-int32(1))), 0, 1))))
												if v71 != 0 {
													v72 = int32(255)
													if base.Ui32(v72) <= base.Ui32(v65) {
														v75 = v72
													} else {
														v75 = v65
													}
													v85 = v75
													v87 = v10 + int32(24)
													if v85 != 0 {
														base.MemoryCopy(m, v87, v64, v85)
													} else {
													}
													v90 = int32(256) - v85
													if v90 == int32(0) {
														v97 = v85
													} else {
														base.MemoryFill(m, v87+v85, int32(0), v90)
														v97 = v85
													}
												} else {
													v76 = int32(255)
													v78 = v65 - int32(1)
													if base.Ui32(v76) <= base.Ui32(v78) {
														v81 = v76
													} else {
														v81 = v78
													}
													if v78 == int32(0) {
														v97 = v81
													} else {
														v85 = v81
														v87 = v10 + int32(24)
														if v85 != 0 {
															base.MemoryCopy(m, v87, v64, v85)
														} else {
														}
														v90 = int32(256) - v85
														if v90 == int32(0) {
															v97 = v85
														} else {
															base.MemoryFill(m, v87+v85, int32(0), v90)
															v97 = v85
														}
													}
												}
											}
											v100 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v97)), 24, 1))) = uint8(v100)
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 280, 4))) = v102
											if v39 != 0 {
												v122 = int32(284)
												v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
												mBase = m.M
												v128 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
											} else {
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
												if v108 == int32(0) {
												} else {
													v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 1))))
													if v111 == int32(0) {
														v122 = int32(284)
														v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
														mBase = m.M
														v128 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
													} else {
														if v31&int32(1) == int32(0) {
														} else {
															v122 = int32(284)
															v127 = F_wc_strlcpy(m, v10+v122, l1+v122, int32(46))
															mBase = m.M
															v128 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 329, 1))) = uint8(v128)
														}
													}
												}
											}
										}
									}
								}
							}
							if v31&int32(4) == int32(0) {
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
								v142 = v138
							} else {
								v139 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v139
								v142 = v139
							}
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v142 | v143
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v15
				v155 = int32(1)
				return v155
			}
		}
	}
}
func F_wolfSSL_CTX_set_info_callback(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_CTX_set_session_id_context(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	v3 = l2
	v4 = int32(0)
	if l1 == v4 {
		v16 = v4
	} else {
		if l0 == int32(0) {
			v16 = v4
		} else {
			if base.Ui32(int32(32)) < base.Ui32(v3) {
				v16 = v4
			} else {
				if v3 != 0 {
					base.MemoryCopy(m, l0+int32(148), l1, v3)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 1))) = uint8(v3)
				v16 = int32(1)
			}
		}
	}
	return v16
}
func F_wolfSSL_CTX_use_PrivateKey(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l0 == v3 {
		v44 = v3
		m.G0 = v7 + int32(16)
		return v44
	} else {
		if l1 == int32(0) {
			v44 = v3
			m.G0 = v7 + int32(16)
			return v44
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v13 == int32(0) {
				v44 = v3
				m.G0 = v7 + int32(16)
				return v44
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				switch v16 - int32(16) {
				case 0:
					v19 = F_PopulateRSAEvpPkeyDer(m, l1)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						v26 = v19
						if v26 == int32(0) {
							v44 = v3
							m.G0 = v7 + int32(16)
							return v44
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							v31 = int32(2)
							v33 = int32(0)
							v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
							v42 = F_ProcessBuffer(m, l0, v29, v30, v31, int32(1), v33, v7+int32(12), v33, base.B2i32(v37&v31 == v33), l1)
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								v44 = v42
								m.G0 = v7 + int32(16)
								return v44
							}
						}
					}
				default:
					v44 = v3
					m.G0 = v7 + int32(16)
					return v44
				case 2:
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
					v24 = F_ECC_populate_EVP_PKEY(m, l1, v23)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						v26 = v24
						if v26 == int32(0) {
							v44 = v3
							m.G0 = v7 + int32(16)
							return v44
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							v31 = int32(2)
							v33 = int32(0)
							v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
							v42 = F_ProcessBuffer(m, l0, v29, v30, v31, int32(1), v33, v7+int32(12), v33, base.B2i32(v37&v31 == v33), l1)
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								v44 = v42
								m.G0 = v7 + int32(16)
								return v44
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CTX_use_certificate_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	if l0 == int32(0) {
		v7 = int32(0)
		v13 = F_ProcessBuffer(m, v7, l1, l2, l3, v7, v7, v7, v7, int32(1), l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v13
		}
	} else {
		v18 = int32(0)
		v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		v27 = F_ProcessBuffer(m, l0, l1, l2, l3, v18, v18, v18, v18, base.B2i32(v22&int32(2) == v18), l0)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			return v27
		}
	}
}
func F_wolfssl_ctx_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	v9 = m.G0
	v11 = v9 - int32(6208)
	m.G0 = v11
	v13 = int32(-401)
	v15 = l2 & int32(65535)
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 130, 2))))
	if base.Ui32(v15) < base.Ui32(v16) {
		v96 = v13
		m.G0 = v11 + int32(6208)
		return v96
	} else {
		v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 2))))
		if base.Ui32(v18) < base.Ui32(v15) {
			v96 = v13
			m.G0 = v11 + int32(6208)
			return v96
		} else {
			v22 = F_wc_InitRng(m, v11+int32(6192))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v22 == int32(0) {
					if v11 == int32(0) {
						v45 = int32(-173)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6180, 8))) = int64(0)
						v37 = int32(0)
						v40 = F_sp_init_multi(m, v11, v11+int32(2060), v11+int32(4120), v37, v37, v37)
						mBase = m.M
						if v40 != 0 {
							v45 = int32(-125)
						} else {
							v42 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6184, 4))) = v42
							v45 = v42
						}
					}
					if v45 == int32(0) {
						v48 = int32(0)
						v53 = F__DhSetKey(m, v11, l1, l2, l3, l4, v48, v48, v48, v11+int32(6192))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							if v11 != 0 {
								F_sp_clear(m, v11)
								mBase = m.M
								F_sp_clear(m, v11+int32(2060))
								mBase = m.M
								F_sp_clear(m, v11+int32(4120))
								mBase = m.M
							} else {
							}
							v63 = v53
							v66 = F_wc_FreeRng(m, v11+int32(6192))
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v68 = v63
								v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
								if base.Ui32(v68) < base.Ui32(int32(2)) {
									v76 = int32(16)
								} else {
									v76 = int32(0)
								}
								v77 = v69&int32(239) | v76
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v77)
								if base.Ui32(int32(1)) < base.Ui32(v68) {
									v96 = v68
									m.G0 = v11 + int32(6208)
									return v96
								} else {
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
									if v81 != 0 {
										F_wolfSSL_Free(m, v81)
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											return int32(0)
										} else {
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
											if v84 != 0 {
												F_wolfSSL_Free(m, v84)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
													v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
													v93 = v91 | int32(4096)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
													v96 = int32(1)
													m.G0 = v11 + int32(6208)
													return v96
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
												v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
												v93 = v91 | int32(4096)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
												v96 = int32(1)
												m.G0 = v11 + int32(6208)
												return v96
											}
										}
									} else {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
										if v84 != 0 {
											F_wolfSSL_Free(m, v84)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
												v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
												v93 = v91 | int32(4096)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
												v96 = int32(1)
												m.G0 = v11 + int32(6208)
												return v96
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
											v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
											v93 = v91 | int32(4096)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
											v96 = int32(1)
											m.G0 = v11 + int32(6208)
											return v96
										}
									}
								}
							}
						}
					} else {
						v63 = v45
						v66 = F_wc_FreeRng(m, v11+int32(6192))
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							v68 = v63
							v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
							if base.Ui32(v68) < base.Ui32(int32(2)) {
								v76 = int32(16)
							} else {
								v76 = int32(0)
							}
							v77 = v69&int32(239) | v76
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v77)
							if base.Ui32(int32(1)) < base.Ui32(v68) {
								v96 = v68
								m.G0 = v11 + int32(6208)
								return v96
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
								if v81 != 0 {
									F_wolfSSL_Free(m, v81)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int32(0)
									} else {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
										if v84 != 0 {
											F_wolfSSL_Free(m, v84)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
												v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
												v93 = v91 | int32(4096)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
												v96 = int32(1)
												m.G0 = v11 + int32(6208)
												return v96
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
											v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
											v93 = v91 | int32(4096)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
											v96 = int32(1)
											m.G0 = v11 + int32(6208)
											return v96
										}
									}
								} else {
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
									if v84 != 0 {
										F_wolfSSL_Free(m, v84)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
											v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
											v93 = v91 | int32(4096)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
											v96 = int32(1)
											m.G0 = v11 + int32(6208)
											return v96
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
										v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
										v93 = v91 | int32(4096)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
										v96 = int32(1)
										m.G0 = v11 + int32(6208)
										return v96
									}
								}
							}
						}
					}
				} else {
					v68 = v22
					v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
					if base.Ui32(v68) < base.Ui32(int32(2)) {
						v76 = int32(16)
					} else {
						v76 = int32(0)
					}
					v77 = v69&int32(239) | v76
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v77)
					if base.Ui32(int32(1)) < base.Ui32(v68) {
						v96 = v68
						m.G0 = v11 + int32(6208)
						return v96
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						if v81 != 0 {
							F_wolfSSL_Free(m, v81)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
								if v84 != 0 {
									F_wolfSSL_Free(m, v84)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
										v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
										v93 = v91 | int32(4096)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
										v96 = int32(1)
										m.G0 = v11 + int32(6208)
										return v96
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
									v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
									v93 = v91 | int32(4096)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
									v96 = int32(1)
									m.G0 = v11 + int32(6208)
									return v96
								}
							}
						} else {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							if v84 != 0 {
								F_wolfSSL_Free(m, v84)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
									v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
									v93 = v91 | int32(4096)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
									v96 = int32(1)
									m.G0 = v11 + int32(6208)
									return v96
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l4
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l2
								v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
								v93 = v91 | int32(4096)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v93)
								v96 = int32(1)
								m.G0 = v11 + int32(6208)
								return v96
							}
						}
					}
				}
			}
		}
	}
}
