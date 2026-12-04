package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FreeAsyncCtx(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v5 == int32(0) {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		if v8 != 0 {
			m.T0[v8].(func(*base.Module, int32, int32))(m, l0, v5+int32(4))
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(0)
				if l1 == int32(0) {
					return
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					if v18 != 0 {
						F_wolfSSL_Free(m, v18)
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(0)
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(0)
						return
					}
				}
			}
		} else {
			if l1 == int32(0) {
				return
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				if v18 != 0 {
					F_wolfSSL_Free(m, v18)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(0)
						return
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(0)
					return
				}
			}
		}
	}
}
func F_FreeSuites(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v3 != 0 {
		F_wolfSSL_sk_ASN1_OBJECT_free(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v8 != 0 {
				F_wolfSSL_sk_ASN1_OBJECT_free(m, v8)
				mBase = m.M
				v10 = m.ExcPending
				if v10 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
					v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v13 != 0 {
						F_wolfSSL_Free(m, v13)
						mBase = m.M
						v15 = m.ExcPending
						if v15 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
							v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v18 != 0 {
								F_wolfSSL_Free(m, v18)
								mBase = m.M
								v20 = m.ExcPending
								if v20 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
									return
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v18 != 0 {
							F_wolfSSL_Free(m, v18)
							mBase = m.M
							v20 = m.ExcPending
							if v20 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					}
				}
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v13 != 0 {
					F_wolfSSL_Free(m, v13)
					mBase = m.M
					v15 = m.ExcPending
					if v15 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v18 != 0 {
							F_wolfSSL_Free(m, v18)
							mBase = m.M
							v20 = m.ExcPending
							if v20 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v18 != 0 {
						F_wolfSSL_Free(m, v18)
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				}
			}
		}
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v8 != 0 {
			F_wolfSSL_sk_ASN1_OBJECT_free(m, v8)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v13 != 0 {
					F_wolfSSL_Free(m, v13)
					mBase = m.M
					v15 = m.ExcPending
					if v15 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v18 != 0 {
							F_wolfSSL_Free(m, v18)
							mBase = m.M
							v20 = m.ExcPending
							if v20 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v18 != 0 {
						F_wolfSSL_Free(m, v18)
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				}
			}
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v13 != 0 {
				F_wolfSSL_Free(m, v13)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v18 != 0 {
						F_wolfSSL_Free(m, v18)
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v18 != 0 {
					F_wolfSSL_Free(m, v18)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return
				}
			}
		}
	}
}
func F___fdopen(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v88 int32
	_ = v88
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v315 int32
	_ = v315
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = int32(8708906)
	v12 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	goto L7
L1:
	;
	m.G0 = v9 + int32(32)
	return v315
L2:
	;
	if v160 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L3:
	;
	v160 = int32(0)
	goto L2
L4:
	;
	v138 = v130
	v139 = v131
	goto L30
L5:
	;
	goto L21
L7:
	;
	goto L8
L8:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8708906, 0, 1))))
	if v25 == v12&int32(255) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v130 = v11
	v131 = int32(4)
	goto L4
L10:
	;
	goto L11
L11:
	;
	v34 = int32(8708907)
	goto L12
L12:
	;
	goto L13
L13:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8708907, 0, 1))))
	if v41 == v12&int32(255) {
		v130 = v34
		v131 = int32(3)
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v50 = int32(8708908)
	goto L5
L21:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8708908, 0, 1))))
	if v88 == v12&int32(255) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	goto L29
L23:
	;
	goto L22
L29:
	;
	v130 = v50
	v131 = int32(2)
	goto L4
L30:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	if v12&int32(255) == v141 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L3
L32:
	;
	v160 = v138
	goto L2
L33:
	;
	goto L34
L34:
	;
	v143 = int32(1)
	v146 = v139 - v143
	if v146 != 0 {
		v138 = v138 + v143
		v139 = v146
		goto L30
	} else {
		goto L35
	}
L35:
	;
	goto L31
L36:
	;
	v163 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = int32(28)
	v315 = int32(0)
	goto L1
L37:
	;
	goto L38
L38:
	;
	v169 = F___wrap_malloc(m, int32(1168))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	return int32(0)
L40:
	;
	if v169 == int32(0) {
		v315 = int32(0)
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v175 = int32(0)
	base.MemoryFill(m, v169, v175, int32(136))
	v178 = int32(43)
	v179 = F___strchrnul(m, l1, v178)
	mBase = m.M
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	if v181 == v178 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v185 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v185 = v179
	goto L45
L44:
	;
	v185 = v175
	goto L45
L45:
	;
	goto L42
L46:
	;
	if v12 == int32(114) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v194 = int32(0)
	goto L48
L48:
	;
	v195 = int32(101)
	v196 = F___strchrnul(m, l1, v195)
	mBase = m.M
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	if v198 == v195 {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v192 = int32(8)
	goto L51
L50:
	;
	v192 = int32(4)
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v192
	v194 = v192
	goto L48
L52:
	;
	if v202 != 0 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	v202 = v196
	goto L55
L54:
	;
	v202 = int32(0)
	goto L55
L55:
	;
	goto L52
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(1)
	v208 = F_fcntl(m, l0, int32(2), v9+int32(16))
	mBase = m.M
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v210 = v209
	goto L58
L57:
	;
	v210 = v12
	goto L58
L58:
	;
	if v210&int32(255) == int32(97) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v216 = int32(0)
	v217 = F_fcntl(m, l0, int32(3), v216)
	mBase = m.M
	if v217&int32(1) == v216 {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v231 = v194
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 76, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 44, 4))) = int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 56, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 40, 4))) = v169 + int32(144)
	if v231&int32(8) != 0 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v217 | int32(1)
	v226 = F_fcntl(m, l0, int32(4), v9)
	mBase = m.M
	goto L64
L63:
	;
	goto L64
L64:
	;
	v228 = v194 | int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v228
	v231 = v228
	goto L61
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 36, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 32, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 28, 4))) = int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 12, 4))) = int32(3)
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18772160, 0, 1))))
	if v280 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L66:
	;
	v243 = m.G0
	v245 = v243 - int32(32)
	m.G0 = v245
	v249 = F___wasi_fd_fdstat_get(m, l0, v245+int32(8))
	mBase = m.M
	if v249 != 0 {
		v258 = v249
		goto L69
	} else {
		goto L70
	}
L67:
	;
	if v263 == int32(0) {
		goto L65
	} else {
		goto L73
	}
L68:
	;
	m.G0 = v245 + int32(32)
	goto L67
L69:
	;
	v259 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = v258
	v263 = int32(0)
	goto L68
L70:
	;
	v250 = int32(59)
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 1))))
	if v251 != int32(2) {
		v258 = v250
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 16, 1))))
	if v254&int32(36) != 0 {
		v258 = v250
		goto L69
	} else {
		goto L72
	}
L72:
	;
	v263 = int32(1)
	goto L68
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 76, 4))) = int32(10)
	goto L65
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 72, 4))) = int32(-1)
	goto L76
L75:
	;
	goto L76
L76:
	;
	F___lock(m, int32(18772196))
	mBase = m.M
	v287 = int32(18772200)
	goto L77
L77:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772200, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 52, 4))) = v288
	if v288 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 48, 4))) = v169
	goto L80
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772200, 0, 4))) = v169
	v292 = int32(18772196)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772196, 0, 4)))
	if int32(0) <= v294 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v315 = v169
	goto L1
L82:
	;
	goto L81
L83:
	;
	goto L84
L84:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772196, 0, 4)))
	v303 = base.AtomicRmwCmpxchg32(m, v292, int32(0), v299, v299+int32(2147483647))
	if v299 != v303 {
		goto L84
	} else {
		goto L86
	}
L85:
	;
	if v299 == int32(-2147483647) {
		goto L82
	} else {
		goto L87
	}
L86:
	;
	goto L85
L87:
	;
	F___wasilibc_futex_wake_wasix(m, v292, int32(1))
	mBase = m.M
	goto L82
}
func F___floatsitf(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v32 int64
	_ = v32
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v45 int64
	_ = v45
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l1 == int32(0) {
		v62 = int64(0)
		v63 = int64(0)
	} else {
		v14 = l1 >> (uint(int32(31)) % 32)
		v16 = l1 ^ v14 - v14
		v17 = base.I64_extend_i32_u(v16)
		v18 = int64(0)
		v19 = base.I32_clz(v16)
		v21 = v19 + int32(81)
		if v21&int32(64) != 0 {
			v40 = int64(0)
			v41 = v17 << (uint(base.I64_extend_i32_u(v19+int32(17))) % 64)
		} else {
			if v21 == int32(0) {
				v40 = v17
				v41 = v18
			} else {
				v32 = base.I64_extend_i32_u(v21)
				v40 = v17 << (uint(v32) % 64)
				v41 = v18<<(uint(v32)%64) | int64(base.Ui64(v17)>>(uint(base.I64_extend_i32_u(int32(64)-v21))%64))
			}
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v40
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v41
		v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
		if l1 < int32(0) {
			v58 = int64(-9223372036854775807 - 1)
		} else {
			v58 = int64(0)
		}
		v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
		v62 = v45 ^ int64(281474976710656) + base.I64_extend_i32_u(int32(16414)-v19)<<(uint(int64(48))%64) | v58
		v63 = v60
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v63
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v62
	m.G0 = v8 + int32(16)
	return
}
func F__ft2_search_no_lock_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v105 int32
	_ = v105
	var v107 int64
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int64
	_ = v199
	var v200 int32
	_ = v200
	var v201 int64
	_ = v201
	var v203 int32
	_ = v203
	var v205 int64
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v264 int64
	_ = v264
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int64
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v345 int64
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v361 int64
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v399 int32
	_ = v399
	var v421 int64
	_ = v421
	var v423 int32
	_ = v423
	var v424 int64
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v432 int64
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	v4 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	v27 = v25 + int32(57)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 576, 4)))
	v32 = v30 + int32(4)
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if v33&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v38 = v36 + v27
	goto L3
L2:
	;
	v38 = v27
	goto L3
L3:
	;
	v39 = l1 + v38
	if l2 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	m.G0 = v23 + int32(16)
	return v480
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = int64(-1)
	v468 = int32(0)
	if v450&int32(2) == v468 {
		v480 = v468
		goto L4
	} else {
		goto L76
	}
L6:
	;
	if v399&int32(1) == int32(0) {
		v450 = v399
		goto L5
	} else {
		goto L73
	}
L7:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	if v392 == int32(0) {
		v450 = v391
		goto L5
	} else {
		goto L72
	}
L8:
	;
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	if v299 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L9:
	;
	goto L44
L10:
	;
	if v108 != 0 {
		goto L41
	} else {
		goto L42
	}
L11:
	;
	v157 = l1 + int32(24)
	v159 = l1 + int32(36)
	v161 = v28 + int32(4)
	v163 = v28 + int32(168)
	v165 = v28 + int32(316)
	v167 = v28 + int32(224)
	if v155&int32(1) == int32(0) {
		v227 = v161
		v230 = v157
		v233 = v159
		v234 = v165
		v236 = v163
		v243 = v167
		goto L9
	} else {
		goto L34
	}
L12:
	;
	v42 = int32(8)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v43 == int32(0) {
		v89 = v42
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 128, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v113<<(uint(int32(3))%32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 420, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v124 = v120 + v121*int32(68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v124
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v130 = F__mi_search(m, v28, v124, l1+int32(57), v128, int32(9), v117)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L27
	} else {
		goto L32
	}
L15:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v108 = F__mi_search(m, v28, v105, v39, int32(2416), v89, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L27
	} else {
		goto L29
	}
L16:
	;
	v48 = v43
	v51 = int64(0)
	goto L17
L17:
	;
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 8)))
	if base.Ui64(v66) < base.Ui64(v51) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	if base.Ui64(v68) <= base.Ui64(v70) {
		v89 = v42
		goto L15
	} else {
		goto L23
	}
L19:
	;
	v68 = v51
	goto L21
L20:
	;
	v68 = v66
	goto L21
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v69 != 0 {
		v48 = v69
		v51 = v68
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	if v25 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v78 = int32(0)
	goto L26
L25:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v78 = v75 + int32(1)
	goto L26
L26:
	;
	F__mi_dpointer(m, v28, v78+(v39+int32(4)), v68)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	return int32(0)
L28:
	;
	v89 = int32(12)
	goto L15
L29:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	if v110 != 0 {
		goto L10
	} else {
		goto L30
	}
L30:
	;
	if v108 != 0 {
		goto L7
	} else {
		goto L31
	}
L31:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v155 = v111
	goto L11
L32:
	;
	if v130 != 0 {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	v155 = base.B2i32(v132 == int32(0))
	goto L11
L34:
	;
	goto L35
L35:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v194 = v193 - v32
	v196 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v194)), 0, 1))))
	v198 = base.B2i32(v196 < int32(0))
	if v196 < int32(0) {
		v281 = v167
		v285 = v193
		v287 = v192
		v290 = v165
		v292 = v163
		v295 = v194
		v296 = v198
		goto L8
	} else {
		goto L37
	}
L36:
	;
	goto L7
L37:
	;
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 40, 8)))
	if base.Ui64(v199) < base.Ui64(v201) {
		v281 = v167
		v285 = v193
		v287 = v192
		v290 = v165
		v292 = v163
		v295 = v194
		v296 = v198
		goto L8
	} else {
		goto L38
	}
L38:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 8)))
	v206 = F__mi_search_next(m, v28, v203, v192, v193, int32(8), v205)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L27
	} else {
		goto L39
	}
L39:
	;
	if v206 == int32(0) {
		goto L35
	} else {
		goto L40
	}
L40:
	;
	goto L36
L41:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v399 = v210
	goto L6
L42:
	;
	goto L43
L43:
	;
	v227 = v28 + int32(4)
	v230 = l1 + int32(24)
	v233 = l1 + int32(36)
	v234 = v28 + int32(316)
	v236 = v28 + int32(168)
	v243 = v28 + int32(224)
	goto L9
