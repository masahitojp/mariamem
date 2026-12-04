package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509_ALGOR_get0(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	if l3 == int32(0) {
	} else {
		if l0 != 0 {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7
		} else {
		}
		if l2 == int32(0) {
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			if v11 == int32(0) {
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v14
			}
		}
		if l1 == int32(0) {
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			if v19 != 0 {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v22 = v20
			} else {
				v22 = int32(6)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v22
		}
	}
	return
}
func F_wolfSSL_X509_ALGOR_set0(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v39 int32
	_ = v39
	if l0 == int32(0) {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v10 == int32(0) {
			v14 = F_wolfSSL_Malloc(m, int32(8))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v14 == int32(0) {
					v20 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v20
					return v20
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v14
					v27 = v14
					if l1 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
					} else {
					}
					if base.Ui32(int32(28)) < base.Ui32(l2) {
						return int32(1)
					} else {
						if int32(1)<<(uint(l2)%32)&int32(299438192) == int32(0) {
							return int32(1)
						} else {
							F_wolfssl_asn1_type_free_value(m, v27)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = l3
								return int32(1)
							}
						}
					}
				}
			}
		} else {
			v27 = v10
			if l1 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
			} else {
			}
			if base.Ui32(int32(28)) < base.Ui32(l2) {
				return int32(1)
			} else {
				if int32(1)<<(uint(l2)%32)&int32(299438192) == int32(0) {
					return int32(1)
				} else {
					F_wolfssl_asn1_type_free_value(m, v27)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = l3
						return int32(1)
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_ATTRIBUTE_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(0) {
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
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v43 != 0 {
		goto L24
	} else {
		goto L25
	}
L5:
	;
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 1))))
	if v8&int32(2) != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v11 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4)))
	if v17 != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	F_wolfSSL_Free(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = int32(0)
	goto L8
L12:
	;
	return
L13:
	;
	goto L11
L14:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))))
	if v18&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 1))))
	if v34&int32(1) == int32(0) {
		goto L4
	} else {
		goto L22
	}
L17:
	;
	F_wolfSSL_Free(m, v17)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L12
	} else {
		goto L21
	}
L18:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	if v23 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	F_wolfSSL_Free(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4))) = int32(0)
	goto L16
L22:
	;
	F_wolfSSL_Free(m, v5)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	goto L4
L24:
	;
	F_wolfssl_asn1_type_free_value(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L12
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v48 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	F_wolfSSL_Free(m, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L12
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L12
	} else {
		goto L46
	}
L30:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v51) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v79 = v48
	goto L42
L32:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v51)%32))&int32(1) == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v66 = v48
	goto L34
L34:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 20, 4)))
	if v70 != int32(5) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L29
L36:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	m.T0[v64].(func(*base.Module, int32))(m, v73)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L12
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	F_wolfSSL_Free(m, v66)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L12
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	if v69 != 0 {
		v66 = v69
		goto L34
	} else {
		goto L41
	}
L41:
	;
	goto L35
L42:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 4)))
	F_wolfSSL_Free(m, v79)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L12
	} else {
		goto L44
	}
L43:
	;
	goto L29
L44:
	;
	if v82 != 0 {
		v79 = v82
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	goto L3
}
func F_wolfSSL_X509_CRL_add_revoked(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	v9, v9__h = 0x0, 0x0
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = int32(-173)
	if l0 == int32(0) {
		v175 = v14
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(48)
	return v175
L2:
	;
	if l1 == int32(0) {
		v175 = v14
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v19 == int32(0) {
		v175 = v14
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
	if base.Ui32(v23-int32(33)) < base.Ui32(int32(-32)) {
		v175 = v14
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v28 == int32(0) {
		v175 = v14
		goto L1
	} else {
		goto L9
	}
L8:
	;
	goto L7
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
	if v31 == int32(0) {
		v175 = v14
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	if base.Ui32(int32(31)) < base.Ui32(v34-int32(1)) {
		v175 = v14
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v42 = int32(0)
	goto L12
L12:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v31)), 0, 1))))
	if v50 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v57 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v54 = v42 + int32(1)
	if v54 != v34 {
		v42 = v54
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v175 = v14
	goto L1
L18:
	;
	return int32(0)
L19:
	;
	if v57 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v175 = int32(-125)
	goto L1
L21:
	;
	goto L22
L22:
	;
	base.MemoryFill(m, v57, int32(0), int32(88))
	if v34 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	base.MemoryCopy(m, v57, v31, v34)
	goto L25
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4))) = v34
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v69 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v132 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 36, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 76, 4))) = v131
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 248, 4)))
	if v135 == v132 {
		goto L46
	} else {
		goto L47
	}
L27:
	;
	v82 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = v82
	v84, v84__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(24), v84, v84__h)
	v87 = int32(8)
	base.Simd_p_v128_store(m, v12, v87, v9, v9__h)
	v94 = m.G0
	v96 = v94 - int32(16)
	m.G0 = v96
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 8))) = v82
	v101 = int64(1000000000)
	v104 = F___wasi_clock_time_get(m, int32(0), v101, v96+v87)
	mBase = m.M
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 8)))
	v107 = base.I64_div_u_s(v105, v101)
	goto L35
L28:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4)))
	if v72 <= int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if v72 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	base.MemoryCopy(m, v57+int32(40), v69, v72)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 36, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 72, 1))) = uint8(v79)
	goto L26
L33:
	;
	v112 = int32(0)
	v114 = F_wolfSSL_ASN1_TIME_adj(m, v12+v87, v107, v112, v112)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L18
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	m.G0 = v96 + int32(16)
	goto L33
L37:
	;
	if v114 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	F_wolfSSL_Free(m, v57)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L18
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
	if v121 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v175 = int32(-192)
	goto L1
L42:
	;
	base.MemoryCopy(m, v57+int32(40), v12+int32(8), v121)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 72, 1))) = uint8(v127)
	goto L26
L45:
	;
	v159 = int32(1)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 252, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 252, 4))) = v160 + v159
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v164 == int32(0) {
		v175 = v159
		goto L1
	} else {
		goto L52
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 248, 4))) = v57
	goto L45
L47:
	;
	goto L48
L48:
	;
	v141 = v135
	goto L49
L49:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 36, 4)))
	if v148 != 0 {
		v141 = v148
		goto L49
	} else {
		goto L51
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 36, 4))) = v57
	goto L45
L51:
	;
	goto L50
L52:
	;
	F_wolfSSL_sk_X509_NAME_pop_free(m, v164, int32(0))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L18
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	v175 = v159
	goto L1
}
func F_wolfSSL_X509_CRL_add_revoked_cert(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v28 int32
	_ = v28
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == int32(0) {
		v129 = v11
		m.G0 = v9 + int32(32)
		return v129
	} else {
		if l1 == int32(0) {
			v129 = v11
			m.G0 = v9 + int32(32)
			return v129
		} else {
			if l2 <= int32(0) {
				v129 = v11
				m.G0 = v9 + int32(32)
				return v129
			} else {
				v20 = F_wolfSSL_Malloc(m, int32(1420))
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v20 == int32(0) {
						v129 = int32(-125)
						m.G0 = v9 + int32(32)
						return v129
					} else {
						v26 = int32(0)
						v27, v27__h = 0x0, 0x0
						if v20 != 0 {
							v28 = int32(0)
							base.MemoryFill(m, v20, v28, int32(1420))
							v31, v31__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v20, int32(1272), v31, v31__h)
							v34 = int32(12)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1148, 1))) = uint8(v34)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1136, 1))) = uint8(v34)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1124, 1))) = uint8(v34)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1112, 1))) = uint8(v34)
							v42 = int32(19)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1100, 1))) = uint8(v42)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1088, 1))) = uint8(v34)
							v46 = int32(127)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1006, 2))) = uint16(v46)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 856, 4))) = v26
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 852, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 844, 4))) = l1
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 1))) = uint8(v34)
							base.Simd_p_v128_store(m, v20, int32(1256), v27, v27__h)
							base.Simd_p_v128_store(m, v20, int32(1288), v27, v27__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1304, 4))) = v28
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1252, 4))) = v26
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1276, 4))) = int32(-2)
						} else {
						}
						v62 = int32(0)
						v66 = F_ParseCertRelative(m, v20, v62, v62, v62, v62)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							if v66 != 0 {
								F_FreeDecodedCert(m, v20)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_Free(m, v20)
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										return int32(0)
									} else {
										v129 = v66
										m.G0 = v9 + int32(32)
										return v129
									}
								}
							} else {
								v72 = F_wolfSSL_ASN1_INTEGER_new(m)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									if v72 == int32(0) {
										F_FreeDecodedCert(m, v20)
										mBase = m.M
										v122 = m.ExcPending
										if v122 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v20)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												return int32(0)
											} else {
												v129 = int32(-125)
												m.G0 = v9 + int32(32)
												return v129
											}
										}
									} else {
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 892, 4)))
										if int32(21) <= v76 {
											v79 = F_wolfSSL_Malloc(m, v76)
											mBase = m.M
											v80 = m.ExcPending
											if v80 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = v79
												if v79 == int32(0) {
													F_wolfSSL_ASN1_INTEGER_free(m, v72)
													mBase = m.M
													v85 = m.ExcPending
													if v85 != 0 {
														return int32(0)
													} else {
														F_FreeDecodedCert(m, v20)
														mBase = m.M
														v122 = m.ExcPending
														if v122 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v20)
															mBase = m.M
															v124 = m.ExcPending
															if v124 != 0 {
																return int32(0)
															} else {
																v129 = int32(-125)
																m.G0 = v9 + int32(32)
																return v129
															}
														}
													}
												} else {
													v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 892, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = v86
													v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 1))))
													v90 = v88 | int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 1))) = uint8(v90)
													v95 = v79
													v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 892, 4)))
													if v96 != 0 {
														base.MemoryCopy(m, v95, v20+int32(860), v96)
													} else {
													}
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 892, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 36, 4))) = v100
													v102, v102__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v9, int32(12), v102, v102__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v72
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(-1)
													v112 = F_wolfSSL_X509_CRL_add_revoked(m, l0, v9+int32(8))
													mBase = m.M
													v113 = m.ExcPending
													if v113 != 0 {
														return int32(0)
													} else {
														F_FreeDecodedCert(m, v20)
														mBase = m.M
														v115 = m.ExcPending
														if v115 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v20)
															mBase = m.M
															v117 = m.ExcPending
															if v117 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_ASN1_INTEGER_free(m, v72)
																mBase = m.M
																v119 = m.ExcPending
																if v119 != 0 {
																	return int32(0)
																} else {
																	v129 = v112
																	m.G0 = v9 + int32(32)
																	return v129
																}
															}
														}
													}
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4))) = int32(20)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4))) = v72
											v95 = v72
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 892, 4)))
											if v96 != 0 {
												base.MemoryCopy(m, v95, v20+int32(860), v96)
											} else {
											}
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 892, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 36, 4))) = v100
											v102, v102__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v9, int32(12), v102, v102__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v72
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(-1)
											v112 = F_wolfSSL_X509_CRL_add_revoked(m, l0, v9+int32(8))
											mBase = m.M
											v113 = m.ExcPending
											if v113 != 0 {
												return int32(0)
											} else {
												F_FreeDecodedCert(m, v20)
												mBase = m.M
												v115 = m.ExcPending
												if v115 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v20)
													mBase = m.M
													v117 = m.ExcPending
													if v117 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_ASN1_INTEGER_free(m, v72)
														mBase = m.M
														v119 = m.ExcPending
														if v119 != 0 {
															return int32(0)
														} else {
															v129 = v112
															m.G0 = v9 + int32(32)
															return v129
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
}
func F_wolfSSL_X509_CRL_set_version(m *base.Module, l0 int32, l1 int32) int32 {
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
	v3 = int32(0)
	if l0 == v3 {
		v16 = v3
	} else {
		if base.Ui32(int32(1)) < base.Ui32(l1) {
			v16 = v3
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v8 == int32(0) {
				v16 = v3
			} else {
				v11 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 256, 4))) = l1 + v11
				v16 = v11
			}
		}
	}
	return v16
}
func F_wolfSSL_X509_CRL_version(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v2 = int32(0)
	if l0 == v2 {
		v10 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v5 == int32(0) {
			v10 = v2
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 256, 4)))
			v10 = v8
		}
	}
	return v10
}
func F_wolfSSL_X509_LOOKUP_ctrl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	v6 = int32(0)
	if l0 == v6 {
		v43 = v6
		v44 = v43
		return v44
	} else {
		switch l1 - int32(1) {
		case 0:
			if l2 == int32(0) {
				v43 = v6
				v44 = v43
				return v44
			} else {
				if l3 == int32(1) {
					v43 = v6
					v44 = v43
					return v44
				} else {
					v16 = F_wolfSSL_X509_load_certificate_file(m, l2, l3)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						if v16 == int32(0) {
							v43 = v6
							v44 = v43
							return v44
						} else {
							v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v23 = F_wolfSSL_X509_STORE_add_cert(m, v22, v16)
							mBase = m.M
							v24 = m.ExcPending
							if v24 != 0 {
								return int32(0)
							} else {
								v26 = base.B2i32(v23 == int32(1))
								v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 1))))
								if v27 == int32(0) {
									v43 = v26
									v44 = v43
									return v44
								} else {
									v32 = int32(1)
									v34 = base.AtomicRmwSub32(m, v16+int32(164), int32(0), v32)
									if v34 != v32 {
										v43 = v26
										v44 = v43
										return v44
									} else {
										F_FreeX509(m, v16)
										mBase = m.M
										v38 = m.ExcPending
										if v38 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v16)
											mBase = m.M
											v40 = m.ExcPending
											if v40 != 0 {
												return int32(0)
											} else {
												v43 = v26
												v44 = v43
												return v44
											}
										}
									}
								}
							}
						}
					}
				}
			}
		case 1:
			v43 = int32(-464)
			v44 = v43
			return v44
		case 2, 3:
			v44 = int32(-464)
			return v44
		default:
			v43 = v6
			v44 = v43
			return v44
		}
	}
}
func F_wolfSSL_X509_NAME_ENTRY_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(0) {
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
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v43 != 0 {
		goto L24
	} else {
		goto L25
	}
L5:
	;
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 1))))
	if v8&int32(2) != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v11 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4)))
	if v17 != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	F_wolfSSL_Free(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = int32(0)
	goto L8
L12:
	;
	return
L13:
	;
	goto L11
L14:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))))
	if v18&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 1))))
	if v34&int32(1) == int32(0) {
		goto L4
	} else {
		goto L22
	}
L17:
	;
	F_wolfSSL_Free(m, v17)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L12
	} else {
		goto L21
	}
L18:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	if v23 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	F_wolfSSL_Free(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4))) = int32(0)
	goto L16
L22:
	;
	F_wolfSSL_Free(m, v5)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	goto L4
L24:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 64, 4)))
	if v44 <= int32(0) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L12
	} else {
		goto L33
	}
L27:
	;
	F_wolfSSL_Free(m, v43)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L12
	} else {
		goto L32
	}
L28:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 84, 1))))
	if v47&int32(1) == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 76, 4)))
	if v52 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	F_wolfSSL_Free(m, v52)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L12
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	goto L26
L33:
	;
	goto L3
}
func F_wolfSSL_X509_PUBKEY_get0_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	v6 = int32(0)
	if l4 == v6 {
		v56 = v6
		return v56
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
		if v10 == int32(0) {
			v56 = v6
			return v56
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			if v13 == int32(0) {
				v17 = F_wolfSSL_Malloc(m, int32(8))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v17 == int32(0) {
						v23 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v23
						return v23
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v17
						v30 = int32(0)
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						v33 = F_wolfSSL_OBJ_nid2obj_ex(m, v31, v30)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v33
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							if v38 == int32(0) {
								v56 = v30
							} else {
								v42 = v37
								if l3 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v42
								} else {
								}
								if l0 != 0 {
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
								} else {
								}
								if l1 != 0 {
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v48
								} else {
								}
								v50 = int32(1)
								if l2 == int32(0) {
									v56 = v50
								} else {
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v54
									v56 = v50
								}
							}
							return v56
						}
					}
				}
			} else {
				v42 = v13
				if l3 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v42
				} else {
				}
				if l0 != 0 {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
				} else {
				}
				if l1 != 0 {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v48
				} else {
				}
				v50 = int32(1)
				if l2 == int32(0) {
					v56 = v50
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v54
					v56 = v50
				}
				return v56
			}
		}
	}
}
func F_wolfSSL_X509_REVOKED_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 != 0 {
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
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 1))))
	if v6&int32(1) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v20 != 0 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	F_wolfSSL_Free(m, v5)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L10
	} else {
		goto L12
	}
L8:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4)))
	if v11 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	F_wolfSSL_Free(m, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return
L11:
	;
	goto L7
L12:
	;
	goto L6
L13:
	;
	F_wolfSSL_Free(m, v20)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L10
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v23 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L15
L17:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v64 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L18:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v26) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v54 = v23
	goto L30
L20:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v26)%32))&int32(1) == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v41 = v23
	goto L22
L22:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
	if v45 != int32(5) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L17
L24:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	m.T0[v39].(func(*base.Module, int32))(m, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L10
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	F_wolfSSL_Free(m, v41)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L10
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if v44 != 0 {
		v41 = v44
		goto L22
	} else {
		goto L29
	}
L29:
	;
	goto L23
L30:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
	F_wolfSSL_Free(m, v54)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L10
	} else {
		goto L32
	}
L31:
	;
	goto L17
L32:
	;
	if v57 != 0 {
		v54 = v57
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L10
	} else {
		goto L51
	}
L35:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v67) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v95 = v64
	goto L47
L37:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v67)%32))&int32(1) == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v82 = v64
	goto L39
L39:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4)))
	if v86 != int32(5) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L34
L41:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	m.T0[v80].(func(*base.Module, int32))(m, v89)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L10
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	F_wolfSSL_Free(m, v82)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L10
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	if v85 != 0 {
		v82 = v85
		goto L39
	} else {
		goto L46
	}
L46:
	;
	goto L40
L47:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4)))
	F_wolfSSL_Free(m, v95)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L10
	} else {
		goto L49
	}
L48:
	;
	goto L34
L49:
	;
	if v98 != 0 {
		v95 = v98
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	goto L3
}
func F_wolfSSL_X509_STORE_CTX_set_error(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_X509_STORE_CTX_set_time(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	if l0 == int32(0) {
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v6 == int32(0) {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = l2
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v11 | int32(2)
		}
	}
	return
}
func F_wolfSSL_X509_STORE_GetCerts(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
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
	var v85 int32
	_ = v85
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v88 int32
	_ = v88
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int64
	_ = v198
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int64
	_ = v218
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v307 int32
	_ = v307
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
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
	v14 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v14 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(0)
	v22, v22__h = 0x0, 0x0
	v23 = int32(0)
	base.Simd_p_v128_store(m, v14, v23, v22, v22__h)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v25 <= v23 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L1
L7:
	;
	v29 = v14
	goto L10
L8:
	;
	goto L9
L9:
	;
	v69 = v25
	goto L21
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
	if v39 == int32(5) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	F_wolfSSL_Free(m, v29)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L3
	} else {
		goto L19
	}
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v42 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 160, 1))))
	if v45 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v50 = int32(1)
	v52 = base.AtomicRmwSub32(m, v42+int32(164), int32(0), v50)
	if v52 != v50 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	F_FreeX509(m, v42)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L3
	} else {
		goto L17
	}
L17:
	;
	F_wolfSSL_Free(m, v42)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	goto L12
L19:
	;
	if v38 != 0 {
		v29 = v38
		goto L10
	} else {
		goto L20
	}
L20:
	;
	goto L6
L21:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v74 = F_wolfSSL_Malloc(m, int32(1420))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L3
	} else {
		goto L24
	}
L22:
	;
	return v14
L23:
	;
	F_FreeDecodedCert(m, v74)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L3
	} else {
		goto L91
	}
L24:
	;
	if v74 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v76 = int32(0)
	base.MemoryFill(m, v74, v76, int32(1420))
	v80 = v69 - int32(1)
	v83 = v72 + v80<<(uint(int32(3))%32)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	v87, v87__h = 0x0, 0x0
	if v74 != 0 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	goto L27
L27:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v307) {
		goto L76
	} else {
		goto L77
	}
L28:
	;
	v122 = int32(0)
	v125 = F_ParseCert(m, v74, v122, v122, v122)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L3
	} else {
		goto L33
	}
L29:
	;
	v88 = int32(0)
	base.MemoryFill(m, v74, v88, int32(1420))
	v91, v91__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v74, int32(1272), v91, v91__h)
	v94 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1148, 1))) = uint8(v94)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1136, 1))) = uint8(v94)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1124, 1))) = uint8(v94)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1112, 1))) = uint8(v94)
	v102 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1100, 1))) = uint8(v102)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1088, 1))) = uint8(v94)
	v106 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1006, 2))) = uint16(v106)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 856, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 852, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 844, 4))) = v84
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 116, 1))) = uint8(v94)
	base.Simd_p_v128_store(m, v74, int32(1256), v87, v87__h)
	base.Simd_p_v128_store(m, v74, int32(1288), v87, v87__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1304, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1252, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1276, 4))) = int32(-2)
	goto L31
L30:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	F_FreeDecodedCert(m, v74)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L3
	} else {
		goto L74
	}
L33:
	;
	if v125 != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v128 = F_wolfSSL_Malloc(m, int32(3420))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L3
	} else {
		goto L35
	}
L35:
	;
	if v128 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v132 = int32(1)
	v133 = int32(0)
	if v128 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v161 = int32(1)
	v162 = int32(0)
	if v128 != 0 {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v134 = int32(0)
	base.MemoryFill(m, v128, v134, int32(3420))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 156, 4))) = v133
	v141 = int32(1280)
	base.MemoryFill(m, v128+int32(760), v134, v141)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2040, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 752, 4))) = v128 + int32(764)
	base.MemoryFill(m, v128+int32(2052), v134, v141)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 3332, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2044, 4))) = v128 + int32(2056)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 160, 1))) = uint8(v132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(164))), 0, 4))) = int32(1)
	goto L40
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	v190 = F_CopyDecodedToX509(m, v128, v74)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L3
	} else {
		goto L45
	}
L42:
	;
	v163 = int32(0)
	base.MemoryFill(m, v128, v163, int32(3420))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 156, 4))) = v162
	v170 = int32(1280)
	base.MemoryFill(m, v128+int32(760), v163, v170)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2040, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 752, 4))) = v128 + int32(764)
	base.MemoryFill(m, v128+int32(2052), v163, v170)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 3332, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2044, 4))) = v128 + int32(2056)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 160, 1))) = uint8(v161)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(164))), 0, 4))) = int32(1)
	goto L44
L43:
	;
	goto L44
L44:
	;
	goto L41
