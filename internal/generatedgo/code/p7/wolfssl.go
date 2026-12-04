package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_Atomic_Int_Init(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	return
}
func F_wolfSSL_BUF_MEM_grow_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	v4 = int32(0)
	if l0 == v4 {
		v55 = v4
		return v55
	} else {
		if l1 < int32(0) {
			v55 = v4
			return v55
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if base.Ui32(l1) < base.Ui32(v10) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
				v55 = l1
				return v55
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(l1) <= base.Ui32(v12) {
					if l2 == int32(0) {
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v16 == int32(0) {
						} else {
							v42 = v10
							v44 = v16 + v10
							v45 = l1 - v42
							if v45 == int32(0) {
							} else {
								base.MemoryFill(m, v44, int32(0), v45)
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
					v55 = l1
					return v55
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v21 = int32(3)
					v24 = base.I32_div_u_s(l1+v21, v21)
					v26 = v24 << (uint(int32(2)) % 32)
					v27 = F_wolfSSL_Realloc(m, v20, v26)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						if v27 == int32(0) {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v26
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27
							if l2 == int32(0) {
							} else {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v42 = v39
								v44 = v27 + v39
								v45 = l1 - v42
								if v45 == int32(0) {
								} else {
									base.MemoryFill(m, v44, int32(0), v45)
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
							v55 = l1
							return v55
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CONF_CTX_set_flags(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = v7 | l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v8
		return v8
	}
}
func F_wolfSSL_CRYPTO_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	v4 = int32(0)
	v9 = int32(-1)
	if l0 == v4 {
		v85 = v9
		return v85
	} else {
		if l1 == int32(0) {
			v85 = v9
			return v85
		} else {
			if l2 <= int32(0) {
				return int32(0)
			} else {
				if base.Ui32(int32(4)) <= base.Ui32(l2) {
					v22 = l2 & int32(2147483644)
					v26 = v22
					v27, v27__h = 0x0, 0x0
					v28 = l0
					v29 = l1
					for {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
						v37, v37__h = base.Simd_p_fx235(m, v31^v32, v27, v27__h)
						v38 = int32(4)
						v43 = v26 - v38
						if v43 != 0 {
							v26 = v43
							v27, v27__h = v37, v37__h
							v28 = v28 + v38
							v29 = v29 + v38
							continue
						} else {
							break
						}
						break
					}
					v46, v46__h = base.Simd_p_fx236(m, v37, v37__h)
					__sv1, __sv1__h = base.Simd_p_fx222(m, v46, v46__h)
					v51 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
					if l2 == v22 {
						v85 = v51
					} else {
						v56 = v51
						v60 = v22
						v64 = l2 - v60
						v67 = v56
						v69 = l0 + v60
						v70 = l1 + v60
						for {
							v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
							v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
							v75 = v67 | (v72 ^ v73)
							v76 = int32(1)
							v81 = v64 - v76
							if v81 != 0 {
								v64 = v81
								v67 = v75
								v69 = v69 + v76
								v70 = v70 + v76
								continue
							} else {
								break
							}
							break
						}
						v85 = v75
					}
				} else {
					v56 = int32(0)
					v60 = v4
					v64 = l2 - v60
					v67 = v56
					v69 = l0 + v60
					v70 = l1 + v60
					for {
						v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
						v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
						v75 = v67 | (v72 ^ v73)
						v76 = int32(1)
						v81 = v64 - v76
						if v81 != 0 {
							v64 = v81
							v67 = v75
							v69 = v69 + v76
							v70 = v70 + v76
							continue
						} else {
							break
						}
						break
					}
					v85 = v75
				}
				return v85
			}
		}
	}
}
func F_wolfSSL_CertManagerLoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	v7, v7__h = 0x0, 0x0
	v8 = int32(-173)
	if l0 == int32(0) {
		v67 = v8
		return v67
	} else {
		if l1 == int32(0) {
			v67 = v8
			return v67
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if v13 != 0 {
				v64 = v13
				v65 = F_LoadCRL(m, v64, l1, l2, l3)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					v67 = v65
					return v67
				}
			} else {
				v15 = F_wolfSSL_Malloc(m, int32(44))
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v15
					if v15 == int32(0) {
						v67 = int32(-1)
						return v67
					} else {
						v23 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v23
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 8))) = int64(0)
						v27, v27__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v15, int32(16), v27, v27__h)
						base.Simd_p_v128_store(m, v15, v23, v7, v7__h)
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						if l0 != 0 {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							v36 = v34
						} else {
							v36 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4))) = v36
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 8))) = int64(0)
						v44 = F_wc_InitMutex(m, v32+int32(12))
						mBase = m.M
						if v44 != 0 {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4))) = int32(0)
						}
						if v44 != 0 {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							F_FreeCRL(m, v49, int32(1))
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
								return int32(-1)
							}
						} else {
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
							v59 = v57 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v59)
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							v64 = v61
							v65 = F_LoadCRL(m, v64, l1, l2, l3)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								v67 = v65
								return v67
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CertManagerVerifyBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v6 = int32(-173)
	if l0 == int32(0) {
		v23 = v6
		return v23
	} else {
		if l1 == int32(0) {
			v23 = v6
			return v23
		} else {
			if l2 <= int32(0) {
				v23 = v6
				return v23
			} else {
				if base.Ui32(l3-int32(3)) < base.Ui32(int32(-2)) {
					v23 = int32(-462)
					return v23
				} else {
					v19 = F_CM_VerifyBuffer_ex(m, l0, l1, l2, l3, int32(0))
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						v23 = v19
						return v23
					}
				}
			}
		}
	}
}
func F_wolfSSL_CondInit(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v24 int64
	_ = v24
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int64
	_ = v72
	var v76 int64
	_ = v76
	var v80 int64
	_ = v80
	var v84 int64
	_ = v84
	var v88 int64
	_ = v88
	var v92 int64
	_ = v92
	v2 = int32(0)
	if l0 == v2 {
		return int32(-173)
	} else {
		v11 = m.G0
		v13 = v11 - int32(32)
		v14 = int32(16)
		v15 = v13 + v14
		v16 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v16
		v19 = v13 + int32(24)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v16
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v16
		v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v24
		v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 8))) = v28
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v14)), 0, 8))) = v32
		v39 = int32(24)
		v47 = m.G0
		v48 = int32(48)
		v49 = v47 - v48
		v51 = v49 + int32(8)
		v52 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = v52
		v55 = v49 + int32(16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8))) = v52
		v59 = v49 + v39
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8))) = v52
		v62 = int32(32)
		v63 = v49 + v62
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8))) = v52
		v66 = int32(40)
		v67 = v49 + v66
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8))) = v52
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = v52
		v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v39)), 0, 8))) = v72
		v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v62)), 0, 8))) = v76
		v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v66)), 0, 8))) = v80
		v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v48)), 0, 8))) = v84
		v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(56))), 0, 8))) = v88
		v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(64))), 0, 8))) = v92
		return v2
	}
}
func F_wolfSSL_DIST_POINT_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if v7 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L17
	} else {
		goto L26
	}
L7:
	;
	F_wolfSSL_Free(m, v6)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L17
	} else {
		goto L25
	}
L8:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v10) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v39 = v7
	goto L21
L10:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v10)%32))&int32(1) == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v25 = v7
	goto L12
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	if v30 != int32(5) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L7
L14:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	m.T0[v23].(func(*base.Module, int32))(m, v33)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	F_wolfSSL_Free(m, v25)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L17
	} else {
		goto L19
	}
L17:
	;
	return
L18:
	;
	goto L16
L19:
	;
	if v29 != 0 {
		v25 = v29
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L13
L21:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	F_wolfSSL_Free(m, v39)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L7
L23:
	;
	if v43 != 0 {
		v39 = v43
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	goto L6
L26:
	;
	goto L3
}
func F_wolfSSL_DeriveTlsKeys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	v9 = int32(0)
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = int32(16)
	base.Simd_p_fx29(m, l4, v12, l5)
	v30 = int32(15921696)
	v31 = int32(13)
	v32 = int32(64)
	v34 = int32(-2)
	v36 = m.G0
	v38 = v36 - int32(128)
	m.G0 = v38
	if l6 != 0 {
		base.MemoryCopy(m, v38, v30, v31)
		base.MemoryCopy(m, v31+v38, v12, v32)
		v46 = int32(4)
		if l7 <= v46 {
			v50 = v46
		} else {
			v50 = l7
		}
		if l7 == int32(8) {
			v53 = v46
		} else {
			v53 = v50
		}
		v54 = F_wc_PRF(m, l0, l1, l2, l3, v38, int32(77), v53, v9, v34)
		v58 = v54
	} else {
		v55 = F_wc_PRF_TLSv1(m, l0, l1, l2, l3, v30, v31, v12, v32, v9, v34)
		v58 = v55
	}
	m.G0 = v38 + int32(128)
	m.G0 = v12 - int32(-64)
	return v58
}
func F_wolfSSL_DupSession(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	if l0 == v4 {
		v75 = v4
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18980256)) {
			v75 = l0
		} else {
			if base.Ui32(int32(18997856)) <= base.Ui32(l0) {
				v75 = l0
			} else {
				v20 = F_wc_LockMutex(m, int32(18980224))
				mBase = m.M
				if v20 != 0 {
					v75 = v4
				} else {
					v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v21) {
						v69 = v4
					} else {
						v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v24) {
							v69 = v4
						} else {
							v27 = base.AtomicFence(m)
							v29 = F_wc_LockMutex(m, int32(18972976))
							mBase = m.M
							if v29 != 0 {
								v69 = v4
							} else {
								v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v31 = base.AtomicFence(m)
								v38 = v21*int32(656) + int32(18973008) + v30*int32(216)
								v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 108, 1))))
								if v39 == int32(0) {
									v64 = v4
								} else {
									v47 = F_wc_Md5Hash(m, v38+int32(76), int32(32), v11)
									mBase = m.M
									if v47 != 0 {
										v64 = v4
									} else {
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
										v56 = int32(8)
										if v49 == int32(base.Ui32((v50^base.I32_rotr(v50, int32(16)))&int32(-16711936))>>(uint(v56)%32))^base.I32_rotr(v50, v56) {
											v62 = v38 + int32(8)
										} else {
											v62 = int32(0)
										}
										v64 = v62
									}
								}
								v67 = F_wc_UnLockMutex(m, int32(18972976))
								mBase = m.M
								v69 = v64
							}
						}
					}
					v73 = F_wc_UnLockMutex(m, int32(18980224))
					mBase = m.M
					v75 = v69
				}
			}
		}
	}
	m.G0 = v11 - int32(-64)
	v81 = int32(0)
	v85 = m.G0
	v87 = v85 + int32(-64)
	m.G0 = v87
	if l1 == v81 {
		v151 = v81
	} else {
		if base.Ui32(l1) < base.Ui32(int32(18980256)) {
			v151 = l1
		} else {
			if base.Ui32(int32(18997856)) <= base.Ui32(l1) {
				v151 = l1
			} else {
				v96 = F_wc_LockMutex(m, int32(18980224))
				mBase = m.M
				if v96 != 0 {
					v151 = v81
				} else {
					v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v97) {
						v145 = v81
					} else {
						v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v100) {
							v145 = v81
						} else {
							v103 = base.AtomicFence(m)
							v105 = F_wc_LockMutex(m, int32(18972976))
							mBase = m.M
							if v105 != 0 {
								v145 = v81
							} else {
								v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
								v107 = base.AtomicFence(m)
								v114 = v97*int32(656) + int32(18973008) + v106*int32(216)
								v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 108, 1))))
								if v115 == int32(0) {
									v140 = v81
								} else {
									v123 = F_wc_Md5Hash(m, v114+int32(76), int32(32), v87)
									mBase = m.M
									if v123 != 0 {
										v140 = v81
									} else {
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
										v132 = int32(8)
										if v125 == int32(base.Ui32((v126^base.I32_rotr(v126, int32(16)))&int32(-16711936))>>(uint(v132)%32))^base.I32_rotr(v126, v132) {
											v138 = v114 + int32(8)
										} else {
											v138 = int32(0)
										}
										v140 = v138
									}
								}
								v143 = F_wc_UnLockMutex(m, int32(18972976))
								mBase = m.M
								v145 = v140
							}
						}
					}
					v149 = F_wc_UnLockMutex(m, int32(18980224))
					mBase = m.M
					v151 = v145
				}
			}
		}
	}
	m.G0 = v87 - int32(-64)
	if v75 == int32(0) {
		v174 = v4
	} else {
		if v151 == int32(0) {
			v174 = v4
		} else {
			if v151 == v75 {
				v174 = v4
			} else {
				v162 = int32(56)
				base.MemoryCopy(m, v151+v162, v75+v162, int32(160))
				v168 = int32(1)
				v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
				if v169 == int32(2) {
					v174 = v168
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4))) = int32(-1)
					v174 = v168
				}
			}
		}
	}
	return v174
}
func F_wolfSSL_ED25519_verify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v65 int32
	_ = v65
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v69 int32
	_ = v69
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	v7 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	if l5 != int32(64) {
		v152 = v7
	} else {
		if l4 == int32(0) {
			v152 = v7
		} else {
			if l0 == int32(0) {
				v152 = v7
			} else {
				if l2 == int32(0) {
					v152 = v7
				} else {
					if l3 != int32(32) {
						v152 = v7
					} else {
						v24 = v11 + int32(8)
						if v24 == int32(0) {
							v32 = int32(-173)
						} else {
							v28 = int32(0)
							base.MemoryFill(m, v24, v28, int32(104))
							v32 = v28
						}
						if v32 != 0 {
							v152 = v7
						} else {
							v35 = v11 + int32(8)
							v37 = int32(-173)
							if l2 == int32(0) {
								v94 = v37
								v97 = v94
							} else {
								if v35 == int32(0) {
									v94 = v37
									v97 = v94
								} else {
									v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
									if base.B2i32(v44&int32(255) == int32(4))&int32(0) != 0 {
										v78 = F_ge_compress_key(m, v35, l2+int32(1), l2+int32(33), int32(32))
										mBase = m.M
										if v78 != 0 {
											v88 = v78
											v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))))
											v91 = v89 & int32(253)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))) = uint8(v91)
											v94 = v88
											v97 = v94
										} else {
											v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))))
											v83 = v81 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))) = uint8(v83)
											v85 = F_wc_ed25519_check_key(m, v35)
											mBase = m.M
											if v85 != 0 {
												v88 = v85
												v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))))
												v91 = v89 & int32(253)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))) = uint8(v91)
												v94 = v88
												v97 = v94
											} else {
												v97 = int32(0)
											}
										}
									} else {
										v65 = int32(16)
										v69 = int32(0)
										base.Simd_p_fx42(m, l2, v35)
										v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))))
										v83 = v81 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))) = uint8(v83)
										v85 = F_wc_ed25519_check_key(m, v35)
										mBase = m.M
										if v85 != 0 {
											v88 = v85
											v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))))
											v91 = v89 & int32(253)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))) = uint8(v91)
											v94 = v88
											v97 = v94
										} else {
											v97 = int32(0)
										}
									}
								}
							}
							if v97 == int32(0) {
								v100 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v100
								v110 = F_wc_ed25519_verify_msg_ex(m, l4, int32(64), l0, l1, v11+int32(4), v11+int32(8), int32(255), v100, v100)
								mBase = m.M
								v111 = int32(0)
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
								v117 = base.B2i32(v110 == v111) & base.B2i32(v113 != v111)
							} else {
								v117 = v7
							}
							v119 = v11 + int32(8)
							if v119 != 0 {
								v122 = base.AtomicFence(m)
								v124 = v119 & int32(3)
								if v124 == int32(0) {
									base.MemoryFill(m, v119, int32(0), int32(104))
								} else {
									v131 = int32(4) - v124
									if v131 != 0 {
										base.MemoryFill(m, v119, int32(0), v131)
									} else {
									}
									v134 = v119 + v131
									v135 = int32(0)
									base.MemoryFill(m, v134, v135, int32(100))
									if v124 == v135 {
									} else {
										if v124 == int32(0) {
										} else {
											base.MemoryFill(m, v134+int32(100), int32(0), v124)
										}
									}
								}
								v148 = base.AtomicFence(m)
							} else {
							}
							v152 = v117
						}
					}
				}
			}
		}
	}
	m.G0 = v11 + int32(112)
	return v152
}
func F_wolfSSL_GetHmacType(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
		v12 = (v8 - int32(1)) & int32(255)
		if base.Ui32(v12) <= base.Ui32(int32(4)) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(2))%32)+int32(15921752))), 0, 4)))
			v20 = v19
		} else {
			v20 = int32(-1)
		}
		return v20
	}
}
func F_wolfSSL_LoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	v7, v7__h = 0x0, 0x0
	v8 = int32(-173)
	if l0 == int32(0) {
		v85 = v8
		return v85
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
		if v11 != 0 {
			v23 = v11 + int32(4)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 328, 4)))
			if v15 != 0 {
				v20 = v15 + int32(4)
			} else {
				v20 = v14 + int32(104)
			}
			v23 = v20
		}
		if l1 == int32(0) {
			v85 = v8
			return v85
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			if v26 == int32(0) {
				v85 = v8
				return v85
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
				if v29 != 0 {
					v80 = v29
					v81 = F_LoadCRL(m, v80, l1, l2, l3)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return int32(0)
					} else {
						v85 = v81
						return v85
					}
				} else {
					v31 = F_wolfSSL_Malloc(m, int32(44))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = v31
						if v31 == int32(0) {
							v85 = int32(-1)
							return v85
						} else {
							v39 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 4))) = v39
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 8))) = int64(0)
							v43, v43__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v31, int32(16), v43, v43__h)
							base.Simd_p_v128_store(m, v31, v39, v7, v7__h)
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
							if v26 != 0 {
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4)))
								v52 = v50
							} else {
								v52 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v26
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 4))) = v52
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 8))) = int64(0)
							v60 = F_wc_InitMutex(m, v48+int32(12))
							mBase = m.M
							if v60 != 0 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 4))) = int32(0)
							}
							if v60 != 0 {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
								F_FreeCRL(m, v65, int32(1))
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = int32(0)
									return int32(-1)
								}
							} else {
								v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 116, 1))))
								v75 = v73 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 116, 1))) = uint8(v75)
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
								v80 = v77
								v81 = F_LoadCRL(m, v80, l1, l2, l3)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return int32(0)
								} else {
									v85 = v81
									return v85
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_MD5(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	if l2 != 0 {
		v6 = l2
	} else {
		v6 = int32(18972752)
	}
	v7 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(96)
	m.G0 = v11
	v15 = F_wc_InitMd5_ex(m, v11, v7, int32(-2))
	if v15 == v7 {
		v18 = F_wc_Md5Update(m, v11, l0, l1)
		if v18 == int32(0) {
			v21 = F_wc_Md5Final(m, v11, v6)
			v22 = v21
		} else {
			v22 = v18
		}
		v23 = v22
	} else {
		v23 = v15
	}
	m.G0 = v11 + int32(96)
	if v23 != 0 {
		v27 = int32(0)
	} else {
		v27 = v6
	}
	return v27
}
func F_wolfSSL_MD5_Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v66 int32
	_ = v66
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v77 int32
	_ = v77
	v7 = int32(-173)
	if l1 == int32(0) {
		v77 = v7
	} else {
		if l0 == int32(0) {
			v77 = v7
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if base.Ui32(int32(63)) < base.Ui32(v13) {
				v77 = int32(-132)
			} else {
				v17 = l1 + int32(12)
				v19 = int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v13)), 0, 1))) = uint8(v19)
				v22 = v13 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v22
				if base.Ui32(int32(56)) <= base.Ui32(v13) {
					if v13 == int32(63) {
					} else {
						v29 = v13 ^ int32(63)
						if v29 == int32(0) {
						} else {
							base.MemoryFill(m, v22+v17, int32(0), v29)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(64)
					F_Transform_1(m, l1, v17)
					mBase = m.M
					v39 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v39
					v42 = v39
				} else {
					v42 = v22
				}
				v46 = int32(56) - v42
				if v46 != 0 {
					base.MemoryFill(m, v42+v17, int32(0), v46)
				} else {
				}
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v51 = int32(3)
				v52 = v50 << (uint(v51) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v52
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v52
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v60 = v55<<(uint(v51)%32) | int32(base.Ui32(v50)>>(uint(int32(29))%32))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v60
				F_Transform_1(m, l1, v17)
				mBase = m.M
				v64 = int32(76)
				v66 = int32(0)
				base.Simd_p_fx24(m, l1, l0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v66
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
				v72, v72__h = 0xefcdab8967452301, 0x1032547698badcfe
				base.Simd_p_v128_store(m, l1, v64, v72, v72__h)
				v77 = int32(0)
			}
		}
	}
	return base.B2i32(v77 == int32(0))
}
func F_wolfSSL_Malloc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998124, 0, 4)))
	if v4 != 0 {
		v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int32(0)
		} else {
			return v5
		}
	} else {
		v10 = F___wrap_malloc(m, l0)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v10
		}
	}
}
func F_wolfSSL_PKCS5_PBKDF2_HMAC(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	if l0 == int32(0) {
		v18 = int32(8953159)
		v19 = int32(0)
	} else {
		if l1 != int32(-1) {
			v18 = l0
			v19 = l1
		} else {
			v17 = F_strlen(m, l0)
			mBase = m.M
			v18 = l0
			v19 = v17
		}
	}
	v20 = int32(0)
	if l5 == v20 {
		v102 = v20
	} else {
		v27 = F_strcmp(m, l5, int32(8813334))
		mBase = m.M
		if v27 == int32(0) {
			v100 = int32(18526736)
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
			v102 = v101
		} else {
			v33 = F_strcmp(m, l5, int32(8819077))
			mBase = m.M
			if v33 == int32(0) {
				v100 = int32(18526748)
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
				v102 = v101
			} else {
				v39 = F_strcmp(m, l5, int32(8800273))
				mBase = m.M
				if v39 == int32(0) {
					v100 = int32(18526760)
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
					v102 = v101
				} else {
					v45 = F_strcmp(m, l5, int32(8814951))
					mBase = m.M
					if v45 == int32(0) {
						v100 = int32(18526772)
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
						v102 = v101
					} else {
						v51 = F_strcmp(m, l5, int32(8812339))
						mBase = m.M
						if v51 == int32(0) {
							v100 = int32(18526784)
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
							v102 = v101
						} else {
							v57 = F_strcmp(m, l5, int32(8814540))
							mBase = m.M
							if v57 == int32(0) {
								v100 = int32(18526796)
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
								v102 = v101
							} else {
								v63 = F_strcmp(m, l5, int32(8817854))
								mBase = m.M
								if v63 == int32(0) {
									v100 = int32(18526808)
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
									v102 = v101
								} else {
									v69 = F_strcmp(m, l5, int32(8814979))
									mBase = m.M
									if v69 == int32(0) {
										v100 = int32(18526820)
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
										v102 = v101
									} else {
										v75 = F_strcmp(m, l5, int32(8812438))
										mBase = m.M
										if v75 == int32(0) {
											v100 = int32(18526832)
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
											v102 = v101
										} else {
											v81 = F_strcmp(m, l5, int32(8814970))
											mBase = m.M
											if v81 == int32(0) {
												v100 = int32(18526844)
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
												v102 = v101
											} else {
												v87 = F_strcmp(m, l5, int32(8812429))
												mBase = m.M
												if v87 == int32(0) {
													v100 = int32(18526856)
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
													v102 = v101
												} else {
													v93 = F_strcmp(m, l5, int32(8814559))
													mBase = m.M
													if v93 == int32(0) {
														v100 = int32(18526868)
														v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
														v102 = v101
													} else {
														v97 = F_strcmp(m, l5, int32(8817875))
														mBase = m.M
														if v97 != 0 {
															v102 = v20
														} else {
															v100 = int32(18526880)
															v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
															v102 = v101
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
	v105 = F_wc_PBKDF2_ex(m, l7, v18, v19, l2, l3, l4, l6, v102, int32(0), int32(-2))
	mBase = m.M
	return base.B2i32(v105 == int32(0))
}
func F_wolfSSL_SHA1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	if v8 == v4 {
		v25 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4))) = int32(-1009589776)
		v17, v17__h = 0xefcdab8967452301, 0x1032547698badcfe
		v18 = int32(76)
		base.Simd_p_v128_store(m, v8, v18, v17, v17__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = v4
		v21 = int32(0)
		base.MemoryFill(m, v8, v21, v18)
		v25 = v21
	}
	if v25 == int32(0) {
		v28 = F_wc_ShaUpdate(m, v8, l0, l1)
		mBase = m.M
		if v28 == int32(0) {
			if l2 != 0 {
				v33 = l2
			} else {
				v33 = int32(18972768)
			}
			v34 = F_wc_ShaFinal(m, v8, v33)
			mBase = m.M
			if v34 != 0 {
				v35 = int32(0)
			} else {
				v35 = v33
			}
			v36 = v35
		} else {
			v36 = v4
		}
		v37 = v36
	} else {
		v37 = v4
	}
	m.G0 = v8 + int32(112)
	return v37
}
func F_wolfSSL_SHA224_Init(m *base.Module, l0 int32) int32 {
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		v15 = int32(-173)
	} else {
		v5, v5__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
		base.Simd_p_v128_store(m, l0, int32(16), v5, v5__h)
		v8, v8__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
		v9 = int32(0)
		base.Simd_p_v128_store(m, l0, v9, v8, v8__h)
		v11, v11__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(96), v11, v11__h)
		v15 = v9
	}
	return base.B2i32(v15 == int32(0))
}
func F_wolfSSL_SHA384_Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v69 int32
	_ = v69
	v4 = int32(-173)
	if l1 == int32(0) {
		v40 = v4
	} else {
		if l0 == int32(0) {
			v40 = v4
		} else {
			v9 = F_Sha512Final(m, l1)
			mBase = m.M
			if v9 != 0 {
				v40 = v9
			} else {
				v10 = int32(32)
				v14 = int32(16)
				v18 = int32(0)
				v22, v22__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
				v25, v25__h = 0x67332667ffc00b31, 0x8eb44a8768581511
				v28, v28__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
				v31, v31__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
				base.Simd_p_fx290(m, l1, l0, v22, v22__h, v25, v25__h, v28, v28__h, v31, v31__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4))) = v18
				v37, v37__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l1, int32(200), v37, v37__h)
				v40 = v18
			}
		}
	}
	if l1 != 0 {
		v43 = base.AtomicFence(m)
		v45 = l1 & int32(3)
		if v45 == int32(0) {
			base.MemoryFill(m, l1, int32(0), int32(224))
		} else {
			v52 = int32(4) - v45
			if v52 != 0 {
				base.MemoryFill(m, l1, int32(0), v52)
			} else {
			}
			v55 = l1 + v52
			v56 = int32(0)
			base.MemoryFill(m, v55, v56, int32(220))
			if v45 == v56 {
			} else {
				if v45 == int32(0) {
				} else {
					base.MemoryFill(m, v55+int32(220), int32(0), v45)
				}
			}
		}
		v69 = base.AtomicFence(m)
	} else {
	}
	return base.B2i32(v40 == int32(0))
}
func F_wolfSSL_SHA384_Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	v4 = F_wc_Sha512Update(m, l0, l1, l2)
	return base.B2i32(v4 == int32(0))
}
func F_wolfSSL_SHA_Final(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	v3 = F_wc_ShaFinal(m, l1, l0)
	return base.B2i32(v3 == int32(0))
}
func F_wolfSSL_SHA_Init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	if l0 == int32(0) {
		v14 = int32(-173)
	} else {
		v5, v5__h = 0xefcdab8967452301, 0x1032547698badcfe
		v6 = int32(76)
		base.Simd_p_v128_store(m, l0, v6, v5, v5__h)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8))) = int64(3285377520)
		v10 = int32(0)
		base.MemoryFill(m, l0, v10, v6)
		v14 = v10
	}
	return base.B2i32(v14 == int32(0))
}
func F_wolfSSL_SSLSetIORecv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = l1
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		v6 = v4 | int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v6)
	} else {
	}
	return
}
func F_wolfSSL_SetCRL_ErrorCb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	v6 = int32(-173)
	if l0 == int32(0) {
		v30 = v6
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
		if v9 != 0 {
			v21 = v9 + int32(4)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 328, 4)))
			if v13 != 0 {
				v18 = v13 + int32(4)
			} else {
				v18 = v12 + int32(104)
			}
			v21 = v18
		}
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		if v22 == int32(0) {
			v30 = v6
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 4))) = l1
			v30 = int32(1)
		}
	}
	return v30
}
func F_wolfSSL_SetMinDhKey_Sz(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = int32(-173)
	if l0 == int32(0) {
		v15 = v4
	} else {
		if base.Ui32(int32(16000)) < base.Ui32(l1) {
			v15 = v4
		} else {
			if l1&int32(7) != 0 {
				v15 = v4
			} else {
				v12 = int32(base.Ui32(l1) >> (uint(int32(3)) % 32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 836, 2))) = uint16(v12)
				v15 = int32(1)
			}
		}
	}
	return v15
}
func F_wolfSSL_SetTmpEC_DHE_Sz(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	v2 = l1
	v4 = int32(-173)
	if l0 == int32(0) {
		v15 = v4
	} else {
		if base.Ui32((v2-int32(67))&int32(65535)) < base.Ui32(int32(65497)) {
			v15 = v4
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 2))) = uint16(v2)
			v15 = int32(1)
		}
	}
	return v15
}
func F_wolfSSL_a2i_ASN1_INTEGER(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v142 int32
	_ = v142
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v546 int32
	_ = v546
	var v556 int32
	_ = v556
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v695 int32
	_ = v695
	var v703 int32
	_ = v703
	v5 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v5
	if l0 == v5 {
		v703 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v703
L2:
	;
	if l1 == int32(0) {
		v703 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v703 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 <= int32(0) {
		v703 = v5
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L6
L6:
	;
	v43 = F_wolfSSL_BIO_gets(m, l0, l2, l3)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	goto L107
L8:
	;
	return int32(0)
L9:
	;
	if v43 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v703 = int32(0)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v56 = v43 - int32(1)
	goto L15
L13:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v273 = int32(1)
	if v270&v273 != 0 {
		v290 = v273
		goto L59
	} else {
		goto L60
	}
L14:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v247 <= v261 {
		goto L56
	} else {
		goto L57
	}
L15:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v56)), 0, 1))))
	switch v67 - int32(10) {
	case 0, 3:
		goto L18
	case 1, 2:
		goto L21
	default:
		goto L22
	}
