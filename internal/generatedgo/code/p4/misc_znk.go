package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNK10Eq_creator6createEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(448))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16360184)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16361128)
			v51 = v44 | v43
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v51)
			v53 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 8))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v21 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(18767492)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 2))) = uint16(v24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 8))) = v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 309, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v21 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4))) = v24
			v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			v87 = v85 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))) != 0 {
				v92 = int32(-1)
			} else {
				v92 = base.I32_wrap_i64(v87)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v92
			v94 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 308, 1))) = uint8(v94)
			v96 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4))) = v94
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 412, 2))) = uint16(v94)
			v102, v102__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(396), v102, v102__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 416, 4))) = v96
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 436, 2))) = uint16(v94)
			base.Simd_p_v128_store(m, v21, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 440, 4))) = int32(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16228340)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16227428)
		} else {
		}
		return v11
	}
}
func F__ZNK10Gt_creator11create_swapEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(440))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l3
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16360184)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16361128)
			v51 = v43 | v44
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v51)
			v53 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 8))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v21 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(18767492)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 2))) = uint16(v24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 8))) = v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 309, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v21 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4))) = v24
			v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			v87 = v85 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))) != 0 {
				v92 = int32(-1)
			} else {
				v92 = base.I32_wrap_i64(v87)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v92
			v94 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 308, 1))) = uint8(v94)
			v96 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4))) = v94
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 412, 2))) = uint16(v94)
			v102, v102__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(396), v102, v102__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 416, 4))) = v96
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 436, 2))) = uint16(v94)
			base.Simd_p_v128_store(m, v21, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16233144)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16232232)
		} else {
		}
		return v11
	}
}
func F__ZNK10recv_sys_t21parse_store_if_existsEj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	v2 = int32(0)
	v5 = m.G0
	v6 = F__ZN11fil_space_t3getEj(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 64, 4)))
			if v10 != 0 {
				v13 = base.AtomicRmwSub32(m, v6, int32(92), int32(1))
				v63 = int32(1)
				return v63
			} else {
				v15 = F___pthread_mutex_lock(m, int32(18739396))
				mBase = m.M
				F__ZN11fil_space_t10read_page0EPKhb(m, v6)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v19 = F___pthread_mutex_unlock(m, int32(18739396))
					mBase = m.M
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 64, 4)))
					v52 = base.AtomicRmwSub32(m, v6, int32(92), int32(1))
					if v49 == int32(0) {
						v63 = v2
					} else {
						v63 = int32(1)
					}
					return v63
				}
			}
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616644, 0, 4)))
			if v27 == int32(0) {
				v63 = v2
			} else {
				v32 = v27
				v33 = int32(27616644)
				for {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
					v36 = base.B2i32(base.Ui32(v35) < base.Ui32(l0))
					if base.Ui32(v35) < base.Ui32(l0) {
						v37 = v33
					} else {
						v37 = v32
					}
					if base.Ui32(v35) < base.Ui32(l0) {
						v40 = int32(4)
					} else {
						v40 = int32(0)
					}
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v40)), 0, 4)))
					if v42 != 0 {
						v32 = v42
						v33 = v37
						continue
					} else {
						break
					}
					break
				}
				v43 = int32(0)
				if v37 == int32(27616644) {
					v63 = v43
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
					if base.Ui32(l0) < base.Ui32(v46) {
						v63 = v43
					} else {
						v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 1))))
						if v48 != 0 {
							v63 = v43
						} else {
							v63 = int32(1)
						}
					}
				}
			}
			return v63
		}
	}
}
func F__ZNK11Sys_var_bit16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(27400680))), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 1))) = uint8(base.B2i32(v4 == base.B2i32(v5&v9 == int64(0))))
	return l1 + int32(10536)
}
func F__ZNK11fil_space_t13physical_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v3&int32(16) != 0 {
		v9 = v3&int32(15) - int32(3)
		if base.Ui32(v9) < base.Ui32(int32(5)) {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9<<(uint(int32(2))%32))), 16874144, 4)))
			v15 = v14
		} else {
			v15 = int32(0)
		}
		return v15
	} else {
		v21 = int32(base.Ui32(v3)>>(uint(int32(1))%32)) & int32(7)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		if v21 != 0 {
			v25 = int32(512) << (uint(v21) % 32)
		} else {
			v25 = v24
		}
		return v25
	}
}
func F__ZNK11purge_sys_t12is_purgeableEy(m *base.Module, l0 int64) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int64
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	goto L1
L1:
	;
	v9 = int32(27584832)
	goto L7
L2:
	;
	if v30 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L2
L5:
	;
	v30 = v28
	goto L4
L6:
	;
	v28 = int32(10)
	goto L5
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584832, 0, 4)))
	switch v16&int32(2147483647) - int32(2147483646) {
	case 0:
		v28 = int32(6)
		goto L5
	case 1:
		goto L6
	default:
		goto L9
	}
L8:
	;
	v30 = int32(0)
	goto L4
L9:
	;
	v24 = base.AtomicRmwCmpxchg32(m, v9, int32(0), v16, v16+int32(1))
	if v24 != v16 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27584832))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27584864, 0, 8)))
	if base.Ui64(v40) <= base.Ui64(l0) {
		v81 = int32(0)
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return int32(0)
L15:
	;
	goto L13
L16:
	;
	goto L32
L17:
	;
	v42 = int32(1)
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27584872, 0, 8)))
	if base.Ui64(l0) < base.Ui64(v44) {
		v81 = v42
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584880, 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584884, 0, 4)))
	if v47 == v49 {
		v81 = v42
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v55 = v47
	v56 = (v49 - v47) >> (uint(int32(3)) % 32)
	goto L20
L20:
	;
	v62 = int32(base.Ui32(v56) >> (uint(int32(1)) % 32))
	v65 = v55 + v62<<(uint(int32(3))%32)
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8)))
	v69 = base.B2i32(base.Ui64(v68) < base.Ui64(l0))
	if base.Ui64(v68) < base.Ui64(l0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v70 == v49 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v70 = v65 + int32(8)
	goto L24
L23:
	;
	v70 = v55
	goto L24
L24:
	;
	if base.Ui64(v68) < base.Ui64(l0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v74 = v56 + (v62 ^ int32(-1))
	goto L27
L26:
	;
	v74 = v62
	goto L27
L27:
	;
	if v74 != 0 {
		v55 = v70
		v56 = v74
		goto L20
	} else {
		goto L28
	}
L28:
	;
	goto L21
L29:
	;
	v81 = int32(1)
	goto L16
L30:
	;
	goto L31
L31:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
	v81 = base.B2i32(base.Ui64(l0) < base.Ui64(v77))
	goto L16
L32:
	;
	v86 = int32(27584832)
	goto L36
L33:
	;
	return v81
L35:
	;
	goto L33
L36:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584832, 4, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584832, 0, 4)))
	v98 = int32(1)
	v102 = v97 & int32(2147483647)
	if v102 != v98 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v109 != 0 {
		goto L45
	} else {
		goto L46
	}
L38:
	;
	v105 = v97 - v98
	goto L40
L39:
	;
	v105 = int32(0)
	goto L40
L40:
	;
	if v102 != int32(2147483647) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v109 = v105
	goto L43
L42:
	;
	v109 = int32(0)
	goto L43
L43:
	;
	v111 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v97, v109)
	if v111 != v97 {
		goto L36
	} else {
		goto L44
	}
L44:
	;
	goto L37
L45:
	;
	goto L35
L46:
	;
	v113 = int32(0)
	if base.B2i32(v96 == v113)&base.B2i32(v113 <= v97) != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	F___wasilibc_futex_wake_wasix(m, v86, v102)
	mBase = m.M
	goto L45
}
func F__ZNK12Sys_var_have16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(27400680))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7<<(uint(int32(2))%32))), 18544848, 4)))
	return v10
}
func F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v159 int64
	_ = v159
	var v162 int64
	_ = v162
	var v164 int64
	_ = v164
	var v166 int64
	_ = v166
	var v168 int64
	_ = v168
	var v189 int64
	_ = v189
	var v193 int64
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v225 int32
	_ = v225
	v7 = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v16 == v17 {
		v225 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v225
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v20 = int32(8)
	v22 = int32(16777212)
	v24 = v16 + int32(base.Ui32(v19)>>(uint(v20)%32))&v22
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = int32(1023)
	v28 = int32(2)
	v30 = v25 + v19&v26<<(uint(v28)%32)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v32 = v31 + v19
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(base.Ui32(v32)>>(uint(v20)%32))&v22)), 0, 4)))
	v43 = v38 + v32&v26<<(uint(v28)%32)
	if v30 == v43 {
		v225 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v46 = int64(base.Ui64(l1) >> (uint(int64(32)) % 64))
	v48 = base.I32_wrap_i64(l1)
	v57 = v30
	v59 = v24
	goto L4
L4:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v71 = int32(8)
	if int32(base.Ui32((v65^base.I32_rotr(v65, int32(16)))&int32(-16711936))>>(uint(v71)%32))^base.I32_rotr(v65, v71) != v48 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v225 = int32(0)
	goto L1
L6:
	;
	v206 = v57 + int32(4)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if v206-v207 == int32(4096) {
		goto L42
	} else {
		goto L43
	}
L7:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 34, 4)))
	v83 = int32(8)
	if int32(base.Ui32((v77^base.I32_rotr(v77, int32(16)))&int32(-16711936))>>(uint(v83)%32))^base.I32_rotr(v77, v83) != base.I32_wrap_i64(v46) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 8)))
	if v48 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v155 = int64(56)
	v157 = int64(65280)
	v159 = int64(40)
	v162 = int64(16711680)
	v164 = int64(24)
	v166 = int64(4278190080)
	v168 = int64(8)
	v189 = v89<<(uint(v155)%64) | v89&v157<<(uint(v159)%64) | (v89&v162<<(uint(v164)%64) | v89&v166<<(uint(v168)%64)) | (int64(base.Ui64(v89)>>(uint(v168)%64))&v166 | int64(base.Ui64(v89)>>(uint(v164)%64))&v162 | (int64(base.Ui64(v89)>>(uint(v159)%64))&v157 | int64(base.Ui64(v89)>>(uint(v155)%64))))
	if base.Ui64(l2) < base.Ui64(v189) {
		goto L36
	} else {
		goto L37
	}
L10:
	;
	if v89 == int64(0) {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 54, 4)))
	v93 = int32(16)
	v98 = int32(8)
	v102 = int32(base.Ui32((v92^base.I32_rotr(v92, v93))&int32(-16711936))>>(uint(v98)%32)) ^ base.I32_rotr(v92, v98)
	if v102&v93 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if base.Ui32(int32(223)) < base.Ui32(v102) {
		goto L6
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	if v92 == int32(0) {
		goto L9
	} else {
		goto L17
	}
L15:
	;
	if base.Ui32(v102&int32(15)-int32(3)) < base.Ui32(int32(5)) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L6
L17:
	;
	if v102&int32(-67584) != 0 {
		goto L6
	} else {
		goto L18
	}
L18:
	;
	v118 = v102 & int32(33)
	if v118 == int32(32) {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v124 = int32(base.Ui32(v102)>>(uint(int32(6))%32)) & int32(15)
	if int32(1)<<(uint(v124)%32)&int32(38) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v132 = base.B2i32(base.Ui32(v124) <= base.Ui32(int32(5)))
	goto L22
L21:
	;
	v132 = int32(0)
	goto L22
L22:
	;
	if v132 != 0 {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	if v102&int32(512) != 0 {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	v138 = int32(base.Ui32(v102)>>(uint(int32(1))%32)) & int32(7)
	if v138 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v118 != int32(33) {
		goto L6
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if v46 == int64(0) {
		goto L9
	} else {
		goto L33
	}
L28:
	;
	if v124 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v142 = v124
	goto L31
L30:
	;
	v142 = int32(5)
	goto L31
L31:
	;
	if base.Ui32(v142) < base.Ui32(v138) {
		goto L6
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	if v124 == int32(0) {
		goto L9
	} else {
		goto L34
	}
L34:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v149 == int32(16384) {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	goto L9
L36:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 8))) = int64(0)
	goto L6
L37:
	;
	v193 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	if base.Ui64(v189) < base.Ui64(v193) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v195 = F__ZNK12recv_dblwr_t13validate_pageE9page_id_tyPK11fil_space_tPKhPh(m, l1, l2, l3, v64, l4)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	return int32(0)
L40:
	;
	if v195 != 0 {
		v225 = v64
		goto L1
	} else {
		goto L41
	}
L41:
	;
	goto L36
L42:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	v214 = v211
	v215 = v59 + int32(4)
	goto L44
L43:
	;
	v214 = v206
	v215 = v59
	goto L44
L44:
	;
	if v214 != v43 {
		v57 = v214
		v59 = v215
		goto L4
	} else {
		goto L45
	}
L45:
	;
	goto L5
}
func F__ZNK12sp_instr_set10is_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	return base.B2i32(v2 == int32(0))
}
func F__ZNK13Key_part_spec25check_key_length_for_blobEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v8 == int32(0) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v11
		F_my_error(m, int32(1170), int32(0), v6)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			m.G0 = v6 + int32(16)
			return base.B2i32(v8 == int32(0))
		}
	} else {
		m.G0 = v6 + int32(16)
		return base.B2i32(v8 == int32(0))
	}
}
func F__ZNK13Schema_oracle21make_item_func_substrEP3THDRK21Lex_substring_spec_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int64
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125, v125__h uint64
	_, _ = v125, v125__h
	var v128 int32
	_ = v128
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v10 != 0 {
		v12 = F_alloc_root(m, v9, int32(152))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v12 == int32(0) {
				return int32(0)
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v70 = F__ZN4ItemC2EP3THD(m, v12, l1)
				mBase = m.M
				v71 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 96, 4))) = v71
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 4))) = v71
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16277044)
				v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 68, 2))))
				v79 = v77 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 68, 2))) = uint16(v79)
				v82 = F_thd_alloc(m, l1, int32(12))
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					v84 = int32(m.ExcTag)
					v85 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v88 = F__ZN16Item_basic_valueD2Ev(m, v70)
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
					} else {
						{
							m.ExcTag = uint32(v84)
							m.ExcVals[0] = uint64(v85)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4))) = v82
					if v82 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 96, 4))) = int32(3)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v69
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v68
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4))) = v67
					} else {
					}
					v99 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 112, 1))) = uint8(v99)
					v101 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 104, 8))) = v101
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 120, 8))) = v101
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16360184)
					v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 70, 2))))
					v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
					v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 70, 2))))
					v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 70, 2))))
					v113 = v107 | (v108 | (v109 | v110))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 70, 2))) = uint16(v113)
					v117 = v70
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4))) = int32(18519724)
					v123 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 2))) = uint16(v123)
					v125, v125__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v117, int32(132), v125, v125__h)
					v128 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 148, 2))) = uint16(v128)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(16350160)
					return v117
				}
			}
		}
	} else {
		v23 = F_alloc_root(m, v9, int32(152))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v23 == int32(0) {
				return int32(0)
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v37 = F__ZN4ItemC2EP3THD(m, v23, l1)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = int32(0)
				v42 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 1))) = uint8(v42)
				v44 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 104, 8))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 88, 4))) = v35
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 120, 8))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4))) = v37 + int32(88)
				v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 2))))
				v57 = v55 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 2))) = uint16(v57)
				v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 70, 2))))
				v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 70, 2))))
				v61 = v59 | v60
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 70, 2))) = uint16(v61)
				v117 = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4))) = int32(18519724)
				v123 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 2))) = uint16(v123)
				v125, v125__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v117, int32(132), v125, v125__h)
				v128 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 148, 2))) = uint16(v128)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(16350160)
				return v117
			}
		}
	}
}
func F__ZNK13Vers_type_trx16check_sys_fieldsERK25st_mysql_const_lex_stringPK17Column_definitionS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v56 int64
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v11 == int32(18767648) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v9 + int32(48)
	return v104
L2:
	;
	v104 = int32(1)
	goto L1
L3:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 756, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L11
	} else {
		goto L15
	}
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8792913)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v26
	F_my_error(m, int32(4110), int32(0), v9)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 1))))
	if v18&int32(32) == int32(0) {
		goto L4
	} else {
		goto L9
	}
L6:
	;
	if v11 == int32(18767576) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v11 != int32(18767636) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	if v23 == int64(20) {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	goto L4
L11:
	;
	return int32(0)
L12:
	;
	goto L2
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v72 == int32(18767648) {
		goto L24
	} else {
		goto L25
	}
L14:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(8792913)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v60
	F_my_error(m, int32(4110), int32(0), v9+int32(16))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L11
	} else {
		goto L23
	}