L45:
	;
	if v190 != 0 {
		goto L32
	} else {
		goto L46
	}
L46:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v192 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v195 == int32(5) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v205 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L3
	} else {
		goto L54
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(1)
	goto L23
L51:
	;
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 8))) = v198
	goto L50
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v128
	goto L50
L54:
	;
	if v205 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v207, v207__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v205, int32(0), v207, v207__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 12, 4))) = v203
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 20, 4))) = v214
	if v214 == int32(5) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	goto L57
L57:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 160, 1))))
	if v269 == int32(0) {
		goto L32
	} else {
		goto L70
	}
L58:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v221 + int32(1)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v225 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L59:
	;
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 8))) = v218
	goto L58
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4))) = v128
	goto L58
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v244
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 16, 4))) = v253
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 16, 4))) = v205
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if int32(0) < v256 {
		goto L23
	} else {
		goto L69
	}
L63:
	;
	v244 = v213
	v245 = v14
	goto L62
L64:
	;
	goto L65
L65:
	;
	v230 = v213
	v236 = v225
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v230
	v240 = v230 - int32(1)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 16, 4)))
	if v241 != 0 {
		v230 = v240
		v236 = v241
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v244 = v240
	v245 = v236
	goto L62
L68:
	;
	goto L67
L69:
	;
	goto L57
L70:
	;
	v274 = int32(1)
	v276 = base.AtomicRmwSub32(m, v128+int32(164), int32(0), v274)
	if v276 != v274 {
		goto L32
	} else {
		goto L71
	}
L71:
	;
	F_FreeX509(m, v128)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L3
	} else {
		goto L72
	}
L72:
	;
	F_wolfSSL_Free(m, v128)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L3
	} else {
		goto L73
	}
L73:
	;
	goto L32
L74:
	;
	F_wolfSSL_Free(m, v74)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L3
	} else {
		goto L75
	}
L75:
	;
	goto L27
L76:
	;
	v341 = v14
	goto L87
L77:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v307)%32))&int32(1) == int32(0) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v322 = v14
	goto L79
L79:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 16, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 20, 4)))
	if v332 != int32(5) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L6
L81:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 4)))
	m.T0[v320].(func(*base.Module, int32))(m, v335)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L3
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	F_wolfSSL_Free(m, v322)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L3
	} else {
		goto L85
	}
L84:
	;
	goto L83
L85:
	;
	if v331 != 0 {
		v322 = v331
		goto L79
	} else {
		goto L86
	}
L86:
	;
	goto L80
L87:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 16, 4)))
	F_wolfSSL_Free(m, v341)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L3
	} else {
		goto L89
	}
L88:
	;
	goto L6
L89:
	;
	if v350 != 0 {
		v341 = v350
		goto L87
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	F_wolfSSL_Free(m, v74)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L3
	} else {
		goto L92
	}
L92:
	;
	if base.Ui32(int32(1)) < base.Ui32(v69) {
		v69 = v80
		goto L21
	} else {
		goto L93
	}
L93:
	;
	goto L22
}
func F_wolfSSL_X509_STORE_load_locations(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(432)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 428, 4))) = v4
	if l0 == v4 {
		v243 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(432)
	return v243
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v18 == int32(0) {
		v243 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l1|l2 == int32(0) {
		v243 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
	v25 = F_wolfTLSv1_client_method_ex(m, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
	if v32 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	if v25 == int32(0) {
		v243 = v4
		goto L1
	} else {
		goto L13
	}
L8:
	;
	v33 = F_wolfSSL_Init(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if v33 == int32(1) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v25 == int32(0) {
		v243 = v4
		goto L1
	} else {
		goto L11
	}
L11:
	;
	F_wolfSSL_Free(m, v25)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v243 = v4
	goto L1
L13:
	;
	v44 = F_wolfSSL_Malloc(m, int32(364))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L18
	}
L14:
	;
	F_FreeSSL_Ctx(m, v44)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L5
	} else {
		goto L81
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 104, 4))) = int32(0)
	v232 = v221
	goto L14
L16:
	;
	v208 = int32(0)
	F_WOLFSSL_ERROR_LINE(m, v202, int32(8474242), int32(1872), int32(8706628), v208)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L5
	} else {
		goto L80
	}
L17:
	;
	if v12 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L18:
	;
	if v44 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v46 = F_InitSSL_Ctx(m, v44, v25, v30)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L5
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	F_wolfSSL_Free(m, v25)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L5
	} else {
		goto L75
	}
L22:
	;
	if v46 < int32(0) {
		v232 = v4
		goto L14
	} else {
		goto L23
	}
L23:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 104, 4)))
	if v50 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 104, 4))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 48, 4)))
	if v82 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L25:
	;
	v54 = v50 + int32(128)
	v55 = int32(1)
	v57 = base.AtomicRmwSub32(m, v54, int32(0), v55)
	if v57 != v55 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 48, 4)))
	if v60 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	F_FreeCRL(m, v60, int32(1))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L5
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 44, 4)))
	F_FreeSignerTable(m, v50, int32(11), v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L5
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	v72 = F_pthread_mutex_destroy(m, v50+int32(92))
	mBase = m.M
	goto L33
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(0)
	F_wolfSSL_Free(m, v50)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L5
	} else {
		goto L36
	}
L33:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	goto L24
L37:
	;
	v86 = F_wolfSSL_Malloc(m, int32(44))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L5
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if l1 != 0 {
		goto L54
	} else {
		goto L55
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 48, 4))) = v86
	if v86 == int32(0) {
		v232 = v4
		goto L14
	} else {
		goto L41
	}
L41:
	;
	v91 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4))) = v91
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 32, 8))) = int64(0)
	v95, v95__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v86, int32(16), v95, v95__h)
	base.Simd_p_v128_store(m, v86, v91, v95, v95__h)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 48, 4)))
	if v80 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v113 != 0 {
		goto L49
	} else {
		goto L50
	}
L43:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 44, 4)))
	v105 = v103
	goto L45
L44:
	;
	v105 = int32(0)
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 40, 4))) = v105
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 8))) = int64(0)
	v113 = F_wc_InitMutex(m, v101+int32(12))
	mBase = m.M
	if v113 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	goto L48
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 36, 4))) = int32(0)
	goto L48
L48:
	;
	goto L42
L49:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 48, 4)))
	F_FreeCRL(m, v118, int32(1))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L5
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 116, 1))))
	v126 = v124 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 116, 1))) = uint8(v126)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v128 == int32(0) {
		v232 = v4
		goto L14
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 48, 4))) = int32(0)
	v232 = v4
	goto L14
L53:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 116, 1))))
	v133 = v131 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 116, 1))) = uint8(v133)
	goto L39
L54:
	;
	v137 = F_X509StoreLoadFile(m, l0, l1)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L5
	} else {
		goto L57
	}
L55:
	;
	v142 = int32(1)
	goto L56
L56:
	;
	if l2 == int32(0) {
		v221 = v142
		goto L15
	} else {
		goto L58
	}
L57:
	;
	v142 = base.B2i32(v137 == int32(1))
	goto L56
L58:
	;
	if v142 == int32(0) {
		v221 = v142
		goto L15
	} else {
		goto L59
	}
L59:
	;
	v149 = F_wc_ReadDirFirst(m, v12, l2, v12+int32(428))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L5
	} else {
		goto L60
	}
L60:
	;
	if v149 != 0 {
		goto L17
	} else {
		goto L61
	}
L61:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 428, 4)))
	if v151 == int32(0) {
		goto L17
	} else {
		goto L62
	}
L62:
	;
	v156 = int32(0)
	v161 = v151
	goto L63
L63:
	;
	v164 = F_X509StoreLoadFile(m, l0, v161)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L5
	} else {
		goto L66
	}
L64:
	;
	if v12 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L65:
	;
	goto L64
L66:
	;
	v168 = v156 + base.B2i32(v164 == int32(1))
	v171 = F_wc_ReadDirNext(m, v12, l2, v12+int32(428))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L5
	} else {
		goto L67
	}
L67:
	;
	if v171 != 0 {
		goto L65
	} else {
		goto L68
	}
L68:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 428, 4)))
	if v173 != 0 {
		v156 = v168
		v161 = v173
		goto L63
	} else {
		goto L69
	}
L69:
	;
	goto L65
L70:
	;
	if v168 != 0 {
		v221 = int32(1)
		goto L15
	} else {
		goto L74
	}
L71:
	;
	goto L70
L72:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v178 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	F_closedir(m, v178)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
	goto L71
L74:
	;
	v202 = v171
	goto L16
L75:
	;
	v243 = v4
	goto L1
L76:
	;
	v202 = v149
	goto L16
L77:
	;
	goto L76
L78:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v192 == int32(0) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	F_closedir(m, v192)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
	goto L77
L80:
	;
	v221 = v208
	goto L15
L81:
	;
	v243 = v232
	goto L1
}
func F_wolfSSL_X509_VERIFY_PARAM_set1_ip(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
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
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	if l0 == v4 {
		v345 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(144)
	return v345
L2:
	;
	if base.Ui32(int32(16)) < base.Ui32(l2) {
		v345 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(1)<<(uint(l2)%32)&int32(65553) == int32(0) {
		v345 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l2 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v25 = l1
	goto L7
L6:
	;
	v25 = int32(1)
	goto L7
L7:
	;
	if v25 == int32(0) {
		v345 = v4
		goto L1
	} else {
		goto L8
	}
L8:
	;
	switch l2 - int32(4) {
	case 0:
		goto L12
	default:
		v345 = int32(1)
		goto L1
	case 12:
		goto L11
	}
L9:
	;
	F_wolfSSL_Free(m, v332)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L13
	} else {
		goto L101
	}
L10:
	;
	v285 = l0 + int32(284)
	goto L91
L11:
	;
	v53 = int32(0)
	v55 = F_wolfSSL_Malloc(m, int32(40))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L17
	}
L12:
	;
	v33 = F_wolfSSL_Malloc(m, int32(16))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	if v33 == int32(0) {
		v345 = int32(0)
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v39
	v49 = F_snprintf(m, v33, int32(16), int32(8696093), v12)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v51 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 15, 1))) = uint8(v51)
	v278 = v33
	goto L10
L17:
	;
	if v55 == int32(0) {
		v345 = v53
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v63 = v59 | v60<<(uint(int32(8))%32)
	if v63 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v75 = F_strlen(m, v55)
	mBase = m.M
	if base.Ui32(int32(40)) < base.Ui32(v75) {
		v332 = v55
		v336 = v53
		goto L9
	} else {
		goto L24
	}
L20:
	;
	v66 = int32(58)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))) = uint16(v66)
	goto L19
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = v63
	v73 = F_snprintf(m, v55, int32(40), int32(8421963), v12+int32(128))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L13
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	v79 = v55 + int32(40)
	v80 = v55 + v75
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v85 = v81 | v82<<(uint(int32(8))%32)
	if v85 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v106 = F_strlen(m, v55)
	mBase = m.M
	if base.Ui32(int32(40)) < base.Ui32(v106) {
		v332 = v55
		v336 = v53
		goto L9
	} else {
		goto L33
	}
L26:
	;
	v88 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4))) = v85
	v92 = v80 + int32(1)
	v97 = F_snprintf(m, v92, v79-v92, int32(8421963), v12+int32(112))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L13
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if v63 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v105 = base.B2i32(v63 != int32(0))
	goto L25
L30:
	;
	v99 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v99)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v101 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1, 1))) = uint8(v101)
	v105 = v101
	goto L25
L33:
	;
	v109 = v55 + v106
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	v114 = v110 | v111<<(uint(int32(8))%32)
	if v114 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v133 = F_strlen(m, v55)
	mBase = m.M
	if base.Ui32(int32(40)) < base.Ui32(v133) {
		v332 = v55
		v336 = v53
		goto L9
	} else {
		goto L42
	}
L35:
	;
	v115 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v115)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v114
	v119 = v109 + int32(1)
	v124 = F_snprintf(m, v119, v79-v119, int32(8421963), v12+int32(96))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L13
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	if v105 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v132 = v105
	goto L34
L39:
	;
	v126 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v126)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v128 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))) = uint8(v128)
	v132 = v128
	goto L34
L42:
	;
	v136 = v55 + v133
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v141 = v137 | v138<<(uint(int32(8))%32)
	if v141 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v160 = F_strlen(m, v55)
	mBase = m.M
	if base.Ui32(int32(40)) < base.Ui32(v160) {
		v332 = v55
		v336 = v53
		goto L9
	} else {
		goto L51
	}
L44:
	;
	v142 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v142)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v141
	v146 = v136 + int32(1)
	v151 = F_snprintf(m, v146, v79-v146, int32(8421963), v12+int32(80))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L13
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if v132 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v159 = v132
	goto L43
L48:
	;
	v153 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v153)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v155 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 1, 1))) = uint8(v155)
	v159 = v155
	goto L43
L51:
	;
	v163 = v55 + v160
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	v168 = v164 | v165<<(uint(int32(8))%32)
	if v168 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v187 = F_strlen(m, v55)
	mBase = m.M
	if base.Ui32(int32(40)) < base.Ui32(v187) {
		v332 = v55
		v336 = v53
		goto L9
	} else {
		goto L60
	}
L53:
	;
	v169 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))) = uint8(v169)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = v168
	v173 = v163 + int32(1)
	v178 = F_snprintf(m, v173, v79-v173, int32(8421963), v12-int32(-64))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L13
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if v159 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v186 = v159
	goto L52
L57:
	;
	v180 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))) = uint8(v180)
	goto L59
L58:
	;
	goto L59
L59:
	;
	v182 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 1, 1))) = uint8(v182)
	v186 = v182
	goto L52
L60:
	;
	v190 = v55 + v187
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
	v195 = v191 | v192<<(uint(int32(8))%32)
	if v195 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v214 = F_strlen(m, v55)
	mBase = m.M
	if base.Ui32(int32(40)) < base.Ui32(v214) {
		v332 = v55
		v336 = v53
		goto L9
	} else {
		goto L69
	}
L62:
	;
	v196 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))) = uint8(v196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = v195
	v200 = v190 + int32(1)
	v205 = F_snprintf(m, v200, v79-v200, int32(8421963), v12+int32(48))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L13
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	if v186 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v213 = v186
	goto L61
L66:
	;
	v207 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))) = uint8(v207)
	goto L68
L67:
	;
	goto L68
L68:
	;
	v209 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 1, 1))) = uint8(v209)
	v213 = v209
	goto L61
L69:
	;
	v217 = v55 + v214
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 13, 1))))
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v222 = v218 | v219<<(uint(int32(8))%32)
	if v222 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v241 = F_strlen(m, v55)
	mBase = m.M
	if base.Ui32(int32(40)) < base.Ui32(v241) {
		v332 = v55
		v336 = v53
		goto L9
	} else {
		goto L78
	}
L71:
	;
	v223 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v223)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v222
	v227 = v217 + int32(1)
	v232 = F_snprintf(m, v227, v79-v227, int32(8421963), v12+int32(32))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L13
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	if v213 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v240 = v213
	goto L70
L75:
	;
	v234 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v234)
	goto L77
L76:
	;
	goto L77
L77:
	;
	v236 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 1, 1))) = uint8(v236)
	v240 = v236
	goto L70
L78:
	;
	v244 = v55 + v241
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 15, 1))))
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))))
	v249 = v245 | v246<<(uint(int32(8))%32)
	if v249 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v266 = F_strlen(m, v55)
	mBase = m.M
	if base.Ui32(int32(40)) < base.Ui32(v266) {
		v332 = v55
		v336 = v53
		goto L9
	} else {
		goto L87
	}
L80:
	;
	v250 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v250)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v249
	v254 = v244 + int32(1)
	v259 = F_snprintf(m, v254, v79-v254, int32(8421963), v12+int32(16))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L13
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	if v240 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L79
L84:
	;
	v261 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v261)
	goto L86
L85:
	;
	goto L86
L86:
	;
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 1, 1))) = uint8(v263)
	goto L79
L87:
	;
	v269 = v266 + v55
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269-int32(1))), 0, 1))))
	if v272 != int32(58) {
		v278 = v55
		goto L10
	} else {
		goto L88
	}
L88:
	;
	v275 = int32(58)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 2))) = uint16(v275)
	v278 = v55
	goto L10
L89:
	;
	v328 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v328)
	v332 = v278
	v336 = int32(1)
	goto L9
L91:
	;
	goto L92
L92:
	;
	goto L94
L94:
	;
	goto L95
L95:
	;
	v303 = int32(0)
	goto L97
L96:
	;
	v319 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v319)
	goto L89
L97:
	;
	v307 = v285 + v303
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v303)), 0, 1))))
	if v309 == int32(0) {
		goto L96
	} else {
		goto L99
	}
L98:
	;
	v317 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+v314)), 0, 1))) = uint8(v317)
	goto L89
L99:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v309)
	v314 = v303 + int32(1)
	if int32(45) != v314 {
		v303 = v314
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v345 = v336
	goto L1
}
func F_wolfSSL_X509_ext_get_critical_by_NID(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	v3 = int32(0)
	if l0 == v3 {
		v49 = v3
		return v49
	} else {
		switch base.I32_rotl(l1-int32(2145000874), int32(16)) {
		case 0:
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
			v49 = int32(base.Ui32(v44)>>(uint(int32(6))%32)) & int32(1)
			return v49
		default:
			v49 = v3
			return v49
		case 2:
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 355, 1))))
			return v22 & int32(1)
		case 6:
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
			v39 = int32(1)
			return int32(base.Ui32(v38)>>(uint(v39)%32)) & v39
		case 18:
			v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
			return int32(base.Ui32(v10)>>(uint(int32(11))%32)) & int32(1)
		case 20:
			v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
			return int32(base.Ui32(v16)>>(uint(int32(14))%32)) & int32(1)
		case 22:
			v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
			return int32(base.Ui32(v32)>>(uint(int32(5))%32)) & int32(1)
		case 23:
			v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
			return int32(base.Ui32(v26)>>(uint(int32(9))%32)) & int32(1)
		}
	}
}
func F_wolfSSL_X509_get0_tbs_sigalg(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	if l0 != 0 {
		v5 = l0 + int32(3336)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wolfSSL_X509_get_ext_by_OBJ(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var __phi32 int32
	_ = __phi32
	var v37 int32
	_ = v37
	var __phi37 int32
	_ = __phi37
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	v12 = int32(-1)
	if l0 == int32(0) {
		v205 = v12
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v205
L2:
	;
	if l1 == int32(0) {
		v205 = v12
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = F_wolfSSL_X509_get0_extensions(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v17 == int32(0) {
		v205 = v12
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v25 = l2 | l2>>(uint(int32(31))%32)
	v27 = v25 + int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v28 <= v27 {
		v205 = v12
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v31 = l1 + int32(4)
	__phi32 = v27
	__phi37 = v25
	v32 = __phi32
	v37 = __phi37
	goto L8
L8:
	;
	if int32(0) <= v37 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v205 = int32(-1)
	goto L1
L10:
	;
	v199 = v32 + int32(1)
	if v199 != v28 {
		__phi32 = v199
		__phi37 = v32
		v32 = __phi32
		v37 = __phi37
		goto L8
	} else {
		goto L72
	}
L11:
	;
	v45 = v32
	v48 = v17
	goto L14
L12:
	;
	v68 = v17
	goto L13
L13:
	;
	v77 = v68 + int32(4)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4)))
	if v78 != int32(5) {
		goto L21
	} else {
		goto L22
	}
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
	if v56 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v56 == int32(0) {
		goto L10
	} else {
		goto L20
	}
L16:
	;
	v57 = int32(1)
	if base.Ui32(v57) < base.Ui32(v45) {
		v45 = v45 - v57
		v48 = v56
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	goto L18
L20:
	;
	v68 = v56
	goto L13
L21:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v81 == int32(0) {
		goto L10
	} else {
		goto L24
	}
L22:
	;
	v84 = v77
	goto L23
L23:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v85 == int32(0) {
		goto L10
	} else {
		goto L25
	}
L24:
	;
	v84 = v81
	goto L23
L25:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v88 == int32(0) {
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v91 == int32(0) {
		goto L10
	} else {
		goto L27
	}
L27:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 60, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v94 != v95 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 48, 4)))
	if v97 != int32(2145000874) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v159 = int32(0)
	if v94 == v159 {
		v183 = v159
		goto L63
	} else {
		goto L64
	}
L31:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v100 != int32(2145000874) {
		goto L10
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v105 = base.B2i32(base.Ui32(v95) < base.Ui32(v94))
	if base.Ui32(v95) < base.Ui32(v94) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L33
L35:
	;
	v106 = v94 - v95
	goto L37
L36:
	;
	v106 = v95 - v94
	goto L37
L37:
	;
	if base.Ui32(v94) < base.Ui32(v95) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v108 = v94
	goto L40
L39:
	;
	v108 = v95
	goto L40
L40:
	;
	v110 = v85 + int32(4)
	if base.Ui32(v95) < base.Ui32(v94) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v111 = v31
	goto L43
L42:
	;
	v111 = v110
	goto L43
L43:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	if base.Ui32(v95) < base.Ui32(v94) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v113 = v110
	goto L46
L45:
	;
	v113 = v31
	goto L46
L46:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v116 = int32(0)
	goto L47
L47:
	;
	v128 = int32(0)
	if v108 == v128 {
		v152 = v128
		goto L50
	} else {
		goto L51
	}
L48:
	;
	return v32
L49:
	;
	if v152 != 0 {
		goto L58
	} else {
		goto L59
	}
L50:
	;
	goto L49
L51:
	;
	v133 = v116 + v114
	v134 = v112
	v135 = v108
	goto L52
L52:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	if v139 == v140 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v152 = v139 - v140
	goto L50
L54:
	;
	v142 = int32(1)
	v147 = v135 - v142
	if v147 != 0 {
		v133 = v133 + v142
		v134 = v134 + v142
		v135 = v147
		goto L52
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	goto L53
L57:
	;
	v152 = v128
	goto L50
L58:
	;
	v156 = v116 + int32(1)
	if base.Ui32(v156) <= base.Ui32(v106) {
		v116 = v156
		goto L47
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	goto L48
L61:
	;
	goto L10
L62:
	;
	if v183 != 0 {
		goto L10
	} else {
		goto L71
	}
L63:
	;
	goto L62
L64:
	;
	v164 = v88
	v165 = v91
	v166 = v94
	goto L65
L65:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	if v170 == v171 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v183 = v170 - v171
	goto L63
L67:
	;
	v173 = int32(1)
	v178 = v166 - v173
	if v178 != 0 {
		v164 = v164 + v173
		v165 = v165 + v173
		v166 = v178
		goto L65
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	goto L66
L70:
	;
	v183 = v159
	goto L63
L71:
	;
	return v32
L72:
	;
	goto L9
}
func F_wolfSSL_X509_get_keyUsage(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 2))))
		return v6
	}
}
func F_wolfSSL_X509_get_name_oneline(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v336 int32
	_ = v336
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(368)
	m.G0 = v16
	if l0 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(368)
	return v336
L2:
	;
	v336 = int32(0)
	goto L1
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	if v20 <= int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	F_wolfSSL_Free(m, v318)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L69
	} else {
		goto L96
	}
L5:
	;
	if l1 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L6:
	;
	v291 = v4
	goto L5
L7:
	;
	goto L8
L8:
	;
	v34 = v4
	v35 = v4
	goto L9
L9:
	;
	if v34 == int32(16) {
		goto L2
	} else {
		goto L11
	}
L10:
	;
	v291 = v275
	goto L5
L11:
	;
	v44 = l0 + int32(596) + v34*int32(20)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	if v45 == int32(0) {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	v50 = v16 + int32(32)
	v51 = int32(80)
	v54 = m.G0
	v56 = v54 - int32(16)
	v57 = int32(-1)
	if l0 == int32(0) {
		v161 = v57
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v161 < int32(0) {
		goto L2
	} else {
		goto L46
	}
L14:
	;
	goto L13
L15:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4)))
	if v48 == v62 {
		v124 = l0 + int32(596)
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	if v125 == int32(0) {
		v161 = v57
		goto L14
	} else {
		goto L33
	}
L17:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	if v48 == v66 {
		v124 = l0 + int32(616)
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
	if v48 == v70 {
		v124 = l0 + int32(636)
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	if v48 == v74 {
		v124 = l0 + int32(656)
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4)))
	if v48 == v78 {
		v124 = l0 + int32(676)
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4)))
	if v48 == v82 {
		v124 = l0 + int32(696)
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4)))
	if v48 == v86 {
		v124 = l0 + int32(716)
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
	if v48 == v90 {
		v124 = l0 + int32(736)
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4)))
	if v48 == v94 {
		v124 = l0 + int32(756)
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
	if v48 == v98 {
		v124 = l0 + int32(776)
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v48 == v102 {
		v124 = l0 + int32(796)
		goto L16
	} else {
		goto L27
	}
L27:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
	if v48 == v106 {
		v124 = l0 + int32(816)
		goto L16
	} else {
		goto L28
	}
L28:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4)))
	if v48 == v110 {
		v124 = l0 + int32(836)
		goto L16
	} else {
		goto L29
	}
