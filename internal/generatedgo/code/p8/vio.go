package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_vio_io_wait(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v11
	if base.Ui32(l1) <= base.Ui32(int32(2)) {
		v19 = int64(base.Ui64(int64(8590065665)) >> (uint(base.I64_extend_i32_u(l1<<(uint(int32(4))%32))) % 64))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 2))) = uint16(v19)
	} else {
	}
	if l2 == int32(0) {
		v34 = F_poll(m, v7+int32(8), l2)
		mBase = m.M
		if v34 == int32(0) {
			v37 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(73)
		} else {
		}
		if l2 == int32(0) {
			m.G0 = v7 + int32(16)
			return v34
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
			if v43 == int32(0) {
				m.G0 = v7 + int32(16)
				return v34
			} else {
				m.T0[v43].(func(*base.Module))(m)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v34
				}
			}
		}
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459080, 0, 4)))
		if v24 == int32(0) {
			v34 = F_poll(m, v7+int32(8), l2)
			mBase = m.M
			if v34 == int32(0) {
				v37 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(73)
			} else {
			}
			if l2 == int32(0) {
				m.G0 = v7 + int32(16)
				return v34
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
				if v43 == int32(0) {
					m.G0 = v7 + int32(16)
					return v34
				} else {
					m.T0[v43].(func(*base.Module))(m)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						m.G0 = v7 + int32(16)
						return v34
					}
				}
			}
		} else {
			m.T0[v24].(func(*base.Module))(m)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v34 = F_poll(m, v7+int32(8), l2)
				mBase = m.M
				if v34 == int32(0) {
					v37 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(73)
				} else {
				}
				if l2 == int32(0) {
					m.G0 = v7 + int32(16)
					return v34
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
					if v43 == int32(0) {
						m.G0 = v7 + int32(16)
						return v34
					} else {
						m.T0[v43].(func(*base.Module))(m)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							m.G0 = v7 + int32(16)
							return v34
						}
					}
				}
			}
		}
	}
}
func F_vio_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = m.G1
	goto L2
L1:
	;
	m.G0 = v11 + int32(16)
	return v44
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = m.G0
	v25 = v23 - int32(16)
	m.G0 = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = l1
	v37 = m.Wasi_snapshot_preview1.Sock_recv(m, v22, v25+int32(8), int32(1), int32(0), v25+int32(4), v25+int32(2))
	mBase = m.M
	v39 = v37 & int32(65535)
	if v39 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(1)
	v92 = int32(8)
	v95 = F_setsockopt(m, v87, int32(2147483647), int32(13), v11+v92, v92)
	mBase = m.M
	goto L1
L4:
	;
	m.G0 = v25 + int32(16)
	if v44 != int32(-1) {
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v40 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v39
	v44 = int32(-1)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v44 = v43
	goto L4
L8:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v50 != int32(6) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(4294967296)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v56
	if v53 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v71 = F_poll(m, v11+int32(8), v53)
	mBase = m.M
	if v71 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459080, 0, 4)))
	if v61 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	m.T0[v61].(func(*base.Module))(m)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	goto L10
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(73)
	goto L17
L16:
	;
	goto L17
L17:
	;
	if v53 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	switch v71 + int32(1) {
	case 0:
		goto L1
	case 1:
		goto L22
	default:
		goto L2
	}
L19:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459084, 0, 4)))
	if v79 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	m.T0[v79].(func(*base.Module))(m)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	goto L18
L22:
	;
	goto L3
}
func F_vio_read_buff(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if base.Ui32(v6) < base.Ui32(v7) {
		v9 = v7 - v6
		if base.Ui32(v9) < base.Ui32(l2) {
			v11 = v9
		} else {
			v11 = l2
		}
		if v11 != 0 {
			base.MemoryCopy(m, l1, v6, v11)
		} else {
		}
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v13 + v11
		return v11
	} else {
		if base.Ui32(l2) <= base.Ui32(int32(2047)) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			v21 = F_vio_read(m, l0, v19, int32(16384))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				if base.Ui32(int32(-3)) < base.Ui32(v21-int32(1)) {
					return v21
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					if base.Ui32(v21) <= base.Ui32(l2) {
						v36 = v21
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v21 + v30
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = l2 + v30
						v36 = l2
					}
					if v36 == int32(0) {
						v43 = v36
						return v43
					} else {
						base.MemoryCopy(m, l1, v30, v36)
						return v36
					}
				}
			}
		} else {
			v41 = F_vio_read(m, l0, l1, l2)
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				v43 = v41
				return v43
			}
		}
	}
}
func F_vio_ssl_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	goto L2
L1:
	;
	return v23
L2:
	;
	v12 = F_wolfSSL_write(m, v6, l1, l2)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v23 = int32(-1)
	goto L1
L4:
	;
	return int32(0)
L5:
	;
	if int32(0) <= v12 {
		v23 = v12
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v18 = F_handle_ssl_io_error(m, l0, v12)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if v18 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L3
}