L15:
	;
	if v41 != l0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v44 == int32(18767648) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 68, 1))))
	if v51&int32(32) == int32(0) {
		goto L14
	} else {
		goto L21
	}
L18:
	;
	if v44 == int32(18767576) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if v44 != int32(18767636) {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	if v56 == int64(20) {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	goto L14
L23:
	;
	goto L2
L24:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4)))
	if v93 != 0 {
		v104 = int32(0)
		goto L1
	} else {
		goto L29
	}
L25:
	;
	if v72 == int32(18767576) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	if v72 == int32(18767636) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = int32(8889246)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v79
	F_my_error(m, int32(4110), int32(0), v9+int32(32))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L11
	} else {
		goto L28
	}
L28:
	;
	goto L2
L29:
	;
	v95 = int32(0)
	F_my_error(m, int32(4133), v95, v95)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	goto L2
}
func F__ZNK13ha_json_table10table_typeEv(m *base.Module, l0 int32) int32 {
	return int32(8550714)
}
func F__ZNK13ha_json_table11table_flagsEv(m *base.Module, l0 int32) int64 {
	return int64(4299161769)
}
func F__ZNK14ErrConvStringQ11lex_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	v6 = l1 + int32(4)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 516, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 4)))
	v13 = F__Z8err_convPcjPKcjPK15charset_info_st(m, l1+int32(5), int32(510), v10, v11, v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v18 = int32(39)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v13+int32(1))), 0, 1))) = uint8(v18)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v18)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v6
		v24 = v13 + int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v24
		v27 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v6)), 0, 1))) = uint8(v27)
		return
	}
}
func F__ZNK14Gtid_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	return base.B2i32(v2 != int64(0))
}
func F__ZNK14dict_foreign_t16affects_fulltextEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	v2 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v8 == v9 {
		v132 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v132
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 340, 4)))
	if v11 == int32(0) {
		v132 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	if v14&int32(1023) == int32(0) {
		v132 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(8))), 0, 4)))
	if v22 == int32(0) {
		v132 = v2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v26 = v2
	v28 = v14
	v29 = v2
	goto L6
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 340, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v36 = v34 + int32(8)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v37 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v132 = v125
	goto L1
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(40))), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v29*int32(12))), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	v48 = v46 & int32(1023)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v53 = base.B2i32(v49&int32(8192) != int32(0))
	v55 = v26
	goto L11
L9:
	;
	v121 = v28
	goto L10
L10:
	;
	v125 = int32(0)
	v127 = v29 + int32(1)
	if base.Ui32(v127) < base.Ui32(v121&int32(1023)) {
		v26 = v125
		v28 = v121
		v29 = v127
		goto L6
	} else {
		goto L33
	}
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v62*v55)), 0, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 1))))
	if v68&int32(64) != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	v121 = v117
	goto L10
L13:
	;
	if v110 != 0 {
		goto L29
	} else {
		goto L30
	}
L14:
	;
	v110 = v53 ^ int32(1)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	if v49&int32(8192) != int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 32, 4)))
	v85 = v83 & int32(1023)
	if v85 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 4)))
	v82 = v74 + v48<<(uint(int32(5))%32)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 52, 4)))
	v82 = v78 + v48*int32(20)
	goto L17
L21:
	;
	v110 = int32(0)
	goto L13
L22:
	;
	goto L23
L23:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 4)))
	v92 = v91
	v93 = v85 - int32(1)
	goto L24
L24:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v98 = base.B2i32(v82 == v97)
	if v82 == v97 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v110 = v98
	goto L13
L26:
	;
	goto L25
L27:
	;
	if v93 != 0 {
		v92 = v92 + int32(12)
		v93 = v93 - int32(1)
		goto L24
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	return int32(1)
L30:
	;
	goto L31
L31:
	;
	v114 = v55 + int32(1)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if base.Ui32(v114) < base.Ui32(v115) {
		v55 = v114
		goto L11
	} else {
		goto L32
	}
L32:
	;
	goto L12
L33:
	;
	goto L7
}
func F__ZNK14user_var_entry7val_strEPbP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 float64
	_ = v23
	var v24 int32
	_ = v24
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v9 = base.B2i32(v7 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v9)
	if v7 == int32(0) {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			switch v18 {
			case 0:
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v128
				v133 = F__ZN13Binary_string4copyEPKcm(m, l2+int32(4), v127, v126)
				mBase = m.M
				v134 = m.ExcPending
				if v134 != 0 {
					return int32(0)
				} else {
					if v133 != 0 {
						v135 = int32(0)
					} else {
						v135 = l2
					}
					v137 = v135
					return v137
				}
			case 1:
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v23 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v26 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l2, v23, l3, v24, int32(1))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					return l2
				}
			case 2:
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
				v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v29)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
					if v32&int32(32) == int32(0) {
						v42 = F__ZN6String7set_intExbPK15charset_info_st(m, l2, v36, int32(0), v34)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							return l2
						}
					} else {
						v46 = F__ZN6String7set_intExbPK15charset_info_st(m, l2, v36, int32(1), v34)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							return l2
						}
					}
				}
			default:
				v137 = l2
				return v137
			case 4:
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v51 = m.G0
				v53 = v51 - int32(112)
				m.G0 = v53
				v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 13, 1))))
				if v55&int32(32) == int32(0) {
					v60 = int32(0)
					v63 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, v49, l2, v60, v60, v60)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v50
						m.G0 = v53 + int32(112)
						return l2
					}
				} else {
					v66 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4))) = v66
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v53 + int32(22)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(18519724)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 2))) = uint16(v66)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 8))) = int64(356482285568)
					v77 = int32(0)
					v80 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, v49, v53, v77, v77, v77)
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						v89 = int32(m.ExcTag)
						v90 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v53
						v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 1))))
						if v93 == int32(1) {
							v96 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 1))) = uint8(v96)
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
							F_my_free(m, v98)
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
								m.ExcPending = 0
								m.G0 = v53
								F__ZSt9terminatev(m)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v89)
									m.ExcVals[0] = uint64(v90)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v89)
								m.ExcVals[0] = uint64(v90)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
						v87 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l2, v82, v83, int32(18519836), v50, v53+int32(108))
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							v89 = int32(m.ExcTag)
							v90 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v53
							v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 1))))
							if v93 == int32(1) {
								v96 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 1))) = uint8(v96)
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
								F_my_free(m, v98)
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									m.ExcPending = 0
									m.G0 = v53
									F__ZSt9terminatev(m)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v89)
									m.ExcVals[0] = uint64(v90)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 1))))
							if v108 != int32(1) {
								m.G0 = v53 + int32(112)
								return l2
							} else {
								v111 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 1))) = uint8(v111)
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
								F_my_free(m, v113)
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									m.ExcPending = 0
									m.G0 = v53
									F__ZSt9terminatev(m)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v53 + int32(112)
									return l2
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK15Sys_var_flagset17default_value_ptrEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v5 = F__Z17flagset_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m, l1, v3, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK16Lex_input_stream12find_keywordEP16Lex_ident_cli_stjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	v5 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if l2 == v5 {
		v202 = v5
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v214 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L2:
	;
	v214 = v202
	goto L1
L3:
	;
	if l3 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v154 = v147 >> (uint(int32(16)) % 32)
	if v154 == int32(696) {
		v202 = v5
		goto L2
	} else {
		goto L33
	}
L5:
	;
	if base.Ui32(int32(29)) < base.Ui32(l2) {
		v202 = v5
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	if base.Ui32(int32(29)) < base.Ui32(l2) {
		v202 = v5
		goto L2
	} else {
		goto L17
	}
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2<<(uint(int32(2))%32)+int32(16784572))), 0, 4)))
	v22 = v20 & int32(255)
	if v22 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v146 = v11
	v147 = v20
	goto L4
L10:
	;
	goto L11
L11:
	;
	v28 = v11
	v29 = v20
	v30 = v22
	goto L12
L12:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16800960, 1))))
	if base.Ui32(v36) < base.Ui32(v30) {
		v202 = v5
		goto L2
	} else {
		goto L14
	}
L13:
	;
	v146 = v44
	v147 = v53
	goto L4
L14:
	;
	if base.Ui32(int32(base.Ui32(v29)>>(uint(int32(8))%32))&int32(255)) < base.Ui32(v36) {
		v202 = v5
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v44 = v28 + int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(base.Ui32(v29)>>(uint(int32(16))%32))-v30+v36)<<(uint(int32(2))%32)+int32(16784576))), 0, 4)))
	v55 = v53 & int32(255)
	if v55 != 0 {
		v28 = v44
		v29 = v53
		v30 = v55
		goto L12
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2<<(uint(int32(2))%32)+int32(16801212))), 0, 4)))
	v64 = v62 & int32(255)
	if v64 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v109 = v102 >> (uint(int32(16)) % 32)
	if v109 == int32(696) {
		v202 = v5
		goto L2
	} else {
		goto L27
	}
L19:
	;
	v101 = v11
	v102 = v62
	goto L18
L20:
	;
	goto L21
L21:
	;
	v70 = v11
	v71 = v62
	v72 = v64
	goto L22
L22:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16800960, 1))))
	if base.Ui32(v78) < base.Ui32(v72) {
		v202 = v5
		goto L2
	} else {
		goto L24
	}
L23:
	;
	v101 = v86
	v102 = v95
	goto L18
L24:
	;
	if base.Ui32(int32(base.Ui32(v71)>>(uint(int32(8))%32))&int32(255)) < base.Ui32(v78) {
		v202 = v5
		goto L2
	} else {
		goto L25
	}
L25:
	;
	v86 = v70 + int32(1)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(base.Ui32(v71)>>(uint(int32(16))%32))-v72+v78)<<(uint(int32(2))%32)+int32(16801216))), 0, 4)))
	v97 = v95 & int32(255)
	if v97 != 0 {
		v70 = v86
		v71 = v95
		v72 = v97
		goto L22
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	v115 = v109<<(uint(int32(4))%32) + int32(18572224)
	v116 = v101 - v11
	v117 = l2 - v116
	if v117 == int32(0) {
		v214 = v115
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v125 = v101
	v126 = v120 + v116
	v127 = v117
	goto L29
L29:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16800960, 1))))
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16800960, 1))))
	if v133 != v135 {
		v202 = v5
		goto L2
	} else {
		goto L31
	}
L30:
	;
	v214 = v115
	goto L1
L31:
	;
	v137 = int32(1)
	v142 = v127 - v137
	if v142 != 0 {
		v125 = v125 + v137
		v126 = v126 + v137
		v127 = v142
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v159 = v154 << (uint(int32(4)) % 32)
	if v154 < int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v165 = int32(18583344) - v159
	goto L36
L35:
	;
	v165 = v159 + int32(18572224)
	goto L36
L36:
	;
	v166 = v146 - v11
	v167 = l2 - v166
	if v167 == int32(0) {
		v202 = v165
		goto L2
	} else {
		goto L37
	}
L37:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v175 = v146
	v176 = v170 + v166
	v177 = v167
	goto L38
L38:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16800960, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 16800960, 1))))
	if v183 == v185 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v202 = int32(0)
	goto L2
L40:
	;
	v187 = int32(1)
	v192 = v177 - v187
	if v192 != 0 {
		v175 = v175 + v187
		v176 = v176 + v187
		v177 = v192
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	v202 = v165
	goto L2
L44:
	;
	return int32(0)
L45:
	;
	goto L46
L46:
	;
	v219 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v219)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v11
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1880, 8)))
	if v226&int64(512) != int64(0) {
		goto L54
	} else {
		goto L55
	}
L47:
	;
	return int32(504)
L48:
	;
	return v318
L49:
	;
	v318 = v223
	goto L48
L50:
	;
	if v223 == int32(503) {
		goto L47
	} else {
		goto L100
	}
L51:
	;
	if v226&int64(536870912) == int64(0) {
		goto L97
	} else {
		goto L98
	}
L52:
	;
	if v223 != int32(453) {
		goto L49
	} else {
		goto L96
	}
L53:
	;
	if v226&int64(2) == int64(0) {
		goto L93
	} else {
		goto L94
	}
L54:
	;
	if v223 <= int32(572) {
		goto L74
	} else {
		goto L75
	}
L55:
	;
	goto L56
L56:
	;
	if v223 != int32(296) {
		goto L52
	} else {
		goto L92
	}
L57:
	;
	return int32(508)
L58:
	;
	return int32(871)
L59:
	;
	return int32(485)
L60:
	;
	return int32(471)
L61:
	;
	return int32(466)
L62:
	;
	if v223 != int32(828) {
		goto L49
	} else {
		goto L91
	}
L63:
	;
	return int32(375)
L64:
	;
	return int32(386)
L65:
	;
	return int32(702)
L66:
	;
	return int32(576)
L67:
	;
	return int32(371)
L68:
	;
	return int32(574)
L69:
	;
	return int32(354)
L70:
	;
	return int32(332)
L71:
	;
	return int32(631)
L72:
	;
	return int32(318)
L73:
	;
	return int32(317)
L74:
	;
	if v223 <= int32(352) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	if v223 <= int32(699) {
		goto L83
	} else {
		goto L84
	}
L77:
	;
	switch v223 - int32(316) {
	case 0:
		goto L73
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto L49
	case 15:
		goto L70
	default:
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	switch v223 - int32(353) {
	case 0:
		goto L69
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto L49
	case 16:
		goto L68
	default:
		goto L82
	}
L80:
	;
	if v223 != int32(296) {
		goto L49
	} else {
		goto L81
	}
L81:
	;
	v298 = int32(269)
	goto L53
L82:
	;
	switch v223 - int32(445) {
	case 0:
		goto L63
	case 1, 2, 3, 4, 5, 6, 7:
		goto L49
	case 8:
		goto L51
	default:
		goto L50
	}
L83:
	;
	switch v223 - int32(573) {
	case 0:
		goto L72
	default:
		goto L49
	case 2:
		goto L67
	case 4:
		goto L64
	case 6:
		goto L61
	case 7:
		goto L60
	case 8:
		goto L59
	case 10:
		goto L57
	case 36:
		v318 = int32(610)
		goto L48
	case 57:
		goto L71
	}
L84:
	;
	goto L85
L85:
	;
	if v223 <= int32(869) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	switch v223 - int32(700) {
	case 0:
		goto L66
	case 1:
		goto L65
	default:
		goto L62
	}
L87:
	;
	goto L88
L88:
	;
	if v223 == int32(870) {
		goto L58
	} else {
		goto L89
	}
L89:
	;
	if v223 != int32(993) {
		goto L49
	} else {
		goto L90
	}
L90:
	;
	return int32(994)
L91:
	;
	return int32(829)
L92:
	;
	v298 = int32(293)
	goto L53
L93:
	;
	v303 = int32(296)
	goto L95
L94:
	;
	v303 = v298
	goto L95
L95:
	;
	return v303
L96:
	;
	goto L51
L97:
	;
	v313 = int32(453)
	goto L99
L98:
	;
	v313 = int32(295)
	goto L99
L99:
	;
	return v313
L100:
	;
	goto L49
}
func F__ZNK17Column_definition12check_lengthEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v12 = base.I64_extend_i32_u(l2)
	if base.Ui64(v12) < base.Ui64(v11) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v14
		F_my_error(m, l1, int32(0), v9)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			m.G0 = v9 + int32(16)
			return base.B2i32(base.Ui64(v12) < base.Ui64(v11))
		}
	} else {
		m.G0 = v9 + int32(16)
		return base.B2i32(base.Ui64(v12) < base.Ui64(v11))
	}
}
func F__ZNK17cmp_item_temporal7compareEPK8cmp_item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6 int64
	_ = v6
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	return base.B2i32(v6 < v5) - base.B2i32(v5 < v6)
}
func F__ZNK19Virtual_column_info18get_vcol_type_nameEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v4 {
	case 0, 1, 6:
		v14 = int32(8738894)
		return v14
	case 2:
		return int32(8728343)
	case 3, 4:
		return int32(8763961)
	case 5:
		return int32(8765438)
	default:
		if v4 == int32(127) {
			return int32(8791882)
		} else {
			v14 = int32(0)
			return v14
		}
	}
}
func F__ZNK19create_table_info_t22row_size_is_acceptableERK12dict_index_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v311 int32
	_ = v311
	var v320 int32
	_ = v320
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int64
	_ = v451
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v496 int32
	_ = v496
	var v502 int32
	_ = v502
	v4 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(192)
	m.G0 = v27
	v29 = int32(1)
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v30&int32(8) != 0 {
		v502 = v29
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v27 + int32(192)
	return v502
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 79, 1))))
	if v34 != 0 {
		v502 = v29
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18753628, 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18753636, 0, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32) int32)(m, v35, v37)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v46 = v27 + int32(168)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = int64(0)
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 1))) = uint8(v49)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 36, 4)))
	v56 = v54 & int32(30)
	if v56 == v49 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v54&int32(1) != 0 {
		goto L25
	} else {
		goto L26
	}
