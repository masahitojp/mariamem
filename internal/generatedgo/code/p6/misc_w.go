package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F___wasm_init_memory(m *base.Module) {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	v2 = int32(0)
	v5 = base.AtomicRmwCmpxchg32(m, int32(27752752), v2, v2, int32(1))
	switch v5 {
	case 0:
		v7 = int32(0)
		base.MemoryInit(m, 0, int32(8388608), v7, int32(9739954))
		base.MemoryInit(m, 1, int32(18128576), v7, int32(643068))
		v14 = int32(18771648)
		m.G1 = v14
		base.MemoryInit(m, 2, v14, v7, int32(489))
		base.MemoryFill(m, int32(18772160), v7, int32(8980592))
		v24 = int32(27752752)
		v25 = int32(2)
		atomic.StoreUint32((*uint32)(unsafe.Add(m.M, base.AtomicEA(m, v24, int32(0), 4))), uint32(v25))
		v31 = base.AtomicNotify(m, v24, v7, int32(-1))
	case 1:
		v36 = base.AtomicWait32(m, int32(27752752), int32(0), int32(1), int64(-1))
	default:
	}
	base.DataDrop(m, 0)
	base.DataDrop(m, 1)
	return
}
func F___wasm_sigaction(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	switch l1 {
	case 0:
		v12 = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = int64(268435456)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v12
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773540, 0, 4)))
		if v19 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773540, 0, 4))) = int32(8)
		} else {
		}
		v26 = v8 + int32(12)
		v27 = int32(0)
		v29 = m.G0
		v31 = v29 - int32(16)
		m.G0 = v31
		if base.B2i32(base.Ui32(int32(-65)) < base.Ui32(l0-int32(65)))&base.B2i32(base.Ui32(int32(3)) <= base.Ui32(l0-int32(32))) == v27 {
			v44 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(28)
			v60 = int32(-1)
		} else {
			if l0 != int32(6) {
				v50 = F___libc_sigaction(m, l0, v26, v27)
				mBase = m.M
				v60 = v50
			} else {
				F___block_all_sigs(m)
				mBase = m.M
				v52 = int32(18772204)
				F___lock(m, v52)
				mBase = m.M
				v55 = F___libc_sigaction(m, int32(6), v26, v27)
				mBase = m.M
				F___unlock(m, v52)
				mBase = m.M
				F___wasi_callback_signal(m, int32(8578681))
				mBase = m.M
				v60 = v55
			}
		}
		m.G0 = v31 + int32(16)
		v66 = v60 >> (uint(int32(31)) % 32)
	case 1:
		v12 = int32(9)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = int64(268435456)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v12
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773540, 0, 4)))
		if v19 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773540, 0, 4))) = int32(8)
		} else {
		}
		v26 = v8 + int32(12)
		v27 = int32(0)
		v29 = m.G0
		v31 = v29 - int32(16)
		m.G0 = v31
		if base.B2i32(base.Ui32(int32(-65)) < base.Ui32(l0-int32(65)))&base.B2i32(base.Ui32(int32(3)) <= base.Ui32(l0-int32(32))) == v27 {
			v44 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(28)
			v60 = int32(-1)
		} else {
			if l0 != int32(6) {
				v50 = F___libc_sigaction(m, l0, v26, v27)
				mBase = m.M
				v60 = v50
			} else {
				F___block_all_sigs(m)
				mBase = m.M
				v52 = int32(18772204)
				F___lock(m, v52)
				mBase = m.M
				v55 = F___libc_sigaction(m, int32(6), v26, v27)
				mBase = m.M
				F___unlock(m, v52)
				mBase = m.M
				F___wasi_callback_signal(m, int32(8578681))
				mBase = m.M
				v60 = v55
			}
		}
		m.G0 = v31 + int32(16)
		v66 = v60 >> (uint(int32(31)) % 32)
	default:
		v66 = int32(-1)
	}
	m.G0 = v8 + int32(32)
	return v66
}
func F_wcslen(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v5 = int32(0)
	for {
		v9 = v5 + int32(4)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v5)), 0, 4)))
		if v10 != 0 {
			v5 = v9
			continue
		} else {
			break
		}
		break
	}
	return (v9 - int32(4)) >> (uint(int32(2)) % 32)
}
func F_wctob(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	if base.Ui32(int32(128)) <= base.Ui32(l0) {
		v4 = int32(-1)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772168, 0, 4)))
		if v9 != 0 {
			v10 = v4
		} else {
			v10 = l0 & int32(255)
		}
		if l0&int32(-128) != int32(57216) {
			v15 = v4
		} else {
			v15 = v10
		}
		v16 = v15
	} else {
		v16 = l0
	}
	return v16
}
func F_wolfSSLv23_method(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v14 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(14))), 0, 2))) = uint16(v14)
			v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v16)
			v20 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v20)
			v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v22)
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 3, 1))) = uint8(v24)
			v26 = int32(3)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v26)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wolfSSLv23_server_method_ex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v14 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(14))), 0, 2))) = uint16(v14)
			v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v16)
			v20 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v20)
			v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v22)
			v24 = int32(256)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v24)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wsrep_thd_query(m *base.Module, l0 int32) int32 {
	return int32(8761110)
}
