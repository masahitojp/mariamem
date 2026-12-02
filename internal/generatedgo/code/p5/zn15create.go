package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Create_func_abs12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(144))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(128))), 0, 4))) = int32(18767672)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18519836)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16375432)
		} else {
		}
		return v8
	}
}
func F__ZN15Create_func_md512create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44, v44__h uint64
	_, _ = v44, v44__h
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(152))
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
			v20 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v20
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(18519724)
			v41 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 2))) = uint16(v41)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			v44, v44__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v17, int32(132), v44, v44__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 2))) = uint16(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16526536)
		} else {
		}
		return v7
	}
}
func F__ZN15Create_func_oct12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int64
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(96))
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
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18519836)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 8))) = int64(10)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = int32(16265600)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16264724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = int32(2)
		} else {
		}
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v37 = F_alloc_root(m, v35, int32(96))
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v37 != 0 {
				v45 = F__ZN4ItemC2EP3THD(m, v37, l1)
				mBase = m.M
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))) = int32(18519836)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 88, 8))) = int64(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(16265600)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = int32(16264724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = int32(1)
			} else {
			}
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v61 = F_alloc_root(m, v59, int32(128))
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v61 != 0 {
					v69 = F__ZN4ItemC2EP3THD(m, v61, l1)
					mBase = m.M
					v70 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 96, 4))) = v70
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 80, 4))) = v70
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(16277044)
					v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 68, 2))))
					v78 = v76 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 68, 2))) = uint16(v78)
					v81 = F_thd_alloc(m, l1, int32(12))
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						v83 = int32(m.ExcTag)
						v84 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v87 = F__ZN16Item_basic_valueD2Ev(m, v69)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
						} else {
							{
								m.ExcTag = uint32(v83)
								m.ExcVals[0] = uint64(v84)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 84, 4))) = v81
						if v81 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 96, 4))) = int32(3)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = l2
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4))) = v11
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4))) = v37
						} else {
						}
						v98 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 112, 1))) = uint8(v98)
						v100 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 104, 8))) = v100
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 120, 8))) = v100
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(16360184)
						v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 70, 2))))
						v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 70, 2))))
						v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
						v109 = int32(39)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 2))) = uint16(v109)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(16578500)
						v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 70, 2))))
						v116 = v113 | (v106 | (v107 | v108))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 70, 2))) = uint16(v116)
						return v61
					}
				} else {
					return v61
				}
			}
		}
	}
}
func F__ZN15Create_func_sha12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44, v44__h uint64
	_, _ = v44, v44__h
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(152))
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
			v20 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v20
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(18519724)
			v41 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 2))) = uint16(v41)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			v44, v44__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v17, int32(132), v44, v44__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 2))) = uint16(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16527456)
		} else {
		}
		return v7
	}
}