L29:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 864, 4)))
	if v48 == v114 {
		v124 = l0 + int32(856)
		goto L16
	} else {
		goto L30
	}
L30:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	if v48 == v118 {
		v124 = l0 + int32(876)
		goto L16
	} else {
		goto L31
	}
L31:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 904, 4)))
	if v120 != v48 {
		v161 = v57
		goto L14
	} else {
		goto L32
	}
L32:
	;
	v124 = l0 + int32(896)
	goto L16
L33:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 76, 4)))
	if v128 == int32(0) {
		v161 = v57
		goto L14
	} else {
		goto L34
	}
L34:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 64, 4)))
	if v50 == int32(0) {
		v161 = v131
		goto L14
	} else {
		goto L35
	}
L35:
	;
	goto L37
L37:
	;
	goto L38
L38:
	;
	v140 = v131 + int32(1)
	if base.Ui32(v51) <= base.Ui32(v140) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v142 = int32(-1)
	goto L41
L40:
	;
	v142 = int32(0)
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4))) = v142
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v150 = v144&v51 | v140&(v146^int32(-1))
	v152 = v150 - int32(1)
	if v150 <= int32(0) {
		v161 = v152
		goto L14
	} else {
		goto L42
	}
L42:
	;
	if v152 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	base.MemoryCopy(m, v50, v128, v152)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v157 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v152)), 0, 1))) = uint8(v157)
	v161 = v152
	goto L14
L46:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	if v168 == int32(40) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v232 = F_strlen(m, v222)
	mBase = m.M
	if v34 != v20-int32(1) {
		goto L66
	} else {
		goto L67
	}
L48:
	;
	v222 = int32(8813334)
	goto L47
L49:
	;
	goto L50
L50:
	;
	v177 = int32(-2160)
	goto L55
L51:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 12, 4)))
	if v216 == int32(0) {
		goto L2
	} else {
		goto L64
	}
L52:
	;
	v215 = v177 + int32(18531552)
	goto L51
L53:
	;
	v215 = v177 + int32(18531572)
	goto L51
L54:
	;
	v215 = v177 + int32(18531592)
	goto L51
L55:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(18531552))), 0, 4)))
	if v189 == v168 {
		goto L52
	} else {
		goto L57
	}
L56:
	;
	v215 = v177 + int32(18531612)
	goto L51
L57:
	;
	if v177 == int32(0) {
		goto L2
	} else {
		goto L58
	}
L58:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(18531572))), 0, 4)))
	if v195 == v168 {
		goto L53
	} else {
		goto L59
	}
L59:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(18531592))), 0, 4)))
	if v199 == v168 {
		goto L54
	} else {
		goto L60
	}
L60:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(18531612))), 0, 4)))
	if v168 != v203 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v177 = v177 + int32(80)
	goto L55
L62:
	;
	goto L63
L63:
	;
	goto L56
L64:
	;
	v222 = v216
	goto L47
L65:
	;
	v275 = v272 + v35
	if int32(256) < v275 {
		v318 = v274
		goto L4
	} else {
		goto L80
	}
L66:
	;
	v236 = v161 + v232 + int32(4)
	v237 = F_wolfSSL_Malloc(m, v236)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	v257 = v161 + v232 + int32(2)
	v258 = F_wolfSSL_Malloc(m, v257)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L69
	} else {
		goto L75
	}
L69:
	;
	return int32(0)
L70:
	;
	if v237 == int32(0) {
		goto L2
	} else {
		goto L71
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v16 + int32(32)
	v250 = F_snprintf(m, v237, v236, int32(8930906), v16+int32(16))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	if v250 < int32(0) {
		v318 = v237
		goto L4
	} else {
		goto L73
	}
L73:
	;
	if v250 < v236 {
		v272 = v250
		v274 = v237
		goto L65
	} else {
		goto L74
	}
L74:
	;
	v318 = v237
	goto L4
L75:
	;
	if v258 == int32(0) {
		goto L2
	} else {
		goto L76
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v16 + int32(32)
	v267 = F_snprintf(m, v258, v257, int32(8505796), v16)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L69
	} else {
		goto L77
	}
L77:
	;
	if v267 < int32(0) {
		v318 = v258
		goto L4
	} else {
		goto L78
	}
L78:
	;
	if v257 <= v267 {
		v318 = v258
		goto L4
	} else {
		goto L79
	}
L79:
	;
	v272 = v267
	v274 = v258
	goto L65
L80:
	;
	if v272 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	base.MemoryCopy(m, v16+int32(112)+v35, v274, v272)
	goto L83
L82:
	;
	goto L83
L83:
	;
	F_wolfSSL_Free(m, v274)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L69
	} else {
		goto L84
	}
L84:
	;
	v285 = v34 + int32(1)
	if v285 != v20 {
		v34 = v285
		v35 = v275
		goto L9
	} else {
		goto L85
	}
L85:
	;
	goto L10
L86:
	;
	if v291 != 0 {
		goto L93
	} else {
		goto L94
	}
L87:
	;
	v304 = F_wolfSSL_Malloc(m, v291+int32(1))
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L69
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	if l2 <= v291 {
		goto L2
	} else {
		goto L92
	}
L90:
	;
	if v304 == int32(0) {
		goto L2
	} else {
		goto L91
	}
L91:
	;
	v309 = v304
	goto L86
L92:
	;
	v309 = l1
	goto L86
L93:
	;
	base.MemoryCopy(m, v309, v16+int32(112), v291)
	goto L95
L94:
	;
	goto L95
L95:
	;
	v314 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v291)), 0, 1))) = uint8(v314)
	v336 = v309
	goto L1
L96:
	;
	goto L2
}
func F_wolfSSL_X509_get_notAfter(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	if l0 != 0 {
		v5 = l0 - int32(-64)
	} else {
		v5 = int32(0)
	}
	return v5
}
func F_wolfSSL_X509_get_pathLength(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
		return v6
	}
}
func F_wolfSSL_X509_notBefore(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v7 int32
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	v2 = int32(0)
	v4, v4__h = 0x0, 0x0
	if l0 == v2 {
		v26 = v2
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		if base.Ui32(int32(30)) < base.Ui32(v7) {
			v26 = v2
		} else {
			v10, v10__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(3356), v10, v10__h)
			base.Simd_p_v128_store(m, l0, int32(3372), v4, v4__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3357, 1))) = uint8(v7)
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3356, 1))) = uint8(v16)
			if v7 != 0 {
				base.MemoryCopy(m, l0+int32(3358), l0+int32(24), v7)
			} else {
			}
			v26 = l0 + int32(3356)
		}
	}
	return v26
}
func F_wolfSSL_X509_print(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_X509_print_ex(m, l0, l1, l1, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F_wolfSSL_X509_print_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v104 int32
	_ = v104
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v399 int32
	_ = v399
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v465 int32
	_ = v465
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v803 int32
	_ = v803
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v853 int32
	_ = v853
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v892 int32
	_ = v892
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v903 int32
	_ = v903
	var v910 int32
	_ = v910
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v928 int32
	_ = v928
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v946 int32
	_ = v946
	var v950 int32
	_ = v950
	var v955 int32
	_ = v955
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v966 int32
	_ = v966
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v993 int32
	_ = v993
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1022 int32
	_ = v1022
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1035 int32
	_ = v1035
	var v1042 int32
	_ = v1042
	var v1044 int32
	_ = v1044
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1057 int32
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1065 int32
	_ = v1065
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1088 int32
	_ = v1088
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1102 int32
	_ = v1102
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1119 int32
	_ = v1119
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1130 int32
	_ = v1130
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1141 int32
	_ = v1141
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
	var v1164 int32
	_ = v1164
	var v1168 int32
	_ = v1168
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1194 int32
	_ = v1194
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1202 int32
	_ = v1202
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1242 int32
	_ = v1242
	var v1251 int32
	_ = v1251
	var v1255 int32
	_ = v1255
	var v1261 int32
	_ = v1261
	var v1265 int32
	_ = v1265
	var v1272 int32
	_ = v1272
	var v1275 int32
	_ = v1275
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1287 int32
	_ = v1287
	var v1293 int32
	_ = v1293
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1305 int32
	_ = v1305
	var v1317 int32
	_ = v1317
	var v1320 int32
	_ = v1320
	var v1323 int32
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1333 int32
	_ = v1333
	var v1336 int32
	_ = v1336
	var v1355 int32
	_ = v1355
	var v1373 int32
	_ = v1373
	var v1376 int32
	_ = v1376
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1394 int32
	_ = v1394
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1405 int32
	_ = v1405
	var v1412 int32
	_ = v1412
	var v1416 int32
	_ = v1416
	var v1417 int32
	_ = v1417
	var v1419 int32
	_ = v1419
	var v1420 int32
	_ = v1420
	var v1423 int32
	_ = v1423
	var v1430 int32
	_ = v1430
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1437 int32
	_ = v1437
	var v1438 int32
	_ = v1438
	var v1441 int32
	_ = v1441
	var v1448 int32
	_ = v1448
	var v1452 int32
	_ = v1452
	var v1457 int32
	_ = v1457
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1468 int32
	_ = v1468
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1482 int32
	_ = v1482
	var v1485 int32
	_ = v1485
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1493 int32
	_ = v1493
	var v1495 int32
	_ = v1495
	var v1500 int32
	_ = v1500
	var v1501 int32
	_ = v1501
	var v1502 int32
	_ = v1502
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1518 int32
	_ = v1518
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1524 int32
	_ = v1524
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1533 int32
	_ = v1533
	var v1537 int32
	_ = v1537
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1559 int32
	_ = v1559
	var v1562 int32
	_ = v1562
	var v1567 int32
	_ = v1567
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1577 int32
	_ = v1577
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1583 int32
	_ = v1583
	var v1585 int32
	_ = v1585
	var v1586 int32
	_ = v1586
	var v1590 int32
	_ = v1590
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1599 int32
	_ = v1599
	var v1600 int32
	_ = v1600
	var v1604 int32
	_ = v1604
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1615 int32
	_ = v1615
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1626 int32
	_ = v1626
	var v1628 int32
	_ = v1628
	var v1632 int32
	_ = v1632
	var v1635 int32
	_ = v1635
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1638 int32
	_ = v1638
	var v1643 int32
	_ = v1643
	var v1645 int32
	_ = v1645
	var v1648 int32
	_ = v1648
	var v1656 int32
	_ = v1656
	var v1658 int32
	_ = v1658
	var v1661 int32
	_ = v1661
	var v1666 int32
	_ = v1666
	var v1670 int32
	_ = v1670
	var v1680 int32
	_ = v1680
	var v1682 int32
	_ = v1682
	var v1683 int32
	_ = v1683
	var v1691 int32
	_ = v1691
	var v1694 int32
	_ = v1694
	var v1696 int32
	_ = v1696
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1704 int32
	_ = v1704
	var v1718 int32
	_ = v1718
	var v1719 int32
	_ = v1719
	var v1724 int32
	_ = v1724
	var v1726 int32
	_ = v1726
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1736 int32
	_ = v1736
	var v1739 int32
	_ = v1739
	var v1744 int32
	_ = v1744
	var v1753 int32
	_ = v1753
	var v1757 int32
	_ = v1757
	var v1763 int32
	_ = v1763
	var v1767 int32
	_ = v1767
	var v1774 int32
	_ = v1774
	var v1777 int32
	_ = v1777
	var v1787 int32
	_ = v1787
	var v1788 int32
	_ = v1788
	var v1789 int32
	_ = v1789
	var v1795 int32
	_ = v1795
	var v1798 int32
	_ = v1798
	var v1799 int32
	_ = v1799
	var v1802 int32
	_ = v1802
	var v1807 int32
	_ = v1807
	var v1819 int32
	_ = v1819
	var v1822 int32
	_ = v1822
	var v1825 int32
	_ = v1825
	var v1827 int32
	_ = v1827
	var v1835 int32
	_ = v1835
	var v1838 int32
	_ = v1838
	var v1857 int32
	_ = v1857
	var v1875 int32
	_ = v1875
	var v1878 int32
	_ = v1878
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1896 int32
	_ = v1896
	var v1900 int32
	_ = v1900
	var v1901 int32
	_ = v1901
	var v1903 int32
	_ = v1903
	var v1904 int32
	_ = v1904
	var v1907 int32
	_ = v1907
	var v1914 int32
	_ = v1914
	var v1918 int32
	_ = v1918
	var v1919 int32
	_ = v1919
	var v1921 int32
	_ = v1921
	var v1922 int32
	_ = v1922
	var v1925 int32
	_ = v1925
	var v1932 int32
	_ = v1932
	var v1936 int32
	_ = v1936
	var v1937 int32
	_ = v1937
	var v1939 int32
	_ = v1939
	var v1940 int32
	_ = v1940
	var v1943 int32
	_ = v1943
	var v1950 int32
	_ = v1950
	var v1954 int32
	_ = v1954
	var v1959 int32
	_ = v1959
	var v1963 int32
	_ = v1963
	var v1964 int32
	_ = v1964
	var v1965 int32
	_ = v1965
	var v1966 int32
	_ = v1966
	var v1970 int32
	_ = v1970
	var v1977 int32
	_ = v1977
	var v1978 int32
	_ = v1978
	var v1979 int32
	_ = v1979
	var v1984 int32
	_ = v1984
	var v1987 int32
	_ = v1987
	var v1992 int32
	_ = v1992
	var v1993 int32
	_ = v1993
	var v1995 int32
	_ = v1995
	var v1997 int32
	_ = v1997
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2004 int32
	_ = v2004
	var v2012 int32
	_ = v2012
	var v2013 int32
	_ = v2013
	var v2014 int32
	_ = v2014
	var v2020 int32
	_ = v2020
	var v2021 int32
	_ = v2021
	var v2022 int32
	_ = v2022
	var v2026 int32
	_ = v2026
	var v2030 int32
	_ = v2030
	var v2031 int32
	_ = v2031
	var v2035 int32
	_ = v2035
	var v2039 int32
	_ = v2039
	var v2046 int32
	_ = v2046
	var v2048 int32
	_ = v2048
	var v2055 int32
	_ = v2055
	var v2056 int32
	_ = v2056
	var v2057 int32
	_ = v2057
	var v2058 int32
	_ = v2058
	var v2059 int32
	_ = v2059
	var v2061 int32
	_ = v2061
	var v2064 int32
	_ = v2064
	var v2069 int32
	_ = v2069
	var v2071 int32
	_ = v2071
	var v2072 int32
	_ = v2072
	var v2074 int32
	_ = v2074
	var v2076 int32
	_ = v2076
	var v2077 int32
	_ = v2077
	var v2079 int32
	_ = v2079
	var v2082 int32
	_ = v2082
	var v2083 int32
	_ = v2083
	var v2085 int32
	_ = v2085
	var v2087 int32
	_ = v2087
	var v2088 int32
	_ = v2088
	var v2092 int32
	_ = v2092
	var v2098 int32
	_ = v2098
	var v2099 int32
	_ = v2099
	var v2101 int32
	_ = v2101
	var v2102 int32
	_ = v2102
	var v2106 int32
	_ = v2106
	var v2114 int32
	_ = v2114
	var v2115 int32
	_ = v2115
	var v2117 int32
	_ = v2117
	var v2120 int32
	_ = v2120
	var v2123 int32
	_ = v2123
	var v2128 int32
	_ = v2128
	var v2130 int32
	_ = v2130
	var v2134 int32
	_ = v2134
	var v2137 int32
	_ = v2137
	var v2138 int32
	_ = v2138
	var v2139 int32
	_ = v2139
	var v2140 int32
	_ = v2140
	var v2145 int32
	_ = v2145
	var v2147 int32
	_ = v2147
	var v2150 int32
	_ = v2150
	var v2158 int32
	_ = v2158
	var v2160 int32
	_ = v2160
	var v2163 int32
	_ = v2163
	var v2168 int32
	_ = v2168
	var v2172 int32
	_ = v2172
	var v2182 int32
	_ = v2182
	var v2184 int32
	_ = v2184
	var v2185 int32
	_ = v2185
	var v2193 int32
	_ = v2193
	var v2196 int32
	_ = v2196
	var v2198 int32
	_ = v2198
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2206 int32
	_ = v2206
	var v2220 int32
	_ = v2220
	var v2221 int32
	_ = v2221
	var v2226 int32
	_ = v2226
	var v2228 int32
	_ = v2228
	var v2229 int32
	_ = v2229
	var v2230 int32
	_ = v2230
	var v2231 int32
	_ = v2231
	var v2238 int32
	_ = v2238
	var v2241 int32
	_ = v2241
	var v2246 int32
	_ = v2246
	var v2255 int32
	_ = v2255
	var v2259 int32
	_ = v2259
	var v2265 int32
	_ = v2265
	var v2269 int32
	_ = v2269
	var v2276 int32
	_ = v2276
	var v2279 int32
	_ = v2279
	var v2289 int32
	_ = v2289
	var v2290 int32
	_ = v2290
	var v2291 int32
	_ = v2291
	var v2297 int32
	_ = v2297
	var v2300 int32
	_ = v2300
	var v2301 int32
	_ = v2301
	var v2304 int32
	_ = v2304
	var v2309 int32
	_ = v2309
	var v2321 int32
	_ = v2321
	var v2324 int32
	_ = v2324
	var v2327 int32
	_ = v2327
	var v2329 int32
	_ = v2329
	var v2337 int32
	_ = v2337
	var v2340 int32
	_ = v2340
	var v2359 int32
	_ = v2359
	var v2377 int32
	_ = v2377
	var v2380 int32
	_ = v2380
	var v2390 int32
	_ = v2390
	var v2391 int32
	_ = v2391
	var v2398 int32
	_ = v2398
	var v2402 int32
	_ = v2402
	var v2403 int32
	_ = v2403
	var v2405 int32
	_ = v2405
	var v2406 int32
	_ = v2406
	var v2409 int32
	_ = v2409
	var v2416 int32
	_ = v2416
	var v2420 int32
	_ = v2420
	var v2421 int32
	_ = v2421
	var v2423 int32
	_ = v2423
	var v2424 int32
	_ = v2424
	var v2427 int32
	_ = v2427
	var v2434 int32
	_ = v2434
	var v2438 int32
	_ = v2438
	var v2439 int32
	_ = v2439
	var v2441 int32
	_ = v2441
	var v2442 int32
	_ = v2442
	var v2445 int32
	_ = v2445
	var v2452 int32
	_ = v2452
	var v2456 int32
	_ = v2456
	var v2461 int32
	_ = v2461
	var v2465 int32
	_ = v2465
	var v2466 int32
	_ = v2466
	var v2467 int32
	_ = v2467
	var v2468 int32
	_ = v2468
	var v2472 int32
	_ = v2472
	var v2479 int32
	_ = v2479
	var v2480 int32
	_ = v2480
	var v2481 int32
	_ = v2481
	var v2486 int32
	_ = v2486
	var v2489 int32
	_ = v2489
	var v2494 int32
	_ = v2494
	var v2495 int32
	_ = v2495
	var v2497 int32
	_ = v2497
	var v2499 int32
	_ = v2499
	var v2504 int32
	_ = v2504
	var v2505 int32
	_ = v2505
	var v2506 int32
	_ = v2506
	var v2514 int32
	_ = v2514
	var v2515 int32
	_ = v2515
	var v2516 int32
	_ = v2516
	var v2522 int32
	_ = v2522
	var v2523 int32
	_ = v2523
	var v2524 int32
	_ = v2524
	var v2528 int32
	_ = v2528
	var v2532 int32
	_ = v2532
	var v2533 int32
	_ = v2533
	var v2537 int32
	_ = v2537
	var v2541 int32
	_ = v2541
	var v2548 int32
	_ = v2548
	var v2550 int32
	_ = v2550
	var v2557 int32
	_ = v2557
	var v2558 int32
	_ = v2558
	var v2559 int32
	_ = v2559
	var v2560 int32
	_ = v2560
	var v2562 int32
	_ = v2562
	var v2563 int32
	_ = v2563
	var v2566 int32
	_ = v2566
	var v2571 int32
	_ = v2571
	var v2573 int32
	_ = v2573
	var v2574 int32
	_ = v2574
	var v2576 int32
	_ = v2576
	var v2577 int32
	_ = v2577
	var v2578 int32
	_ = v2578
	var v2580 int32
	_ = v2580
	var v2583 int32
	_ = v2583
	var v2591 int32
	_ = v2591
	var v2592 int32
	_ = v2592
	var v2593 int32
	_ = v2593
	var v2601 int32
	_ = v2601
	var v2602 int32
	_ = v2602
	var v2612 int32
	_ = v2612
	var v2627 int64
	_ = v2627
	var v2631, v2631__h uint64
	_, _ = v2631, v2631__h
	var v2656 int32
	_ = v2656
	var v2659 int32
	_ = v2659
	var v2660 int32
	_ = v2660
	var v2661 int32
	_ = v2661
	var v2666 int32
	_ = v2666
	var v2669 int32
	_ = v2669
	var v2670 int32
	_ = v2670
	var v2673 int32
	_ = v2673
	var v2674 int32
	_ = v2674
	var v2679 int32
	_ = v2679
	var v2682 int32
	_ = v2682
	var v2695 int32
	_ = v2695
	var v2696 int32
	_ = v2696
	var v2699 int32
	_ = v2699
	var v2708 int32
	_ = v2708
	var v2710 int32
	_ = v2710
	var v2712 int32
	_ = v2712
	var v2724 int32
	_ = v2724
	var v2726 int32
	_ = v2726
	var v2733 int32
	_ = v2733
	var v2741 int32
	_ = v2741
	var v2742 int32
	_ = v2742
	var v2751 int32
	_ = v2751
	var v2752 int32
	_ = v2752
	var v2753 int32
	_ = v2753
	var v2757 int32
	_ = v2757
	var v2764 int32
	_ = v2764
	var v2766 int32
	_ = v2766
	var v2767 int32
	_ = v2767
	var v2776 int32
	_ = v2776
	var v2792 int32
	_ = v2792
	var v2793 int32
	_ = v2793
	var v2796 int32
	_ = v2796
	var v2797 int32
	_ = v2797
	var v2800 int32
	_ = v2800
	var v2803 int32
	_ = v2803
	var v2818 int32
	_ = v2818
	var v2819 int32
	_ = v2819
	var v2822 int32
	_ = v2822
	var v2830 int32
	_ = v2830
	var v2831 int32
	_ = v2831
	var v2833 int32
	_ = v2833
	var v2845 int32
	_ = v2845
	var v2847 int32
	_ = v2847
	var v2854 int32
	_ = v2854
	var v2862 int32
	_ = v2862
	var v2863 int32
	_ = v2863
	var v2870 int32
	_ = v2870
	var v2873 int32
	_ = v2873
	var v2874 int32
	_ = v2874
	var v2877 int32
	_ = v2877
	var v2878 int32
	_ = v2878
	var v2889 int32
	_ = v2889
	var v2890 int32
	_ = v2890
	var v2898 int32
	_ = v2898
	var v2915 int32
	_ = v2915
	var v2916 int32
	_ = v2916
	var v2919 int32
	_ = v2919
	var v2920 int32
	_ = v2920
	var v2925 int32
	_ = v2925
	var v2934 int32
	_ = v2934
	var v2942 int32
	_ = v2942
	var v2943 int32
	_ = v2943
	var v2948 int32
	_ = v2948
	var v2949 int32
	_ = v2949
	var v2952 int32
	_ = v2952
	var v2953 int32
	_ = v2953
	var v2958 int32
	_ = v2958
	var v2965 int32
	_ = v2965
	var v2972 int32
	_ = v2972
	var v2973 int32
	_ = v2973
	var v2977 int32
	_ = v2977
	var v2980 int32
	_ = v2980
	var v2981 int32
	_ = v2981
	var v2982 int32
	_ = v2982
	var v2985 int32
	_ = v2985
	var v2990 int32
	_ = v2990
	var v2991 int32
	_ = v2991
	var v2994 int32
	_ = v2994
	var v3001 int32
	_ = v3001
	var v3002 int32
	_ = v3002
	var v3012 int32
	_ = v3012
	var v3013 int32
	_ = v3013
	var v3016 int32
	_ = v3016
	var v3017 int32
	_ = v3017
	var v3024 int32
	_ = v3024
	var v3025 int32
	_ = v3025
	var v3035 int32
	_ = v3035
	var v3036 int32
	_ = v3036
	var v3039 int32
	_ = v3039
	var v3040 int32
	_ = v3040
	var v3047 int32
	_ = v3047
	var v3048 int32
	_ = v3048
	var v3058 int32
	_ = v3058
	var v3059 int32
	_ = v3059
	var v3062 int32
	_ = v3062
	var v3063 int32
	_ = v3063
	var v3070 int32
	_ = v3070
	var v3071 int32
	_ = v3071
	var v3081 int32
	_ = v3081
	var v3082 int32
	_ = v3082
	var v3085 int32
	_ = v3085
	var v3086 int32
	_ = v3086
	var v3093 int32
	_ = v3093
	var v3094 int32
	_ = v3094
	var v3104 int32
	_ = v3104
	var v3105 int32
	_ = v3105
	var v3108 int32
	_ = v3108
	var v3109 int32
	_ = v3109
	var v3116 int32
	_ = v3116
	var v3117 int32
	_ = v3117
	var v3127 int32
	_ = v3127
	var v3128 int32
	_ = v3128
	var v3131 int32
	_ = v3131
	var v3132 int32
	_ = v3132
	var v3139 int32
	_ = v3139
	var v3140 int32
	_ = v3140
	var v3150 int32
	_ = v3150
	var v3151 int32
	_ = v3151
	var v3154 int32
	_ = v3154
	var v3155 int32
	_ = v3155
	var v3162 int32
	_ = v3162
	var v3163 int32
	_ = v3163
	var v3172 int32
	_ = v3172
	var v3173 int32
	_ = v3173
	var v3179 int32
	_ = v3179
	var v3180 int32
	_ = v3180
	var v3183 int32
	_ = v3183
	var v3184 int32
	_ = v3184
	var v3187 int32
	_ = v3187
	var v3194 int32
	_ = v3194
	var v3201 int32
	_ = v3201
	var v3202 int32
	_ = v3202
	var v3206 int32
	_ = v3206
	var v3209 int32
	_ = v3209
	var v3210 int32
	_ = v3210
	var v3211 int32
	_ = v3211
	var v3214 int32
	_ = v3214
	var v3219 int32
	_ = v3219
	var v3220 int32
	_ = v3220
	var v3223 int32
	_ = v3223
	var v3230 int32
	_ = v3230
	var v3231 int32
	_ = v3231
	var v3241 int32
	_ = v3241
	var v3242 int32
	_ = v3242
	var v3245 int32
	_ = v3245
	var v3246 int32
	_ = v3246
	var v3253 int32
	_ = v3253
	var v3254 int32
	_ = v3254
	var v3264 int32
	_ = v3264
	var v3265 int32
	_ = v3265
	var v3268 int32
	_ = v3268
	var v3269 int32
	_ = v3269
	var v3276 int32
	_ = v3276
	var v3277 int32
	_ = v3277
	var v3287 int32
	_ = v3287
	var v3288 int32
	_ = v3288
	var v3291 int32
	_ = v3291
	var v3292 int32
	_ = v3292
	var v3299 int32
	_ = v3299
	var v3300 int32
	_ = v3300
	var v3310 int32
	_ = v3310
	var v3311 int32
	_ = v3311
	var v3314 int32
	_ = v3314
	var v3315 int32
	_ = v3315
	var v3322 int32
	_ = v3322
	var v3323 int32
	_ = v3323
	var v3333 int32
	_ = v3333
	var v3334 int32
	_ = v3334
	var v3340 int32
	_ = v3340
	var v3341 int32
	_ = v3341
	var v3354 int32
	_ = v3354
	var v3355 int32
	_ = v3355
	var v3360 int32
	_ = v3360
	var v3361 int32
	_ = v3361
	var v3371 int32
	_ = v3371
	var v3386 int32
	_ = v3386
	var v3398 int32
	_ = v3398
	var v3413 int32
	_ = v3413
	var v3421 int32
	_ = v3421
	var v3442 int32
	_ = v3442
	var v3443 int32
	_ = v3443
	var v3448 int32
	_ = v3448
	var v3449 int32
	_ = v3449
	var v3455 int32
	_ = v3455
	v5 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(176)
	m.G0 = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 8))) = int64(16451328736981833)
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8808466, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 1))) = uint8(v29)
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8808458, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 72, 8))) = v32
	if l0 == v5 {
		v3455 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v24 + int32(176)
	return v3455
L2:
	;
	if l1 == int32(0) {
		v3455 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v41 = F_wolfSSL_BIO_write(m, l0, int32(8947110), int32(13))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v41 <= int32(0) {
		v3455 = v5
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v49 = F_wolfSSL_BIO_write(m, l0, int32(8947380), int32(10))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if v49 <= int32(0) {
		v3455 = v5
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4))) = int32(8808711)
	v66 = F_snprintf(m, v24+int32(96), int32(80), int32(8505596), v24+int32(48))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	if base.Ui32(int32(79)) < base.Ui32(v66) {
		v3455 = v5
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v72 = F_wolfSSL_BIO_write(m, l0, v24+int32(96), v66)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	if v72 <= int32(0) {
		v3455 = v5
		goto L1
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4))) = v53&int32(255) - int32(1)
	v88 = F_snprintf(m, v24+int32(96), int32(80), int32(8951058), v24+int32(32))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(int32(80)) <= base.Ui32(v88) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v3455 = v5
	goto L1