L44:
	;
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 8)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 40, 8)))
	if base.Ui64(v266) <= base.Ui64(v264) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v281 = v243
	v285 = v277
	v287 = v278
	v290 = v234
	v292 = v236
	v295 = v4
	v296 = v4
	goto L8
L46:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 168, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 316, 4)))
	v272 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 8)))
	v273 = F__mi_search_next(m, v28, v268, v269, v270, int32(8), v272)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L27
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	goto L45
L49:
	;
	if v273 == int32(0) {
		goto L44
	} else {
		goto L50
	}
L50:
	;
	goto L7
L51:
	;
	v303 = l1 + int32(58)
	v304 = int32(1)
	v305 = v287 + v304
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v308 = v306 - v304
	v311 = v285 - v30 - int32(5)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if v313&v304 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v332 = v285
	v334 = v287
	goto L53
L53:
	;
	if v332 != 0 {
		goto L61
	} else {
		goto L62
	}
L54:
	;
	if v328 != 0 {
		goto L7
	} else {
		goto L60
	}
L55:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 108, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	v320 = m.T0[v319].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v312, v305, v311, v303, v308)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L27
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 108, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 4, 4)))
	v326 = m.T0[v325].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v312, v305, v311, v303, v308, v23+int32(15))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L27
	} else {
		goto L59
	}
L58:
	;
	v328 = v320
	goto L54
L59:
	;
	v328 = v326
	goto L54
L60:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	v332 = v330
	v334 = v329
	goto L53
L61:
	;
	base.MemoryCopy(m, v39, v334, v332)
	goto L63
L62:
	;
	goto L63
L63:
	;
	if v38 == int32(57) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))) = v339 - v32
	goto L66
L65:
	;
	goto L66
L66:
	;
	if v296 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v361
	v363 = int32(0)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v364&int32(3) != int32(2) {
		v480 = v363
		goto L4
	} else {
		goto L71
	}
L68:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))) = uint8(v295)
	v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 224, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v345
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v349 = v347 + int32(352)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v349
	v351 = F__mi_search_first(m, v28, v349, v345)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L27
	} else {
		goto L69
	}
L69:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 316, 4)))
	if v353 == int32(0) {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 168, 4)))
	base.MemoryCopy(m, v39+v295, v357, v353)
	goto L67
L71:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 24, 8))) = v361
	v480 = v363
	goto L4
L72:
	;
	v399 = v391
	goto L6
L73:
	;
	v421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	F__mi_dpointer(m, v28, v39+int32(4), v421)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L27
	} else {
		goto L74
	}
L74:
	;
	v424 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v424
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v432 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+v428<<(uint(int32(3))%32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v432
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 420, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v437 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))) = uint8(v437)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v435 + v436*int32(68)
	v444 = F__ft2_search_no_lock_1(m, l0, l1, v437)
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L27
	} else {
		goto L75
	}
L75:
	;
	v480 = v444
	goto L4
L76:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	if v474 != 0 {
		v480 = v468
		goto L4
	} else {
		goto L77
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = int32(3)
	v480 = int32(1)
	goto L4
}
func F_fflush(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int64
	_ = v231
	var v232 int32
	_ = v232
	var v235 int64
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	v2 = int32(0)
	if l0 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129024, 0, 4)))
	if v8 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v146 < int32(0) {
		goto L60
	} else {
		goto L61
	}
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129024, 0, 4)))
	v11 = F_fflush(m, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v15 = v2
	goto L6
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128712, 0, 4)))
	if v17 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	return int32(0)
L8:
	;
	v15 = v11
	goto L6
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128712, 0, 4)))
	v20 = F_fflush(m, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v23 = v15
	goto L11
L11:
	;
	F___lock(m, int32(18772196))
	mBase = m.M
	goto L13
L12:
	;
	v23 = v20 | v15
	goto L11
L13:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772200, 0, 4)))
	if v27 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v28 = v27
	v29 = v23
	goto L17
L15:
	;
	v123 = v23
	goto L16
L16:
	;
	v126 = int32(18772196)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772196, 0, 4)))
	if int32(0) <= v128 {
		goto L54
	} else {
		goto L55
	}
L17:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
	if v32 < int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v123 = v104
	goto L16
L19:
	;
	v95 = int32(0)
	goto L21
L20:
	;
	v40 = m.G1
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(4))), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
	if v44 == v45&int32(-1073741825) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4)))
	if v98 != v99 {
		goto L38
	} else {
		goto L39
	}
L22:
	;
	v95 = v94
	goto L21
L23:
	;
	v94 = int32(0)
	goto L22
L24:
	;
	goto L25
L25:
	;
	v52 = v28 + int32(72)
	v53 = int32(0)
	v55 = base.AtomicRmwCmpxchg32(m, v52, v53, v53, v44)
	if v55 == v53 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v94 = int32(1)
	goto L22
L27:
	;
	v58 = int32(0)
	v60 = v44 | int32(1073741824)
	v62 = base.AtomicRmwCmpxchg32(m, v52, v58, v58, v60)
	if v62 == v58 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v65 = v62
	goto L29
L29:
	;
	if v65&int32(1073741824) != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L26
L31:
	;
	v81 = int32(0)
	v83 = base.AtomicRmwCmpxchg32(m, v52, v81, v81, v60)
	if v83 != 0 {
		v65 = v83
		goto L29
	} else {
		goto L37
	}
L32:
	;
	F___wait(m, v52, int32(0), v77)
	mBase = m.M
	goto L31
L33:
	;
	v77 = v65
	goto L32
L34:
	;
	goto L35
L35:
	;
	v73 = v65 | int32(1073741824)
	v75 = base.AtomicRmwCmpxchg32(m, v52, int32(0), v65, v73)
	if v75 != v65 {
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v77 = v73
	goto L32
L37:
	;
	goto L30
L38:
	;
	v101 = F_fflush(m, v28)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L7
	} else {
		goto L41
	}
L39:
	;
	v104 = v29
	goto L40
L40:
	;
	if base.B2i32(v95 == int32(0)) == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v104 = v101 | v29
	goto L40
L42:
	;
	v109 = v28 + int32(72)
	goto L46
L43:
	;
	goto L44
L44:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 52, 4)))
	if v121 != 0 {
		v28 = v121
		v29 = v104
		goto L17
	} else {
		goto L52
	}
L45:
	;
	goto L44
L46:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v113 = int32(0)
	v115 = base.AtomicRmwCmpxchg32(m, v109, v113, v112, v113)
	if v112 != v115 {
		goto L46
	} else {
		goto L48
	}
L47:
	;
	if v112&int32(1073741824) != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L47
L49:
	;
	F___wasilibc_futex_wake_wasix(m, v109, int32(1))
	mBase = m.M
	goto L51
L50:
	;
	goto L51
L51:
	;
	goto L45
L52:
	;
	goto L18
L53:
	;
	return v123
L54:
	;
	goto L53
L55:
	;
	goto L56
L56:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772196, 0, 4)))
	v137 = base.AtomicRmwCmpxchg32(m, v126, int32(0), v133, v133+int32(2147483647))
	if v133 != v137 {
		goto L56
	} else {
		goto L58
	}
L57:
	;
	if v133 == int32(-2147483647) {
		goto L54
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	F___wasilibc_futex_wake_wasix(m, v126, int32(1))
	mBase = m.M
	goto L54
L60:
	;
	v209 = int32(0)
	goto L62
L61:
	;
	v154 = m.G1
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(4))), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 20, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v158 == v159&int32(-1073741825) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v211 = base.B2i32(v209 == int32(0))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v212 == v213 {
		goto L81
	} else {
		goto L82
	}
L63:
	;
	v209 = v208
	goto L62
L64:
	;
	v208 = int32(0)
	goto L63
L65:
	;
	goto L66
L66:
	;
	v166 = l0 + int32(72)
	v167 = int32(0)
	v169 = base.AtomicRmwCmpxchg32(m, v166, v167, v167, v158)
	if v169 == v167 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v208 = int32(1)
	goto L63
L68:
	;
	v172 = int32(0)
	v174 = v158 | int32(1073741824)
	v176 = base.AtomicRmwCmpxchg32(m, v166, v172, v172, v174)
	if v176 == v172 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v179 = v176
	goto L70
L70:
	;
	if v179&int32(1073741824) != 0 {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	goto L67
L72:
	;
	v195 = int32(0)
	v197 = base.AtomicRmwCmpxchg32(m, v166, v195, v195, v174)
	if v197 != 0 {
		v179 = v197
		goto L70
	} else {
		goto L78
	}
L73:
	;
	F___wait(m, v166, int32(0), v191)
	mBase = m.M
	goto L72
L74:
	;
	v191 = v179
	goto L73
L75:
	;
	goto L76
L76:
	;
	v187 = v179 | int32(1073741824)
	v189 = base.AtomicRmwCmpxchg32(m, v166, int32(0), v179, v187)
	if v189 != v179 {
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v191 = v187
	goto L73
L78:
	;
	goto L71
L79:
	;
	return v255
L80:
	;
	v243 = l0 + int32(72)
	goto L91
L81:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v224 != v225 {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	v215 = int32(0)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32, int32, int32) int32)(m, l0, v215, v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L7
	} else {
		goto L83
	}
L83:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v220 != 0 {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v221 = int32(-1)
	if v211 == int32(0) {
		v239 = v221
		goto L80
	} else {
		goto L85
	}
L85:
	;
	v255 = v221
	goto L79
L86:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v231 = m.T0[v230].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(v224-v225), int32(1))
	mBase = m.M
	goto L88
L87:
	;
	goto L88
L88:
	;
	v232 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v232
	v235 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v235
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v235
	if v209 == int32(0) {
		v255 = v232
		goto L79
	} else {
		goto L89
	}
L89:
	;
	v239 = v232
	goto L80
L90:
	;
	v255 = v239
	goto L79
L91:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v247 = int32(0)
	v249 = base.AtomicRmwCmpxchg32(m, v243, v247, v246, v247)
	if v246 != v249 {
		goto L91
	} else {
		goto L93
	}
L92:
	;
	if v246&int32(1073741824) != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L92
L94:
	;
	F___wasilibc_futex_wake_wasix(m, v243, int32(1))
	mBase = m.M
	goto L96
L95:
	;
	goto L96
L96:
	;
	goto L90
}
func F_filter_flush_file_evenly(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int64
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	v5 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v7 == v5 {
		return int32(2)
	} else {
		if l0 != int32(2) {
			v20 = v5
		} else {
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			if v14 < l2 {
				v20 = v5
			} else {
				v16 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v7 - v16
				v20 = v16
			}
		}
		return v20
	}
}
func F_find_block(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v86 int64
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v210, v210__h uint64
	_, _ = v210, v210__h
	var v214, v214__h uint64
	_, _ = v214, v214__h
	var v217 int64
	_ = v217
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int64
	_ = v231
	var v232 int64
	_ = v232
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v269 int32
	_ = v269
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	var v550 int32
	_ = v550
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v718 int32
	_ = v718
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v832 int32
	_ = v832
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v862 int32
	_ = v862
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v901 int32
	_ = v901
	var v911 int32
	_ = v911
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int64
	_ = v921
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int64
	_ = v953
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v967 int32
	_ = v967
	var v968 int64
	_ = v968
	var v972 int32
	_ = v972
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v999 int32
	_ = v999
	var v1003 int32
	_ = v1003
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1021 int64
	_ = v1021
	var v1024, v1024__h uint64
	_, _ = v1024, v1024__h
	var v1028, v1028__h uint64
	_, _ = v1028, v1028__h
	var v1031 int64
	_ = v1031
	var v1036 int32
	_ = v1036
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1045 int64
	_ = v1045
	var v1046 int64
	_ = v1046
	var v1050 int32
	_ = v1050
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1105 int32
	_ = v1105
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1126 int32
	_ = v1126
	var v1128 int32
	_ = v1128
	var v1134 int32
	_ = v1134
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1146 int32
	_ = v1146
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1159 int32
	_ = v1159
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1186 int32
	_ = v1186
	var v1191 int32
	_ = v1191
	var v1194 int32
	_ = v1194
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1235 int32
	_ = v1235
	var v1249 int32
	_ = v1249
	var v1252 int32
	_ = v1252
	var v1254 int64
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1257, v1257__h uint64
	_, _ = v1257, v1257__h
	var v1260 int32
	_ = v1260
	var v1261, v1261__h uint64
	_, _ = v1261, v1261__h
	var v1266 int32
	_ = v1266
	var v1274 int32
	_ = v1274
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1281 int32
	_ = v1281
	var v1288 int32
	_ = v1288
	v9 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(48)
	m.G0 = v21
	v24 = l0 + int32(108)
	v26 = l0 + int32(140)
	goto L1
L1:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(76))), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 4)))
	v66 = v57 + (v58+base.I32_wrap_i64(l2))&(v60-int32(1))<<(uint(int32(2))%32)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v67 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v1249 = m.G1
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249+int32(368))), 0, 4)))
	goto L307
L4:
	;
	v170 = int32(0)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4)))
	if v171 == v170 {
		v181 = v170
		goto L24
	} else {
		goto L25
	}
L5:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 64, 4))) = v146 + int32(1)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 4))) = v150
	v157 = v73
	v166 = v146
	goto L4
L6:
	;
	v73 = v67
	goto L9
L7:
	;
	goto L8
L8:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v109 != 0 {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 8)))
	if l2 == v86 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 20, 4)))
	if v88 == v58 {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v90 != 0 {
		v73 = v90
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	goto L10
L16:
	;
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 44, 8))) = v123
	base.Simd_p_fx93(m, l1, v122)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 56, 8))) = l2
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v134 != 0 {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v110
	v122 = v109
	goto L16
L18:
	;
	goto L19
L19:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v113 <= v112 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v112 + int32(1)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v122 = v118 + v112*int32(72)
	goto L16
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4))) = v122
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v138 = v136
	goto L23
L22:
	;
	v138 = int32(0)
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v122
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 64, 4))) = v142 + int32(1)
	v157 = v122
	v166 = v142
	goto L4
