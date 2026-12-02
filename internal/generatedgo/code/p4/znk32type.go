package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK32Type_handler_general_purpose_int28partition_field_append_valueEP6StringP4ItemPK15charset_info_st28partition_value_print_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	v6 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 2))) = uint16(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(90194313216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v9 + int32(26)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v60 = int32(m.ExcTag)
		v61 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))))
		if v64 == int32(1) {
			v67 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))) = uint8(v67)
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			F_my_free(m, v69)
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v79 = m.ExcPending
				if v79 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v60)
					m.ExcVals[0] = uint64(v61)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v60)
				m.ExcVals[0] = uint64(v61)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
		v31 = F__ZN6String7set_intExbPK15charset_info_st(m, v9+int32(4), v26, int32(0), v30)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			v60 = int32(m.ExcTag)
			v61 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))))
			if v64 == int32(1) {
				v67 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))) = uint8(v67)
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				F_my_free(m, v69)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v60)
						m.ExcVals[0] = uint64(v61)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v60)
					m.ExcVals[0] = uint64(v61)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			if v33 == int32(0) {
				v97 = int32(0)
				v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))))
				if v100 == int32(1) {
					v103 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))) = uint8(v103)
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
					F_my_free(m, v105)
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v9 + int32(48)
						return v97
					}
				} else {
					m.G0 = v9 + int32(48)
					return v97
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v39 = v38 + v33
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if base.Ui32(v39) < base.Ui32(v40) {
					v85 = int32(0)
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v39)), 0, 1))) = uint8(v85)
					if v33 != 0 {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						base.MemoryCopy(m, v90+v91, v37, v33)
					} else {
					}
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v94 + v33
					v97 = v85
					v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))))
					if v100 == int32(1) {
						v103 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))) = uint8(v103)
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						F_my_free(m, v105)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v9 + int32(48)
							return v97
						}
					} else {
						m.G0 = v9 + int32(48)
						return v97
					}
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					if base.Ui32(v42) <= base.Ui32(int32(4095)) {
						v48 = v42<<(uint(int32(1))%32) + int32(128)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v48
						v50 = v48
					} else {
						v50 = v42
					}
					v54 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v50+v39)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						v60 = int32(m.ExcTag)
						v61 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))))
						if v64 == int32(1) {
							v67 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))) = uint8(v67)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							F_my_free(m, v69)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v60)
									m.ExcVals[0] = uint64(v61)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v54 == int32(0) {
							v85 = int32(0)
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v39)), 0, 1))) = uint8(v85)
							if v33 != 0 {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								base.MemoryCopy(m, v90+v91, v37, v33)
							} else {
							}
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v94 + v33
							v97 = v85
						} else {
							v97 = int32(1)
						}
						v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))))
						if v100 == int32(1) {
							v103 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 1))) = uint8(v103)
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							F_my_free(m, v105)
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(48)
								return v97
							}
						} else {
							m.G0 = v9 + int32(48)
							return v97
						}
					}
				}
			}
		}
	}
}