L16:
	;
	v703 = int32(0)
	goto L1
L17:
	;
	goto L16
L18:
	;
	v251 = int32(1)
	if v251 < v56+v251 {
		v56 = v56 - v251
		goto L15
	} else {
		goto L55
	}
L19:
	;
	v90 = int32(0)
	goto L26
L20:
	;
	v77 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v77
	if v56 == int32(0) {
		goto L17
	} else {
		goto L24
	}
L21:
	;
	v72 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v72
	v82 = v56 + v72
	v83 = int32(0)
	goto L19
L22:
	;
	if v67 == int32(92) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v82 = v56
	v83 = v77
	goto L19
L25:
	;
	v237 = int32(0)
	if v236 == v237 {
		v703 = v237
		goto L1
	} else {
		goto L52
	}
L26:
	;
	v99 = l2 + v90
	v102 = v17 + int32(15)
	v104 = v17 + int32(8)
	v111 = int32(-173)
	if v99 == int32(0) {
		v225 = v111
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v236 = v82
	goto L25
L28:
	;
	if v225 == int32(-154) {
		v236 = v90
		goto L25
	} else {
		goto L50
	}
L29:
	;
	goto L28
L30:
	;
	if v102 == int32(0) {
		v225 = v111
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if v104 == int32(0) {
		v225 = v111
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L34
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(1)
	v225 = int32(0)
	goto L29
L34:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	if v120 == int32(0) {
		v225 = v111
		goto L29
	} else {
		goto L37
	}
L37:
	;
	v123 = int32(-154)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	v126 = v124 - int32(48)
	if base.Ui32(int32(54)) < base.Ui32(v126&int32(255)) {
		v225 = v123
		goto L29
	} else {
		goto L38
	}
L38:
	;
	if int64(1)<<(uint(base.I64_extend_i32_u(v126))%64)&int64(562949945162752) != int64(0) {
		v225 = v123
		goto L29
	} else {
		goto L39
	}
L39:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126&int32(255)+int32(15943200))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v142)
	goto L33
L50:
	;
	v234 = v90 + int32(1)
	if v82 != v234 {
		v90 = v234
		goto L26
	} else {
		goto L51
	}
L51:
	;
	goto L27
L52:
	;
	if v236&int32(1) != 0 {
		v703 = v237
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v242 = int32(1)
	v243 = v236 >> (uint(v242) % 32)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v247 = v243 + v244 + int32(6)
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))))
	if v248&v242 != 0 {
		goto L14
	} else {
		goto L54
	}
L54:
	;
	v270 = v248
	v271 = l1
	goto L13
L55:
	;
	goto L17
L56:
	;
	v270 = v248
	v271 = l1
	goto L13
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(20)
	v266 = v248 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))) = uint8(v266)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = l1
	v270 = v266
	v271 = v268
	goto L13
L59:
	;
	if v272 != 0 {
		goto L67
	} else {
		goto L68
	}
L60:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v247 <= v276 {
		v290 = v273
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v278 = F_wolfSSL_Malloc(m, v247)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L8
	} else {
		goto L62
	}
L62:
	;
	if v278 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v290 = int32(0)
	goto L59
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v278
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))))
	v287 = v285 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))) = uint8(v287)
	v290 = v273
	goto L59
L66:
	;
	if l1 == v271 {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v271 == v291 {
		goto L66
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = int32(0)
	goto L66
L70:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v293 == int32(0) {
		goto L66
	} else {
		goto L71
	}
L71:
	;
	base.MemoryCopy(m, v291, v271, v293)
	goto L66
L72:
	;
	if v290 == int32(0) {
		v703 = v237
		goto L1
	} else {
		goto L76
	}
L73:
	;
	if v271 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	F_wolfSSL_Free(m, v271)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L8
	} else {
		goto L75
	}
L75:
	;
	goto L72
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v243
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v311 = v309 + v310
	v313 = v17 + int32(4)
	v314 = int32(0)
	if l2 == v314 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v440 + v441
	if v83 != 0 {
		goto L6
	} else {
		goto L99
	}
L78:
	;
	goto L77
L79:
	;
	if v311 == int32(0) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	if v313 == int32(0) {
		goto L78
	} else {
		goto L81
	}
L81:
	;
	if v236 == int32(1) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4))) = v423
	goto L78
L83:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	if v329 == int32(0) {
		goto L78
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	if v236&int32(1) != 0 {
		goto L78
	} else {
		goto L89
	}
L86:
	;
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v335 = v333 - int32(48)
	if base.Ui32(int32(54)) < base.Ui32(v335&int32(255)) {
		goto L78
	} else {
		goto L87
	}
L87:
	;
	if int64(1)<<(uint(base.I64_extend_i32_u(v335))%64)&int64(562949945162752) != int64(0) {
		goto L78
	} else {
		goto L88
	}
L88:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335&int32(255)+int32(15943200))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))) = uint8(v351)
	v423 = int32(1)
	goto L82
L89:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	if base.Ui32(v357) < base.Ui32(int32(base.Ui32(v236)>>(uint(int32(1))%32))) {
		goto L78
	} else {
		goto L90
	}
L90:
	;
	if v236 == int32(0) {
		v423 = v314
		goto L82
	} else {
		goto L91
	}
L91:
	;
	v363 = l2
	v364 = v236
	v368 = v314
	goto L92
L92:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	v376 = v374 - int32(48)
	v378 = v376 & int32(255)
	if base.Ui32(int32(54)) < base.Ui32(v378) {
		goto L78
	} else {
		goto L94
	}
L93:
	;
	v423 = v415
	goto L82
L94:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+int32(1))), 0, 1))))
	v385 = v383 - int32(48)
	v387 = v385 & int32(255)
	if base.Ui32(int32(54)) < base.Ui32(v387) {
		goto L78
	} else {
		goto L95
	}
L95:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949945162752))>>(uint(base.I64_extend_i32_u(v376))%64)))&int32(1) != 0 {
		goto L78
	} else {
		goto L96
	}
L96:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949945162752))>>(uint(base.I64_extend_i32_u(v385))%64)))&int32(1) != 0 {
		goto L78
	} else {
		goto L97
	}
L97:
	;
	v403 = int32(15943200)
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+v378)), 0, 1))))
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+v387)), 0, 1))))
	v410 = v405<<(uint(int32(4))%32) | v409
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+v368)), 0, 1))) = uint8(v410)
	v412 = int32(2)
	v415 = v368 + int32(1)
	v417 = v364 - v412
	if v417 != 0 {
		v363 = v363 + v412
		v364 = v417
		v368 = v415
		goto L92
	} else {
		goto L98
	}
L98:
	;
	goto L93
L99:
	;
	goto L7
L100:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v567 != 0 {
		goto L130
	} else {
		goto L131
	}
L101:
	;
	v566 = v556
	goto L100
L102:
	;
	v556 = v546 + int32(2)
	goto L101
L105:
	;
	if int32(0) <= v454 {
		v556 = int32(2)
		goto L101
	} else {
		goto L128
	}
L106:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v457) {
		v493 = int32(4)
		goto L112
	} else {
		goto L113
	}
L107:
	;
	v454 = base.I32_extend8_s(v446)
	v457 = v444 + int32(base.Ui32(v446)>>(uint(int32(7))%32))
	if base.Ui32(v457) < base.Ui32(int32(128)) {
		goto L105
	} else {
		goto L110
	}
L110:
	;
	goto L106
L112:
	;
	goto L119
L113:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v457) {
		v493 = int32(3)
		goto L112
	} else {
		goto L114
	}
L114:
	;
	if base.Ui32(v457) < base.Ui32(int32(256)) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v492 = int32(1)
	goto L117
L116:
	;
	v492 = int32(2)
	goto L117
L117:
	;
	v493 = v492
	goto L112
L119:
	;
	goto L120
L120:
	;
	if int32(0) <= v454 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v566 = v493 + int32(2)
	goto L100
L126:
	;
	goto L127
L127:
	;
	v546 = v493 + int32(1)
	goto L102
L128:
	;
	v546 = int32(1)
	goto L102
L130:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	base.MemoryCopy(m, v568+v566, v568, v567)
	goto L132
L131:
	;
	goto L132
L132:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v575 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573+v566)), 0, 1))))
	v576 = int32(0)
	if v573 == v576 {
		goto L140
	} else {
		goto L141
	}
L133:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v695 + v566
	v703 = int32(1)
	goto L1
L134:
	;
	goto L133
L135:
	;
	goto L134
L136:
	;
	v669 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573+v665)), 0, 1))) = uint8(v669)
	goto L135
L137:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 1))) = uint8(v599)
	if int32(0) <= v596 {
		goto L134
	} else {
		goto L162
	}
L138:
	;
	if int32(0) <= v582 {
		goto L134
	} else {
		goto L161
	}
L139:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v604) {
		v621 = int32(4)
		goto L145
	} else {
		goto L146
	}
L140:
	;
	v582 = base.I32_extend8_s(v575)
	v585 = v572 + int32(base.Ui32(v575)>>(uint(int32(7))%32))
	if base.Ui32(v585) < base.Ui32(int32(128)) {
		goto L138
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v590 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v590)
	v595 = v573 + int32(1)
	v596 = base.I32_extend8_s(v575)
	v599 = v572 + int32(base.Ui32(v575)>>(uint(int32(7))%32))
	if base.Ui32(v599) <= base.Ui32(int32(127)) {
		goto L137
	} else {
		goto L144
	}
L143:
	;
	v604 = v585
	v608 = v576
	v609 = base.B2i32(int32(0) <= v582)
	goto L139
L144:
	;
	v604 = v599
	v608 = v595
	v609 = base.B2i32(int32(0) <= v596)
	goto L139
L145:
	;
	if v573 != 0 {
		goto L151
	} else {
		goto L152
	}
L146:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v604) {
		v621 = int32(3)
		goto L145
	} else {
		goto L147
	}
L147:
	;
	if base.Ui32(v604) < base.Ui32(int32(256)) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v620 = int32(1)
	goto L150
L149:
	;
	v620 = int32(2)
	goto L150
L150:
	;
	v621 = v620
	goto L145
L151:
	;
	v623 = v621 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 1))) = uint8(v623)
	v627 = v621
	v629 = int32(1)
	goto L154
L152:
	;
	goto L153
L153:
	;
	if v609 != 0 {
		goto L158
	} else {
		goto L159
	}
L154:
	;
	v634 = int32(255)
	v640 = int32(base.Ui32(v604) >> (uint(v627&v634<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629+v608)), 0, 1))) = uint8(v640)
	v642 = int32(1)
	v645 = v627 - v642
	if v645&v634 != 0 {
		v627 = v645
		v629 = v629 + v642
		goto L154
	} else {
		goto L156
	}
L155:
	;
	if v609 != 0 {
		goto L134
	} else {
		goto L157
	}
L156:
	;
	goto L155
L157:
	;
	v665 = v629 + int32(2)
	goto L136
L158:
	;
	goto L133
L159:
	;
	goto L160
L160:
	;
	goto L135
L161:
	;
	goto L135
L162:
	;
	v665 = v590
	goto L136
}
func F_wolfSSL_accept(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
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
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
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
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v487 int32
	_ = v487
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	goto L3
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v9 = int32(768)
	if v8&v9 == v9 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v14 = F_InitSSL_Side(m, l0, int32(0))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v33 = v8
	goto L6
L6:
	;
	if v33&int32(2097152) != 0 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v14
	if v14 != int32(1) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F_WOLFSSL_ERROR_LINE(m, v14, int32(8443805), int32(7009), int32(8706838), int32(0))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v33 = v31
	goto L6
L12:
	;
	return int32(-1)
L13:
	;
	v36 = F_wolfSSL_accept_TLSv13(m, l0)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L7
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v41 = F_ReinitSSL(m, l0, v39, int32(0))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L7
	} else {
		goto L19
	}
L16:
	;
	return v36
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v89
	F_WOLFSSL_ERROR_LINE(m, v89, int32(8443805), int32(7167), int32(8706838), int32(0))
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L7
	} else {
		goto L174
	}
L18:
	;
	return v478
L19:
	;
	if v41 != 0 {
		v478 = v41
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v43&int32(3) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v46 = int32(-344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v46
	F_WOLFSSL_ERROR_LINE(m, v46, int32(8443805), int32(7071), int32(8706838), int32(0))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L7
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 80, 4)))
	if v58 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	return int32(-1)
L25:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v86 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L26:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if v59 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v72 != 0 {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if v60 != 0 {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v61 = int32(-317)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v61
	F_WOLFSSL_ERROR_LINE(m, v61, int32(8443805), int32(7091), int32(8706838), int32(0))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L7
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	return int32(-1)
L33:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	if v73 != 0 {
		goto L25
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v74 = int32(-317)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v74
	F_WOLFSSL_ERROR_LINE(m, v74, int32(8443805), int32(7111), int32(8706838), int32(0))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L7
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	return int32(-1)
L38:
	;
	v109 = F_RetrySendAlert(m, l0)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L7
	} else {
		goto L47
	}
L39:
	;
	v89 = F_SendBuffered(m, l0)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L7
	} else {
		goto L40
	}
L40:
	;
	if v89 != 0 {
		goto L17
	} else {
		goto L41
	}
L41:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
	if v91 != 0 {
		goto L38
	} else {
		goto L42
	}
L42:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))))
	if v92 != 0 {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))))
	if base.Ui32(int32(14)) < base.Ui32(v93) {
		goto L38
	} else {
		goto L44
	}
L44:
	;
	if int32(1)<<(uint(v93)%32)&int32(30576) == int32(0) {
		goto L38
	} else {
		goto L45
	}
L45:
	;
	v103 = v93 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v103)
	F_FreeAsyncCtx(m, l0, int32(0))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L7
	} else {
		goto L46
	}
L46:
	;
	goto L38
L47:
	;
	if v109 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v109
	F_WOLFSSL_ERROR_LINE(m, v109, int32(8443805), int32(7179), int32(8706838), int32(0))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L7
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))))
	switch v121 {
	case 0, 1:
		goto L65
	case 2:
		goto L64
	default:
		v478 = int32(-1)
		goto L18
	case 4:
		goto L63
	case 5:
		goto L62
	case 6:
		goto L61
	case 8:
		goto L60
	case 9:
		goto L59
	case 10:
		goto L58
	case 11:
		v330 = l0
		goto L57
	case 12:
		v355 = l0
		goto L56
	case 13:
		v375 = l0
		goto L55
	case 14:
		v399 = l0
		goto L54
	case 15:
		v416 = l0
		goto L53
	case 16:
		v448 = l0
		goto L52
	}
L51:
	;
	return int32(-1)
L52:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 160, 4)))
	if v451 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L53:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 805, 1))))
	if v419&int32(128) == int32(0) {
		goto L157
	} else {
		goto L158
	}
L54:
	;
	v402 = F_SendFinished(m, v399)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L7
	} else {
		goto L152
	}
L55:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 810, 1))))
	if v378&int32(32) == int32(0) {
		goto L144
	} else {
		goto L145
	}
L56:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 804, 4)))
	if v358&int32(33792) != int32(1024) {
		goto L141
	} else {
		goto L142
	}
L57:
	;
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 805, 1))))
	if v333&int32(128) != 0 {
		v355 = v330
		goto L56
	} else {
		goto L134
	}
L58:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v310&int32(128) != 0 {
		goto L129
	} else {
		goto L130
	}
L59:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v281&int32(32768) != 0 {
		goto L121
	} else {
		goto L122
	}
L60:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v253&int32(2097152) != 0 {
		goto L112
	} else {
		goto L113
	}
L61:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v209&int32(128) != 0 {
		goto L94
	} else {
		goto L95
	}
L62:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v181&int32(2097152) != 0 {
		goto L85
	} else {
		goto L86
	}
L63:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 811, 1))))
	if v157&int32(32) != 0 {
		goto L77
	} else {
		goto L78
	}
L64:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v146&int32(32) != 0 {
		goto L73
	} else {
		goto L74
	}
L65:
	;
	goto L67
L66:
	;
	v141 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v141)
	goto L64
L67:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if base.Ui32(int32(11)) < base.Ui32(v125) {
		goto L66
	} else {
		goto L69
	}
L68:
	;
	F_WOLFSSL_ERROR_LINE(m, v128, int32(8443805), int32(7192), int32(8706838), int32(0))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L7
	} else {
		goto L72
	}
L69:
	;
	v128 = F_ProcessReply(m, l0)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L7
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v128
	if int32(0) <= v128 {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	goto L68
L72:
	;
	return int32(-1)
L73:
	;
	v149 = F_wolfSSL_accept_TLSv13(m, l0)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L7
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v152 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v152)
	goto L63
L76:
	;
	return v149
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-327)
	return int32(-1)
L78:
	;
	goto L79
L79:
	;
	v164 = F_SendServerHello(m, l0)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L7
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v164
	if v164 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v167, int32(8443805), int32(7219), int32(8706838), int32(0))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L7
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v176 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v176)
	goto L62
L84:
	;
	return int32(-1)
L85:
	;
	v184 = F_wolfSSL_accept_TLSv13(m, l0)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L7
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	if v181&int32(32768) != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	return v184
L89:
	;
	v204 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v204)
	goto L61
L90:
	;
	v189 = F_SendCertificate(m, l0)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L7
	} else {
		goto L91
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v189
	if v189 == int32(0) {
		goto L89
	} else {
		goto L92
	}
L92:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v194, int32(8443805), int32(7236), int32(8706838), int32(0))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L7
	} else {
		goto L93
	}
L93:
	;
	return int32(-1)
L94:
	;
	v248 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v248)
	goto L60
L95:
	;
	if l0 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v234
	if v234 == int32(0) {
		goto L94
	} else {
		goto L110
	}
L97:
	;
	v234 = int32(-173)
	goto L96
L98:
	;
	goto L99
L99:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v218 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	if v230 != 0 {
		goto L107
	} else {
		goto L108
	}
L101:
	;
	v229 = v218 + int32(4)
	goto L100
L102:
	;
	goto L103
L103:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 328, 4)))
	if v222 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v229 = v222 + int32(4)
	goto L100
L105:
	;
	goto L106
L106:
	;
	v229 = v221 + int32(104)
	goto L100
L107:
	;
	v231 = int32(0)
	goto L109
L108:
	;
	v231 = int32(-173)
	goto L109
L109:
	;
	v234 = v231
	goto L96
L110:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v238, int32(8443805), int32(7249), int32(8706838), int32(0))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L7
	} else {
		goto L111
	}
L111:
	;
	return int32(-1)
L112:
	;
	v256 = F_wolfSSL_accept_TLSv13(m, l0)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L7
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	if v253&int32(32768) != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	return v256
L116:
	;
	v276 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v276)
	goto L59
L117:
	;
	v261 = F_SendServerKeyExchange(m, l0)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L7
	} else {
		goto L118
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v261
	if v261 == int32(0) {
		goto L116
	} else {
		goto L119
	}
L119:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v266, int32(8443805), int32(7266), int32(8706838), int32(0))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L7
	} else {
		goto L120
	}
L120:
	;
	return int32(-1)
L121:
	;
	v305 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v305)
	goto L58
L122:
	;
	if v281&int32(1024) != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v286 = F_SendCertificateRequest(m, l0)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L7
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v300 | int32(2097152)
	goto L121
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v286
	if v286 == int32(0) {
		goto L121
	} else {
		goto L127
	}
L127:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v291, int32(8443805), int32(7279), int32(8706838), int32(0))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L7
	} else {
		goto L128
	}
L128:
	;
	return int32(-1)
L129:
	;
	v328 = int32(11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v328)
	v330 = l0
	goto L57
L130:
	;
	v313 = F_SendServerHelloDone(m, l0)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L7
	} else {
		goto L131
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v313
	if v313 == int32(0) {
		goto L129
	} else {
		goto L132
	}
L132:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v318, int32(8443805), int32(7297), int32(8706838), int32(0))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L7
	} else {
		goto L133
	}
L133:
	;
	return int32(-1)
L134:
	;
	goto L135
L135:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 826, 1))))
	if base.Ui32(int32(14)) < base.Ui32(v339) {
		v355 = v330
		goto L56
	} else {
		goto L137
	}
L136:
	;
	F_WOLFSSL_ERROR_LINE(m, v342, int32(8443805), int32(7308), int32(8706838), int32(0))
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L7
	} else {
		goto L140
	}
L137:
	;
	v342 = F_ProcessReply(m, v330)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L7
	} else {
		goto L138
	}
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 448, 4))) = v342
	if int32(0) <= v342 {
		goto L135
	} else {
		goto L139
	}
L139:
	;
	goto L136
L140:
	;
	return int32(-1)
L141:
	;
	v373 = int32(13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 831, 1))) = uint8(v373)
	v375 = v355
	goto L55
L142:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 808, 4)))
	if v363&int32(8)|v358&int32(4096) != 0 {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 808, 4))) = v363 | int32(2097152)
	goto L141
L144:
	;
	return int32(-1)
L145:
	;
	goto L146
L146:
	;
	v385 = F_SendChangeCipher(m, v375)
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L7
	} else {
		goto L147
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 448, 4))) = v385
	if v385 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v388, int32(8443805), int32(7355), int32(8706838), int32(0))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L7
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v397 = int32(14)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 831, 1))) = uint8(v397)
	v399 = v375
	goto L54
L151:
	;
	return int32(-1)
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 448, 4))) = v402
	if v402 != 0 {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v405, int32(8443805), int32(7365), int32(8706838), int32(0))
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L7
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	v414 = int32(15)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 831, 1))) = uint8(v414)
	v416 = v399
	goto L53
L156:
	;
	return int32(-1)
L157:
	;
	v446 = int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 831, 1))) = uint8(v446)
	v448 = v416
	goto L52
L158:
	;
	goto L159
L159:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 826, 1))))
	if base.Ui32(int32(14)) < base.Ui32(v427) {
		goto L157
	} else {
		goto L161
	}
L160:
	;
	F_WOLFSSL_ERROR_LINE(m, v430, int32(8443805), int32(7377), int32(8706838), int32(0))
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L7
	} else {
		goto L164
	}
L161:
	;
	v430 = F_ProcessReply(m, v416)
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L7
	} else {
		goto L162
	}
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 448, 4))) = v430
	if int32(0) <= v430 {
		goto L159
	} else {
		goto L163
	}
L163:
	;
	goto L160
L164:
	;
	return int32(-1)
L165:
	;
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 806, 1))))
	if v463&int32(64) != 0 {
		goto L169
	} else {
		goto L170
	}
L166:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 164, 4)))
	v455 = m.T0[v451].(func(*base.Module, int32, int32) int32)(m, v448, v454)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L7
	} else {
		goto L167
	}
L167:
	;
	if int32(0) <= v455 {
		goto L165
	} else {
		goto L168
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 448, 4))) = v455
	return int32(-1)
L169:
	;
	v471 = int32(1)
	F_FreeAsyncCtx(m, v448, v471)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L7
	} else {
		goto L173
	}
L170:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 810, 1))))
	if v466&int32(4) != 0 {
		goto L169
	} else {
		goto L171
	}
L171:
	;
	F_FreeHandshakeResources(m, v448)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L7
	} else {
		goto L172
	}
L172:
	;
	goto L169
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 448, 4))) = int32(0)
	v478 = v471
	goto L18