L24:
	;
	if l4 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	if v174 != v157 {
		v181 = v170
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 1))))
	v181 = int32(base.Ui32(v176&int32(2)) >> (uint(int32(1)) % 32))
	goto L24
L27:
	;
	m.G0 = v21 + int32(48)
	return v1235
L28:
	;
	if v181 != 0 {
		goto L131
	} else {
		goto L132
	}
L29:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))))
	if v184 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	if v181 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 64, 4))) = v166
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v196
	if v196 != 0 {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	goto L33
L33:
	;
	v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 64, 4))) = v166
	if v269&int32(16) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L34:
	;
	v1235 = int32(0)
	goto L27
L35:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = v198
	goto L37
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4))) = int32(0)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v202 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 84, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 100, 4)))
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 44, 8))) = v207
	base.Simd_p_fx93(m, v206, v157)
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 56, 8))) = v217
	v222 = v205
	goto L41
L39:
	;
	goto L40
L40:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v157
	goto L34
L41:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 84, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 100, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 20, 4)))
	if v228 != v229 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 20, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 56, 4)))
	v249 = v239 + (v240-int32(1))&(v243+v244)<<(uint(int32(2))%32)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	if v250 != 0 {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	if v222 != v202 {
		v222 = v226
		goto L41
	} else {
		goto L46
	}
L44:
	;
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 40, 8)))
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 56, 8)))
	if v231 != v232 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v236 = F_pthread_cond_signal(m, v222+int32(4))
	mBase = m.M
	F_wqueue_unlink_from_queue(m, l0+int32(140), v222)
	mBase = m.M
	goto L43
L46:
	;
	goto L42
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4))) = v157
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v254 = v252
	goto L49
L48:
	;
	v254 = int32(0)
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v157
	goto L34
L50:
	;
	v279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	if v280 != 0 {
		goto L56
	} else {
		goto L57
	}
L51:
	;
	goto L52
L52:
	;
	v392 = v171 + int32(44)
	v393 = m.G1
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+int32(368))), 0, 4)))
	goto L85
L53:
	;
	v1235 = int32(0)
	goto L27
L54:
	;
	goto L53
L55:
	;
	F_wqueue_release_queue(m, v171+int32(44))
	mBase = m.M
	goto L54
L56:
	;
	v282 = v279 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))) = uint16(v282)
	v284 = F__my_thread_var(m)
	mBase = m.M
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 64, 4)))
	if v286 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 12, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
	if v318 != 0 {
		goto L66
	} else {
		goto L67
	}
L59:
	;
	v288 = v284 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 20, 4))) = v288
	v292 = F_pthread_cond_wait(m, v288, l0+int32(108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 20, 4))) = int32(0)
	goto L61
L60:
	;
	goto L61
L61:
	;
	goto L62
L62:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	F_unlink_hash_2(m, l0, v313)
	mBase = m.M
	goto L58
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 12, 4))) = v317
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
	v321 = v320
	goto L68
L67:
	;
	v321 = int32(0)
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = v321
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 88, 8))) = int64(72057594037927935)
	v325 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))) = uint16(v325)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4))) = v325
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 76, 4)))
	if v329 == int32(1) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v332 - int32(1)
	goto L71
L70:
	;
	goto L71
L71:
	;
	v336 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 76, 4))) = v336
	F_unreg_request_2(m, l0, v171, v336)
	mBase = m.M
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4)))
	if v340 == v336 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 44, 4)))
	if v375 == int32(0) {
		goto L54
	} else {
		goto L84
	}
L73:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v171 == v343 {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	goto L75
L75:
	;
	v370 = v279 & int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))) = uint16(v370)
	goto L72
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v362
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v171
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v365 + int32(1)
	goto L72
L77:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L76
L78:
	;
	goto L79
L79:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 4, 4))) = v347
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4))) = v349
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v171 == v351 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v353
	goto L82
L81:
	;
	goto L82
L82:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v355 != v171 {
		goto L76
	} else {
		goto L83
	}
L83:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v357
	goto L76
L84:
	;
	goto L55
L85:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	if v398 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L90
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 84, 4))) = v396
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4))) = v396
	goto L86
L88:
	;
	goto L89
L89:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 84, 4))) = v403
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 84, 4))) = v396
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4))) = v396
	goto L86
L90:
	;
	v428 = F___pthread_cond_timedwait(m, v396+int32(4), v24, int32(0))
	mBase = m.M
	goto L92
L91:
	;
	v430 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))))
	if v430 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 84, 4)))
	if v429 != 0 {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	v1235 = int32(0)
	goto L27
L95:
	;
	goto L96
L96:
	;
	v438 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	if v439 != 0 {
		goto L100
	} else {
		goto L101
	}
L97:
	;
	v1235 = int32(0)
	goto L27
L98:
	;
	goto L97
L99:
	;
	F_wqueue_release_queue(m, v171+int32(44))
	mBase = m.M
	goto L98
L100:
	;
	v441 = v438 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))) = uint16(v441)
	v443 = F__my_thread_var(m)
	mBase = m.M
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 64, 4)))
	if v445 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	goto L102
L102:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 12, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
	if v477 != 0 {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	v447 = v443 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 20, 4))) = v447
	v451 = F_pthread_cond_wait(m, v447, l0+int32(108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 20, 4))) = int32(0)
	goto L105
L104:
	;
	goto L105
L105:
	;
	goto L106
L106:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	F_unlink_hash_2(m, l0, v472)
	mBase = m.M
	goto L102
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 12, 4))) = v476
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
	v480 = v479
	goto L112
L111:
	;
	v480 = int32(0)
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4))) = v480
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 88, 8))) = int64(72057594037927935)
	v484 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))) = uint16(v484)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4))) = v484
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 76, 4)))
	if v488 == int32(1) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v491 - int32(1)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v495 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 76, 4))) = v495
	F_unreg_request_2(m, l0, v171, v495)
	mBase = m.M
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4)))
	if v499 == v495 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 44, 4)))
	if v534 == int32(0) {
		goto L98
	} else {
		goto L128
	}
L117:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v171 == v502 {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	goto L119
L119:
	;
	v529 = v438 & int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))) = uint16(v529)
	goto L116
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v521
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v171
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v524 + int32(1)
	goto L116
L121:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L120
L122:
	;
	goto L123
L123:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 4, 4))) = v506
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4))) = v508
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v171 == v510 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v512
	goto L126
L125:
	;
	goto L126
L126:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v514 != v171 {
		goto L120
	} else {
		goto L127
	}
L127:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v516
	goto L120
L128:
	;
	goto L99
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v1213
	v1235 = v1216
	goto L27
L130:
	;
	if l6 != 0 {
		goto L290
	} else {
		goto L291
	}
L131:
	;
	v550 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))))
	if v550&int32(12) == int32(0) {
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	if v171 != 0 {
		goto L130
	} else {
		goto L172
	}
L134:
	;
	if int32(base.Ui32(v550&int32(8))>>(uint(int32(3))%32))|base.B2i32(base.B2i32(l4 == v9)&base.B2i32(l5 != v9) == v9) == int32(0) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v562 = int32(0)
	if l6 == v562 {
		v1213 = v562
		v1216 = v171
		goto L129
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 64, 4)))
	v595 = v593 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 64, 4))) = v595
	if v595 != 0 {
		goto L150
	} else {
		goto L151
	}
L138:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4)))
	if v565 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v588 = v565
	goto L141
L140:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v171 == v566 {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4))) = v588 + int32(1)
	v1213 = v562
	v1216 = v171
	goto L129
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4)))
	v588 = v585
	goto L141
L143:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L142
L144:
	;
	goto L145
L145:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 4, 4))) = v570
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4))) = v572
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v171 == v574 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v576
	goto L148
L147:
	;
	goto L148
L148:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v578 != v171 {
		goto L142
	} else {
		goto L149
	}
L149:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v580
	goto L142
L150:
	;
	v627 = v171 + int32(44)
	v628 = m.G1
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(368))), 0, 4)))
	goto L163
L151:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 20, 4)))
	if v597 == int32(0) {
		goto L150
	} else {
		goto L152
	}
L152:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4)))
	if v601 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	goto L150
L154:
	;
	v605 = F___private_cond_signal(m, v597, int32(1))
	mBase = m.M
	goto L153
L155:
	;
	goto L156
L156:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 12, 4)))
	if v606 != 0 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v608 = v597 + int32(8)
	goto L160
L158:
	;
	goto L159
L159:
	;
	goto L153
L160:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4)))
	v615 = base.AtomicRmwCmpxchg32(m, v608, int32(0), v611, v611+int32(1))
	if v611 != v615 {
		goto L160
	} else {
		goto L162
	}
L161:
	;
	F___wasilibc_futex_wake_wasix(m, v608, int32(1))
	mBase = m.M
	goto L159
L162:
	;
	goto L161
L163:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 4)))
	if v633 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	goto L168
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 84, 4))) = v631
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 4))) = v631
	goto L164
L166:
	;
	goto L167
L167:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 84, 4))) = v638
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 84, 4))) = v631
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 4))) = v631
	goto L164
L168:
	;
	v663 = F___pthread_cond_timedwait(m, v631+int32(4), v24, int32(0))
	mBase = m.M
	goto L170
L169:
	;
	goto L1
L170:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 84, 4)))
	if v664 != 0 {
		goto L168
	} else {
		goto L171
	}
L171:
	;
	goto L169
L172:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v665 != 0 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v666 != 0 {
		goto L177
	} else {
		goto L178
	}
L174:
	;
	goto L175
L175:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v737 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L176:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v688 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v687 - v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 84, 4))) = l3
	v692 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 76, 4))) = v692
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 52, 4))) = v688
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 72, 2))) = uint16(v692)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 88, 8))) = int64(72057594037927935)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 32, 8))) = int64(0)
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v710 = v702 + v703&(v704-v688)<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 12, 4))) = v710
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 8, 4))) = v712
	if v712 != 0 {
		goto L180
	} else {
		goto L181
	}
L177:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 4))) = int32(0)
	v685 = v666
	goto L176
L178:
	;
	goto L179
L179:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v675 = v671 + v672*int32(96)
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 24, 4))) = v676 + v677*v672
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v681 + int32(1)
	v685 = v675
	goto L176
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 12, 4))) = v685 + int32(8)
	goto L182
L181:
	;
	goto L182
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 4))) = v685
	v718 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 72, 2))))
	if v718&int32(32) != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 88, 8))) = int64(72057594037927935)
	v724 = v718 & int32(65375)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 72, 2))) = uint16(v724)
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v727 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v726 - v727
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v730 - v727
	goto L185
L184:
	;
	goto L185
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 16, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4))) = v685
	v1213 = int32(1)
	v1216 = v685
	goto L129
L186:
	;
	v842 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 72, 2))))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 16, 4)))
	if v157 != v843 {
		goto L213
	} else {
		goto L214
	}
L187:
	;
	v740 = m.G1
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740+int32(368))), 0, 4)))
	goto L190
L188:
	;
	goto L189
L189:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 4)))
	if l6 != 0 {
		goto L199
	} else {
		goto L200
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 100, 4))) = v157
	v746 = l0 + int32(144)
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4)))
	if v748 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	goto L195
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 88, 4))) = v743 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 84, 4))) = v743
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4))) = v743
	goto L191
L193:
	;
	goto L194
L194:
	;
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 84, 4)))
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 88, 4))) = v757
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 88, 4))) = v743 + int32(84)
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 84, 4))) = v763
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 84, 4))) = v743
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4))) = v743
	goto L191
L195:
	;
	v788 = F___pthread_cond_timedwait(m, v743+int32(4), v24, int32(0))
	mBase = m.M
	goto L197
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 100, 4))) = int32(0)
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4)))
	v832 = v792
	goto L186
L197:
	;
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 84, 4)))
	if v789 != 0 {
		goto L195
	} else {
		goto L198
	}
L198:
	;
	goto L196
L199:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 52, 4)))
	if v794 != 0 {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	goto L201
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4))) = v793
	v832 = v793
	goto L186
L202:
	;
	v817 = v794
	goto L204
L203:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 4)))
	if v793 == v795 {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 52, 4))) = v817 + int32(1)
	goto L201
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 4))) = int32(0)
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 52, 4)))
	v817 = v814
	goto L204
L206:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L205
L207:
	;
	goto L208
L208:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 4, 4))) = v799
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 0, 4))) = v801
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v793 == v803 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v805
	goto L211
L210:
	;
	goto L211
L211:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v807 != v793 {
		goto L205
	} else {
		goto L212
	}
L212:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v809
	goto L205
L213:
	;
	if v842&int32(4) != 0 {
		goto L216
	} else {
		goto L217
	}
L214:
	;
	goto L215
L215:
	;
	v1213 = (v842 ^ int32(-1)) & int32(2)
	v1216 = v832
	goto L129
L216:
	;
	v1213 = int32(2)
	v1216 = v832
	goto L129
L217:
	;
	goto L218
L218:
	;
	if v842&int32(16) != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v851 = v832 + int32(44)
	v852 = m.G1
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852+int32(368))), 0, 4)))
	goto L222
L220:
	;
	v901 = v842
	goto L221
L221:
	;
	v911 = v901 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 72, 2))) = uint16(v911)
	if v901&int32(32) != 0 {
		goto L231
	} else {
		goto L232
	}
L222:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 4)))
	if v857 == int32(0) {
		goto L224
	} else {
		goto L225
	}
L223:
	;
	goto L227
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 84, 4))) = v855
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 4))) = v855
	goto L223
L225:
	;
	goto L226
L226:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 84, 4))) = v862
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 84, 4))) = v855
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 4))) = v855
	goto L223
L227:
	;
	v889 = F___pthread_cond_timedwait(m, v855+int32(4), l0+int32(108), int32(0))
	mBase = m.M
	goto L229
L228:
	;
	v891 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 72, 2))))
	v901 = v891
	goto L221
L229:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 84, 4)))
	if v890 != 0 {
		goto L227
	} else {
		goto L230
	}
L230:
	;
	goto L228
