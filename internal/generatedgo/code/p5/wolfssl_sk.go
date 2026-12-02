package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_sk_ASN1_OBJECT_pop(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var __phi18 int32
	_ = __phi18
	var v19 int32
	_ = v19
	var __phi19 int32
	_ = __phi19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	v2 = int32(0)
	if l0 == v2 {
		v47 = v2
		return v47
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v6 != int32(3) {
			v47 = v2
			return v47
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v9 == int32(0) {
				v47 = v2
				return v47
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9 - int32(1)
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v15 != 0 {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
					if v16 != 0 {
						__phi18 = v15
						__phi19 = v16
						v18 = __phi18
						v19 = __phi19
						for {
							v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v20 - int32(1)
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
							if v24 != 0 {
								__phi18 = v19
								__phi19 = v24
								v18 = __phi18
								v19 = __phi19
								continue
							} else {
								break
							}
							break
						}
						v25 = v18
						v26 = v19
					} else {
						v25 = l0
						v26 = v15
					}
					v28 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v28
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
					if v31 != int32(5) {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
						v35 = v34
					} else {
						v35 = v28
					}
					F_wolfSSL_Free(m, v26)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						return v35
					}
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v41 == int32(0) {
						v47 = v2
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						v47 = v41
					}
					return v47
				}
			}
		}
	}
}
func F_wolfSSL_sk_X509_CRL_new(m *base.Module) int32 {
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
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 8))) = int64(68719476736)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_sk_X509_NAME_new(m *base.Module, l0 int32) int32 {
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
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 8))) = int64(38654705664)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_sk_X509_new_null(m *base.Module) int32 {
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
func F_wolfSSL_sk_X509_push(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	v3 = int32(0)
	if l0 == v3 {
		v74 = v3
		return v74
	} else {
		if l1 == int32(0) {
			v74 = v3
			return v74
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v10 == int32(0) {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v13 == int32(5) {
					v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v16
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
				}
				v19 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v19
				return v19
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v25 = F_wolfSSL_Malloc(m, int32(24))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					if v25 == int32(0) {
						v74 = v3
					} else {
						v31, v31__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v25, int32(0), v31, v31__h)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v23
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = v38
						if v38 == int32(5) {
							v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 8))) = v42
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = l1
						}
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45 + int32(1)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v49 == int32(0) {
							v62 = l0
							v64 = v37
						} else {
							v55 = v37
							v56 = v49
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v55
								v59 = v55 - int32(1)
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
								if v60 != 0 {
									v55 = v59
									v56 = v60
									continue
								} else {
									break
								}
								break
							}
							v62 = v56
							v64 = v59
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v64
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4))) = v25
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v74 = v70
					}
					return v74
				}
			}
		}
	}
}
func F_wolfSSL_sk_new_asn1_obj(m *base.Module) int32 {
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
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 8))) = int64(12884901888)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_sk_pop(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var __phi15 int32
	_ = __phi15
	var v16 int32
	_ = v16
	var __phi16 int32
	_ = __phi16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	v2 = int32(0)
	if l0 == v2 {
		v47 = v2
		return v47
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v6 == int32(0) {
			v47 = v2
			return v47
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v6 - int32(1)
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v12 != 0 {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
				if v13 != 0 {
					__phi15 = v12
					__phi16 = v13
					v15 = __phi15
					v16 = __phi16
					for {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v17 - int32(1)
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
						if v21 != 0 {
							__phi15 = v16
							__phi16 = v21
							v15 = __phi15
							v16 = __phi16
							continue
						} else {
							break
						}
						break
					}
					v22 = v15
					v23 = v16
				} else {
					v22 = l0
					v23 = v12
				}
				v25 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v25
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
				if v28 != int32(5) {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
					v32 = v31
				} else {
					v32 = v25
				}
				F_wolfSSL_Free(m, v23)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					return v32
				}
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v38 == int32(5) {
					v47 = v2
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v41 == int32(0) {
						v47 = v2
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						v47 = v41
					}
				}
				return v47
			}
		}
	}
}
func F_wolfSSL_sk_pop_node(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v46 int32
	_ = v46
	var __phi46 int32
	_ = __phi46
	var v47 int32
	_ = v47
	var __phi47 int32
	_ = __phi47
	var v48 int32
	_ = v48
	var __phi48 int32
	_ = __phi48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	v3 = int32(0)
	if l0 == v3 {
		v80 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v80
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 == int32(0) {
		v80 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 - int32(1)
	if l1 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	F_wolfSSL_Free(m, v71)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L21
	} else {
		goto L22
	}
L5:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4))) = v62
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
	if v65 == int32(5) {
		v71 = v60
		v72 = int32(0)
		goto L4
	} else {
		goto L20
	}
L6:
	;
	__phi46 = v22
	__phi47 = v15
	__phi48 = v19
	v46 = __phi46
	v47 = __phi47
	v48 = __phi48
	goto L16
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v26 == int32(5) {
		v35 = v3
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v15 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v19 = l1 - int32(1)
	if v19 == int32(0) {
		v58 = l0
		v60 = v15
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	if v22 == int32(0) {
		v58 = l0
		v60 = v15
		goto L5
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v36 == int32(0) {
		v80 = v35
		goto L1
	} else {
		goto L15
	}
L13:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v29 == int32(0) {
		v35 = v3
		goto L12
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v35 = v29
	goto L12
L15:
	;
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v39
	v41 = int32(0)
	base.Simd_p_fx0(m, v36, l0)
	v71 = v36
	v72 = v35
	goto L4
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v50 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v49 - v50
	v54 = v48 - v50
	if v54 == int32(0) {
		v58 = v47
		v60 = v46
		goto L5
	} else {
		goto L18
	}
L17:
	;
	v58 = v47
	v60 = v46
	goto L5
L18:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
	if v57 != 0 {
		__phi46 = v57
		__phi47 = v46
		__phi48 = v54
		v46 = __phi46
		v47 = __phi47
		v48 = __phi48
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v71 = v60
	v72 = v68
	goto L4
L21:
	;
	return int32(0)
L22:
	;
	v80 = v72
	goto L1
}
