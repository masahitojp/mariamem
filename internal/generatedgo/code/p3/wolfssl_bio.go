package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BIO_do_handshake(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	if l0 == v2 {
		v59 = v2
		m.G0 = v6 + int32(16)
		return v59
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		if v10 != int32(3) {
			v59 = v2
			m.G0 = v6 + int32(16)
			return v59
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v13 == int32(0) {
				v59 = v2
				m.G0 = v6 + int32(16)
				return v59
			} else {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 805, 1))))
				if v17&int32(3) != 0 {
					v37 = int32(-1)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 804, 4)))
					if v38&int32(768) != int32(256) {
						v59 = v37
						m.G0 = v6 + int32(16)
						return v59
					} else {
						v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 494, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 2))) = uint16(v43)
						v46 = v6 + int32(12)
						v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
						v48 = int32(3)
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 1))))
						if base.B2i32(v47 == v48)&base.B2i32(base.Ui32(v48) < base.Ui32(v50)) != 0 {
							v54 = F_wolfSSL_connect_TLSv13(m, v13)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								v59 = v54
								m.G0 = v6 + int32(16)
								return v59
							}
						} else {
							v56 = F_wolfSSL_connect(m, v13)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								v59 = v56
								m.G0 = v6 + int32(16)
								return v59
							}
						}
					}
				} else {
					v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 494, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 14, 2))) = uint16(v20)
					v23 = v6 + int32(14)
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
					v25 = int32(3)
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
					if base.B2i32(v24 == v25)&base.B2i32(base.Ui32(v25) < base.Ui32(v27)) != 0 {
						v31 = F_wolfSSL_accept_TLSv13(m, v13)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							v37 = v31
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 804, 4)))
							if v38&int32(768) != int32(256) {
								v59 = v37
								m.G0 = v6 + int32(16)
								return v59
							} else {
								v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 494, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 2))) = uint16(v43)
								v46 = v6 + int32(12)
								v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
								v48 = int32(3)
								v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 1))))
								if base.B2i32(v47 == v48)&base.B2i32(base.Ui32(v48) < base.Ui32(v50)) != 0 {
									v54 = F_wolfSSL_connect_TLSv13(m, v13)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										v59 = v54
										m.G0 = v6 + int32(16)
										return v59
									}
								} else {
									v56 = F_wolfSSL_connect(m, v13)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v59 = v56
										m.G0 = v6 + int32(16)
										return v59
									}
								}
							}
						}
					} else {
						v35 = F_wolfSSL_accept(m, v13)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v37 = v35
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 804, 4)))
							if v38&int32(768) != int32(256) {
								v59 = v37
								m.G0 = v6 + int32(16)
								return v59
							} else {
								v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 494, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 2))) = uint16(v43)
								v46 = v6 + int32(12)
								v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
								v48 = int32(3)
								v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 1))))
								if base.B2i32(v47 == v48)&base.B2i32(base.Ui32(v48) < base.Ui32(v50)) != 0 {
									v54 = F_wolfSSL_connect_TLSv13(m, v13)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										v59 = v54
										m.G0 = v6 + int32(16)
										return v59
									}
								} else {
									v56 = F_wolfSSL_connect(m, v13)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v59 = v56
										m.G0 = v6 + int32(16)
										return v59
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
func F_wolfSSL_BIO_get_callback(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		return v6
	}
}
func F_wolfSSL_BIO_method_type(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		return v6
	}
}
func F_wolfSSL_BIO_pop(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v2 = int32(0)
	if l0 == v2 {
		v16 = v2
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v8 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v7
		} else {
		}
		if v7 == int32(0) {
			v16 = v2
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v12
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v16 = v14
		}
	}
	return v16
}
func F_wolfSSL_BIO_set_data(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_BIO_set_fp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v4 = int32(0)
	if l0 == v4 {
		v23 = v4
	} else {
		if l1 == int32(0) {
			v23 = v4
		} else {
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
			if v9 != int32(6) {
				v23 = v4
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
				v13 = int32(1)
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
				v21 = v14&int32(253) | l2<<(uint(v13)%32)&int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v21)
				v23 = v13
			}
		}
	}
	return v23
}
func F_wolfSSL_BIO_ssl_shutdown(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	v5 = l0
	goto L3
L3:
	;
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 1))))
	if v7 != int32(3) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4)))
	if v11 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L5:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
	if v10 != 0 {
		v5 = v10
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	goto L1
L9:
	;
	v14 = F_wolfSSL_shutdown(m, v11)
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
	if v14 != int32(2) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4)))
	v19 = F_wolfSSL_shutdown(m, v18)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L1
}
func F_wolfSSL_BIO_vfree(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F_wolfSSL_BIO_free(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F_wolfSSL_set_bio(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v5 int32
	_ = v5
	F_ssl_set_bio(m, l0, l1, l2)
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