L231:
	;
	v916 = F___pthread_mutex_unlock(m, v24)
	mBase = m.M
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 16, 4)))
	v919 = v917 + int32(12)
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 24, 4)))
	v921 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 56, 8)))
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v923 = m.G0
	v925 = v923 - int32(32)
	m.G0 = v925
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 16, 8))) = v921
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 8, 4))) = v920
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 24, 4))) = v929
	v931 = int32(1)
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 28, 4)))
	v935 = m.T0[v934].(func(*base.Module, int32) int32)(m, v925+int32(8))
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L235
	} else {
		goto L236
	}
L232:
	;
	v979 = int32(1)
	v980 = v911
	goto L233
L233:
	;
	v982 = v980 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 72, 2))) = uint16(v982)
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 16, 4)))
	if v984 == int32(0) {
		goto L246
	} else {
		goto L247
	}
L234:
	;
	m.G0 = v925 + int32(32)
	v967 = F___pthread_mutex_lock(m, v24)
	mBase = m.M
	v968 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v968 + int64(1)
	v972 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 72, 2))))
	v979 = base.B2i32(base.I32_extend8_s(v962) == int32(0))
	v980 = v972
	goto L233
L235:
	;
	return int32(0)
L236:
	;
	if v935 != 0 {
		v962 = v931
		goto L234
	} else {
		goto L237
	}
L237:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 20, 4)))
	v942 = m.T0[v941].(func(*base.Module, int32) int32)(m, v925+int32(8))
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		goto L235
	} else {
		goto L238
	}
L238:
	;
	if v942 != 0 {
		v962 = v931
		goto L234
	} else {
		goto L239
	}
L239:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 32, 4)))
	if v944 != 0 {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 8, 4)))
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 8, 4)))
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v953 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))))
	v955 = F_my_pwrite(m, v950, v951, v952, v921<<(uint(v953)%64), v949)
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L235
	} else {
		goto L244
	}
L241:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 1476, 4)))
	v949 = (v945 | int32(-33)) & v922
	goto L243
L242:
	;
	v949 = v922
	goto L243
L243:
	;
	goto L240
L244:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 24, 4)))
	m.T0[v959].(func(*base.Module, int32, int32))(m, v955, v925+int32(8))
	mBase = m.M
	v961 = m.ExcPending
	if v961 != 0 {
		goto L235
	} else {
		goto L245
	}
L245:
	;
	v962 = v955
	goto L234
L246:
	;
	v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v1126 = v1118 + v1119&(v1120-int32(1))<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 12, 4))) = v1126
	v1128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 8, 4))) = v1128
	if v1128 != 0 {
		goto L280
	} else {
		goto L281
	}
L247:
	;
	v987 = m.G1
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987+int32(368))), 0, 4)))
	goto L248
L248:
	;
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 16, 4)))
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 64, 4)))
	if v992 != 0 {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	v994 = v990 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 20, 4))) = v994
	v999 = F___pthread_cond_timedwait(m, v994, l0+int32(108), int32(0))
	mBase = m.M
	goto L252
L250:
	;
	goto L251
L251:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 16, 4)))
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 4, 4)))
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 0, 4))) = v1010
	if v1010 != 0 {
		goto L254
	} else {
		goto L255
	}
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 20, 4))) = int32(0)
	goto L251
L253:
	;
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 44, 4)))
	if v1082 != 0 {
		goto L269
	} else {
		goto L270
	}
L254:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 4, 4))) = v1012
	goto L256
L255:
	;
	goto L256
L256:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 8, 4))) = int32(0)
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v1016 != 0 {
		goto L257
	} else {
		goto L258
	}
L257:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 84, 4)))
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 100, 4)))
	v1021 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 44, 8))) = v1021
	base.Simd_p_fx93(m, v1020, v1003)
	v1031 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 56, 8))) = v1031
	v1036 = v1019
	goto L260
L258:
	;
	goto L259
L259:
	;
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 0, 4))) = v1072
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v1003
	goto L253
L260:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 84, 4)))
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 100, 4)))
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 8, 4)))
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 20, 4)))
	if v1042 != v1043 {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 20, 4)))
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 56, 4)))
	v1063 = v1053 + (v1054-int32(1))&(v1057+v1058)<<(uint(int32(2))%32)
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 0, 4)))
	if v1064 != 0 {
		goto L266
	} else {
		goto L267
	}
L262:
	;
	if v1036 != v1016 {
		v1036 = v1040
		goto L260
	} else {
		goto L265
	}
L263:
	;
	v1045 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 40, 8)))
	v1046 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 56, 8)))
	if v1045 != v1046 {
		goto L262
	} else {
		goto L264
	}
L264:
	;
	v1050 = F_pthread_cond_signal(m, v1036+int32(4))
	mBase = m.M
	F_wqueue_unlink_from_queue(m, l0+int32(140), v1036)
	mBase = m.M
	goto L262
L265:
	;
	goto L261
L266:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 4, 4))) = v1003
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 0, 4)))
	v1068 = v1066
	goto L268
L267:
	;
	v1068 = int32(0)
	goto L268
L268:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 4, 4))) = v1063
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 0, 4))) = v1068
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 0, 4))) = v1003
	goto L253
L269:
	;
	v1084 = v832 + int32(44)
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 4)))
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 84, 4)))
	v1092 = v1090
	goto L273
L270:
	;
	goto L271
L271:
	;
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 16, 4)))
	if v1105 == int32(0) {
		goto L246
	} else {
		goto L276
	}
L272:
	;
	goto L271
L273:
	;
	v1098 = F_pthread_cond_signal(m, v1092+int32(4))
	mBase = m.M
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 84, 4))) = int32(0)
	if v1092 != v1089 {
		v1092 = v1099
		goto L273
	} else {
		goto L275
	}
L274:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 4))) = int32(0)
	goto L272
L275:
	;
	goto L274
L276:
	;
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 12, 4)))
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 8, 4)))
	if v1109 != 0 {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 12, 4))) = v1108
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 8, 4)))
	v1113 = v1111
	goto L279
L278:
	;
	v1113 = int32(0)
	goto L279
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 0, 4))) = v1113
	goto L246
L280:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128)), 12, 4))) = v832 + int32(8)
	goto L282
L281:
	;
	goto L282
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 0, 4))) = v832
	v1134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 72, 2))))
	if v1134&int32(32) != 0 {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 88, 8))) = int64(72057594037927935)
	v1140 = v1134 & int32(65375)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 72, 2))) = uint16(v1140)
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v1143 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v1142 - v1143
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v1146 - v1143
	goto L285
L284:
	;
	goto L285
L285:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 84, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 16, 4))) = v157
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 32, 8))) = int64(0)
	v1154 = int32(1)
	v1156 = v979 ^ v1154
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 72, 2))) = uint16(v1156)
	if v979 != 0 {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v1164 = int32(0)
	goto L288
L287:
	;
	v1159 = m.G1
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159+int32(368))), 0, 4)))
	goto L289
L288:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 74, 2))) = uint16(v1164)
	v1213 = v1154
	v1216 = v832
	goto L129
L289:
	;
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 0, 4)))
	v1164 = v1163
	goto L288
L290:
	;
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4)))
	if v1171 != 0 {
		goto L293
	} else {
		goto L294
	}
L291:
	;
	goto L292
L292:
	;
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	if v157 != v1200 {
		goto L304
	} else {
		goto L305
	}
L293:
	;
	v1194 = v1171
	goto L295
L294:
	;
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v171 == v1172 {
		goto L297
	} else {
		goto L298
	}
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4))) = v1194 + int32(1)
	goto L292
L296:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
	v1191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4)))
	v1194 = v1191
	goto L295
L297:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L296
L298:
	;
	goto L299
L299:
	;
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 4, 4))) = v1176
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 0, 4))) = v1178
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v171 == v1180 {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v1182
	goto L302
L301:
	;
	goto L302
L302:
	;
	v1184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v1184 != v171 {
		goto L296
	} else {
		goto L303
	}
L303:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v1186
	goto L296
L304:
	;
	v1213 = int32(2)
	v1216 = v171
	goto L129
L305:
	;
	goto L306
L306:
	;
	v1203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 2))))
	v1213 = (v1203 ^ int32(-1)) & int32(2)
	v1216 = v171
	goto L129
L307:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 8))) = l2
	v1254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 8))) = v1254
	v1256 = int32(16)
	v1260 = int32(0)
	base.Simd_p_fx42(m, l1, v21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 100, 4))) = v21
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v1266 == v1260 {
		goto L309
	} else {
		goto L310
	}
L308:
	;
	v1288 = F___pthread_cond_timedwait(m, v1252+int32(4), v24, int32(0))
	mBase = m.M
	goto L312
L309:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 88, 4))) = v1252 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 84, 4))) = v1252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v1252
	goto L308
L310:
	;
	goto L311
L311:
	;
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 84, 4)))
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1274)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 88, 4))) = v1275
	v1277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1277)), 88, 4))) = v1252 + int32(84)
	v1281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 84, 4))) = v1281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 84, 4))) = v1252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v1252
	goto L308
L312:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 100, 4))) = int32(0)
	goto L1
}
func F_find_minlength(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var __phi82 int32
	_ = __phi82
	var v83 int32
	_ = v83
	var __phi83 int32
	_ = __phi83
	var v84 int32
	_ = v84
	var __phi84 int32
	_ = __phi84
	var v90 int32
	_ = v90
	var __phi90 int32
	_ = __phi90
	var v91 int32
	_ = v91
	var __phi91 int32
	_ = __phi91
	var v93 int32
	_ = v93
	var __phi93 int32
	_ = __phi93
	var v97 int32
	_ = v97
	var __phi97 int32
	_ = __phi97
	var v98 int32
	_ = v98
	var __phi98 int32
	_ = __phi98
	var v99 int32
	_ = v99
	var __phi99 int32
	_ = __phi99
	var v100 int32
	_ = v100
	var __phi100 int32
	_ = __phi100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v531 int32
	_ = v531
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v659 int32
	_ = v659
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v677 int32
	_ = v677
	var v693 int32
	_ = v693
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v735 int32
	_ = v735
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v794 int32
	_ = v794
	var v806 int32
	_ = v806
	var v812 int32
	_ = v812
	var v830 int32
	_ = v830
	var v839 int32
	_ = v839
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v915 int32
	_ = v915
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v929 int32
	_ = v929
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v941 int32
	_ = v941
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v990 int32
	_ = v990
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1008 int32
	_ = v1008
	var v1024 int32
	_ = v1024
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1078 int32
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1090 int32
	_ = v1090
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1139 int32
	_ = v1139
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1157 int32
	_ = v1157
	var v1173 int32
	_ = v1173
	var v1195 int32
	_ = v1195
	var v1198 int32
	_ = v1198
	var v1232 int32
	_ = v1232
	var v1244 int32
	_ = v1244
	var v1250 int32
	_ = v1250
	var v1268 int32
	_ = v1268
	var v1277 int32
	_ = v1277
	var v1299 int32
	_ = v1299
	var v1302 int32
	_ = v1302
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	var v1326 int32
	_ = v1326
	var v1331 int32
	_ = v1331
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1346 int32
	_ = v1346
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1352 int32
	_ = v1352
	var v1361 int32
	_ = v1361
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1402 int32
	_ = v1402
	var v1424 int32
	_ = v1424
	var v1426 int32
	_ = v1426
	var v1460 int32
	_ = v1460
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1470 int32
	_ = v1470
	var v1475 int32
	_ = v1475
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1481 int32
	_ = v1481
	var v1531 int32
	_ = v1531
	var v1534 int32
	_ = v1534
	var v1541 int32
	_ = v1541
	var v1545 int32
	_ = v1545
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1557 int32
	_ = v1557
	var v1561 int32
	_ = v1561
	var v1562 int32
	_ = v1562
	var v1567 int32
	_ = v1567
	var v1576 int32
	_ = v1576
	var v1636 int32
	_ = v1636
	v8 = int32(0)
	v30 = m.G0
	v32 = v30 - int32(16)
	m.G0 = v32
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if base.Ui32((v34+int32(114))&int32(255)) < base.Ui32(int32(5)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v32 + int32(16)
	return v1636
L2:
	;
	v1636 = v8
	goto L1
L3:
	;
	goto L4
L4:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v44 + int32(1)
	if int32(1000) < v44 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v1636 = int32(-1)
	goto L1
L6:
	;
	v51 = v41 & int32(2097152)
	v53 = l6 + int32(4)
	if base.Ui32((v34+int32(117))&int32(255)) < base.Ui32(int32(2)) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v68 = int32(5)
	goto L9
L8:
	;
	v68 = int32(3)
	goto L9
L9:
	;
	v70 = int32(-1)
	v71 = int32(0)
	__phi82 = v71
	__phi83 = l1 + v68
	__phi84 = v71
	__phi90 = v8
	__phi91 = v70
	__phi93 = v8
	__phi97 = l1 + v43<<(uint(int32(8))%32) + v42
	__phi98 = v70
	__phi99 = v8
	__phi100 = v70
	v82 = __phi82
	v83 = __phi83
	v84 = __phi84
	v90 = __phi90
	v91 = __phi91
	v93 = __phi93
	v97 = __phi97
	v98 = __phi98
	v99 = __phi99
	v100 = __phi100
	goto L10
L10:
	;
	v106 = base.B2i32(int32(65534) < v82)
	if int32(65534) < v82 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v107 = int32(65535)
	goto L14
L13:
	;
	v107 = v82
	goto L14
L14:
	;
	if int32(65534) < v82 {
		goto L47
	} else {
		goto L48
	}
L15:
	;
	__phi82 = v107
	__phi83 = v1576
	v82 = __phi82
	v83 = __phi83
	goto L10
L16:
	;
	if int32(0) < v1299 {
		goto L313
	} else {
		goto L314
	}
L17:
	;
	__phi82 = v1545
	__phi83 = v109 + v84 + int32(3)
	__phi84 = int32(0)
	__phi90 = v1531
	__phi93 = v1534
	__phi100 = v1541
	v82 = __phi82
	v83 = __phi83
	v84 = __phi84
	v90 = __phi90
	v93 = __phi93
	v100 = __phi100
	goto L10
L18:
	;
	v1531 = int32(1)
	v1534 = v93
	v1541 = v100
	v1545 = v107
	goto L17
L19:
	;
	v1551 = v1318 + int32(1)
	v1552 = int32(0)
	goto L16
L20:
	;
	v1481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16075232, 1))))
	v1576 = v109 + v1481
	goto L15