L174:
	;
	return int32(-1)
}
func F_wolfSSL_add0_chain_cert(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int64
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163, v163__h uint64
	_, _ = v163, v163__h
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int64
	_ = v174
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l0 == v3 {
		v216 = v3
		m.G0 = v12 + int32(16)
		return v216
	} else {
		if l1 == int32(0) {
			v216 = v3
			m.G0 = v12 + int32(16)
			return v216
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
			if v18 == int32(0) {
				v216 = v3
				m.G0 = v12 + int32(16)
				return v216
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
				if v21 == int32(0) {
					v24 = int32(0)
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v39 = F_ProcessBuffer(m, v24, v25, v26, int32(2), v24, l0, v12+int32(8), v24, int32(base.Ui32(v32^int32(-1))>>(uint(int32(11))%32))&int32(1), l0)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						if v39 != int32(1) {
							v216 = v3
							m.G0 = v12 + int32(16)
							return v216
						} else {
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))))
							if v45 == int32(0) {
								v66 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))) = uint8(v66)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4476, 4))) = l1
								v216 = v66
								m.G0 = v12 + int32(16)
								return v216
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4476, 4)))
								if v48 == int32(0) {
									v66 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))) = uint8(v66)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4476, 4))) = l1
									v216 = v66
									m.G0 = v12 + int32(16)
									return v216
								} else {
									v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 160, 1))))
									if v51 == int32(0) {
										v66 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))) = uint8(v66)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4476, 4))) = l1
										v216 = v66
										m.G0 = v12 + int32(16)
										return v216
									} else {
										v56 = int32(1)
										v58 = base.AtomicRmwSub32(m, v48+int32(164), int32(0), v56)
										if v58 != v56 {
											v66 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))) = uint8(v66)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4476, 4))) = l1
											v216 = v66
											m.G0 = v12 + int32(16)
											return v216
										} else {
											F_FreeX509(m, v48)
											mBase = m.M
											v62 = m.ExcPending
											if v62 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v48)
												mBase = m.M
												v64 = m.ExcPending
												if v64 != 0 {
													return int32(0)
												} else {
													v66 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))) = uint8(v66)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4476, 4))) = l1
													v216 = v66
													m.G0 = v12 + int32(16)
													return v216
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
					v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 345, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(0)
					if v70 != 0 {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
						v78 = v77
					} else {
						v78 = v3
					}
					if base.Ui32(int32(-4)) < base.Ui32(v78) {
						v216 = int32(0)
						m.G0 = v12 + int32(16)
						return v216
					} else {
						if base.Ui32(int32(-4)-v78) < base.Ui32(v72) {
							v216 = int32(0)
							m.G0 = v12 + int32(16)
							return v216
						} else {
							v90 = F_AllocDer(m, v12+int32(12), v78+v72+int32(3), int32(0), v71)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								return int32(0)
							} else {
								if v90 != 0 {
									v216 = int32(0)
									m.G0 = v12 + int32(16)
									return v216
								} else {
									if v70 == int32(0) {
									} else {
										if v78 == int32(0) {
										} else {
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
											base.MemoryCopy(m, v97, v98, v78)
										}
									}
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
									v102 = v101 + v78
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 1))) = uint8(v72)
									v105 = int32(base.Ui32(v72) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1, 1))) = uint8(v105)
									v108 = int32(base.Ui32(v72) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v108)
									if v72 != 0 {
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
										base.MemoryCopy(m, v111+v78+int32(3), v73, v72)
									} else {
									}
									if v74&int32(255) != 0 {
										F_FreeDer(m, l0+int32(404))
										mBase = m.M
										v121 = m.ExcPending
										if v121 != 0 {
											return int32(0)
										} else {
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v122
											v124 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 345, 1))) = uint8(v124)
											v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4524, 4)))
											if v126 == int32(0) {
												v130 = F_wolfSSL_Malloc(m, int32(24))
												mBase = m.M
												v131 = m.ExcPending
												if v131 != 0 {
													return int32(0)
												} else {
													if v130 == int32(0) {
														v134 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4524, 4))) = v134
														v216 = v134
														m.G0 = v12 + int32(16)
														return v216
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 8))) = int64(0)
														v139, v139__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v130, int32(0), v139, v139__h)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4524, 4))) = v130
														v143 = v130
														v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
														if v144 == int32(0) {
															v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
															if v147 == int32(5) {
																v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 8))) = v150
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = l1
															}
															v153 = int32(1)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
															v216 = v153
															m.G0 = v12 + int32(16)
															return v216
														} else {
															v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
															v158 = F_wolfSSL_Malloc(m, int32(24))
															mBase = m.M
															v159 = m.ExcPending
															if v159 != 0 {
																return int32(0)
															} else {
																if v158 == int32(0) {
																	v216 = int32(0)
																} else {
																	v163, v163__h = 0x0, 0x0
																	base.Simd_p_v128_store(m, v158, int32(0), v163, v163__h)
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 8))) = int64(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4))) = v156
																	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
																	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4))) = v170
																	if v170 == int32(5) {
																		v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 8))) = v174
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4))) = l1
																	}
																	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v177 + int32(1)
																	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 16, 4)))
																	if v181 == int32(0) {
																		v197 = v169
																		v199 = v143
																	} else {
																		v184 = v169
																		v185 = v181
																		for {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = v184
																			v195 = v184 - int32(1)
																			v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
																			if v196 != 0 {
																				v184 = v195
																				v185 = v196
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v197 = v195
																		v199 = v185
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v197
																	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4))) = v207
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 4))) = v158
																	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
																	v216 = base.B2i32(int32(0) < v210)
																}
																m.G0 = v12 + int32(16)
																return v216
															}
														}
													}
												}
											} else {
												v143 = v126
												v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
												if v144 == int32(0) {
													v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
													if v147 == int32(5) {
														v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 8))) = v150
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = l1
													}
													v153 = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
													v216 = v153
													m.G0 = v12 + int32(16)
													return v216
												} else {
													v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
													v158 = F_wolfSSL_Malloc(m, int32(24))
													mBase = m.M
													v159 = m.ExcPending
													if v159 != 0 {
														return int32(0)
													} else {
														if v158 == int32(0) {
															v216 = int32(0)
														} else {
															v163, v163__h = 0x0, 0x0
															base.Simd_p_v128_store(m, v158, int32(0), v163, v163__h)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 8))) = int64(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4))) = v156
															v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
															v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4))) = v170
															if v170 == int32(5) {
																v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 8))) = v174
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4))) = l1
															}
															v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v177 + int32(1)
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 16, 4)))
															if v181 == int32(0) {
																v197 = v169
																v199 = v143
															} else {
																v184 = v169
																v185 = v181
																for {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = v184
																	v195 = v184 - int32(1)
																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
																	if v196 != 0 {
																		v184 = v195
																		v185 = v196
																		continue
																	} else {
																		break
																	}
																	break
																}
																v197 = v195
																v199 = v185
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v197
															v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4))) = v207
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 4))) = v158
															v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
															v216 = base.B2i32(int32(0) < v210)
														}
														m.G0 = v12 + int32(16)
														return v216
													}
												}
											}
										}
									} else {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v122
										v124 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 345, 1))) = uint8(v124)
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4524, 4)))
										if v126 == int32(0) {
											v130 = F_wolfSSL_Malloc(m, int32(24))
											mBase = m.M
											v131 = m.ExcPending
											if v131 != 0 {
												return int32(0)
											} else {
												if v130 == int32(0) {
													v134 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4524, 4))) = v134
													v216 = v134
													m.G0 = v12 + int32(16)
													return v216
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 8))) = int64(0)
													v139, v139__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v130, int32(0), v139, v139__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4524, 4))) = v130
													v143 = v130
													v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
													if v144 == int32(0) {
														v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
														if v147 == int32(5) {
															v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 8))) = v150
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = l1
														}
														v153 = int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
														v216 = v153
														m.G0 = v12 + int32(16)
														return v216
													} else {
														v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
														v158 = F_wolfSSL_Malloc(m, int32(24))
														mBase = m.M
														v159 = m.ExcPending
														if v159 != 0 {
															return int32(0)
														} else {
															if v158 == int32(0) {
																v216 = int32(0)
															} else {
																v163, v163__h = 0x0, 0x0
																base.Simd_p_v128_store(m, v158, int32(0), v163, v163__h)
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 8))) = int64(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4))) = v156
																v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
																v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4))) = v170
																if v170 == int32(5) {
																	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 8))) = v174
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4))) = l1
																}
																v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v177 + int32(1)
																v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 16, 4)))
																if v181 == int32(0) {
																	v197 = v169
																	v199 = v143
																} else {
																	v184 = v169
																	v185 = v181
																	for {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = v184
																		v195 = v184 - int32(1)
																		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
																		if v196 != 0 {
																			v184 = v195
																			v185 = v196
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v197 = v195
																	v199 = v185
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v197
																v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4))) = v207
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 4))) = v158
																v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
																v216 = base.B2i32(int32(0) < v210)
															}
															m.G0 = v12 + int32(16)
															return v216
														}
													}
												}
											}
										} else {
											v143 = v126
											v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
											if v144 == int32(0) {
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
												if v147 == int32(5) {
													v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 8))) = v150
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = l1
												}
												v153 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
												v216 = v153
												m.G0 = v12 + int32(16)
												return v216
											} else {
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
												v158 = F_wolfSSL_Malloc(m, int32(24))
												mBase = m.M
												v159 = m.ExcPending
												if v159 != 0 {
													return int32(0)
												} else {
													if v158 == int32(0) {
														v216 = int32(0)
													} else {
														v163, v163__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v158, int32(0), v163, v163__h)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 8))) = int64(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4))) = v156
														v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
														v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4))) = v170
														if v170 == int32(5) {
															v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 8))) = v174
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4))) = l1
														}
														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v177 + int32(1)
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 16, 4)))
														if v181 == int32(0) {
															v197 = v169
															v199 = v143
														} else {
															v184 = v169
															v185 = v181
															for {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = v184
																v195 = v184 - int32(1)
																v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
																if v196 != 0 {
																	v184 = v195
																	v185 = v196
																	continue
																} else {
																	break
																}
																break
															}
															v197 = v195
															v199 = v185
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v197
														v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4))) = v207
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 4))) = v158
														v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
														v216 = base.B2i32(int32(0) < v210)
													}
													m.G0 = v12 + int32(16)
													return v216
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
func F_wolfSSL_add1_chain_cert(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	if l0 == int32(0) {
		v37 = int32(0)
		return v37
	} else {
		if l1 == int32(0) {
			v37 = int32(0)
			return v37
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
			if v9 == int32(0) {
				v37 = int32(0)
				return v37
			} else {
				v12 = int32(1)
				v14 = l1 + int32(164)
				v17 = base.AtomicRmwAdd32(m, v14, int32(0), v12)
				v18 = F_wolfSSL_add0_chain_cert(m, l0, l1)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v18 != 0 {
						v37 = v12
						return v37
					} else {
						v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 1))))
						if v22 == int32(0) {
							v37 = int32(0)
							return v37
						} else {
							v25 = int32(1)
							v27 = base.AtomicRmwSub32(m, v14, int32(0), v25)
							if v27 != v25 {
								v37 = int32(0)
								return v37
							} else {
								F_FreeX509(m, l1)
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_Free(m, l1)
									mBase = m.M
									v33 = m.ExcPending
									if v33 != 0 {
										return int32(0)
									} else {
										v37 = int32(0)
										return v37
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
func F_wolfSSL_add1_to_CA_list(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v3 = int32(0)
	if l0 == v3 {
		v27 = v3
		return v27
	} else {
		if l1 == int32(0) {
			v27 = v3
			return v27
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
			if v8 == int32(0) {
				v12 = F_wolfSSL_Malloc(m, int32(24))
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					if v12 == int32(0) {
						v29 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4))) = v29
						return v29
					} else {
						v18, v18__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v12, int32(0), v18, v18__h)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(38654705664)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4))) = v12
						v24 = v12
						v25 = F_add_to_ca_names_list(m, v24, l1)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							v27 = v25
							return v27
						}
					}
				}
			} else {
				v24 = v8
				v25 = F_add_to_ca_names_list(m, v24, l1)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v27 = v25
					return v27
				}
			}
		}
	}
}
func F_wolfSSL_connect_TLSv13(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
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
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v306 int32
	_ = v306
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v9&int32(768) != int32(256) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v14 = int32(-344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v14
	F_WOLFSSL_ERROR_LINE(m, v14, int32(8815638), int32(13665), int32(8707437), int32(0))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = F_ReinitSSL(m, l0, v27, int32(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L7
	} else {
		goto L11
	}
L7:
	;
	return int32(0)
L8:
	;
	return int32(-1)
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v43
	F_WOLFSSL_ERROR_LINE(m, v43, int32(8815638), int32(13756), int32(8707437), int32(0))
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L7
	} else {
		goto L97
	}
L10:
	;
	return v296
L11:
	;
	if v29 != 0 {
		v296 = v29
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	switch v32 {
	case 0, 2:
		v39 = int32(1)
		goto L13
	default:
		goto L14
	}
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v40 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v39 = base.B2i32(base.Ui32((v32-int32(4))&int32(255)) < base.Ui32(int32(5)))
	goto L13
L15:
	;
	v58 = F_RetrySendAlert(m, l0)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L22
	}
L16:
	;
	v43 = F_SendBuffered(m, l0)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	if v43 != 0 {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
	if v45 != 0 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))))
	if v46|(v39^int32(1)) != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	v52 = v50 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v52)
	F_FreeAsyncCtx(m, l0, int32(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	goto L15
L22:
	;
	if v58 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v58
	F_WOLFSSL_ERROR_LINE(m, v58, int32(8815638), int32(13764), int32(8707437), int32(0))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L7
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v69 = int32(-1)
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	switch v70 {
	case 0:
		goto L36
	case 1:
		goto L35
	case 2:
		goto L37
	case 3:
		goto L33
	case 4:
		goto L32
	case 5:
		goto L31
	case 6:
		goto L30
	case 7:
		goto L29
	case 8:
		goto L28
	case 9:
		goto L27
	default:
		v296 = v69
		goto L10
	}
L26:
	;
	return int32(-1)
L27:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v270 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L28:
	;
	v252 = F_SendTls13Finished(m, l0)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L7
	} else {
		goto L83
	}
L29:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v224&int32(32768) != 0 {
		goto L77
	} else {
		goto L78
	}
L30:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 810, 1))))
	if v191&int32(32) == int32(0) {
		v296 = v69
		goto L10
	} else {
		goto L70
	}
L31:
	;
	v185 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v185)
	goto L30
L32:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v174&int32(2) == int32(0) {
		goto L31
	} else {
		goto L69
	}
L33:
	;
	goto L63
L34:
	;
	if v122&int32(255) != int32(2) {
		goto L57
	} else {
		goto L58
	}
L35:
	;
	goto L44
L36:
	;
	v72 = F_SendTls13ClientHello(m, l0)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L7
	} else {
		goto L38
	}
L37:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	v122 = v71
	goto L34
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v72
	if v72 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	F_WOLFSSL_ERROR_LINE(m, v72, int32(8815638), int32(13785), int32(8707437), int32(0))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L7
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v83 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v83)
	goto L35
L42:
	;
	return int32(-1)
L43:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v104&int32(2097152) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L44:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v90 != 0 {
		goto L43
	} else {
		goto L46
	}
L45:
	;
	F_WOLFSSL_ERROR_LINE(m, v91, int32(8815638), int32(13815), int32(8707437), int32(0))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L7
	} else {
		goto L49
	}
L46:
	;
	v91 = F_ProcessReply(m, l0)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L7
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v91
	if int32(0) <= v91 {
		goto L44
	} else {
		goto L48
	}
L48:
	;
	goto L45
L49:
	;
	return int32(-1)
L50:
	;
	if v104&int32(16384) == int32(0) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	v118 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v118)
	v122 = v90
	goto L34
L53:
	;
	return int32(-326)
L54:
	;
	goto L55
L55:
	;
	v115 = F_wolfSSL_connect(m, l0)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L7
	} else {
		goto L56
	}
L56:
	;
	return v115
L57:
	;
	v142 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v142)
	goto L33
L58:
	;
	v128 = F_SendTls13ClientHello(m, l0)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L7
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v128
	if v128 == int32(0) {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	F_WOLFSSL_ERROR_LINE(m, v128, int32(8815638), int32(13859), int32(8707437), int32(0))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L7
	} else {
		goto L61
	}
L61:
	;
	return int32(-1)
L62:
	;
	v168 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v168)
	goto L32
L63:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v152) {
		goto L62
	} else {
		goto L65
	}
L64:
	;
	F_WOLFSSL_ERROR_LINE(m, v155, int32(8815638), int32(13880), int32(8707437), int32(0))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L7
	} else {
		goto L68
	}
L65:
	;
	v155 = F_ProcessReply(m, l0)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L7
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v155
	if int32(0) <= v155 {
		goto L63
	} else {
		goto L67
	}
L67:
	;
	goto L64
L68:
	;
	return int32(-1)
L69:
	;
	return int32(1)
L70:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v196&int32(32768) != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v218 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v218)
	goto L29
L72:
	;
	if v196&int32(12) == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v203 = F_SendTls13Certificate(m, l0)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L7
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v203
	if v203 == int32(0) {
		goto L71
	} else {
		goto L75
	}
L75:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v208, int32(8815638), int32(13944), int32(8707437), int32(0))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L7
	} else {
		goto L76
	}
L76:
	;
	return int32(-1)
L77:
	;
	v246 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v246)
	goto L28
L78:
	;
	if v224&int32(12) == int32(0) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v231 = F_SendTls13CertificateVerify(m, l0)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L7
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v231
	if v231 == int32(0) {
		goto L77
	} else {
		goto L81
	}
L81:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v236, int32(8815638), int32(13964), int32(8707437), int32(0))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L7
	} else {
		goto L82
	}
L82:
	;
	return int32(-1)
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v252
	if v252 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	F_WOLFSSL_ERROR_LINE(m, v255, int32(8815638), int32(13978), int32(8707437), int32(0))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L7
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v264 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))) = uint8(v264)
	goto L27
L87:
	;
	return int32(-1)
L88:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 810, 1))))
	if v282&int32(4) == int32(0) {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v274 = m.T0[v270].(func(*base.Module, int32, int32) int32)(m, l0, v273)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L7
	} else {
		goto L90
	}
L90:
	;
	if int32(0) <= v274 {
		goto L88
	} else {
		goto L91
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v274
	return int32(-1)
L92:
	;
	F_FreeHandshakeResources(m, l0)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L7
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v289 = int32(1)
	F_FreeAsyncCtx(m, l0, v289)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L7
	} else {
		goto L96
	}
L95:
	;
	goto L94
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
	v296 = v289
	goto L10