L7:
	;
	if v54&int32(1) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v62 = int32(512) << (uint(int32(base.Ui32(v56)>>(uint(int32(1))%32))) % 32)
	if base.Ui32(v52) <= base.Ui32(v62) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v71 = F_compressBound(m, v64&int32(1023)<<(uint(int32(1))%32)+int32(2))
	mBase = m.M
	v74 = v62 - v71 - int32(106)
	v75 = int32(0)
	if v75 < v74 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v81 = v78 - base.B2i32(v78 != int32(0))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v81
	v110 = int32(2)
	v111 = v81
	v112 = int32(base.Ui32(v81) >> (uint(int32(1)) % 32))
	goto L6
L11:
	;
	v78 = v74
	goto L13
L12:
	;
	v78 = v75
	goto L13
L13:
	;
	goto L10
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v102
	if v54&int32(1) != 0 {
		goto L22
	} else {
		goto L23
	}
L15:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v52) {
		v102 = int32(16383)
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if v54&int32(1) != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L17
L19:
	;
	v98 = int32(-132)
	goto L21
L20:
	;
	v98 = int32(-137)
	goto L21
L21:
	;
	v102 = int32(base.Ui32(v52+v98) >> (uint(int32(1)) % 32))
	goto L14
L22:
	;
	v108 = int32(5)
	goto L24
L23:
	;
	v108 = int32(6)
	goto L24
L24:
	;
	v110 = v108
	v111 = v102
	v112 = v102
	goto L6
L25:
	;
	v128 = int32(base.Ui32(int32(base.Ui32(v113)>>(uint(int32(10))%32))&int32(1023)+int32(7)) >> (uint(int32(3)) % 32))
	goto L27
L26:
	;
	v128 = v113 << (uint(int32(1)) % 32) & int32(2046)
	goto L27
L27:
	;
	v129 = v128 + v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v129
	v132 = v113 & int32(1023)
	if v132 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v338
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v333
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 176, 1))))
	if v349 != int32(1) {
		v502 = v29
		goto L1
	} else {
		goto L113
	}
L29:
	;
	v333 = int32(-1)
	v338 = v4
	goto L28
L30:
	;
	goto L31
L31:
	;
	if v54&int32(32) != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v141 = int32(20)
	goto L34
L33:
	;
	v141 = int32(788)
	goto L34
L34:
	;
	if base.Ui32(v141) <= base.Ui32(int32(40)) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v144 = int32(40)
	goto L37
L36:
	;
	v144 = v141
	goto L37
L37:
	;
	v148 = v54 & int32(1)
	if v148 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v149 = int32(4)
	goto L40
L39:
	;
	v149 = int32(6)
	goto L40
L40:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v159 = v129
	v160 = int32(0)
	v163 = int32(-1)
	v167 = v150
	v168 = v4
	v169 = v4
	goto L43
L41:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 1))) = uint8(v299)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v267
	v333 = v295
	v338 = v292
	goto L28
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v163
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 1))) = uint8(v169)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v159
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(323))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L4
	} else {
		goto L112
	}
L43:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(4))), 0, 4)))
	v184 = int32(base.Ui32(v180)>>(uint(int32(8))%32)) & int32(65535)
	v186 = v180 & int32(255)
	switch v186 - int32(1) {
	case 0, 3, 10, 11:
		v234 = v184
		goto L47
	case 1, 2, 5, 7, 8, 9:
		goto L49
	case 4, 13:
		goto L48
	default:
		goto L45
	case 12:
		goto L50
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v163
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 1))) = uint8(v169)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v159
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L4
	} else {
		goto L111
	}
L45:
	;
	goto L44
L46:
	;
	if base.Ui32(v163) < base.Ui32(v160) {
		goto L80
	} else {
		goto L81
	}
L47:
	;
	v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(8))), 0, 2))))
	v240 = v238 & int32(4095)
	if v240 != 0 {
		goto L64
	} else {
		goto L65
	}
L48:
	;
	v234 = int32(-2)
	goto L47
L49:
	;
	if v184 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	if (int32(base.Ui32(v180)>>(uint(int32(24))%32))^int32(base.Ui32(v180)>>(uint(int32(27))%32)))&int32(7) == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	if v148 == int32(0) {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if v200&int32(1024) == int32(0) {
		v234 = v184
		goto L47
	} else {
		goto L53
	}
L53:
	;
	goto L49
L54:
	;
	if base.Ui32(int32(13)) < base.Ui32(v186) {
		goto L42
	} else {
		goto L60
	}
L55:
	;
	v209 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(8))), 0, 2))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(10))), 0, 1))))
	v215 = v209 | v212<<(uint(int32(16))%32)
	if v215&int32(4190208) == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v221 = v215 & int32(4095)
	if v221 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v222 = v221
	goto L59
L58:
	;
	v222 = v184
	goto L59
L59:
	;
	v261 = v222
	v262 = v159
	goto L46
L60:
	;
	if int32(1)<<(uint(v186)%32)&int32(16220) != 0 {
		v234 = v184
		goto L47
	} else {
		goto L61
	}
L61:
	;
	if v186 != int32(5) {
		goto L42
	} else {
		goto L62
	}
L62:
	;
	goto L48
L63:
	;
	if v148 == int32(0) {
		v261 = v252
		v262 = v159
		goto L46
	} else {
		goto L76
	}
L64:
	;
	if base.Ui32(v234) < base.Ui32(v240) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L66
L66:
	;
	if base.Ui32(v234) <= base.Ui32(v144) {
		v252 = v234
		goto L63
	} else {
		goto L70
	}
L67:
	;
	v242 = v234
	goto L69
L68:
	;
	v242 = v240
	goto L69
L69:
	;
	v252 = v242
	goto L63
L70:
	;
	if v180&int32(16711680) != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v248&int32(64) != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	switch v186 - int32(5) {
	case 0, 9:
		goto L71
	default:
		v252 = v234
		goto L63
	}
L73:
	;
	v251 = v141
	goto L75
L74:
	;
	v251 = v234
	goto L75
L75:
	;
	v252 = v251
	goto L63
L76:
	;
	if base.Ui32(v252) < base.Ui32(int32(256)) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v259 = int32(1)
	goto L79
L78:
	;
	v259 = int32(2)
	goto L79
L79:
	;
	v261 = v252
	v262 = v159 + v259
	goto L46
L80:
	;
	v266 = v163
	goto L82
L81:
	;
	v266 = v160
	goto L82
L82:
	;
	v267 = v261 + v262
	v268 = base.B2i32(base.Ui32(v267) < base.Ui32(v111))
	if base.Ui32(v267) < base.Ui32(v111) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v269 = v163
	goto L85
L84:
	;
	v269 = v266
	goto L85
L85:
	;
	if (v268|base.B2i32(base.Ui32(v163) <= base.Ui32(v160)))&int32(1) != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v274 = v168
	goto L88
L87:
	;
	v274 = v267
	goto L88
L88:
	;
	if base.Ui32(v269) <= base.Ui32(v160) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v276 = v274
	goto L91
L90:
	;
	v276 = v267
	goto L91
L91:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v277&int32(64) != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v285 = int32(base.Ui32(v280)>>(uint(int32(10))%32)) & int32(1023)
	goto L94
L93:
	;
	v285 = v132
	goto L94
L94:
	;
	v287 = v160 + int32(1)
	v291 = base.B2i32(v285 != v287) | base.B2i32(base.Ui32(v267+v149) < base.Ui32(v112))
	if v291 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v292 = v274
	goto L97
L96:
	;
	v292 = v276
	goto L97
L97:
	;
	if base.Ui32(v269) < base.Ui32(v160) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v294 = v269
	goto L100
L99:
	;
	v294 = v160
	goto L100
L100:
	;
	if v291 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v295 = v269
	goto L103
L102:
	;
	v295 = v294
	goto L103
L103:
	;
	if base.Ui32(v267) < base.Ui32(v111) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v297 = v169
	goto L106
L105:
	;
	v297 = int32(1)
	goto L106
L106:
	;
	if v291 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v299 = v297
	goto L109
L108:
	;
	v299 = int32(1)
	goto L109
L109:
	;
	if v287 != v132 {
		v159 = v267
		v160 = v287
		v163 = v295
		v167 = v167 + int32(12)
		v168 = v292
		v169 = v299
		goto L43
	} else {
		goto L110
	}
L110:
	;
	goto L41
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L112:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L113:
	;
	v353 = v44 & int32(255)
	if v353 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468+int32(36))), 0, 4)))
	v473 = v471 & int32(32)
	if v473 != 0 {
		goto L143
	} else {
		goto L144
	}
L115:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
	if base.Ui32(v357) < base.Ui32(int32(3)) {
		goto L114
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 4)))
	v364 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v27+int32(24))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L4
	} else {
		goto L119
	}
L118:
	;
	goto L117
L119:
	;
	v368 = l2 & base.B2i32(v353 != int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 140, 1))) = uint8(v368)
	goto L120
L120:
	;
	v372 = v360 + v361*int32(12)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 4, 4)))
	if v373 != 0 {
		goto L124
	} else {
		goto L125
	}
L121:
	;
	F__ZN2ib13error_or_warnD2Ev(m, v364)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L4
	} else {
		goto L141
	}
L122:
	;
	v450 = int32(m.ExcTag)
	v451 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	F__ZN2ib13error_or_warnD2Ev(m, v364)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L4
	} else {
		goto L140
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(8714154)
	v401 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v364, v27+int32(188))
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L122
	} else {
		goto L131
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(8924612)
	v378 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v364, v27+int32(188))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L122
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(8922757)
	v394 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v364, v27+int32(188))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L122
	} else {
		goto L130
	}
L127:
	;
	v382 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v378, v372+int32(4))
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L122
	} else {
		goto L128
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(8922837)
	v388 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v382, v27+int32(188))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L122
	} else {
		goto L129
	}
L129:
	;
	goto L123
L130:
	;
	goto L123
L131:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
	v407 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v401, v404+int32(344))
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L122
	} else {
		goto L132
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(8714128)
	v413 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v407, v27+int32(188))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L122
	} else {
		goto L133
	}
L133:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	v419 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v413, v416+int32(352))
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L122
	} else {
		goto L134
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(8917303)
	v425 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v419, v27+int32(188))
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L122
	} else {
		goto L135
	}
L135:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v427
	v431 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v425, v27+int32(20))
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L122
	} else {
		goto L136
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(8895937)
	v437 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v431, v27+int32(188))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L122
	} else {
		goto L137
	}
L137:
	;
	v441 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v437, v27+int32(168))
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L122
	} else {
		goto L138
	}
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 188, 4))) = int32(8849920)
	v447 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v441, v27+int32(188))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L122
	} else {
		goto L139
	}
L139:
	;
	goto L121
L140:
	;
	{
		m.ExcTag = uint32(v450)
		m.ExcVals[0] = uint64(v451)
		m.ExcPending = 1
	}
	goto L4
L141:
	;
	if v368 != 0 {
		v502 = int32(0)
		goto L1
	} else {
		goto L142
	}
L142:
	;
	goto L114
L143:
	;
	v474 = int32(8951523)
	goto L145
L144:
	;
	v474 = int32(8926292)
	goto L145
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v474
	if v473 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v478 = int32(0)
	goto L148
L147:
	;
	v478 = int32(768)
	goto L148
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v478
	v480 = int32(1)
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v471&v480 != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v487 = int32(-132)
	goto L151
L150:
	;
	v487 = int32(-137)
	goto L151
L151:
	;
	v489 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(base.Ui32(v482+v487) >> (uint(v489) % 32))
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v465, v489, int32(139), int32(8846843), v27)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L4
	} else {
		goto L152
	}
L152:
	;
	v502 = v480
	goto L1
}
func F__ZNK20Explain_table_access12fill_key_strEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if v42 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	if base.Ui32(v15-int32(14)) <= base.Ui32(int32(3)) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v24 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(8911878), int32(6), v23)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v39 = F_strlen(m, v12)
	mBase = m.M
	v40 = F__ZN6String6appendEPKcm(m, l1, v12, v39)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L11
	}
L6:
	;
	return
L7:
	;
	v26 = F_strlen(m, v12)
	mBase = m.M
	v27 = F__ZN6String6appendEPKcm(m, l1, v12, v26)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	if v29 == int32(14) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v32 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 1))) = uint8(v32)
	v37 = F__ZN6String6appendEPKcm(m, l1, v10+int32(8), int32(1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L1
L11:
	;
	goto L1
L12:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	if v142 == int32(16) {
		goto L49
	} else {
		goto L50
	}
L13:
	;
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v45)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(30)
	goto L16
L14:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v124 != int32(1) {
		goto L12
	} else {
		goto L43
	}
L15:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v112 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v69)), 0, 1))) = uint8(v112)
	if v64 != 0 {
		goto L40
	} else {
		goto L41
	}
L16:
	;
	if l2 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	if v84 != 0 {
		goto L14
	} else {
		goto L39
	}
L18:
	;
	v90 = int32(m.ExcTag)
	v91 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v94 == int32(1) {
		goto L31
	} else {
		goto L32
	}
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v64 == int32(0) {
		goto L14
	} else {
		goto L25
	}
L20:
	;
	F__ZN20Explain_quick_select21print_extra_recursiveEP6String(m, v42, v10+int32(8))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	F__ZN20Explain_quick_select9print_keyEP6String(m, v42, v10+int32(8))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L18
	} else {
		goto L24
	}
L23:
	;
	goto L19
L24:
	;
	goto L19
L25:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v69 = v68 + v64
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v69) < base.Ui32(v70) {
		goto L15
	} else {
		goto L26
	}
L26:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v72) <= base.Ui32(int32(4095)) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v78 = v72<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v78
	v80 = v78
	goto L29
L28:
	;
	v80 = v72
	goto L29
L29:
	;
	v84 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v69+v80)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L18
	} else {
		goto L30
	}
L30:
	;
	goto L17
L31:
	;
	v97 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v97)
	goto L34
L32:
	;
	goto L33
L33:
	;
	{
		m.ExcTag = uint32(v90)
		m.ExcVals[0] = uint64(v91)
		m.ExcPending = 1
	}
	goto L6
L34:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v99)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L33
L36:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L6
	} else {
		goto L38
	}
L37:
	;
	goto L35
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	goto L15
L40:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v114+v115, v67, v64)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v118 + v64
	goto L14
L43:
	;
	v127 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v127)
	goto L44
L44:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v129)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L12
L46:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L6
	} else {
		goto L48
	}
