package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Create_func_field13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v49 int32
	_ = v49
	var v62 int64
	_ = v62
	var v67 int64
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l3 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if int32(1) < v11 {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v25 = F_alloc_root(m, v23, int32(192))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v25 == int32(0) {
					v75 = int32(0)
					m.G0 = v9 + int32(16)
					return v75
				} else {
					v36 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v25, l1, l3)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = int32(18519836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16361128)
						v44 = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 128, 4))) = v44
						v46, v46__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v36, int32(132), v46, v46__h)
						v49 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 2))) = uint16(v49)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 152, 4))) = v44
						base.Simd_p_v128_store(m, v36, int32(156), v6, v6__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 172, 2))) = uint16(v49)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 184, 8))) = int64(1095216660481)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 180, 4))) = v44
						v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(16400492)
						v67 = v62 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v67)>>(uint(int64(32))%64))) != 0 {
							v72 = int32(-1)
						} else {
							v72 = base.I32_wrap_i64(v67)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v72
						v75 = v36
						m.G0 = v9 + int32(16)
						return v75
					}
				}
			}
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v14
			v16 = int32(0)
			F_my_error(m, int32(1582), v16, v9)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v75 = v16
				m.G0 = v9 + int32(16)
				return v75
			}
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v14
		v16 = int32(0)
		F_my_error(m, int32(1582), v16, v9)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v75 = v16
			m.G0 = v9 + int32(16)
			return v75
		}
	}
}
func F__ZN17Create_func_instr12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v70 int64
	_ = v70
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(192))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			v20 = F__ZN4ItemC2EP3THD(m, v10, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4))) = int32(2)
			v23 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = v23
			v25 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 1))) = uint8(v25)
			v27 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 8))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 8))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4))) = v20 + int32(88)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))))
			v40 = v38 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))) = uint16(v40)
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16361128)
			v50 = v43 | v42
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 70, 2))) = uint16(v50)
			v52 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 4))) = v52
			v54, v54__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v20, int32(132), v54, v54__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 2))) = uint16(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 152, 4))) = v52
			base.Simd_p_v128_store(m, v20, int32(156), v6, v6__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 172, 2))) = uint16(v23)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 8))) = int64(1095216660481)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 176, 4))) = v52
			v70 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16399572)
			v75 = v70 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(32))%64))) != 0 {
				v80 = int32(-1)
			} else {
				v80 = base.I32_wrap_i64(v75)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v80
		} else {
		}
		return v10
	}
}
func F__ZN17Create_func_least13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l3 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if int32(1) < v9 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v23 = F_alloc_root(m, v21, int32(168))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				m.ExcPending = 0
				m.G0 = v7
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
					v61 = int32(0)
					m.G0 = v7 + int32(16)
					return v61
				} else {
					v34 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v23, l1, l3)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						v40 = int32(m.ExcTag)
						v41 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v44 = F__ZN16Item_basic_valueD2Ev(m, l3)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
						} else {
							{
								m.ExcTag = uint32(v40)
								m.ExcVals[0] = uint64(v41)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(128))), 0, 4))) = int32(18767672)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 140, 4))) = int32(18519724)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 8))) = int64(0)
						v51, v51__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v34, int32(144), v51, v51__h)
						v54 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 160, 2))) = uint16(v54)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 164, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16343624)
						v61 = v34
						m.G0 = v7 + int32(16)
						return v61
					}
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v12
			v14 = int32(0)
			F_my_error(m, int32(1582), v14, v7)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v61 = v14
				m.G0 = v7 + int32(16)
				return v61
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v12
		v14 = int32(0)
		F_my_error(m, int32(1582), v14, v7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v61 = v14
			m.G0 = v7 + int32(16)
			return v61
		}
	}
}
func F__ZN17Create_func_space12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(128))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v39 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 2))) = uint16(v39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16574808)
		} else {
		}
		return v7
	}
}