L97:
	;
	return int32(-1)
}
func F_wolfSSL_connect_cert(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v7 | int32(512)
		v11 = F_wolfSSL_connect(m, l0)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v15 & int32(-513)
			return v11
		}
	}
}
func F_wolfSSL_get_ciphersuite_info(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v221 int32
	_ = v221
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v660 int32
	_ = v660
	var v876 int32
	_ = v876
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1315 int32
	_ = v1315
	var v1469 int32
	_ = v1469
	var v1540 int32
	_ = v1540
	var v1547 int32
	_ = v1547
	switch l1 - int32(192) {
	case 0:
		switch l2 - int32(3) {
		case 0:
			v221 = int32(0)
		case 1:
			v221 = int32(0)
		case 2:
			v221 = int32(0)
		case 3:
			v221 = int32(0)
		default:
			v221 = int32(0)
		case 5:
			v221 = int32(0)
		case 6:
			v221 = int32(0)
		case 7:
			v221 = int32(0)
		case 10:
			v221 = int32(0)
		case 11:
			v221 = int32(0)
		case 12:
			v221 = int32(0)
		case 15:
			v221 = int32(1)
		case 16:
			v221 = int32(1)
		case 17:
			v221 = int32(1)
		case 32, 33:
			v221 = int32(0)
		case 34, 35:
			v221 = int32(0)
		case 36, 37:
			v221 = int32(1)
		case 38, 39:
			v221 = int32(0)
		case 40:
			v221 = int32(0)
		case 41:
			v221 = int32(0)
		case 42:
			v221 = int32(0)
		case 43:
			v221 = int32(0)
		case 44:
			v221 = int32(1)
		case 45:
			v221 = int32(1)
		case 46:
			v221 = int32(104)
		case 47:
			v221 = int32(104)
		case 52:
			v221 = int32(0)
		case 55:
			v221 = int32(0)
		case 169, 171, 172:
			v221 = int32(0)
		}
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		v221 = int32(0)
	case 12:
		switch l2 - int32(168) {
		case 0:
			v221 = int32(1)
		case 1:
			v221 = int32(0)
		case 2:
			v221 = int32(67)
		case 3:
			v221 = int32(0)
		case 4:
			v221 = int32(0)
		case 5:
			v221 = int32(82)
		default:
			switch l2 - int32(19) {
			case 0:
				v221 = int32(1)
			case 1:
				v221 = int32(0)
			case 2:
				v221 = int32(67)
			default:
				v221 = int32(0)
			}
		}
	case 16:
		if l2 != int32(1) {
			v221 = int32(0)
		} else {
			v221 = int32(0)
		}
	default:
		switch l1 {
		case 0:
			switch l2 - int32(1) {
			case 0, 1, 58:
				v221 = int32(1)
			default:
				v221 = int32(0)
			case 9:
				v221 = int32(1)
			case 21:
				v221 = int32(35)
			case 46:
				v221 = int32(1)
			case 50:
				v221 = int32(1)
			case 52:
				v221 = int32(1)
			case 56:
				v221 = int32(1)
			case 59:
				v221 = int32(1)
			case 60:
				v221 = int32(1)
			case 102:
				v221 = int32(1)
			case 106:
				v221 = int32(1)
			case 155, 156:
				v221 = int32(1)
			case 157, 158:
				v221 = int32(67)
			}
		default:
			v221 = int32(0)
		case 19:
			v221 = int32(0) & base.B2i32(base.Ui32((l2-int32(1))&int32(255)) < base.Ui32(int32(5)))
		}
	}
	if v221&int32(1) == int32(0) {
		switch l1 - int32(192) {
		case 0:
			switch l2 - int32(3) {
			case 0:
				v439 = int32(0)
			case 1:
				v439 = int32(0)
			case 2:
				v439 = int32(0)
			case 3:
				v439 = int32(0)
			default:
				v439 = int32(0)
			case 5:
				v439 = int32(0)
			case 6:
				v439 = int32(0)
			case 7:
				v439 = int32(0)
			case 10:
				v439 = int32(1)
			case 11:
				v439 = int32(1)
			case 12:
				v439 = int32(1)
			case 15:
				v439 = int32(0)
			case 16:
				v439 = int32(0)
			case 17:
				v439 = int32(0)
			case 32, 33:
				v439 = int32(0)
			case 34, 35:
				v439 = int32(0)
			case 36, 37:
				v439 = int32(0)
			case 38, 39:
				v439 = int32(1)
			case 40:
				v439 = int32(0)
			case 41:
				v439 = int32(0)
			case 42:
				v439 = int32(0)
			case 43:
				v439 = int32(0)
			case 44:
				v439 = int32(0)
			case 45:
				v439 = int32(0)
			case 46:
				v439 = int32(3)
			case 47:
				v439 = int32(3)
			case 52:
				v439 = int32(0)
			case 55:
				v439 = int32(0)
			case 169, 171, 172:
				v439 = int32(0)
			}
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
			v439 = int32(0)
		case 12:
			switch l2 - int32(168) {
			case 0:
				v439 = int32(0)
			case 1:
				v439 = int32(0)
			case 2:
				v439 = int32(2)
			case 3:
				v439 = int32(0)
			case 4:
				v439 = int32(0)
			case 5:
				v439 = int32(2)
			default:
				switch l2 - int32(19) {
				case 0:
					v439 = int32(0)
				case 1:
					v439 = int32(0)
				case 2:
					v439 = int32(2)
				default:
					v439 = int32(0)
				}
			}
		case 16:
			if l2 != int32(1) {
				v439 = int32(0)
			} else {
				v439 = int32(0)
			}
		default:
			switch l1 {
			case 0:
				switch l2 - int32(1) {
				case 0, 1, 58:
					v439 = int32(0)
				default:
					v439 = int32(0)
				case 9:
					v439 = int32(0)
				case 21:
					v439 = int32(1)
				case 46:
					v439 = int32(0)
				case 50:
					v439 = int32(0)
				case 52:
					v439 = int32(0)
				case 56:
					v439 = int32(0)
				case 59:
					v439 = int32(0)
				case 60:
					v439 = int32(0)
				case 102:
					v439 = int32(0)
				case 106:
					v439 = int32(0)
				case 155, 156:
					v439 = int32(0)
				case 157, 158:
					v439 = int32(2)
				}
			default:
				v439 = int32(0)
			case 19:
				v439 = int32(0) & base.B2i32(base.Ui32((l2-int32(1))&int32(255)) < base.Ui32(int32(5)))
			}
		}
		v444 = base.B2i32(v439&int32(1) != int32(0))
	} else {
		v444 = int32(1)
	}
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	switch l1 - int32(192) {
	case 0:
		switch l2 - int32(3) {
		case 0:
			v660 = int32(0)
		case 1:
			v660 = int32(0)
		case 2:
			v660 = int32(0)
		case 3:
			v660 = int32(1)
		default:
			v660 = int32(0)
		case 5:
			v660 = int32(1)
		case 6:
			v660 = int32(1)
		case 7:
			v660 = int32(1)
		case 10:
			v660 = int32(0)
		case 11:
			v660 = int32(0)
		case 12:
			v660 = int32(0)
		case 15:
			v660 = int32(0)
		case 16:
			v660 = int32(0)
		case 17:
			v660 = int32(0)
		case 32, 33:
			v660 = int32(1)
		case 34, 35:
			v660 = int32(1)
		case 36, 37:
			v660 = int32(0)
		case 38, 39:
			v660 = int32(0)
		case 40:
			v660 = int32(1)
		case 41:
			v660 = int32(1)
		case 42:
			v660 = int32(0)
		case 43:
			v660 = int32(0)
		case 44:
			v660 = int32(0)
		case 45:
			v660 = int32(0)
		case 46:
			v660 = int32(26)
		case 47:
			v660 = int32(26)
		case 52:
			v660 = int32(0)
		case 55:
			v660 = int32(0)
		case 169, 171, 172:
			v660 = int32(1)
		}
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		v660 = int32(0)
	case 12:
		switch l2 - int32(168) {
		case 0:
			v660 = int32(0)
		case 1:
			v660 = int32(1)
		case 2:
			v660 = int32(16)
		case 3:
			v660 = int32(0)
		case 4:
			v660 = int32(0)
		case 5:
			v660 = int32(20)
		default:
			switch l2 - int32(19) {
			case 0:
				v660 = int32(0)
			case 1:
				v660 = int32(1)
			case 2:
				v660 = int32(16)
			default:
				v660 = int32(0)
			}
		}
	case 16:
		if l2 != int32(1) {
			v660 = int32(0)
		} else {
			v660 = int32(0)
		}
	default:
		switch l1 {
		case 0:
			switch l2 - int32(1) {
			case 0, 1, 58:
				v660 = int32(0)
			default:
				v660 = int32(0)
			case 9:
				v660 = int32(0)
			case 21:
				v660 = int32(8)
			case 46:
				v660 = int32(0)
			case 50:
				v660 = int32(0)
			case 52:
				v660 = int32(0)
			case 56:
				v660 = int32(0)
			case 59:
				v660 = int32(0)
			case 60:
				v660 = int32(0)
			case 102:
				v660 = int32(0)
			case 106:
				v660 = int32(0)
			case 155, 156:
				v660 = int32(0)
			case 157, 158:
				v660 = int32(16)
			}
		default:
			v660 = int32(0)
		case 19:
			v660 = int32(0) & base.B2i32(base.Ui32((l2-int32(1))&int32(255)) < base.Ui32(int32(5)))
		}
	}
	if v660&int32(1) != 0 {
		v1101 = int32(2)
	} else {
		switch l1 - int32(192) {
		case 0:
			switch l2 - int32(3) {
			case 0:
				v876 = int32(1)
			case 1:
				v876 = int32(1)
			case 2:
				v876 = int32(1)
			case 3:
				v876 = int32(0)
			default:
				v876 = int32(0)
			case 5:
				v876 = int32(0)
			case 6:
				v876 = int32(0)
			case 7:
				v876 = int32(0)
			case 10:
				v876 = int32(1)
			case 11:
				v876 = int32(1)
			case 12:
				v876 = int32(1)
			case 15:
				v876 = int32(0)
			case 16:
				v876 = int32(0)
			case 17:
				v876 = int32(0)
			case 32, 33:
				v876 = int32(0)
			case 34, 35:
				v876 = int32(1)
			case 36, 37:
				v876 = int32(0)
			case 38, 39:
				v876 = int32(1)
			case 40:
				v876 = int32(0)
			case 41:
				v876 = int32(0)
			case 42:
				v876 = int32(1)
			case 43:
				v876 = int32(1)
			case 44:
				v876 = int32(0)
			case 45:
				v876 = int32(0)
			case 46:
				v876 = int32(13)
			case 47:
				v876 = int32(13)
			case 52:
				v876 = int32(0)
			case 55:
				v876 = int32(0)
			case 169, 171, 172:
				v876 = int32(0)
			}
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
			v876 = int32(0)
		case 12:
			switch l2 - int32(168) {
			case 0:
				v876 = int32(0)
			case 1:
				v876 = int32(0)
			case 2:
				v876 = int32(8)
			case 3:
				v876 = int32(0)
			case 4:
				v876 = int32(0)
			case 5:
				v876 = int32(10)
			default:
				switch l2 - int32(19) {
				case 0:
					v876 = int32(0)
				case 1:
					v876 = int32(0)
				case 2:
					v876 = int32(8)
				default:
					v876 = int32(0)
				}
			}
		case 16:
			if l2 != int32(1) {
				v876 = int32(0)
			} else {
				v876 = int32(0)
			}
		default:
			switch l1 {
			case 0:
				switch l2 - int32(1) {
				case 0, 1, 58:
					v876 = int32(0)
				default:
					v876 = int32(0)
				case 9:
					v876 = int32(0)
				case 21:
					v876 = int32(4)
				case 46:
					v876 = int32(0)
				case 50:
					v876 = int32(0)
				case 52:
					v876 = int32(0)
				case 56:
					v876 = int32(0)
				case 59:
					v876 = int32(0)
				case 60:
					v876 = int32(0)
				case 102:
					v876 = int32(0)
				case 106:
					v876 = int32(0)
				case 155, 156:
					v876 = int32(0)
				case 157, 158:
					v876 = int32(8)
				}
			default:
				v876 = int32(0)
			case 19:
				v876 = int32(0) & base.B2i32(base.Ui32((l2-int32(1))&int32(255)) < base.Ui32(int32(5)))
			}
		}
		if v876&int32(1) == int32(0) {
			v1101 = int32(0)
		} else {
			switch l1 - int32(192) {
			case 0:
				switch l2 - int32(3) {
				case 0:
					v1097 = int32(0)
				case 1:
					v1097 = int32(0)
				case 2:
					v1097 = int32(0)
				case 3:
					v1097 = int32(0)
				default:
					v1097 = int32(0)
				case 5:
					v1097 = int32(0)
				case 6:
					v1097 = int32(0)
				case 7:
					v1097 = int32(0)
				case 10:
					v1097 = int32(1)
				case 11:
					v1097 = int32(1)
				case 12:
					v1097 = int32(1)
				case 15:
					v1097 = int32(0)
				case 16:
					v1097 = int32(0)
				case 17:
					v1097 = int32(0)
				case 32, 33:
					v1097 = int32(0)
				case 34, 35:
					v1097 = int32(0)
				case 36, 37:
					v1097 = int32(0)
				case 38, 39:
					v1097 = int32(1)
				case 40:
					v1097 = int32(0)
				case 41:
					v1097 = int32(0)
				case 42:
					v1097 = int32(0)
				case 43:
					v1097 = int32(0)
				case 44:
					v1097 = int32(0)
				case 45:
					v1097 = int32(0)
				case 46:
					v1097 = int32(3)
				case 47:
					v1097 = int32(3)
				case 52:
					v1097 = int32(0)
				case 55:
					v1097 = int32(0)
				case 169, 171, 172:
					v1097 = int32(0)
				}
			case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
				v1097 = int32(0)
			case 12:
				switch l2 - int32(168) {
				case 0:
					v1097 = int32(0)
				case 1:
					v1097 = int32(0)
				case 2:
					v1097 = int32(2)
				case 3:
					v1097 = int32(0)
				case 4:
					v1097 = int32(0)
				case 5:
					v1097 = int32(2)
				default:
					switch l2 - int32(19) {
					case 0:
						v1097 = int32(0)
					case 1:
						v1097 = int32(0)
					case 2:
						v1097 = int32(2)
					default:
						v1097 = int32(0)
					}
				}
			case 16:
				if l2 != int32(1) {
					v1097 = int32(0)
				} else {
					v1097 = int32(0)
				}
			default:
				switch l1 {
				case 0:
					switch l2 - int32(1) {
					case 0, 1, 58:
						v1097 = int32(0)
					default:
						v1097 = int32(0)
					case 9:
						v1097 = int32(0)
					case 21:
						v1097 = int32(1)
					case 46:
						v1097 = int32(0)
					case 50:
						v1097 = int32(0)
					case 52:
						v1097 = int32(0)
					case 56:
						v1097 = int32(0)
					case 59:
						v1097 = int32(0)
					case 60:
						v1097 = int32(0)
					case 102:
						v1097 = int32(0)
					case 106:
						v1097 = int32(0)
					case 155, 156:
						v1097 = int32(0)
					case 157, 158:
						v1097 = int32(2)
					}
				default:
					v1097 = int32(0)
				case 19:
					v1097 = int32(0) & base.B2i32(base.Ui32((l2-int32(1))&int32(255)) < base.Ui32(int32(5)))
				}
			}
			if v1097&int32(1) != 0 {
				v1100 = int32(0)
			} else {
				v1100 = int32(2)
			}
			v1101 = v1100
		}
	}
	switch l1 - int32(192) {
	case 0:
		switch l2 - int32(3) {
		case 0:
			v1315 = int32(1)
		case 1:
			v1315 = int32(1)
		case 2:
			v1315 = int32(1)
		case 3:
			v1315 = int32(0)
		default:
			v1315 = int32(0)
		case 5:
			v1315 = int32(0)
		case 6:
			v1315 = int32(0)
		case 7:
			v1315 = int32(0)
		case 10:
			v1315 = int32(1)
		case 11:
			v1315 = int32(1)
		case 12:
			v1315 = int32(1)
		case 15:
			v1315 = int32(0)
		case 16:
			v1315 = int32(0)
		case 17:
			v1315 = int32(0)
		case 32, 33:
			v1315 = int32(0)
		case 34, 35:
			v1315 = int32(1)
		case 36, 37:
			v1315 = int32(0)
		case 38, 39:
			v1315 = int32(1)
		case 40:
			v1315 = int32(0)
		case 41:
			v1315 = int32(0)
		case 42:
			v1315 = int32(1)
		case 43:
			v1315 = int32(1)
		case 44:
			v1315 = int32(0)
		case 45:
			v1315 = int32(0)
		case 46:
			v1315 = int32(13)
		case 47:
			v1315 = int32(13)
		case 52:
			v1315 = int32(0)
		case 55:
			v1315 = int32(0)
		case 169, 171, 172:
			v1315 = int32(0)
		}
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		v1315 = int32(0)
	case 12:
		switch l2 - int32(168) {
		case 0:
			v1315 = int32(0)
		case 1:
			v1315 = int32(0)
		case 2:
			v1315 = int32(8)
		case 3:
			v1315 = int32(0)
		case 4:
			v1315 = int32(0)
		case 5:
			v1315 = int32(10)
		default:
			switch l2 - int32(19) {
			case 0:
				v1315 = int32(0)
			case 1:
				v1315 = int32(0)
			case 2:
				v1315 = int32(8)
			default:
				v1315 = int32(0)
			}
		}
	case 16:
		if l2 != int32(1) {
			v1315 = int32(0)
		} else {
			v1315 = int32(0)
		}
	default:
		switch l1 {
		case 0:
			switch l2 - int32(1) {
			case 0, 1, 58:
				v1315 = int32(0)
			default:
				v1315 = int32(0)
			case 9:
				v1315 = int32(0)
			case 21:
				v1315 = int32(4)
			case 46:
				v1315 = int32(0)
			case 50:
				v1315 = int32(0)
			case 52:
				v1315 = int32(0)
			case 56:
				v1315 = int32(0)
			case 59:
				v1315 = int32(0)
			case 60:
				v1315 = int32(0)
			case 102:
				v1315 = int32(0)
			case 106:
				v1315 = int32(0)
			case 155, 156:
				v1315 = int32(0)
			case 157, 158:
				v1315 = int32(8)
			}
		default:
			v1315 = int32(0)
		case 19:
			v1315 = int32(0) & base.B2i32(base.Ui32((l2-int32(1))&int32(255)) < base.Ui32(int32(5)))
		}
	}
	switch l1 - int32(192) {
	case 0:
		switch l2 - int32(3) {
		case 0:
			v1540 = int32(0)
		case 1:
			v1540 = int32(0)
		case 2:
			v1540 = int32(0)
		case 3:
			v1540 = int32(0)
		default:
			v1540 = int32(0)
		case 5:
			v1540 = int32(0)
		case 6:
			v1540 = int32(0)
		case 7:
			v1540 = int32(0)
		case 10:
			v1540 = int32(0)
		case 11:
			v1540 = int32(0)
		case 12:
			v1540 = int32(0)
		case 15:
			v1540 = int32(0)
		case 16:
			v1540 = int32(0)
		case 17:
			v1540 = int32(0)
		case 32, 33:
			v1540 = int32(0)
		case 34, 35:
			v1540 = int32(0)
		case 36, 37:
			v1540 = int32(0)
		case 38, 39:
			v1540 = int32(0)
		case 40:
			v1540 = int32(0)
		case 41:
			v1540 = int32(0)
		case 42:
			v1540 = int32(0)
		case 43:
			v1540 = int32(0)
		case 44:
			v1540 = int32(0)
		case 45:
			v1540 = int32(0)
		case 46:
			v1540 = int32(6)
		case 47:
			v1540 = int32(6)
		case 52:
			v1540 = int32(1)
		case 55:
			v1540 = int32(1)
		case 169, 171, 172:
			v1540 = int32(0)
		}
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		v1540 = int32(0)
	case 12:
		switch l2 - int32(168) {
		case 0:
			v1540 = int32(0)
		case 1:
			v1540 = int32(0)
		case 2:
			v1540 = int32(4)
		case 3:
			v1540 = int32(1)
		case 4:
			v1540 = int32(1)
		case 5:
			v1540 = int32(5)
		default:
			switch l2 - int32(19) {
			case 0:
				v1540 = int32(0)
			case 1:
				v1540 = int32(0)
			case 2:
				v1540 = int32(4)
			default:
				v1540 = int32(0)
			}
		}
	case 16:
		v1469 = int32(1)
		if l2 != v1469 {
			v1540 = int32(0)
		} else {
			v1540 = v1469
		}
	default:
		switch l1 {
		case 0:
			switch l2 - int32(1) {
			case 0, 1, 58:
				v1540 = int32(0)
			default:
				v1540 = int32(0)
			case 9:
				v1540 = int32(0)
			case 21:
				v1540 = int32(2)
			case 46:
				v1540 = int32(0)
			case 50:
				v1540 = int32(0)
			case 52:
				v1540 = int32(0)
			case 56:
				v1540 = int32(0)
			case 59:
				v1540 = int32(0)
			case 60:
				v1540 = int32(0)
			case 102:
				v1540 = int32(0)
			case 106:
				v1540 = int32(0)
			case 155, 156:
				v1540 = int32(0)
			case 157, 158:
				v1540 = int32(4)
			}
		default:
			v1540 = int32(0)
		case 19:
			v1540 = int32(0) & base.B2i32(base.Ui32((l2-int32(1))&int32(255)) < base.Ui32(int32(5)))
		}
	}
	v1547 = v1315&int32(1)<<(uint(int32(2))%32)&int32(4) | (v1101 | (v445&int32(240) | v444)) | v1540&int32(1)<<(uint(int32(3))%32)&int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v1547)
	return
}
func F_wolfSSL_get_client_random(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	v4 = int32(0)
	if l2 == v4 {
		return int32(32)
	} else {
		if l0 == int32(0) {
			v26 = v4
		} else {
			if l1 == int32(0) {
				v26 = v4
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v13 == int32(0) {
					v26 = v4
				} else {
					v16 = int32(32)
					if base.Ui32(v16) <= base.Ui32(l2) {
						v19 = v16
					} else {
						v19 = l2
					}
					if v19 == int32(0) {
						v26 = v19
					} else {
						base.MemoryCopy(m, l1, v13+int32(20), v19)
						v26 = v19
					}
				}
			}
		}
		return v26
	}
}
func F_wolfSSL_get_signature_nid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v3 = int32(0)
	if l0 == v3 {
		v19 = v3
	} else {
		if l1 == int32(0) {
			v19 = v3
		} else {
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
			if base.Ui32(int32(9)) < base.Ui32(v8) {
				v19 = v3
			} else {
				v11 = int32(1)
				v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8<<(uint(v11)%32)+int32(15930760))), 0, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v16
				v19 = v11
			}
		}
	}
	return v19
}
func F_wolfSSL_get_verify_depth(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 846, 1))))
		return v6
	}
}
func F_wolfSSL_o2i_ECPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	v4 = int32(0)
	if l0 == v4 {
		v36 = v4
		return v36
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v10 == int32(0) {
			v36 = v4
			return v36
		} else {
			if l1 == int32(0) {
				v36 = v4
				return v36
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				if v15 == int32(0) {
					v36 = v4
					return v36
				} else {
					if l2 <= int32(0) {
						v36 = v4
						return v36
					} else {
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v20 == int32(0) {
							v36 = v4
							return v36
						} else {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
							if v23 == int32(0) {
								v36 = v4
								return v36
							} else {
								v26 = F_wolfSSL_ECPoint_d2i(m, v20, l2, v15, v23)
								mBase = m.M
								v29 = m.ExcPending
								if v29 != 0 {
									return int32(0)
								} else {
									if v26 == int32(0) {
										v36 = v4
									} else {
										v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v32 + l2
										v36 = v10
									}
									return v36
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_set1_groups_list(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v3 = int32(0)
	if l0 == v3 {
		v14 = v3
		return v14
	} else {
		if l1 == int32(0) {
			v14 = v3
			return v14
		} else {
			v8 = int32(0)
			v10 = F_set_curves_list(m, l0, v8, l1, v8)
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = v10
				return v14
			}
		}
	}
}
func F_wolfSSL_set_id_callback(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998000, 0, 4))) = l0
	return
}
func F_wolfSSL_set_options(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v488 int32
	_ = v488
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v604 int32
	_ = v604
	var v609 int32
	_ = v609
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v697 int32
	_ = v697
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v820 int32
	_ = v820
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v837 int32
	_ = v837
	var v841 int32
	_ = v841
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v853 int32
	_ = v853
	var v857 int32
	_ = v857
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v881 int32
	_ = v881
	var v885 int32
	_ = v885
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v906 int32
	_ = v906
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v934 int32
	_ = v934
	var v938 int32
	_ = v938
	var v942 int32
	_ = v942
	var v946 int32
	_ = v946
	var v954 int32
	_ = v954
	var v965 int32
	_ = v965
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v991 int32
	_ = v991
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1025 int32
	_ = v1025
	var v1053 int32
	_ = v1053
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1062 int32
	_ = v1062
	var v1066 int32
	_ = v1066
	var v1073 int32
	_ = v1073
	var v1078 int32
	_ = v1078
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1098 int32
	_ = v1098
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1112 int32
	_ = v1112
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1123 int32
	_ = v1123
	var v1127 int32
	_ = v1127
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1152 int32
	_ = v1152
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1161 int32
	_ = v1161
	var v1166 int32
	_ = v1166
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1181 int32
	_ = v1181
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1190 int32
	_ = v1190
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1200 int32
	_ = v1200
	var v1204 int32
	_ = v1204
	var v1206 int32
	_ = v1206
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1228 int32
	_ = v1228
	var v1232 int32
	_ = v1232
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1255 int32
	_ = v1255
	var v1262 int32
	_ = v1262
	var v1266 int32
	_ = v1266
	var v1270 int32
	_ = v1270
	var v1274 int32
	_ = v1274
	var v1278 int32
	_ = v1278
	var v1281 int32
	_ = v1281
	var v1285 int32
	_ = v1285
	var v1289 int32
	_ = v1289
	var v1298 int32
	_ = v1298
	var v1302 int32
	_ = v1302
	var v1306 int32
	_ = v1306
	var v1310 int32
	_ = v1310
	var v1314 int32
	_ = v1314
	var v1318 int32
	_ = v1318
	var v1322 int32
	_ = v1322
	var v1326 int32
	_ = v1326
	var v1328 int32
	_ = v1328
	var v1330 int32
	_ = v1330
	var v1333 int32
	_ = v1333
	var v1337 int32
	_ = v1337
	var v1341 int32
	_ = v1341
	var v1350 int32
	_ = v1350
	var v1354 int32
	_ = v1354
	var v1358 int32
	_ = v1358
	var v1362 int32
	_ = v1362
	var v1366 int32
	_ = v1366
	var v1370 int32
	_ = v1370
	var v1375 int32
	_ = v1375
	var v1379 int32
	_ = v1379
	var v1382 int32
	_ = v1382
	var v1390 int32
	_ = v1390
	var v1394 int32
	_ = v1394
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1411 int32
	_ = v1411
	var v1415 int32
	_ = v1415
	var v1423 int32
	_ = v1423
	var v1434 int32
	_ = v1434
	var v1438 int32
	_ = v1438
	var v1440 int32
	_ = v1440
	var v1441 int32
	_ = v1441
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1460 int32
	_ = v1460
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1487 int32
	_ = v1487
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1493 int32
	_ = v1493
	var v1502 int32
	_ = v1502
	var v1504 int32
	_ = v1504
	var v1506 int32
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1510 int32
	_ = v1510
	var v1515 int32
	_ = v1515
	var v1518 int32
	_ = v1518
	var v1521 int32
	_ = v1521
	var v1530 int32
	_ = v1530
	var v1534 int32
	_ = v1534
	var v1537 int32
	_ = v1537
	var v1541 int32
	_ = v1541
	var v1544 int32
	_ = v1544
	var v1550 int32
	_ = v1550
	var v1560 int32
	_ = v1560
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1567 int32
	_ = v1567
	var v1570 int32
	_ = v1570
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1582 int32
	_ = v1582
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1593 int32
	_ = v1593
	var v1595 int32
	_ = v1595
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1608 int32
	_ = v1608
	var v1615 int32
	_ = v1615
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1626 int32
	_ = v1626
	var v1630 int32
	_ = v1630
	var v1632 int32
	_ = v1632
	var v1634 int32
	_ = v1634
	var v1636 int32
	_ = v1636
	var v1638 int32
	_ = v1638
	var v1651 int32
	_ = v1651
	var v1654 int32
	_ = v1654
	var v1658 int32
	_ = v1658
	var v1661 int32
	_ = v1661
	var v1664 int32
	_ = v1664
	var v1667 int32
	_ = v1667
	var v1669 int32
	_ = v1669
	var v1672 int32
	_ = v1672
	var v1676 int32
	_ = v1676
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1692 int32
	_ = v1692
	var v1693 int32
	_ = v1693
	var v1697 int32
	_ = v1697
	var v1711 int32
	_ = v1711
	var v1721 int32
	_ = v1721
	var v1722 int32
	_ = v1722
	var v1738 int32
	_ = v1738
	var v1741 int32
	_ = v1741
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(368)
	m.G0 = v15
	if l0 == v3 {
		v1741 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(368)
	return v1741
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	v20 = v19 | l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v20
	if v20&int32(536870912) == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if v20&int32(134217728) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v26 != int32(4) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v29 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v29)
	goto L3
L6:
	;
	if v20&int32(67108864) == int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v35 != int32(3) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v38 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v38)
	goto L6
L9:
	;
	if v20&int32(8192) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v44 != int32(2) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v47 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v47)
	goto L9
L12:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v59 = int32(768)
	if v58&v59 == v59 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v53 != int32(1) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v56 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v56)
	goto L12
L15:
	;
	v1738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	v1741 = v1738
	goto L1
L16:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v64 = F_AllocateSuites(m, l0)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	if v64 != 0 {
		v1741 = v3
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 348, 1))))
	if v69&int32(1) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v75 = l0 + int32(494)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v80 = int32(base.Ui32(v76)>>(uint(int32(8))%32)) & int32(3)
	if v80 == int32(1) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v1015 = v15 + int32(18)
	v1016 = int32(0)
	base.MemoryFill(m, v1015, v1016, int32(350))
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v1020 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 2))) = uint16(v1020)
	v1025 = v15 + int32(16)
	if v1015 == v1016 {
		goto L247
	} else {
		goto L248
	}
L23:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 2))) = uint16(v84)
	v87 = v15 + int32(12)
	v88 = int32(1)
	v92 = int32(base.Ui32(v76) >> (uint(int32(31)) % 32))
	v96 = int32(base.Ui32(v76)>>(uint(int32(29))%32)) & v88
	if v68 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L25
L25:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v548 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 14, 2))) = uint16(v548)
	v551 = v15 + int32(14)
	v552 = int32(1)
	v557 = int32(base.Ui32(v76)>>(uint(int32(30))%32)) & v552
	v559 = int32(base.Ui32(v76) >> (uint(int32(31)) % 32))
	v563 = int32(base.Ui32(v76)>>(uint(int32(29))%32)) & v552
	if v68 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L26:
	;
	goto L15
L27:
	;
	goto L26
L28:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 348, 1))))
	if v118&int32(1) != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	v122 = int32(3)
	v123 = base.B2i32(v121 == v122)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 1, 1))))
	v127 = v123 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v124))
	if base.B2i32(base.Ui32(v122) < base.Ui32(v124))&v123 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v154 = int32(0)
	v163 = base.B2i32(v96 != v154) & v127
	if v163 == v154 {
		v182 = v153
		v185 = v154
		goto L37
	} else {
		goto L38
	}
L31:
	;
	v131 = int32(531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 2))) = uint16(v131)
	goto L34
L32:
	;
	goto L33
L33:
	;
	v151 = int32(1)
	v153 = int32(0)
	goto L30
L34:
	;
	v138 = int32(275)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 6, 2))) = uint16(v138)
	goto L36
L36:
	;
	v143 = int32(787)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(8))), 0, 2))) = uint16(v143)
	v151 = int32(1)
	v153 = int32(6)
	goto L30
L37:
	;
	v186 = int32(0)
	v188 = int32(1) & (base.B2i32(v83&v88 == v154) | int32(1))
	v192 = (v188 | base.B2i32(v92 != v186)) & v127
	if v192 == v186 {
		v208 = v182
		v210 = v154
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v167 = v68 + int32(4)
	v169 = int32(11456)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v153)), 0, 2))) = uint16(v169)
	v172 = v153 + int32(2)
	if v151 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v182 = v172
	v185 = int32(0)
	goto L37
L40:
	;
	goto L41
L41:
	;
	v177 = int32(11200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v167)), 0, 2))) = uint16(v177)
	v182 = v153 + int32(4)
	v185 = int32(1)
	goto L37
L42:
	;
	v211 = v127 & v188
	v212 = int32(0)
	v217 = v188 & (int32(1) & v127)
	if v217 == v212 {
		v236 = v208
		v239 = v212
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v196 = int32(12480)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v182)), 4, 2))) = uint16(v196)
	v199 = v182 + int32(2)
	if v151 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v208 = v199
	v210 = v154
	goto L42
L45:
	;
	goto L46
L46:
	;
	v203 = int32(12224)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v199)), 4, 2))) = uint16(v203)
	v208 = v182 + int32(4)
	v210 = int32(1)
	goto L42
L47:
	;
	v242 = int32(1) & v211
	if v242 == int32(0) {
		v260 = v236
		v262 = v212
		goto L52
	} else {
		goto L53
	}
L48:
	;
	v221 = v68 + int32(4)
	v223 = int32(40704)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+v208)), 0, 2))) = uint16(v223)
	v226 = v208 + int32(2)
	if v151 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v236 = v226
	v239 = int32(0)
	goto L47
L50:
	;
	goto L51
L51:
	;
	v231 = int32(40448)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v221)), 0, 2))) = uint16(v231)
	v236 = v208 + int32(4)
	v239 = int32(1)
	goto L47
L52:
	;
	if v163 != 0 {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	v246 = v68 + int32(4)
	v248 = int32(40192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v236)), 0, 2))) = uint16(v248)
	v251 = v236 + int32(2)
	if v151 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v260 = v251
	v262 = v212
	goto L52
L55:
	;
	goto L56
L56:
	;
	v255 = int32(39936)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v246)), 0, 2))) = uint16(v255)
	v260 = v236 + int32(4)
	v262 = int32(1)
	goto L52
L57:
	;
	v265 = int32(43468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v260)), 4, 2))) = uint16(v265)
	v269 = v260 + int32(2)
	goto L59
L58:
	;
	v269 = v260
	goto L59
L59:
	;
	if v192 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v271 = int32(43212)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v269)), 4, 2))) = uint16(v271)
	v275 = v269 + int32(2)
	goto L62
L61:
	;
	v275 = v269
	goto L62
L62:
	;
	if v211 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v277 = int32(43724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v275)), 4, 2))) = uint16(v277)
	v281 = v275 + int32(2)
	goto L65
L64:
	;
	v281 = v275
	goto L65
L65:
	;
	if v210 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v283 = int32(10176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v281)), 4, 2))) = uint16(v283)
	v287 = v281 + int32(2)
	goto L68
L67:
	;
	v287 = v281
	goto L68
L68:
	;
	if v185 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v289 = int32(9152)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v287)), 4, 2))) = uint16(v289)
	v293 = v287 + int32(2)
	goto L71
L70:
	;
	v293 = v287
	goto L71
L71:
	;
	if v192 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v297 = int32(10432)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v293)), 4, 2))) = uint16(v297)
	v301 = v293 + int32(2)
	goto L74
L73:
	;
	v301 = v293
	goto L74
L74:
	;
	v302 = base.B2i32(v124 != int32(0)) & v123
	if v163 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v304 = int32(9408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v301)), 4, 2))) = uint16(v304)
	v308 = v301 + int32(2)
	goto L77
L76:
	;
	v308 = v301
	goto L77
L77:
	;
	v311 = base.B2i32(v96 != int32(0)) & v302
	v314 = v311 & int32(1)
	if v314 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v316 = int32(2752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v308)), 4, 2))) = uint16(v316)
	v320 = v308 + int32(2)
	goto L80
L79:
	;
	v320 = v308
	goto L80
L80:
	;
	goto L82
L81:
	;
	if v314 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	if v151&v311 == int32(0) {
		v331 = v320
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v327 = int32(2496)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v320)), 4, 2))) = uint16(v327)
	v331 = v320 + int32(2)
	goto L81
L84:
	;
	v335 = int32(2240)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v331&int32(65535))), 4, 2))) = uint16(v335)
	v339 = v331 + int32(2)
	goto L86
L85:
	;
	v339 = v331
	goto L86
L86:
	;
	v343 = (v188 | base.B2i32(v92 != int32(0))) & v302
	v346 = v343 & int32(1)
	if v346 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v350 = int32(5312)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v339&int32(65535))), 4, 2))) = uint16(v350)
	v354 = v339 + int32(2)
	goto L89
L88:
	;
	v354 = v339
	goto L89
L89:
	;
	goto L91
L90:
	;
	if v346 != 0 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	if v343&v151 == int32(0) {
		v367 = v354
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v363 = int32(5056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v354&int32(65535))), 4, 2))) = uint16(v363)
	v367 = v354 + int32(2)
	goto L90
L93:
	;
	v371 = int32(4800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v367&int32(65535))), 4, 2))) = uint16(v371)
	v375 = v367 + int32(2)
	goto L95
L94:
	;
	v375 = v367
	goto L95
L95:
	;
	if v217 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v379 = int32(27392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v375&int32(65535))), 4, 2))) = uint16(v379)
	v383 = v375 + int32(2)
	goto L98
L97:
	;
	v383 = v375
	goto L98
L98:
	;
	if v239 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v387 = int32(26368)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v383&int32(65535))), 4, 2))) = uint16(v387)
	v391 = v383 + int32(2)
	goto L101
L100:
	;
	v391 = v383
	goto L101
L101:
	;
	v393 = int32(1)
	v395 = v188 & (v393 & v302)
	v398 = v395 & v393
	if v398 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v402 = int32(14592)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v391&int32(65535))), 4, 2))) = uint16(v402)
	v406 = v391 + int32(2)
	goto L104
L103:
	;
	v406 = v391
	goto L104
L104:
	;
	goto L106
L105:
	;
	if v398 != 0 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	if v395&v151 == int32(0) {
		v419 = v406
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v415 = int32(13056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v406&int32(65535))), 4, 2))) = uint16(v415)
	v419 = v406 + int32(2)
	goto L105
L108:
	;
	v423 = int32(5632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v419&int32(65535))), 4, 2))) = uint16(v423)
	v427 = v419 + int32(2)
	goto L110
L109:
	;
	v427 = v419
	goto L110
L110:
	;
	if v242 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v431 = int32(15616)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v427&int32(65535))), 4, 2))) = uint16(v431)
	v435 = v427 + int32(2)
	goto L113
L112:
	;
	v435 = v427
	goto L113
L113:
	;
	if v262 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v440 = int32(15360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v435&int32(65535))), 4, 2))) = uint16(v440)
	v444 = v435 + int32(2)
	goto L116
L115:
	;
	v444 = v435
	goto L116
L116:
	;
	v447 = int32(1) & (v188 & v302)
	goto L118
L117:
	;
	goto L121
L118:
	;
	if v447 == int32(0) {
		v459 = v444
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v455 = int32(13568)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v444&int32(65535))), 4, 2))) = uint16(v455)
	v459 = v444 + int32(2)
	goto L117
L120:
	;
	if v163 != 0 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	if v447&v151 == int32(0) {
		v472 = v459
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v468 = int32(12032)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v459&int32(65535))), 4, 2))) = uint16(v468)
	v472 = v459 + int32(2)
	goto L120
L123:
	;
	v476 = int32(5324)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v472&int32(65535))), 4, 2))) = uint16(v476)
	v480 = v472 + int32(2)
	goto L125
L124:
	;
	v480 = v472
	goto L125
L125:
	;
	if v192 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v480&int32(65535))), 4, 4))) = int32(365695948)
	v488 = v480 + int32(4)
	goto L128
L127:
	;
	v488 = v480
	goto L128
L128:
	;
	goto L130
L129:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))) = uint16(v503)
	v505 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 2, 2))))
	if v505 != 0 {
		goto L27
	} else {
		goto L132
	}
L130:
	;
	if int32(1)&v188 == int32(0) {
		v503 = v488
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v499 = int32(2560)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v488&int32(65535))), 4, 2))) = uint16(v499)
	v503 = v488 + int32(2)
	goto L129
L132:
	;
	v506 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 312, 2))) = uint16(v506)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 304, 8))) = int64(216739047832617734)
	if v127 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 322, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 314, 8))) = int64(722833272295917064)
	v518 = int32(22)
	goto L135
L134:
	;
	v518 = int32(10)
	goto L135
L135:
	;
	v519 = v518 + (v68 + int32(304))
	v520 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 8, 2))) = uint16(v520)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 8))) = int64(72903135676662022)
	v525 = v518 + int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 2, 2))) = uint16(v525)
	goto L27
L136:
	;
	goto L15
L137:
	;
	goto L136
L138:
	;
	v584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 348, 1))))
	if v584&int32(1) != 0 {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 1))))
	v588 = int32(3)
	v589 = base.B2i32(v587 == v588)
	v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 1, 1))))
	v593 = v589 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v590))
	if base.B2i32(base.Ui32(v588) < base.Ui32(v590))&v589 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v620 = int32(0)
	v629 = base.B2i32(v563 != v620) & v593
	if v629 == v620 {
		v648 = v619
		v651 = v620
		goto L147
	} else {
		goto L148
	}
L141:
	;
	v597 = int32(531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 2))) = uint16(v597)
	goto L144
L142:
	;
	goto L143
L143:
	;
	v617 = int32(1)
	v619 = int32(0)
	goto L140
L144:
	;
	v604 = int32(275)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 6, 2))) = uint16(v604)
	goto L146
L146:
	;
	v609 = int32(787)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(8))), 0, 2))) = uint16(v609)
	v617 = int32(1)
	v619 = int32(6)
	goto L140
L147:
	;
	v652 = int32(0)
	v654 = int32(1) & (base.B2i32(v547&v552 == v620) | base.B2i32(v80 != v620))
	v658 = (v654 | base.B2i32(v559 != v652)) & v593
	if v658 == v652 {
		v674 = v648
		v676 = v620
		goto L152
	} else {
		goto L153
	}
L148:
	;
	v633 = v68 + int32(4)
	v635 = int32(11456)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633+v619)), 0, 2))) = uint16(v635)
	v638 = v619 + int32(2)
	if v617 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v648 = v638
	v651 = int32(0)
	goto L147
L150:
	;
	goto L151
L151:
	;
	v643 = int32(11200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638+v633)), 0, 2))) = uint16(v643)
	v648 = v619 + int32(4)
	v651 = int32(1)
	goto L147