L47:
	;
	goto L45
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v146 = F_strlen(m, v145)
	mBase = m.M
	v147 = F__ZN6String6appendEPKcm(m, l1, v145, v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L6
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	m.G0 = v10 + int32(96)
	return
L52:
	;
	goto L51
}
func F__ZNK20Field_datetime_hires3cmpEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v38 int64
	_ = v38
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v60 int64
	_ = v60
	var v64 int64
	_ = v64
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v100 int64
	_ = v100
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v114 int64
	_ = v114
	var v116 int64
	_ = v116
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v137 int64
	_ = v137
	var v158 int64
	_ = v158
	var v170 int64
	_ = v170
	var v171 int64
	_ = v171
	var v173 int64
	_ = v173
	var v175 int64
	_ = v175
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v185 int64
	_ = v185
	var v187 int64
	_ = v187
	var v190 int64
	_ = v190
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v199 int64
	_ = v199
	var v216 int64
	_ = v216
	var v222 int64
	_ = v222
	var v228 int64
	_ = v228
	var v229 int64
	_ = v229
	var v231 int64
	_ = v231
	var v233 int64
	_ = v233
	var v236 int64
	_ = v236
	var v238 int64
	_ = v238
	var v240 int64
	_ = v240
	var v242 int64
	_ = v242
	var v264 int64
	_ = v264
	var v301 int64
	_ = v301
	var v302 int64
	_ = v302
	v4 = int64(0)
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6<<(uint(int32(2))%32))), 18768048, 4)))
	switch v9 - int32(1) {
	case 0:
		v12 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v13 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v301 = v13
		v302 = v12
	case 1:
		v14 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v15 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v16 = int64(8)
		v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v20 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v301 = v19 | v20<<(uint(v16)%64)
		v302 = v14 | v15<<(uint(v16)%64)
	case 2:
		v24 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v25 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v26 = int64(8)
		v29 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v30 = int64(16)
		v33 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
		v34 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v38 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v301 = v33 | v34<<(uint(v26)%64) | v38<<(uint(v30)%64)
		v302 = v24 | v25<<(uint(v26)%64) | v29<<(uint(v30)%64)
	case 3:
		v42 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
		v43 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v44 = int64(8)
		v47 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v48 = int64(16)
		v51 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v52 = int64(24)
		v55 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
		v56 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
		v60 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v64 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v301 = v55 | v56<<(uint(v44)%64) | v60<<(uint(v48)%64) | v64<<(uint(v52)%64)
		v302 = v42 | v43<<(uint(v44)%64) | v47<<(uint(v48)%64) | v51<<(uint(v52)%64)
	case 4:
		v68 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v69 = int64(32)
		v71 = int32(1)
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v71)), 0, 4)))
		v74 = int32(16)
		v77 = int32(-16711936)
		v79 = int32(8)
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v71)), 0, 4)))
		v100 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v301 = base.I64_extend_i32_u(int32(base.Ui32((v88^base.I32_rotr(v88, v74))&v77)>>(uint(v79)%32))^base.I32_rotr(v88, v79)) | v100<<(uint(v69)%64)
		v302 = v68<<(uint(v69)%64) | base.I64_extend_i32_u(int32(base.Ui32((v73^base.I32_rotr(v73, v74))&v77)>>(uint(v79)%32))^base.I32_rotr(v73, v79))
	case 5:
		v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v105 = int64(40)
		v107 = int64(280375465082880)
		v109 = int64(24)
		v111 = int64(1095216660480)
		v114 = int64(8)
		v116 = int64(4278190080)
		v120 = int64(16711680)
		v123 = int32(4)
		v125 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v123)), 0, 2))))
		v128 = int64(65280)
		v130 = int64(48)
		v132 = int64(56)
		v137 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
		v158 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v123)), 0, 2))))
		v301 = v137<<(uint(v105)%64)&v107 | v137<<(uint(v109)%64)&v111 | (v137<<(uint(v114)%64)&v116 | int64(base.Ui64(v137)>>(uint(v114)%64))&v120 | (v158<<(uint(v114)%64)&v128 | int64(base.Ui64(v158<<(uint(v130)%64))>>(uint(v132)%64))))
		v302 = v104<<(uint(v105)%64)&v107 | v104<<(uint(v109)%64)&v111 | (v104<<(uint(v114)%64)&v116 | int64(base.Ui64(v104)>>(uint(v114)%64))&v120 | (v125<<(uint(v114)%64)&v128 | int64(base.Ui64(v125<<(uint(v130)%64))>>(uint(v132)%64))))
	case 6:
		v170 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v171 = int64(48)
		v173 = int64(71776119061217280)
		v175 = int64(32)
		v177 = int64(280375465082880)
		v179 = int64(16)
		v181 = int64(1095216660480)
		v185 = int64(4278190080)
		v187 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
		v190 = int64(16711680)
		v193 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
		v194 = int64(65280)
		v199 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
		v216 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
		v222 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
		v301 = v199<<(uint(v171)%64)&v173 | (v199<<(uint(v175)%64)&v177 | v199<<(uint(v179)%64)&v181) | (v199&v185 | v216<<(uint(v179)%64)&v190 | (v222 | v216&v194))
		v302 = v170<<(uint(v171)%64)&v173 | (v170<<(uint(v175)%64)&v177 | v170<<(uint(v179)%64)&v181) | (v170&v185 | v187<<(uint(v179)%64)&v190 | (v193 | v187&v194))
	case 7:
		v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v229 = int64(56)
		v231 = int64(65280)
		v233 = int64(40)
		v236 = int64(16711680)
		v238 = int64(24)
		v240 = int64(4278190080)
		v242 = int64(8)
		v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v301 = v264<<(uint(v229)%64) | v264&v231<<(uint(v233)%64) | (v264&v236<<(uint(v238)%64) | v264&v240<<(uint(v242)%64)) | (int64(base.Ui64(v264)>>(uint(v242)%64))&v240 | int64(base.Ui64(v264)>>(uint(v238)%64))&v236 | (int64(base.Ui64(v264)>>(uint(v233)%64))&v231 | int64(base.Ui64(v264)>>(uint(v229)%64))))
		v302 = v228<<(uint(v229)%64) | v228&v231<<(uint(v233)%64) | (v228&v236<<(uint(v238)%64) | v228&v240<<(uint(v242)%64)) | (int64(base.Ui64(v228)>>(uint(v242)%64))&v240 | int64(base.Ui64(v228)>>(uint(v238)%64))&v236 | (int64(base.Ui64(v228)>>(uint(v233)%64))&v231 | int64(base.Ui64(v228)>>(uint(v229)%64))))
	default:
		v301 = v4
		v302 = v4
	}
	return base.B2i32(base.Ui64(v302) < base.Ui64(v301)) - base.B2i32(base.Ui64(v301) < base.Ui64(v302))
}
func F__ZNK20Field_datetime_hires8get_TIMEEP13st_mysql_timePKh11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v23 int64
	_ = v23
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v58 int64
	_ = v58
	var v68 int64
	_ = v68
	var v79 int64
	_ = v79
	var v91 int64
	_ = v91
	var v100 int64
	_ = v100
	var v108 int64
	_ = v108
	var v114 int64
	_ = v114
	var v120 int64
	_ = v120
	var v121 int64
	_ = v121
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v157 int64
	_ = v157
	var v162 int64
	_ = v162
	var v163 int64
	_ = v163
	var v164 int32
	_ = v164
	var v170 int64
	_ = v170
	var v171 int64
	_ = v171
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v178 int64
	_ = v178
	var v180 int64
	_ = v180
	var v181 int64
	_ = v181
	var v182 int64
	_ = v182
	var v183 int64
	_ = v183
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v192 int64
	_ = v192
	var v195 int64
	_ = v195
	var v198 int32
	_ = v198
	var v201 int64
	_ = v201
	var v204 int32
	_ = v204
	var v207 int64
	_ = v207
	var v210 int32
	_ = v210
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6<<(uint(int32(2))%32))), 18768048, 4)))
	switch v9 - int32(1) {
	case 0:
		v12 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v157 = v12
	case 1:
		v13 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v14 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v157 = v13 | v14<<(uint(int64(8))%64)
	case 2:
		v18 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v23 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v157 = v18 | v19<<(uint(int64(8))%64) | v23<<(uint(int64(16))%64)
	case 3:
		v27 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
		v28 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v32 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v36 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v157 = v27 | v28<<(uint(int64(8))%64) | v32<<(uint(int64(16))%64) | v36<<(uint(int64(24))%64)
	case 4:
		v40 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(1))), 0, 4)))
		v51 = int32(8)
		v157 = v40<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v45^base.I32_rotr(v45, int32(16)))&int32(-16711936))>>(uint(v51)%32))^base.I32_rotr(v45, v51))
	case 5:
		v58 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v68 = int64(8)
		v79 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 2))))
		v157 = v58<<(uint(int64(40))%64)&int64(280375465082880) | v58<<(uint(int64(24))%64)&int64(1095216660480) | (v58<<(uint(v68)%64)&int64(4278190080) | int64(base.Ui64(v58)>>(uint(v68)%64))&int64(16711680) | (v79<<(uint(v68)%64)&int64(65280) | int64(base.Ui64(v79<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	case 6:
		v91 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v100 = int64(16)
		v108 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
		v114 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
		v157 = v91<<(uint(int64(48))%64)&int64(71776119061217280) | (v91<<(uint(int64(32))%64)&int64(280375465082880) | v91<<(uint(v100)%64)&int64(1095216660480)) | (v91&int64(4278190080) | v108<<(uint(v100)%64)&int64(16711680) | (v114 | v108&int64(65280)))
	case 7:
		v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v121 = int64(56)
		v123 = int64(65280)
		v125 = int64(40)
		v128 = int64(16711680)
		v130 = int64(24)
		v132 = int64(4278190080)
		v134 = int64(8)
		v157 = v120<<(uint(v121)%64) | v120&v123<<(uint(v125)%64) | (v120&v128<<(uint(v130)%64) | v120&v132<<(uint(v134)%64)) | (int64(base.Ui64(v120)>>(uint(v134)%64))&v132 | int64(base.Ui64(v120)>>(uint(v130)%64))&v128 | (int64(base.Ui64(v120)>>(uint(v125)%64))&v123 | int64(base.Ui64(v120)>>(uint(v121)%64))))
	default:
		v157 = int64(0)
	}
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v6)<<(uint(int32(3))%32))), 18548192, 8)))
	v163 = v162 * v157
	v164 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v164
	v170 = int64(63)
	v171 = int64(base.Ui64(v163) >> (uint(v170) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v171)
	v174 = v163 >> (uint(v170) % 64)
	v176 = v163 ^ v174 - v174
	v178 = base.I64_div_u_s(v176, int64(35942400000000))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v178)
	v180 = int64(1000000)
	v181 = base.I64_div_u_s(v176, v180)
	v182 = int64(60)
	v183 = base.I64_rem_u_s(v181, v182)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = uint32(v183)
	v186 = base.I64_div_u_s(v176, int64(60000000))
	v188 = base.I64_rem_u_s(v186, v182)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = uint32(v188)
	v192 = v176 - v181*v180
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = uint32(v192)
	v195 = base.I64_div_u_s(v176, int64(3600000000))
	v198 = base.I32_rem_u_s(base.I32_wrap_i64(v195), int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v198
	v201 = base.I64_div_u_s(v176, int64(86400000000))
	v204 = base.I32_wrap_i64(v201) & int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v204
	v207 = base.I64_div_u_s(v176, int64(2764800000000))
	v210 = base.I32_rem_u_s(base.I32_wrap_i64(v207), int32(13))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v210
	switch v164 {
	case 0:
		v223, v223__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l1+int32(12), int32(0), v223, v223__h)
	default:
	case 2:
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = (v210<<(uint(int32(5))%32)|v204)*int32(24) + v198
	}
	if v157 == int64(0) {
		return int32(base.Ui32(l3&int32(16777216)) >> (uint(int32(24)) % 32))
	} else {
		v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v233 != 0 {
			v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v235 != 0 {
				v240 = int32(0)
			} else {
				v240 = int32(base.Ui32(l3&int32(8388608)) >> (uint(int32(23)) % 32))
			}
		} else {
			v240 = int32(base.Ui32(l3&int32(8388608)) >> (uint(int32(23)) % 32))
		}
		return v240
	}
}
func F__ZNK20Frame_range_n_bottom29is_outside_computation_boundsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	return (v2 ^ int32(-1)) & int32(1)
}
func F__ZNK21Regexp_processor_pcre14pcre_exec_warnEi(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	v4 = m.G0
	v6 = v4 - int32(160)
	m.G0 = v6
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v13 = v6 + int32(32)
	v15 = int32(0)
	goto L4
L2:
	;
	if v108 <= int32(0) {
		goto L31
	} else {
		goto L32
	}
L4:
	;
	goto L5
L5:
	;
	if int32(100) <= l0 {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	v99 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v96)), 0, 1))) = uint8(v99)
	v108 = v97
	goto L2
L7:
	;
	goto L25
L8:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v59 != 0 {
		v60 = v35
		v64 = v59
		goto L7
	} else {
		goto L24
	}
L9:
	;
	v42 = v38
	v45 = v39 + int32(1)
	goto L18
L10:
	;
	if v34 <= int32(0) {
		goto L8
	} else {
		goto L17
	}
L11:
	;
	v34 = l0 - int32(100)
	v35 = int32(16204672)
	goto L10
L12:
	;
	goto L13
L13:
	;
	if int32(0) <= l0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v38 = int32(16213314)
	v39 = int32(1)
	goto L9
L15:
	;
	goto L16
L16:
	;
	v34 = int32(0) - l0
	v35 = int32(16210368)
	goto L10
L17:
	;
	v38 = v35
	v39 = v34
	goto L9
L18:
	;
	v49 = F_strlen(m, v42)
	mBase = m.M
	v52 = v49 + v42 + int32(1)
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if v53 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v108 = int32(-29)
	goto L2
L20:
	;
	v55 = v45 - int32(1)
	if int32(2) <= v55 {
		v42 = v52
		v45 = v55
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	goto L19
L23:
	;
	v60 = v52
	v64 = v53
	goto L7
L24:
	;
	v96 = v15
	v97 = v15
	goto L6
L25:
	;
	v76 = int32(1)
	v77 = v64
	goto L26
L26:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v76-int32(1))), 0, 1))) = uint8(v77)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v76)), 0, 1))))
	if v85 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v96 = v76
	v97 = v76
	goto L6
L28:
	;
	goto L27
L29:
	;
	v89 = v76 + int32(1)
	if v89 != int32(128) {
		v76 = v89
		v77 = v85
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v96 = int32(127)
	v97 = int32(-48)
	goto L6
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = l0
	v118 = F_my_snprintf(m, v6+int32(32), int32(128), int32(8881520), v6+int32(16))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2516, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v6 + int32(32)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v11, int32(1), int32(1139), v122, v6)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L34
	} else {
		goto L36
	}
L34:
	;
	return
L35:
	;
	goto L33
L36:
	;
	m.G0 = v6 + int32(160)
	return
}
func F__ZNK21Sys_var_external_user17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1684, 4)))
	return v5
}
func F__ZNK21Update_rows_log_event21get_general_type_codeEv(m *base.Module, l0 int32) int32 {
	return int32(31)
}
func F__ZNK21Update_rows_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	return base.B2i32(v2 != v3) & base.B2i32(v5 != v3)
}
func F__ZNK22Partial_rows_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int64
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	v2 = int32(0)
	v8 = int32(1)
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v10 != v8 {
		v24 = base.B2i32(v9&int32(1) == int32(0))
	} else {
		if v9&int32(1) == int32(0) {
			v24 = base.B2i32(v9&int32(1) == int32(0))
		} else {
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
			if v17 != int64(0) {
				v24 = v8
			} else {
				v24 = base.B2i32(v9&int32(1) == int32(0))
			}
		}
	}
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v26 == int32(0) {
		v51 = v2
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		if v53 == int32(0) {
			v67 = v51
		} else {
			v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
			if base.Ui64(v56) < base.Ui64(int64(10)) {
				v67 = v51
			} else {
				v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
				if v59 == int64(0) {
					v67 = v51
				} else {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					if v62 != 0 {
						v67 = v51
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						v67 = v51 ^ base.B2i32(v63 == int32(0))
					}
				}
			}
		}
		v72 = int32(0)
		return base.B2i32(base.Ui32(int32(1)) < base.Ui32(v25)) & base.B2i32(base.Ui32(v10) <= base.Ui32(v25)) & base.B2i32(v10 != v72) & v24 & base.B2i32(v67 != v72)
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4)))
		v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v26)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			if v31 == int32(0) {
				v51 = v2
			} else {
				v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
				if base.B2i32(v37 == int64(0))&base.B2i32(v10 != int32(1)) != 0 {
					v51 = v2
				} else {
					v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
					if base.Ui64(v43) <= base.Ui64(v37) {
						v51 = v2
					} else {
						if v10 != int32(1) {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							if v47 != 0 {
								v51 = v2
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
								v51 = base.B2i32(v48 == int32(0))
							}
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
							v51 = base.B2i32(v48 == int32(0))
						}
					}
				}
			}
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			if v53 == int32(0) {
				v67 = v51
			} else {
				v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
				if base.Ui64(v56) < base.Ui64(int64(10)) {
					v67 = v51
				} else {
					v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
					if v59 == int64(0) {
						v67 = v51
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						if v62 != 0 {
							v67 = v51
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v67 = v51 ^ base.B2i32(v63 == int32(0))
						}
					}
				}
			}
			v72 = int32(0)
			return base.B2i32(base.Ui32(int32(1)) < base.Ui32(v25)) & base.B2i32(base.Ui32(v10) <= base.Ui32(v25)) & base.B2i32(v10 != v72) & v24 & base.B2i32(v67 != v72)
		}
	}
}
func F__ZNK23Sql_cmd_create_sequence16sql_command_codeEv(m *base.Module, l0 int32) int32 {
	return int32(147)
}
func F__ZNK24Charset_collation_map_st25get_collation_for_charsetEP8Sql_usedPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	v4 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v4 < v10 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v56 | int32(16)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	return v60
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v19 = v10 - int32(1)
	v20 = v4
	goto L5