L15:
	;
	goto L16
L16:
	;
	v94 = F_wolfSSL_BIO_write(m, l0, v24+int32(96), v88)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	if v94 <= int32(0) {
		v3455 = v5
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v98, v98__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v24, int32(112), v98, v98__h)
	base.Simd_p_v128_store(m, v24, int32(96), v98, v98__h)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v104 <= int32(32) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v104 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v120 = F_X509PrintSignature(m, l0, l1, int32(1), int32(8))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L4
	} else {
		goto L26
	}
L22:
	;
	base.MemoryCopy(m, v24+int32(96), l1+int32(356), v104)
	goto L24
L23:
	;
	goto L24
L24:
	;
	F_X509PrintSerial_ex(m, l0, v24+int32(96), v104, int32(1), int32(8))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	if v120 == int32(0) {
		v3455 = v5
		goto L1
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v24 + int32(88)
	v137 = F_snprintf(m, v24+int32(96), int32(80), int32(8505596), v24+int32(16))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L4
	} else {
		goto L30
	}
L28:
	;
	v158 = F_wolfSSL_BIO_write(m, l0, int32(8953108), int32(1))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L4
	} else {
		goto L36
	}
L29:
	;
	v3455 = int32(0)
	goto L1
L30:
	;
	if int32(79) < v137 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v143 = F_wolfSSL_BIO_write(m, l0, v24+int32(96), v137)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L4
	} else {
		goto L32
	}
L32:
	;
	if v143 <= int32(0) {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v147 = int32(0)
	v152 = F_wolfSSL_X509_NAME_print_ex(m, l0, l1+int32(752), int32(1), v147)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L4
	} else {
		goto L34
	}
L34:
	;
	if v152 != 0 {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	goto L29
L36:
	;
	if v158 <= int32(0) {
		v3455 = v147
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v164 = F_wolfSSL_BIO_write(m, l0, int32(8931168), int32(17))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L4
	} else {
		goto L38
	}
L38:
	;
	if v164 <= int32(0) {
		v3455 = v147
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v170 = F_wolfSSL_BIO_write(m, l0, int32(8929348), int32(24))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	if v170 <= int32(0) {
		v3455 = v147
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if int32(0) < v174 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v202 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 175, 1))) = uint8(v202)
	v205 = v24 + int32(96)
	v208 = F_strlen(m, v205)
	mBase = m.M
	v209 = F_wolfSSL_BIO_write(m, l0, v205, v208)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L4
	} else {
		goto L50
	}
L43:
	;
	v178 = l1 + int32(24)
	v183 = F_GetTimeString(m, v178, int32(23), v24+int32(96), int32(80), v174)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L4
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	base.MemoryCopy(m, v24+int32(96), int32(15930112), int32(79))
	goto L42
L46:
	;
	if v183 == int32(1) {
		goto L42
	} else {
		goto L47
	}
L47:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v192 = F_GetTimeString(m, v178, int32(24), v24+int32(96), int32(80), v191)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L4
	} else {
		goto L48
	}
L48:
	;
	if v192 == int32(1) {
		goto L42
	} else {
		goto L49
	}
L49:
	;
	v3455 = v147
	goto L1
L50:
	;
	if v209 <= int32(0) {
		v3455 = v147
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v215 = F_wolfSSL_BIO_write(m, l0, int32(8929857), int32(25))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L4
	} else {
		goto L52
	}
L52:
	;
	if v215 <= int32(0) {
		v3455 = v147
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if int32(0) < v219 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v247 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 175, 1))) = uint8(v247)
	v250 = v24 + int32(96)
	v253 = F_strlen(m, v250)
	mBase = m.M
	v254 = F_wolfSSL_BIO_write(m, l0, v250, v253)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L4
	} else {
		goto L62
	}
L55:
	;
	v223 = l1 - int32(-64)
	v228 = F_GetTimeString(m, v223, int32(23), v24+int32(96), int32(80), v219)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L4
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	base.MemoryCopy(m, v24+int32(96), int32(15930112), int32(79))
	goto L54
L58:
	;
	if v228 == int32(1) {
		goto L54
	} else {
		goto L59
	}
L59:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v237 = F_GetTimeString(m, v223, int32(24), v24+int32(96), int32(80), v236)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L4
	} else {
		goto L60
	}
L60:
	;
	if v237 == int32(1) {
		goto L54
	} else {
		goto L61
	}
L61:
	;
	v3455 = v147
	goto L1
L62:
	;
	if v254 <= int32(0) {
		v3455 = v147
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v260 = F_wolfSSL_BIO_write(m, l0, int32(15929498), int32(1))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L4
	} else {
		goto L64
	}
L64:
	;
	if v260 <= int32(0) {
		v3455 = v147
		goto L1
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v24 + int32(72)
	v275 = F_snprintf(m, v24+int32(96), int32(80), int32(8505596), v24)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L4
	} else {
		goto L68
	}
L66:
	;
	v296 = F_wolfSSL_BIO_write(m, l0, int32(8953108), int32(1))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L4
	} else {
		goto L74
	}
L67:
	;
	v3455 = int32(0)
	goto L1
L68:
	;
	if int32(79) < v275 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v281 = F_wolfSSL_BIO_write(m, l0, v24+int32(96), v275)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L4
	} else {
		goto L70
	}
L70:
	;
	if v281 <= int32(0) {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	v285 = int32(0)
	v290 = F_wolfSSL_X509_NAME_print_ex(m, l0, l1+int32(2044), int32(1), v285)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L4
	} else {
		goto L72
	}
L72:
	;
	if v290 != 0 {
		goto L66
	} else {
		goto L73
	}
L73:
	;
	goto L67
L74:
	;
	if v296 <= int32(0) {
		v3455 = v285
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v300 = m.G0
	v302 = v300 - int32(128)
	m.G0 = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 32, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 36, 4))) = int32(8953159)
	v314 = F_snprintf(m, v302+int32(48), int32(80), int32(8947044), v302+int32(32))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L4
	} else {
		goto L77
	}
L76:
	;
	m.G0 = v302 + int32(128)
	if v377 != int32(1) {
		v3455 = v285
		goto L1
	} else {
		goto L98
	}
L77:
	;
	if int32(79) < v314 {
		v377 = v5
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v320 = F_wolfSSL_BIO_write(m, l0, v302+int32(48), v314)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L4
	} else {
		goto L79
	}
L79:
	;
	if v320 <= int32(0) {
		v377 = v5
		goto L76
	} else {
		goto L80
	}
L80:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	if v324 != int32(826901527) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v368 = F_wolfSSL_X509_get_pubkey(m, l1)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L4
	} else {
		goto L94
	}
L82:
	;
	if v324 != int32(2025223203) {
		v377 = v5
		goto L76
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 16, 4))) = int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 20, 4))) = int32(8953159)
	v357 = F_snprintf(m, v302+int32(48), int32(80), int32(8940051), v302+int32(16))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L4
	} else {
		goto L90
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4))) = int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4))) = int32(8953159)
	v337 = F_snprintf(m, v302+int32(48), int32(80), int32(8936500), v302)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L4
	} else {
		goto L86
	}
L86:
	;
	if int32(79) < v337 {
		v377 = v5
		goto L76
	} else {
		goto L87
	}
L87:
	;
	v343 = F_wolfSSL_BIO_write(m, l0, v302+int32(48), v337)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L4
	} else {
		goto L88
	}
L88:
	;
	if int32(0) < v343 {
		goto L81
	} else {
		goto L89
	}
L89:
	;
	v377 = v5
	goto L76
L90:
	;
	if base.Ui32(int32(79)) < base.Ui32(v357) {
		v377 = v5
		goto L76
	} else {
		goto L91
	}
L91:
	;
	v363 = F_wolfSSL_BIO_write(m, l0, v302+int32(48), v357)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L4
	} else {
		goto L92
	}
L92:
	;
	if v363 <= int32(0) {
		v377 = v5
		goto L76
	} else {
		goto L93
	}
L93:
	;
	goto L81
L94:
	;
	if v368 == int32(0) {
		v377 = v5
		goto L76
	} else {
		goto L95
	}
L95:
	;
	v373 = F_wolfSSL_EVP_PKEY_print_public(m, l0, v368, int32(16), v302)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L4
	} else {
		goto L96
	}
L96:
	;
	F_wolfSSL_EVP_PKEY_free(m, v368)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L4
	} else {
		goto L97
	}
L97:
	;
	v377 = v373
	goto L76
L98:
	;
	v384 = m.G0
	v386 = v384 - int32(416)
	m.G0 = v386
	v389 = F_wolfSSL_X509_get_ext_count(m, l1)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L4
	} else {
		goto L100
	}
L99:
	;
	m.G0 = v386 + int32(416)
	if v3421 == int32(0) {
		v3455 = v285
		goto L1
	} else {
		goto L819
	}
L100:
	;
	if v389 <= int32(0) {
		v3421 = int32(1)
		goto L99
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 208, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 216, 4))) = int32(8808539)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 212, 4))) = int32(8953159)
	v399 = int32(0)
	v406 = F_snprintf(m, v386+int32(240), int32(80), int32(8935181), v386+int32(208))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L4
	} else {
		goto L102
	}
L102:
	;
	if int32(79) < v406 {
		v3421 = v399
		goto L99
	} else {
		goto L103
	}
L103:
	;
	v412 = F_wolfSSL_BIO_write(m, l0, v386+int32(240), v406)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L4
	} else {
		goto L104
	}
L104:
	;
	if v412 <= int32(0) {
		v3421 = v399
		goto L99
	} else {
		goto L105
	}
L105:
	;
	v417 = F_wolfSSL_Malloc(m, int32(80))
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L4
	} else {
		goto L106
	}
L106:
	;
	if v417 == int32(0) {
		v3421 = v399
		goto L99
	} else {
		goto L107
	}
L107:
	;
	v438 = int32(0)
	goto L109
L108:
	;
	F_wolfSSL_Free(m, v417)
	mBase = m.M
	v3413 = m.ExcPending
	if v3413 != 0 {
		goto L4
	} else {
		goto L818
	}
L109:
	;
	v444 = F_wolfSSL_X509_set_ext(m, l1, v438)
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L4
	} else {
		goto L113
	}
L110:
	;
	v3398 = int32(0)
	goto L108
L111:
	;
	goto L110
L112:
	;
	v3386 = v438 + int32(1)
	if v389 <= v3386 {
		v3398 = v3371
		goto L108
	} else {
		goto L816
	}
L113:
	;
	if v444 == int32(0) {
		v3371 = int32(1)
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	if v448 == int32(0) {
		goto L111
	} else {
		goto L115
	}
L115:
	;
	v453 = F_wolfSSL_OBJ_obj2txt(m, v417, int32(80), v448, int32(0))
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L4
	} else {
		goto L116
	}
L116:
	;
	if v453 == int32(0) {
		goto L111
	} else {
		goto L117
	}
L117:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 200, 4))) = v417
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 196, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 192, 4))) = int32(12)
	if v457 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v465 = int32(8578840)
	goto L120
L119:
	;
	v465 = int32(8929880)
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 204, 4))) = v465
	v473 = F_snprintf(m, v386+int32(240), int32(80), int32(8935188), v386+int32(192))
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L4
	} else {
		goto L121
	}
L121:
	;
	if int32(79) < v473 {
		goto L111
	} else {
		goto L122
	}
L122:
	;
	v479 = F_wolfSSL_BIO_write(m, l0, v386+int32(240), v473)
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L4
	} else {
		goto L123
	}
L123:
	;
	if v479 <= int32(0) {
		goto L111
	} else {
		goto L124
	}
L124:
	;
	v483 = F_wolfSSL_OBJ_obj2nid(m, v448)
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L4
	} else {
		goto L132
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 8, 4))) = v483
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 4, 4))) = int32(8953159)
	v3354 = F_snprintf(m, v386+int32(240), int32(80), int32(8938724), v386)
	mBase = m.M
	v3355 = m.ExcPending
	if v3355 != 0 {
		goto L4
	} else {
		goto L813
	}
L126:
	;
	v3183 = int32(1)
	v3184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 348, 4)))
	if v3184 == int32(0) {
		v3371 = v3183
		goto L112
	} else {
		goto L757
	}
L127:
	;
	v2952 = int32(1)
	v2953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 353, 1))))
	if v2953&int32(16) == int32(0) {
		v3371 = v2952
		goto L112
	} else {
		goto L674
	}
L128:
	;
	v2919 = int32(0)
	v2920 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 354, 1))))
	if v2920&int32(4) == v2919 {
		v3371 = v2919
		goto L112
	} else {
		goto L667
	}
L129:
	;
	v2796 = int32(0)
	v2797 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 353, 2))))
	if v2796 <= v2797 {
		v3371 = v2796
		goto L112
	} else {
		goto L636
	}
L130:
	;
	v2673 = int32(0)
	v2674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 353, 1))))
	if v2674&int32(128) == v2673 {
		v3371 = v2673
		goto L112
	} else {
		goto L608
	}
L131:
	;
	v489 = int32(0)
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	if v490 == v489 {
		v3371 = v489
		goto L112
	} else {
		goto L133
	}
L132:
	;
	switch base.I32_rotl(v483-int32(2145000874), int32(16)) {
	case 0:
		goto L126
	default:
		goto L125
	case 2:
		goto L129
	case 18:
		goto L128
	case 20:
		goto L131
	case 22:
		goto L127
	case 23:
		goto L130
	}
L133:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 354, 1))))
	if v493&int32(32) == int32(0) {
		v3371 = v489
		goto L112
	} else {
		goto L134
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 64, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 68, 4))) = int32(8953159)
	v508 = F_snprintf(m, v386+int32(336), int32(80), int32(8505395), v386-int32(-64))
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L4
	} else {
		goto L135
	}
L135:
	;
	if int32(79) < v508 {
		v3371 = v489
		goto L112
	} else {
		goto L136
	}