L152:
	;
	v677 = v593 & v654
	v678 = int32(0)
	v683 = v654 & (base.B2i32(v557 != v678) & v593)
	if v683 == v678 {
		v702 = v674
		v705 = v678
		goto L157
	} else {
		goto L158
	}
L153:
	;
	v662 = int32(12480)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v648)), 4, 2))) = uint16(v662)
	v665 = v648 + int32(2)
	if v617 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v674 = v665
	v676 = v620
	goto L152
L155:
	;
	goto L156
L156:
	;
	v669 = int32(12224)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v665)), 4, 2))) = uint16(v669)
	v674 = v648 + int32(4)
	v676 = int32(1)
	goto L152
L157:
	;
	v708 = int32(1) & v677
	if v708 == int32(0) {
		v726 = v702
		v728 = v678
		goto L162
	} else {
		goto L163
	}
L158:
	;
	v687 = v68 + int32(4)
	v689 = int32(40704)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687+v674)), 0, 2))) = uint16(v689)
	v692 = v674 + int32(2)
	if v617 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v702 = v692
	v705 = int32(0)
	goto L157
L160:
	;
	goto L161
L161:
	;
	v697 = int32(40448)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692+v687)), 0, 2))) = uint16(v697)
	v702 = v674 + int32(4)
	v705 = int32(1)
	goto L157
L162:
	;
	if v629 != 0 {
		goto L167
	} else {
		goto L168
	}
L163:
	;
	v712 = v68 + int32(4)
	v714 = int32(40192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712+v702)), 0, 2))) = uint16(v714)
	v717 = v702 + int32(2)
	if v617 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v726 = v717
	v728 = v678
	goto L162
L165:
	;
	goto L166
L166:
	;
	v721 = int32(39936)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717+v712)), 0, 2))) = uint16(v721)
	v726 = v702 + int32(4)
	v728 = int32(1)
	goto L162
L167:
	;
	v731 = int32(43468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v726)), 4, 2))) = uint16(v731)
	v735 = v726 + int32(2)
	goto L169
L168:
	;
	v735 = v726
	goto L169
L169:
	;
	if v658 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v737 = int32(43212)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v735)), 4, 2))) = uint16(v737)
	v741 = v735 + int32(2)
	goto L172
L171:
	;
	v741 = v735
	goto L172
L172:
	;
	if v677 != 0 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v743 = int32(43724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v741)), 4, 2))) = uint16(v743)
	v747 = v741 + int32(2)
	goto L175
L174:
	;
	v747 = v741
	goto L175
L175:
	;
	if v676 != 0 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v749 = int32(10176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v747)), 4, 2))) = uint16(v749)
	v753 = v747 + int32(2)
	goto L178
L177:
	;
	v753 = v747
	goto L178
L178:
	;
	if v651 != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v755 = int32(9152)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v753)), 4, 2))) = uint16(v755)
	v759 = v753 + int32(2)
	goto L181
L180:
	;
	v759 = v753
	goto L181
L181:
	;
	if v658 != 0 {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v763 = int32(10432)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v759)), 4, 2))) = uint16(v763)
	v767 = v759 + int32(2)
	goto L184
L183:
	;
	v767 = v759
	goto L184
L184:
	;
	v768 = base.B2i32(v590 != int32(0)) & v589
	if v629 != 0 {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v770 = int32(9408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v767)), 4, 2))) = uint16(v770)
	v774 = v767 + int32(2)
	goto L187
L186:
	;
	v774 = v767
	goto L187
L187:
	;
	v777 = base.B2i32(v563 != int32(0)) & v768
	v780 = v777 & int32(1)
	if v780 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v782 = int32(2752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v774)), 4, 2))) = uint16(v782)
	v786 = v774 + int32(2)
	goto L190
L189:
	;
	v786 = v774
	goto L190
L190:
	;
	goto L192
L191:
	;
	if v780 != 0 {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	if v617&v777 == int32(0) {
		v797 = v786
		goto L191
	} else {
		goto L193
	}
L193:
	;
	v793 = int32(2496)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v786)), 4, 2))) = uint16(v793)
	v797 = v786 + int32(2)
	goto L191
L194:
	;
	v801 = int32(2240)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v797&int32(65535))), 4, 2))) = uint16(v801)
	v805 = v797 + int32(2)
	goto L196
L195:
	;
	v805 = v797
	goto L196
L196:
	;
	v809 = (v654 | base.B2i32(v559 != int32(0))) & v768
	v812 = v809 & int32(1)
	if v812 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v816 = int32(5312)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v805&int32(65535))), 4, 2))) = uint16(v816)
	v820 = v805 + int32(2)
	goto L199
L198:
	;
	v820 = v805
	goto L199
L199:
	;
	goto L201
L200:
	;
	if v812 != 0 {
		goto L203
	} else {
		goto L204
	}
L201:
	;
	if v809&v617 == int32(0) {
		v833 = v820
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v829 = int32(5056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v820&int32(65535))), 4, 2))) = uint16(v829)
	v833 = v820 + int32(2)
	goto L200
L203:
	;
	v837 = int32(4800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v833&int32(65535))), 4, 2))) = uint16(v837)
	v841 = v833 + int32(2)
	goto L205
L204:
	;
	v841 = v833
	goto L205
L205:
	;
	if v683 != 0 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v845 = int32(27392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v841&int32(65535))), 4, 2))) = uint16(v845)
	v849 = v841 + int32(2)
	goto L208
L207:
	;
	v849 = v841
	goto L208
L208:
	;
	if v705 != 0 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v853 = int32(26368)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v849&int32(65535))), 4, 2))) = uint16(v853)
	v857 = v849 + int32(2)
	goto L211
L210:
	;
	v857 = v849
	goto L211
L211:
	;
	v861 = v654 & (base.B2i32(v557 != int32(0)) & v768)
	v864 = v861 & int32(1)
	if v864 != 0 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v868 = int32(14592)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v857&int32(65535))), 4, 2))) = uint16(v868)
	v872 = v857 + int32(2)
	goto L214
L213:
	;
	v872 = v857
	goto L214
L214:
	;
	goto L216
L215:
	;
	if v864 != 0 {
		goto L218
	} else {
		goto L219
	}
L216:
	;
	if v861&v617 == int32(0) {
		v885 = v872
		goto L215
	} else {
		goto L217
	}
L217:
	;
	v881 = int32(13056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v872&int32(65535))), 4, 2))) = uint16(v881)
	v885 = v872 + int32(2)
	goto L215
L218:
	;
	v889 = int32(5632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v885&int32(65535))), 4, 2))) = uint16(v889)
	v893 = v885 + int32(2)
	goto L220
L219:
	;
	v893 = v885
	goto L220
L220:
	;
	if v708 != 0 {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v897 = int32(15616)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v893&int32(65535))), 4, 2))) = uint16(v897)
	v901 = v893 + int32(2)
	goto L223
L222:
	;
	v901 = v893
	goto L223
L223:
	;
	if v728 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v906 = int32(15360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v901&int32(65535))), 4, 2))) = uint16(v906)
	v910 = v901 + int32(2)
	goto L226
L225:
	;
	v910 = v901
	goto L226
L226:
	;
	v913 = int32(1) & (v654 & v768)
	goto L228
L227:
	;
	goto L231
L228:
	;
	if v913 == int32(0) {
		v925 = v910
		goto L227
	} else {
		goto L229
	}
L229:
	;
	v921 = int32(13568)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v910&int32(65535))), 4, 2))) = uint16(v921)
	v925 = v910 + int32(2)
	goto L227
L230:
	;
	if v629 != 0 {
		goto L233
	} else {
		goto L234
	}
L231:
	;
	if v913&v617 == int32(0) {
		v938 = v925
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v934 = int32(12032)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v925&int32(65535))), 4, 2))) = uint16(v934)
	v938 = v925 + int32(2)
	goto L230
L233:
	;
	v942 = int32(5324)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v938&int32(65535))), 4, 2))) = uint16(v942)
	v946 = v938 + int32(2)
	goto L235
L234:
	;
	v946 = v938
	goto L235
L235:
	;
	if v658 != 0 {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v946&int32(65535))), 4, 4))) = int32(365695948)
	v954 = v946 + int32(4)
	goto L238
L237:
	;
	v954 = v946
	goto L238
L238:
	;
	goto L240
L239:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))) = uint16(v969)
	v971 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 2, 2))))
	if v971 != 0 {
		goto L137
	} else {
		goto L242
	}
L240:
	;
	if int32(1)&v654 == int32(0) {
		v969 = v954
		goto L239
	} else {
		goto L241
	}
L241:
	;
	v965 = int32(2560)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v954&int32(65535))), 4, 2))) = uint16(v965)
	v969 = v954 + int32(2)
	goto L239
L242:
	;
	v972 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 312, 2))) = uint16(v972)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 304, 8))) = int64(216739047832617734)
	if v593 != 0 {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 322, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 314, 8))) = int64(722833272295917064)
	v984 = int32(22)
	goto L245
L244:
	;
	v984 = int32(10)
	goto L245
L245:
	;
	v985 = v984 + (v68 + int32(304))
	v986 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985)), 8, 2))) = uint16(v986)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985)), 0, 8))) = int64(72903135676662022)
	v991 = v984 + int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 2, 2))) = uint16(v991)
	goto L137
L246:
	;
	v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1483 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 2))))
	if v1483 == int32(0) {
		goto L357
	} else {
		goto L358
	}
L247:
	;
	goto L246
L248:
	;
	v1053 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 348, 1))))
	if v1053&int32(1) != 0 {
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v1056 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 0, 1))))
	v1057 = int32(3)
	v1058 = base.B2i32(v1056 == v1057)
	v1059 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 1, 1))))
	v1062 = v1058 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v1059))
	if base.B2i32(base.Ui32(v1057) < base.Ui32(v1059))&v1058 != 0 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	v1089 = int32(0)
	v1098 = int32(1) & v1062
	if v1098 == v1089 {
		v1117 = v1088
		v1120 = v1089
		goto L257
	} else {
		goto L258
	}
L251:
	;
	v1066 = int32(531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 4, 2))) = uint16(v1066)
	goto L254
L252:
	;
	goto L253
L253:
	;
	v1086 = int32(1)
	v1088 = int32(0)
	goto L250
L254:
	;
	v1073 = int32(275)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 6, 2))) = uint16(v1073)
	goto L256
L256:
	;
	v1078 = int32(787)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(26))), 0, 2))) = uint16(v1078)
	v1086 = int32(1)
	v1088 = int32(6)
	goto L250
L257:
	;
	v1123 = int32(1) & (base.B2i32(v1013&int32(1) == v1089) | base.B2i32(int32(base.Ui32(v1019)>>(uint(int32(8))%32))&int32(3) != v1089))
	v1127 = (v1123 | int32(0)) & v1062
	if v1127 == int32(0) {
		v1143 = v1117
		v1145 = v1089
		goto L262
	} else {
		goto L263
	}
L258:
	;
	v1102 = v15 + int32(22)
	v1104 = int32(11456)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102+v1088)), 0, 2))) = uint16(v1104)
	v1107 = v1088 + int32(2)
	if v1086 == int32(0) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v1117 = v1107
	v1120 = int32(0)
	goto L257
L260:
	;
	goto L261
L261:
	;
	v1112 = int32(11200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107+v1102)), 0, 2))) = uint16(v1112)
	v1117 = v1088 + int32(4)
	v1120 = int32(1)
	goto L257
L262:
	;
	v1146 = v1062 & v1123
	v1147 = int32(0)
	v1152 = v1123 & (int32(1) & v1062)
	if v1152 == v1147 {
		v1171 = v1143
		v1174 = v1147
		goto L267
	} else {
		goto L268
	}
L263:
	;
	v1131 = int32(12480)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1117)), 4, 2))) = uint16(v1131)
	v1134 = v1117 + int32(2)
	if v1086 == int32(0) {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v1143 = v1134
	v1145 = v1089
	goto L262
L265:
	;
	goto L266
L266:
	;
	v1138 = int32(12224)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1134)), 4, 2))) = uint16(v1138)
	v1143 = v1117 + int32(4)
	v1145 = int32(1)
	goto L262
L267:
	;
	v1177 = int32(1) & v1146
	if v1177 == int32(0) {
		v1195 = v1171
		v1197 = v1147
		goto L272
	} else {
		goto L273
	}
L268:
	;
	v1156 = v15 + int32(22)
	v1158 = int32(40704)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156+v1143)), 0, 2))) = uint16(v1158)
	v1161 = v1143 + int32(2)
	if v1086 == int32(0) {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v1171 = v1161
	v1174 = int32(0)
	goto L267
L270:
	;
	goto L271
L271:
	;
	v1166 = int32(40448)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1161+v1156)), 0, 2))) = uint16(v1166)
	v1171 = v1143 + int32(4)
	v1174 = int32(1)
	goto L267
L272:
	;
	if v1098 != 0 {
		goto L277
	} else {
		goto L278
	}
L273:
	;
	v1181 = v15 + int32(22)
	v1183 = int32(40192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1181+v1171)), 0, 2))) = uint16(v1183)
	v1186 = v1171 + int32(2)
	if v1086 == int32(0) {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v1195 = v1186
	v1197 = v1147
	goto L272
L275:
	;
	goto L276
L276:
	;
	v1190 = int32(39936)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1186+v1181)), 0, 2))) = uint16(v1190)
	v1195 = v1171 + int32(4)
	v1197 = int32(1)
	goto L272
L277:
	;
	v1200 = int32(43468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1195)), 4, 2))) = uint16(v1200)
	v1204 = v1195 + int32(2)
	goto L279
L278:
	;
	v1204 = v1195
	goto L279
L279:
	;
	if v1127 != 0 {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v1206 = int32(43212)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1204)), 4, 2))) = uint16(v1206)
	v1210 = v1204 + int32(2)
	goto L282
L281:
	;
	v1210 = v1204
	goto L282
L282:
	;
	if v1146 != 0 {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	v1212 = int32(43724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1210)), 4, 2))) = uint16(v1212)
	v1216 = v1210 + int32(2)
	goto L285
L284:
	;
	v1216 = v1210
	goto L285
L285:
	;
	if v1145 != 0 {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v1218 = int32(10176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1216)), 4, 2))) = uint16(v1218)
	v1222 = v1216 + int32(2)
	goto L288
L287:
	;
	v1222 = v1216
	goto L288
L288:
	;
	if v1120 != 0 {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v1224 = int32(9152)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1222)), 4, 2))) = uint16(v1224)
	v1228 = v1222 + int32(2)
	goto L291
L290:
	;
	v1228 = v1222
	goto L291
L291:
	;
	if v1127 != 0 {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v1232 = int32(10432)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1228)), 4, 2))) = uint16(v1232)
	v1236 = v1228 + int32(2)
	goto L294
L293:
	;
	v1236 = v1228
	goto L294
L294:
	;
	v1237 = base.B2i32(v1059 != int32(0)) & v1058
	if v1098 != 0 {
		goto L295
	} else {
		goto L296
	}
L295:
	;
	v1239 = int32(9408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1236)), 4, 2))) = uint16(v1239)
	v1243 = v1236 + int32(2)
	goto L297
L296:
	;
	v1243 = v1236
	goto L297
L297:
	;
	v1245 = int32(1)
	v1246 = v1245 & v1237
	v1249 = v1246 & v1245
	if v1249 != 0 {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1251 = int32(2752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1243)), 4, 2))) = uint16(v1251)
	v1255 = v1243 + int32(2)
	goto L300
L299:
	;
	v1255 = v1243
	goto L300
L300:
	;
	goto L302
L301:
	;
	if v1249 != 0 {
		goto L304
	} else {
		goto L305
	}
L302:
	;
	if v1086&v1246 == int32(0) {
		v1266 = v1255
		goto L301
	} else {
		goto L303
	}
L303:
	;
	v1262 = int32(2496)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1255)), 4, 2))) = uint16(v1262)
	v1266 = v1255 + int32(2)
	goto L301
L304:
	;
	v1270 = int32(2240)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1266&int32(65535))), 4, 2))) = uint16(v1270)
	v1274 = v1266 + int32(2)
	goto L306
L305:
	;
	v1274 = v1266
	goto L306
L306:
	;
	v1278 = (v1123 | int32(0)) & v1237
	v1281 = v1278 & int32(1)
	if v1281 != 0 {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	v1285 = int32(5312)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1274&int32(65535))), 4, 2))) = uint16(v1285)
	v1289 = v1274 + int32(2)
	goto L309
L308:
	;
	v1289 = v1274
	goto L309
L309:
	;
	goto L311
L310:
	;
	if v1281 != 0 {
		goto L313
	} else {
		goto L314
	}
L311:
	;
	if v1278&v1086 == int32(0) {
		v1302 = v1289
		goto L310
	} else {
		goto L312
	}
L312:
	;
	v1298 = int32(5056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1289&int32(65535))), 4, 2))) = uint16(v1298)
	v1302 = v1289 + int32(2)
	goto L310
L313:
	;
	v1306 = int32(4800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1302&int32(65535))), 4, 2))) = uint16(v1306)
	v1310 = v1302 + int32(2)
	goto L315
L314:
	;
	v1310 = v1302
	goto L315
L315:
	;
	if v1152 != 0 {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v1314 = int32(27392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1310&int32(65535))), 4, 2))) = uint16(v1314)
	v1318 = v1310 + int32(2)
	goto L318
L317:
	;
	v1318 = v1310
	goto L318
L318:
	;
	if v1174 != 0 {
		goto L319
	} else {
		goto L320
	}
L319:
	;
	v1322 = int32(26368)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1318&int32(65535))), 4, 2))) = uint16(v1322)
	v1326 = v1318 + int32(2)
	goto L321
L320:
	;
	v1326 = v1318
	goto L321
L321:
	;
	v1328 = int32(1)
	v1330 = v1123 & (v1328 & v1237)
	v1333 = v1330 & v1328
	if v1333 != 0 {
		goto L322
	} else {
		goto L323
	}
L322:
	;
	v1337 = int32(14592)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1326&int32(65535))), 4, 2))) = uint16(v1337)
	v1341 = v1326 + int32(2)
	goto L324
L323:
	;
	v1341 = v1326
	goto L324
L324:
	;
	goto L326
L325:
	;
	if v1333 != 0 {
		goto L328
	} else {
		goto L329
	}
L326:
	;
	if v1330&v1086 == int32(0) {
		v1354 = v1341
		goto L325
	} else {
		goto L327
	}
L327:
	;
	v1350 = int32(13056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1341&int32(65535))), 4, 2))) = uint16(v1350)
	v1354 = v1341 + int32(2)
	goto L325
L328:
	;
	v1358 = int32(5632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1354&int32(65535))), 4, 2))) = uint16(v1358)
	v1362 = v1354 + int32(2)
	goto L330
L329:
	;
	v1362 = v1354
	goto L330
L330:
	;
	if v1177 != 0 {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	v1366 = int32(15616)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1362&int32(65535))), 4, 2))) = uint16(v1366)
	v1370 = v1362 + int32(2)
	goto L333
L332:
	;
	v1370 = v1362
	goto L333
L333:
	;
	if v1197 != 0 {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v1375 = int32(15360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1370&int32(65535))), 4, 2))) = uint16(v1375)
	v1379 = v1370 + int32(2)
	goto L336
L335:
	;
	v1379 = v1370
	goto L336
L336:
	;
	v1382 = int32(1) & (v1123 & v1237)
	goto L338
L337:
	;
	goto L341
L338:
	;
	if v1382 == int32(0) {
		v1394 = v1379
		goto L337
	} else {
		goto L339
	}
L339:
	;
	v1390 = int32(13568)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1379&int32(65535))), 4, 2))) = uint16(v1390)
	v1394 = v1379 + int32(2)
	goto L337
L340:
	;
	if v1098 != 0 {
		goto L343
	} else {
		goto L344
	}
L341:
	;
	if v1382&v1086 == int32(0) {
		v1407 = v1394
		goto L340
	} else {
		goto L342
	}
L342:
	;
	v1403 = int32(12032)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1394&int32(65535))), 4, 2))) = uint16(v1403)
	v1407 = v1394 + int32(2)
	goto L340
L343:
	;
	v1411 = int32(5324)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1407&int32(65535))), 4, 2))) = uint16(v1411)
	v1415 = v1407 + int32(2)
	goto L345
L344:
	;
	v1415 = v1407
	goto L345
L345:
	;
	if v1127 != 0 {
		goto L346
	} else {
		goto L347
	}
L346:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1415&int32(65535))), 4, 4))) = int32(365695948)
	v1423 = v1415 + int32(4)
	goto L348
L347:
	;
	v1423 = v1415
	goto L348
L348:
	;
	goto L350
L349:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 0, 2))) = uint16(v1438)
	v1440 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 2, 2))))
	if v1440 != 0 {
		goto L247
	} else {
		goto L352
	}
L350:
	;
	if int32(1)&v1123 == int32(0) {
		v1438 = v1423
		goto L349
	} else {
		goto L351
	}
L351:
	;
	v1434 = int32(2560)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015+v1423&int32(65535))), 4, 2))) = uint16(v1434)
	v1438 = v1423 + int32(2)
	goto L349
L352:
	;
	v1441 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 312, 2))) = uint16(v1441)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 304, 8))) = int64(216739047832617734)
	if v1062 != 0 {
		goto L353
	} else {
		goto L354
	}
L353:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 322, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 314, 8))) = int64(722833272295917064)
	v1453 = int32(22)
	goto L355
L354:
	;
	v1453 = int32(10)
	goto L355
L355:
	;
	v1454 = v1453 + (v15 + int32(322))
	v1455 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454)), 8, 2))) = uint16(v1455)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1454)), 0, 8))) = int64(72903135676662022)
	v1460 = v1453 + int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 2, 2))) = uint16(v1460)
	goto L247
L356:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1593)), 0, 2))) = uint16(v1595)
	v1604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1605 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1604)), 2, 2))))
	if v1605 == int32(0) {
		v1721 = v3
		v1722 = v1604
		goto L377
	} else {
		goto L378
	}
L357:
	;
	v1593 = v1482
	v1595 = int32(0)
	goto L356
L358:
	;
	goto L359
L359:
	;
	v1487 = int32(0)
	v1490 = v1487
	v1491 = v1482
	v1493 = v1487
	goto L360
L360:
	;
	v1502 = v15 + int32(18)
	v1504 = v1491 + int32(4)
	v1506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504+v1490)), 0, 1))))
	v1508 = v1490 + int32(1)
	v1510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504+v1508)), 0, 1))))
	v1515 = int32(-371)
	if v1502 == int32(0) {
		v1550 = v1515
		goto L363
	} else {
		goto L364
	}
L361:
	;
	v1593 = v1588
	v1595 = v1582
	goto L356
L362:
	;
	if int32(0) <= v1560 {
		goto L373
	} else {
		goto L374
	}
L363:
	;
	v1560 = v1550
	goto L362
L364:
	;
	v1518 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1502)), 0, 2))))
	if v1518 == int32(0) {
		v1550 = v1515
		goto L363
	} else {
		goto L365
	}
L365:
	;
	v1521 = int32(-501)
	if v1518 == int32(1) {
		v1550 = v1521
		goto L363
	} else {
		goto L366
	}
L366:
	;
	v1530 = int32(0)
	goto L367
L367:
	;
	v1534 = v1502 + v1530
	v1537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534+int32(4))), 0, 1))))
	if v1537 != v1506 {
		goto L369
	} else {
		goto L370
	}
L368:
	;
	v1550 = v1521
	goto L363
L369:
	;
	v1544 = v1530 + int32(2)
	if v1544 < v1518-int32(1) {
		v1530 = v1544
		goto L367
	} else {
		goto L372
	}
L370:
	;
	v1541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534+int32(5))), 0, 1))))
	if v1541 != v1510 {
		goto L369
	} else {
		goto L371
	}
L371:
	;
	v1560 = v1530
	goto L362
L372:
	;
	goto L368
L373:
	;
	v1563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1564 = int32(4)
	v1565 = v1563 + v1564
	v1567 = v1493 & int32(65535)
	v1570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490+v1565)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565+v1567)), 0, 1))) = uint8(v1570)
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1574 = v1572 + v1564
	v1577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574+v1508)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1574+v1567)), 1, 1))) = uint8(v1577)
	v1582 = v1493 + int32(2)
	goto L375
L374:
	;
	v1582 = v1493
	goto L375
L375:
	;
	v1587 = (v1490 + int32(2)) & int32(65535)
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1589 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 0, 2))))
	if base.Ui32(v1587) < base.Ui32(v1589) {
		v1490 = v1587
		v1491 = v1588
		v1493 = v1582
		goto L360
	} else {
		goto L376
	}
L376:
	;
	goto L361
L377:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 2, 2))) = uint16(v1721)
	goto L15
L378:
	;
	v1608 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 2))))
	if v1608 != 0 {
		goto L379
	} else {
		goto L380
	}
L379:
	;
	v1615 = v3
	v1617 = v3
	v1618 = v1604
	goto L382
L380:
	;
	goto L381
L381:
	;
	v1697 = int32(0)
	goto L396
L382:
	;
	v1621 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 2))))
	if v1621 == int32(0) {
		v1685 = v1617
		v1686 = v1618
		goto L384
	} else {
		goto L385
	}
L383:
	;
	v1721 = v1685
	v1722 = v1686
	goto L377
L384:
	;
	v1692 = (v1615 + int32(2)) & int32(65535)
	v1693 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686)), 2, 2))))
	if base.Ui32(v1692) < base.Ui32(v1693) {
		v1615 = v1692
		v1617 = v1685
		v1618 = v1686
		goto L382
	} else {
		goto L395
	}
L385:
	;
	if v1621 == int32(1) {
		v1685 = v1617
		v1686 = v1618
		goto L384
	} else {
		goto L386
	}
L386:
	;
	v1626 = int32(1)
	v1630 = v1618 + int32(304)
	v1632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630+v1615)), 0, 1))))
	v1634 = v1615 + v1626
	v1636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630+v1634)), 0, 1))))
	v1638 = int32(0)
	goto L387
L387:
	;
	v1651 = v15 + int32(18) + v1638
	v1654 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651+int32(304))), 0, 1))))
	if v1632 == v1654 {
		goto L390
	} else {
		goto L391
	}
L388:
	;
	v1664 = v1617 & int32(65535)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630+v1664)), 0, 1))) = uint8(v1632)
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1669 = v1667 + int32(304)
	v1672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669+v1634)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669+v1664)), 1, 1))) = uint8(v1672)
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1685 = v1617 + int32(2)
	v1686 = v1676
	goto L384
L389:
	;
	goto L388
L390:
	;
	v1658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651+int32(305))), 0, 1))))
	if v1658 == v1636 {
		goto L389
	} else {
		goto L393
	}
L391:
	;
	goto L392
L392:
	;
	v1661 = v1638 + int32(2)
	if v1661 < v1621-v1626 {
		v1638 = v1661
		goto L387
	} else {
		goto L394
	}
L393:
	;
	goto L392
L394:
	;
	v1685 = v1617
	v1686 = v1618
	goto L384
L395:
	;
	goto L383
L396:
	;
	v1711 = (v1697 + int32(2)) & int32(65535)
	if base.Ui32(v1711) < base.Ui32(v1605) {
		v1697 = v1711
		goto L396
	} else {
		goto L398
	}
L397:
	;
	v1721 = v3
	v1722 = v1604
	goto L377
L398:
	;
	goto L397
}
func F_wolfSSL_set_read_fd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = l0 + int32(452)
		return int32(1)
	}
}
func F_wolfSSL_set_wbio(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	if l0 == int32(0) {
		return
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
		if v6 != 0 {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
			if v7 != 0 {
				v8 = F_wolfSSL_BIO_free(m, v6)
				mBase = m.M
				v9 = m.ExcPending
				if v9 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4))) = int32(0)
					if l1 == int32(0) {
					} else {
						v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
						if v14&int32(4) != 0 {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v14 | int32(4)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4))) = l1
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
					if v22&int32(2) == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = int32(717)
					} else {
					}
					if l1 == int32(0) {
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v31 | int32(18)
					}
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4))) = int32(0)
				if l1 == int32(0) {
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
					if v14&int32(4) != 0 {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v14 | int32(4)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4))) = l1
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
				if v22&int32(2) == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = int32(717)
				} else {
				}
				if l1 == int32(0) {
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v31 | int32(18)
				}
				return
			}
		} else {
			if l1 == int32(0) {
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
				if v14&int32(4) != 0 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v14 | int32(4)
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4))) = l1
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v22&int32(2) == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = int32(717)
			} else {
			}
			if l1 == int32(0) {
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v31 | int32(18)
			}
			return
		}
	}
}
func F_wolfSSL_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	v5 = int32(-173)
	if l2 < int32(0) {
		v27 = v5
		return v27
	} else {
		if l0 == int32(0) {
			v27 = v5
			return v27
		} else {
			if l1 == int32(0) {
				v27 = v5
				return v27
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
				if v12 != 0 {
					m.T0[v12].(func(*base.Module, int32, int32, int32))(m, l0, int32(8), int32(1))
					mBase = m.M
					v18 = m.ExcPending
					if v18 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(8)
						v21 = F_SendData(m, l0, l1, l2)
						mBase = m.M
						v22 = m.ExcPending
						if v22 != 0 {
							return int32(0)
						} else {
							v27 = v21 | v21>>(uint(int32(31))%32)
							return v27
						}
					}
				} else {
					v21 = F_SendData(m, l0, l1, l2)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						v27 = v21 | v21>>(uint(int32(31))%32)
						return v27
					}
				}
			}
		}
	}
}
func F_wolfssl_conf_find_cmd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v654 int32
	_ = v654
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v889 int32
	_ = v889
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v959 int32
	_ = v959
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1029 int32
	_ = v1029
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1099 int32
	_ = v1099
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1169 int32
	_ = v1169
	var v1176 int32
	_ = v1176
	var v1177 int32
	_ = v1177
	var v1187 int32
	_ = v1187
	var v1188 int32
	_ = v1188
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1274 int32
	_ = v1274
	var v1281 int32
	_ = v1281
	var v1282 int32
	_ = v1282
	var v1289 int32
	_ = v1289
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1311 int32
	_ = v1311
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	if l0&int32(1) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v403 = l1 + int32(1)
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8482841, 0, 1))))
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v408 == int32(0) {
		v431 = v407
		v432 = v408
		goto L131
	} else {
		goto L132
	}