L3:
	;
	goto L4
L4:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v51 | int32(16)
	return l2
L5:
	;
	v27 = int32(base.Ui32(v19+v20) >> (uint(int32(1)) % 32))
	v30 = l0 + v27<<(uint(int32(3))%32)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v32 == v13 {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	goto L4
L7:
	;
	v36 = base.B2i32(base.Ui32(v32) < base.Ui32(v13))
	if base.Ui32(v32) < base.Ui32(v13) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v37 = v27 + int32(1)
	goto L10
L9:
	;
	v37 = v20
	goto L10
L10:
	;
	if base.Ui32(v32) < base.Ui32(v13) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v40 = v19
	goto L13
L12:
	;
	v40 = v27 - int32(1)
	goto L13
L13:
	;
	if v37 <= v40 {
		v19 = v40
		v20 = v37
		goto L5
	} else {
		goto L14
	}
L14:
	;
	goto L6
}
func F__ZNK24Field_temporal_with_date24validate_value_in_recordEP3THDPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v21&int32(4) != 0 {
		v24 = int32(64)
	} else {
		v24 = int32(32)
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 588, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v7+int32(12), l2+(v11-v13), v16&int32(58720256)|v24)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(48)
		return v28
	}
}
func F__ZNK25Frame_unbounded_preceding15get_curr_rownumEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	return v2
}
func F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v55 int32
	_ = v55
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v8 == int32(1) {
		v11 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v11
		return v11
	} else {
		v15 = int32(1)
		v20 = int32(base.Ui32(l2+v15)>>(uint(v15)%32)) + int32(4)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v22 = v20 + v21
		v25 = F__ZN13Binary_string11realloc_rawEm(m, l1, v22+int32(1))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v25 != 0 {
				v97 = int32(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v31 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v22)), 0, 1))) = uint8(v31)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v35) >> (uint(int32(24)) % 32)))
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v35)>>(uint(int32(16))%32)))
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v35)>>(uint(int32(8))%32)))
				__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v35)
				base.Simd_p_v128_store32_lane(m, v33, v31, v31, __sv1, __sv1__h)
				if base.Ui32(int32(6)) < base.Ui32(l2) {
				} else {
					v55 = int32(1) << (uint(l2) % 32)
					if v55&int32(6) == int32(0) {
						if v55&int32(24) != 0 {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v86 = base.I32_div_u_s(v84, int32(100))
							v87 = int32(8)
							v93 = v86<<(uint(v87)%32) | int32(base.Ui32(v86&int32(65280))>>(uint(v87)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 2))) = uint16(v93)
						} else {
							if int32(1)<<(uint(l2)%32)&int32(96) == int32(0) {
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v70 = int32(base.Ui32(v68) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 1))) = uint8(v70)
								v72 = int32(8)
								v78 = v68<<(uint(v72)%32) | int32(base.Ui32(v68&int32(65280))>>(uint(v72)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 5, 2))) = uint16(v78)
							}
						}
					} else {
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v82 = base.I32_div_u_s(v80, int32(10000))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 1))) = uint8(v82)
					}
				}
				v97 = v20
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v97
			return v25
		}
	}
}
func F__ZNK27my_var_sp_row_field_by_name19check_assignabilityEP3THDRK4ListI4ItemEPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v5 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v5)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	return base.B2i32(v7 != int32(1))
}
func F__ZNK30Func_handler_add_time_datetime8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int64
	_ = v105
	var v116 int64
	_ = v116
	var v119 int64
	_ = v119
	var v120 int32
	_ = v120
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v136 int64
	_ = v136
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165, v165__h uint64
	_, _ = v165, v165__h
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v201 int64
	_ = v201
	var v203 int64
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(96)
	m.G0 = v11
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v15&int32(4) != 0 {
		v18 = int32(64)
	} else {
		v18 = int32(32)
	}
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v11+int32(60), l1, v22, v18)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
		switch v27 {
		case 0:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4))) = int32(1)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(0)
			v37 = int32(1)
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
			if v46&int32(4) != 0 {
				v49 = int32(64)
			} else {
				v49 = int32(32)
			}
			v51 = F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m, v11+int32(24), l1, v11+int32(8), v37, v32, int32(87649415), v49, int32(6))
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 32, 4)))
				if v53 != int32(2) {
					v340 = v37
				} else {
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 28, 1))))
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))))
					v58 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 21, 1))) = uint8(v58)
					v61 = v11 + int32(60)
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v56 == v57 {
						v66 = v58 - v63
					} else {
						v66 = v63
					}
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
					if v76 == int32(2) {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
						v93 = v79
						v94 = v80
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
						v84 = F_calc_daynr(m, v81, v82, v83)
						mBase = m.M
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 32, 4)))
						if v85 == int32(2) {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
							v93 = v84
							v94 = v88
						} else {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
							v92 = F_calc_daynr(m, v89, v90, v91)
							mBase = m.M
							v93 = v84
							v94 = v92
						}
					}
					v95 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4))))
					v96 = base.I64_extend_i32_s(v66)
					v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4))))
					v100 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4))))
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
					v102 = int32(60)
					v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))))
					v116 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))))
					v119 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4))))
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
					v128 = int64(1000000)
					v130 = v95 - v96*v97 + (v100+(base.I64_extend_i32_u(v101*v102)+(v105*int64(3600)+base.I64_extend_i32_s(v93-v66*v94)*int64(86400)))+(v116*int64(-3600)-(v119+base.I64_extend_i32_u(v120*v102)))*v96)*v128
					v131 = int64(63)
					v132 = v130 >> (uint(v131) % 64)
					v134 = v130 ^ v132 - v132
					v136 = base.I64_div_u_s(v134, v128)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 8))) = v136
					v140 = v134 - v136*v128
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16))), 0, 4))) = uint32(v140)
					v144 = base.I32_wrap_i64(int64(base.Ui64(v130) >> (uint(v131) % 64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v144)
					v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))))
					if v146 == int32(0) {
						v158 = v144
					} else {
						v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
						if v149 == int64(0) {
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
							if v152 == int32(0) {
								v158 = v144
							} else {
								v156 = v144 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v156)
								v158 = v156
							}
						} else {
							v156 = v144 ^ int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v156)
							v158 = v156
						}
					}
					v159 = int32(1)
					if v158 != 0 {
						v340 = v159
					} else {
						v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 21, 1))))
						if v160&int32(1) != 0 {
							v340 = v159
						} else {
							v163 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v163
							v165, v165__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l3, int32(16), v165, v165__h)
							base.Simd_p_v128_store(m, l3, v163, v8, v8__h)
							v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
							v172 = base.I64_rem_u_s(v170, int64(86400))
							v173 = base.I32_wrap_i64(v172)
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v174
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v163
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(2)
							v182 = int32(3600)
							v183 = base.I32_div_u_s(v173, v182)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v183
							v187 = v173 - v183*v182
							v188 = int32(65535)
							v190 = int32(60)
							v191 = base.I32_div_u_s(v187&v188, v190)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v191
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = (v187 - v191*v190) & v188
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(1)
							v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
							v203 = base.I64_div_u_s(v201, int64(86400))
							v204 = base.I32_wrap_i64(v203)
							v206 = l3 + int32(4)
							v208 = l3 + int32(8)
							v219 = base.B2i32(base.Ui32(v204-int32(3652425)) < base.Ui32(int32(-3652059)))
							if v219 == int32(0) {
								v222 = int32(100)
								v225 = base.I32_div_u_s(v204*v222, int32(36525))
								v230 = v225 - int32(1)
								v231 = int32(2)
								v237 = base.I32_div_u_s(v230&int32(65535), v222)
								v238 = int32(3)
								v244 = v225*int32(-365) + v204 - int32(base.Ui32(v230)>>(uint(v231)%32)) + int32(base.Ui32(v237*v238+v238)>>(uint(v231)%32))
								v245 = F_calc_days_in_year(m, v225)
								mBase = m.M
								if base.Ui32(v245) < base.Ui32(v244) {
									v247 = v244
									v251 = v245
									v252 = v225
									for {
										v258 = v247 - v251
										v260 = v252 + int32(1)
										v261 = F_calc_days_in_year(m, v260)
										mBase = m.M
										if base.Ui32(v261) < base.Ui32(v258) {
											v247 = v258
											v251 = v261
											v252 = v260
											continue
										} else {
											break
										}
										break
									}
									v263 = v258
									v267 = v261
									v268 = v260
								} else {
									v263 = v244
									v267 = v245
									v268 = v225
								}
								v274 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v274
								v278 = int32(59)
								v280 = base.B2i32(v267 == int32(366)) & base.B2i32(base.Ui32(v278) < base.Ui32(v263))
								v282 = v263 - v274
								if v280 != 0 {
									v286 = v282
								} else {
									v286 = v263
								}
								v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18548352, 0, 1))))
								if base.Ui32(v288) < base.Ui32(v286) {
									v291 = int32(1)
									v295 = v286
									v297 = v288
									for {
										v303 = v291 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v303
										v307 = v295 - v297
										v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(18548352))), 0, 1))))
										if base.Ui32(v308) < base.Ui32(v307) {
											v291 = v303
											v295 = v307
											v297 = v308
											continue
										} else {
											break
										}
										break
									}
									v314 = v307
								} else {
									v314 = v286
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v268
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = v314 + v280&base.B2i32(v282 == v278)
							} else {
							}
							if base.Ui32(v204-int32(3652425)) < base.Ui32(int32(-3652059)) {
								v340 = v159
							} else {
								v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
								v340 = base.B2i32(v335 == int32(0))
							}
						}
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v340)
				m.G0 = v11 + int32(96)
				return v340
			}
		case 1:
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(0)
			v37 = int32(1)
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
			if v46&int32(4) != 0 {
				v49 = int32(64)
			} else {
				v49 = int32(32)
			}
			v51 = F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m, v11+int32(24), l1, v11+int32(8), v37, v32, int32(87649415), v49, int32(6))
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 32, 4)))
				if v53 != int32(2) {
					v340 = v37
				} else {
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 28, 1))))
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))))
					v58 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 21, 1))) = uint8(v58)
					v61 = v11 + int32(60)
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v56 == v57 {
						v66 = v58 - v63
					} else {
						v66 = v63
					}
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
					if v76 == int32(2) {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
						v93 = v79
						v94 = v80
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
						v84 = F_calc_daynr(m, v81, v82, v83)
						mBase = m.M
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 32, 4)))
						if v85 == int32(2) {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
							v93 = v84
							v94 = v88
						} else {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
							v92 = F_calc_daynr(m, v89, v90, v91)
							mBase = m.M
							v93 = v84
							v94 = v92
						}
					}
					v95 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4))))
					v96 = base.I64_extend_i32_s(v66)
					v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4))))
					v100 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4))))
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
					v102 = int32(60)
					v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))))
					v116 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))))
					v119 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4))))
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
					v128 = int64(1000000)
					v130 = v95 - v96*v97 + (v100+(base.I64_extend_i32_u(v101*v102)+(v105*int64(3600)+base.I64_extend_i32_s(v93-v66*v94)*int64(86400)))+(v116*int64(-3600)-(v119+base.I64_extend_i32_u(v120*v102)))*v96)*v128
					v131 = int64(63)
					v132 = v130 >> (uint(v131) % 64)
					v134 = v130 ^ v132 - v132
					v136 = base.I64_div_u_s(v134, v128)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 8))) = v136
					v140 = v134 - v136*v128
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16))), 0, 4))) = uint32(v140)
					v144 = base.I32_wrap_i64(int64(base.Ui64(v130) >> (uint(v131) % 64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v144)
					v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))))
					if v146 == int32(0) {
						v158 = v144
					} else {
						v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
						if v149 == int64(0) {
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
							if v152 == int32(0) {
								v158 = v144
							} else {
								v156 = v144 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v156)
								v158 = v156
							}
						} else {
							v156 = v144 ^ int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v156)
							v158 = v156
						}
					}
					v159 = int32(1)
					if v158 != 0 {
						v340 = v159
					} else {
						v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 21, 1))))
						if v160&int32(1) != 0 {
							v340 = v159
						} else {
							v163 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v163
							v165, v165__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l3, int32(16), v165, v165__h)
							base.Simd_p_v128_store(m, l3, v163, v8, v8__h)
							v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
							v172 = base.I64_rem_u_s(v170, int64(86400))
							v173 = base.I32_wrap_i64(v172)
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v174
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v163
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(2)
							v182 = int32(3600)
							v183 = base.I32_div_u_s(v173, v182)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v183
							v187 = v173 - v183*v182
							v188 = int32(65535)
							v190 = int32(60)
							v191 = base.I32_div_u_s(v187&v188, v190)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v191
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = (v187 - v191*v190) & v188
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(1)
							v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
							v203 = base.I64_div_u_s(v201, int64(86400))
							v204 = base.I32_wrap_i64(v203)
							v206 = l3 + int32(4)
							v208 = l3 + int32(8)
							v219 = base.B2i32(base.Ui32(v204-int32(3652425)) < base.Ui32(int32(-3652059)))
							if v219 == int32(0) {
								v222 = int32(100)
								v225 = base.I32_div_u_s(v204*v222, int32(36525))
								v230 = v225 - int32(1)
								v231 = int32(2)
								v237 = base.I32_div_u_s(v230&int32(65535), v222)
								v238 = int32(3)
								v244 = v225*int32(-365) + v204 - int32(base.Ui32(v230)>>(uint(v231)%32)) + int32(base.Ui32(v237*v238+v238)>>(uint(v231)%32))
								v245 = F_calc_days_in_year(m, v225)
								mBase = m.M
								if base.Ui32(v245) < base.Ui32(v244) {
									v247 = v244
									v251 = v245
									v252 = v225
									for {
										v258 = v247 - v251
										v260 = v252 + int32(1)
										v261 = F_calc_days_in_year(m, v260)
										mBase = m.M
										if base.Ui32(v261) < base.Ui32(v258) {
											v247 = v258
											v251 = v261
											v252 = v260
											continue
										} else {
											break
										}
										break
									}
									v263 = v258
									v267 = v261
									v268 = v260
								} else {
									v263 = v244
									v267 = v245
									v268 = v225
								}
								v274 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v274
								v278 = int32(59)
								v280 = base.B2i32(v267 == int32(366)) & base.B2i32(base.Ui32(v278) < base.Ui32(v263))
								v282 = v263 - v274
								if v280 != 0 {
									v286 = v282
								} else {
									v286 = v263
								}
								v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18548352, 0, 1))))
								if base.Ui32(v288) < base.Ui32(v286) {
									v291 = int32(1)
									v295 = v286
									v297 = v288
									for {
										v303 = v291 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v303
										v307 = v295 - v297
										v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(18548352))), 0, 1))))
										if base.Ui32(v308) < base.Ui32(v307) {
											v291 = v303
											v295 = v307
											v297 = v308
											continue
										} else {
											break
										}
										break
									}
									v314 = v307
								} else {
									v314 = v286
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v268
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = v314 + v280&base.B2i32(v282 == v278)
							} else {
							}
							if base.Ui32(v204-int32(3652425)) < base.Ui32(int32(-3652059)) {
								v340 = v159
							} else {
								v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
								v340 = base.B2i32(v335 == int32(0))
							}
						}
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v340)
				m.G0 = v11 + int32(96)
				return v340
			}
		default:
			v340 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v340)
			m.G0 = v11 + int32(96)
			return v340
		}
	}
}
func F__ZNK30subselect_single_select_engine9no_tablesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 320, 4)))
	return base.B2i32(v3 == int32(0))
}
func F__ZNK31Item_char_typecast_func_handler19return_type_handlerEPK17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(int32(16777215)) < base.Ui32(v3) {
		v15 = int32(18767948)
	} else {
		if base.Ui32(int32(65535)) < base.Ui32(v3) {
			v15 = int32(18767936)
		} else {
			if base.Ui32(int32(65531)) < base.Ui32(v3) {
				v14 = int32(18767960)
			} else {
				v14 = int32(18767888)
			}
			v15 = v14
		}
	}
	return v15
}
func F__ZNK32Item_func_concat_operator_oracle12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(152))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16258368)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16277044)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16360184)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16535836)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v73
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 2))) = uint16(v36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16536760)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v81
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK34Item_xmltype_typecast_func_handler7val_strEP17Item_handled_funcP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v5, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			v14 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v14)
			v19 = int32(0)
			return v19
		} else {
			v17 = F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_(m, l1, v8)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				v19 = v17
				return v19
			}
		}
	}
}
func F__ZNK35my_var_sp_assoc_array_element_field19check_assignabilityEP3THDRK4ListI4ItemEPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	v7 = int32(1)
	v10 = F__ZN3THD12get_variableERK16sp_rcontext_addr(m, l1, l0+int32(16))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v57
