package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RSA_To_Der(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	if l1 == int32(0) {
		v8 = F_wolfSSL_RSA_To_Der_ex(m, l0, int32(0), l2)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v8
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v14 = F_wolfSSL_RSA_To_Der_ex(m, l0, l1, l2)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v14 <= int32(0) {
			} else {
				if v13 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v13
				}
			}
			return v14
		}
	}
}
func F_wolfSSL_RSA_generate_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	if l0 < int32(0) {
		F_wolfSSL_RSA_free(m, int32(0))
		mBase = m.M
		v69 = m.ExcPending
		if v69 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		v8 = F_wolfSSL_Malloc(m, int32(2068))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				F_wolfSSL_RSA_free(m, int32(0))
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v14 = int32(0)
				base.MemoryFill(m, v8, v14, int32(2068))
				v18 = v8 + int32(8)
				if v18 == v14 {
				} else {
					v22 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v22)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v22
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))) = uint8(v22)
					v28 = int32(513)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 2))) = uint16(v28)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v18
				if v18 == int32(0) {
					v43 = int32(-98)
				} else {
					v36 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))) = uint8(v36)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = l1
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(base.B2i32(l1 != v36))
					v43 = v36
				}
				if v43 != 0 {
					v57 = int32(0)
					F_wolfSSL_RSA_free(m, v57)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						v61 = int32(0)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						F_wolfSSL_Free(m, v8)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							return v61
						}
					}
				} else {
					v47 = F_wolfSSL_RSA_new_ex(m, int32(0), int32(-2))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						if v47 != 0 {
							v53 = F_wolfssl_rsa_generate_key_native(m, v47, l0, v8)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								if v53 == int32(0) {
									v61 = v47
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
									F_wolfSSL_Free(m, v8)
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return int32(0)
									} else {
										return v61
									}
								} else {
									v57 = v47
									F_wolfSSL_RSA_free(m, v57)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return int32(0)
									} else {
										v61 = int32(0)
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
										F_wolfSSL_Free(m, v8)
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return int32(0)
										} else {
											return v61
										}
									}
								}
							}
						} else {
							v57 = int32(0)
							F_wolfSSL_RSA_free(m, v57)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								v61 = int32(0)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
								F_wolfSSL_Free(m, v8)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									return v61
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_RSA_generate_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	if l0 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		if v5 != 0 {
			v8 = F_wolfssl_rsa_generate_key_native(m, l0, l1, l2)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				return base.B2i32(v8 == int32(0))
			}
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F_wolfSSL_RSA_meth_new(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	if l0 == int32(0) {
		v36 = int32(0)
		return v36
	} else {
		v8 = F_wolfSSL_Malloc(m, int32(12))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				v36 = int32(0)
				return v36
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l1
				v17 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))) = uint8(v17)
				v19 = F_strlen(m, l0)
				mBase = m.M
				v21 = v19 + v17
				v22 = F_wolfSSL_Malloc(m, v21)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v22
					if v22 != 0 {
						if v21 == int32(0) {
							v36 = v8
							return v36
						} else {
							base.MemoryCopy(m, v22, l0, v21)
							return v8
						}
					} else {
						F_wolfSSL_Free(m, v8)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							v36 = int32(0)
							return v36
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_RSA_new(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_RSA_new_ex(m, int32(0), int32(-2))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F_wolfSSL_RSA_test_flags(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		return v7 & l1
	}
}
func F_wolfssl_rsa_generate_key_native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-125)
	if l0 == int32(0) {
		v150 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v150
L2:
	;
	v16 = int32(1)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16500, 4)))
	if v18 != 0 {
		v54 = v18
		v55 = v16
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v56 = int32(-173)
	if l2 == int32(0) {
		v145 = v56
		goto L29
	} else {
		goto L30
	}
L4:
	;
	v19 = F_wc_InitRng(m, v11)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v19 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v54 = v11
	v55 = int32(0)
	goto L3
L8:
	;
	goto L9
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v54 = int32(18997860)
	v55 = v16
	goto L3
L11:
	;
	goto L12
L12:
	;
	v32 = F___pthread_mutex_lock(m, int32(18998020))
	mBase = m.M
	if v32 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v33 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v33 = int32(-106)
	goto L16
L15:
	;
	v33 = int32(0)
	goto L16
L16:
	;
	goto L13
L17:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v37 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v50 == int32(0) {
		v150 = v13
		goto L1
	} else {
		goto L28
	}
L20:
	;
	v47 = F___pthread_mutex_unlock(m, int32(18998020))
	mBase = m.M
	goto L25
L21:
	;
	v39 = F_wc_InitRng(m, int32(18997860))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	if v39 != 0 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
	goto L20
L24:
	;
	goto L19
L25:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v54 = int32(18997860)
	v55 = v16
	goto L3
L29:
	;
	if v55 != 0 {
		v150 = v145
		goto L1
	} else {
		goto L60
	}
L30:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v59 == int32(0) {
		v145 = v56
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v62 = int32(0)
	if v59 == v62 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if int32(4) < v122 {
		v145 = v56
		goto L29
	} else {
		goto L52
	}
L33:
	;
	v122 = int32(0)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))))
	if v68 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v122 = (v112 + int32(7)) >> (uint(int32(3)) % 32)
	goto L32
L37:
	;
	v112 = v62
	goto L36
L38:
	;
	goto L39
L39:
	;
	v80 = v68<<(uint(int32(2))%32) + v59 + int32(4)
	v82 = v68 << (uint(int32(5)) % 32)
	v83 = v68 + int32(1)
	goto L41
L40:
	;
	if base.Ui32(v84) <= base.Ui32(int32(65535)) {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if v84 != 0 {
		goto L40
	} else {
		goto L43
	}
L42:
	;
	v112 = int32(0)
	goto L36
L43:
	;
	v90 = v83 - int32(1)
	if int32(2) <= v90 {
		v80 = v80 - int32(4)
		v82 = v82 - int32(32)
		v83 = v90
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v112 = v82 - base.I32_clz(v84)
	goto L36
L46:
	;
	goto L47
L47:
	;
	if v84 < int32(0) {
		v112 = v82
		goto L36
	} else {
		goto L48
	}
L48:
	;
	v101 = v84
	v102 = v82
	goto L49
L49:
	;
	v104 = int32(1)
	v105 = v102 - v104
	v107 = v101 << (uint(v104) % 32)
	if int32(0) <= v107 {
		v101 = v107
		v102 = v105
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v112 = v105
	goto L36
L51:
	;
	goto L50
L52:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(8))), 0, 4)))
	if v128 <= int32(0) {
		v145 = v56
		goto L29
	} else {
		goto L53
	}
L53:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v132 = F_wc_MakeRsaKey(m, v131, l1, v128, v54)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L5
	} else {
		goto L54
	}
L54:
	;
	if v132 != 0 {
		v145 = v132
		goto L29
	} else {
		goto L55
	}
L55:
	;
	v134 = F_SetRsaExternal(m, l0)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L5
	} else {
		goto L56
	}
L56:
	;
	if v134 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v145 = int32(-125)
	goto L29
L58:
	;
	goto L59
L59:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v141 = v139 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v141)
	v145 = int32(0)
	goto L29
L60:
	;
	v147 = F_wc_FreeRng(m, v11)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L5
	} else {
		goto L61
	}
L61:
	;
	v150 = v145
	goto L1
}