L2:
	;
	v6 = F_strlen(m, l1)
	mBase = m.M
	if base.Ui32(int32(1)) < base.Ui32(v6) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	if l0&int32(2) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	return int32(0)
L7:
	;
	goto L8
L8:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8482848, 0, 1))))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v22 == int32(0) {
		v45 = v21
		v46 = v22
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v46-v45 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	goto L9
L11:
	;
	if v21 != v22 {
		v45 = v21
		v46 = v22
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v30 = l1 + int32(1)
	v31 = int32(8482849)
	goto L13
L13:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v35 == int32(0) {
		v45 = v34
		v46 = v35
		goto L10
	} else {
		goto L15
	}
L14:
	;
	v45 = v34
	v46 = v35
	goto L10
L15:
	;
	v38 = int32(1)
	if v34 == v35 {
		v30 = v30 + v38
		v31 = v31 + v38
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	return int32(18535568)
L18:
	;
	goto L19
L19:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8623839, 0, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v57 == int32(0) {
		v80 = v56
		v81 = v57
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v81-v80 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L21:
	;
	goto L20
L22:
	;
	if v56 != v57 {
		v80 = v56
		v81 = v57
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v65 = l1 + int32(1)
	v66 = int32(8623840)
	goto L24
L24:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v70 == int32(0) {
		v80 = v69
		v81 = v70
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v80 = v69
	v81 = v70
	goto L21
L26:
	;
	v73 = int32(1)
	if v69 == v70 {
		v65 = v65 + v73
		v66 = v66 + v73
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	return int32(18535584)
L29:
	;
	goto L30
L30:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8416979, 0, 1))))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v92 == int32(0) {
		v115 = v91
		v116 = v92
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v116-v115 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	goto L31
L33:
	;
	if v91 != v92 {
		v115 = v91
		v116 = v92
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v100 = l1 + int32(1)
	v101 = int32(8416980)
	goto L35
L35:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v105 == int32(0) {
		v115 = v104
		v116 = v105
		goto L32
	} else {
		goto L37
	}
L36:
	;
	v115 = v104
	v116 = v105
	goto L32
L37:
	;
	v108 = int32(1)
	if v104 == v105 {
		v100 = v100 + v108
		v101 = v101 + v108
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	return int32(18535600)
L40:
	;
	goto L41
L41:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8574620, 0, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v127 == int32(0) {
		v150 = v126
		v151 = v127
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v151-v150 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L43:
	;
	goto L42
L44:
	;
	if v126 != v127 {
		v150 = v126
		v151 = v127
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v135 = l1 + int32(1)
	v136 = int32(8574621)
	goto L46
L46:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if v140 == int32(0) {
		v150 = v139
		v151 = v140
		goto L43
	} else {
		goto L48
	}
L47:
	;
	v150 = v139
	v151 = v140
	goto L43
L48:
	;
	v143 = int32(1)
	if v139 == v140 {
		v135 = v135 + v143
		v136 = v136 + v143
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	return int32(18535616)
L51:
	;
	goto L52
L52:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8470862, 0, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v162 == int32(0) {
		v185 = v161
		v186 = v162
		goto L54
	} else {
		goto L55
	}
L53:
	;
	if v186-v185 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L54:
	;
	goto L53
L55:
	;
	if v161 != v162 {
		v185 = v161
		v186 = v162
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v170 = l1 + int32(1)
	v171 = int32(8470863)
	goto L57
L57:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))))
	if v175 == int32(0) {
		v185 = v174
		v186 = v175
		goto L54
	} else {
		goto L59
	}
L58:
	;
	v185 = v174
	v186 = v175
	goto L54
L59:
	;
	v178 = int32(1)
	if v174 == v175 {
		v170 = v170 + v178
		v171 = v171 + v178
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	return int32(18535632)
L62:
	;
	goto L63
L63:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8641963, 0, 1))))
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v197 == int32(0) {
		v220 = v196
		v221 = v197
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v221-v220 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L65:
	;
	goto L64
L66:
	;
	if v196 != v197 {
		v220 = v196
		v221 = v197
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v205 = l1 + int32(1)
	v206 = int32(8641964)
	goto L68
L68:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if v210 == int32(0) {
		v220 = v209
		v221 = v210
		goto L65
	} else {
		goto L70
	}
L69:
	;
	v220 = v209
	v221 = v210
	goto L65
L70:
	;
	v213 = int32(1)
	if v209 == v210 {
		v205 = v205 + v213
		v206 = v206 + v213
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	return int32(18535648)
L73:
	;
	goto L74
L74:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8477926, 0, 1))))
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v232 == int32(0) {
		v255 = v231
		v256 = v232
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v256-v255 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L76:
	;
	goto L75
L77:
	;
	if v231 != v232 {
		v255 = v231
		v256 = v232
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v240 = l1 + int32(1)
	v241 = int32(8477927)
	goto L79
L79:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	if v245 == int32(0) {
		v255 = v244
		v256 = v245
		goto L76
	} else {
		goto L81
	}
L80:
	;
	v255 = v244
	v256 = v245
	goto L76
L81:
	;
	v248 = int32(1)
	if v244 == v245 {
		v240 = v240 + v248
		v241 = v241 + v248
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	return int32(18535664)
L84:
	;
	goto L85
L85:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8477920, 0, 1))))
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v267 == int32(0) {
		v290 = v266
		v291 = v267
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v291-v290 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L87:
	;
	goto L86
L88:
	;
	if v266 != v267 {
		v290 = v266
		v291 = v267
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v275 = l1 + int32(1)
	v276 = int32(8477921)
	goto L90
L90:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))))
	if v280 == int32(0) {
		v290 = v279
		v291 = v280
		goto L87
	} else {
		goto L92
	}
L91:
	;
	v290 = v279
	v291 = v280
	goto L87
L92:
	;
	v283 = int32(1)
	if v279 == v280 {
		v275 = v275 + v283
		v276 = v276 + v283
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	return int32(18535680)
L95:
	;
	goto L96
L96:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8602810, 0, 1))))
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v302 == int32(0) {
		v325 = v301
		v326 = v302
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v326-v325 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L98:
	;
	goto L97
L99:
	;
	if v301 != v302 {
		v325 = v301
		v326 = v302
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v310 = l1 + int32(1)
	v311 = int32(8602811)
	goto L101
L101:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))))
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))))
	if v315 == int32(0) {
		v325 = v314
		v326 = v315
		goto L98
	} else {
		goto L103
	}
L102:
	;
	v325 = v314
	v326 = v315
	goto L98
L103:
	;
	v318 = int32(1)
	if v314 == v315 {
		v310 = v310 + v318
		v311 = v311 + v318
		goto L101
	} else {
		goto L104
	}
L104:
	;
	goto L102
L105:
	;
	return int32(18535696)
L106:
	;
	goto L107
L107:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8467054, 0, 1))))
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v337 == int32(0) {
		v360 = v336
		v361 = v337
		goto L109
	} else {
		goto L110
	}
L108:
	;
	if v361-v360 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L109:
	;
	goto L108
L110:
	;
	if v336 != v337 {
		v360 = v336
		v361 = v337
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v345 = l1 + int32(1)
	v346 = int32(8467055)
	goto L112
L112:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	if v350 == int32(0) {
		v360 = v349
		v361 = v350
		goto L109
	} else {
		goto L114
	}
L113:
	;
	v360 = v349
	v361 = v350
	goto L109
L114:
	;
	v353 = int32(1)
	if v349 == v350 {
		v345 = v345 + v353
		v346 = v346 + v353
		goto L112
	} else {
		goto L115
	}
L115:
	;
	goto L113
L116:
	;
	return int32(18535712)
L117:
	;
	goto L118
L118:
	;
	v368 = int32(0)
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8467052, 0, 1))))
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v374 == v368 {
		v397 = v373
		v398 = v374
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v398-v397 != 0 {
		goto L127
	} else {
		goto L128
	}
L120:
	;
	goto L119
L121:
	;
	if v373 != v374 {
		v397 = v373
		v398 = v374
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v382 = l1 + int32(1)
	v383 = int32(8467053)
	goto L123
L123:
	;
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 1))))
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 1))))
	if v387 == int32(0) {
		v397 = v386
		v398 = v387
		goto L120
	} else {
		goto L125
	}
L124:
	;
	v397 = v386
	v398 = v387
	goto L120
L125:
	;
	v390 = int32(1)
	if v386 == v387 {
		v382 = v382 + v390
		v383 = v383 + v390
		goto L123
	} else {
		goto L126
	}
L126:
	;
	goto L124
L127:
	;
	v400 = v368
	goto L129
L128:
	;
	v400 = int32(18535728)
	goto L129
L129:
	;
	return v400
L130:
	;
	if l0&int32(2) == int32(0) {
		goto L138
	} else {
		goto L139
	}
L131:
	;
	v433 = v432 - v431
	goto L130
L132:
	;
	if v407 != v408 {
		v431 = v407
		v432 = v408
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v416 = l1 + int32(2)
	v417 = int32(8482842)
	goto L134
L134:
	;
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 1))))
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))))
	if v421 == int32(0) {
		v431 = v420
		v432 = v421
		goto L131
	} else {
		goto L136
	}
L135:
	;
	v431 = v420
	v432 = v421
	goto L131
L136:
	;
	v424 = int32(1)
	if v420 == v421 {
		v416 = v416 + v424
		v417 = v417 + v424
		goto L134
	} else {
		goto L137
	}
L137:
	;
	goto L135
L138:
	;
	if v433 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	goto L140
L140:
	;
	if v433 == int32(0) {
		goto L221
	} else {
		goto L222
	}
L141:
	;
	return int32(18535568)
L142:
	;
	goto L143
L143:
	;
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8442569, 0, 1))))
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v448 == int32(0) {
		v471 = v447
		v472 = v448
		goto L145
	} else {
		goto L146
	}
L144:
	;
	if v472-v471 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L145:
	;
	goto L144
L146:
	;
	if v447 != v448 {
		v471 = v447
		v472 = v448
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v456 = l1 + int32(2)
	v457 = int32(8442570)
	goto L148
L148:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 1))))
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 1))))
	if v461 == int32(0) {
		v471 = v460
		v472 = v461
		goto L145
	} else {
		goto L150
	}
L149:
	;
	v471 = v460
	v472 = v461
	goto L145
L150:
	;
	v464 = int32(1)
	if v460 == v461 {
		v456 = v456 + v464
		v457 = v457 + v464
		goto L148
	} else {
		goto L151
	}
L151:
	;
	goto L149
L152:
	;
	return int32(18535584)
L153:
	;
	goto L154
L154:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8416957, 0, 1))))
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v483 == int32(0) {
		v506 = v482
		v507 = v483
		goto L156
	} else {
		goto L157
	}
L155:
	;
	if v507-v506 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L156:
	;
	goto L155
L157:
	;
	if v482 != v483 {
		v506 = v482
		v507 = v483
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v491 = l1 + int32(2)
	v492 = int32(8416958)
	goto L159
L159:
	;
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 1))))
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 1))))
	if v496 == int32(0) {
		v506 = v495
		v507 = v496
		goto L156
	} else {
		goto L161
	}
L160:
	;
	v506 = v495
	v507 = v496
	goto L156
L161:
	;
	v499 = int32(1)
	if v495 == v496 {
		v491 = v491 + v499
		v492 = v492 + v499
		goto L159
	} else {
		goto L162
	}
L162:
	;
	goto L160
L163:
	;
	return int32(18535600)
L164:
	;
	goto L165
L165:
	;
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8481746, 0, 1))))
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v518 == int32(0) {
		v541 = v517
		v542 = v518
		goto L167
	} else {
		goto L168
	}
L166:
	;
	if v542-v541 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L167:
	;
	goto L166
L168:
	;
	if v517 != v518 {
		v541 = v517
		v542 = v518
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v526 = l1 + int32(2)
	v527 = int32(8481747)
	goto L170
L170:
	;
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 1))))
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	if v531 == int32(0) {
		v541 = v530
		v542 = v531
		goto L167
	} else {
		goto L172
	}
L171:
	;
	v541 = v530
	v542 = v531
	goto L167
L172:
	;
	v534 = int32(1)
	if v530 == v531 {
		v526 = v526 + v534
		v527 = v527 + v534
		goto L170
	} else {
		goto L173
	}
L173:
	;
	goto L171
L174:
	;
	return int32(18535664)
L175:
	;
	goto L176
L176:
	;
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8481739, 0, 1))))
	v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v553 == int32(0) {
		v576 = v552
		v577 = v553
		goto L178
	} else {
		goto L179
	}
L177:
	;
	if v577-v576 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L178:
	;
	goto L177
L179:
	;
	if v552 != v553 {
		v576 = v552
		v577 = v553
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v561 = l1 + int32(2)
	v562 = int32(8481740)
	goto L181
L181:
	;
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 1))))
	v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 1))))
	if v566 == int32(0) {
		v576 = v565
		v577 = v566
		goto L178
	} else {
		goto L183
	}
L182:
	;
	v576 = v565
	v577 = v566
	goto L178
L183:
	;
	v569 = int32(1)
	if v565 == v566 {
		v561 = v561 + v569
		v562 = v562 + v569
		goto L181
	} else {
		goto L184
	}
L184:
	;
	goto L182
L185:
	;
	return int32(18535680)
L186:
	;
	goto L187
L187:
	;
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8532152, 0, 1))))
	v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v588 == int32(0) {
		v611 = v587
		v612 = v588
		goto L189
	} else {
		goto L190
	}
L188:
	;
	if v612-v611 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L189:
	;
	goto L188
L190:
	;
	if v587 != v588 {
		v611 = v587
		v612 = v588
		goto L189
	} else {
		goto L191
	}
L191:
	;
	v596 = l1 + int32(2)
	v597 = int32(8532153)
	goto L192
L192:
	;
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))))
	v601 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 1))))
	if v601 == int32(0) {
		v611 = v600
		v612 = v601
		goto L189
	} else {
		goto L194
	}
L193:
	;
	v611 = v600
	v612 = v601
	goto L189
L194:
	;
	v604 = int32(1)
	if v600 == v601 {
		v596 = v596 + v604
		v597 = v597 + v604
		goto L192
	} else {
		goto L195
	}
L195:
	;
	goto L193
L196:
	;
	return int32(18535696)
L197:
	;
	goto L198
L198:
	;
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8573062, 0, 1))))
	v623 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v623 == int32(0) {
		v646 = v622
		v647 = v623
		goto L200
	} else {
		goto L201
	}
L199:
	;
	if v647-v646 == int32(0) {
		goto L207
	} else {
		goto L208
	}
L200:
	;
	goto L199
L201:
	;
	if v622 != v623 {
		v646 = v622
		v647 = v623
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v631 = l1 + int32(2)
	v632 = int32(8573063)
	goto L203
L203:
	;
	v635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 1))))
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 1))))
	if v636 == int32(0) {
		v646 = v635
		v647 = v636
		goto L200
	} else {
		goto L205
	}
L204:
	;
	v646 = v635
	v647 = v636
	goto L200
L205:
	;
	v639 = int32(1)
	if v635 == v636 {
		v631 = v631 + v639
		v632 = v632 + v639
		goto L203
	} else {
		goto L206
	}
L206:
	;
	goto L204
L207:
	;
	return int32(18535712)
L208:
	;
	goto L209
L209:
	;
	v654 = int32(0)
	v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8482835, 0, 1))))
	v660 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v660 == v654 {
		v683 = v659
		v684 = v660
		goto L211
	} else {
		goto L212
	}
L210:
	;
	if v684-v683 != 0 {
		goto L218
	} else {
		goto L219
	}
L211:
	;
	goto L210
L212:
	;
	if v659 != v660 {
		v683 = v659
		v684 = v660
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v668 = l1 + int32(2)
	v669 = int32(8482836)
	goto L214
L214:
	;
	v672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 1))))
	v673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 0, 1))))
	if v673 == int32(0) {
		v683 = v672
		v684 = v673
		goto L211
	} else {
		goto L216
	}
L215:
	;
	v683 = v672
	v684 = v673
	goto L211
L216:
	;
	v676 = int32(1)
	if v672 == v673 {
		v668 = v668 + v676
		v669 = v669 + v676
		goto L214
	} else {
		goto L217
	}
L217:
	;
	goto L215
L218:
	;
	v686 = v654
	goto L220
L219:
	;
	v686 = int32(18535728)
	goto L220
L220:
	;
	return v686
L221:
	;
	return int32(18535568)
L222:
	;
	goto L223
L223:
	;
	v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8482848, 0, 1))))
	v698 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v698 == int32(0) {
		v721 = v697
		v722 = v698
		goto L225
	} else {
		goto L226
	}
L224:
	;
	if v722-v721 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L225:
	;
	goto L224
L226:
	;
	if v697 != v698 {
		v721 = v697
		v722 = v698
		goto L225
	} else {
		goto L227
	}
L227:
	;
	v706 = l1 + int32(2)
	v707 = int32(8482849)
	goto L228
L228:
	;
	v710 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 1))))
	v711 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 1))))
	if v711 == int32(0) {
		v721 = v710
		v722 = v711
		goto L225
	} else {
		goto L230
	}
L229:
	;
	v721 = v710
	v722 = v711
	goto L225
L230:
	;
	v714 = int32(1)
	if v710 == v711 {
		v706 = v706 + v714
		v707 = v707 + v714
		goto L228
	} else {
		goto L231
	}
L231:
	;
	goto L229
L232:
	;
	return int32(18535568)
L233:
	;
	goto L234
L234:
	;
	v732 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8442569, 0, 1))))
	v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v733 == int32(0) {
		v756 = v732
		v757 = v733
		goto L236
	} else {
		goto L237
	}
L235:
	;
	if v757-v756 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L236:
	;
	goto L235
L237:
	;
	if v732 != v733 {
		v756 = v732
		v757 = v733
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v741 = l1 + int32(2)
	v742 = int32(8442570)
	goto L239
L239:
	;
	v745 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 1))))
	v746 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 0, 1))))
	if v746 == int32(0) {
		v756 = v745
		v757 = v746
		goto L236
	} else {
		goto L241
	}
L240:
	;
	v756 = v745
	v757 = v746
	goto L236
L241:
	;
	v749 = int32(1)
	if v745 == v746 {
		v741 = v741 + v749
		v742 = v742 + v749
		goto L239
	} else {
		goto L242
	}
L242:
	;
	goto L240
L243:
	;
	return int32(18535584)
L244:
	;
	goto L245
L245:
	;
	v767 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8623839, 0, 1))))
	v768 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v768 == int32(0) {
		v791 = v767
		v792 = v768
		goto L247
	} else {
		goto L248
	}
L246:
	;
	if v792-v791 == int32(0) {
		goto L254
	} else {
		goto L255
	}
L247:
	;
	goto L246
L248:
	;
	if v767 != v768 {
		v791 = v767
		v792 = v768
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v776 = l1 + int32(2)
	v777 = int32(8623840)
	goto L250
L250:
	;
	v780 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 1))))
	v781 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 1))))
	if v781 == int32(0) {
		v791 = v780
		v792 = v781
		goto L247
	} else {
		goto L252
	}
L251:
	;
	v791 = v780
	v792 = v781
	goto L247
L252:
	;
	v784 = int32(1)
	if v780 == v781 {
		v776 = v776 + v784
		v777 = v777 + v784
		goto L250
	} else {
		goto L253
	}
L253:
	;
	goto L251
L254:
	;
	return int32(18535584)
L255:
	;
	goto L256
L256:
	;
	v802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8416957, 0, 1))))
	v803 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v803 == int32(0) {
		v826 = v802
		v827 = v803
		goto L258
	} else {
		goto L259
	}
L257:
	;
	if v827-v826 == int32(0) {
		goto L265
	} else {
		goto L266
	}
L258:
	;
	goto L257
L259:
	;
	if v802 != v803 {
		v826 = v802
		v827 = v803
		goto L258
	} else {
		goto L260
	}
L260:
	;
	v811 = l1 + int32(2)
	v812 = int32(8416958)
	goto L261
L261:
	;
	v815 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 0, 1))))
	v816 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 1))))
	if v816 == int32(0) {
		v826 = v815
		v827 = v816
		goto L258
	} else {
		goto L263
	}
L262:
	;
	v826 = v815
	v827 = v816
	goto L258
L263:
	;
	v819 = int32(1)
	if v815 == v816 {
		v811 = v811 + v819
		v812 = v812 + v819
		goto L261
	} else {
		goto L264
	}
L264:
	;
	goto L262
L265:
	;
	return int32(18535600)
L266:
	;
	goto L267
L267:
	;
	v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8416979, 0, 1))))
	v838 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v838 == int32(0) {
		v861 = v837
		v862 = v838
		goto L269
	} else {
		goto L270
	}
L268:
	;
	if v862-v861 == int32(0) {
		goto L276
	} else {
		goto L277
	}
L269:
	;
	goto L268
L270:
	;
	if v837 != v838 {
		v861 = v837
		v862 = v838
		goto L269
	} else {
		goto L271
	}
L271:
	;
	v846 = l1 + int32(2)
	v847 = int32(8416980)
	goto L272
L272:
	;
	v850 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 0, 1))))
	v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 0, 1))))
	if v851 == int32(0) {
		v861 = v850
		v862 = v851
		goto L269
	} else {
		goto L274
	}
L273:
	;
	v861 = v850
	v862 = v851
	goto L269
L274:
	;
	v854 = int32(1)
	if v850 == v851 {
		v846 = v846 + v854
		v847 = v847 + v854
		goto L272
	} else {
		goto L275
	}
L275:
	;
	goto L273
L276:
	;
	return int32(18535600)
L277:
	;
	goto L278
L278:
	;
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8574620, 0, 1))))
	v873 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v873 == int32(0) {
		v896 = v872
		v897 = v873
		goto L280
	} else {
		goto L281
	}
L279:
	;
	if v897-v896 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L280:
	;
	goto L279
L281:
	;
	if v872 != v873 {
		v896 = v872
		v897 = v873
		goto L280
	} else {
		goto L282
	}
L282:
	;
	v881 = l1 + int32(2)
	v882 = int32(8574621)
	goto L283
L283:
	;
	v885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 0, 1))))
	v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 0, 1))))
	if v886 == int32(0) {
		v896 = v885
		v897 = v886
		goto L280
	} else {
		goto L285
	}
L284:
	;
	v896 = v885
	v897 = v886
	goto L280
L285:
	;
	v889 = int32(1)
	if v885 == v886 {
		v881 = v881 + v889
		v882 = v882 + v889
		goto L283
	} else {
		goto L286
	}
L286:
	;
	goto L284
L287:
	;
	return int32(18535616)
L288:
	;
	goto L289
L289:
	;
	v907 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8470862, 0, 1))))
	v908 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v908 == int32(0) {
		v931 = v907
		v932 = v908
		goto L291
	} else {
		goto L292
	}
L290:
	;
	if v932-v931 == int32(0) {
		goto L298
	} else {
		goto L299
	}
L291:
	;
	goto L290
L292:
	;
	if v907 != v908 {
		v931 = v907
		v932 = v908
		goto L291
	} else {
		goto L293
	}
L293:
	;
	v916 = l1 + int32(2)
	v917 = int32(8470863)
	goto L294
L294:
	;
	v920 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 0, 1))))
	v921 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 0, 1))))
	if v921 == int32(0) {
		v931 = v920
		v932 = v921
		goto L291
	} else {
		goto L296
	}
L295:
	;
	v931 = v920
	v932 = v921
	goto L291
L296:
	;
	v924 = int32(1)
	if v920 == v921 {
		v916 = v916 + v924
		v917 = v917 + v924
		goto L294
	} else {
		goto L297
	}
L297:
	;
	goto L295
L298:
	;
	return int32(18535632)
L299:
	;
	goto L300
L300:
	;
	v942 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8641963, 0, 1))))
	v943 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v943 == int32(0) {
		v966 = v942
		v967 = v943
		goto L302
	} else {
		goto L303
	}
L301:
	;
	if v967-v966 == int32(0) {
		goto L309
	} else {
		goto L310
	}
L302:
	;
	goto L301
L303:
	;
	if v942 != v943 {
		v966 = v942
		v967 = v943
		goto L302
	} else {
		goto L304
	}
L304:
	;
	v951 = l1 + int32(2)
	v952 = int32(8641964)
	goto L305
L305:
	;
	v955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 0, 1))))
	v956 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 0, 1))))
	if v956 == int32(0) {
		v966 = v955
		v967 = v956
		goto L302
	} else {
		goto L307
	}
L306:
	;
	v966 = v955
	v967 = v956
	goto L302
L307:
	;
	v959 = int32(1)
	if v955 == v956 {
		v951 = v951 + v959
		v952 = v952 + v959
		goto L305
	} else {
		goto L308
	}
L308:
	;
	goto L306
L309:
	;
	return int32(18535648)
L310:
	;
	goto L311
L311:
	;
	v977 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8481746, 0, 1))))
	v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v978 == int32(0) {
		v1001 = v977
		v1002 = v978
		goto L313
	} else {
		goto L314
	}
L312:
	;
	if v1002-v1001 == int32(0) {
		goto L320
	} else {
		goto L321
	}
L313:
	;
	goto L312
L314:
	;
	if v977 != v978 {
		v1001 = v977
		v1002 = v978
		goto L313
	} else {
		goto L315
	}
L315:
	;
	v986 = l1 + int32(2)
	v987 = int32(8481747)
	goto L316
L316:
	;
	v990 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 0, 1))))
	v991 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 0, 1))))
	if v991 == int32(0) {
		v1001 = v990
		v1002 = v991
		goto L313
	} else {
		goto L318
	}
L317:
	;
	v1001 = v990
	v1002 = v991
	goto L313
L318:
	;
	v994 = int32(1)
	if v990 == v991 {
		v986 = v986 + v994
		v987 = v987 + v994
		goto L316
	} else {
		goto L319
	}
L319:
	;
	goto L317
L320:
	;
	return int32(18535664)
L321:
	;
	goto L322
L322:
	;
	v1012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8477926, 0, 1))))
	v1013 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v1013 == int32(0) {
		v1036 = v1012
		v1037 = v1013
		goto L324
	} else {
		goto L325
	}
L323:
	;
	if v1037-v1036 == int32(0) {
		goto L331
	} else {
		goto L332
	}
L324:
	;
	goto L323
L325:
	;
	if v1012 != v1013 {
		v1036 = v1012
		v1037 = v1013
		goto L324
	} else {
		goto L326
	}
L326:
	;
	v1021 = l1 + int32(2)
	v1022 = int32(8477927)
	goto L327
L327:
	;
	v1025 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 1))))
	v1026 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 0, 1))))
	if v1026 == int32(0) {
		v1036 = v1025
		v1037 = v1026
		goto L324
	} else {
		goto L329
	}
L328:
	;
	v1036 = v1025
	v1037 = v1026
	goto L324
L329:
	;
	v1029 = int32(1)
	if v1025 == v1026 {
		v1021 = v1021 + v1029
		v1022 = v1022 + v1029
		goto L327
	} else {
		goto L330
	}
L330:
	;
	goto L328
L331:
	;
	return int32(18535664)
L332:
	;
	goto L333
L333:
	;
	v1047 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8481739, 0, 1))))
	v1048 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v1048 == int32(0) {
		v1071 = v1047
		v1072 = v1048
		goto L335
	} else {
		goto L336
	}
L334:
	;
	if v1072-v1071 == int32(0) {
		goto L342
	} else {
		goto L343
	}
L335:
	;
	goto L334
L336:
	;
	if v1047 != v1048 {
		v1071 = v1047
		v1072 = v1048
		goto L335
	} else {
		goto L337
	}