L2:
	;
	return int32(0)
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 152, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 492, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4)))
	if v19 == int32(0) {
		v57 = v7
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 == int32(0) {
		v57 = v7
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v27 = v23
	v31 = v22
	goto L6
L6:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 8)))
	v35 = int64(32)
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v33), base.I32_wrap_i64(int64(base.Ui64(v33)>>(uint(v35)%64))), base.I32_wrap_i64(v38), base.I32_wrap_i64(int64(base.Ui64(v38)>>(uint(v35)%64))), int32(0))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v57 = base.B2i32(v51 != int32(1))
	goto L1
L8:
	;
	if v47 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v50 != 0 {
		v27 = v50
		v31 = v49
		goto L6
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L7
L12:
	;
	v57 = v7
	goto L1
}
func F__ZNK38Func_handler_str_to_date_datetime_usec18fix_length_and_decEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = int64(25769803802)
	return int32(0)
}
func F__ZNK3LEX13map_data_typeERK16Lex_ident_sys_stP17Lex_field_type_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int64
	_ = v20
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v11 != 0 {
		v12 = F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v32 = v12
			if v32 == int32(0) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 8)))
				v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				v38 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = base.I64_rotl(v37, v38)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = base.I64_rotl(v36, v38)
				v50 = F_my_snprintf(m, v9+int32(32), int32(128), int32(8505126), v9+int32(16))
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v9 + int32(32)
					F_my_error(m, int32(4161), int32(0), v9)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(160)
						return base.B2i32(v32 == int32(0))
					}
				}
			} else {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
				v63 = m.T0[v62].(func(*base.Module, int32, int32, int32) int32)(m, v32, v59, v60)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v63
					m.G0 = v9 + int32(160)
					return base.B2i32(v32 == int32(0))
				}
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1880, 8)))
		if v20&int64(4096) == int64(0) {
			v25 = int32(18767456)
		} else {
			v25 = int32(18767480)
		}
		if v20&int64(512) == int64(0) {
			v31 = v25
		} else {
			v31 = int32(18767468)
		}
		v32 = v31
		if v32 == int32(0) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 8)))
			v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v38 = int64(32)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = base.I64_rotl(v37, v38)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = base.I64_rotl(v36, v38)
			v50 = F_my_snprintf(m, v9+int32(32), int32(128), int32(8505126), v9+int32(16))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v9 + int32(32)
				F_my_error(m, int32(4161), int32(0), v9)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(160)
					return base.B2i32(v32 == int32(0))
				}
			}
		} else {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
			v63 = m.T0[v62].(func(*base.Module, int32, int32, int32) int32)(m, v32, v59, v60)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v63
				m.G0 = v9 + int32(160)
				return base.B2i32(v32 == int32(0))
			}
		}
	}
}
func F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v4 == int32(0) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 76, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v9)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != int32(5) {
				return int32(0)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				if v20 != int32(3) {
					return int32(0)
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
					switch v27 - int32(78) {
					case 0, 32:
						v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
						if v30|int32(32) == int32(101) {
							v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))))
							if v36&int32(223) == int32(87) {
								v58 = int32(1)
								return v58
							} else {
								if v27 == int32(79) {
									v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
									if v48|int32(32) != int32(108) {
										v58 = int32(0)
									} else {
										v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))))
										v58 = base.B2i32(v53&int32(223) == int32(68))
									}
									return v58
								} else {
									return int32(0)
								}
							}
						} else {
							if v27 == int32(79) {
								v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
								if v48|int32(32) != int32(108) {
									v58 = int32(0)
								} else {
									v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))))
									v58 = base.B2i32(v53&int32(223) == int32(68))
								}
								return v58
							} else {
								return int32(0)
							}
						}
					case 1, 33:
						v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
						if v48|int32(32) != int32(108) {
							v58 = int32(0)
						} else {
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))))
							v58 = base.B2i32(v53&int32(223) == int32(68))
						}
						return v58
					default:
						v58 = int32(0)
						return v58
					}
				}
			}
		}
	}
}
func F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	v10 = m.G0
	v12 = v10 - int32(544)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v15 = base.I32_rem_u_s(l4, v14)
	if v15 == int32(0) {
		v39 = l3
		v40 = l4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v40
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v39
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 92, 4)))
		v50 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, v39, v39+v40, v40, v12+int32(16))
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			return int32(0)
		} else {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
			if base.Ui32(v40) <= base.Ui32(v53-v39) {
				v84 = int32(0)
				m.G0 = v12 + int32(544)
				return v84
			} else {
				v57 = v12 + int32(20)
				v59 = int32(512)
				base.MemoryFill(m, v57, int32(0), v59)
				v61 = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v61
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16058220)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v70 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v57, v59, v39, v40, v61)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v67
					F_my_error(m, int32(1300), int32(0), v12)
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						return int32(0)
					} else {
						v84 = int32(1)
						m.G0 = v12 + int32(544)
						return v84
					}
				}
			}
		}
	} else {
		v18 = int32(1)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v20 = v14 - v15
		v21 = v20 + l4
		v24 = F_alloc_root(m, v19, v21+v18)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v24 == int32(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
				v84 = v18
				m.G0 = v12 + int32(544)
				return v84
			} else {
				if v20 != 0 {
					base.MemoryFill(m, v24, int32(0), v20)
				} else {
				}
				if l4 != 0 {
					base.MemoryCopy(m, v24+v20, l3, l4)
				} else {
				}
				v37 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v21)), 0, 1))) = uint8(v37)
				v39 = v24
				v40 = v21
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v39
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 92, 4)))
				v50 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, v39, v39+v40, v40, v12+int32(16))
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
					if base.Ui32(v40) <= base.Ui32(v53-v39) {
						v84 = int32(0)
						m.G0 = v12 + int32(544)
						return v84
					} else {
						v57 = v12 + int32(20)
						v59 = int32(512)
						base.MemoryFill(m, v57, int32(0), v59)
						v61 = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v61
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v40
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16058220)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v70 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v57, v59, v39, v40, v61)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v57
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v67
							F_my_error(m, int32(1300), int32(0), v12)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								v84 = int32(1)
								m.G0 = v12 + int32(544)
								return v84
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK4Item10const_itemEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 236, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v4 == int64(0))
	}
}
func F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v21
				F_my_error(m, int32(4079), int32(0), v7)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v17 ^ int32(1)
				}
			} else {
				m.G0 = v7 + int32(16)
				return v17 ^ int32(1)
			}
		}
	}
}
func F__ZNK4Time9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v75 int64
	_ = v75
	var v78 int64
	_ = v78
	var v84 int32
	_ = v84
	var v87 int64
	_ = v87
	var v90 int64
	_ = v90
	var v93 int64
	_ = v93
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int64
	_ = v105
	var v108 int64
	_ = v108
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v7 != int32(2) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
		return int32(1)
	} else {
		v14 = int32(1)
		v20 = int32(base.Ui32(l2+v14)>>(uint(v14)%32)) + int32(3)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v22 = v20 + v21
		v25 = F__ZN13Binary_string11realloc_rawEm(m, l1, v22+int32(1))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v25 == int32(0) {
				v31 = int32(0)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v22)), 0, 1))) = uint8(v31)
				v38 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v55 = v38 + base.I64_extend_i32_s(v39|((v40+v41*int32(24))<<(uint(int32(12))%32)|v47<<(uint(int32(6))%32)))<<(uint(int64(24))%64)
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
				if v57 != 0 {
					v58 = int64(0) - v55
				} else {
					v58 = v55
				}
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if base.Ui32(l2) <= base.Ui32(int32(6)) {
					v64 = int32(1) << (uint(l2) % 32)
					if v64&int32(6) != 0 {
						v87 = int64(base.Ui64(v58) >> (uint(int64(32)) % 64))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 1))) = uint8(v87)
						v90 = int64(base.Ui64(v58) >> (uint(int64(24)) % 64))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2, 1))) = uint8(v90)
						v93 = base.I64_rem_s(v58, int64(16777216))
						v96 = base.I32_div_s(base.I32_wrap_i64(v93), int32(10000))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 3, 1))) = uint8(v96)
						v102 = base.I32_wrap_i64(int64(base.Ui64(v58)>>(uint(int64(40))%64))) ^ int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v102)
					} else {
						if v64&int32(24) != 0 {
							v105 = int64(base.Ui64(v58) >> (uint(int64(32)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 1))) = uint8(v105)
							v108 = int64(base.Ui64(v58) >> (uint(int64(24)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2, 1))) = uint8(v108)
							v111 = base.I64_rem_s(v58, int64(16777216))
							v114 = base.I32_div_s(base.I32_wrap_i64(v111), int32(100))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 1))) = uint8(v114)
							v120 = base.I32_wrap_i64(int64(base.Ui64(v58)>>(uint(int64(40))%64))) ^ int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v120)
							v123 = int32(base.Ui32(v114) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 3, 1))) = uint8(v123)
						} else {
							if int32(1)<<(uint(l2)%32)&int32(96) != 0 {
								v125 = base.I32_wrap_i64(v58)
								v126 = int32(8)
								v132 = v125<<(uint(v126)%32) | int32(base.Ui32(v125&int32(65280))>>(uint(v126)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 2))) = uint16(v132)
								v153 = int32(0)
								__sv5, __sv5__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v58) >> (uint(int64(40)) % 64))))
								__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v58)>>(uint(int64(32))%64))))
								__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v125)>>(uint(int32(24))%32)))
								__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), int32(base.Ui32(v125)>>(uint(int32(16))%32)))
								__sv1, __sv1__h = base.Simd_p_v128_xor(__sv2, __sv2__h, 0x80, 0x0)
								base.Simd_p_v128_store32_lane(m, v59, v153, v153, __sv1, __sv1__h)
							} else {
								v75 = int64(base.Ui64(v58) >> (uint(int64(32)) % 64))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 1))) = uint8(v75)
								v78 = int64(base.Ui64(v58) >> (uint(int64(24)) % 64))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2, 1))) = uint8(v78)
								v84 = base.I32_wrap_i64(int64(base.Ui64(v58)>>(uint(int64(40))%64))) ^ int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v84)
							}
						}
					}
				} else {
					v75 = int64(base.Ui64(v58) >> (uint(int64(32)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 1))) = uint8(v75)
					v78 = int64(base.Ui64(v58) >> (uint(int64(24)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2, 1))) = uint8(v78)
					v84 = base.I32_wrap_i64(int64(base.Ui64(v58)>>(uint(int64(40))%64))) ^ int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v84)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v20
				v159 = v31
			} else {
				v159 = v14
			}
			return v159
		}
	}
}
func F__ZNK5Field11set_warningEji(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v10 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
		v16 = v11
	} else {
		v12 = m.G1
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
		v16 = v15
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10364, 4)))
	if int32(2) <= v17 {
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10072, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10072, 8))) = v20 + int64(1)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
		v25 = int32(1000)
		v28 = base.I32_div_u_s(l1-v25, v25)
		v29 = int32(2)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v28<<(uint(v29)%32))), 0, 4)))
		v34 = base.I32_rem_u_s(l1, v25)
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v34<<(uint(v29)%32))), 0, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16248, 4)))
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 688, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 64, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v42
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v39
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, int32(1), l1, v38, v8)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return
		} else {
			m.G0 = v8 + int32(16)
			return
		}
	} else {
		m.G0 = v8 + int32(16)
		return
	}
}
func F__ZNK5Field16get_copy_func_toEPKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 20, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK5Field18pack_length_in_recEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 152, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK5Field23sql_type_for_sp_returnsER6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 320, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, l0, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 464, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			if v10 == int32(0) {
				return
			} else {
				v16 = F__ZN6String6appendEPKcm(m, l1, int32(8925347), int32(9))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 444, 4)))
					v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return
					} else {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
						v24 = F__ZN6String6appendEPKcm(m, l1, v22, v23)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return
						} else {
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 444, 4)))
							v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return
							} else {
								if v28 == int32(18519724) {
									return
								} else {
									v34 = F__ZN6String6appendEPKcm(m, l1, int32(8926056), int32(9))
									mBase = m.M
									v35 = m.ExcPending
									if v35 != 0 {
										return
									} else {
										v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 444, 4)))
										v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v39 = m.ExcPending
										if v39 != 0 {
											return
										} else {
											v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
											v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
											v42 = F__ZN6String6appendEPKcm(m, l1, v40, v41)
											mBase = m.M
											v43 = m.ExcPending
											if v43 != 0 {
												return
											} else {
												return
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
	}
}
func F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v237 int32
	_ = v237
	var v254 int32
	_ = v254
	var v255 int64
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	v9 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(320)
	m.G0 = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 2))) = uint16(v9)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 8))) = int64(549755813888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4))) = v24 + int32(190)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 260, 4)))
	v42 = v39 + l2*int32(120)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 60, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 56, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 296, 4)))
	m.T0[v49].(func(*base.Module, int32, int32, int32))(m, l6, v24+int32(168), int32(105))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		v254 = int32(m.ExcTag)
		v255 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v24
		v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
		if v258 == int32(1) {
			v261 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
			v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
			F_my_free(m, v263)
			mBase = m.M
			v265 = m.ExcPending
			if v265 != 0 {
				m.ExcPending = 0
				m.G0 = v24
				F__ZSt9terminatev(m)
				mBase = m.M
				v271 = m.ExcPending
				if v271 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v254)
					m.ExcVals[0] = uint64(v255)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v254)
				m.ExcVals[0] = uint64(v255)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4)))
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
		v54 = int32(64)
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4)))
		if base.Ui32(v54) <= base.Ui32(v55) {
			v58 = v54
		} else {
			v58 = v55
		}
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 104, 4)))
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 92, 4)))
		v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v52, v53, v53+v58, v58, v24+int32(156))
		mBase = m.M
		v65 = m.ExcPending
		if v65 != 0 {
			v254 = int32(m.ExcTag)
			v255 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v24
			v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
			if v258 == int32(1) {
				v261 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
				v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
				F_my_free(m, v263)
				mBase = m.M
				v265 = m.ExcPending
				if v265 != 0 {
					m.ExcPending = 0
					m.G0 = v24
					F__ZSt9terminatev(m)
					mBase = m.M
					v271 = m.ExcPending
					if v271 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v254)
						m.ExcVals[0] = uint64(v255)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v254)
					m.ExcVals[0] = uint64(v255)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v67 = v24 + int32(172)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 156, 4)))
			v69 = v68 - v53
			switch l7 {
			case 0, 1:
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 236, 4)))
				v153 = m.T0[v152].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v154 = m.ExcPending
				if v154 != 0 {
					v254 = int32(m.ExcTag)
					v255 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v24
					v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
					if v258 == int32(1) {
						v261 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
						v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
						F_my_free(m, v263)
						mBase = m.M
						v265 = m.ExcPending
						if v265 != 0 {
							m.ExcPending = 0
							m.G0 = v24
							F__ZSt9terminatev(m)
							mBase = m.M
							v271 = m.ExcPending
							if v271 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v254)
								m.ExcVals[0] = uint64(v255)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v254)
							m.ExcVals[0] = uint64(v255)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4)))
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 92, 4)))
					v159 = m.T0[v158].(func(*base.Module, int32) int32)(m, l6)
					mBase = m.M
					v160 = m.ExcPending
					if v160 != 0 {
						v254 = int32(m.ExcTag)
						v255 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v24
						v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
						if v258 == int32(1) {
							v261 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
							v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
							F_my_free(m, v263)
							mBase = m.M
							v265 = m.ExcPending
							if v265 != 0 {
								m.ExcPending = 0
								m.G0 = v24
								F__ZSt9terminatev(m)
								mBase = m.M
								v271 = m.ExcPending
								if v271 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v254)
									m.ExcVals[0] = uint64(v255)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v254)
								m.ExcVals[0] = uint64(v255)
								m.ExcPending = 1
							}
							return
						}
					} else {
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
						v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
						v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
						v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 352, 4)))
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 356, 4)))
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 344, 4)))
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 348, 4)))
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4)))
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
						if v174 != 0 {
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 180, 4)))
							if base.Ui32(v173) < base.Ui32(v175) {
								v182 = v174
								v184 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v182)), 0, 1))) = uint8(v184)
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(144))), 0, 4))) = v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(140))), 0, 4))) = v165
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(136))), 0, 4))) = v187
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(132))), 0, 4))) = v69
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(128))), 0, 4))) = v161
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(124))), 0, 4))) = v162
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(120))), 0, 4))) = v156
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(116))), 0, 4))) = v155
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(112))), 0, 4))) = v163
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(108))), 0, 4))) = v164
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(104))), 0, 4))) = v169
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(100))), 0, 4))) = v170
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(96))), 0, 4))) = v171
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v172
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v44
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v43
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1105), int32(8745486), v24+int32(80))
								mBase = m.M
								v237 = m.ExcPending
								if v237 != 0 {
									v254 = int32(m.ExcTag)
									v255 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v24
									v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
									if v258 == int32(1) {
										v261 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
										v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
										F_my_free(m, v263)
										mBase = m.M
										v265 = m.ExcPending
										if v265 != 0 {
											m.ExcPending = 0
											m.G0 = v24
											F__ZSt9terminatev(m)
											mBase = m.M
											v271 = m.ExcPending
											if v271 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v254)
												m.ExcVals[0] = uint64(v255)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v254)
											m.ExcVals[0] = uint64(v255)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
									if v287 == int32(1) {
										v290 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v290)
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
										F_my_free(m, v292)
										mBase = m.M
										v294 = m.ExcPending
										if v294 != 0 {
											m.ExcPending = 0
											m.G0 = v24
											F__ZSt9terminatev(m)
											mBase = m.M
											v300 = m.ExcPending
											if v300 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v24 + int32(320)
											return
										}
									} else {
										m.G0 = v24 + int32(320)
										return
									}
								}
							} else {
								v179 = F__ZN13Binary_string11realloc_rawEm(m, v67, v173+int32(1))
								mBase = m.M
								v180 = m.ExcPending
								if v180 != 0 {
									v254 = int32(m.ExcTag)
									v255 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v24
									v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
									if v258 == int32(1) {
										v261 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
										v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
										F_my_free(m, v263)
										mBase = m.M
										v265 = m.ExcPending
										if v265 != 0 {
											m.ExcPending = 0
											m.G0 = v24
											F__ZSt9terminatev(m)
											mBase = m.M
											v271 = m.ExcPending
											if v271 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v254)
												m.ExcVals[0] = uint64(v255)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v254)
											m.ExcVals[0] = uint64(v255)
											m.ExcPending = 1
										}
										return
									}
								} else {
									if v179 != 0 {
									} else {
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
										v182 = v181
										v184 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v182)), 0, 1))) = uint8(v184)
									}
									v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(144))), 0, 4))) = v166
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(140))), 0, 4))) = v165
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(136))), 0, 4))) = v187
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(132))), 0, 4))) = v69
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(128))), 0, 4))) = v161
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(124))), 0, 4))) = v162
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(120))), 0, 4))) = v156
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(116))), 0, 4))) = v155
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(112))), 0, 4))) = v163
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(108))), 0, 4))) = v164
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(104))), 0, 4))) = v169
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(100))), 0, 4))) = v170
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(96))), 0, 4))) = v171
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v172
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v44
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v43
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1105), int32(8745486), v24+int32(80))
									mBase = m.M
									v237 = m.ExcPending
									if v237 != 0 {
										v254 = int32(m.ExcTag)
										v255 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v24
										v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
										if v258 == int32(1) {
											v261 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
											v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
											F_my_free(m, v263)
											mBase = m.M
											v265 = m.ExcPending
											if v265 != 0 {
												m.ExcPending = 0
												m.G0 = v24
												F__ZSt9terminatev(m)
												mBase = m.M
												v271 = m.ExcPending
												if v271 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v254)
													m.ExcVals[0] = uint64(v255)
													m.ExcPending = 1
												}
												return
											}
										} else {
											{
												m.ExcTag = uint32(v254)
												m.ExcVals[0] = uint64(v255)
												m.ExcPending = 1
											}
											return
										}
									} else {
										v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
										if v287 == int32(1) {
											v290 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v290)
											v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
											F_my_free(m, v292)
											mBase = m.M
											v294 = m.ExcPending
											if v294 != 0 {
												m.ExcPending = 0
												m.G0 = v24
												F__ZSt9terminatev(m)
												mBase = m.M
												v300 = m.ExcPending
												if v300 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v24 + int32(320)
												return
											}
										} else {
											m.G0 = v24 + int32(320)
											return
										}
									}
								}
							}
						} else {
							v179 = F__ZN13Binary_string11realloc_rawEm(m, v67, v173+int32(1))
							mBase = m.M
							v180 = m.ExcPending
							if v180 != 0 {
								v254 = int32(m.ExcTag)
								v255 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v24
								v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
								if v258 == int32(1) {
									v261 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
									v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
									F_my_free(m, v263)
									mBase = m.M
									v265 = m.ExcPending
									if v265 != 0 {
										m.ExcPending = 0
										m.G0 = v24
										F__ZSt9terminatev(m)
										mBase = m.M
										v271 = m.ExcPending
										if v271 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v254)
											m.ExcVals[0] = uint64(v255)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v254)
										m.ExcVals[0] = uint64(v255)
										m.ExcPending = 1
									}
									return
								}
							} else {
								if v179 != 0 {
								} else {
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
									v182 = v181
									v184 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v182)), 0, 1))) = uint8(v184)
								}
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(144))), 0, 4))) = v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(140))), 0, 4))) = v165
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(136))), 0, 4))) = v187
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(132))), 0, 4))) = v69
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(128))), 0, 4))) = v161
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(124))), 0, 4))) = v162
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(120))), 0, 4))) = v156
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(116))), 0, 4))) = v155
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(112))), 0, 4))) = v163
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(108))), 0, 4))) = v164
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(104))), 0, 4))) = v169
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(100))), 0, 4))) = v170
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(96))), 0, 4))) = v171
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v172
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v44
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v43
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1105), int32(8745486), v24+int32(80))
								mBase = m.M
								v237 = m.ExcPending
								if v237 != 0 {
									v254 = int32(m.ExcTag)
									v255 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v24
									v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
									if v258 == int32(1) {
										v261 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
										v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
										F_my_free(m, v263)
										mBase = m.M
										v265 = m.ExcPending
										if v265 != 0 {
											m.ExcPending = 0
											m.G0 = v24
											F__ZSt9terminatev(m)
											mBase = m.M
											v271 = m.ExcPending
											if v271 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v254)
												m.ExcVals[0] = uint64(v255)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v254)
											m.ExcVals[0] = uint64(v255)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
									if v287 == int32(1) {
										v290 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v290)
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
										F_my_free(m, v292)
										mBase = m.M
										v294 = m.ExcPending
										if v294 != 0 {
											m.ExcPending = 0
											m.G0 = v24
											F__ZSt9terminatev(m)
											mBase = m.M
											v300 = m.ExcPending
											if v300 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v24 + int32(320)
											return
										}
									} else {
										m.G0 = v24 + int32(320)
										return
									}
								}
							}
						}
					}
				}
			case 2:
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 444, 4)))
				v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					v254 = int32(m.ExcTag)
					v255 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v24
					v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
					if v258 == int32(1) {
						v261 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
						v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
						F_my_free(m, v263)
						mBase = m.M
						v265 = m.ExcPending
						if v265 != 0 {
							m.ExcPending = 0
							m.G0 = v24
							F__ZSt9terminatev(m)
							mBase = m.M
							v271 = m.ExcPending
							if v271 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v254)
								m.ExcVals[0] = uint64(v255)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v254)
							m.ExcVals[0] = uint64(v255)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4)))
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 24, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 352, 4)))
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 356, 4)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 344, 4)))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 348, 4)))
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
					if v89 != 0 {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 180, 4)))
						if base.Ui32(v88) < base.Ui32(v90) {
							v97 = v89
							v99 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v97)), 0, 1))) = uint8(v99)
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(-64))), 0, 4))) = v79
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(60))), 0, 4))) = v78
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(56))), 0, 4))) = v102
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(52))), 0, 4))) = v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(48))), 0, 4))) = v74
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(44))), 0, 4))) = v75
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(40))), 0, 4))) = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(36))), 0, 4))) = v80
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(32))), 0, 4))) = v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(28))), 0, 4))) = v77
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(24))), 0, 4))) = v84
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(20))), 0, 4))) = v85
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(16))), 0, 4))) = v86
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v87
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v44
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v43
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1105), int32(8745375), v24)
							mBase = m.M
							v150 = m.ExcPending
							if v150 != 0 {
								v254 = int32(m.ExcTag)
								v255 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v24
								v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
								if v258 == int32(1) {
									v261 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
									v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
									F_my_free(m, v263)
									mBase = m.M
									v265 = m.ExcPending
									if v265 != 0 {
										m.ExcPending = 0
										m.G0 = v24
										F__ZSt9terminatev(m)
										mBase = m.M
										v271 = m.ExcPending
										if v271 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v254)
											m.ExcVals[0] = uint64(v255)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v254)
										m.ExcVals[0] = uint64(v255)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
								if v287 == int32(1) {
									v290 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v290)
									v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
									F_my_free(m, v292)
									mBase = m.M
									v294 = m.ExcPending
									if v294 != 0 {
										m.ExcPending = 0
										m.G0 = v24
										F__ZSt9terminatev(m)
										mBase = m.M
										v300 = m.ExcPending
										if v300 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v24 + int32(320)
										return
									}
								} else {
									m.G0 = v24 + int32(320)
									return
								}
							}
						} else {
							v94 = F__ZN13Binary_string11realloc_rawEm(m, v67, v88+int32(1))
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								v254 = int32(m.ExcTag)
								v255 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v24
								v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
								if v258 == int32(1) {
									v261 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
									v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
									F_my_free(m, v263)
									mBase = m.M
									v265 = m.ExcPending
									if v265 != 0 {
										m.ExcPending = 0
										m.G0 = v24
										F__ZSt9terminatev(m)
										mBase = m.M
										v271 = m.ExcPending
										if v271 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v254)
											m.ExcVals[0] = uint64(v255)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v254)
										m.ExcVals[0] = uint64(v255)
										m.ExcPending = 1
									}
									return
								}
							} else {
								if v94 != 0 {
								} else {
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
									v97 = v96
									v99 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v97)), 0, 1))) = uint8(v99)
								}
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(-64))), 0, 4))) = v79
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(60))), 0, 4))) = v78
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(56))), 0, 4))) = v102
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(52))), 0, 4))) = v69
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(48))), 0, 4))) = v74
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(44))), 0, 4))) = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(40))), 0, 4))) = v81
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(36))), 0, 4))) = v80
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(32))), 0, 4))) = v76
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(28))), 0, 4))) = v77
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(24))), 0, 4))) = v84
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(20))), 0, 4))) = v85
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(16))), 0, 4))) = v86
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v44
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v43
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1105), int32(8745375), v24)
								mBase = m.M
								v150 = m.ExcPending
								if v150 != 0 {
									v254 = int32(m.ExcTag)
									v255 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v24
									v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
									if v258 == int32(1) {
										v261 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
										v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
										F_my_free(m, v263)
										mBase = m.M
										v265 = m.ExcPending
										if v265 != 0 {
											m.ExcPending = 0
											m.G0 = v24
											F__ZSt9terminatev(m)
											mBase = m.M
											v271 = m.ExcPending
											if v271 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v254)
												m.ExcVals[0] = uint64(v255)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v254)
											m.ExcVals[0] = uint64(v255)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
									if v287 == int32(1) {
										v290 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v290)
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
										F_my_free(m, v292)
										mBase = m.M
										v294 = m.ExcPending
										if v294 != 0 {
											m.ExcPending = 0
											m.G0 = v24
											F__ZSt9terminatev(m)
											mBase = m.M
											v300 = m.ExcPending
											if v300 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v24 + int32(320)
											return
										}
									} else {
										m.G0 = v24 + int32(320)
										return
									}
								}
							}
						}
					} else {
						v94 = F__ZN13Binary_string11realloc_rawEm(m, v67, v88+int32(1))
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							v254 = int32(m.ExcTag)
							v255 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v24
							v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
							if v258 == int32(1) {
								v261 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
								v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
								F_my_free(m, v263)
								mBase = m.M
								v265 = m.ExcPending
								if v265 != 0 {
									m.ExcPending = 0
									m.G0 = v24
									F__ZSt9terminatev(m)
									mBase = m.M
									v271 = m.ExcPending
									if v271 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v254)
										m.ExcVals[0] = uint64(v255)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v254)
									m.ExcVals[0] = uint64(v255)
									m.ExcPending = 1
								}
								return
							}
						} else {
							if v94 != 0 {
							} else {
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
								v97 = v96
								v99 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v97)), 0, 1))) = uint8(v99)
							}
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(-64))), 0, 4))) = v79
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(60))), 0, 4))) = v78
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(56))), 0, 4))) = v102
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(52))), 0, 4))) = v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(48))), 0, 4))) = v74
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(44))), 0, 4))) = v75
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(40))), 0, 4))) = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(36))), 0, 4))) = v80
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(32))), 0, 4))) = v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(28))), 0, 4))) = v77
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(24))), 0, 4))) = v84
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(20))), 0, 4))) = v85
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(16))), 0, 4))) = v86
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v87
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v44
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v43
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1105), int32(8745375), v24)
							mBase = m.M
							v150 = m.ExcPending
							if v150 != 0 {
								v254 = int32(m.ExcTag)
								v255 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v24
								v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
								if v258 == int32(1) {
									v261 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v261)
									v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
									F_my_free(m, v263)
									mBase = m.M
									v265 = m.ExcPending
									if v265 != 0 {
										m.ExcPending = 0
										m.G0 = v24
										F__ZSt9terminatev(m)
										mBase = m.M
										v271 = m.ExcPending
										if v271 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v254)
											m.ExcVals[0] = uint64(v255)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v254)
										m.ExcVals[0] = uint64(v255)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
								if v287 == int32(1) {
									v290 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v290)
									v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
									F_my_free(m, v292)
									mBase = m.M
									v294 = m.ExcPending
									if v294 != 0 {
										m.ExcPending = 0
										m.G0 = v24
										F__ZSt9terminatev(m)
										mBase = m.M
										v300 = m.ExcPending
										if v300 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v24 + int32(320)
										return
									}
								} else {
									m.G0 = v24 + int32(320)
									return
								}
							}
						}
					}
				}
			default:
				v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))))
				if v287 == int32(1) {
					v290 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 188, 1))) = uint8(v290)
					v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
					F_my_free(m, v292)
					mBase = m.M
					v294 = m.ExcPending
					if v294 != 0 {
						m.ExcPending = 0
						m.G0 = v24
						F__ZSt9terminatev(m)
						mBase = m.M
						v300 = m.ExcPending
						if v300 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v24 + int32(320)
						return
					}
				} else {
					m.G0 = v24 + int32(320)
					return
				}
			}
		}
	}
}
func F__ZNK5Field38test_if_equality_guarantees_uniquenessEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 236, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v5)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
			v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
				v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v15)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					return base.B2i32(v11 == v19)
				}
			}
		}
	}
}
func F__ZNK5TABLE34rowid_filter_can_be_applied_to_keyEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+l1*int32(120))), 8, 4)))
	return base.B2i32(v7&int32(1536) == int32(1024))
}
func F__ZNK5mtr_t19get_already_latchedE9page_id_t15mtr_memo_type_t(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v41
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v8 = v7
	v12 = v6
	goto L5
L3:
	;
	goto L4
L4:
	;
	v41 = int32(0)
	goto L1
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(4))), 0, 4)))
	v17 = v15 & int32(-17)
	if base.B2i32(v17 != int32(2))&base.B2i32(l2 != v17) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	if v25 == l1 {
		v41 = v24
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v31 = v12 - int32(1)
	if v31 != 0 {
		v8 = v8 + int32(8)
		v12 = v31
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L9
L11:
	;
	goto L6
}
func F__ZNK6Parser12Postfix_sign3getEPbPN9Tokenizer2LSE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v41 int64
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int64
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v7 == int32(0) {
		v10 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v10)
		return v10
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
		if v15&int32(223) == int32(83) {
			v20 = int32(1)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			if v21 == int32(0) {
				v126 = v20
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v21-int32(1))), 0, 1))))
				switch v28 - int32(43) {
				case 0, 2:
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(base.B2i32(v28 == int32(45)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v34 - int32(1)
					v126 = int32(0)
				default:
					v126 = v20
				}
			}
			return v126
		} else {
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
			v50 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8764381), int32(2), base.I32_wrap_i64(v41), base.I32_wrap_i64(int64(base.Ui64(v41)>>(uint(int64(32))%64))), int32(0))
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				if v50 == int32(0) {
					v56 = int32(1)
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					if v57 == int32(0) {
						v126 = v56
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v57-int32(1))), 0, 1))))
						switch v64 - int32(32) {
						case 0, 13:
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(base.B2i32(v64 == int32(45)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v70 - int32(1)
							v126 = int32(0)
						default:
							v126 = v56
						}
					}
					return v126
				} else {
					v74 = int32(1)
					v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
					v87 = m.T0[v86].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8739182), int32(2), base.I32_wrap_i64(v78), base.I32_wrap_i64(int64(base.Ui64(v78)>>(uint(int64(32))%64))), int32(0))
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int32(0)
					} else {
						if v87 != 0 {
							v126 = v74
						} else {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							if base.Ui32(v89) < base.Ui32(int32(2)) {
								v126 = v74
							} else {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v92-int32(1))), 0, 1))))
								v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
								v98 = int32(32)
								if base.B2i32(v97 == v98)&base.B2i32(v96 == v98) == int32(0) {
									if v97 != int32(60) {
										v126 = v74
									} else {
										if v96 != int32(62) {
											v126 = v74
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(base.B2i32(v97 == int32(60)))
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v112 - int32(2)
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v116 + int32(1)
											v126 = int32(0)
										}
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(base.B2i32(v97 == int32(60)))
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v112 - int32(2)
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v116 + int32(1)
									v126 = int32(0)
								}
							}
						}
						return v126
					}
				}
			}
		}
	}
}
func F__ZNK6Parser7Integer13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 float64
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 float64
	_ = v103
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v185 int32
	_ = v185
	var v186 float64
	_ = v186
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v204 int32
	_ = v204
	var v207 float64
	_ = v207
	v10 = float64(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = v18 + v19
	goto L3
L2:
	;
	v22 = int32(0)
	goto L3
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v18, v22, int32(2))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	v28 = v26 + v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v28
	v30 = v22 - v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v30
	v32 = int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v36 = v33 - (v15 + (v16 + v17))
	if base.Ui32(v36) < base.Ui32(v30) {
		v204 = v32
		v207 = v10
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v207
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v204)
	return
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v38 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	if v28 == v22 {
		v204 = v32
		v207 = v10
		goto L6
	} else {
		goto L24
	}