L21:
	;
	v1477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	v1478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16075232, 1))))
	v1576 = v1477 + (v109 + v1478)
	goto L15
L22:
	;
	v1464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16075232, 1))))
	v1465 = v109 + v1464
	if l3 == int32(0) {
		__phi82 = v107
		__phi83 = v1465
		v82 = __phi82
		v83 = __phi83
		goto L10
	} else {
		goto L311
	}
L23:
	;
	v1341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 1))))
	v1342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	v1343 = int32(8)
	v1346 = v1341 + (l2 + v1342<<(uint(v1343)%32))
	v1348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 4, 1))))
	v1349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 3, 1))))
	v1352 = v1348 | v1349<<(uint(v1343)%32)
	if v100 == v1352 {
		v1531 = v90
		v1534 = v93
		v1541 = v100
		v1545 = v107 + v93
		goto L17
	} else {
		goto L296
	}
L24:
	;
	v1316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	v1317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316)), 16075232, 1))))
	v1318 = v109 + v1317
	v1319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 0, 1))))
	v1321 = v1319 - int32(98)
	if base.Ui32(int32(11)) < base.Ui32(v1321) {
		goto L289
	} else {
		goto L290
	}
L25:
	;
	v888 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	v890 = v888 << (uint(int32(8)) % 32)
	v891 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 1))))
	v892 = v890 | v891
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	if v892 <= v893 {
		goto L187
	} else {
		goto L188
	}
L26:
	;
	v511 = int32(0)
	if v51 != 0 {
		v1299 = v511
		v1302 = v90
		goto L24
	} else {
		goto L113
	}
L27:
	;
	if v110&int32(254) == int32(112) {
		goto L102
	} else {
		goto L103
	}
L28:
	;
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16075232, 1))))
	v457 = int32(2)
	v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 3, 1))))
	if base.Ui32((v459-int32(15))&int32(255)) < base.Ui32(v457) {
		goto L98
	} else {
		goto L99
	}
L29:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16075232, 1))))
	v444 = int32(2)
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	if base.Ui32((v446-int32(15))&int32(255)) < base.Ui32(v444) {
		goto L95
	} else {
		goto L96
	}
L30:
	;
	if l3 != 0 {
		goto L5
	} else {
		goto L94
	}
L31:
	;
	v435 = int32(1)
	__phi82 = v107 + v435
	__phi83 = v109 + v435
	v82 = __phi82
	v83 = __phi83
	goto L10
L32:
	;
	v431 = int32(1)
	__phi82 = v107 + v431
	__phi83 = v430 + v431
	v82 = __phi82
	v83 = __phi83
	goto L10
L33:
	;
	v430 = v109 + int32(2)
	goto L32
L34:
	;
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 1))))
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 3, 1))))
	if base.Ui32((v419-int32(15))&int32(255)) < base.Ui32(int32(2)) {
		goto L91
	} else {
		goto L92
	}
L35:
	;
	v395 = v109 + int32(4)
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 1))))
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	v401 = v396 | v397<<(uint(int32(8))%32) + v107
	if l3 == int32(0) {
		__phi82 = v401
		__phi83 = v395
		v82 = __phi82
		v83 = __phi83
		goto L10
	} else {
		goto L89
	}
L36:
	;
	v384 = int32(2)
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	if base.Ui32((v385-int32(15))&int32(255)) < base.Ui32(v384) {
		goto L86
	} else {
		goto L87
	}
L37:
	;
	v369 = v109 + int32(2)
	v371 = v107 + int32(1)
	if l3 == int32(0) {
		__phi82 = v371
		__phi83 = v369
		v82 = __phi82
		v83 = __phi83
		goto L10
	} else {
		goto L84
	}
L38:
	;
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16075232, 1))))
	v329 = v109 + v326
	goto L81
L39:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 6, 1))))
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 5, 1))))
	v1576 = v320 + (v109 + v321<<(uint(int32(8))%32))
	goto L15
L40:
	;
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 16075232, 1))))
	v1576 = v290 + v318
	goto L15
L41:
	;
	v252 = v109
	goto L78
L42:
	;
	if int32(0) <= v91 {
		goto L67
	} else {
		goto L68
	}
L43:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))))
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 3, 1))))
	v182 = v178 | v179<<(uint(int32(8))%32)
	if v51 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L44:
	;
	v134 = F_find_minlength(m, l0, v109, l2, l3, l4, l5, l6)
	mBase = m.M
	if v134 < int32(0) {
		v1636 = v134
		goto L1
	} else {
		goto L53
	}
L45:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 3, 1))))
	if v122 != int32(118) {
		goto L44
	} else {
		goto L51
	}
L46:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 1))))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	v116 = v111 + (v109 + v112<<(uint(int32(8))%32))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	if v117 == int32(121) {
		goto L44
	} else {
		goto L50
	}
L47:
	;
	v109 = v97
	goto L49
L48:
	;
	v109 = v83
	goto L49
L49:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	switch v110 {
	case 0, 121, 122, 123, 124, 125:
		goto L42
	case 1, 2, 4, 5, 23, 24, 25, 26, 27, 28, 119, 126, 127, 147, 148, 149, 150, 151, 152, 171, 172:
		v290 = v109
		v296 = v110
		goto L40
	case 3, 157, 159, 161, 163, 165, 168:
		goto L20
	case 6, 7, 8, 9, 10, 11, 12, 13, 18, 19, 20, 21, 22:
		v430 = v109
		goto L32
	case 14:
		goto L30
	case 15, 16:
		goto L33
	case 17:
		goto L31
	case 29, 30, 31, 32, 35, 36, 43, 48, 49, 56, 61, 62, 69, 74, 75, 82:
		goto L37
	case 33, 34, 37, 38, 39, 40, 42, 44, 45, 46, 47, 50, 51, 52, 53, 55, 57, 58, 59, 60, 63, 64, 65, 66, 68, 70, 71, 72, 73, 76, 77, 78, 79, 81, 83, 84:
		goto L22
	case 41, 54, 67, 80:
		goto L35
	case 85, 86, 89, 90, 94, 96:
		goto L29
	case 87, 88, 95:
		goto L36
	case 91, 92, 97:
		goto L28
	case 93:
		goto L34
	default:
		v1636 = int32(-3)
		goto L1
	case 110, 111, 112, 113:
		goto L27
	case 114, 115:
		goto L25
	case 116, 117:
		goto L26
	case 118:
		goto L23
	case 120:
		goto L39
	case 128, 129, 130, 131, 132, 133, 134:
		goto L41
	case 135, 136, 138, 142, 143:
		goto L44
	case 137:
		goto L45
	case 139, 140, 144, 145:
		goto L43
	case 141, 146:
		goto L46
	case 153, 154, 155, 169:
		goto L38
	case 156, 158, 160, 162, 164:
		goto L21
	case 166, 167:
		goto L5
	}
L50:
	;
	v1576 = v116 + int32(3)
	goto L15
L51:
	;
	v125 = int32(3)
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 6, 1))))
	if v128 == int32(122) {
		__phi82 = v107
		__phi83 = v109 + v125
		__phi84 = v125
		v82 = __phi82
		v83 = __phi83
		v84 = __phi84
		goto L10
	} else {
		goto L52
	}
L52:
	;
	goto L44
L53:
	;
	v138 = v109
	goto L54
L54:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 2, 1))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 1, 1))))
	v171 = v166 + (v138 + v167<<(uint(int32(8))%32))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	if v172 == int32(121) {
		v138 = v171
		goto L54
	} else {
		goto L56
	}
L55:
	;
	__phi82 = v134 + v107
	__phi83 = v171 + int32(3)
	v82 = __phi82
	v83 = __phi83
	goto L10
L56:
	;
	goto L55
L57:
	;
	v193 = v109
	goto L63
L58:
	;
	if v182 == v98 {
		v190 = v99
		v191 = v98
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v187 = F_find_minlength(m, l0, v109, l2, l3, l4, l5, l6)
	mBase = m.M
	if v187 < int32(0) {
		v1636 = v187
		goto L1
	} else {
		goto L62
	}
L61:
	;
	goto L60
L62:
	;
	v190 = v187
	v191 = v182
	goto L57
L63:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 2, 1))))
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 1, 1))))
	v226 = v221 + (v193 + v222<<(uint(int32(8))%32))
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	if v227 == int32(121) {
		v193 = v226
		goto L63
	} else {
		goto L65
	}
L64:
	;
	__phi82 = v190 + v107
	__phi83 = v226 + int32(3)
	__phi98 = v191
	__phi99 = v190
	v82 = __phi82
	v83 = __phi83
	v98 = __phi98
	v99 = __phi99
	goto L10
L65:
	;
	goto L64
L66:
	;
	if v110 != int32(121) {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	if v90 != 0 {
		v236 = v91
		goto L66
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v236 = v107
	goto L66
L70:
	;
	if v91 <= v107 {
		v236 = v91
		goto L66
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v1636 = v236
	goto L1
L73:
	;
	goto L74
L74:
	;
	if v236 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v1636 = v236
	goto L1
L76:
	;
	goto L77
L77:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 1))))
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	v249 = int32(0)
	__phi82 = v249
	__phi83 = v109 + int32(3)
	__phi90 = v249
	__phi91 = v236
	__phi97 = v243 + (v109 + v244<<(uint(int32(8))%32))
	v82 = __phi82
	v83 = __phi83
	v90 = __phi90
	v91 = __phi91
	v97 = __phi97
	goto L10
L78:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 2, 1))))
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1, 1))))
	v285 = v280 + (v252 + v281<<(uint(int32(8))%32))
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))))
	if v286 == int32(121) {
		v252 = v285
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v290 = v285
	v296 = v286
	goto L40
L80:
	;
	goto L79
L81:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 2, 1))))
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 1, 1))))
	v362 = v357 + (v329 + v358<<(uint(int32(8))%32))
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
	if v363 == int32(121) {
		v329 = v362
		goto L81
	} else {
		goto L83
	}
L82:
	;
	v1576 = v362 + int32(3)
	goto L15
L83:
	;
	goto L82
L84:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	if base.Ui32(v374) < base.Ui32(int32(192)) {
		__phi82 = v371
		__phi83 = v369
		v82 = __phi82
		v83 = __phi83
		goto L10
	} else {
		goto L85
	}
L85:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374&int32(63))), 16075680, 1))))
	__phi82 = v371
	__phi83 = v369 + v379
	v82 = __phi82
	v83 = __phi83
	goto L10
L86:
	;
	v392 = int32(4)
	goto L88
L87:
	;
	v392 = v384
	goto L88
L88:
	;
	__phi82 = v107 + int32(1)
	__phi83 = v109 + v392
	v82 = __phi82
	v83 = __phi83
	goto L10
L89:
	;
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 3, 1))))
	if base.Ui32(v404) < base.Ui32(int32(192)) {
		__phi82 = v401
		__phi83 = v395
		v82 = __phi82
		v83 = __phi83
		goto L10
	} else {
		goto L90
	}
L90:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404&int32(63))), 16075680, 1))))
	__phi82 = v401
	__phi83 = v395 + v409
	v82 = __phi82
	v83 = __phi83
	goto L10
L91:
	;
	v426 = int32(6)
	goto L93
L92:
	;
	v426 = int32(4)
	goto L93
L93:
	;
	__phi82 = v411 | v412<<(uint(int32(8))%32) + v107
	__phi83 = v109 + v426
	v82 = __phi82
	v83 = __phi83
	goto L10
L94:
	;
	v439 = int32(1)
	__phi82 = v107 + v439
	__phi83 = v109 + v439
	v82 = __phi82
	v83 = __phi83
	goto L10
L95:
	;
	v453 = v444
	goto L97
L96:
	;
	v453 = int32(0)
	goto L97
L97:
	;
	v1576 = v443 + (v109 + v453)
	goto L15
L98:
	;
	v466 = v457
	goto L100
L99:
	;
	v466 = int32(0)
	goto L100
L100:
	;
	v1576 = v456 + (v109 + v466)
	goto L15
L101:
	;
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))))
	v485 = v483 - int32(98)
	if base.Ui32(v485) <= base.Ui32(int32(11)) {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 1))))
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	v482 = v473 + (v109 + v474<<(uint(int32(8))%32))
	goto L101
L103:
	;
	goto L104
L104:
	;
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16075342, 0, 1))))
	v482 = v109 + v480
	goto L101
L105:
	;
	v489 = int32(1) << (uint(v485) % 32)
	if v489&int32(1331) != 0 {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	goto L107
L107:
	;
	__phi82 = v107 + int32(1)
	__phi83 = v482
	v82 = __phi82
	v83 = __phi83
	goto L10
L108:
	;
	v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 2, 1))))
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 1, 1))))
	__phi82 = v503 | v504<<(uint(int32(8))%32) + v107
	__phi83 = v482 + int32(5)
	v82 = __phi82
	v83 = __phi83
	goto L10
L109:
	;
	v498 = v107
	goto L111
L110:
	;
	if v489&int32(524) == int32(0) {
		goto L108
	} else {
		goto L112
	}
L111:
	;
	__phi82 = v498
	__phi83 = v482 + int32(1)
	v82 = __phi82
	v83 = __phi83
	goto L10
L112:
	;
	v498 = v107 + int32(1)
	goto L111
L113:
	;
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 69, 1))))
	if v512&int32(2) != 0 {
		v1299 = v511
		v1302 = v90
		goto L24
	} else {
		goto L114
	}
L114:
	;
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))))
	v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 3, 1))))
	v519 = v515 | v516<<(uint(int32(8))%32)
	if v519 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v1299 = int32(2147483647)
	v1302 = v90
	goto L24
L116:
	;
	goto L117
