package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_sk_X509_CRL_value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	v3 = int32(0)
	if l0 == v3 {
		v34 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v34
L2:
	;
	if int32(0) < l1 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v9 = l0
	v10 = l1
	goto L6
L4:
	;
	v22 = l0
	goto L5
L5:
	;
	v27 = v22 + int32(4)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	if v28 == int32(5) {
		v34 = v27
		goto L1
	} else {
		goto L13
	}
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	if v13 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v13 == int32(0) {
		v34 = v3
		goto L1
	} else {
		goto L12
	}
L8:
	;
	v14 = int32(1)
	if base.Ui32(v14) < base.Ui32(v10) {
		v9 = v13
		v10 = v10 - v14
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	goto L10
L12:
	;
	v22 = v13
	goto L5
L13:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v34 = v31
	goto L1
}
func F_wolfSSL_sk_X509_NAME_ENTRY_new(m *base.Module, l0 int32) int32 {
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
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 8))) = int64(73014444032)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_sk_X509_NAME_pop_free(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if l1 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v36 = l0
	goto L18
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v8) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	v22 = l1
	goto L6
L6:
	;
	v24 = l0
	goto L9
L7:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v8)%32))&int32(1) == int32(0) {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v22 = v21
	goto L6
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	if v28 != int32(5) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L1
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	m.T0[v22].(func(*base.Module, int32))(m, v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	F_wolfSSL_Free(m, v24)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L14
	} else {
		goto L16
	}
L14:
	;
	return
L15:
	;
	goto L13
L16:
	;
	if v27 != 0 {
		v24 = v27
		goto L9
	} else {
		goto L17
	}
L17:
	;
	goto L10
L18:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	F_wolfSSL_Free(m, v36)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L14
	} else {
		goto L20
	}
L19:
	;
	goto L1
L20:
	;
	if v39 != 0 {
		v36 = v39
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
}
func F_wolfSSL_sk_X509_value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v24 = int32(0)
	if v20 == v24 {
		v28 = v24
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v20 = l0
	v22 = l1
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l1 <= int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v20 = l0
	v22 = l1
	goto L1
L6:
	;
	goto L7
L7:
	;
	v9 = l0
	v10 = l1
	goto L8
L8:
	;
	v14 = v10 - int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	if v15 == int32(0) {
		v20 = v15
		v22 = v14
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v20 = v15
	v22 = v14
	goto L1
L10:
	;
	if base.Ui32(int32(1)) < base.Ui32(v10) {
		v9 = v15
		v10 = v14
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	return v28
L13:
	;
	if v22 != 0 {
		v28 = v24
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v28 = v27
	goto L12
}
func F_wolfSSL_sk_get_node(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	v3 = int32(0)
	if l1 < v3 {
		v47 = v3
		return v47
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v7 < l1 {
			v47 = v3
			return v47
		} else {
			if l1 == int32(0) {
				return l0
			} else {
				v13 = l1 & int32(7)
				if base.Ui32(l1) < base.Ui32(int32(8)) {
					v36 = l0
					v40 = v36
					v41 = v13
					for {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
						v44 = v41 - int32(1)
						if v44 != 0 {
							v40 = v42
							v41 = v44
							continue
						} else {
							break
						}
						break
					}
					v47 = v42
				} else {
					v19 = l1 & int32(2147483640)
					v20 = l0
					for {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
						v31 = v19 - int32(8)
						if v31 != 0 {
							v19 = v31
							v20 = v29
							continue
						} else {
							break
						}
						break
					}
					if v13 == int32(0) {
						v47 = v29
					} else {
						v36 = v29
						v40 = v36
						v41 = v13
						for {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
							v44 = v41 - int32(1)
							if v44 != 0 {
								v40 = v42
								v41 = v44
								continue
							} else {
								break
							}
							break
						}
						v47 = v42
					}
				}
				return v47
			}
		}
	}
}
func F_wolfSSL_sk_new_null(m *base.Module) int32 {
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
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 8))) = int64(34359738368)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_sk_value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	if l0 == int32(0) {
		v18 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v18 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	if l1 <= int32(0) {
		v18 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v8 = l0
	v9 = l1
	goto L4
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if v11 == int32(0) {
		v18 = v11
		goto L1
	} else {
		goto L6
	}
L5:
	;
	v18 = v11
	goto L1
L6:
	;
	v14 = int32(1)
	if base.Ui32(v14) < base.Ui32(v9) {
		v8 = v11
		v9 = v9 - v14
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	return int32(0)
L9:
	;
	goto L10
L10:
	;
	v26 = v18 + int32(4)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	if v27 != int32(5) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v31 = v30
	goto L13
L12:
	;
	v31 = v26
	goto L13
L13:
	;
	return v31
}
func F_wolfssl_sk_new_type_ex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	v5 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			v9, v9__h = 0x0, 0x0
			v10 = int32(0)
			base.Simd_p_v128_store(m, v5, v10, v9, v9__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4))) = v10
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = l1
		} else {
		}
		return v5
	}
}
