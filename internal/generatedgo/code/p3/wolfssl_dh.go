package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DH_1536_prime(m *base.Module, l0 int32) int32 {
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
		v37 = F_sp_read_radix(m, v33, int32(15923088), int32(16))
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
				v37 = F_sp_read_radix(m, v33, int32(15923088), int32(16))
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
func F_wolfSSL_DH_768_prime(m *base.Module, l0 int32) int32 {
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
		v37 = F_sp_read_radix(m, v33, int32(15922608), int32(16))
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
				v37 = F_sp_read_radix(m, v33, int32(15922608), int32(16))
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