L117:
	;
	v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 2))))
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 1))))
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v540 = v531
	v545 = int32(2147483647)
	v548 = v90
	v550 = l0 + int32(120) + v523*(v524|v525<<(uint(int32(8))%32))
	v553 = v519
	goto L118
L118:
	;
	v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 1))))
	v564 = v562 << (uint(int32(8)) % 32)
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 1, 1))))
	v566 = v564 | v565
	if v540 < v566 {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	v1299 = v879
	v1302 = v864
	goto L24
L120:
	;
	if v858 < v545 {
		goto L182
	} else {
		goto L183
	}
L121:
	;
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v578 != 0 {
		goto L126
	} else {
		goto L127
	}
L122:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v566<<(uint(int32(2))%32))), 0, 4)))
	if v571 < int32(0) {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v858 = v571
	v862 = v540
	v864 = v548
	goto L120
L124:
	;
	if v677 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L125:
	;
	goto L124
L126:
	;
	v581 = l2
	v584 = v578
	goto L129
L127:
	;
	goto L128
L128:
	;
	v677 = int32(0)
	goto L125
L129:
	;
	if v584&int32(254) == int32(112) {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	goto L128
L131:
	;
	v669 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 1))))
	if v669 != 0 {
		v581 = v666
		v584 = v669
		goto L129
	} else {
		goto L158
	}
L132:
	;
	v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 2, 1))))
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 1, 1))))
	v666 = v591 + (v581 + v592<<(uint(int32(8))%32))
	goto L131
L133:
	;
	goto L134
L134:
	;
	v598 = v584 & int32(255)
	if v598 == int32(120) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v601 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 6, 1))))
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 5, 1))))
	v666 = v601 + (v581 + v602<<(uint(int32(8))%32))
	goto L131
L136:
	;
	goto L137
L137:
	;
	if int32(126) <= base.I32_extend8_s(v584) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	if v566 < int32(0) {
		v677 = v581
		goto L125
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	switch v598 - int32(85) {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto L146
	case 6, 7, 8, 12:
		goto L145
	default:
		goto L142
	case 54, 55, 59, 60:
		goto L147
	case 71, 73, 75, 77, 79:
		goto L144
	}
L141:
	;
	v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 16075232, 1))))
	v666 = v581 + v610
	goto L131
L142:
	;
	v647 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 16075232, 1))))
	v648 = v581 + v647
	if l3 == int32(0) {
		v666 = v648
		goto L131
	} else {
		goto L155
	}
L143:
	;
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 16075232, 1))))
	v666 = v644 + (v581 + v643)
	goto L131
L144:
	;
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 1, 1))))
	v643 = v642
	goto L143
L145:
	;
	v632 = int32(2)
	v634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 3, 1))))
	if base.Ui32((v634-int32(15))&int32(255)) < base.Ui32(v632) {
		goto L152
	} else {
		goto L153
	}
L146:
	;
	v622 = int32(2)
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 1, 1))))
	if base.Ui32((v624-int32(15))&int32(255)) < base.Ui32(v622) {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 4, 1))))
	v615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 3, 1))))
	if v614|v615<<(uint(int32(8))%32) == v566 {
		v677 = v581
		goto L125
	} else {
		goto L148
	}
L148:
	;
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 16075232, 1))))
	v666 = v581 + v620
	goto L131
L149:
	;
	v631 = v622
	goto L151
L150:
	;
	v631 = int32(0)
	goto L151
L151:
	;
	v643 = v631
	goto L143
L152:
	;
	v641 = v632
	goto L154
L153:
	;
	v641 = int32(0)
	goto L154
L154:
	;
	v643 = v641
	goto L143
L155:
	;
	if base.Ui32(int32(55)) < base.Ui32((v584-int32(29))&int32(255)) {
		v666 = v648
		goto L131
	} else {
		goto L156
	}
L156:
	;
	v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648-int32(1))), 0, 1))))
	if base.Ui32(v659) < base.Ui32(int32(192)) {
		v666 = v648
		goto L131
	} else {
		goto L157
	}
L157:
	;
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659&int32(63))), 16075680, 1))))
	v666 = v648 + v664
	goto L131
L158:
	;
	goto L130
L159:
	;
	v1636 = int32(-2)
	goto L1
L160:
	;
	goto L161
L161:
	;
	v693 = v677
	goto L162
L162:
	;
	v715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 2, 1))))
	v716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 1, 1))))
	v720 = v715 + (v693 + v716<<(uint(int32(8))%32))
	v721 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 1))))
	if v721 == int32(121) {
		v693 = v720
		goto L162
	} else {
		goto L164
	}
L163:
	;
	v724 = int32(0)
	if base.Ui32(v109) <= base.Ui32(v677) {
		goto L166
	} else {
		goto L167
	}
L164:
	;
	goto L163
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v566<<(uint(int32(2))%32))), 0, 4))) = v806
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	if v566 <= v830+int32(1) {
		goto L179
	} else {
		goto L180
	}
L166:
	;
	if l4 != 0 {
		goto L169
	} else {
		goto L170
	}
L167:
	;
	if base.Ui32(v720) <= base.Ui32(v109) {
		goto L166
	} else {
		goto L168
	}
L168:
	;
	v806 = v724
	v812 = int32(1)
	goto L165
L169:
	;
	v735 = l4
	goto L172
L170:
	;
	goto L171
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v677
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = l4
	v794 = F_find_minlength(m, l0, v677, l2, l3, v32+int32(8), l5, l6)
	mBase = m.M
	if v794 < int32(0) {
		v1636 = v794
		goto L1
	} else {
		goto L178
	}
L172:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 4, 4)))
	if v677 == v757 {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	goto L171
L174:
	;
	v806 = v724
	v812 = int32(1)
	goto L165
L175:
	;
	goto L176
L176:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 4)))
	if v760 != 0 {
		v735 = v760
		goto L172
	} else {
		goto L177
	}
L177:
	;
	goto L173
L178:
	;
	v806 = v794
	v812 = v548
	goto L165
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v566
	v858 = v806
	v862 = v566
	v864 = v812
	goto L120
L180:
	;
	v839 = (v564 + v565 + (v830 ^ int32(-1))) << (uint(int32(2)) % 32)
	if v839 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	base.MemoryFill(m, v53+v830<<(uint(int32(2))%32), int32(255), v839)
	goto L179
L182:
	;
	v879 = v858
	goto L184
L183:
	;
	v879 = v545
	goto L184
L184:
	;
	if v858 == int32(0) {
		v1299 = v879
		v1302 = v864
		goto L24
	} else {
		goto L185
	}
L185:
	;
	v882 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 2))))
	v884 = int32(1)
	if v884 < v553 {
		v540 = v862
		v545 = v879
		v548 = v864
		v550 = v550 + v882
		v553 = v553 - v884
		goto L118
	} else {
		goto L186
	}
L186:
	;
	goto L119
L187:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v892<<(uint(int32(2))%32))), 0, 4)))
	if int32(0) <= v898 {
		v1299 = v898
		v1302 = v90
		goto L24
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v902 = int32(0)
	v903 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 69, 1))))
	if v903&int32(2) != 0 {
		v1244 = v902
		v1250 = v90
		goto L191
	} else {
		goto L192
	}
L190:
	;
	goto L189
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v892<<(uint(int32(2))%32))), 0, 4))) = v1244
	v1268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	if v892 <= v1268+int32(1) {
		goto L286
	} else {
		goto L287
	}
L192:
	;
	v909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v909 != 0 {
		goto L195
	} else {
		goto L196
	}
L193:
	;
	if v1008 == int32(0) {
		goto L228
	} else {
		goto L229
	}
L194:
	;
	goto L193
L195:
	;
	v912 = l2
	v915 = v909
	goto L198
L196:
	;
	goto L197
L197:
	;
	v1008 = int32(0)
	goto L194
L198:
	;
	if v915&int32(254) == int32(112) {
		goto L201
	} else {
		goto L202
	}
L199:
	;
	goto L197
L200:
	;
	v1000 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 0, 1))))
	if v1000 != 0 {
		v912 = v997
		v915 = v1000
		goto L198
	} else {
		goto L227
	}
L201:
	;
	v922 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 2, 1))))
	v923 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 1, 1))))
	v997 = v922 + (v912 + v923<<(uint(int32(8))%32))
	goto L200
L202:
	;
	goto L203
L203:
	;
	v929 = v915 & int32(255)
	if v929 == int32(120) {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v932 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 6, 1))))
	v933 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 5, 1))))
	v997 = v932 + (v912 + v933<<(uint(int32(8))%32))
	goto L200
L205:
	;
	goto L206
L206:
	;
	if int32(126) <= base.I32_extend8_s(v915) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	if v892 < int32(0) {
		v1008 = v912
		goto L194
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	switch v929 - int32(85) {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto L215
	case 6, 7, 8, 12:
		goto L214
	default:
		goto L211
	case 54, 55, 59, 60:
		goto L216
	case 71, 73, 75, 77, 79:
		goto L213
	}
L210:
	;
	v941 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 16075232, 1))))
	v997 = v912 + v941
	goto L200
L211:
	;
	v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 16075232, 1))))
	v979 = v912 + v978
	if l3 == int32(0) {
		v997 = v979
		goto L200
	} else {
		goto L224
	}
L212:
	;
	v975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 16075232, 1))))
	v997 = v975 + (v912 + v974)
	goto L200
L213:
	;
	v973 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 1, 1))))
	v974 = v973
	goto L212
L214:
	;
	v963 = int32(2)
	v965 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 3, 1))))
	if base.Ui32((v965-int32(15))&int32(255)) < base.Ui32(v963) {
		goto L221
	} else {
		goto L222
	}
L215:
	;
	v953 = int32(2)
	v955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 1, 1))))
	if base.Ui32((v955-int32(15))&int32(255)) < base.Ui32(v953) {
		goto L218
	} else {
		goto L219
	}
L216:
	;
	v945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 4, 1))))
	v946 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 3, 1))))
	if v945|v946<<(uint(int32(8))%32) == v892 {
		v1008 = v912
		goto L194
	} else {
		goto L217
	}
L217:
	;
	v951 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 16075232, 1))))
	v997 = v912 + v951
	goto L200
L218:
	;
	v962 = v953
	goto L220
L219:
	;
	v962 = int32(0)
	goto L220
L220:
	;
	v974 = v962
	goto L212
L221:
	;
	v972 = v963
	goto L223
L222:
	;
	v972 = int32(0)
	goto L223
L223:
	;
	v974 = v972
	goto L212
L224:
	;
	if base.Ui32(int32(55)) < base.Ui32((v915-int32(29))&int32(255)) {
		v997 = v979
		goto L200
	} else {
		goto L225
	}
L225:
	;
	v990 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979-int32(1))), 0, 1))))
	if base.Ui32(v990) < base.Ui32(int32(192)) {
		v997 = v979
		goto L200
	} else {
		goto L226
	}
L226:
	;
	v995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990&int32(63))), 16075680, 1))))
	v997 = v979 + v995
	goto L200
L227:
	;
	goto L199
L228:
	;
	v1636 = int32(-2)
	goto L1
L229:
	;
	goto L230
L230:
	;
	v1024 = v1008
	goto L231
L231:
	;
	v1046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 2, 1))))
	v1047 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 1, 1))))
	v1051 = v1046 + (v1024 + v1047<<(uint(int32(8))%32))
	v1052 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1051)), 0, 1))))
	if v1052 == int32(121) {
		v1024 = v1051
		goto L231
	} else {
		goto L233
	}
L232:
	;
	if v51 != 0 {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	goto L232
L234:
	;
	v1058 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1051)), 0, 1))))
	if v1058 != 0 {
		goto L239
	} else {
		goto L240
	}
L235:
	;
	goto L236
L236:
	;
	if base.Ui32(v109) <= base.Ui32(v1008) {
		goto L273
	} else {
		goto L274
	}
L237:
	;
	if v1157 != 0 {
		v1244 = v902
		v1250 = v90
		goto L191
	} else {
		goto L272
	}
L238:
	;
	goto L237
L239:
	;
	v1061 = v1051
	v1064 = v1058
	goto L242
L240:
	;
	goto L241
L241:
	;
	v1157 = int32(0)
	goto L238
L242:
	;
	if v1064&int32(254) == int32(112) {
		goto L245
	} else {
		goto L246
	}
L243:
	;
	goto L241
L244:
	;
	v1149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 1))))
	if v1149 != 0 {
		v1061 = v1146
		v1064 = v1149
		goto L242
	} else {
		goto L271
	}
L245:
	;
	v1071 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 2, 1))))
	v1072 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 1, 1))))
	v1146 = v1071 + (v1061 + v1072<<(uint(int32(8))%32))
	goto L244
L246:
	;
	goto L247
L247:
	;
	v1078 = v1064 & int32(255)
	if v1078 == int32(120) {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v1081 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 6, 1))))
	v1082 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 5, 1))))
	v1146 = v1081 + (v1061 + v1082<<(uint(int32(8))%32))
	goto L244
L249:
	;
	goto L250
L250:
	;
	if int32(126) <= base.I32_extend8_s(v1064) {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	if v892 < int32(0) {
		v1157 = v1061
		goto L238
	} else {
		goto L254
	}
L252:
	;
	goto L253
L253:
	;
	switch v1078 - int32(85) {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto L259
	case 6, 7, 8, 12:
		goto L258
	default:
		goto L255
	case 54, 55, 59, 60:
		goto L260
	case 71, 73, 75, 77, 79:
		goto L257
	}
L254:
	;
	v1090 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 16075232, 1))))
	v1146 = v1061 + v1090
	goto L244
L255:
	;
	v1127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 16075232, 1))))
	v1128 = v1061 + v1127
	if l3 == int32(0) {
		v1146 = v1128
		goto L244
	} else {
		goto L268
	}
L256:
	;
	v1124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 16075232, 1))))
	v1146 = v1124 + (v1061 + v1123)
	goto L244
L257:
	;
	v1122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 1, 1))))
	v1123 = v1122
	goto L256
L258:
	;
	v1112 = int32(2)
	v1114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 3, 1))))
	if base.Ui32((v1114-int32(15))&int32(255)) < base.Ui32(v1112) {
		goto L265
	} else {
		goto L266
	}