L9:
	;
	v46 = v38
	v49 = v42
	v50 = v43
	goto L17
L10:
	;
	v41 = v38 + v33
	goto L12
L11:
	;
	v41 = int32(0)
	goto L12
L12:
	;
	v42 = v41 - v38
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v43 = v36 - v30
	if v43 != 0 {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v77 = v38
	v78 = v42
	goto L8
L16:
	;
	goto L15
L17:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if v59 == int32(48) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v77 = v65
	v78 = v63
	goto L8
L19:
	;
	v204 = v32
	v207 = v10
	goto L6
L20:
	;
	goto L21
L21:
	;
	v62 = int32(1)
	v63 = v49 - v62
	v65 = v46 + v62
	if v49 == v62 {
		v77 = v65
		v78 = v63
		goto L8
	} else {
		goto L22
	}
L22:
	;
	v75 = v50 - base.B2i32(v59 != int32(36))&base.B2i32(v59&int32(223) != int32(66))
	if v75 != 0 {
		v46 = v65
		v49 = v63
		v50 = v75
		goto L17
	} else {
		goto L23
	}
L23:
	;
	goto L18
L24:
	;
	v91 = int32(0)
	v94 = v77
	v95 = v78
	v96 = v91
	v98 = v91
	v103 = v10
	goto L26
L25:
	;
	v204 = v32
	v207 = v10
	goto L6
L26:
	;
	if v94 != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	if v185 == int32(0) {
		v204 = v32
		v207 = v10
		goto L6
	} else {
		goto L48
	}
L28:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v28)), 0, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v166 == int32(44) {
		goto L42
	} else {
		goto L43
	}
