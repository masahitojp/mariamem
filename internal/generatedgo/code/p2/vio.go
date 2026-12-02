package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_vio_blocking(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(base.B2i32(v12&int32(4) == v4))
	if v11 < v4 {
		v38 = v4
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if l1 != 0 {
			v26 = int32(0)
		} else {
			v26 = int32(4)
		}
		v27 = v21&int32(-5) | v26
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v27
		if v27 == v21 {
			v38 = v4
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v27
			v32 = F_fcntl(m, v11, int32(4), v9)
			mBase = m.M
			if v32 != int32(-1) {
				v38 = v32
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v21
				v38 = int32(-1)
			}
		}
	}
	m.G0 = v9 + int32(16)
	return v38
}
func F_vio_is_connected(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v106 int32
	_ = v106
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(4294967296)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v15
	v21 = F_poll(m, v11+int32(8), v2)
	mBase = m.M
	if v21 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v152
L2:
	;
	v24 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(73)
	v152 = int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v27 = m.G1
	goto L6
L5:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v136 != 0 {
		goto L26
	} else {
		goto L27
	}
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v11 + int32(8)
	v40 = m.G0
	v42 = v40 - int32(176)
	m.G0 = v42
	v45 = v42 + int32(80)
	base.MemoryFill(m, v45, int32(0), int32(96))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 96, 4))) = v36
	v50 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 1))) = uint8(v50)
	v59 = F___wasi_poll_oneoff(m, v45, v42+int32(16), int32(2), v42+int32(12))
	mBase = m.M
	if v59 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v152 = int32(0)
	goto L1
L8:
	;
	m.G0 = v42 + int32(176)
	if int32(0) <= v126 {
		goto L5
	} else {
		goto L24
	}
L9:
	;
	v126 = int32(-1)
	goto L8
L10:
	;
	v60 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v59
	goto L9
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v11 + int32(4)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
	if v66 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v106 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v106
	v126 = v106
	goto L8
L14:
	;
	v74 = v42 + int32(32)
	v76 = v66
	goto L15
L15:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74-int32(8))), 0, 2))))
	if v81 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = uint32(v95)
	v126 = int32(0)
	goto L8
L17:
	;
	v82 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v81
	goto L9
L18:
	;
	goto L19
L19:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74-int32(6))), 0, 1))))
	if v86 != int32(1) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v92 = v76 - int32(1)
	if v92 == int32(0) {
		goto L13
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	goto L16
L23:
	;
	v74 = v74 + int32(32)
	v76 = v92
	goto L15
L24:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v132 == int32(27) {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	goto L7
L26:
	;
	v152 = int32(1)
	goto L1
L27:
	;
	goto L28
L28:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v138 != int32(4) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v152 = int32(0)
	goto L1
L30:
	;
	goto L31
L31:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	if v142 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v152 = base.B2i32(v147 != int32(0))
	goto L1
L33:
	;
	v147 = int32(0)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 316, 4)))
	v147 = v146
	goto L32
}
func F_vio_socket_timeout(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v12 < v4 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v18 = int32(base.Ui32(v15) >> (uint(int32(31)) % 32))
	} else {
		v18 = v4
	}
	if v18 == l2 {
		v41 = v4
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v20 < int32(0) {
			v41 = v4
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v18 != 0 {
				v28 = int32(0)
			} else {
				v28 = int32(4)
			}
			v29 = v23&int32(-5) | v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v29
			if v29 == v23 {
				v41 = v4
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v29
				v34 = F_fcntl(m, v20, int32(4), v9)
				mBase = m.M
				if v34 != int32(-1) {
					v41 = v34
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v23
					v41 = int32(-1)
				}
			}
		}
	}
	m.G0 = v9 + int32(16)
	return v41
}
func F_vio_ssl_close(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	if v3 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 808, 4))) = v5 | int32(256)
		v9 = F_wolfSSL_shutdown(m, v3)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			if v14 != 0 {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = int64(12884901888)
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16017568, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v19
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16017576, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v22
				v25 = F___wrap_close(m, v17)
				mBase = m.M
				if v25 != 0 {
					v29 = int32(-1)
				} else {
					v29 = int32(0)
				}
			} else {
				v29 = int32(0)
			}
			return v29
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		if v14 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = int64(12884901888)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16017568, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v19
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16017576, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v22
			v25 = F___wrap_close(m, v17)
			mBase = m.M
			if v25 != 0 {
				v29 = int32(-1)
			} else {
				v29 = int32(0)
			}
		} else {
			v29 = int32(0)
		}
		return v29
	}
}
