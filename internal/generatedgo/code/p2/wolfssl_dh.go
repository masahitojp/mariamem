package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DH_1024_prime(m *base.Module, l0 int32) int32 {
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
		v37 = F_sp_read_radix(m, v33, int32(15920688), int32(16))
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
				v37 = F_sp_read_radix(m, v33, int32(15920688), int32(16))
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
func F_wolfSSL_DH_4096_prime(m *base.Module, l0 int32) int32 {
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
		v37 = F_sp_read_radix(m, v33, int32(15922672), int32(16))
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
				v37 = F_sp_read_radix(m, v33, int32(15922672), int32(16))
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
func F_wolfSSL_DH_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	v5 = F_wolfSSL_Malloc(m, int32(36))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			v9 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4))) = v9
			v11, v11__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v5, int32(16), v11, v11__h)
			base.Simd_p_v128_store(m, v5, v9, v11, v11__h)
			v18 = v5 + int32(32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(1)
			v22 = F_wolfSSL_Malloc(m, int32(6188))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				if v22 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(0)
					F_wolfSSL_Free(m, v5)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4))) = v22
					if v22 == int32(0) {
						v44 = int32(-173)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 6180, 8))) = int64(0)
						v36 = int32(0)
						v39 = F_sp_init_multi(m, v22, v22+int32(2060), v22+int32(4120), v36, v36, v36)
						mBase = m.M
						if v39 != 0 {
							v44 = int32(-125)
						} else {
							v41 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 6184, 4))) = v41
							v44 = v41
						}
					}
					if v44 != 0 {
						F_wolfSSL_Free(m, v22)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(0)
							F_wolfSSL_Free(m, v5)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					} else {
						return v5
					}
				}
			}
		} else {
			return int32(0)
		}
	}
}
func F_wolfSSL_DH_up_ref(m *base.Module, l0 int32) int32 {
	var v6 int32
	_ = v6
	if l0 != 0 {
		v6 = base.AtomicRmwAdd32(m, l0+int32(32), int32(0), int32(1))
	} else {
	}
	return base.B2i32(l0 != int32(0))
}