L29:
	;
	v163 = v136
	goto L28
L30:
	;
	v109 = v94 + v95
	goto L32
L31:
	;
	v109 = int32(0)
	goto L32
L32:
	;
	if base.Ui32(v109) <= base.Ui32(v94) {
		v136 = v94
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v112 = v94
	goto L34
L34:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	if v125 == int32(36) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v163 = v109
	goto L28
L36:
	;
	v133 = v112 + int32(1)
	if v133 != v109 {
		v112 = v133
		goto L34
	} else {
		goto L40
	}
L37:
	;
	if v125 == int32(98) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	if v125 != int32(66) {
		v136 = v112
		goto L29
	} else {
		goto L39
	}
L39:
	;
	goto L36
L40:
	;
	goto L35
L41:
	;
	v187 = int32(1)
	v193 = v96 + v187
	if v193 != v30 {
		v94 = v163 + v187
		v95 = v163 ^ int32(-1) + v109
		v96 = v193
		v98 = v185
		v103 = v186
		goto L26
	} else {
		goto L47
	}
L42:
	;
	if v165 == int32(44) {
		v185 = v98
		v186 = v103
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	if base.Ui32((v165-int32(58))&int32(255)) < base.Ui32(int32(246)) {
		goto L25
	} else {
		goto L46
	}
L45:
	;
	goto L25
L46:
	;
	v185 = v98 + int32(1)
	v186 = base.F64_add(base.F64_mul(v103, float64(10)), base.F64_convert_i32_u(v165-int32(48)))
	goto L41
L47:
	;
	goto L27
L48:
	;
	v204 = int32(0)
	v207 = v186
	goto L6
}
func F__ZNK6Schema28find_native_function_builderEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZNK21Native_functions_hash4findEP3THDRK25st_mysql_const_lex_string(m, int32(27461800), l1, l2)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK6String21print_with_conversionEPS_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(288)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = l2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v7 + int32(30)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v4
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v7+int32(8), v23, v24, v25, l2, v7+int32(4))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		v34 = int32(m.ExcTag)
		v35 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
		if v38 == int32(1) {
			v41 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v41)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			F_my_free(m, v43)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v34)
					m.ExcVals[0] = uint64(v35)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v34)
				m.ExcVals[0] = uint64(v35)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
		v32 = F__ZN6String23append_for_single_quoteEPKcm(m, l1, v30, v31)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			v34 = int32(m.ExcTag)
			v35 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
			if v38 == int32(1) {
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				F_my_free(m, v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v34)
						m.ExcVals[0] = uint64(v35)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v34)
					m.ExcVals[0] = uint64(v35)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
			if v53 == int32(1) {
				v56 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v56)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				F_my_free(m, v58)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 + int32(288)
					return
				}
			} else {
				m.G0 = v7 + int32(288)
				return
			}
		}
	}
}
func F__ZNK7ha_heap29max_supported_key_part_lengthEv(m *base.Module, l0 int32) int32 {
	return int32(3168)
}
func F__ZNK7ha_tina11auto_repairEi(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l1 == int32(145))
}
func F__ZNK7sys_var9value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	v6 = m.G0
	if l2 != int32(2) {
		v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 2))))
		if v9&int32(1023) != 0 {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if l2 == int32(3) {
				v43 = int32(60)
			} else {
				v43 = int32(56)
			}
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v43)), 0, 4)))
			v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				v60 = v46
				return v60
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			if v12 != 0 {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				m.T0[v14].(func(*base.Module, int32))(m, v12)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
					v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						v23 = int32(m.ExcTag)
						v24 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v6
						if v12 != 0 {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
							m.T0[v28].(func(*base.Module, int32))(m, v12)
							mBase = m.M
							v30 = m.ExcPending
							if v30 != 0 {
								m.ExcPending = 0
								m.G0 = v6
								F__ZSt9terminatev(m)
								mBase = m.M
								v36 = m.ExcPending
								if v36 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v23)
									m.ExcVals[0] = uint64(v24)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v23)
								m.ExcVals[0] = uint64(v24)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v12 == int32(0) {
							v60 = v21
							return v60
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
							m.T0[v51].(func(*base.Module, int32))(m, v12)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								m.ExcPending = 0
								m.G0 = v6
								F__ZSt9terminatev(m)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v60 = v21
								return v60
							}
						}
					}
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
				v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					v23 = int32(m.ExcTag)
					v24 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					if v12 != 0 {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
						m.T0[v28].(func(*base.Module, int32))(m, v12)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v23)
								m.ExcVals[0] = uint64(v24)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v23)
							m.ExcVals[0] = uint64(v24)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v12 == int32(0) {
						v60 = v21
						return v60
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
						m.T0[v51].(func(*base.Module, int32))(m, v12)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v60 = v21
							return v60
						}
					}
				}
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		if v12 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			m.T0[v14].(func(*base.Module, int32))(m, v12)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
				v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					v23 = int32(m.ExcTag)
					v24 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					if v12 != 0 {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
						m.T0[v28].(func(*base.Module, int32))(m, v12)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v23)
								m.ExcVals[0] = uint64(v24)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v23)
							m.ExcVals[0] = uint64(v24)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v12 == int32(0) {
						v60 = v21
						return v60
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
						m.T0[v51].(func(*base.Module, int32))(m, v12)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v60 = v21
							return v60
						}
					}
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				v23 = int32(m.ExcTag)
				v24 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				if v12 != 0 {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
					m.T0[v28].(func(*base.Module, int32))(m, v12)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v23)
							m.ExcVals[0] = uint64(v24)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v23)
						m.ExcVals[0] = uint64(v24)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v12 == int32(0) {
					v60 = v21
					return v60
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
					m.T0[v51].(func(*base.Module, int32))(m, v12)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v60 = v21
						return v60
					}
				}
			}
		}
	}
}
func F__ZNK8Sql_path11lex_cstringEP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v301 int32
	_ = v301
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	v4 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = v4
	v26 = v4
	goto L4
L2:
	;
	v162 = int32(1)
	goto L3
L3:
	;
	v163 = F_alloc_root(m, l2, v162)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L25
	} else {
		goto L26
	}
L4:
	;
	v33 = l1 + v26<<(uint(int32(3))%32)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v143 = int32(1)
	if base.Ui32(v139) <= base.Ui32(v143) {
		goto L22
	} else {
		goto L23
	}
L6:
	;
	v139 = v128 + v24 + int32(3)
	v141 = v26 + int32(1)
	if v141 != v15 {
		v24 = v139
		v26 = v141
		goto L4
	} else {
		goto L21
	}
L7:
	;
	v36 = v33
	goto L9
L8:
	;
	v36 = int32(17038784)
	goto L9
L9:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v37 == int32(0) {
		v128 = int32(0)
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v37) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v48 = v37 & int32(-4)
	v52 = v40
	v54 = v48
	v55, v55__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v37)
	goto L14
L12:
	;
	v90 = v37
	v92 = int32(0)
	goto L13
L13:
	;
	v104 = v92 + v40
	v105 = v37 - v92
	v106 = v90
	goto L18
L14:
	;
	v71, v71__h = base.Simd_p_fx291(m, v52, v55, v55__h, 0x6060606060606060, 0x6060606060606060, 0x100000001, 0x100000001)
	v72 = int32(4)
	v75 = v54 - v72
	if v75 != 0 {
		v52 = v52 + v72
		v54 = v75
		v55, v55__h = v71, v71__h
		goto L14
	} else {
		goto L16
	}
L15:
	;
	v78, v78__h = base.Simd_p_fx96(m, v71, v71__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v78, v78__h)
	v83 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v37 == v48 {
		v128 = v83
		goto L6
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	v90 = v83
	v92 = v48
	goto L13
L18:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
	v118 = v106 + base.B2i32(v115 == int32(96))
	v119 = int32(1)
	v122 = v105 - v119
	if v122 != 0 {
		v104 = v104 + v119
		v105 = v122
		v106 = v118
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v128 = v118
	goto L6
L20:
	;
	goto L19
L21:
	;
	goto L5
L22:
	;
	v146 = v143
	goto L24
L23:
	;
	v146 = v139
	goto L24
L24:
	;
	v162 = v146
	goto L3
L25:
	;
	return
L26:
	;
	if v163 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	if v165 == int32(0) {
		v327 = v163
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	return
L30:
	;
	v339 = v327 - base.B2i32(base.Ui32(v163) < base.Ui32(v327))
	if base.Ui32(v339) < base.Ui32(v163+v162) {
		goto L64
	} else {
		goto L65
	}
L31:
	;
	v174 = v163
	v180 = int32(0)
	goto L32
L32:
	;
	v187 = l1 + v180<<(uint(int32(3))%32)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	if v189 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v327 = v319
	goto L30
L34:
	;
	v190 = v187
	goto L36
L35:
	;
	v190 = int32(17038784)
	goto L36
L36:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4)))
	if base.Ui32(v162) < base.Ui32(v191+(int32(3)-v163+v174)) {
		v327 = v174
		goto L30
	} else {
		goto L37
	}
L37:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	if v195 == int32(8798808) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v321 = v180 + int32(1)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	if base.Ui32(v321) < base.Ui32(v322) {
		v174 = v319
		v180 = v321
		goto L32
	} else {
		goto L63
	}
L39:
	;
	if v191 != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v205 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))) = uint8(v205)
	v208 = v174 + int32(1)
	if v191 == int32(0) {
		v290 = v208
		goto L45
	} else {
		goto L46
	}
L42:
	;
	base.MemoryCopy(m, v174, int32(8798808), v191)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v200 = v174 + v191
	v201 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v201)
	v319 = v200 + int32(1)
	goto L38
L45:
	;
	v301 = int32(11360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 2))) = uint16(v301)
	v319 = v290 + int32(2)
	goto L38
L46:
	;
	v211 = int32(0)
	if v191 != int32(1) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v221 = v208
	v223 = v211
	goto L50
L48:
	;
	v265 = v208
	v267 = v211
	goto L49
L49:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+v195)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))) = uint8(v277)
	if v277 != int32(96) {
		goto L60
	} else {
		goto L61
	}
L50:
	;
	v232 = v223 + v195
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))) = uint8(v233)
	if v233 != int32(96) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v191&int32(1) == int32(0) {
		v290 = v256
		goto L45
	} else {
		goto L59
	}
L52:
	;
	v243 = v221 + int32(1)
	goto L54
L53:
	;
	v239 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1, 1))) = uint8(v239)
	v243 = v221 + int32(2)
	goto L54
L54:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+int32(1))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v246)
	if v246 != int32(96) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v256 = v243 + int32(1)
	goto L57
L56:
	;
	v252 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1, 1))) = uint8(v252)
	v256 = v243 + int32(2)
	goto L57
L57:
	;
	v258 = v223 + int32(2)
	if v191&int32(-2) != v258 {
		v221 = v256
		v223 = v258
		goto L50
	} else {
		goto L58
	}
L58:
	;
	goto L51
L59:
	;
	v265 = v256
	v267 = v258
	goto L49
L60:
	;
	v290 = v265 + int32(1)
	goto L45
L61:
	;
	goto L62
L62:
	;
	v283 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 1, 1))) = uint8(v283)
	v290 = v265 + int32(2)
	goto L45
L63:
	;
	goto L33
L64:
	;
	v342 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))) = uint8(v342)
	goto L66
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v339 - v163
	return
}
func F__ZNK8Temporal14bad_to_decimalEP10my_decimal(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(1)
	return v3
}
func F__ZNK8ha_maria10is_changedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 16, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 52, 1))))
	return v4 & int32(1)
}
func F__ZNK8ha_maria10is_crashedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 336, 2))))
	if v5&int32(2566) != 0 {
		v16 = int32(1)
	} else {
		v8 = int32(0)
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
		if v10 == v8 {
			v16 = v8
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 332, 4)))
			v16 = base.B2i32(v13 != int32(0))
		}
	}
	return v16
}
func F__ZNK9ha_myisam18max_supported_keysEv(m *base.Module, l0 int32) int32 {
	return int32(64)
}
func F__ZNKSt10bad_typeid4whatEv(m *base.Module, l0 int32) int32 {
	return int32(8666685)
}
func F__ZNKSt9bad_alloc4whatEv(m *base.Module, l0 int32) int32 {
	return int32(8698779)
}
func F__ZNKSt9exception4whatEv(m *base.Module, l0 int32) int32 {
	return int32(8548009)
}
