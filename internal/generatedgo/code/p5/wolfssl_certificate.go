package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_use_certificate_chain_file_format(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	v7 = m.G0
	v9 = v7 - int32(1040)
	m.G0 = v9
	if l0 == int32(0) {
		v53 = int32(-173)
		m.G0 = v9 + int32(1040)
		return v53
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
		v23 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v23 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				v44 = v27
				v45 = int32(0)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				if v46 == int32(0) {
					v53 = v45
					m.G0 = v9 + int32(1040)
					return v53
				} else {
					if v44 == int32(0) {
						v53 = v45
						m.G0 = v9 + int32(1040)
						return v53
					} else {
						F_wolfSSL_Free(m, v44)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = v45
							m.G0 = v9 + int32(1040)
							return v53
						}
					}
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				v31 = int32(0)
				v33 = int32(1)
				v40 = F_ProcessBuffer(m, v15, v29, v30, l2, v31, l0, v31, v33, int32(base.Ui32(v14^int32(-1))>>(uint(int32(11))%32))&v33, v9)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					v44 = v29
					v45 = base.B2i32(v40 == int32(1))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					if v46 == int32(0) {
						v53 = v45
						m.G0 = v9 + int32(1040)
						return v53
					} else {
						if v44 == int32(0) {
							v53 = v45
							m.G0 = v9 + int32(1040)
							return v53
						} else {
							F_wolfSSL_Free(m, v44)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = v45
								m.G0 = v9 + int32(1040)
								return v53
							}
						}
					}
				}
			}
		}
	}
}
