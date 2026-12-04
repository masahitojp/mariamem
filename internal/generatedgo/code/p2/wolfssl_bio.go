package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BIO_free_all(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v3 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 12, 4)))
	v6 = F_wolfSSL_BIO_free(m, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	if v5 != 0 {
		v3 = v5
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
func F_wolfSSL_BIO_get_fd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v9 = int32(-1)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		if v10 != v9 {
			if l1 == int32(0) {
				return v10
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v10
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
				v18 = v17
				return v18
			}
		} else {
			v18 = v9
			return v18
		}
	}
}
func F_wolfSSL_BIO_get_len(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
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
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v10 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return v128
L5:
	;
	if v93 != int32(6) {
		v128 = v91
		goto L4
	} else {
		goto L31
	}
L6:
	;
	if int32(0) < v85 {
		v128 = v85
		goto L4
	} else {
		goto L30
	}
L7:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if base.Ui32(int32(1)) < base.Ui32((v28-int32(7))&int32(255)) {
		v52 = l0
		v54 = v28
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 276, 4)))
	if v13 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v17 = int32(0)
	v19 = m.T0[v13].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(10), v17, v17)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	v23 = int32(0)
	if v23 < v19 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v26 = v19
	goto L14
L13:
	;
	v26 = v23
	goto L14
L14:
	;
	v85 = v26
	goto L6
L15:
	;
	v56 = int32(0)
	switch v54&int32(255) - int32(3) {
	case 0:
		goto L24
	case 1:
		goto L23
	case 2:
		goto L22
	default:
		v91 = v56
		v93 = v28
		goto L5
	}
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v35 == int32(0) {
		v52 = l0
		v54 = v28
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v40 = v35
	goto L18
L18:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 1))))
	if base.Ui32((v43-int32(7))&int32(255)) <= base.Ui32(int32(1)) {
		v52 = v40
		v54 = v43
		goto L15
	} else {
		goto L20
	}
L19:
	;
	v52 = v40
	v54 = v43
	goto L15
L20:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
	if v50 != 0 {
		v40 = v50
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4)))
	if v68 == int32(0) {
		v91 = v56
		v93 = v28
		goto L5
	} else {
		goto L26
	}
L23:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 48, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 60, 4)))
	v85 = v65 - v66
	goto L6
L24:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4)))
	if v61 == int32(0) {
		v91 = v56
		v93 = v28
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 316, 4)))
	v85 = v64
	goto L6
L26:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 60, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 56, 4)))
	if v72 <= int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v85 = v72 - v71
	goto L6
L28:
	;
	if v71 < v72 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 48, 4)))
	v85 = v76 + (v72 - v71)
	goto L6
L30:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	v91 = v85
	v93 = v88
	goto L5
L31:
	;
	if v91 != 0 {
		v128 = v91
		goto L4
	} else {
		goto L32
	}
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v96 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v128 = int32(-463)
	goto L4
L34:
	;
	v99 = F_ftell(m, v96)
	mBase = m.M
	if v99 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v102 = m.G1
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v103 != int32(70) {
		goto L33
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v110 = F_fseek(m, v96, int32(0), int32(2))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L10
	} else {
		goto L39
	}
L38:
	;
	return int32(0)