L337:
	;
	v1056 = l1 + int32(2)
	v1057 = int32(8481740)
	goto L338
L338:
	;
	v1060 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 0, 1))))
	v1061 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 0, 1))))
	if v1061 == int32(0) {
		v1071 = v1060
		v1072 = v1061
		goto L335
	} else {
		goto L340
	}
L339:
	;
	v1071 = v1060
	v1072 = v1061
	goto L335
L340:
	;
	v1064 = int32(1)
	if v1060 == v1061 {
		v1056 = v1056 + v1064
		v1057 = v1057 + v1064
		goto L338
	} else {
		goto L341
	}
L341:
	;
	goto L339
L342:
	;
	return int32(18535680)
L343:
	;
	goto L344
L344:
	;
	v1082 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8477920, 0, 1))))
	v1083 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v1083 == int32(0) {
		v1106 = v1082
		v1107 = v1083
		goto L346
	} else {
		goto L347
	}
L345:
	;
	if v1107-v1106 == int32(0) {
		goto L353
	} else {
		goto L354
	}
L346:
	;
	goto L345
L347:
	;
	if v1082 != v1083 {
		v1106 = v1082
		v1107 = v1083
		goto L346
	} else {
		goto L348
	}
L348:
	;
	v1091 = l1 + int32(2)
	v1092 = int32(8477921)
	goto L349
L349:
	;
	v1095 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 0, 1))))
	v1096 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091)), 0, 1))))
	if v1096 == int32(0) {
		v1106 = v1095
		v1107 = v1096
		goto L346
	} else {
		goto L351
	}
L350:
	;
	v1106 = v1095
	v1107 = v1096
	goto L346
L351:
	;
	v1099 = int32(1)
	if v1095 == v1096 {
		v1091 = v1091 + v1099
		v1092 = v1092 + v1099
		goto L349
	} else {
		goto L352
	}
L352:
	;
	goto L350
L353:
	;
	return int32(18535680)
L354:
	;
	goto L355
L355:
	;
	v1117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8532152, 0, 1))))
	v1118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v1118 == int32(0) {
		v1141 = v1117
		v1142 = v1118
		goto L357
	} else {
		goto L358
	}
L356:
	;
	if v1142-v1141 == int32(0) {
		goto L364
	} else {
		goto L365
	}
L357:
	;
	goto L356
L358:
	;
	if v1117 != v1118 {
		v1141 = v1117
		v1142 = v1118
		goto L357
	} else {
		goto L359
	}
L359:
	;
	v1126 = l1 + int32(2)
	v1127 = int32(8532153)
	goto L360
L360:
	;
	v1130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 1))))
	v1131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 0, 1))))
	if v1131 == int32(0) {
		v1141 = v1130
		v1142 = v1131
		goto L357
	} else {
		goto L362
	}
L361:
	;
	v1141 = v1130
	v1142 = v1131
	goto L357
L362:
	;
	v1134 = int32(1)
	if v1130 == v1131 {
		v1126 = v1126 + v1134
		v1127 = v1127 + v1134
		goto L360
	} else {
		goto L363
	}
L363:
	;
	goto L361
L364:
	;
	return int32(18535696)
L365:
	;
	goto L366
L366:
	;
	v1152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8602810, 0, 1))))
	v1153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v1153 == int32(0) {
		v1176 = v1152
		v1177 = v1153
		goto L368
	} else {
		goto L369
	}
L367:
	;
	if v1177-v1176 == int32(0) {
		goto L375
	} else {
		goto L376
	}
L368:
	;
	goto L367
L369:
	;
	if v1152 != v1153 {
		v1176 = v1152
		v1177 = v1153
		goto L368
	} else {
		goto L370
	}
L370:
	;
	v1161 = l1 + int32(2)
	v1162 = int32(8602811)
	goto L371
L371:
	;
	v1165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 0, 1))))
	v1166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1161)), 0, 1))))
	if v1166 == int32(0) {
		v1176 = v1165
		v1177 = v1166
		goto L368
	} else {
		goto L373
	}
L372:
	;
	v1176 = v1165
	v1177 = v1166
	goto L368
L373:
	;
	v1169 = int32(1)
	if v1165 == v1166 {
		v1161 = v1161 + v1169
		v1162 = v1162 + v1169
		goto L371
	} else {
		goto L374
	}
L374:
	;
	goto L372
L375:
	;
	return int32(18535696)
L376:
	;
	goto L377
L377:
	;
	v1187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8573062, 0, 1))))
	v1188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v1188 == int32(0) {
		v1211 = v1187
		v1212 = v1188
		goto L379
	} else {
		goto L380
	}
L378:
	;
	if v1212-v1211 == int32(0) {
		goto L386
	} else {
		goto L387
	}
L379:
	;
	goto L378
L380:
	;
	if v1187 != v1188 {
		v1211 = v1187
		v1212 = v1188
		goto L379
	} else {
		goto L381
	}
L381:
	;
	v1196 = l1 + int32(2)
	v1197 = int32(8573063)
	goto L382
L382:
	;
	v1200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 1))))
	v1201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 0, 1))))
	if v1201 == int32(0) {
		v1211 = v1200
		v1212 = v1201
		goto L379
	} else {
		goto L384
	}
L383:
	;
	v1211 = v1200
	v1212 = v1201
	goto L379
L384:
	;
	v1204 = int32(1)
	if v1200 == v1201 {
		v1196 = v1196 + v1204
		v1197 = v1197 + v1204
		goto L382
	} else {
		goto L385
	}
L385:
	;
	goto L383
L386:
	;
	return int32(18535712)
L387:
	;
	goto L388
L388:
	;
	v1222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8467054, 0, 1))))
	v1223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v1223 == int32(0) {
		v1246 = v1222
		v1247 = v1223
		goto L390
	} else {
		goto L391
	}
L389:
	;
	if v1247-v1246 == int32(0) {
		goto L397
	} else {
		goto L398
	}
L390:
	;
	goto L389
L391:
	;
	if v1222 != v1223 {
		v1246 = v1222
		v1247 = v1223
		goto L390
	} else {
		goto L392
	}
L392:
	;
	v1231 = l1 + int32(2)
	v1232 = int32(8467055)
	goto L393
L393:
	;
	v1235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 0, 1))))
	v1236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 0, 1))))
	if v1236 == int32(0) {
		v1246 = v1235
		v1247 = v1236
		goto L390
	} else {
		goto L395
	}
L394:
	;
	v1246 = v1235
	v1247 = v1236
	goto L390
L395:
	;
	v1239 = int32(1)
	if v1235 == v1236 {
		v1231 = v1231 + v1239
		v1232 = v1232 + v1239
		goto L393
	} else {
		goto L396
	}
L396:
	;
	goto L394
L397:
	;
	return int32(18535712)
L398:
	;
	goto L399
L399:
	;
	v1257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8482835, 0, 1))))
	v1258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v1258 == int32(0) {
		v1281 = v1257
		v1282 = v1258
		goto L401
	} else {
		goto L402
	}
L400:
	;
	if v1282-v1281 == int32(0) {
		goto L408
	} else {
		goto L409
	}
L401:
	;
	goto L400
L402:
	;
	if v1257 != v1258 {
		v1281 = v1257
		v1282 = v1258
		goto L401
	} else {
		goto L403
	}
L403:
	;
	v1266 = l1 + int32(2)
	v1267 = int32(8482836)
	goto L404
L404:
	;
	v1270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267)), 0, 1))))
	v1271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 0, 1))))
	if v1271 == int32(0) {
		v1281 = v1270
		v1282 = v1271
		goto L401
	} else {
		goto L406
	}
L405:
	;
	v1281 = v1270
	v1282 = v1271
	goto L401
L406:
	;
	v1274 = int32(1)
	if v1270 == v1271 {
		v1266 = v1266 + v1274
		v1267 = v1267 + v1274
		goto L404
	} else {
		goto L407
	}
L407:
	;
	goto L405
L408:
	;
	return int32(18535728)
L409:
	;
	goto L410
L410:
	;
	v1289 = int32(0)
	v1294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8467052, 0, 1))))
	v1295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if v1295 == v1289 {
		v1318 = v1294
		v1319 = v1295
		goto L412
	} else {
		goto L413
	}
L411:
	;
	if v1319-v1318 != 0 {
		goto L419
	} else {
		goto L420
	}
L412:
	;
	goto L411
L413:
	;
	if v1294 != v1295 {
		v1318 = v1294
		v1319 = v1295
		goto L412
	} else {
		goto L414
	}
L414:
	;
	v1303 = l1 + int32(2)
	v1304 = int32(8467053)
	goto L415
L415:
	;
	v1307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 0, 1))))
	v1308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 0, 1))))
	if v1308 == int32(0) {
		v1318 = v1307
		v1319 = v1308
		goto L412
	} else {
		goto L417
	}
L416:
	;
	v1318 = v1307
	v1319 = v1308
	goto L412
L417:
	;
	v1311 = int32(1)
	if v1307 == v1308 {
		v1303 = v1303 + v1311
		v1304 = v1304 + v1311
		goto L415
	} else {
		goto L418
	}
L418:
	;
	goto L416
L419:
	;
	v1321 = v1289
	goto L421
L420:
	;
	v1321 = int32(18535728)
	goto L421