L259:
	;
	v1102 = int32(2)
	v1104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 1, 1))))
	if base.Ui32((v1104-int32(15))&int32(255)) < base.Ui32(v1102) {
		goto L262
	} else {
		goto L263
	}
L260:
	;
	v1094 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 4, 1))))
	v1095 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 3, 1))))
	if v1094|v1095<<(uint(int32(8))%32) == v892 {
		v1157 = v1061
		goto L238
	} else {
		goto L261
	}
L261:
	;
	v1100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 16075232, 1))))
	v1146 = v1061 + v1100
	goto L244
L262:
	;
	v1111 = v1102
	goto L264
L263:
	;
	v1111 = int32(0)
	goto L264
L264:
	;
	v1123 = v1111
	goto L256
L265:
	;
	v1121 = v1112
	goto L267
L266:
	;
	v1121 = int32(0)
	goto L267
L267:
	;
	v1123 = v1121
	goto L256
L268:
	;
	if base.Ui32(int32(55)) < base.Ui32((v1064-int32(29))&int32(255)) {
		v1146 = v1128
		goto L244
	} else {
		goto L269
	}
L269:
	;
	v1139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128-int32(1))), 0, 1))))
	if base.Ui32(v1139) < base.Ui32(int32(192)) {
		v1146 = v1128
		goto L244
	} else {
		goto L270
	}
L270:
	;
	v1144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139&int32(63))), 16075680, 1))))
	v1146 = v1128 + v1144
	goto L244
L271:
	;
	goto L243
L272:
	;
	goto L236
L273:
	;
	if l4 != 0 {
		goto L276
	} else {
		goto L277
	}
L274:
	;
	if base.Ui32(v1051) <= base.Ui32(v109) {
		goto L273
	} else {
		goto L275
	}
L275:
	;
	v1244 = v902
	v1250 = int32(1)
	goto L191
L276:
	;
	v1173 = l4
	goto L279
L277:
	;
	goto L278
L278:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v1008
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = l4
	v1232 = F_find_minlength(m, l0, v1008, l2, l3, v32+int32(8), l5, l6)
	mBase = m.M
	if v1232 < int32(0) {
		v1636 = v1232
		goto L1
	} else {
		goto L285
	}
L279:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 4, 4)))
	if v1008 == v1195 {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	goto L278
L281:
	;
	v1244 = v902
	v1250 = int32(1)
	goto L191
L282:
	;
	goto L283
L283:
	;
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 0, 4)))
	if v1198 != 0 {
		v1173 = v1198
		goto L279
	} else {
		goto L284
	}
L284:
	;
	goto L280
L285:
	;
	v1244 = v1232
	v1250 = v90
	goto L191
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v892
	v1299 = v1244
	v1302 = v1250
	goto L24
L287:
	;
	v1277 = (v890 + v891 + (v1268 ^ int32(-1))) << (uint(int32(2)) % 32)
	if v1277 == int32(0) {
		goto L286
	} else {
		goto L288
	}
L288:
	;
	base.MemoryFill(m, v53+v1268<<(uint(int32(2))%32), int32(255), v1277)
	goto L286
L289:
	;
	v1551 = v1318
	v1552 = int32(1)
	goto L16
L290:
	;
	goto L291
L291:
	;
	v1326 = int32(1) << (uint(v1321) % 32)
	if v1326&int32(1331) != 0 {
		goto L19
	} else {
		goto L292
	}
L292:
	;
	if v1326&int32(524) != 0 {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v1331 = int32(1)
	v1551 = v1318 + v1331
	v1552 = v1331
	goto L16
L294:
	;
	goto L295
L295:
	;
	v1336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 2, 1))))
	v1337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 1, 1))))
	v1551 = v1318 + int32(5)
	v1552 = v1336 | v1337<<(uint(int32(8))%32)
	goto L16
L296:
	;
	v1361 = v1346
	goto L297
L297:
	;
	v1383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1361)), 2, 1))))
	v1384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1361)), 1, 1))))
	v1388 = v1383 + (v1361 + v1384<<(uint(int32(8))%32))
	v1389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1388)), 0, 1))))
	if v1389 == int32(121) {
		v1361 = v1388
		goto L297
	} else {
		goto L299
	}
L298:
	;
	if base.B2i32(base.Ui32(v109) < base.Ui32(v1388))&base.B2i32(base.Ui32(v1346) < base.Ui32(v109)) != 0 {
		goto L18
	} else {
		goto L300
	}
L299:
	;
	goto L298
L300:
	;
	if l4 != 0 {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v1402 = l4
	goto L304
L302:
	;
	goto L303
L303:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v1346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = l4
	v1460 = F_find_minlength(m, l0, v1346, l2, l3, v32+int32(8), l5, l6)
	mBase = m.M
	if v1460 < int32(0) {
		goto L308
	} else {
		goto L309
	}
L304:
	;
	v1424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 4, 4)))
	if v1424 == v1346 {
		goto L18
	} else {
		goto L306
	}
L305:
	;
	goto L303
L306:
	;
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 0, 4)))
	if v1426 != 0 {
		v1402 = v1426
		goto L304
	} else {
		goto L307
	}
L307:
	;
	goto L305
L308:
	;
	v1636 = v1460
	goto L1
L309:
	;
	goto L310
L310:
	;
	v1531 = v90
	v1534 = v1460
	v1541 = v1352
	v1545 = v107 + v1460
	goto L17
L311:
	;
	v1470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465-int32(1))), 0, 1))))
	if base.Ui32(v1470) < base.Ui32(int32(192)) {
		__phi82 = v107
		__phi83 = v1465
		v82 = __phi82
		v83 = __phi83
		goto L10
	} else {
		goto L312
	}
L312:
	;
	v1475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470&int32(63))), 16075680, 1))))
	v1576 = v1465 + v1475
	goto L15
L313:
	;
	v1557 = base.I32_div_u_s(int32(2147483647), v1299)
	if base.Ui32(v1557) < base.Ui32(v1552) {
		__phi82 = int32(65535)
		__phi83 = v1551
		__phi90 = v1302
		v82 = __phi82
		v83 = __phi83
		v90 = __phi90
		goto L10
	} else {
		goto L316
	}
L314:
	;
	goto L315
L315:
	;
	v1561 = int32(65535)
	v1562 = v1299 * v1552
	if v1561-v107 < v1562 {
		goto L317
	} else {
		goto L318
	}
L316:
	;
	goto L315
L317:
	;
	v1567 = v1561
	goto L319
L318:
	;
	v1567 = v1562 + v107
	goto L319
L319:
	;
	__phi82 = v1567
	__phi83 = v1551
	__phi90 = v1302
	v82 = __phi82
	v83 = __phi83
	v90 = __phi90
	goto L10
}
func F_flush_cached_blocks_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v178 int32
	_ = v178
	var v182 int64
	_ = v182
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v483 int32
	_ = v483
	v7 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	v23 = l0 + int32(108)
	v24 = F___pthread_mutex_unlock(m, v23)
	mBase = m.M
	F_qsort(m, l2, (l3-l2)>>(uint(int32(2))%32), int32(4), int32(1187))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v34 = F___pthread_mutex_lock(m, v23)
	mBase = m.M
	if l2 != l3 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v40 = l2
	v48 = v7
	goto L6
L4:
	;
	v483 = v7
	goto L5
L5:
	;
	m.G0 = v18 + int32(32)
	return v483
L6:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if base.B2i32(l4 != int32(4)) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v483 = v467
	goto L5
L8:
	;
	v471 = v40 + int32(4)
	if v471 != l3 {
		v40 = v471
		v48 = v467
		goto L6
	} else {
		goto L128
	}
L9:
	;
	v73 = F_make_lock_and_pin(m, l0, v53, int32(3), int32(2))
	mBase = m.M
	v74 = F___pthread_mutex_unlock(m, v23)
	mBase = m.M
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 24, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v76
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v81
	v83 = int32(0)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32) int32)(m, v18+int32(8))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L18
	}
L10:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))))
	v62 = v60 & int32(65519)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))) = uint16(v62)
	F_unreg_request_2(m, l0, v53, int32(1))
	mBase = m.M
	v67 = v48 | int32(2)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v68 != 0 {
		v467 = v67
		goto L8
	} else {
		goto L16
	}
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 56, 4)))
	if v56 != 0 {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 60, 4)))
	if v57 == int32(0) {
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	goto L10
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(122)
	v467 = v67
	goto L8
L17:
	;
	v117 = F___pthread_mutex_lock(m, v23)
	mBase = m.M
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 60, 4)))
	if v118 != 0 {
		goto L29
	} else {
		goto L30
	}
L18:
	;
	if v87 != 0 {
		v116 = v83
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 32, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32) int32)(m, v18+int32(8))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	if v92 != 0 {
		v116 = v83
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4)))
	if v94 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))))
	v105 = F_my_pwrite(m, v100, v101, v102, v78<<(uint(v103)%64), v99)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L1
	} else {
		goto L26
	}
L23:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 1476, 4)))
	v99 = (v95 | int32(-33)) & v75
	goto L25
L24:
	;
	v99 = v75
	goto L25
L25:
	;
	goto L22
L26:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4)))
	m.T0[v109].(func(*base.Module, int32, int32))(m, v105, v18+int32(8))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v116 = base.B2i32(v105&int32(255) == int32(0))
	goto L17
L28:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 56, 4))) = v178 - int32(1)
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v182 + int64(1)
	if v116 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L29:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 68, 4))) = v119 - int32(1)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 64, 4)))
	v125 = v123 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 64, 4))) = v125
	if v125 != 0 {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 48, 4)))
	if v127 == int32(0) {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	v131 = v53 + int32(48)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 84, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 140, 4)))
	if v138 != int32(1) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L28
L35:
	;
	v143 = v137
	v144 = int32(0)
	goto L38
L36:
	;
	goto L37
L37:
	;
	v164 = F_pthread_cond_signal(m, v137+int32(4))
	mBase = m.M
	if v137 == v136 {
		goto L49
	} else {
		goto L50
	}
L38:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 84, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 140, 4)))
	if v147 == int32(1) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v159
	goto L34
L40:
	;
	if v143 != v136 {
		v143 = v146
		v144 = v159
		goto L38
	} else {
		goto L47
	}
L41:
	;
	if v144 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v156 = F_pthread_cond_signal(m, v143+int32(4))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 84, 4))) = int32(0)
	v159 = v144
	goto L40
L44:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 84, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 84, 4))) = v143
	v159 = v143
	goto L40
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 84, 4))) = v143
	v159 = v143
	goto L40
L47:
	;
	goto L39
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 84, 4))) = int32(0)
	goto L34
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = int32(0)
	goto L48
L50:
	;
	goto L51
L51:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 84, 4))) = v168
	goto L48
L52:
	;
	v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))))
	v190 = v188 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))) = uint16(v190)
	v192 = m.G1
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(368))), 0, 4)))
	goto L55
L53:
	;
	v216 = v48
	goto L54
L54:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 44, 4)))
	if v217 != 0 {
		goto L64
	} else {
		goto L65
	}
L55:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 74, 2))) = uint16(v196)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v198 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v201 = m.G1
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(368))), 0, 4)))
	goto L59
L57:
	;
	goto L58
L58:
	;
	v216 = v48 | int32(1)
	goto L54
L59:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	if v205 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v206 = m.G1
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+int32(368))), 0, 4)))
	goto L63
L61:
	;
	v212 = int32(-1)
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v212
	goto L58
L63:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	v212 = v210
	goto L62
L64:
	;
	v219 = v53 + int32(44)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 84, 4)))
	v227 = v225
	goto L68
L65:
	;
	goto L66
L66:
	;
	if int32(1)<<(uint(l4)%32)&int32(25) != 0 {
		goto L71
	} else {
		goto L72
	}
L67:
	;
	goto L66
L68:
	;
	v233 = F_pthread_cond_signal(m, v227+int32(4))
	mBase = m.M
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 84, 4))) = int32(0)
	if v227 != v224 {
		v227 = v234
		goto L68
	} else {
		goto L70
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = int32(0)
	goto L67
L70:
	;
	goto L69
L71:
	;
	v247 = base.B2i32(base.Ui32(l4) <= base.Ui32(int32(4)))
	goto L73
L72:
	;
	v247 = int32(0)
	goto L73
L73:
	;
	if v247 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	if v255 != 0 {
		goto L80
	} else {
		goto L81
	}
L75:
	;
	goto L76
L76:
	;
	v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))))
	v422 = v420 & int32(65519)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))) = uint16(v422)
	v425 = v53 + int32(8)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v427 != 0 {
		goto L119
	} else {
		goto L120
	}
L77:
	;
	if v361 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L78:
	;
	goto L77
L79:
	;
	F_wqueue_release_queue(m, v359)
	mBase = m.M
	v361 = v355
	goto L78
L80:
	;
	v257 = v254 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))) = uint16(v257)
	v259 = F__my_thread_var(m)
	mBase = m.M
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 64, 4)))
	if v261 != 0 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L82
L82:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v293 != 0 {
		goto L90
	} else {
		goto L91
	}
L83:
	;
	v263 = v259 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4))) = v263
	v267 = F_pthread_cond_wait(m, v263, l0+int32(108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4))) = int32(0)
	goto L85
L84:
	;
	goto L85
L85:
	;
	goto L87
L86:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	F_unlink_hash_2(m, l0, v288)
	mBase = m.M
	goto L82
L87:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 56, 4)))
	if v273 == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))))
	v278 = v276 & int32(65527)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))) = uint16(v278)
	v280 = int32(0)
	F_unreg_request_2(m, l0, v53, v280)
	mBase = m.M
	v282 = int32(1)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 44, 4)))
	if v283 == v280 {
		v361 = v282
		goto L78
	} else {
		goto L89
	}
L89:
	;
	v355 = v282
	v359 = v53 + int32(44)
	goto L79
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 12, 4))) = v292
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v296 = v295
	goto L92