L39:
	;
	if v110 != 0 {
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v112 = F_ftell(m, v96)
	mBase = m.M
	v113 = v112 - v99
	if v113 < int32(0) {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v117 = F_fseek(m, v96, v99, int32(0))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L10
	} else {
		goto L42
	}
L42:
	;
	if v117 != 0 {
		goto L33
	} else {
		goto L43
	}
L43:
	;
	if base.Ui32(int32(-4194304)) <= base.Ui32(v113-int32(4194305)) {
		v128 = v113
		goto L4
	} else {
		goto L44
	}
L44:
	;
	goto L33
}
func F_wolfSSL_BIO_new_fd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	v5 = F_wolfSSL_BIO_new(m, int32(18532764))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4))) = l0
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 81, 1))))
			v17 = v10&int32(253) | l1<<(uint(int32(1))%32)&int32(2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 81, 1))) = uint8(v17)
		} else {
		}
		return v5
	}
}
func F_wolfSSL_BIO_new_ssl_connect(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v2 = int32(0)
	if l0 == v2 {
		v17 = v2
		v18 = F_wolfSSL_BIO_free(m, v17)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		v7 = F_wolfSSL_BIO_new_ssl(m, l0, int32(1))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				v17 = v2
				v18 = F_wolfSSL_BIO_free(m, v17)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v14 = F_wolfSSL_BIO_new(m, int32(18533640))
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					if v14 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v14
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v7
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 1))))
						if v24 != int32(3) {
							return v7
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
							if v27 == int32(0) {
								return v7
							} else {
								F_ssl_set_bio(m, v27, v14, v14)
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									return v7
								}
							}
						}
					} else {
						v17 = v7
						v18 = F_wolfSSL_BIO_free(m, v17)
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_BIO_nread(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	v4 = int32(0)
	if l0 == v4 {
		v70 = v4
		return v70
	} else {
		if l1 == int32(0) {
			v70 = v4
			return v70
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
			if v10 == int32(4) {
				v70 = v4
				return v70
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v13 == int32(0) {
					return int32(-2)
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v18 + v19
					if l2 == int32(0) {
						v70 = v4
						return v70
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
						if v25 <= int32(0) {
							v30 = v25
						} else {
							if v24 < v25 {
								v30 = v25
							} else {
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
								v30 = v29
							}
						}
						v31 = v30 - v24
						if v31 < int32(0) {
							return int32(-1)
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if l2 < v31 {
								v38 = l2
							} else {
								v38 = v31
							}
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 60, 4))) = v38 + v39
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = v43 + base.I64_extend_i32_u(v38)
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 4)))
							if v48 != v49 {
								v60 = v47
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 4))) = int32(0)
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 56, 4)))
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 48, 4)))
								if v54 != v55 {
									v60 = v53
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 56, 4))) = int32(0)
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v60 = v59
								}
							}
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 60, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 56, 4)))
							if v61 != v62 {
								v70 = v38
							} else {
								v64 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 60, 4))) = v64
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 4))) = v64
								v70 = v38
							}
							return v70
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_BIO_number_read(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	if l0 == int32(0) {
		return int64(0)
	} else {
		v7 = l0
		v8 = int64(0)
		for {
			v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 8)))
			v10 = v9 + v8
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			if v11 != 0 {
				v7 = v11
				v8 = v10
				continue
			} else {
				break
			}
			break
		}
		return v10
	}
}
func F_wolfSSL_BIO_printf(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v10 = F_wolfSSL_BIO_vprintf(m, l0, l1, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v10
	}
}
func F_wolfSSL_BIO_puts(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v5 = int32(-1)
	if l0 == int32(0) {
		v28 = v5
		return v28
	} else {
		if l1 == int32(0) {
			v28 = v5
			return v28
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v10 == int32(0) {
				v22 = F_strlen(m, l1)
				mBase = m.M
				if v22 <= int32(0) {
					v28 = v5
					return v28
				} else {
					v25 = F_wolfSSL_BIO_write(m, l0, l1, v22)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						v28 = v25
						return v28
					}
				}
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 268, 4)))
				if v13 == int32(0) {
					v22 = F_strlen(m, l1)
					mBase = m.M
					if v22 <= int32(0) {
						v28 = v5
						return v28
					} else {
						v25 = F_wolfSSL_BIO_write(m, l0, l1, v22)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							v28 = v25
							return v28
						}
					}
				} else {
					v16 = m.T0[v13].(func(*base.Module, int32, int32) int32)(m, l0, l1)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						return v16
					}
				}
			}
		}
	}
}
func F_wolfSSL_BIO_seek(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v4 = int32(-1)
	if l0 == int32(0) {
		v19 = v4
		return v19
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		if v7 == int32(6) {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v12 = F_fseek(m, v10, l1, int32(0))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v12 < int32(0) {
					v19 = v4
				} else {
					v19 = int32(0)
				}
				return v19
			}
		} else {
			v19 = int32(0)
			return v19
		}
	}
}
