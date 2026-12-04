package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZThn116_N27sp_instr_set_ps_placeholderD1Ev(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17031924)
	v7 = l0 - int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(17031820)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v10 == int32(1) {
		v13 = m.G0
		v14 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v14)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		F_my_free(m, v16)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			m.ExcPending = 0
			m.G0 = v13
			F__ZSt9terminatev(m)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v28 = F__ZN12sp_lex_instrD2Ev(m, v7)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				return v28
			}
		}
	} else {
		v28 = F__ZN12sp_lex_instrD2Ev(m, v7)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			return v28
		}
	}
}
func F__ZThn12_N3THDD0Ev(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	v3 = m.G0
	v6 = F__ZN3THDD2Ev(m, l0-int32(12))
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		F_my_free(m, v6)
		v9 = m.ExcPending
		if v9 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	}
}
func F__ZThn132_N26Item_func_assoc_array_lastD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(132))), 0, 4))) = int32(16260496)
	v9 = l0 - int32(84)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	if v10 == int32(1) {
		v13 = m.G0
		v14 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v14)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(100))), 0, 4)))
		F_my_free(m, v18)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			m.ExcPending = 0
			m.G0 = v13
			F__ZSt9terminatev(m)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZThn152_N22Item_func_get_user_var9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZN22Item_func_get_user_var9set_valueEP3THDP11sp_rcontextPP4Item(m, l0-int32(152), l1, l0, l3)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZThn200_N3THD7get_thdEv(m *base.Module, l0 int32) int32 {
	return l0 - int32(200)
}
func F__ZThn88_N10Item_paramD1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	v5 = m.G0
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v5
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
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v37 = l0 - int32(88)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16260496)
					v41 = l0 - int32(40)
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
					if v42 == int32(1) {
						v45 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v45)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(56))), 0, 4)))
						F_my_free(m, v49)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							m.ExcPending = 0
							m.G0 = v5
							F__ZSt9terminatev(m)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return v37
						}
					} else {
						return v37
					}
				}
			} else {
				v37 = l0 - int32(88)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16260496)
				v41 = l0 - int32(40)
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
				if v42 == int32(1) {
					v45 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v45)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(56))), 0, 4)))
					F_my_free(m, v49)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						m.ExcPending = 0
						m.G0 = v5
						F__ZSt9terminatev(m)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return v37
					}
				} else {
					return v37
				}
			}
		}
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v37 = l0 - int32(88)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16260496)
				v41 = l0 - int32(40)
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
				if v42 == int32(1) {
					v45 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v45)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(56))), 0, 4)))
					F_my_free(m, v49)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						m.ExcPending = 0
						m.G0 = v5
						F__ZSt9terminatev(m)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return v37
					}
				} else {
					return v37
				}
			}
		} else {
			v37 = l0 - int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16260496)
			v41 = l0 - int32(40)
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
			if v42 == int32(1) {
				v45 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v45)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(56))), 0, 4)))
				F_my_free(m, v49)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return v37
				}
			} else {
				return v37
			}
		}
	}
}
func F__ZThn92_N32Item_splocal_assoc_array_element9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZN32Item_splocal_assoc_array_element9set_valueEP3THDP11sp_rcontextPP4Item(m, l0-int32(92), l1, l2, l3)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
