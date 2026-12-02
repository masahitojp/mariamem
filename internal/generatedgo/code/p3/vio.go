package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_vio_errno(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	return v3
}
func F_vio_keepalive(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v3
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v11 != int32(3) {
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(1)
		} else {
		}
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = int32(12)
		v22 = F_setsockopt(m, v16, int32(2147483647), v18, v7+v18, int32(4))
		mBase = m.M
		v23 = v22
	} else {
		v23 = v3
	}
	m.G0 = v7 + int32(16)
	return v23
}
func F_vio_socket_connect(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int64
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l3 < int32(0) {
		v34 = v14
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(32)
	return v157
L2:
	;
	v38 = int32(-1)
	v39 = F_connect(m, v34, l1, l2)
	mBase = m.M
	if v39 != v38 {
		v123 = v39
		goto L9
	} else {
		goto L10
	}
L3:
	;
	if v14 < int32(0) {
		v34 = v14
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v21 = v19 | int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v21
	if v21 == v19 {
		v34 = v14
		goto L2
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v21
	v25 = int32(1)
	v29 = F_fcntl(m, v14, int32(4), v12+int32(16))
	mBase = m.M
	switch v29 + v25 {
	case 0:
		goto L7
	case 1:
		goto L6
	default:
		v157 = v25
		goto L1
	}
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v34 = v33
	goto L2
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v19
	v157 = v25
	goto L1
L8:
	;
	v157 = base.B2i32(v148 != int32(0))
	goto L1
L9:
	;
	if l3 < int32(0) {
		goto L36
	} else {
		goto L37
	}
L10:
	;
	v42 = m.G1
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	switch v43 - int32(7) {
	case 0, 19:
		goto L11
	default:
		v148 = v38
		goto L8
	}
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = int64(8589934592)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v48
	if l3 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v63 = F_poll(m, v12+int32(24), l3)
	mBase = m.M
	if v63 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456904, 0, 4)))
	if v53 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	m.T0[v53].(func(*base.Module))(m)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	goto L12
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(73)
	goto L19
L18:
	;
	goto L19
L19:
	;
	if l3 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if v63 != int32(1) {
		v148 = v38
		goto L8
	} else {
		goto L24
	}
L21:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456908, 0, 4)))
	if v71 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	m.T0[v71].(func(*base.Module))(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	goto L20
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(4)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v85 = v12 + int32(20)
	v86 = m.G0
	v88 = v86 - int32(48)
	m.G0 = v88
	v93 = m.Wasix_32v1.Sock_get_opt_size(m, v81, int32(11), v88+int32(8))
	mBase = m.M
	v95 = v93 & int32(65535)
	if v95 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	m.G0 = v88 + int32(48)
	if v113 != 0 {
		v123 = v113
		goto L9
	} else {
		goto L35
	}
L26:
	;
	v96 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v95
	v113 = int32(-1)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4))) = uint32(v99)
	v101 = int32(4)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if base.Ui32(v101) <= base.Ui32(v102) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v105 = v101
	goto L31
L30:
	;
	v105 = v102
	goto L31
L31:
	;
	if v105 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	base.MemoryCopy(m, v12+int32(24), v88+int32(32), v105)
	goto L34
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(4)
	v113 = int32(0)
	goto L25
L35:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v117
	v123 = base.B2i32(v117 != int32(0))
	goto L9
L36:
	;
	v148 = v123
	goto L8
L37:
	;
	goto L38
L38:
	;
	if v123 != 0 {
		v148 = v123
		goto L8
	} else {
		goto L39
	}
L39:
	;
	v128 = int32(0)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v129 < v128 {
		v148 = v128
		goto L8
	} else {
		goto L40
	}
L40:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v134 = v132 & int32(-5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v134
	if v134 == v132 {
		v148 = v128
		goto L8
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v134
	v138 = int32(1)
	v140 = F_fcntl(m, v129, int32(4), v12)
	mBase = m.M
	switch v140 + v138 {
	case 0:
		goto L42
	case 1:
		v148 = v140
		goto L8
	default:
		v157 = v138
		goto L1
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v132
	v157 = v138
	goto L1
}
func F_vio_ssl_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v12 = F_wolfSSL_read(m, v6, l1, l2)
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
func F_vio_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = m.G1
	goto L2
L1:
	;
	m.G0 = v11 + int32(16)
	return v46
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = m.G0
	v25 = v23 - int32(16)
	m.G0 = v25
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(1)
	v94 = int32(8)
	v97 = F_setsockopt(m, v89, int32(2147483647), int32(13), v11+v94, v94)
	mBase = m.M
	goto L1
L4:
	;
	m.G0 = v25 + int32(16)
	if v46 != int32(-1) {
		goto L1
	} else {
		goto L11
	}
L5:
	;
	v29 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(28)
	v46 = int32(-1)
	goto L4
L6:
	;
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = l1
	v40 = F___wasi_sock_send(m, v22, v25+int32(8), int32(1), v25+int32(4))
	mBase = m.M
	if v40 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v41 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v40
	v46 = int32(-1)
	goto L4
L9:
	;
	goto L10
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v46 = v44
	goto L4
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v52 != int32(6) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(8589934592)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v58
	if v55 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v73 = F_poll(m, v11+int32(8), v55)
	mBase = m.M
	if v73 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456904, 0, 4)))
	if v63 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	m.T0[v63].(func(*base.Module))(m)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	goto L13
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(73)
	goto L20
L19:
	;
	goto L20
L20:
	;
	if v55 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	switch v73 + int32(1) {
	case 0:
		goto L1
	case 1:
		goto L25
	default:
		goto L2
	}
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456908, 0, 4)))
	if v81 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	m.T0[v81].(func(*base.Module))(m)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	goto L21
L25:
	;
	goto L3
}