L136:
	;
	v513 = v386 + int32(336)
	v516 = F_strlen(m, v513)
	mBase = m.M
	v517 = F_wolfSSL_BIO_write(m, l0, v513, v516)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L4
	} else {
		goto L137
	}
L137:
	;
	if v517 <= int32(0) {
		v3371 = v489
		goto L112
	} else {
		goto L138
	}
L138:
	;
	v537 = v490
	v541 = int32(0)
	goto L139
L139:
	;
	if v541 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v2669 = F_wolfSSL_BIO_write(m, l0, int32(8953108), int32(1))
	mBase = m.M
	v2670 = m.ExcPending
	if v2670 != 0 {
		goto L4
	} else {
		goto L607
	}
L141:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 4, 4)))
	switch v551 {
	case 0:
		goto L146
	case 1:
		goto L151
	case 2:
		goto L148
	default:
		v3371 = v489
		goto L112
	case 4:
		goto L150
	case 6:
		goto L149
	}
L142:
	;
	v547 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L4
	} else {
		goto L143
	}
L143:
	;
	if int32(0) < v547 {
		goto L141
	} else {
		goto L144
	}
L144:
	;
	v3371 = v489
	goto L112
L145:
	;
	v2656 = v386 + int32(336)
	v2659 = F_strlen(m, v2656)
	mBase = m.M
	v2660 = F_wolfSSL_BIO_write(m, l0, v2656, v2659)
	mBase = m.M
	v2661 = m.ExcPending
	if v2661 != 0 {
		goto L4
	} else {
		goto L604
	}
L146:
	;
	v2627 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8801281, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 352, 8))) = v2627
	base.Simd_p_fx37(m, v386)
	goto L145
L147:
	;
	if v2612 <= int32(79) {
		goto L145
	} else {
		goto L603
	}
L148:
	;
	v2593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 16, 4))) = v2593
	v2601 = F_snprintf(m, v386+int32(336), int32(80), int32(8505983), v386+int32(16))
	mBase = m.M
	v2602 = m.ExcPending
	if v2602 != 0 {
		goto L4
	} else {
		goto L602
	}
L149:
	;
	v2583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 48, 4))) = v2583
	v2591 = F_snprintf(m, v386+int32(336), int32(80), int32(8505990), v386+int32(48))
	mBase = m.M
	v2592 = m.ExcPending
	if v2592 != 0 {
		goto L4
	} else {
		goto L601
	}
L150:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537+int32(12))), 0, 4)))
	v565 = F_strlen(m, v564)
	mBase = m.M
	v566 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 328, 4))) = v566
	base.MemoryFill(m, v386+int32(336), v566, int32(80))
	v575 = v565 - int32(5)
	if v575 == v566 {
		v2612 = v566
		goto L147
	} else {
		goto L153
	}
L151:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 32, 4))) = v552
	v560 = F_snprintf(m, v386+int32(336), int32(80), int32(8505905), v386+int32(32))
	mBase = m.M
	v561 = m.ExcPending
	if v561 != 0 {
		goto L4
	} else {
		goto L152
	}
L152:
	;
	v2612 = v560
	goto L147
L153:
	;
	v578 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v578
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534864, 0, 4)))
	v592 = int32(80)
	v593 = v386 + int32(336)
	v595 = v578
	v596 = v566
	v600 = v578
	goto L154
L154:
	;
	v608 = v595 + v564
	v609 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 2))))
	v611 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 18534868, 0, 2))))
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18534870, 0, 1))))
	v617 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608+int32(2))), 0, 1))))
	if v609^v611|(v614^v617) != 0 {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	v1084 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v1084
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534872, 0, 4)))
	v1094 = v1078
	v1095 = v1079
	v1097 = v1084
	v1098 = v1081
	v1102 = v1083
	goto L266
L156:
	;
	goto L155
L157:
	;
	v1067 = v592
	v1068 = v593
	v1070 = v596
	v1072 = v600
	v1073 = v595
	goto L159
L158:
	;
	if v592 < int32(5) {
		v1078 = v592
		v1079 = v593
		v1081 = v596
		v1083 = v600
		goto L156
	} else {
		goto L160
	}
L159:
	;
	v1075 = v1073 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v1075
	if base.Ui32(v1075) < base.Ui32(v575) {
		v592 = v1067
		v593 = v1068
		v595 = v1075
		v596 = v1070
		v600 = v1072
		goto L154
	} else {
		goto L265
	}
L160:
	;
	if v600 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v622 = int32(8236)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 2))) = uint16(v622)
	v624 = int32(2)
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	v631 = v592 - v624
	v632 = v593 + v624
	v633 = v628
	v634 = v596 + v624
	goto L163
L162:
	;
	v631 = v592
	v632 = v593
	v633 = v595
	v634 = v596
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v633 + int32(3)
	v639 = v386 + int32(332)
	v641 = v386 + int32(327)
	v644 = int32(-173)
	if v564 == int32(0) {
		v662 = v644
		goto L165
	} else {
		goto L166
	}
L164:
	;
	if v662 < int32(0) {
		v1078 = v631
		v1079 = v632
		v1081 = v634
		v1083 = v600
		goto L156
	} else {
		goto L170
	}
L165:
	;
	goto L164
L166:
	;
	if v639 == int32(0) {
		v662 = v644
		goto L165
	} else {
		goto L167
	}
L167:
	;
	if v641 == int32(0) {
		v662 = v644
		goto L165
	} else {
		goto L168
	}
L168:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	v654 = v652 + int32(1)
	if base.Ui32(v565) < base.Ui32(v654) {
		v662 = int32(-132)
		goto L165
	} else {
		goto L169
	}
L169:
	;
	v657 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v652)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 1))) = uint8(v657)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4))) = v654
	v662 = int32(0)
	goto L165
L170:
	;
	v666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 327, 1))))
	if base.Ui32(int32(22)) < base.Ui32(v666) {
		v1078 = v631
		v1079 = v632
		v1081 = v634
		v1083 = v600
		goto L156
	} else {
		goto L171
	}
L171:
	;
	if int32(1)<<(uint(v666)%32)&int32(4722688) == int32(0) {
		v1078 = v631
		v1079 = v632
		v1081 = v634
		v1083 = v600
		goto L156
	} else {
		goto L172
	}
L172:
	;
	v676 = v386 + int32(332)
	v678 = v386 + int32(328)
	v679 = int32(0)
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 4))) = v679
	v690 = int32(-132)
	v692 = v687 + int32(1)
	if base.Ui32(v565) < base.Ui32(v692) {
		v853 = v690
		goto L174
	} else {
		goto L175
	}
L173:
	;
	if v871 < int32(0) {
		v1078 = v631
		v1079 = v632
		v1081 = v634
		v1083 = v600
		goto L156
	} else {
		goto L210
	}
L174:
	;
	v871 = v853
	goto L173
L175:
	;
	v695 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v687)), 0, 1))))
	v696 = base.I32_extend8_s(v695)
	if int32(0) <= v696 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if base.Ui32(v565) < base.Ui32(v831+v834) {
		v853 = int32(-132)
		goto L174
	} else {
		goto L206
	}
L177:
	;
	v831 = v695
	v834 = v692
	goto L176
L178:
	;
	goto L179
L179:
	;
	v700 = v695 & int32(127)
	if v696 != int32(-128) {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	v823 = int32(-140)
	if v815 < int32(0) {
		v853 = v823
		goto L174
	} else {
		goto L204
	}
L181:
	;
	v724 = int32(3)
	v725 = v695 & v724
	if base.Ui32(v724) <= base.Ui32(v700-int32(1)) {
		goto L194
	} else {
		goto L195
	}
L182:
	;
	v720 = v687 + int32(2)
	if base.Ui32(v565) < base.Ui32(v720) {
		v853 = v690
		goto L174
	} else {
		goto L192
	}
L183:
	;
	if v700 == int32(1) {
		goto L182
	} else {
		goto L186
	}
L184:
	;
	v714 = v679
	goto L185
L185:
	;
	v715 = v692 + v700
	if base.Ui32(v565) < base.Ui32(v715) {
		v853 = v690
		goto L174
	} else {
		goto L190
	}
L186:
	;
	if base.Ui32(int32(4)) < base.Ui32(v700) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v871 = int32(-140)
	goto L173
L188:
	;
	goto L189
L189:
	;
	v714 = int32(1) << (uint(v700<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L185
L190:
	;
	if v700 != 0 {
		v722 = v714
		v723 = v715
		goto L181
	} else {
		goto L191
	}
L191:
	;
	v815 = int32(0)
	v818 = v692
	v821 = v714
	goto L180
L192:
	;
	v722 = int32(128)
	v723 = v720
	goto L181
L193:
	;
	v815 = v803
	v818 = v723
	v821 = v722
	goto L180
L194:
	;
	v732 = v695 & int32(124)
	v735 = v687 + v732 + int32(1)
	v740 = v732
	goto L197
L195:
	;
	v770 = int32(0)
	v773 = v692
	goto L196
L196:
	;
	v783 = v770
	v784 = v564 + v773
	v785 = v725
	goto L201
L197:
	;
	v749 = v740 - int32(4)
	if v749 != 0 {
		v740 = v749
		goto L197
	} else {
		goto L199
	}
L198:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v735-int32(4))), 0, 4)))
	v759 = int32(8)
	v763 = int32(base.Ui32((v753^base.I32_rotr(v753, int32(16)))&int32(-16711936))>>(uint(v759)%32)) ^ base.I32_rotr(v753, v759)
	if v725 == int32(0) {
		v803 = v763
		goto L193
	} else {
		goto L200
	}
L199:
	;
	goto L198
L200:
	;
	v770 = v763
	v773 = v735
	goto L196
L201:
	;
	v791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 1))))
	v794 = v791 | v783<<(uint(int32(8))%32)
	v795 = int32(1)
	v798 = v785 - v795
	if v798 != 0 {
		v783 = v794
		v784 = v784 + v795
		v785 = v798
		goto L201
	} else {
		goto L203
	}
L202:
	;
	v803 = v794
	goto L193
L203:
	;
	goto L202
L204:
	;
	if base.Ui32(v815) < base.Ui32(v821) {
		v853 = v823
		goto L174
	} else {
		goto L205
	}
L205:
	;
	v831 = v815
	v834 = v818
	goto L176
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4))) = v834
	if v831 == int32(0) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v871 = int32(0)
	goto L173
L208:
	;
	goto L209
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 4))) = v831
	v853 = v831
	goto L174
L210:
	;
	v874 = F_strlen(m, v581)
	mBase = m.M
	if v631 < v874 {
		v1078 = v631
		v1079 = v632
		v1081 = v634
		v1083 = v600
		goto L156
	} else {
		goto L211
	}
L211:
	;
	if (v632^v581)&int32(3) != 0 {
		goto L217
	} else {
		goto L218
	}
L212:
	;
	v1051 = F_strlen(m, v581)
	mBase = m.M
	v1052 = v632 + v1051
	v1053 = v1051 + v634
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 328, 4)))
	v1055 = v631 - v1051
	if v1055 < v1054 {
		v1078 = v1055
		v1079 = v1052
		v1081 = v1053
		v1083 = v600
		goto L156
	} else {
		goto L261
	}
L213:
	;
	if v1042 != 0 {
		goto L258
	} else {
		goto L259
	}
L214:
	;
	v1042 = int32(0)
	v1044 = v1035
	goto L213
L215:
	;
	v1016 = v1008
	v1017 = v1009
	v1018 = v1010
	goto L252
L216:
	;
	if v998 == int32(0) {
		v1035 = v999
		goto L214
	} else {
		goto L251
	}
L217:
	;
	v998 = v631
	v999 = v632
	v1000 = v581
	goto L216
L218:
	;
	goto L219
L219:
	;
	v884 = int32(0)
	v885 = base.B2i32(v631 != v884)
	if v581&int32(3) == v884 {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	if v962 == int32(0) {
		v1035 = v960
		goto L214
	} else {
		goto L242
	}
L221:
	;
	v959 = v631
	v960 = v632
	v961 = v581
	v962 = v885
	goto L220
L222:
	;
	goto L223
L223:
	;
	if v631 == int32(0) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v959 = v631
	v960 = v632
	v961 = v581
	v962 = v885
	goto L220
L225:
	;
	goto L226
L226:
	;
	v892 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 1))) = uint8(v892)
	if v892 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v1042 = v631
	v1044 = v632
	goto L213
L228:
	;
	goto L229
L229:
	;
	v896 = int32(1)
	v897 = v632 + v896
	v899 = v631 - v896
	v900 = int32(0)
	v903 = v581 + v896
	if v903&int32(3) == v900 {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v959 = v899
	v960 = v897
	v961 = v903
	v962 = base.B2i32(v899 != v900)
	goto L220
L231:
	;
	if v899 == int32(0) {
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v910 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 1))) = uint8(v910)
	if v910 == int32(0) {
		v1042 = v899
		v1044 = v897
		goto L213
	} else {
		goto L233
	}
L233:
	;
	v914 = int32(2)
	v915 = v632 + v914
	v917 = v631 - v914
	v918 = int32(0)
	v921 = v581 + v914
	if v921&int32(3) == v918 {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v959 = v917
	v960 = v915
	v961 = v921
	v962 = base.B2i32(v917 != v918)
	goto L220
L235:
	;
	if v917 == int32(0) {
		goto L234
	} else {
		goto L236
	}
L236:
	;
	v928 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 1))) = uint8(v928)
	if v928 == int32(0) {
		v1042 = v917
		v1044 = v915
		goto L213
	} else {
		goto L237
	}
L237:
	;
	v932 = int32(3)
	v933 = v632 + v932
	v935 = v631 - v932
	v936 = int32(0)
	v939 = v581 + v932
	if v939&v932 == v936 {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v959 = v935
	v960 = v933
	v961 = v939
	v962 = base.B2i32(v935 != v936)
	goto L220
L239:
	;
	if v935 == int32(0) {
		goto L238
	} else {
		goto L240
	}
L240:
	;
	v946 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v933)), 0, 1))) = uint8(v946)
	if v946 == int32(0) {
		v1042 = v935
		v1044 = v933
		goto L213
	} else {
		goto L241
	}
L241:
	;
	v950 = int32(4)
	v955 = v631 - v950
	v959 = v955
	v960 = v632 + v950
	v961 = v581 + v950
	v962 = base.B2i32(v955 != int32(0))
	goto L220
L242:
	;
	v966 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 0, 1))))
	if v966 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	v1042 = v959
	v1044 = v960
	goto L213
L244:
	;
	goto L245
L245:
	;
	if base.Ui32(v959) < base.Ui32(int32(4)) {
		v998 = v959
		v999 = v960
		v1000 = v961
		goto L216
	} else {
		goto L246
	}
L246:
	;
	v973 = v959
	v974 = v960
	v975 = v961
	goto L247
L247:
	;
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 0, 4)))
	v983 = int32(-2139062144)
	if (int32(16843008)-v980|v980)&v983 != v983 {
		v1008 = v973
		v1009 = v974
		v1010 = v975
		goto L215
	} else {
		goto L249
	}
L248:
	;
	v998 = v993
	v999 = v989
	v1000 = v991
	goto L216
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 0, 4))) = v980
	v988 = int32(4)
	v989 = v974 + v988
	v991 = v975 + v988
	v993 = v973 - v988
	if base.Ui32(int32(3)) < base.Ui32(v993) {
		v973 = v993
		v974 = v989
		v975 = v991
		goto L247
	} else {
		goto L250
	}
L250:
	;
	goto L248
L251:
	;
	v1008 = v998
	v1009 = v999
	v1010 = v1000
	goto L215
L252:
	;
	v1022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1018)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 1))) = uint8(v1022)
	if v1022 == int32(0) {
		goto L254
	} else {
		goto L255
	}
L253:
	;
	v1035 = v1027
	goto L214
L254:
	;
	v1042 = v1016
	v1044 = v1017
	goto L213
L255:
	;
	goto L256
L256:
	;
	v1026 = int32(1)
	v1027 = v1017 + v1026
	v1031 = v1016 - v1026
	if v1031 != 0 {
		v1016 = v1031
		v1017 = v1027
		v1018 = v1018 + v1026
		goto L252
	} else {
		goto L257
	}
L257:
	;
	goto L253
L258:
	;
	base.MemoryFill(m, v1044, int32(0), v1042)
	goto L260
L259:
	;
	goto L260
L260:
	;
	goto L212
L261:
	;
	if v1054 != 0 {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	base.MemoryCopy(m, v1052, v564+v1057, v1054)
	goto L264
L263:
	;
	goto L264
L264:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 328, 4)))
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	v1067 = v1055 - v1060
	v1068 = v1052 + v1060
	v1070 = v1060 + v1053
	v1072 = int32(1)
	v1073 = v1065 + v1060
	goto L159
L265:
	;
	v1078 = v1067
	v1079 = v1068
	v1081 = v1070
	v1083 = v1072
	goto L156
L266:
	;
	v1110 = v1097 + v564
	v1111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 2))))
	v1113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 18534876, 0, 2))))
	v1116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18534878, 0, 1))))
	v1119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110+int32(2))), 0, 1))))
	if v1111^v1113|(v1116^v1119) != 0 {
		goto L269
	} else {
		goto L270
	}
L267:
	;
	v1586 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v1586
	v1590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534880, 0, 4)))
	v1596 = v1580
	v1597 = v1581
	v1599 = v1586
	v1600 = v1583
	v1604 = v1585
	goto L378
L268:
	;
	goto L267
L269:
	;
	v1569 = v1094
	v1570 = v1095
	v1572 = v1098
	v1574 = v1102
	v1575 = v1097
	goto L271
L270:
	;
	if v1094 < int32(5) {
		v1580 = v1094
		v1581 = v1095
		v1583 = v1098
		v1585 = v1102
		goto L268
	} else {
		goto L272
	}
L271:
	;
	v1577 = v1575 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v1577
	if base.Ui32(v1577) < base.Ui32(v575) {
		v1094 = v1569
		v1095 = v1570
		v1097 = v1577
		v1098 = v1572
		v1102 = v1574
		goto L266
	} else {
		goto L377
	}
L272:
	;
	if v1102 != 0 {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v1124 = int32(8236)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095)), 0, 2))) = uint16(v1124)
	v1126 = int32(2)
	v1130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	v1133 = v1094 - v1126
	v1134 = v1095 + v1126
	v1135 = v1130
	v1136 = v1098 + v1126
	goto L275
L274:
	;
	v1133 = v1094
	v1134 = v1095
	v1135 = v1097
	v1136 = v1098
	goto L275
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v1135 + int32(3)
	v1141 = v386 + int32(332)
	v1143 = v386 + int32(327)
	v1146 = int32(-173)
	if v564 == int32(0) {
		v1164 = v1146
		goto L277
	} else {
		goto L278
	}
L276:
	;
	if v1164 < int32(0) {
		v1580 = v1133
		v1581 = v1134
		v1583 = v1136
		v1585 = v1102
		goto L268
	} else {
		goto L282
	}
L277:
	;
	goto L276
L278:
	;
	if v1141 == int32(0) {
		v1164 = v1146
		goto L277
	} else {
		goto L279
	}
L279:
	;
	if v1143 == int32(0) {
		v1164 = v1146
		goto L277
	} else {
		goto L280
	}
L280:
	;
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1141)), 0, 4)))
	v1156 = v1154 + int32(1)
	if base.Ui32(v565) < base.Ui32(v1156) {
		v1164 = int32(-132)
		goto L277
	} else {
		goto L281
	}
L281:
	;
	v1159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v1154)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 0, 1))) = uint8(v1159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1141)), 0, 4))) = v1156
	v1164 = int32(0)
	goto L277
L282:
	;
	v1168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 327, 1))))
	if base.Ui32(int32(22)) < base.Ui32(v1168) {
		v1580 = v1133
		v1581 = v1134
		v1583 = v1136
		v1585 = v1102
		goto L268
	} else {
		goto L283
	}
L283:
	;
	if int32(1)<<(uint(v1168)%32)&int32(4722688) == int32(0) {
		v1580 = v1133
		v1581 = v1134
		v1583 = v1136
		v1585 = v1102
		goto L268
	} else {
		goto L284
	}
L284:
	;
	v1178 = v386 + int32(332)
	v1180 = v386 + int32(328)
	v1181 = int32(0)
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 0, 4))) = v1181
	v1192 = int32(-132)
	v1194 = v1189 + int32(1)
	if base.Ui32(v565) < base.Ui32(v1194) {
		v1355 = v1192
		goto L286
	} else {
		goto L287
	}
L285:
	;
	if v1373 < int32(0) {
		v1580 = v1133
		v1581 = v1134
		v1583 = v1136
		v1585 = v1102
		goto L268
	} else {
		goto L322
	}
L286:
	;
	v1373 = v1355
	goto L285
L287:
	;
	v1197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v1189)), 0, 1))))
	v1198 = base.I32_extend8_s(v1197)
	if int32(0) <= v1198 {
		goto L289
	} else {
		goto L290
	}
L288:
	;
	if base.Ui32(v565) < base.Ui32(v1333+v1336) {
		v1355 = int32(-132)
		goto L286
	} else {
		goto L318
	}
L289:
	;
	v1333 = v1197
	v1336 = v1194
	goto L288
L290:
	;
	goto L291
L291:
	;
	v1202 = v1197 & int32(127)
	if v1198 != int32(-128) {
		goto L295
	} else {
		goto L296
	}
L292:
	;
	v1325 = int32(-140)
	if v1317 < int32(0) {
		v1355 = v1325
		goto L286
	} else {
		goto L316
	}
L293:
	;
	v1226 = int32(3)
	v1227 = v1197 & v1226
	if base.Ui32(v1226) <= base.Ui32(v1202-int32(1)) {
		goto L306
	} else {
		goto L307
	}
L294:
	;
	v1222 = v1189 + int32(2)
	if base.Ui32(v565) < base.Ui32(v1222) {
		v1355 = v1192
		goto L286
	} else {
		goto L304
	}
L295:
	;
	if v1202 == int32(1) {
		goto L294
	} else {
		goto L298
	}
L296:
	;
	v1216 = v1181
	goto L297
L297:
	;
	v1217 = v1194 + v1202
	if base.Ui32(v565) < base.Ui32(v1217) {
		v1355 = v1192
		goto L286
	} else {
		goto L302
	}
