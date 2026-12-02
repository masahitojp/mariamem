package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_sk_GENERAL_NAME_new(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7, v7__h uint64
	_, _ = v7, v7__h
	v3 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			v7, v7__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v3, int32(0), v7, v7__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 8))) = int64(4294967296)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_sk_WOLFSSL_STRING_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7, v7__h uint64
	_, _ = v7, v7__h
	v3 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			v7, v7__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v3, int32(0), v7, v7__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 8))) = int64(17179869184)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_sk_X509_NAME_push(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	v3 = int32(0)
	if l0 == v3 {
		return int32(-1)
	} else {
		if l1 == int32(0) {
			v76 = v3
			return v76
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v12 == int32(0) {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v15 == int32(5) {
					v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v18
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
				}
				v21 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v21
				return v21
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v27 = F_wolfSSL_Malloc(m, int32(24))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					if v27 == int32(0) {
						v76 = v3
					} else {
						v33, v33__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v27, int32(0), v33, v33__h)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v25
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v40
						if v40 == int32(5) {
							v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 8))) = v44
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = l1
						}
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v47 + int32(1)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v51 == int32(0) {
							v64 = l0
							v66 = v39
						} else {
							v57 = v39
							v58 = v51
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v57
								v61 = v57 - int32(1)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
								if v62 != 0 {
									v57 = v61
									v58 = v62
									continue
								} else {
									break
								}
								break
							}
							v64 = v58
							v66 = v61
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v66
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v69
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4))) = v27
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v72
					}
					return v76
				}
			}
		}
	}
}
func F_wolfSSL_sk_X509_new(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9, v9__h uint64
	_, _ = v9, v9__h
	v3 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 8))) = int64(0)
			v9, v9__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v3, int32(0), v9, v9__h)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_sk_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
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
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	v2 = int32(0)
	if l0 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v126
L2:
	;
	v126 = int32(0)
	goto L1
L3:
	;
	v8 = l0
	v9 = v2
	v10 = v2
	goto L4
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v15 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v112 = v72
	goto L46
L6:
	;
	goto L5
L7:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if v109 != 0 {
		v8 = v109
		v9 = v15
		v10 = v28
		goto L4
	} else {
		goto L45
	}
L8:
	;
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 8))) = v105
	goto L7
L9:
	;
	if v72 == int32(0) {
		goto L2
	} else {
		goto L34
	}
L10:
	;
	return int32(0)
L11:
	;
	if v15 == int32(0) {
		v72 = v10
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v21, v21__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(0), v21, v21__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v13
	if v9 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v15
	goto L15
L14:
	;
	goto L15
L15:
	;
	if v10 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v28 = v10
	goto L18
L17:
	;
	v28 = v15
	goto L18
L18:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = v29
	v31 = int32(0)
	base.Simd_p_fx0(m, v8, v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 8))) = int64(0)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	switch v39 {
	case 0:
		goto L23
	case 1:
		goto L22
	default:
		v72 = v28
		goto L9
	case 3:
		goto L21
	case 5:
		goto L8
	case 16:
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v70
	if v70 != 0 {
		goto L7
	} else {
		goto L33
	}
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v63 == int32(0) {
		goto L7
	} else {
		goto L31
	}
L21:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v58 == int32(0) {
		goto L7
	} else {
		goto L29
	}
L22:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v53 == int32(0) {
		goto L7
	} else {
		goto L27
	}
L23:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v40 == int32(0) {
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v43 = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 152, 4)))
	if v44 == v43 {
		v70 = v43
		goto L19
	} else {
		goto L25
	}
L25:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 156, 4)))
	v51 = F_wolfSSL_X509_d2i_ex(m, int32(0), v48, v49, v50)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v70 = v51
	goto L19
L27:
	;
	v56 = F_wolfSSL_GENERAL_NAME_dup(m, v53)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L10
	} else {
		goto L28
	}
L28:
	;
	v70 = v56
	goto L19
L29:
	;
	v61 = F_wolfSSL_ASN1_OBJECT_dup(m, v58)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L10
	} else {
		goto L30
	}
L30:
	;
	v70 = v61
	goto L19
L31:
	;
	v66 = F_wolfSSL_X509_CRL_dup(m, v63)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L10
	} else {
		goto L32
	}
L32:
	;
	v70 = v66
	goto L19
L33:
	;
	v72 = v28
	goto L9
L34:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v77) {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v77)%32))&int32(1) == int32(0) {
		goto L6
	} else {
		goto L36
	}
L36:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v93 = v72
	goto L37
L37:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 20, 4)))
	if v97 != int32(5) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L2
L39:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	m.T0[v90].(func(*base.Module, int32))(m, v100)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L10
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	F_wolfSSL_Free(m, v93)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L10
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	if v96 != 0 {
		v93 = v96
		goto L37
	} else {
		goto L44
	}
L44:
	;
	goto L38
L45:
	;
	v126 = v28
	goto L1
L46:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
	F_wolfSSL_Free(m, v112)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L10
	} else {
		goto L48
	}
L47:
	;
	goto L2
L48:
	;
	if v115 != 0 {
		v112 = v115
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
}