L91:
	;
	v296 = int32(0)
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = v296
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 88, 8))) = int64(72057594037927935)
	v300 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))) = uint16(v300)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4))) = v300
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 76, 4)))
	if v304 == int32(1) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v307 - int32(1)
	goto L95
L94:
	;
	goto L95
L95:
	;
	v311 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 76, 4))) = v311
	F_unreg_request_2(m, l0, v53, v311)
	mBase = m.M
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 52, 4)))
	if v315 == v311 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v349 = int32(0)
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 44, 4)))
	if v350 == v349 {
		v361 = v349
		goto L78
	} else {
		goto L108
	}
L97:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v53 == v318 {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	goto L99
L99:
	;
	v345 = v254 & int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))) = uint16(v345)
	goto L96
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(0)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v53
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v340 + int32(1)
	goto L96
L101:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L100
L102:
	;
	goto L103
L103:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4))) = v322
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = v324
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v53 == v326 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v328
	goto L106
L105:
	;
	goto L106
L106:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v330 != v53 {
		goto L100
	} else {
		goto L107
	}
L107:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v332
	goto L100
L108:
	;
	v355 = v349
	v359 = v53 + int32(44)
	goto L79
L109:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v368 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v367 - v368
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v371 - v368
	v467 = v216
	goto L8
L110:
	;
	goto L111
L111:
	;
	v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))))
	v377 = v375 & int32(65519)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))) = uint16(v377)
	v380 = v53 + int32(8)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v382 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 12, 4))) = v381
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4)))
	v386 = v384
	goto L114
L113:
	;
	v386 = int32(0)
	goto L114
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v386
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v396 = v388 + v389&(v390-int32(1))<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4))) = v396
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v398
	if v398 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 12, 4))) = v380
	goto L117
L116:
	;
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = v53
	v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))))
	if v402&int32(32) == int32(0) {
		v467 = v216
		goto L8
	} else {
		goto L118
	}
L118:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 88, 8))) = int64(72057594037927935)
	v410 = v402 & int32(65375)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))) = uint16(v410)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v413 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v412 - v413
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v416 - v413
	v467 = v216
	goto L8
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 12, 4))) = v426
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	v431 = v429
	goto L121
L120:
	;
	v431 = int32(0)
	goto L121
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4))) = v431
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v441 = v433 + v434&(v435-int32(1))<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4))) = v441
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v443
	if v443 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 12, 4))) = v425
	goto L124
L123:
	;
	goto L124
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v53
	v447 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))))
	if v447&int32(32) != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 88, 8))) = int64(72057594037927935)
	v453 = v447 & int32(65375)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 72, 2))) = uint16(v453)
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v456 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v455 - v456
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v459 - v456
	goto L127
L126:
	;
	goto L127
L127:
	;
	F_unreg_request_2(m, l0, v53, int32(1))
	mBase = m.M
	v467 = v216
	goto L8
L128:
	;
	goto L7
}
func F_flush_pending_blocks(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v69 int64
	_ = v69
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int64
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v126 int64
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v148 int32
	_ = v148
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1048, 4)))
	if v15 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v148
L2:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 128, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v135<<(uint(int32(3))%32))), 0, 8))) = v126
	v148 = int32(0)
	goto L1
L3:
	;
	v126 = int64(-1)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 100852, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1048, 4))) = int32(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8)))
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10, 2))))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 1))))
	v34 = v28<<(uint(int32(8))%32)&int32(32512) | v33
	v35 = v26 - v34
	if v35 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	base.MemoryFill(m, v27+v34, int32(0), v35)
	goto L8
L7:
	;
	goto L8
L8:
	;
	v39 = int32(1)
	v40 = F__mi_new(m, v13, v19)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v40 == int64(-1) {
		v148 = v39
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 8)))
	if v47 != v25 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2100, 4)))
	if v60 == int32(0) {
		v126 = v40
		goto L2
	} else {
		goto L20
	}
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 592, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10, 2))))
	v53 = F_my_pwrite(m, v50, v51, v52, v40, v21)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v58 = F__mi_write_keypage(m, v13, v19, v40, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L9
	} else {
		goto L18
	}
L16:
	;
	if v53 == int32(0) {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v148 = v39
	goto L1
L18:
	;
	if v58 != 0 {
		v148 = v39
		goto L1
	} else {
		goto L19
	}
L19:
	;
	goto L12
L20:
	;
	v67 = v14 + int32(2100)
	v69 = v40
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = int32(0)
	v79 = v67 - int32(1048)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1, 1))))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(1044))), 0, 4)))
	F__mi_kpointer(m, v13, v85, v69)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L9
	} else {
		goto L23
	}
L22:
	;
	v126 = v101
	goto L2
L23:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 8)))
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10, 2))))
	v95 = v81 | v82<<(uint(int32(8))%32)&int32(32512)
	v96 = v90 - v95
	if v96 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	base.MemoryFill(m, v97+v95, int32(0), v96)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v101 = F__mi_new(m, v13, v19)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L9
	} else {
		goto L27
	}
L27:
	;
	if v101 == int64(-1) {
		v148 = v39
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 32, 8)))
	if v106 == v89 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v120 = v67 + int32(1052)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	if v121 != 0 {
		v67 = v120
		v69 = v101
		goto L21
	} else {
		goto L37
	}
L30:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v109 = F__mi_write_keypage(m, v13, v19, v101, v108)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L9
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 592, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10, 2))))
	v117 = F_my_pwrite(m, v114, v115, v116, v101, v21)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L9
	} else {
		goto L35
	}
L33:
	;
	if v109 == int32(0) {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v148 = v39
	goto L1
L35:
	;
	if v117 != 0 {
		v148 = v39
		goto L1
	} else {
		goto L36
	}
L36:
	;
	goto L29
L37:
	;
	goto L22
}
func F_fn_ext(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v6 = F_strlen(m, l0)
	mBase = m.M
	v13 = v6 + int32(1)
	goto L3
L1:
	;
	if v25 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	goto L1
L3:
	;
	v15 = int32(0)
	if v13 == v15 {
		v25 = v15
		goto L2
	} else {
		goto L5
	}
L4:
	;
	v25 = v20
	goto L2
L5:
	;
	v19 = v13 - int32(1)
	v20 = v19 + l0
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v21 != int32(47) {
		v13 = v19
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	v26 = v25
	goto L9
L8:
	;
	v26 = l0
	goto L9
L9:
	;
	v27 = int32(46)
	v28 = F___strchrnul(m, v26, v27)
	mBase = m.M
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v30 == v27 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v34 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v34 = v28
	goto L13
L12:
	;
	v34 = int32(0)
	goto L13
L13:
	;
	goto L10
L14:
	;
	v37 = v34
	goto L16
L15:
	;
	v35 = F_strlen(m, v26)
	mBase = m.M
	goto L17
L16:
	;
	return v37
L17:
	;
	v37 = v35 + v26
	goto L16
}
func F_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	v10 = F_vfprintf(m, l0, l1, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v10
	}
}
func F_frexpl(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v35 int32
	_ = v35
	var v57 int32
	_ = v57
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v118 int64
	_ = v118
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v147 int64
	_ = v147
	var v148 int64
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v166 int64
	_ = v166
	var v167 int64
	_ = v167
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v14 = base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(int64(48)) % 64)))
	v15 = int32(32767)
	v16 = v14 & v15
	if v16 == v15 {
		v166 = l1
		v167 = l2
	} else {
		if v16 == int32(0) {
			v21 = int64(0)
			v30 = l2 & int64(9223372036854775807)
			v31 = int64(9223090561878065152)
			if v30 == v31 {
				v35 = base.B2i32(l1 != v21)
			} else {
				v35 = base.B2i32(base.Ui64(v31) < base.Ui64(v30))
			}
			if v35 != 0 {
				v74 = int32(1)
				v78 = v74
			} else {
				if l1|v21|(v30|int64(0)) == int64(0) {
					v78 = int32(0)
				} else {
					if int64(0) <= l2&v21 {
						if l2 == v21 {
							v57 = base.B2i32(base.Ui64(l1) < base.Ui64(v21))
						} else {
							v57 = base.B2i32(l2 < v21)
						}
						if v57 != 0 {
							v78 = int32(-1)
						} else {
							v78 = base.B2i32(l1^v21|(l2^v21) != int64(0))
						}
					} else {
						if l2 == v21 {
							v67 = base.B2i32(base.Ui64(v21) < base.Ui64(l1))
						} else {
							v67 = base.B2i32(v21 < l2)
						}
						if v67 != 0 {
							v78 = int32(-1)
						} else {
							v74 = base.B2i32(l1^v21|(l2^v21) != int64(0))
							v78 = v74
						}
					}
				}
			}
			if v78 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
				v166 = l1
				v167 = l2
			} else {
				F___multf3(m, v10, l1, l2, int64(0), int64(4645181540655955968))
				mBase = m.M
				v87 = v10 + int32(16)
				v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
				v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
				v93 = m.G0
				v95 = v93 - int32(32)
				m.G0 = v95
				v99 = base.I32_wrap_i64(int64(base.Ui64(v89) >> (uint(int64(48)) % 64)))
				v100 = int32(32767)
				v101 = v99 & v100
				if v101 == v100 {
					v140 = v88
					v141 = v89
				} else {
					if v101 == int32(0) {
						v106 = int64(0)
						v108 = F___letf2(m, v88, v89, v106, v106)
						mBase = m.M
						if v108 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
							v140 = v88
							v141 = v89
						} else {
							F___multf3(m, v95, v88, v89, int64(0), int64(4645181540655955968))
							mBase = m.M
							v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
							v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 8)))
							F_frexpl(m, v95+int32(16), v118, v119, l3)
							mBase = m.M
							v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 8)))
							v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 8)))
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v123 - int32(120)
							v140 = v122
							v141 = v121
						}
					} else {
						v127 = int32(16382)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v101 - v127
						v140 = v88
						v141 = v89&int64(281474976710655) | base.I64_extend_i32_u(v99&int32(32768)|v127)<<(uint(int64(48))%64)
					}
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8))) = v140
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 8))) = v141
				m.G0 = v95 + int32(32)
				v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
				v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v149 - int32(120)
				v166 = v148
				v167 = v147
			}
		} else {
			v153 = int32(16382)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v16 - v153
			v166 = l1
			v167 = l2&int64(281474976710655) | base.I64_extend_i32_u(v14&int32(32768)|v153)<<(uint(int64(48))%64)
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v167
	m.G0 = v10 + int32(32)
	return
}
func F_fseek(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F___fseeko(m, l0, base.I64_extend_i32_s(l1), l2)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_fstat(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v56 int64
	_ = v56
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v64 int64
	_ = v64
	var v68 int64
	_ = v68
	var v72 int64
	_ = v72
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	v15 = m.Wasi_snapshot_preview1.Fd_filestat_get(m, l0, v13)
	mBase = m.M
	v17 = v15 & int32(65535)
	if v17 != 0 {
		v18 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v17
		v101 = int32(-1)
	} else {
		v21 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v21
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v23
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v25
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v27
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v21
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v31
		v33 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4))) = v33
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = v33
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 8))) = v21
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 8))) = v21
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(-64))), 0, 8))) = v21
		v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 8)))
		v51 = int64(1000000000)
		v52 = base.I64_div_u_s(v50, v51)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v52
		v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 8)))
		v56 = base.I64_div_u_s(v54, v51)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v56
		v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8)))
		v60 = base.I64_div_u_s(v58, v51)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v60
		v64 = v58 - v60*v51
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = uint32(v64)
		v68 = v54 - v56*v51
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = uint32(v68)
		v72 = v50 - v52*v51
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4))) = uint32(v72)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(140))), 0, 4))) = v33
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(132))), 0, 8))) = v21
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(124))), 0, 8))) = v21
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 8))) = v21
		v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 1))))
		v92 = (v88 - int32(1)) & int32(255)
		if base.Ui32(int32(8)) < base.Ui32(v92) {
			v101 = v33
		} else {
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92<<(uint(int32(2))%32))), 15898180, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(24))), 0, 4))) = v99
			v101 = v33
		}
	}
	m.G0 = v13 - int32(-64)
	return v101
}
func F_fwide(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v3 < int32(0) {
		v66 = int32(0)
	} else {
		v11 = m.G1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(4))), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v15 == v16&int32(-1073741825) {
			v65 = int32(0)
		} else {
			v23 = l0 + int32(72)
			v24 = int32(0)
			v26 = base.AtomicRmwCmpxchg32(m, v23, v24, v24, v15)
			if v26 == v24 {
			} else {
				v29 = int32(0)
				v31 = v15 | int32(1073741824)
				v33 = base.AtomicRmwCmpxchg32(m, v23, v29, v29, v31)
				if v33 == v29 {
				} else {
					v36 = v33
					for {
						if v36&int32(1073741824) != 0 {
							v48 = v36
							F___wait(m, v23, int32(0), v48)
							mBase = m.M
						} else {
							v44 = v36 | int32(1073741824)
							v46 = base.AtomicRmwCmpxchg32(m, v23, int32(0), v36, v44)
							if v46 != v36 {
							} else {
								v48 = v44
								F___wait(m, v23, int32(0), v48)
								mBase = m.M
							}
						}
						v52 = int32(0)
						v54 = base.AtomicRmwCmpxchg32(m, v23, v52, v52, v31)
						if v54 != 0 {
							v36 = v54
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v65 = int32(1)
		}
		v66 = v65
	}
	v67 = int32(0)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v69 == v67 {
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772168, 0, 4)))
		if v75 != 0 {
			v76 = int32(8962656)
		} else {
			v76 = int32(8962632)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v76
	} else {
	}
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v78 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(1)
	} else {
	}
	if base.B2i32(v66 == v67) == int32(0) {
		v87 = l0 + int32(72)
		for {
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
			v91 = int32(0)
			v93 = base.AtomicRmwCmpxchg32(m, v87, v91, v90, v91)
			if v90 != v93 {
				continue
			} else {
				break
			}
			break
		}
		if v90&int32(1073741824) != 0 {
			F___wasilibc_futex_wake_wasix(m, v87, int32(1))
			mBase = m.M
		} else {
		}
	} else {
	}
	return
}