L298:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1202) {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	v1373 = int32(-140)
	goto L285
L300:
	;
	goto L301
L301:
	;
	v1216 = int32(1) << (uint(v1202<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L297
L302:
	;
	if v1202 != 0 {
		v1224 = v1216
		v1225 = v1217
		goto L293
	} else {
		goto L303
	}
L303:
	;
	v1317 = int32(0)
	v1320 = v1194
	v1323 = v1216
	goto L292
L304:
	;
	v1224 = int32(128)
	v1225 = v1222
	goto L293
L305:
	;
	v1317 = v1305
	v1320 = v1225
	v1323 = v1224
	goto L292
L306:
	;
	v1234 = v1197 & int32(124)
	v1237 = v1189 + v1234 + int32(1)
	v1242 = v1234
	goto L309
L307:
	;
	v1272 = int32(0)
	v1275 = v1194
	goto L308
L308:
	;
	v1285 = v1272
	v1286 = v564 + v1275
	v1287 = v1227
	goto L313
L309:
	;
	v1251 = v1242 - int32(4)
	if v1251 != 0 {
		v1242 = v1251
		goto L309
	} else {
		goto L311
	}
L310:
	;
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v1237-int32(4))), 0, 4)))
	v1261 = int32(8)
	v1265 = int32(base.Ui32((v1255^base.I32_rotr(v1255, int32(16)))&int32(-16711936))>>(uint(v1261)%32)) ^ base.I32_rotr(v1255, v1261)
	if v1227 == int32(0) {
		v1305 = v1265
		goto L305
	} else {
		goto L312
	}
L311:
	;
	goto L310
L312:
	;
	v1272 = v1265
	v1275 = v1237
	goto L308
L313:
	;
	v1293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 0, 1))))
	v1296 = v1293 | v1285<<(uint(int32(8))%32)
	v1297 = int32(1)
	v1300 = v1287 - v1297
	if v1300 != 0 {
		v1285 = v1296
		v1286 = v1286 + v1297
		v1287 = v1300
		goto L313
	} else {
		goto L315
	}
L314:
	;
	v1305 = v1296
	goto L305
L315:
	;
	goto L314
L316:
	;
	if base.Ui32(v1317) < base.Ui32(v1323) {
		v1355 = v1325
		goto L286
	} else {
		goto L317
	}
L317:
	;
	v1333 = v1317
	v1336 = v1320
	goto L288
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178)), 0, 4))) = v1336
	if v1333 == int32(0) {
		goto L319
	} else {
		goto L320
	}
L319:
	;
	v1373 = int32(0)
	goto L285
L320:
	;
	goto L321
L321:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 0, 4))) = v1333
	v1355 = v1333
	goto L286
L322:
	;
	v1376 = F_strlen(m, v1088)
	mBase = m.M
	if v1133 < v1376 {
		v1580 = v1133
		v1581 = v1134
		v1583 = v1136
		v1585 = v1102
		goto L268
	} else {
		goto L323
	}
L323:
	;
	if (v1134^v1088)&int32(3) != 0 {
		goto L329
	} else {
		goto L330
	}
L324:
	;
	v1553 = F_strlen(m, v1088)
	mBase = m.M
	v1554 = v1134 + v1553
	v1555 = v1553 + v1136
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 328, 4)))
	v1557 = v1133 - v1553
	if v1557 < v1556 {
		v1580 = v1557
		v1581 = v1554
		v1583 = v1555
		v1585 = v1102
		goto L268
	} else {
		goto L373
	}
L325:
	;
	if v1544 != 0 {
		goto L370
	} else {
		goto L371
	}
L326:
	;
	v1544 = int32(0)
	v1546 = v1537
	goto L325
L327:
	;
	v1518 = v1510
	v1519 = v1511
	v1520 = v1512
	goto L364
L328:
	;
	if v1500 == int32(0) {
		v1537 = v1501
		goto L326
	} else {
		goto L363
	}
L329:
	;
	v1500 = v1133
	v1501 = v1134
	v1502 = v1088
	goto L328
L330:
	;
	goto L331
L331:
	;
	v1386 = int32(0)
	v1387 = base.B2i32(v1133 != v1386)
	if v1088&int32(3) == v1386 {
		goto L333
	} else {
		goto L334
	}
L332:
	;
	if v1464 == int32(0) {
		v1537 = v1462
		goto L326
	} else {
		goto L354
	}
L333:
	;
	v1461 = v1133
	v1462 = v1134
	v1463 = v1088
	v1464 = v1387
	goto L332
L334:
	;
	goto L335
L335:
	;
	if v1133 == int32(0) {
		goto L336
	} else {
		goto L337
	}
L336:
	;
	v1461 = v1133
	v1462 = v1134
	v1463 = v1088
	v1464 = v1387
	goto L332
L337:
	;
	goto L338
L338:
	;
	v1394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 0, 1))) = uint8(v1394)
	if v1394 == int32(0) {
		goto L339
	} else {
		goto L340
	}
L339:
	;
	v1544 = v1133
	v1546 = v1134
	goto L325
L340:
	;
	goto L341
L341:
	;
	v1398 = int32(1)
	v1399 = v1134 + v1398
	v1401 = v1133 - v1398
	v1402 = int32(0)
	v1405 = v1088 + v1398
	if v1405&int32(3) == v1402 {
		goto L342
	} else {
		goto L343
	}
L342:
	;
	v1461 = v1401
	v1462 = v1399
	v1463 = v1405
	v1464 = base.B2i32(v1401 != v1402)
	goto L332
L343:
	;
	if v1401 == int32(0) {
		goto L342
	} else {
		goto L344
	}
L344:
	;
	v1412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1405)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1399)), 0, 1))) = uint8(v1412)
	if v1412 == int32(0) {
		v1544 = v1401
		v1546 = v1399
		goto L325
	} else {
		goto L345
	}
L345:
	;
	v1416 = int32(2)
	v1417 = v1134 + v1416
	v1419 = v1133 - v1416
	v1420 = int32(0)
	v1423 = v1088 + v1416
	if v1423&int32(3) == v1420 {
		goto L346
	} else {
		goto L347
	}
L346:
	;
	v1461 = v1419
	v1462 = v1417
	v1463 = v1423
	v1464 = base.B2i32(v1419 != v1420)
	goto L332
L347:
	;
	if v1419 == int32(0) {
		goto L346
	} else {
		goto L348
	}
L348:
	;
	v1430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 0, 1))) = uint8(v1430)
	if v1430 == int32(0) {
		v1544 = v1419
		v1546 = v1417
		goto L325
	} else {
		goto L349
	}
L349:
	;
	v1434 = int32(3)
	v1435 = v1134 + v1434
	v1437 = v1133 - v1434
	v1438 = int32(0)
	v1441 = v1088 + v1434
	if v1441&v1434 == v1438 {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v1461 = v1437
	v1462 = v1435
	v1463 = v1441
	v1464 = base.B2i32(v1437 != v1438)
	goto L332
L351:
	;
	if v1437 == int32(0) {
		goto L350
	} else {
		goto L352
	}
L352:
	;
	v1448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1441)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1435)), 0, 1))) = uint8(v1448)
	if v1448 == int32(0) {
		v1544 = v1437
		v1546 = v1435
		goto L325
	} else {
		goto L353
	}
L353:
	;
	v1452 = int32(4)
	v1457 = v1133 - v1452
	v1461 = v1457
	v1462 = v1134 + v1452
	v1463 = v1088 + v1452
	v1464 = base.B2i32(v1457 != int32(0))
	goto L332
L354:
	;
	v1468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1463)), 0, 1))))
	if v1468 == int32(0) {
		goto L355
	} else {
		goto L356
	}
L355:
	;
	v1544 = v1461
	v1546 = v1462
	goto L325
L356:
	;
	goto L357
L357:
	;
	if base.Ui32(v1461) < base.Ui32(int32(4)) {
		v1500 = v1461
		v1501 = v1462
		v1502 = v1463
		goto L328
	} else {
		goto L358
	}
L358:
	;
	v1475 = v1461
	v1476 = v1462
	v1477 = v1463
	goto L359
L359:
	;
	v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1477)), 0, 4)))
	v1485 = int32(-2139062144)
	if (int32(16843008)-v1482|v1482)&v1485 != v1485 {
		v1510 = v1475
		v1511 = v1476
		v1512 = v1477
		goto L327
	} else {
		goto L361
	}
L360:
	;
	v1500 = v1495
	v1501 = v1491
	v1502 = v1493
	goto L328
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 4))) = v1482
	v1490 = int32(4)
	v1491 = v1476 + v1490
	v1493 = v1477 + v1490
	v1495 = v1475 - v1490
	if base.Ui32(int32(3)) < base.Ui32(v1495) {
		v1475 = v1495
		v1476 = v1491
		v1477 = v1493
		goto L359
	} else {
		goto L362
	}
L362:
	;
	goto L360
L363:
	;
	v1510 = v1500
	v1511 = v1501
	v1512 = v1502
	goto L327
L364:
	;
	v1524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1519)), 0, 1))) = uint8(v1524)
	if v1524 == int32(0) {
		goto L366
	} else {
		goto L367
	}
L365:
	;
	v1537 = v1529
	goto L326
L366:
	;
	v1544 = v1518
	v1546 = v1519
	goto L325
L367:
	;
	goto L368
L368:
	;
	v1528 = int32(1)
	v1529 = v1519 + v1528
	v1533 = v1518 - v1528
	if v1533 != 0 {
		v1518 = v1533
		v1519 = v1529
		v1520 = v1520 + v1528
		goto L364
	} else {
		goto L369
	}
L369:
	;
	goto L365
L370:
	;
	base.MemoryFill(m, v1546, int32(0), v1544)
	goto L372
L371:
	;
	goto L372
L372:
	;
	goto L324
L373:
	;
	if v1556 != 0 {
		goto L374
	} else {
		goto L375
	}
L374:
	;
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	base.MemoryCopy(m, v1554, v564+v1559, v1556)
	goto L376
L375:
	;
	goto L376
L376:
	;
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 328, 4)))
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	v1569 = v1557 - v1562
	v1570 = v1554 + v1562
	v1572 = v1562 + v1555
	v1574 = int32(1)
	v1575 = v1567 + v1562
	goto L271
L377:
	;
	v1580 = v1569
	v1581 = v1570
	v1583 = v1572
	v1585 = v1574
	goto L268
L378:
	;
	v1612 = v1599 + v564
	v1613 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1612)), 0, 2))))
	v1615 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 18534884, 0, 2))))
	v1618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18534886, 0, 1))))
	v1621 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1612+int32(2))), 0, 1))))
	if v1613^v1615|(v1618^v1621) != 0 {
		goto L381
	} else {
		goto L382
	}
L379:
	;
	v2088 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v2088
	v2092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534888, 0, 4)))
	v2098 = v2082
	v2099 = v2083
	v2101 = v2088
	v2102 = v2085
	v2106 = v2087
	goto L490
L380:
	;
	goto L379
L381:
	;
	v2071 = v1596
	v2072 = v1597
	v2074 = v1600
	v2076 = v1604
	v2077 = v1599
	goto L383
L382:
	;
	if v1596 < int32(5) {
		v2082 = v1596
		v2083 = v1597
		v2085 = v1600
		v2087 = v1604
		goto L380
	} else {
		goto L384
	}
L383:
	;
	v2079 = v2077 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v2079
	if base.Ui32(v2079) < base.Ui32(v575) {
		v1596 = v2071
		v1597 = v2072
		v1599 = v2079
		v1600 = v2074
		v1604 = v2076
		goto L378
	} else {
		goto L489
	}
L384:
	;
	if v1604 != 0 {
		goto L385
	} else {
		goto L386
	}
L385:
	;
	v1626 = int32(8236)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1597)), 0, 2))) = uint16(v1626)
	v1628 = int32(2)
	v1632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	v1635 = v1596 - v1628
	v1636 = v1597 + v1628
	v1637 = v1632
	v1638 = v1600 + v1628
	goto L387
L386:
	;
	v1635 = v1596
	v1636 = v1597
	v1637 = v1599
	v1638 = v1600
	goto L387
L387:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v1637 + int32(3)
	v1643 = v386 + int32(332)
	v1645 = v386 + int32(327)
	v1648 = int32(-173)
	if v564 == int32(0) {
		v1666 = v1648
		goto L389
	} else {
		goto L390
	}
L388:
	;
	if v1666 < int32(0) {
		v2082 = v1635
		v2083 = v1636
		v2085 = v1638
		v2087 = v1604
		goto L380
	} else {
		goto L394
	}
L389:
	;
	goto L388
L390:
	;
	if v1643 == int32(0) {
		v1666 = v1648
		goto L389
	} else {
		goto L391
	}
L391:
	;
	if v1645 == int32(0) {
		v1666 = v1648
		goto L389
	} else {
		goto L392
	}
L392:
	;
	v1656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1643)), 0, 4)))
	v1658 = v1656 + int32(1)
	if base.Ui32(v565) < base.Ui32(v1658) {
		v1666 = int32(-132)
		goto L389
	} else {
		goto L393
	}
L393:
	;
	v1661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v1656)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 0, 1))) = uint8(v1661)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1643)), 0, 4))) = v1658
	v1666 = int32(0)
	goto L389
L394:
	;
	v1670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 327, 1))))
	if base.Ui32(int32(22)) < base.Ui32(v1670) {
		v2082 = v1635
		v2083 = v1636
		v2085 = v1638
		v2087 = v1604
		goto L380
	} else {
		goto L395
	}
L395:
	;
	if int32(1)<<(uint(v1670)%32)&int32(4722688) == int32(0) {
		v2082 = v1635
		v2083 = v1636
		v2085 = v1638
		v2087 = v1604
		goto L380
	} else {
		goto L396
	}
L396:
	;
	v1680 = v386 + int32(332)
	v1682 = v386 + int32(328)
	v1683 = int32(0)
	v1691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1680)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1682)), 0, 4))) = v1683
	v1694 = int32(-132)
	v1696 = v1691 + int32(1)
	if base.Ui32(v565) < base.Ui32(v1696) {
		v1857 = v1694
		goto L398
	} else {
		goto L399
	}
L397:
	;
	if v1875 < int32(0) {
		v2082 = v1635
		v2083 = v1636
		v2085 = v1638
		v2087 = v1604
		goto L380
	} else {
		goto L434
	}
L398:
	;
	v1875 = v1857
	goto L397
L399:
	;
	v1699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v1691)), 0, 1))))
	v1700 = base.I32_extend8_s(v1699)
	if int32(0) <= v1700 {
		goto L401
	} else {
		goto L402
	}
L400:
	;
	if base.Ui32(v565) < base.Ui32(v1835+v1838) {
		v1857 = int32(-132)
		goto L398
	} else {
		goto L430
	}
L401:
	;
	v1835 = v1699
	v1838 = v1696
	goto L400
L402:
	;
	goto L403
L403:
	;
	v1704 = v1699 & int32(127)
	if v1700 != int32(-128) {
		goto L407
	} else {
		goto L408
	}
L404:
	;
	v1827 = int32(-140)
	if v1819 < int32(0) {
		v1857 = v1827
		goto L398
	} else {
		goto L428
	}
L405:
	;
	v1728 = int32(3)
	v1729 = v1699 & v1728
	if base.Ui32(v1728) <= base.Ui32(v1704-int32(1)) {
		goto L418
	} else {
		goto L419
	}
L406:
	;
	v1724 = v1691 + int32(2)
	if base.Ui32(v565) < base.Ui32(v1724) {
		v1857 = v1694
		goto L398
	} else {
		goto L416
	}
L407:
	;
	if v1704 == int32(1) {
		goto L406
	} else {
		goto L410
	}
L408:
	;
	v1718 = v1683
	goto L409
L409:
	;
	v1719 = v1696 + v1704
	if base.Ui32(v565) < base.Ui32(v1719) {
		v1857 = v1694
		goto L398
	} else {
		goto L414
	}
L410:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1704) {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v1875 = int32(-140)
	goto L397
L412:
	;
	goto L413
L413:
	;
	v1718 = int32(1) << (uint(v1704<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L409
L414:
	;
	if v1704 != 0 {
		v1726 = v1718
		v1727 = v1719
		goto L405
	} else {
		goto L415
	}
L415:
	;
	v1819 = int32(0)
	v1822 = v1696
	v1825 = v1718
	goto L404
L416:
	;
	v1726 = int32(128)
	v1727 = v1724
	goto L405
L417:
	;
	v1819 = v1807
	v1822 = v1727
	v1825 = v1726
	goto L404
L418:
	;
	v1736 = v1699 & int32(124)
	v1739 = v1691 + v1736 + int32(1)
	v1744 = v1736
	goto L421
L419:
	;
	v1774 = int32(0)
	v1777 = v1696
	goto L420
L420:
	;
	v1787 = v1774
	v1788 = v564 + v1777
	v1789 = v1729
	goto L425
L421:
	;
	v1753 = v1744 - int32(4)
	if v1753 != 0 {
		v1744 = v1753
		goto L421
	} else {
		goto L423
	}
L422:
	;
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v1739-int32(4))), 0, 4)))
	v1763 = int32(8)
	v1767 = int32(base.Ui32((v1757^base.I32_rotr(v1757, int32(16)))&int32(-16711936))>>(uint(v1763)%32)) ^ base.I32_rotr(v1757, v1763)
	if v1729 == int32(0) {
		v1807 = v1767
		goto L417
	} else {
		goto L424
	}
L423:
	;
	goto L422
L424:
	;
	v1774 = v1767
	v1777 = v1739
	goto L420
L425:
	;
	v1795 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1788)), 0, 1))))
	v1798 = v1795 | v1787<<(uint(int32(8))%32)
	v1799 = int32(1)
	v1802 = v1789 - v1799
	if v1802 != 0 {
		v1787 = v1798
		v1788 = v1788 + v1799
		v1789 = v1802
		goto L425
	} else {
		goto L427
	}
L426:
	;
	v1807 = v1798
	goto L417
L427:
	;
	goto L426
L428:
	;
	if base.Ui32(v1819) < base.Ui32(v1825) {
		v1857 = v1827
		goto L398
	} else {
		goto L429
	}
L429:
	;
	v1835 = v1819
	v1838 = v1822
	goto L400
L430:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1680)), 0, 4))) = v1838
	if v1835 == int32(0) {
		goto L431
	} else {
		goto L432
	}
L431:
	;
	v1875 = int32(0)
	goto L397
L432:
	;
	goto L433
L433:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1682)), 0, 4))) = v1835
	v1857 = v1835
	goto L398
L434:
	;
	v1878 = F_strlen(m, v1590)
	mBase = m.M
	if v1635 < v1878 {
		v2082 = v1635
		v2083 = v1636
		v2085 = v1638
		v2087 = v1604
		goto L380
	} else {
		goto L435
	}
L435:
	;
	if (v1636^v1590)&int32(3) != 0 {
		goto L441
	} else {
		goto L442
	}
L436:
	;
	v2055 = F_strlen(m, v1590)
	mBase = m.M
	v2056 = v1636 + v2055
	v2057 = v2055 + v1638
	v2058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 328, 4)))
	v2059 = v1635 - v2055
	if v2059 < v2058 {
		v2082 = v2059
		v2083 = v2056
		v2085 = v2057
		v2087 = v1604
		goto L380
	} else {
		goto L485
	}
L437:
	;
	if v2046 != 0 {
		goto L482
	} else {
		goto L483
	}
L438:
	;
	v2046 = int32(0)
	v2048 = v2039
	goto L437
L439:
	;
	v2020 = v2012
	v2021 = v2013
	v2022 = v2014
	goto L476
L440:
	;
	if v2002 == int32(0) {
		v2039 = v2003
		goto L438
	} else {
		goto L475
	}
L441:
	;
	v2002 = v1635
	v2003 = v1636
	v2004 = v1590
	goto L440
L442:
	;
	goto L443
L443:
	;
	v1888 = int32(0)
	v1889 = base.B2i32(v1635 != v1888)
	if v1590&int32(3) == v1888 {
		goto L445
	} else {
		goto L446
	}
L444:
	;
	if v1966 == int32(0) {
		v2039 = v1964
		goto L438
	} else {
		goto L466
	}
L445:
	;
	v1963 = v1635
	v1964 = v1636
	v1965 = v1590
	v1966 = v1889
	goto L444
L446:
	;
	goto L447
L447:
	;
	if v1635 == int32(0) {
		goto L448
	} else {
		goto L449
	}
L448:
	;
	v1963 = v1635
	v1964 = v1636
	v1965 = v1590
	v1966 = v1889
	goto L444
L449:
	;
	goto L450
L450:
	;
	v1896 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1636)), 0, 1))) = uint8(v1896)
	if v1896 == int32(0) {
		goto L451
	} else {
		goto L452
	}
L451:
	;
	v2046 = v1635
	v2048 = v1636
	goto L437
L452:
	;
	goto L453
L453:
	;
	v1900 = int32(1)
	v1901 = v1636 + v1900
	v1903 = v1635 - v1900
	v1904 = int32(0)
	v1907 = v1590 + v1900
	if v1907&int32(3) == v1904 {
		goto L454
	} else {
		goto L455
	}
L454:
	;
	v1963 = v1903
	v1964 = v1901
	v1965 = v1907
	v1966 = base.B2i32(v1903 != v1904)
	goto L444
L455:
	;
	if v1903 == int32(0) {
		goto L454
	} else {
		goto L456
	}
L456:
	;
	v1914 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1907)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1901)), 0, 1))) = uint8(v1914)
	if v1914 == int32(0) {
		v2046 = v1903
		v2048 = v1901
		goto L437
	} else {
		goto L457
	}
L457:
	;
	v1918 = int32(2)
	v1919 = v1636 + v1918
	v1921 = v1635 - v1918
	v1922 = int32(0)
	v1925 = v1590 + v1918
	if v1925&int32(3) == v1922 {
		goto L458
	} else {
		goto L459
	}
L458:
	;
	v1963 = v1921
	v1964 = v1919
	v1965 = v1925
	v1966 = base.B2i32(v1921 != v1922)
	goto L444
L459:
	;
	if v1921 == int32(0) {
		goto L458
	} else {
		goto L460
	}
L460:
	;
	v1932 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1919)), 0, 1))) = uint8(v1932)
	if v1932 == int32(0) {
		v2046 = v1921
		v2048 = v1919
		goto L437
	} else {
		goto L461
	}
L461:
	;
	v1936 = int32(3)
	v1937 = v1636 + v1936
	v1939 = v1635 - v1936
	v1940 = int32(0)
	v1943 = v1590 + v1936
	if v1943&v1936 == v1940 {
		goto L462
	} else {
		goto L463
	}
L462:
	;
	v1963 = v1939
	v1964 = v1937
	v1965 = v1943
	v1966 = base.B2i32(v1939 != v1940)
	goto L444
L463:
	;
	if v1939 == int32(0) {
		goto L462
	} else {
		goto L464
	}
L464:
	;
	v1950 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1943)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1937)), 0, 1))) = uint8(v1950)
	if v1950 == int32(0) {
		v2046 = v1939
		v2048 = v1937
		goto L437
	} else {
		goto L465
	}
L465:
	;
	v1954 = int32(4)
	v1959 = v1635 - v1954
	v1963 = v1959
	v1964 = v1636 + v1954
	v1965 = v1590 + v1954
	v1966 = base.B2i32(v1959 != int32(0))
	goto L444
