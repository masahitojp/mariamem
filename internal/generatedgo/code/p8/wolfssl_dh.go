package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DH_2048_prime(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	if l0 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v32 = l0
		v33 = v4
		v34 = int32(0)
		v37 = F_sp_read_radix(m, v33, int32(15921360), int32(16))
		mBase = m.M
		if v34 == int32(0) {
			if v37 == int32(0) {
				v51 = v32
			} else {
				v51 = int32(0)
			}
			return v51
		} else {
			if v37 == int32(0) {
				if v37 == int32(0) {
					v51 = v32
				} else {
					v51 = int32(0)
				}
				return v51
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
				F_wolfSSL_Free(m, v34)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v51 = int32(0)
					return v51
				}
			}
		}
	} else {
		v7 = F_wolfSSL_Malloc(m, int32(2068))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				v51 = int32(0)
				return v51
			} else {
				v13 = int32(0)
				base.MemoryFill(m, v7, v13, int32(2068))
				v17 = v7 + int32(8)
				if v17 == v13 {
				} else {
					v21 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v21)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v21
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v21)
					v27 = int32(513)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))) = uint16(v27)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v17
				v32 = v7
				v33 = v17
				v34 = v7
				v37 = F_sp_read_radix(m, v33, int32(15921360), int32(16))
				mBase = m.M
				if v34 == int32(0) {
					if v37 == int32(0) {
						v51 = v32
					} else {
						v51 = int32(0)
					}
					return v51
				} else {
					if v37 == int32(0) {
						if v37 == int32(0) {
							v51 = v32
						} else {
							v51 = int32(0)
						}
						return v51
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
						F_wolfSSL_Free(m, v34)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							v51 = int32(0)
							return v51
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_DH_LoadDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v4
	if l0 == v4 {
		v72 = int32(-1)
		m.G0 = v8 + int32(16)
		return v72
	} else {
		if l2 <= int32(0) {
			v72 = int32(-1)
			m.G0 = v8 + int32(16)
			return v72
		} else {
			if l1 == int32(0) {
				v72 = int32(-1)
				m.G0 = v8 + int32(16)
				return v72
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v18 == int32(0) {
					v72 = int32(-1)
					m.G0 = v8 + int32(16)
					return v72
				} else {
					v22 = v8 + int32(12)
					v25 = m.G0
					v27 = v25 - int32(112)
					m.G0 = v27
					v29 = int32(-173)
					if l1 == int32(0) {
						v51 = v29
					} else {
						if v22 == int32(0) {
							v51 = v29
						} else {
							if v18 == int32(0) {
								v51 = v29
							} else {
								base.MemoryFill(m, v27, int32(0), int32(112))
								v39 = int32(8)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 1))) = uint8(v39)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 1))) = uint8(v39)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4))) = v18
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4))) = v18 + int32(2060)
								v50 = F_GetASN_Items(m, int32(15938576), v27, int32(4), int32(1), l1, v22, l2)
								mBase = m.M
								v51 = v50
							}
						}
					}
					m.G0 = v27 + int32(112)
					if v51 != 0 {
						v72 = int32(-1)
						m.G0 = v8 + int32(16)
						return v72
					} else {
						v56 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v56)
						v60 = F_SetDhExternal_ex(m, l0, int32(29))
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							if v60 == int32(1) {
								v72 = v56
							} else {
								v72 = int32(-1)
							}
							m.G0 = v8 + int32(16)
							return v72
						}
					}
				}
			}
		}
	}
}