L421:
	;
	return v1321
}
func F_wolfssl_recv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v5 = F_vio_read(m, l3, l1, l2)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			v10 = v5
		} else {
			v10 = int32(-5)
		}
		return v10
	}
}
func F_wolfssl_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v478 int32
	_ = v478
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v540 int32
	_ = v540
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-401)
	v15 = l2 & int32(65535)
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 836, 2))))
	if base.Ui32(v15) < base.Ui32(v16) {
		v540 = v13
		m.G0 = v11 + int32(16)
		return v540
	} else {
		v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 838, 2))))
		if base.Ui32(v18) < base.Ui32(v15) {
			v540 = v13
			m.G0 = v11 + int32(16)
			return v540
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			if v21&int32(768) == int32(256) {
				v540 = int32(-344)
				m.G0 = v11 + int32(16)
				return v540
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v26&int32(-50331649) | int32(16777216)
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))))
				if v32 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = l4
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = l2
					v50 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))) = uint8(v50)
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v53 | int32(1073741824)
					v57 = F_AllocateSuites(m, l0)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						if v57 != 0 {
							v59 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v59
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v59
							v540 = v59
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
							v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v68)
							v71 = v11 + int32(14)
							v72 = int32(1)
							v77 = int32(base.Ui32(v66)>>(uint(int32(30))%32)) & v72
							v79 = int32(base.Ui32(v66) >> (uint(int32(31)) % 32))
							v83 = int32(base.Ui32(v66)>>(uint(int32(29))%32)) & v72
							if v65 == int32(0) {
							} else {
								v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 348, 1))))
								if v108&int32(1) != 0 {
								} else {
									v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
									v112 = int32(3)
									v113 = base.B2i32(v111 == v112)
									v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
									v117 = v113 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v114))
									if base.B2i32(base.Ui32(v112) < base.Ui32(v114))&v113 != 0 {
										v121 = int32(531)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 2))) = uint16(v121)
										v128 = int32(275)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 6, 2))) = uint16(v128)
										v133 = int32(787)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(8))), 0, 2))) = uint16(v133)
										v141 = int32(1)
										v143 = int32(6)
									} else {
										v141 = int32(1)
										v143 = int32(0)
									}
									v144 = int32(0)
									v153 = base.B2i32(v83 != v144) & v117
									if v153 == v144 {
										v172 = v143
										v175 = v144
									} else {
										v157 = v65 + int32(4)
										v159 = int32(11456)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v143)), 0, 2))) = uint16(v159)
										v162 = v143 + int32(2)
										if v141 == int32(0) {
											v172 = v162
											v175 = int32(0)
										} else {
											v167 = int32(11200)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v157)), 0, 2))) = uint16(v167)
											v172 = v143 + int32(4)
											v175 = int32(1)
										}
									}
									v176 = int32(0)
									v178 = int32(1) & (base.B2i32(v67&v72 == v144) | base.B2i32(int32(base.Ui32(v66)>>(uint(int32(8))%32))&int32(3) != v144))
									v182 = (v178 | base.B2i32(v79 != v176)) & v117
									if v182 == v176 {
										v198 = v172
										v200 = v144
									} else {
										v186 = int32(12480)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v172)), 4, 2))) = uint16(v186)
										v189 = v172 + int32(2)
										if v141 == int32(0) {
											v198 = v189
											v200 = v144
										} else {
											v193 = int32(12224)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v189)), 4, 2))) = uint16(v193)
											v198 = v172 + int32(4)
											v200 = int32(1)
										}
									}
									v201 = v117 & v178
									v202 = int32(0)
									v207 = v178 & (base.B2i32(v77 != v202) & v117)
									if v207 == v202 {
										v226 = v198
										v229 = v202
									} else {
										v211 = v65 + int32(4)
										v213 = int32(40704)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v198)), 0, 2))) = uint16(v213)
										v216 = v198 + int32(2)
										if v141 == int32(0) {
											v226 = v216
											v229 = int32(0)
										} else {
											v221 = int32(40448)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v211)), 0, 2))) = uint16(v221)
											v226 = v198 + int32(4)
											v229 = int32(1)
										}
									}
									v232 = int32(1) & v201
									if v232 == int32(0) {
										v250 = v226
										v252 = v202
									} else {
										v236 = v65 + int32(4)
										v238 = int32(40192)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v226)), 0, 2))) = uint16(v238)
										v241 = v226 + int32(2)
										if v141 == int32(0) {
											v250 = v241
											v252 = v202
										} else {
											v245 = int32(39936)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v236)), 0, 2))) = uint16(v245)
											v250 = v226 + int32(4)
											v252 = int32(1)
										}
									}
									if v153 != 0 {
										v255 = int32(43468)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v250)), 4, 2))) = uint16(v255)
										v259 = v250 + int32(2)
									} else {
										v259 = v250
									}
									if v182 != 0 {
										v261 = int32(43212)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v259)), 4, 2))) = uint16(v261)
										v265 = v259 + int32(2)
									} else {
										v265 = v259
									}
									if v201 != 0 {
										v267 = int32(43724)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v265)), 4, 2))) = uint16(v267)
										v271 = v265 + int32(2)
									} else {
										v271 = v265
									}
									if v200 != 0 {
										v273 = int32(10176)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v271)), 4, 2))) = uint16(v273)
										v277 = v271 + int32(2)
									} else {
										v277 = v271
									}
									if v175 != 0 {
										v279 = int32(9152)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v277)), 4, 2))) = uint16(v279)
										v283 = v277 + int32(2)
									} else {
										v283 = v277
									}
									if v182 != 0 {
										v287 = int32(10432)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v283)), 4, 2))) = uint16(v287)
										v291 = v283 + int32(2)
									} else {
										v291 = v283
									}
									v292 = base.B2i32(v114 != int32(0)) & v113
									if v153 != 0 {
										v294 = int32(9408)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v291)), 4, 2))) = uint16(v294)
										v298 = v291 + int32(2)
									} else {
										v298 = v291
									}
									v301 = base.B2i32(v83 != int32(0)) & v292
									v304 = v301 & int32(1)
									if v304 != 0 {
										v306 = int32(2752)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v298)), 4, 2))) = uint16(v306)
										v310 = v298 + int32(2)
									} else {
										v310 = v298
									}
									if v141&v301 == int32(0) {
										v321 = v310
									} else {
										v317 = int32(2496)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v310)), 4, 2))) = uint16(v317)
										v321 = v310 + int32(2)
									}
									if v304 != 0 {
										v325 = int32(2240)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v321&int32(65535))), 4, 2))) = uint16(v325)
										v329 = v321 + int32(2)
									} else {
										v329 = v321
									}
									v333 = (v178 | base.B2i32(v79 != int32(0))) & v292
									v336 = v333 & int32(1)
									if v336 != 0 {
										v340 = int32(5312)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v329&int32(65535))), 4, 2))) = uint16(v340)
										v344 = v329 + int32(2)
									} else {
										v344 = v329
									}
									if v333&v141 == int32(0) {
										v357 = v344
									} else {
										v353 = int32(5056)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v344&int32(65535))), 4, 2))) = uint16(v353)
										v357 = v344 + int32(2)
									}
									if v336 != 0 {
										v361 = int32(4800)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v357&int32(65535))), 4, 2))) = uint16(v361)
										v365 = v357 + int32(2)
									} else {
										v365 = v357
									}
									if v207 != 0 {
										v369 = int32(27392)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v365&int32(65535))), 4, 2))) = uint16(v369)
										v373 = v365 + int32(2)
									} else {
										v373 = v365
									}
									if v229 != 0 {
										v377 = int32(26368)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v373&int32(65535))), 4, 2))) = uint16(v377)
										v381 = v373 + int32(2)
									} else {
										v381 = v373
									}
									v385 = v178 & (base.B2i32(v77 != int32(0)) & v292)
									v388 = v385 & int32(1)
									if v388 != 0 {
										v392 = int32(14592)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v381&int32(65535))), 4, 2))) = uint16(v392)
										v396 = v381 + int32(2)
									} else {
										v396 = v381
									}
									if v385&v141 == int32(0) {
										v409 = v396
									} else {
										v405 = int32(13056)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v396&int32(65535))), 4, 2))) = uint16(v405)
										v409 = v396 + int32(2)
									}
									if v388 != 0 {
										v413 = int32(5632)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v409&int32(65535))), 4, 2))) = uint16(v413)
										v417 = v409 + int32(2)
									} else {
										v417 = v409
									}
									if v232 != 0 {
										v421 = int32(15616)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v417&int32(65535))), 4, 2))) = uint16(v421)
										v425 = v417 + int32(2)
									} else {
										v425 = v417
									}
									if v252 != 0 {
										v430 = int32(15360)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v425&int32(65535))), 4, 2))) = uint16(v430)
										v434 = v425 + int32(2)
									} else {
										v434 = v425
									}
									v437 = int32(1) & (v178 & v292)
									if v437 == int32(0) {
										v449 = v434
									} else {
										v445 = int32(13568)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v434&int32(65535))), 4, 2))) = uint16(v445)
										v449 = v434 + int32(2)
									}
									if v437&v141 == int32(0) {
										v462 = v449
									} else {
										v458 = int32(12032)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v449&int32(65535))), 4, 2))) = uint16(v458)
										v462 = v449 + int32(2)
									}
									if v153 != 0 {
										v466 = int32(5324)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v462&int32(65535))), 4, 2))) = uint16(v466)
										v470 = v462 + int32(2)
									} else {
										v470 = v462
									}
									if v182 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v470&int32(65535))), 4, 4))) = int32(365695948)
										v478 = v470 + int32(4)
									} else {
										v478 = v470
									}
									if int32(1)&v178 == int32(0) {
										v493 = v478
									} else {
										v489 = int32(2560)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v478&int32(65535))), 4, 2))) = uint16(v489)
										v493 = v478 + int32(2)
									}
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v493)
									v495 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))))
									if v495 != 0 {
									} else {
										v496 = int32(1800)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 312, 2))) = uint16(v496)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 304, 8))) = int64(216739047832617734)
										if v117 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 322, 4))) = int32(151520264)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 314, 8))) = int64(722833272295917064)
											v508 = int32(22)
										} else {
											v508 = int32(10)
										}
										v509 = v508 + (v65 + int32(304))
										v510 = int32(258)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 8, 2))) = uint16(v510)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 8))) = int64(72903135676662022)
										v515 = v508 + int32(10)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))) = uint16(v515)
									}
								}
							}
							v540 = v50
						}
						m.G0 = v11 + int32(16)
						return v540
					}
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
					if v35 != 0 {
						F_wolfSSL_Free(m, v35)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
							if v40 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = l4
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = l2
								v50 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))) = uint8(v50)
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v53 | int32(1073741824)
								v57 = F_AllocateSuites(m, l0)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									if v57 != 0 {
										v59 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v59
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v59
										v540 = v59
									} else {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
										v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v68)
										v71 = v11 + int32(14)
										v72 = int32(1)
										v77 = int32(base.Ui32(v66)>>(uint(int32(30))%32)) & v72
										v79 = int32(base.Ui32(v66) >> (uint(int32(31)) % 32))
										v83 = int32(base.Ui32(v66)>>(uint(int32(29))%32)) & v72
										if v65 == int32(0) {
										} else {
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 348, 1))))
											if v108&int32(1) != 0 {
											} else {
												v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
												v112 = int32(3)
												v113 = base.B2i32(v111 == v112)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
												v117 = v113 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v114))
												if base.B2i32(base.Ui32(v112) < base.Ui32(v114))&v113 != 0 {
													v121 = int32(531)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 2))) = uint16(v121)
													v128 = int32(275)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 6, 2))) = uint16(v128)
													v133 = int32(787)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(8))), 0, 2))) = uint16(v133)
													v141 = int32(1)
													v143 = int32(6)
												} else {
													v141 = int32(1)
													v143 = int32(0)
												}
												v144 = int32(0)
												v153 = base.B2i32(v83 != v144) & v117
												if v153 == v144 {
													v172 = v143
													v175 = v144
												} else {
													v157 = v65 + int32(4)
													v159 = int32(11456)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v143)), 0, 2))) = uint16(v159)
													v162 = v143 + int32(2)
													if v141 == int32(0) {
														v172 = v162
														v175 = int32(0)
													} else {
														v167 = int32(11200)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v157)), 0, 2))) = uint16(v167)
														v172 = v143 + int32(4)
														v175 = int32(1)
													}
												}
												v176 = int32(0)
												v178 = int32(1) & (base.B2i32(v67&v72 == v144) | base.B2i32(int32(base.Ui32(v66)>>(uint(int32(8))%32))&int32(3) != v144))
												v182 = (v178 | base.B2i32(v79 != v176)) & v117
												if v182 == v176 {
													v198 = v172
													v200 = v144
												} else {
													v186 = int32(12480)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v172)), 4, 2))) = uint16(v186)
													v189 = v172 + int32(2)
													if v141 == int32(0) {
														v198 = v189
														v200 = v144
													} else {
														v193 = int32(12224)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v189)), 4, 2))) = uint16(v193)
														v198 = v172 + int32(4)
														v200 = int32(1)
													}
												}
												v201 = v117 & v178
												v202 = int32(0)
												v207 = v178 & (base.B2i32(v77 != v202) & v117)
												if v207 == v202 {
													v226 = v198
													v229 = v202
												} else {
													v211 = v65 + int32(4)
													v213 = int32(40704)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v198)), 0, 2))) = uint16(v213)
													v216 = v198 + int32(2)
													if v141 == int32(0) {
														v226 = v216
														v229 = int32(0)
													} else {
														v221 = int32(40448)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v211)), 0, 2))) = uint16(v221)
														v226 = v198 + int32(4)
														v229 = int32(1)
													}
												}
												v232 = int32(1) & v201
												if v232 == int32(0) {
													v250 = v226
													v252 = v202
												} else {
													v236 = v65 + int32(4)
													v238 = int32(40192)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v226)), 0, 2))) = uint16(v238)
													v241 = v226 + int32(2)
													if v141 == int32(0) {
														v250 = v241
														v252 = v202
													} else {
														v245 = int32(39936)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v236)), 0, 2))) = uint16(v245)
														v250 = v226 + int32(4)
														v252 = int32(1)
													}
												}
												if v153 != 0 {
													v255 = int32(43468)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v250)), 4, 2))) = uint16(v255)
													v259 = v250 + int32(2)
												} else {
													v259 = v250
												}
												if v182 != 0 {
													v261 = int32(43212)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v259)), 4, 2))) = uint16(v261)
													v265 = v259 + int32(2)
												} else {
													v265 = v259
												}
												if v201 != 0 {
													v267 = int32(43724)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v265)), 4, 2))) = uint16(v267)
													v271 = v265 + int32(2)
												} else {
													v271 = v265
												}
												if v200 != 0 {
													v273 = int32(10176)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v271)), 4, 2))) = uint16(v273)
													v277 = v271 + int32(2)
												} else {
													v277 = v271
												}
												if v175 != 0 {
													v279 = int32(9152)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v277)), 4, 2))) = uint16(v279)
													v283 = v277 + int32(2)
												} else {
													v283 = v277
												}
												if v182 != 0 {
													v287 = int32(10432)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v283)), 4, 2))) = uint16(v287)
													v291 = v283 + int32(2)
												} else {
													v291 = v283
												}
												v292 = base.B2i32(v114 != int32(0)) & v113
												if v153 != 0 {
													v294 = int32(9408)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v291)), 4, 2))) = uint16(v294)
													v298 = v291 + int32(2)
												} else {
													v298 = v291
												}
												v301 = base.B2i32(v83 != int32(0)) & v292
												v304 = v301 & int32(1)
												if v304 != 0 {
													v306 = int32(2752)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v298)), 4, 2))) = uint16(v306)
													v310 = v298 + int32(2)
												} else {
													v310 = v298
												}
												if v141&v301 == int32(0) {
													v321 = v310
												} else {
													v317 = int32(2496)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v310)), 4, 2))) = uint16(v317)
													v321 = v310 + int32(2)
												}
												if v304 != 0 {
													v325 = int32(2240)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v321&int32(65535))), 4, 2))) = uint16(v325)
													v329 = v321 + int32(2)
												} else {
													v329 = v321
												}
												v333 = (v178 | base.B2i32(v79 != int32(0))) & v292
												v336 = v333 & int32(1)
												if v336 != 0 {
													v340 = int32(5312)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v329&int32(65535))), 4, 2))) = uint16(v340)
													v344 = v329 + int32(2)
												} else {
													v344 = v329
												}
												if v333&v141 == int32(0) {
													v357 = v344
												} else {
													v353 = int32(5056)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v344&int32(65535))), 4, 2))) = uint16(v353)
													v357 = v344 + int32(2)
												}
												if v336 != 0 {
													v361 = int32(4800)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v357&int32(65535))), 4, 2))) = uint16(v361)
													v365 = v357 + int32(2)
												} else {
													v365 = v357
												}
												if v207 != 0 {
													v369 = int32(27392)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v365&int32(65535))), 4, 2))) = uint16(v369)
													v373 = v365 + int32(2)
												} else {
													v373 = v365
												}
												if v229 != 0 {
													v377 = int32(26368)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v373&int32(65535))), 4, 2))) = uint16(v377)
													v381 = v373 + int32(2)
												} else {
													v381 = v373
												}
												v385 = v178 & (base.B2i32(v77 != int32(0)) & v292)
												v388 = v385 & int32(1)
												if v388 != 0 {
													v392 = int32(14592)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v381&int32(65535))), 4, 2))) = uint16(v392)
													v396 = v381 + int32(2)
												} else {
													v396 = v381
												}
												if v385&v141 == int32(0) {
													v409 = v396
												} else {
													v405 = int32(13056)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v396&int32(65535))), 4, 2))) = uint16(v405)
													v409 = v396 + int32(2)
												}
												if v388 != 0 {
													v413 = int32(5632)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v409&int32(65535))), 4, 2))) = uint16(v413)
													v417 = v409 + int32(2)
												} else {
													v417 = v409
												}
												if v232 != 0 {
													v421 = int32(15616)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v417&int32(65535))), 4, 2))) = uint16(v421)
													v425 = v417 + int32(2)
												} else {
													v425 = v417
												}
												if v252 != 0 {
													v430 = int32(15360)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v425&int32(65535))), 4, 2))) = uint16(v430)
													v434 = v425 + int32(2)
												} else {
													v434 = v425
												}
												v437 = int32(1) & (v178 & v292)
												if v437 == int32(0) {
													v449 = v434
												} else {
													v445 = int32(13568)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v434&int32(65535))), 4, 2))) = uint16(v445)
													v449 = v434 + int32(2)
												}
												if v437&v141 == int32(0) {
													v462 = v449
												} else {
													v458 = int32(12032)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v449&int32(65535))), 4, 2))) = uint16(v458)
													v462 = v449 + int32(2)
												}
												if v153 != 0 {
													v466 = int32(5324)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v462&int32(65535))), 4, 2))) = uint16(v466)
													v470 = v462 + int32(2)
												} else {
													v470 = v462
												}
												if v182 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v470&int32(65535))), 4, 4))) = int32(365695948)
													v478 = v470 + int32(4)
												} else {
													v478 = v470
												}
												if int32(1)&v178 == int32(0) {
													v493 = v478
												} else {
													v489 = int32(2560)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v478&int32(65535))), 4, 2))) = uint16(v489)
													v493 = v478 + int32(2)
												}
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v493)
												v495 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))))
												if v495 != 0 {
												} else {
													v496 = int32(1800)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 312, 2))) = uint16(v496)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 304, 8))) = int64(216739047832617734)
													if v117 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 322, 4))) = int32(151520264)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 314, 8))) = int64(722833272295917064)
														v508 = int32(22)
													} else {
														v508 = int32(10)
													}
													v509 = v508 + (v65 + int32(304))
													v510 = int32(258)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 8, 2))) = uint16(v510)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 8))) = int64(72903135676662022)
													v515 = v508 + int32(10)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))) = uint16(v515)
												}
											}
										}
										v540 = v50
									}
									m.G0 = v11 + int32(16)
									return v540
								}
							} else {
								F_wolfSSL_Free(m, v40)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = l4
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = l2
									v50 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))) = uint8(v50)
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v53 | int32(1073741824)
									v57 = F_AllocateSuites(m, l0)
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
										return int32(0)
									} else {
										if v57 != 0 {
											v59 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v59
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v59
											v540 = v59
										} else {
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
											v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v68)
											v71 = v11 + int32(14)
											v72 = int32(1)
											v77 = int32(base.Ui32(v66)>>(uint(int32(30))%32)) & v72
											v79 = int32(base.Ui32(v66) >> (uint(int32(31)) % 32))
											v83 = int32(base.Ui32(v66)>>(uint(int32(29))%32)) & v72
											if v65 == int32(0) {
											} else {
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 348, 1))))
												if v108&int32(1) != 0 {
												} else {
													v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
													v112 = int32(3)
													v113 = base.B2i32(v111 == v112)
													v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
													v117 = v113 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v114))
													if base.B2i32(base.Ui32(v112) < base.Ui32(v114))&v113 != 0 {
														v121 = int32(531)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 2))) = uint16(v121)
														v128 = int32(275)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 6, 2))) = uint16(v128)
														v133 = int32(787)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(8))), 0, 2))) = uint16(v133)
														v141 = int32(1)
														v143 = int32(6)
													} else {
														v141 = int32(1)
														v143 = int32(0)
													}
													v144 = int32(0)
													v153 = base.B2i32(v83 != v144) & v117
													if v153 == v144 {
														v172 = v143
														v175 = v144
													} else {
														v157 = v65 + int32(4)
														v159 = int32(11456)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v143)), 0, 2))) = uint16(v159)
														v162 = v143 + int32(2)
														if v141 == int32(0) {
															v172 = v162
															v175 = int32(0)
														} else {
															v167 = int32(11200)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v157)), 0, 2))) = uint16(v167)
															v172 = v143 + int32(4)
															v175 = int32(1)
														}
													}
													v176 = int32(0)
													v178 = int32(1) & (base.B2i32(v67&v72 == v144) | base.B2i32(int32(base.Ui32(v66)>>(uint(int32(8))%32))&int32(3) != v144))
													v182 = (v178 | base.B2i32(v79 != v176)) & v117
													if v182 == v176 {
														v198 = v172
														v200 = v144
													} else {
														v186 = int32(12480)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v172)), 4, 2))) = uint16(v186)
														v189 = v172 + int32(2)
														if v141 == int32(0) {
															v198 = v189
															v200 = v144
														} else {
															v193 = int32(12224)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v189)), 4, 2))) = uint16(v193)
															v198 = v172 + int32(4)
															v200 = int32(1)
														}
													}
													v201 = v117 & v178
													v202 = int32(0)
													v207 = v178 & (base.B2i32(v77 != v202) & v117)
													if v207 == v202 {
														v226 = v198
														v229 = v202
													} else {
														v211 = v65 + int32(4)
														v213 = int32(40704)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v198)), 0, 2))) = uint16(v213)
														v216 = v198 + int32(2)
														if v141 == int32(0) {
															v226 = v216
															v229 = int32(0)
														} else {
															v221 = int32(40448)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v211)), 0, 2))) = uint16(v221)
															v226 = v198 + int32(4)
															v229 = int32(1)
														}
													}
													v232 = int32(1) & v201
													if v232 == int32(0) {
														v250 = v226
														v252 = v202
													} else {
														v236 = v65 + int32(4)
														v238 = int32(40192)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v226)), 0, 2))) = uint16(v238)
														v241 = v226 + int32(2)
														if v141 == int32(0) {
															v250 = v241
															v252 = v202
														} else {
															v245 = int32(39936)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v236)), 0, 2))) = uint16(v245)
															v250 = v226 + int32(4)
															v252 = int32(1)
														}
													}
													if v153 != 0 {
														v255 = int32(43468)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v250)), 4, 2))) = uint16(v255)
														v259 = v250 + int32(2)
													} else {
														v259 = v250
													}
													if v182 != 0 {
														v261 = int32(43212)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v259)), 4, 2))) = uint16(v261)
														v265 = v259 + int32(2)
													} else {
														v265 = v259
													}
													if v201 != 0 {
														v267 = int32(43724)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v265)), 4, 2))) = uint16(v267)
														v271 = v265 + int32(2)
													} else {
														v271 = v265
													}
													if v200 != 0 {
														v273 = int32(10176)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v271)), 4, 2))) = uint16(v273)
														v277 = v271 + int32(2)
													} else {
														v277 = v271
													}
													if v175 != 0 {
														v279 = int32(9152)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v277)), 4, 2))) = uint16(v279)
														v283 = v277 + int32(2)
													} else {
														v283 = v277
													}
													if v182 != 0 {
														v287 = int32(10432)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v283)), 4, 2))) = uint16(v287)
														v291 = v283 + int32(2)
													} else {
														v291 = v283
													}
													v292 = base.B2i32(v114 != int32(0)) & v113
													if v153 != 0 {
														v294 = int32(9408)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v291)), 4, 2))) = uint16(v294)
														v298 = v291 + int32(2)
													} else {
														v298 = v291
													}
													v301 = base.B2i32(v83 != int32(0)) & v292
													v304 = v301 & int32(1)
													if v304 != 0 {
														v306 = int32(2752)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v298)), 4, 2))) = uint16(v306)
														v310 = v298 + int32(2)
													} else {
														v310 = v298
													}
													if v141&v301 == int32(0) {
														v321 = v310
													} else {
														v317 = int32(2496)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v310)), 4, 2))) = uint16(v317)
														v321 = v310 + int32(2)
													}
													if v304 != 0 {
														v325 = int32(2240)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v321&int32(65535))), 4, 2))) = uint16(v325)
														v329 = v321 + int32(2)
													} else {
														v329 = v321
													}
													v333 = (v178 | base.B2i32(v79 != int32(0))) & v292
													v336 = v333 & int32(1)
													if v336 != 0 {
														v340 = int32(5312)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v329&int32(65535))), 4, 2))) = uint16(v340)
														v344 = v329 + int32(2)
													} else {
														v344 = v329
													}
													if v333&v141 == int32(0) {
														v357 = v344
													} else {
														v353 = int32(5056)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v344&int32(65535))), 4, 2))) = uint16(v353)
														v357 = v344 + int32(2)
													}
													if v336 != 0 {
														v361 = int32(4800)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v357&int32(65535))), 4, 2))) = uint16(v361)
														v365 = v357 + int32(2)
													} else {
														v365 = v357
													}
													if v207 != 0 {
														v369 = int32(27392)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v365&int32(65535))), 4, 2))) = uint16(v369)
														v373 = v365 + int32(2)
													} else {
														v373 = v365
													}
													if v229 != 0 {
														v377 = int32(26368)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v373&int32(65535))), 4, 2))) = uint16(v377)
														v381 = v373 + int32(2)
													} else {
														v381 = v373
													}
													v385 = v178 & (base.B2i32(v77 != int32(0)) & v292)
													v388 = v385 & int32(1)
													if v388 != 0 {
														v392 = int32(14592)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v381&int32(65535))), 4, 2))) = uint16(v392)
														v396 = v381 + int32(2)
													} else {
														v396 = v381
													}
													if v385&v141 == int32(0) {
														v409 = v396
													} else {
														v405 = int32(13056)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v396&int32(65535))), 4, 2))) = uint16(v405)
														v409 = v396 + int32(2)
													}
													if v388 != 0 {
														v413 = int32(5632)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v409&int32(65535))), 4, 2))) = uint16(v413)
														v417 = v409 + int32(2)
													} else {
														v417 = v409
													}
													if v232 != 0 {
														v421 = int32(15616)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v417&int32(65535))), 4, 2))) = uint16(v421)
														v425 = v417 + int32(2)
													} else {
														v425 = v417
													}
													if v252 != 0 {
														v430 = int32(15360)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v425&int32(65535))), 4, 2))) = uint16(v430)
														v434 = v425 + int32(2)
													} else {
														v434 = v425
													}
													v437 = int32(1) & (v178 & v292)
													if v437 == int32(0) {
														v449 = v434
													} else {
														v445 = int32(13568)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v434&int32(65535))), 4, 2))) = uint16(v445)
														v449 = v434 + int32(2)
													}
													if v437&v141 == int32(0) {
														v462 = v449
													} else {
														v458 = int32(12032)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v449&int32(65535))), 4, 2))) = uint16(v458)
														v462 = v449 + int32(2)
													}
													if v153 != 0 {
														v466 = int32(5324)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v462&int32(65535))), 4, 2))) = uint16(v466)
														v470 = v462 + int32(2)
													} else {
														v470 = v462
													}
													if v182 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v470&int32(65535))), 4, 4))) = int32(365695948)
														v478 = v470 + int32(4)
													} else {
														v478 = v470
													}
													if int32(1)&v178 == int32(0) {
														v493 = v478
													} else {
														v489 = int32(2560)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v478&int32(65535))), 4, 2))) = uint16(v489)
														v493 = v478 + int32(2)
													}
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v493)
													v495 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))))
													if v495 != 0 {
													} else {
														v496 = int32(1800)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 312, 2))) = uint16(v496)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 304, 8))) = int64(216739047832617734)
														if v117 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 322, 4))) = int32(151520264)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 314, 8))) = int64(722833272295917064)
															v508 = int32(22)
														} else {
															v508 = int32(10)
														}
														v509 = v508 + (v65 + int32(304))
														v510 = int32(258)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 8, 2))) = uint16(v510)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 8))) = int64(72903135676662022)
														v515 = v508 + int32(10)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))) = uint16(v515)
													}
												}
											}
											v540 = v50
										}
										m.G0 = v11 + int32(16)
										return v540
									}
								}
							}
						}
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
						if v40 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = l4
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = l2
							v50 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))) = uint8(v50)
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v53 | int32(1073741824)
							v57 = F_AllocateSuites(m, l0)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								if v57 != 0 {
									v59 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v59
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v59
									v540 = v59
								} else {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
									v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v68)
									v71 = v11 + int32(14)
									v72 = int32(1)
									v77 = int32(base.Ui32(v66)>>(uint(int32(30))%32)) & v72
									v79 = int32(base.Ui32(v66) >> (uint(int32(31)) % 32))
									v83 = int32(base.Ui32(v66)>>(uint(int32(29))%32)) & v72
									if v65 == int32(0) {
									} else {
										v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 348, 1))))
										if v108&int32(1) != 0 {
										} else {
											v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
											v112 = int32(3)
											v113 = base.B2i32(v111 == v112)
											v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
											v117 = v113 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v114))
											if base.B2i32(base.Ui32(v112) < base.Ui32(v114))&v113 != 0 {
												v121 = int32(531)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 2))) = uint16(v121)
												v128 = int32(275)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 6, 2))) = uint16(v128)
												v133 = int32(787)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(8))), 0, 2))) = uint16(v133)
												v141 = int32(1)
												v143 = int32(6)
											} else {
												v141 = int32(1)
												v143 = int32(0)
											}
											v144 = int32(0)
											v153 = base.B2i32(v83 != v144) & v117
											if v153 == v144 {
												v172 = v143
												v175 = v144
											} else {
												v157 = v65 + int32(4)
												v159 = int32(11456)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v143)), 0, 2))) = uint16(v159)
												v162 = v143 + int32(2)
												if v141 == int32(0) {
													v172 = v162
													v175 = int32(0)
												} else {
													v167 = int32(11200)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v157)), 0, 2))) = uint16(v167)
													v172 = v143 + int32(4)
													v175 = int32(1)
												}
											}
											v176 = int32(0)
											v178 = int32(1) & (base.B2i32(v67&v72 == v144) | base.B2i32(int32(base.Ui32(v66)>>(uint(int32(8))%32))&int32(3) != v144))
											v182 = (v178 | base.B2i32(v79 != v176)) & v117
											if v182 == v176 {
												v198 = v172
												v200 = v144
											} else {
												v186 = int32(12480)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v172)), 4, 2))) = uint16(v186)
												v189 = v172 + int32(2)
												if v141 == int32(0) {
													v198 = v189
													v200 = v144
												} else {
													v193 = int32(12224)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v189)), 4, 2))) = uint16(v193)
													v198 = v172 + int32(4)
													v200 = int32(1)
												}
											}
											v201 = v117 & v178
											v202 = int32(0)
											v207 = v178 & (base.B2i32(v77 != v202) & v117)
											if v207 == v202 {
												v226 = v198
												v229 = v202
											} else {
												v211 = v65 + int32(4)
												v213 = int32(40704)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v198)), 0, 2))) = uint16(v213)
												v216 = v198 + int32(2)
												if v141 == int32(0) {
													v226 = v216
													v229 = int32(0)
												} else {
													v221 = int32(40448)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v211)), 0, 2))) = uint16(v221)
													v226 = v198 + int32(4)
													v229 = int32(1)
												}
											}
											v232 = int32(1) & v201
											if v232 == int32(0) {
												v250 = v226
												v252 = v202
											} else {
												v236 = v65 + int32(4)
												v238 = int32(40192)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v226)), 0, 2))) = uint16(v238)
												v241 = v226 + int32(2)
												if v141 == int32(0) {
													v250 = v241
													v252 = v202
												} else {
													v245 = int32(39936)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v236)), 0, 2))) = uint16(v245)
													v250 = v226 + int32(4)
													v252 = int32(1)
												}
											}
											if v153 != 0 {
												v255 = int32(43468)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v250)), 4, 2))) = uint16(v255)
												v259 = v250 + int32(2)
											} else {
												v259 = v250
											}
											if v182 != 0 {
												v261 = int32(43212)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v259)), 4, 2))) = uint16(v261)
												v265 = v259 + int32(2)
											} else {
												v265 = v259
											}
											if v201 != 0 {
												v267 = int32(43724)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v265)), 4, 2))) = uint16(v267)
												v271 = v265 + int32(2)
											} else {
												v271 = v265
											}
											if v200 != 0 {
												v273 = int32(10176)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v271)), 4, 2))) = uint16(v273)
												v277 = v271 + int32(2)
											} else {
												v277 = v271
											}
											if v175 != 0 {
												v279 = int32(9152)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v277)), 4, 2))) = uint16(v279)
												v283 = v277 + int32(2)
											} else {
												v283 = v277
											}
											if v182 != 0 {
												v287 = int32(10432)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v283)), 4, 2))) = uint16(v287)
												v291 = v283 + int32(2)
											} else {
												v291 = v283
											}
											v292 = base.B2i32(v114 != int32(0)) & v113
											if v153 != 0 {
												v294 = int32(9408)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v291)), 4, 2))) = uint16(v294)
												v298 = v291 + int32(2)
											} else {
												v298 = v291
											}
											v301 = base.B2i32(v83 != int32(0)) & v292
											v304 = v301 & int32(1)
											if v304 != 0 {
												v306 = int32(2752)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v298)), 4, 2))) = uint16(v306)
												v310 = v298 + int32(2)
											} else {
												v310 = v298
											}
											if v141&v301 == int32(0) {
												v321 = v310
											} else {
												v317 = int32(2496)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v310)), 4, 2))) = uint16(v317)
												v321 = v310 + int32(2)
											}
											if v304 != 0 {
												v325 = int32(2240)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v321&int32(65535))), 4, 2))) = uint16(v325)
												v329 = v321 + int32(2)
											} else {
												v329 = v321
											}
											v333 = (v178 | base.B2i32(v79 != int32(0))) & v292
											v336 = v333 & int32(1)
											if v336 != 0 {
												v340 = int32(5312)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v329&int32(65535))), 4, 2))) = uint16(v340)
												v344 = v329 + int32(2)
											} else {
												v344 = v329
											}
											if v333&v141 == int32(0) {
												v357 = v344
											} else {
												v353 = int32(5056)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v344&int32(65535))), 4, 2))) = uint16(v353)
												v357 = v344 + int32(2)
											}
											if v336 != 0 {
												v361 = int32(4800)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v357&int32(65535))), 4, 2))) = uint16(v361)
												v365 = v357 + int32(2)
											} else {
												v365 = v357
											}
											if v207 != 0 {
												v369 = int32(27392)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v365&int32(65535))), 4, 2))) = uint16(v369)
												v373 = v365 + int32(2)
											} else {
												v373 = v365
											}
											if v229 != 0 {
												v377 = int32(26368)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v373&int32(65535))), 4, 2))) = uint16(v377)
												v381 = v373 + int32(2)
											} else {
												v381 = v373
											}
											v385 = v178 & (base.B2i32(v77 != int32(0)) & v292)
											v388 = v385 & int32(1)
											if v388 != 0 {
												v392 = int32(14592)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v381&int32(65535))), 4, 2))) = uint16(v392)
												v396 = v381 + int32(2)
											} else {
												v396 = v381
											}
											if v385&v141 == int32(0) {
												v409 = v396
											} else {
												v405 = int32(13056)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v396&int32(65535))), 4, 2))) = uint16(v405)
												v409 = v396 + int32(2)
											}
											if v388 != 0 {
												v413 = int32(5632)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v409&int32(65535))), 4, 2))) = uint16(v413)
												v417 = v409 + int32(2)
											} else {
												v417 = v409
											}
											if v232 != 0 {
												v421 = int32(15616)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v417&int32(65535))), 4, 2))) = uint16(v421)
												v425 = v417 + int32(2)
											} else {
												v425 = v417
											}
											if v252 != 0 {
												v430 = int32(15360)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v425&int32(65535))), 4, 2))) = uint16(v430)
												v434 = v425 + int32(2)
											} else {
												v434 = v425
											}
											v437 = int32(1) & (v178 & v292)
											if v437 == int32(0) {
												v449 = v434
											} else {
												v445 = int32(13568)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v434&int32(65535))), 4, 2))) = uint16(v445)
												v449 = v434 + int32(2)
											}
											if v437&v141 == int32(0) {
												v462 = v449
											} else {
												v458 = int32(12032)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v449&int32(65535))), 4, 2))) = uint16(v458)
												v462 = v449 + int32(2)
											}
											if v153 != 0 {
												v466 = int32(5324)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v462&int32(65535))), 4, 2))) = uint16(v466)
												v470 = v462 + int32(2)
											} else {
												v470 = v462
											}
											if v182 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v470&int32(65535))), 4, 4))) = int32(365695948)
												v478 = v470 + int32(4)
											} else {
												v478 = v470
											}
											if int32(1)&v178 == int32(0) {
												v493 = v478
											} else {
												v489 = int32(2560)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v478&int32(65535))), 4, 2))) = uint16(v489)
												v493 = v478 + int32(2)
											}
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v493)
											v495 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))))
											if v495 != 0 {
											} else {
												v496 = int32(1800)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 312, 2))) = uint16(v496)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 304, 8))) = int64(216739047832617734)
												if v117 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 322, 4))) = int32(151520264)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 314, 8))) = int64(722833272295917064)
													v508 = int32(22)
												} else {
													v508 = int32(10)
												}
												v509 = v508 + (v65 + int32(304))
												v510 = int32(258)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 8, 2))) = uint16(v510)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 8))) = int64(72903135676662022)
												v515 = v508 + int32(10)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))) = uint16(v515)
											}
										}
									}
									v540 = v50
								}
								m.G0 = v11 + int32(16)
								return v540
							}
						} else {
							F_wolfSSL_Free(m, v40)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = l4
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = l2
								v50 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))) = uint8(v50)
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v53 | int32(1073741824)
								v57 = F_AllocateSuites(m, l0)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									if v57 != 0 {
										v59 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v59
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v59
										v540 = v59
									} else {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
										v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v68)
										v71 = v11 + int32(14)
										v72 = int32(1)
										v77 = int32(base.Ui32(v66)>>(uint(int32(30))%32)) & v72
										v79 = int32(base.Ui32(v66) >> (uint(int32(31)) % 32))
										v83 = int32(base.Ui32(v66)>>(uint(int32(29))%32)) & v72
										if v65 == int32(0) {
										} else {
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 348, 1))))
											if v108&int32(1) != 0 {
											} else {
												v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
												v112 = int32(3)
												v113 = base.B2i32(v111 == v112)
												v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
												v117 = v113 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v114))
												if base.B2i32(base.Ui32(v112) < base.Ui32(v114))&v113 != 0 {
													v121 = int32(531)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 2))) = uint16(v121)
													v128 = int32(275)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 6, 2))) = uint16(v128)
													v133 = int32(787)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(8))), 0, 2))) = uint16(v133)
													v141 = int32(1)
													v143 = int32(6)
												} else {
													v141 = int32(1)
													v143 = int32(0)
												}
												v144 = int32(0)
												v153 = base.B2i32(v83 != v144) & v117
												if v153 == v144 {
													v172 = v143
													v175 = v144
												} else {
													v157 = v65 + int32(4)
													v159 = int32(11456)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v143)), 0, 2))) = uint16(v159)
													v162 = v143 + int32(2)
													if v141 == int32(0) {
														v172 = v162
														v175 = int32(0)
													} else {
														v167 = int32(11200)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v157)), 0, 2))) = uint16(v167)
														v172 = v143 + int32(4)
														v175 = int32(1)
													}
												}
												v176 = int32(0)
												v178 = int32(1) & (base.B2i32(v67&v72 == v144) | base.B2i32(int32(base.Ui32(v66)>>(uint(int32(8))%32))&int32(3) != v144))
												v182 = (v178 | base.B2i32(v79 != v176)) & v117
												if v182 == v176 {
													v198 = v172
													v200 = v144
												} else {
													v186 = int32(12480)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v172)), 4, 2))) = uint16(v186)
													v189 = v172 + int32(2)
													if v141 == int32(0) {
														v198 = v189
														v200 = v144
													} else {
														v193 = int32(12224)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v189)), 4, 2))) = uint16(v193)
														v198 = v172 + int32(4)
														v200 = int32(1)
													}
												}
												v201 = v117 & v178
												v202 = int32(0)
												v207 = v178 & (base.B2i32(v77 != v202) & v117)
												if v207 == v202 {
													v226 = v198
													v229 = v202
												} else {
													v211 = v65 + int32(4)
													v213 = int32(40704)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v198)), 0, 2))) = uint16(v213)
													v216 = v198 + int32(2)
													if v141 == int32(0) {
														v226 = v216
														v229 = int32(0)
													} else {
														v221 = int32(40448)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v211)), 0, 2))) = uint16(v221)
														v226 = v198 + int32(4)
														v229 = int32(1)
													}
												}
												v232 = int32(1) & v201
												if v232 == int32(0) {
													v250 = v226
													v252 = v202
												} else {
													v236 = v65 + int32(4)
													v238 = int32(40192)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v226)), 0, 2))) = uint16(v238)
													v241 = v226 + int32(2)
													if v141 == int32(0) {
														v250 = v241
														v252 = v202
													} else {
														v245 = int32(39936)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v236)), 0, 2))) = uint16(v245)
														v250 = v226 + int32(4)
														v252 = int32(1)
													}
												}
												if v153 != 0 {
													v255 = int32(43468)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v250)), 4, 2))) = uint16(v255)
													v259 = v250 + int32(2)
												} else {
													v259 = v250
												}
												if v182 != 0 {
													v261 = int32(43212)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v259)), 4, 2))) = uint16(v261)
													v265 = v259 + int32(2)
												} else {
													v265 = v259
												}
												if v201 != 0 {
													v267 = int32(43724)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v265)), 4, 2))) = uint16(v267)
													v271 = v265 + int32(2)
												} else {
													v271 = v265
												}
												if v200 != 0 {
													v273 = int32(10176)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v271)), 4, 2))) = uint16(v273)
													v277 = v271 + int32(2)
												} else {
													v277 = v271
												}
												if v175 != 0 {
													v279 = int32(9152)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v277)), 4, 2))) = uint16(v279)
													v283 = v277 + int32(2)
												} else {
													v283 = v277
												}
												if v182 != 0 {
													v287 = int32(10432)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v283)), 4, 2))) = uint16(v287)
													v291 = v283 + int32(2)
												} else {
													v291 = v283
												}
												v292 = base.B2i32(v114 != int32(0)) & v113
												if v153 != 0 {
													v294 = int32(9408)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v291)), 4, 2))) = uint16(v294)
													v298 = v291 + int32(2)
												} else {
													v298 = v291
												}
												v301 = base.B2i32(v83 != int32(0)) & v292
												v304 = v301 & int32(1)
												if v304 != 0 {
													v306 = int32(2752)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v298)), 4, 2))) = uint16(v306)
													v310 = v298 + int32(2)
												} else {
													v310 = v298
												}
												if v141&v301 == int32(0) {
													v321 = v310
												} else {
													v317 = int32(2496)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v310)), 4, 2))) = uint16(v317)
													v321 = v310 + int32(2)
												}
												if v304 != 0 {
													v325 = int32(2240)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v321&int32(65535))), 4, 2))) = uint16(v325)
													v329 = v321 + int32(2)
												} else {
													v329 = v321
												}
												v333 = (v178 | base.B2i32(v79 != int32(0))) & v292
												v336 = v333 & int32(1)
												if v336 != 0 {
													v340 = int32(5312)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v329&int32(65535))), 4, 2))) = uint16(v340)
													v344 = v329 + int32(2)
												} else {
													v344 = v329
												}
												if v333&v141 == int32(0) {
													v357 = v344
												} else {
													v353 = int32(5056)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v344&int32(65535))), 4, 2))) = uint16(v353)
													v357 = v344 + int32(2)
												}
												if v336 != 0 {
													v361 = int32(4800)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v357&int32(65535))), 4, 2))) = uint16(v361)
													v365 = v357 + int32(2)
												} else {
													v365 = v357
												}
												if v207 != 0 {
													v369 = int32(27392)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v365&int32(65535))), 4, 2))) = uint16(v369)
													v373 = v365 + int32(2)
												} else {
													v373 = v365
												}
												if v229 != 0 {
													v377 = int32(26368)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v373&int32(65535))), 4, 2))) = uint16(v377)
													v381 = v373 + int32(2)
												} else {
													v381 = v373
												}
												v385 = v178 & (base.B2i32(v77 != int32(0)) & v292)
												v388 = v385 & int32(1)
												if v388 != 0 {
													v392 = int32(14592)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v381&int32(65535))), 4, 2))) = uint16(v392)
													v396 = v381 + int32(2)
												} else {
													v396 = v381
												}
												if v385&v141 == int32(0) {
													v409 = v396
												} else {
													v405 = int32(13056)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v396&int32(65535))), 4, 2))) = uint16(v405)
													v409 = v396 + int32(2)
												}
												if v388 != 0 {
													v413 = int32(5632)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v409&int32(65535))), 4, 2))) = uint16(v413)
													v417 = v409 + int32(2)
												} else {
													v417 = v409
												}
												if v232 != 0 {
													v421 = int32(15616)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v417&int32(65535))), 4, 2))) = uint16(v421)
													v425 = v417 + int32(2)
												} else {
													v425 = v417
												}
												if v252 != 0 {
													v430 = int32(15360)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v425&int32(65535))), 4, 2))) = uint16(v430)
													v434 = v425 + int32(2)
												} else {
													v434 = v425
												}
												v437 = int32(1) & (v178 & v292)
												if v437 == int32(0) {
													v449 = v434
												} else {
													v445 = int32(13568)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v434&int32(65535))), 4, 2))) = uint16(v445)
													v449 = v434 + int32(2)
												}
												if v437&v141 == int32(0) {
													v462 = v449
												} else {
													v458 = int32(12032)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v449&int32(65535))), 4, 2))) = uint16(v458)
													v462 = v449 + int32(2)
												}
												if v153 != 0 {
													v466 = int32(5324)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v462&int32(65535))), 4, 2))) = uint16(v466)
													v470 = v462 + int32(2)
												} else {
													v470 = v462
												}
												if v182 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v470&int32(65535))), 4, 4))) = int32(365695948)
													v478 = v470 + int32(4)
												} else {
													v478 = v470
												}
												if int32(1)&v178 == int32(0) {
													v493 = v478
												} else {
													v489 = int32(2560)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v478&int32(65535))), 4, 2))) = uint16(v489)
													v493 = v478 + int32(2)
												}
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v493)
												v495 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))))
												if v495 != 0 {
												} else {
													v496 = int32(1800)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 312, 2))) = uint16(v496)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 304, 8))) = int64(216739047832617734)
													if v117 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 322, 4))) = int32(151520264)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 314, 8))) = int64(722833272295917064)
														v508 = int32(22)
													} else {
														v508 = int32(10)
													}
													v509 = v508 + (v65 + int32(304))
													v510 = int32(258)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 8, 2))) = uint16(v510)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 8))) = int64(72903135676662022)
													v515 = v508 + int32(10)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))) = uint16(v515)
												}
											}
										}
										v540 = v50
									}
									m.G0 = v11 + int32(16)
									return v540
								}
							}
						}
					}
				}
			}
		}
	}
}
