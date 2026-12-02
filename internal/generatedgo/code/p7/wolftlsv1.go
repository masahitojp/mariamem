package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfTLSv1_1_client_method_ex(m *base.Module, l0 int32) int32 {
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
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
			v12 = int32(515)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v12)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v12)
			v18 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v18)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wolfTLSv1_1_method(m *base.Module) int32 {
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
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
			v12 = int32(515)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v12)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v12)
			v18 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v18)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
			v22 = int32(3)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v22)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wolfTLSv1_2_server_method(m *base.Module) int32 {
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
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
			v12 = int32(771)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v12)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v12)
			v18 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v18)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
			v22 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v22)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wolfTLSv1_3_client_method(m *base.Module) int32 {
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
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
			v12 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v12)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v12)
			v18 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v18)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wolfTLSv1_3_method_ex(m *base.Module, l0 int32) int32 {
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
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
			v12 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v12)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v12)
			v18 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v18)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
			v22 = int32(3)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v22)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wolfTLSv1_client_method(m *base.Module) int32 {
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
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
			v12 = int32(259)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v12)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v12)
			v18 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v18)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