L466:
	;
	v1970 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1965)), 0, 1))))
	if v1970 == int32(0) {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	v2046 = v1963
	v2048 = v1964
	goto L437
L468:
	;
	goto L469
L469:
	;
	if base.Ui32(v1963) < base.Ui32(int32(4)) {
		v2002 = v1963
		v2003 = v1964
		v2004 = v1965
		goto L440
	} else {
		goto L470
	}
L470:
	;
	v1977 = v1963
	v1978 = v1964
	v1979 = v1965
	goto L471
L471:
	;
	v1984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1979)), 0, 4)))
	v1987 = int32(-2139062144)
	if (int32(16843008)-v1984|v1984)&v1987 != v1987 {
		v2012 = v1977
		v2013 = v1978
		v2014 = v1979
		goto L439
	} else {
		goto L473
	}
L472:
	;
	v2002 = v1997
	v2003 = v1993
	v2004 = v1995
	goto L440
L473:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1978)), 0, 4))) = v1984
	v1992 = int32(4)
	v1993 = v1978 + v1992
	v1995 = v1979 + v1992
	v1997 = v1977 - v1992
	if base.Ui32(int32(3)) < base.Ui32(v1997) {
		v1977 = v1997
		v1978 = v1993
		v1979 = v1995
		goto L471
	} else {
		goto L474
	}
L474:
	;
	goto L472
L475:
	;
	v2012 = v2002
	v2013 = v2003
	v2014 = v2004
	goto L439
L476:
	;
	v2026 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2022)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2021)), 0, 1))) = uint8(v2026)
	if v2026 == int32(0) {
		goto L478
	} else {
		goto L479
	}
L477:
	;
	v2039 = v2031
	goto L438
L478:
	;
	v2046 = v2020
	v2048 = v2021
	goto L437
L479:
	;
	goto L480
L480:
	;
	v2030 = int32(1)
	v2031 = v2021 + v2030
	v2035 = v2020 - v2030
	if v2035 != 0 {
		v2020 = v2035
		v2021 = v2031
		v2022 = v2022 + v2030
		goto L476
	} else {
		goto L481
	}
L481:
	;
	goto L477
L482:
	;
	base.MemoryFill(m, v2048, int32(0), v2046)
	goto L484
L483:
	;
	goto L484
L484:
	;
	goto L436
L485:
	;
	if v2058 != 0 {
		goto L486
	} else {
		goto L487
	}
L486:
	;
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	base.MemoryCopy(m, v2056, v564+v2061, v2058)
	goto L488
L487:
	;
	goto L488
L488:
	;
	v2064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 328, 4)))
	v2069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	v2071 = v2059 - v2064
	v2072 = v2056 + v2064
	v2074 = v2064 + v2057
	v2076 = int32(1)
	v2077 = v2069 + v2064
	goto L383
L489:
	;
	v2082 = v2071
	v2083 = v2072
	v2085 = v2074
	v2087 = v2076
	goto L380
L490:
	;
	v2114 = v2101 + v564
	v2115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 0, 2))))
	v2117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 18534892, 0, 2))))
	v2120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18534894, 0, 1))))
	v2123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114+int32(2))), 0, 1))))
	if v2115^v2117|(v2120^v2123) != 0 {
		goto L492
	} else {
		goto L493
	}
L491:
	;
	v2612 = v2576
	goto L147
L492:
	;
	v2573 = v2098
	v2574 = v2099
	v2576 = v2102
	v2577 = v2106
	v2578 = v2101
	goto L494
L493:
	;
	if v2098 < int32(5) {
		v2612 = v2102
		goto L147
	} else {
		goto L495
	}
L494:
	;
	v2580 = v2578 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v2580
	if base.Ui32(v2580) < base.Ui32(v575) {
		v2098 = v2573
		v2099 = v2574
		v2101 = v2580
		v2102 = v2576
		v2106 = v2577
		goto L490
	} else {
		goto L600
	}
L495:
	;
	if v2106 != 0 {
		goto L496
	} else {
		goto L497
	}
L496:
	;
	v2128 = int32(8236)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2099)), 0, 2))) = uint16(v2128)
	v2130 = int32(2)
	v2134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	v2137 = v2098 - v2130
	v2138 = v2099 + v2130
	v2139 = v2134
	v2140 = v2102 + v2130
	goto L498
L497:
	;
	v2137 = v2098
	v2138 = v2099
	v2139 = v2101
	v2140 = v2102
	goto L498
L498:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4))) = v2139 + int32(3)
	v2145 = v386 + int32(332)
	v2147 = v386 + int32(327)
	v2150 = int32(-173)
	if v564 == int32(0) {
		v2168 = v2150
		goto L500
	} else {
		goto L501
	}
L499:
	;
	if v2168 < int32(0) {
		v2612 = v2140
		goto L147
	} else {
		goto L505
	}
L500:
	;
	goto L499
L501:
	;
	if v2145 == int32(0) {
		v2168 = v2150
		goto L500
	} else {
		goto L502
	}
L502:
	;
	if v2147 == int32(0) {
		v2168 = v2150
		goto L500
	} else {
		goto L503
	}
L503:
	;
	v2158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2145)), 0, 4)))
	v2160 = v2158 + int32(1)
	if base.Ui32(v565) < base.Ui32(v2160) {
		v2168 = int32(-132)
		goto L500
	} else {
		goto L504
	}
L504:
	;
	v2163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v2158)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2147)), 0, 1))) = uint8(v2163)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2145)), 0, 4))) = v2160
	v2168 = int32(0)
	goto L500
L505:
	;
	v2172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 327, 1))))
	if base.Ui32(int32(22)) < base.Ui32(v2172) {
		v2612 = v2140
		goto L147
	} else {
		goto L506
	}
L506:
	;
	if int32(1)<<(uint(v2172)%32)&int32(4722688) == int32(0) {
		v2612 = v2140
		goto L147
	} else {
		goto L507
	}
L507:
	;
	v2182 = v386 + int32(332)
	v2184 = v386 + int32(328)
	v2185 = int32(0)
	v2193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2182)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2184)), 0, 4))) = v2185
	v2196 = int32(-132)
	v2198 = v2193 + int32(1)
	if base.Ui32(v565) < base.Ui32(v2198) {
		v2359 = v2196
		goto L509
	} else {
		goto L510
	}
L508:
	;
	if v2377 < int32(0) {
		v2612 = v2140
		goto L147
	} else {
		goto L545
	}
L509:
	;
	v2377 = v2359
	goto L508
L510:
	;
	v2201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v2193)), 0, 1))))
	v2202 = base.I32_extend8_s(v2201)
	if int32(0) <= v2202 {
		goto L512
	} else {
		goto L513
	}
L511:
	;
	if base.Ui32(v565) < base.Ui32(v2337+v2340) {
		v2359 = int32(-132)
		goto L509
	} else {
		goto L541
	}
L512:
	;
	v2337 = v2201
	v2340 = v2198
	goto L511
L513:
	;
	goto L514
L514:
	;
	v2206 = v2201 & int32(127)
	if v2202 != int32(-128) {
		goto L518
	} else {
		goto L519
	}
L515:
	;
	v2329 = int32(-140)
	if v2321 < int32(0) {
		v2359 = v2329
		goto L509
	} else {
		goto L539
	}
L516:
	;
	v2230 = int32(3)
	v2231 = v2201 & v2230
	if base.Ui32(v2230) <= base.Ui32(v2206-int32(1)) {
		goto L529
	} else {
		goto L530
	}
L517:
	;
	v2226 = v2193 + int32(2)
	if base.Ui32(v565) < base.Ui32(v2226) {
		v2359 = v2196
		goto L509
	} else {
		goto L527
	}
L518:
	;
	if v2206 == int32(1) {
		goto L517
	} else {
		goto L521
	}
L519:
	;
	v2220 = v2185
	goto L520
L520:
	;
	v2221 = v2198 + v2206
	if base.Ui32(v565) < base.Ui32(v2221) {
		v2359 = v2196
		goto L509
	} else {
		goto L525
	}
L521:
	;
	if base.Ui32(int32(4)) < base.Ui32(v2206) {
		goto L522
	} else {
		goto L523
	}
L522:
	;
	v2377 = int32(-140)
	goto L508
L523:
	;
	goto L524
L524:
	;
	v2220 = int32(1) << (uint(v2206<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L520
L525:
	;
	if v2206 != 0 {
		v2228 = v2220
		v2229 = v2221
		goto L516
	} else {
		goto L526
	}
L526:
	;
	v2321 = int32(0)
	v2324 = v2198
	v2327 = v2220
	goto L515
L527:
	;
	v2228 = int32(128)
	v2229 = v2226
	goto L516
L528:
	;
	v2321 = v2309
	v2324 = v2229
	v2327 = v2228
	goto L515
L529:
	;
	v2238 = v2201 & int32(124)
	v2241 = v2193 + v2238 + int32(1)
	v2246 = v2238
	goto L532
L530:
	;
	v2276 = int32(0)
	v2279 = v2198
	goto L531
L531:
	;
	v2289 = v2276
	v2290 = v564 + v2279
	v2291 = v2231
	goto L536
L532:
	;
	v2255 = v2246 - int32(4)
	if v2255 != 0 {
		v2246 = v2255
		goto L532
	} else {
		goto L534
	}
L533:
	;
	v2259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564+v2241-int32(4))), 0, 4)))
	v2265 = int32(8)
	v2269 = int32(base.Ui32((v2259^base.I32_rotr(v2259, int32(16)))&int32(-16711936))>>(uint(v2265)%32)) ^ base.I32_rotr(v2259, v2265)
	if v2231 == int32(0) {
		v2309 = v2269
		goto L528
	} else {
		goto L535
	}
L534:
	;
	goto L533
L535:
	;
	v2276 = v2269
	v2279 = v2241
	goto L531
L536:
	;
	v2297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290)), 0, 1))))
	v2300 = v2297 | v2289<<(uint(int32(8))%32)
	v2301 = int32(1)
	v2304 = v2291 - v2301
	if v2304 != 0 {
		v2289 = v2300
		v2290 = v2290 + v2301
		v2291 = v2304
		goto L536
	} else {
		goto L538
	}
L537:
	;
	v2309 = v2300
	goto L528
L538:
	;
	goto L537
L539:
	;
	if base.Ui32(v2321) < base.Ui32(v2327) {
		v2359 = v2329
		goto L509
	} else {
		goto L540
	}
L540:
	;
	v2337 = v2321
	v2340 = v2324
	goto L511
L541:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2182)), 0, 4))) = v2340
	if v2337 == int32(0) {
		goto L542
	} else {
		goto L543
	}
L542:
	;
	v2377 = int32(0)
	goto L508
L543:
	;
	goto L544
L544:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2184)), 0, 4))) = v2337
	v2359 = v2337
	goto L509
L545:
	;
	v2380 = F_strlen(m, v2092)
	mBase = m.M
	if v2137 < v2380 {
		v2612 = v2140
		goto L147
	} else {
		goto L546
	}
L546:
	;
	if (v2138^v2092)&int32(3) != 0 {
		goto L552
	} else {
		goto L553
	}
L547:
	;
	v2557 = F_strlen(m, v2092)
	mBase = m.M
	v2558 = v2557 + v2140
	v2559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 328, 4)))
	v2560 = v2137 - v2557
	if v2560 < v2559 {
		v2612 = v2558
		goto L147
	} else {
		goto L596
	}
L548:
	;
	if v2548 != 0 {
		goto L593
	} else {
		goto L594
	}
L549:
	;
	v2548 = int32(0)
	v2550 = v2541
	goto L548
L550:
	;
	v2522 = v2514
	v2523 = v2515
	v2524 = v2516
	goto L587
L551:
	;
	if v2504 == int32(0) {
		v2541 = v2505
		goto L549
	} else {
		goto L586
	}
L552:
	;
	v2504 = v2137
	v2505 = v2138
	v2506 = v2092
	goto L551
L553:
	;
	goto L554
L554:
	;
	v2390 = int32(0)
	v2391 = base.B2i32(v2137 != v2390)
	if v2092&int32(3) == v2390 {
		goto L556
	} else {
		goto L557
	}
L555:
	;
	if v2468 == int32(0) {
		v2541 = v2466
		goto L549
	} else {
		goto L577
	}
L556:
	;
	v2465 = v2137
	v2466 = v2138
	v2467 = v2092
	v2468 = v2391
	goto L555
L557:
	;
	goto L558
L558:
	;
	if v2137 == int32(0) {
		goto L559
	} else {
		goto L560
	}
L559:
	;
	v2465 = v2137
	v2466 = v2138
	v2467 = v2092
	v2468 = v2391
	goto L555
L560:
	;
	goto L561
L561:
	;
	v2398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2092)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2138)), 0, 1))) = uint8(v2398)
	if v2398 == int32(0) {
		goto L562
	} else {
		goto L563
	}
L562:
	;
	v2548 = v2137
	v2550 = v2138
	goto L548
L563:
	;
	goto L564
L564:
	;
	v2402 = int32(1)
	v2403 = v2138 + v2402
	v2405 = v2137 - v2402
	v2406 = int32(0)
	v2409 = v2092 + v2402
	if v2409&int32(3) == v2406 {
		goto L565
	} else {
		goto L566
	}
L565:
	;
	v2465 = v2405
	v2466 = v2403
	v2467 = v2409
	v2468 = base.B2i32(v2405 != v2406)
	goto L555
L566:
	;
	if v2405 == int32(0) {
		goto L565
	} else {
		goto L567
	}
L567:
	;
	v2416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2409)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2403)), 0, 1))) = uint8(v2416)
	if v2416 == int32(0) {
		v2548 = v2405
		v2550 = v2403
		goto L548
	} else {
		goto L568
	}
L568:
	;
	v2420 = int32(2)
	v2421 = v2138 + v2420
	v2423 = v2137 - v2420
	v2424 = int32(0)
	v2427 = v2092 + v2420
	if v2427&int32(3) == v2424 {
		goto L569
	} else {
		goto L570
	}
L569:
	;
	v2465 = v2423
	v2466 = v2421
	v2467 = v2427
	v2468 = base.B2i32(v2423 != v2424)
	goto L555
L570:
	;
	if v2423 == int32(0) {
		goto L569
	} else {
		goto L571
	}
L571:
	;
	v2434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2427)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2421)), 0, 1))) = uint8(v2434)
	if v2434 == int32(0) {
		v2548 = v2423
		v2550 = v2421
		goto L548
	} else {
		goto L572
	}
L572:
	;
	v2438 = int32(3)
	v2439 = v2138 + v2438
	v2441 = v2137 - v2438
	v2442 = int32(0)
	v2445 = v2092 + v2438
	if v2445&v2438 == v2442 {
		goto L573
	} else {
		goto L574
	}
L573:
	;
	v2465 = v2441
	v2466 = v2439
	v2467 = v2445
	v2468 = base.B2i32(v2441 != v2442)
	goto L555
L574:
	;
	if v2441 == int32(0) {
		goto L573
	} else {
		goto L575
	}
L575:
	;
	v2452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2445)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2439)), 0, 1))) = uint8(v2452)
	if v2452 == int32(0) {
		v2548 = v2441
		v2550 = v2439
		goto L548
	} else {
		goto L576
	}
L576:
	;
	v2456 = int32(4)
	v2461 = v2137 - v2456
	v2465 = v2461
	v2466 = v2138 + v2456
	v2467 = v2092 + v2456
	v2468 = base.B2i32(v2461 != int32(0))
	goto L555
L577:
	;
	v2472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2467)), 0, 1))))
	if v2472 == int32(0) {
		goto L578
	} else {
		goto L579
	}
L578:
	;
	v2548 = v2465
	v2550 = v2466
	goto L548
L579:
	;
	goto L580
L580:
	;
	if base.Ui32(v2465) < base.Ui32(int32(4)) {
		v2504 = v2465
		v2505 = v2466
		v2506 = v2467
		goto L551
	} else {
		goto L581
	}
L581:
	;
	v2479 = v2465
	v2480 = v2466
	v2481 = v2467
	goto L582
L582:
	;
	v2486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2481)), 0, 4)))
	v2489 = int32(-2139062144)
	if (int32(16843008)-v2486|v2486)&v2489 != v2489 {
		v2514 = v2479
		v2515 = v2480
		v2516 = v2481
		goto L550
	} else {
		goto L584
	}
L583:
	;
	v2504 = v2499
	v2505 = v2495
	v2506 = v2497
	goto L551
L584:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2480)), 0, 4))) = v2486
	v2494 = int32(4)
	v2495 = v2480 + v2494
	v2497 = v2481 + v2494
	v2499 = v2479 - v2494
	if base.Ui32(int32(3)) < base.Ui32(v2499) {
		v2479 = v2499
		v2480 = v2495
		v2481 = v2497
		goto L582
	} else {
		goto L585
	}
L585:
	;
	goto L583
L586:
	;
	v2514 = v2504
	v2515 = v2505
	v2516 = v2506
	goto L550
L587:
	;
	v2528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2524)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2523)), 0, 1))) = uint8(v2528)
	if v2528 == int32(0) {
		goto L589
	} else {
		goto L590
	}
L588:
	;
	v2541 = v2533
	goto L549
L589:
	;
	v2548 = v2522
	v2550 = v2523
	goto L548
L590:
	;
	goto L591
L591:
	;
	v2532 = int32(1)
	v2533 = v2523 + v2532
	v2537 = v2522 - v2532
	if v2537 != 0 {
		v2522 = v2537
		v2523 = v2533
		v2524 = v2524 + v2532
		goto L587
	} else {
		goto L592
	}
L592:
	;
	goto L588
L593:
	;
	base.MemoryFill(m, v2550, int32(0), v2548)
	goto L595
L594:
	;
	goto L595
L595:
	;
	goto L547
L596:
	;
	v2562 = v2557 + v2138
	if v2559 != 0 {
		goto L597
	} else {
		goto L598
	}
L597:
	;
	v2563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	base.MemoryCopy(m, v2562, v564+v2563, v2559)
	goto L599
L598:
	;
	goto L599
L599:
	;
	v2566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 328, 4)))
	v2571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 332, 4)))
	v2573 = v2560 - v2566
	v2574 = v2562 + v2566
	v2576 = v2566 + v2558
	v2577 = int32(1)
	v2578 = v2571 + v2566
	goto L494
L600:
	;
	goto L491
L601:
	;
	v2612 = v2591
	goto L147
L602:
	;
	v2612 = v2601
	goto L147
L603:
	;
	v3371 = v489
	goto L112
L604:
	;
	if v2660 <= int32(0) {
		v3371 = v489
		goto L112
	} else {
		goto L605
	}
L605:
	;
	v2666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4)))
	if v2666 != 0 {
		v537 = v2666
		v541 = v541 + int32(1)
		goto L139
	} else {
		goto L606
	}
L606:
	;
	goto L140
L607:
	;
	v3371 = base.B2i32(int32(0) < v2669)
	goto L112
L608:
	;
	v2679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if v2679 == int32(0) {
		v3371 = v2673
		goto L112
	} else {
		goto L609
	}
L609:
	;
	v2682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
	if v2682 == int32(0) {
		v3371 = v2673
		goto L112
	} else {
		goto L610
	}
L610:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 96, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 100, 4))) = int32(8953159)
	v2695 = F_snprintf(m, v386+int32(240), int32(80), int32(8505395), v386+int32(96))
	mBase = m.M
	v2696 = m.ExcPending
	if v2696 != 0 {
		goto L4
	} else {
		goto L611
	}
L611:
	;
	if int32(79) < v2695 {
		v3371 = v2673
		goto L112
	} else {
		goto L612
	}
L612:
	;
	v2699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
	if v2699 == int32(0) {
		goto L614
	} else {
		goto L615
	}
L613:
	;
	v2792 = F_wolfSSL_BIO_write(m, l0, v386+int32(240), v2776)
	mBase = m.M
	v2793 = m.ExcPending
	if v2793 != 0 {
		goto L4
	} else {
		goto L635
	}
L614:
	;
	v2776 = v2695
	goto L613
L615:
	;
	goto L616
L616:
	;
	v2708 = v2699
	v2710 = v2695
	v2712 = int32(0)
	goto L617
L617:
	;
	v2724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	v2726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2724+v2712)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 80, 4))) = v2726
	if base.Ui32(v2712) < base.Ui32(v2708-int32(1)) {
		goto L619
	} else {
		goto L620
	}
L618:
	;
	v2776 = v2764
	goto L613
L619:
	;
	v2733 = int32(8809481)
	goto L621
L620:
	;
	v2733 = int32(8953108)
	goto L621
L621:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 84, 4))) = v2733
	v2741 = F_snprintf(m, v386+int32(234), int32(6), int32(8505783), v386+int32(80))
	mBase = m.M
	v2742 = m.ExcPending
	if v2742 != 0 {
		goto L4
	} else {
		goto L622
	}
L622:
	;
	if int32(5) < v2741 {
		goto L623
	} else {
		goto L624
	}
L623:
	;
	v3371 = int32(0)
	goto L112
L624:
	;
	goto L625
L625:
	;
	if int32(80) <= v2741+v2710 {
		goto L626
	} else {
		goto L627
	}
L626:
	;
	v2751 = F_wolfSSL_BIO_write(m, l0, v386+int32(240), v2710)
	mBase = m.M
	v2752 = m.ExcPending
	if v2752 != 0 {
		goto L4
	} else {
		goto L629
	}
L627:
	;
	v2757 = v2710
	goto L628
L628:
	;
	if v2741 != 0 {
		goto L631
	} else {
		goto L632
	}
L629:
	;
	v2753 = int32(0)
	if v2751 <= v2753 {
		v3371 = v2753
		goto L112
	} else {
		goto L630
	}
L630:
	;
	v2757 = v2753
	goto L628
L631:
	;
	base.MemoryCopy(m, v386+int32(240)+v2757, v386+int32(234), v2741)
	goto L633
L632:
	;
	goto L633
L633:
	;
	v2764 = v2741 + v2757
	v2766 = v2712 + int32(1)
	v2767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
	if base.Ui32(v2766) < base.Ui32(v2767) {
		v2708 = v2767
		v2710 = v2764
		v2712 = v2766
		goto L617
	} else {
		goto L634
	}
L634:
	;
	goto L618
L635:
	;
	v3371 = base.B2i32(int32(0) < v2792)
	goto L112
L636:
	;
	v2800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v2800 == int32(0) {
		v3371 = v2796
		goto L112
	} else {
		goto L637
	}
L637:
	;
	v2803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if v2803 == int32(0) {
		v3371 = v2796
		goto L112
	} else {
		goto L638
	}
L638:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 128, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 136, 4))) = int32(8808942)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 132, 4))) = int32(8953159)
	v2818 = F_snprintf(m, v386+int32(240), int32(80), int32(8505596), v386+int32(128))
	mBase = m.M
	v2819 = m.ExcPending
	if v2819 != 0 {
		goto L4
	} else {
		goto L639
	}
L639:
	;
	if int32(79) < v2818 {
		v3371 = v2796
		goto L112
	} else {
		goto L640
	}
L640:
	;
	v2822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if v2822 != 0 {
		goto L641
	} else {
		goto L642
	}
L641:
	;
	v2830 = v2818
	v2831 = v2822
	v2833 = int32(0)
	goto L644
L642:
	;
	v2898 = v2818
	goto L643
L643:
	;
	v2915 = F_wolfSSL_BIO_write(m, l0, v386+int32(240), v2898)
	mBase = m.M
	v2916 = m.ExcPending
	if v2916 != 0 {
		goto L4
	} else {
		goto L666
	}
L644:
	;
	v2845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v2847 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2845+v2833)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 112, 4))) = v2847
	if base.Ui32(v2833) < base.Ui32(v2831-int32(1)) {
		goto L646
	} else {
		goto L647
	}
L645:
	;
	v2898 = v2878
	goto L643
L646:
	;
	v2854 = int32(8809481)
	goto L648
L647:
	;
	v2854 = int32(8953107)
	goto L648
L648:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 116, 4))) = v2854
	v2862 = F_snprintf(m, v386+int32(234), int32(6), int32(8505783), v386+int32(112))
	mBase = m.M
	v2863 = m.ExcPending
	if v2863 != 0 {
		goto L4
	} else {
		goto L649
	}
L649:
	;
	if int32(5) < v2862 {
		goto L650
	} else {
		goto L651
	}
L650:
	;
	v3371 = int32(0)
	goto L112
L651:
	;
	goto L652
L652:
	;
	if v2830 < int32(80)-v2862 {
		goto L654
	} else {
		goto L655
	}
L653:
	;
	v2878 = v2862 + v2877
	if int32(79) < v2878 {
		goto L659
	} else {
		goto L660
	}
L654:
	;
	v2877 = v2830
	goto L653
L655:
	;
	goto L656
L656:
	;
	v2870 = int32(0)
	v2873 = F_wolfSSL_BIO_write(m, l0, v386+int32(240), v2830)
	mBase = m.M
	v2874 = m.ExcPending
	if v2874 != 0 {
		goto L4
	} else {
		goto L657
	}
L657:
	;
	if v2873 <= int32(0) {
		v3371 = v2870
		goto L112
	} else {
		goto L658
	}
L658:
	;
	v2877 = v2870
	goto L653
L659:
	;
	v3371 = int32(0)
	goto L112
L660:
	;
	goto L661
L661:
	;
	if v2862 != 0 {
		goto L662
	} else {
		goto L663
	}
L662:
	;
	base.MemoryCopy(m, v386+int32(240)+v2877, v386+int32(234), v2862)
	goto L664
L663:
	;
	goto L664
L664:
	;
	v2889 = v2833 + int32(1)
	v2890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if base.Ui32(v2889) < base.Ui32(v2890) {
		v2830 = v2878
		v2831 = v2890
		v2833 = v2889
		goto L644
	} else {
		goto L665
	}
L665:
	;
	goto L645
L666:
	;
	v3371 = base.B2i32(int32(0) < v2915)
	goto L112
L667:
	;
	v2925 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 161, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 148, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 144, 4))) = int32(16)
	if v2925&int32(1) != 0 {
		goto L668
	} else {
		goto L669
	}
L668:
	;
	v2934 = int32(8772701)
	goto L670
L669:
	;
	v2934 = int32(8774913)
	goto L670
L670:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 152, 4))) = v2934
	v2942 = F_snprintf(m, v386+int32(240), int32(80), int32(8935206), v386+int32(144))
	mBase = m.M
	v2943 = m.ExcPending
	if v2943 != 0 {
		goto L4
	} else {
		goto L671
	}
L671:
	;
	if int32(79) < v2942 {
		v3371 = v2919
		goto L112
	} else {
		goto L672
	}
L672:
	;
	v2948 = F_wolfSSL_BIO_write(m, l0, v386+int32(240), v2942)
	mBase = m.M
	v2949 = m.ExcPending
	if v2949 != 0 {
		goto L4
	} else {
		goto L673
	}
L673:
	;
	v3371 = base.B2i32(int32(0) < v2948)
	goto L112
L674:
	;
	v2958 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 2))))
	if v2958 == int32(0) {
		v3371 = v2952
		goto L112
	} else {
		goto L675
	}
L675:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 160, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 164, 4))) = int32(8953159)
	v2965 = int32(0)
	v2972 = F_snprintf(m, v386+int32(336), int32(80), int32(8505395), v386+int32(160))
	mBase = m.M
	v2973 = m.ExcPending
	if v2973 != 0 {
		goto L4
	} else {
		goto L676
	}
L676:
	;
	if int32(79) < v2972 {
		v3371 = v2965
		goto L112
	} else {
		goto L677
	}
L677:
	;
	v2977 = v386 + int32(336)
	v2980 = F_strlen(m, v2977)
	mBase = m.M
	v2981 = F_wolfSSL_BIO_write(m, l0, v2977, v2980)
	mBase = m.M
	v2982 = m.ExcPending
	if v2982 != 0 {
		goto L4
	} else {
		goto L678
	}
L678:
	;
	if v2981 <= int32(0) {
		v3371 = v2965
		goto L112
	} else {
		goto L679
	}
L679:
	;
	v2985 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 2))))
	if v2985&int32(128) != 0 {
		goto L703
	} else {
		goto L704
	}
L680:
	;
	v3179 = F_wolfSSL_BIO_write(m, l0, int32(8953108), int32(1))
	mBase = m.M
	v3180 = m.ExcPending
	if v3180 != 0 {
		goto L4
	} else {
		goto L756
	}
L681:
	;
	v3172 = F_wolfSSL_BIO_write(m, l0, int32(8414497), int32(13))
	mBase = m.M
	v3173 = m.ExcPending
	if v3173 != 0 {
		goto L4
	} else {
		goto L754
	}
L682:
	;
	if int32(0) <= base.I32_extend16_s(v2985) {
		goto L680
	} else {
		goto L753
	}
L683:
	;
	if v3155&int32(32768) == int32(0) {
		goto L680
	} else {
		goto L750
	}
L684:
	;
	v3150 = F_wolfSSL_BIO_write(m, l0, int32(8414483), int32(13))
	mBase = m.M
	v3151 = m.ExcPending
	if v3151 != 0 {
		goto L4
	} else {
		goto L748
	}
L685:
	;
	if v2985&int32(1) == int32(0) {
		goto L682
	} else {
		goto L747
	}
L686:
	;
	if v3132&int32(1) == int32(0) {
		v3155 = v3132
		goto L683
	} else {
		goto L744
	}
L687:
	;
	v3127 = F_wolfSSL_BIO_write(m, l0, int32(8567181), int32(8))
	mBase = m.M
	v3128 = m.ExcPending
	if v3128 != 0 {
		goto L4
	} else {
		goto L742
	}
L688:
	;
	if v2985&int32(2) == int32(0) {
		goto L685
	} else {
		goto L741
	}
L689:
	;
	if v3109&int32(2) == int32(0) {
		v3132 = v3109
		goto L686
	} else {
		goto L738
	}
L690:
	;
	v3104 = F_wolfSSL_BIO_write(m, l0, int32(8567147), int32(16))
	mBase = m.M
	v3105 = m.ExcPending
	if v3105 != 0 {
		goto L4
	} else {
		goto L736
	}
L691:
	;
	if v2985&int32(4) == int32(0) {
		goto L688
	} else {
		goto L735
	}
L692:
	;
	if v3086&int32(4) == int32(0) {
		v3109 = v3086
		goto L689
	} else {
		goto L732
	}
L693:
	;
	v3081 = F_wolfSSL_BIO_write(m, l0, int32(8448642), int32(13))
	mBase = m.M
	v3082 = m.ExcPending
	if v3082 != 0 {
		goto L4
	} else {
		goto L730
	}
L694:
	;
	if v2985&int32(8) == int32(0) {
		goto L691
	} else {
		goto L729
	}
L695:
	;
	if v3063&int32(8) == int32(0) {
		v3086 = v3063
		goto L692
	} else {
		goto L726
	}
L696:
	;
	v3058 = F_wolfSSL_BIO_write(m, l0, int32(8447077), int32(17))
	mBase = m.M
	v3059 = m.ExcPending
	if v3059 != 0 {
		goto L4
	} else {
		goto L724
	}
L697:
	;
	if v2985&int32(16) == int32(0) {
		goto L694
	} else {
		goto L723
	}
L698:
	;
	if v3040&int32(16) == int32(0) {
		v3063 = v3040
		goto L695
	} else {
		goto L720
	}
L699:
	;
	v3035 = F_wolfSSL_BIO_write(m, l0, int32(8447060), int32(16))
	mBase = m.M
	v3036 = m.ExcPending
	if v3036 != 0 {
		goto L4
	} else {
		goto L718
	}
L700:
	;
	if v2985&int32(32) == int32(0) {
		goto L697
	} else {
		goto L717
	}
L701:
	;
	if v3017&int32(32) == int32(0) {
		v3040 = v3017
		goto L698
	} else {
		goto L714
	}
L702:
	;
	v3012 = F_wolfSSL_BIO_write(m, l0, int32(8557065), int32(15))
	mBase = m.M
	v3013 = m.ExcPending
	if v3013 != 0 {
		goto L4
	} else {
		goto L712
	}
L703:
	;
	v2990 = F_wolfSSL_BIO_write(m, l0, int32(8627499), int32(17))
	mBase = m.M
	v2991 = m.ExcPending
	if v2991 != 0 {
		goto L4
	} else {
		goto L706
	}
L704:
	;
	goto L705
L705:
	;
	if v2985&int32(64) == int32(0) {
		goto L700
	} else {
		goto L711
	}
L706:
	;
	if v2990 <= int32(0) {
		v3371 = v2965
		goto L112
	} else {
		goto L707
	}
L707:
	;
	v2994 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 2))))
	if v2994&int32(64) == int32(0) {
		v3017 = v2994
		goto L701
	} else {
		goto L708
	}
L708:
	;
	v3001 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3002 = m.ExcPending
	if v3002 != 0 {
		goto L4
	} else {
		goto L709
	}
L709:
	;
	if int32(0) < v3001 {
		goto L702
	} else {
		goto L710
	}
L710:
	;
	v3371 = v2965
	goto L112
L711:
	;
	goto L702
L712:
	;
	if v3012 <= int32(0) {
		v3371 = v2965
		goto L112
	} else {
		goto L713
	}
L713:
	;
	v3016 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 2))))
	v3017 = v3016
	goto L701
L714:
	;
	v3024 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3025 = m.ExcPending
	if v3025 != 0 {
		goto L4
	} else {
		goto L715
	}
L715:
	;
	if int32(0) < v3024 {
		goto L699
	} else {
		goto L716
	}
L716:
	;
	v3371 = v2965
	goto L112
L717:
	;
	goto L699
L718:
	;
	if v3035 <= int32(0) {
		v3371 = v2965
		goto L112
	} else {
		goto L719
	}
L719:
	;
	v3039 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 2))))
	v3040 = v3039
	goto L698
L720:
	;
	v3047 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3048 = m.ExcPending
	if v3048 != 0 {
		goto L4
	} else {
		goto L721
	}
L721:
	;
	if int32(0) < v3047 {
		goto L696
	} else {
		goto L722
	}
L722:
	;
	v3371 = v2965
	goto L112
L723:
	;
	goto L696
L724:
	;
	if v3058 <= int32(0) {
		v3371 = v2965
		goto L112
	} else {
		goto L725
	}
L725:
	;
	v3062 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 2))))
	v3063 = v3062
	goto L695
L726:
	;
	v3070 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3071 = m.ExcPending
	if v3071 != 0 {
		goto L4
	} else {
		goto L727
	}
L727:
	;
	if int32(0) < v3070 {
		goto L693
	} else {
		goto L728
	}
L728:
	;
	v3371 = v2965
	goto L112
L729:
	;
	goto L693
L730:
	;
	if v3081 <= int32(0) {
		v3371 = v2965
		goto L112
	} else {
		goto L731
	}
L731:
	;
	v3085 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 2))))
	v3086 = v3085
	goto L692
L732:
	;
	v3093 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3094 = m.ExcPending
	if v3094 != 0 {
		goto L4
	} else {
		goto L733
	}
L733:
	;
	if int32(0) < v3093 {
		goto L690
	} else {
		goto L734
	}
L734:
	;
	v3371 = v2965
	goto L112
L735:
	;
	goto L690
L736:
	;
	if v3104 <= int32(0) {
		v3371 = v2965
		goto L112
	} else {
		goto L737
	}
L737:
	;
	v3108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 2))))
	v3109 = v3108
	goto L689
L738:
	;
	v3116 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3117 = m.ExcPending
	if v3117 != 0 {
		goto L4
	} else {
		goto L739
	}
L739:
	;
	if int32(0) < v3116 {
		goto L687
	} else {
		goto L740
	}
L740:
	;
	v3371 = v2965
	goto L112
L741:
	;
	goto L687
L742:
	;
	if v3127 <= int32(0) {
		v3371 = v2965
		goto L112
	} else {
		goto L743
	}
L743:
	;
	v3131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 2))))
	v3132 = v3131
	goto L686
L744:
	;
	v3139 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3140 = m.ExcPending
	if v3140 != 0 {
		goto L4
	} else {
		goto L745
	}
L745:
	;
	if int32(0) < v3139 {
		goto L684
	} else {
		goto L746
	}
L746:
	;
	v3371 = v2965
	goto L112
L747:
	;
	goto L684
L748:
	;
	if v3150 <= int32(0) {
		v3371 = v2965
		goto L112
	} else {
		goto L749
	}
L749:
	;
	v3154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 2))))
	v3155 = v3154
	goto L683
L750:
	;
	v3162 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3163 = m.ExcPending
	if v3163 != 0 {
		goto L4
	} else {
		goto L751
	}
L751:
	;
	if int32(0) < v3162 {
		goto L681
	} else {
		goto L752
	}
L752:
	;
	v3371 = v2965
	goto L112
L753:
	;
	goto L681
L754:
	;
	if v3172 <= int32(0) {
		v3371 = v2965
		goto L112
	} else {
		goto L755
	}
L755:
	;
	goto L680
L756:
	;
	v3371 = base.B2i32(int32(0) < v3179)
	goto L112
L757:
	;
	v3187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 1))))
	if v3187 == int32(0) {
		v3371 = v3183
		goto L112
	} else {
		goto L758
	}
L758:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 176, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 180, 4))) = int32(8953159)
	v3194 = int32(0)
	v3201 = F_snprintf(m, v386+int32(336), int32(80), int32(8505395), v386+int32(176))
	mBase = m.M
	v3202 = m.ExcPending
	if v3202 != 0 {
		goto L4
	} else {
		goto L759
	}
L759:
	;
	if int32(79) < v3201 {
		v3371 = v3194
		goto L112
	} else {
		goto L760
	}
L760:
	;
	v3206 = v386 + int32(336)
	v3209 = F_strlen(m, v3206)
	mBase = m.M
	v3210 = F_wolfSSL_BIO_write(m, l0, v3206, v3209)
	mBase = m.M
	v3211 = m.ExcPending
	if v3211 != 0 {
		goto L4
	} else {
		goto L761
	}
L761:
	;
	if v3210 <= int32(0) {
		v3371 = v3194
		goto L112
	} else {
		goto L762
	}
L762:
	;
	v3214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 1))))
	if v3214&int32(64) != 0 {
		goto L777
	} else {
		goto L778
	}
L763:
	;
	v3340 = F_wolfSSL_BIO_write(m, l0, int32(8953108), int32(1))
	mBase = m.M
	v3341 = m.ExcPending
	if v3341 != 0 {
		goto L4
	} else {
		goto L812
	}
L764:
	;
	v3333 = F_wolfSSL_BIO_write(m, l0, int32(8558321), int32(29))
	mBase = m.M
	v3334 = m.ExcPending
	if v3334 != 0 {
		goto L4
	} else {
		goto L810
	}
L765:
	;
	if v3214&int32(2) == int32(0) {
		goto L763
	} else {
		goto L809
	}
L766:
	;
	if v3315&int32(2) == int32(0) {
		goto L763
	} else {
		goto L806
	}
L767:
	;
	v3310 = F_wolfSSL_BIO_write(m, l0, int32(8558291), int32(29))
	mBase = m.M
	v3311 = m.ExcPending
	if v3311 != 0 {
		goto L4
	} else {
		goto L804
	}
L768:
	;
	if v3214&int32(4) == int32(0) {
		goto L765
	} else {
		goto L803
	}
L769:
	;
	if v3292&int32(4) == int32(0) {
		v3315 = v3292
		goto L766
	} else {
		goto L800
	}
L770:
	;
	v3287 = F_wolfSSL_BIO_write(m, l0, int32(8604222), int32(12))
	mBase = m.M
	v3288 = m.ExcPending
	if v3288 != 0 {
		goto L4
	} else {
		goto L798
	}
L771:
	;
	if v3214&int32(8) == int32(0) {
		goto L768
	} else {
		goto L797
	}
L772:
	;
	if v3269&int32(8) == int32(0) {
		v3292 = v3269
		goto L769
	} else {
		goto L794
	}
L773:
	;
	v3264 = F_wolfSSL_BIO_write(m, l0, int32(8550976), int32(17))
	mBase = m.M
	v3265 = m.ExcPending
	if v3265 != 0 {
		goto L4
	} else {
		goto L792
	}
L774:
	;
	if v3214&int32(16) == int32(0) {
		goto L771
	} else {
		goto L791
	}
L775:
	;
	if v3246&int32(16) == int32(0) {
		v3269 = v3246
		goto L772
	} else {
		goto L788
	}
L776:
	;
	v3241 = F_wolfSSL_BIO_write(m, l0, int32(8603227), int32(13))
	mBase = m.M
	v3242 = m.ExcPending
	if v3242 != 0 {
		goto L4
	} else {
		goto L786
	}
L777:
	;
	v3219 = F_wolfSSL_BIO_write(m, l0, int32(8604235), int32(12))
	mBase = m.M
	v3220 = m.ExcPending
	if v3220 != 0 {
		goto L4
	} else {
		goto L780
	}
L778:
	;
	goto L779
L779:
	;
	if v3214&int32(32) == int32(0) {
		goto L774
	} else {
		goto L785
	}
L780:
	;
	if v3219 <= int32(0) {
		v3371 = v3194
		goto L112
	} else {
		goto L781
	}
L781:
	;
	v3223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 1))))
	if v3223&int32(32) == int32(0) {
		v3246 = v3223
		goto L775
	} else {
		goto L782
	}
L782:
	;
	v3230 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3231 = m.ExcPending
	if v3231 != 0 {
		goto L4
	} else {
		goto L783
	}
L783:
	;
	if int32(0) < v3230 {
		goto L776
	} else {
		goto L784
	}
L784:
	;
	v3371 = v3194
	goto L112
L785:
	;
	goto L776
L786:
	;
	if v3241 <= int32(0) {
		v3371 = v3194
		goto L112
	} else {
		goto L787
	}
L787:
	;
	v3245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 1))))
	v3246 = v3245
	goto L775
L788:
	;
	v3253 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3254 = m.ExcPending
	if v3254 != 0 {
		goto L4
	} else {
		goto L789
	}
L789:
	;
	if int32(0) < v3253 {
		goto L773
	} else {
		goto L790
	}
L790:
	;
	v3371 = v3194
	goto L112
L791:
	;
	goto L773
L792:
	;
	if v3264 <= int32(0) {
		v3371 = v3194
		goto L112
	} else {
		goto L793
	}
L793:
	;
	v3268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 1))))
	v3269 = v3268
	goto L772
L794:
	;
	v3276 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3277 = m.ExcPending
	if v3277 != 0 {
		goto L4
	} else {
		goto L795
	}
L795:
	;
	if int32(0) < v3276 {
		goto L770
	} else {
		goto L796
	}
L796:
	;
	v3371 = v3194
	goto L112
L797:
	;
	goto L770
L798:
	;
	if v3287 <= int32(0) {
		v3371 = v3194
		goto L112
	} else {
		goto L799
	}
L799:
	;
	v3291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 1))))
	v3292 = v3291
	goto L769
L800:
	;
	v3299 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3300 = m.ExcPending
	if v3300 != 0 {
		goto L4
	} else {
		goto L801
	}
L801:
	;
	if int32(0) < v3299 {
		goto L767
	} else {
		goto L802
	}
L802:
	;
	v3371 = v3194
	goto L112
L803:
	;
	goto L767
L804:
	;
	if v3310 <= int32(0) {
		v3371 = v3194
		goto L112
	} else {
		goto L805
	}
L805:
	;
	v3314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 1))))
	v3315 = v3314
	goto L766
L806:
	;
	v3322 = F_wolfSSL_BIO_write(m, l0, int32(8930938), int32(2))
	mBase = m.M
	v3323 = m.ExcPending
	if v3323 != 0 {
		goto L4
	} else {
		goto L807
	}
L807:
	;
	if int32(0) < v3322 {
		goto L764
	} else {
		goto L808
	}
L808:
	;
	v3371 = v3194
	goto L112
L809:
	;
	goto L764
L810:
	;
	if v3333 <= int32(0) {
		v3371 = v3194
		goto L112
	} else {
		goto L811
	}
L811:
	;
	goto L763
L812:
	;
	v3371 = base.B2i32(int32(0) < v3340)
	goto L112
L813:
	;
	if int32(79) < v3354 {
		v3371 = int32(0)
		goto L112
	} else {
		goto L814
	}
L814:
	;
	v3360 = F_wolfSSL_BIO_write(m, l0, v386+int32(240), v3354)
	mBase = m.M
	v3361 = m.ExcPending
	if v3361 != 0 {
		goto L4
	} else {
		goto L815
	}
L815:
	;
	v3371 = base.B2i32(int32(0) < v3360)
	goto L112
L816:
	;
	if v3371 != 0 {
		v438 = v3386
		goto L109
	} else {
		goto L817
	}
L817:
	;
	v3398 = v3371
	goto L108
L818:
	;
	v3421 = v3398
	goto L99
L819:
	;
	v3442 = F_X509PrintSignature(m, l0, l1, int32(0), int32(4))
	mBase = m.M
	v3443 = m.ExcPending
	if v3443 != 0 {
		goto L4
	} else {
		goto L820
	}
L820:
	;
	if v3442 == int32(0) {
		v3455 = v285
		goto L1
	} else {
		goto L821
	}
L821:
	;
	v3448 = F_wolfSSL_BIO_write(m, l0, int32(15929498), int32(1))
	mBase = m.M
	v3449 = m.ExcPending
	if v3449 != 0 {
		goto L4
	} else {
		goto L822
	}
L822:
	;
	v3455 = base.B2i32(int32(0) < v3448)
	goto L1
}
