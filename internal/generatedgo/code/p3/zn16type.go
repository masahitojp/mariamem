package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE12cmp_item_fbt9make_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22, v22__h uint64
	_, _ = v22, v22__h
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(28))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(18521900)
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16931696)
			v22, v22__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v6, int32(9), v22, v22__h)
		} else {
		}
		return v6
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE13Item_fbt_func7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v18 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v10+int32(15), v16, v12)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))) = uint8(v18)
		if v18 != 0 {
			v77 = v12
			v79 = v3
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v77)
			m.G0 = v10 + int32(32)
			return v79
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
			v26 = l1 + int32(4)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v27) <= base.Ui32(int32(36)) {
				v31 = F__ZN13Binary_string10real_allocEm(m, v26, int32(37))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						v77 = v12
						v79 = v3
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						v37 = v33
						v38 = int32(680)
						v39 = v3
						for {
							v42 = int32(15)
							v44 = v10 + v42 + v39
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v45)>>(uint(int32(4))%32)))), 9692560, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v48)
							v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&v42+int32(9692560))), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))) = uint8(v55)
							if v38&int32(1) != 0 {
								v59 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 1))) = uint8(v59)
								v65 = v37 + int32(3)
							} else {
								v65 = v37 + int32(2)
							}
							v66 = int32(1)
							v69 = v39 + v66
							if v69 != int32(16) {
								v37 = v65
								v38 = int32(base.Ui32(v38) >> (uint(v66) % 32))
								v39 = v69
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
						v77 = int32(0)
						v79 = l1
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v77)
					m.G0 = v10 + int32(32)
					return v79
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v37 = v33
				v38 = int32(680)
				v39 = v3
				for {
					v42 = int32(15)
					v44 = v10 + v42 + v39
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
					v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v45)>>(uint(int32(4))%32)))), 9692560, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v48)
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&v42+int32(9692560))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))) = uint8(v55)
					if v38&int32(1) != 0 {
						v59 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 1))) = uint8(v59)
						v65 = v37 + int32(3)
					} else {
						v65 = v37 + int32(2)
					}
					v66 = int32(1)
					v69 = v39 + v66
					if v69 != int32(16) {
						v37 = v65
						v38 = int32(base.Ui32(v38) >> (uint(v66) % 32))
						v39 = v69
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
				v77 = int32(0)
				v79 = l1
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v77)
				m.G0 = v10 + int32(32)
				return v79
			}
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE16Item_literal_fbt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
	v10 = l1 + int32(4)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v11) <= base.Ui32(int32(36)) {
		v15 = F__ZN13Binary_string10real_allocEm(m, v10, int32(37))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 != 0 {
				v62 = v3
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				v23 = int32(680)
				v25 = v21
				v26 = v3
				for {
					v29 = v26 + (l0 + int32(84))
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v30)>>(uint(int32(4))%32)))), 9692560, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v33)
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35&int32(15)+int32(9692560))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))) = uint8(v40)
					if v23&int32(1) != 0 {
						v44 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2, 1))) = uint8(v44)
						v50 = v25 + int32(3)
					} else {
						v50 = v25 + int32(2)
					}
					v51 = int32(1)
					v54 = v26 + v51
					if v54 != int32(16) {
						v23 = int32(base.Ui32(v23) >> (uint(v51) % 32))
						v25 = v50
						v26 = v54
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
				v62 = l1
			}
			return v62
		}
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v23 = int32(680)
		v25 = v21
		v26 = v3
		for {
			v29 = v26 + (l0 + int32(84))
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v30)>>(uint(int32(4))%32)))), 9692560, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v33)
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35&int32(15)+int32(9692560))), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))) = uint8(v40)
			if v23&int32(1) != 0 {
				v44 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2, 1))) = uint8(v44)
				v50 = v25 + int32(3)
			} else {
				v50 = v25 + int32(2)
			}
			v51 = int32(1)
			v54 = v26 + v51
			if v54 != int32(16) {
				v23 = int32(base.Ui32(v23) >> (uint(v51) % 32))
				v25 = v50
				v26 = v54
				continue
			} else {
				break
			}
			break
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
		v62 = l1
		return v62
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13hash_not_nullEP6Hasher(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765684, 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765688, 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522008, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4)))
	m.T0[v12].(func(*base.Module, int32, int32, int32, int32))(m, l1, int32(18521900), v4+v6, v9)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765696, 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765700, 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522008, 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4)))
		m.T0[v23].(func(*base.Module, int32, int32, int32, int32))(m, l1, int32(18521900), v4+v17, v20)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765708, 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765712, 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522008, 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 36, 4)))
			m.T0[v34].(func(*base.Module, int32, int32, int32, int32))(m, l1, int32(18521900), v4+v28, v31)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765720, 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765724, 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522008, 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
				m.T0[v45].(func(*base.Module, int32, int32, int32, int32))(m, l1, int32(18521900), v4+v39, v42)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765732, 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765736, 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522008, 0, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 4)))
					m.T0[v56].(func(*base.Module, int32, int32, int32, int32))(m, l1, int32(18521900), v4+v50, v53)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25, v25__h uint64
	_, _ = v25, v25__h
	v3 = l2
	v5 = m.G0
	v7 = v5 - int32(544)
	m.G0 = v7
	v10 = v7 + int32(8)
	base.MemoryFill(m, v10, int32(0), int32(516))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 536, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 528, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(16060548)
	F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v25, v25__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v24, int32(0), v25, v25__h)
		m.G0 = v7 + int32(544)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	v3 = base.AtomicLoad32_8u(m, int32(27751216), int32(0))
	if v3&int32(1) != 0 {
		return int32(27751204)
	} else {
		v7 = F___cxa_guard_acquire(m, int32(27751216))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(27751204)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751204, 0, 4))) = int32(16926180)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751208, 0, 8))) = int64(0)
				F___cxa_guard_release(m, int32(27751216))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					return int32(27751204)
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE13Item_copy_fbtD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16939800)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt12store_binaryEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v6 = m.G0
	v8 = v6 - int32(560)
	m.G0 = v8
	v11 = base.B2i32(l2 != int32(16))
	if v11 == int32(0) {
		base.Simd_p_fx472(m, l1, v8)
	} else {
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 1))) = uint8(v11)
	base.MemoryFill(m, v8+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 532, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 528, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 524, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(16060348)
	v34 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString(m, l0, v8+int32(536), v8+int32(8))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		return int32(0)
	} else {
		m.G0 = v8 + int32(560)
		return v34
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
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
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	v11 = m.G0
	v13 = v11 - int32(544)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
		v21 = v16
	} else {
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
		v21 = v20
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10364, 4)))
	if int32(2) <= v22 {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v29 = base.AtomicLoad32_8u(m, int32(27751156), int32(0))
		if v29&int32(1) != 0 {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v54 != 0 {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
				v60 = v55
			} else {
				v56 = m.G1
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
				v60 = v59
			}
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751148, 0, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
			m.T0[v66].(func(*base.Module, int32, int32))(m, v13+int32(32), l1)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				return
			} else {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
				if v26 != 0 {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
					v73 = v72
					v74 = v71
				} else {
					v73 = int32(0)
					v74 = int32(0)
				}
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2516, 4)))
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1464, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16248, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 64, 4)))
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v86
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v83
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v62
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v69
				if v74 != 0 {
					v94 = v74
				} else {
					v94 = int32(8953159)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v94
				if v73 != 0 {
					v97 = v73
				} else {
					v97 = int32(8953159)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v97
				v103 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v13+int32(32), int32(512), v80, v13)
				mBase = m.M
				v104 = m.ExcPending
				if v104 != 0 {
					return
				} else {
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), int32(1292), v13+int32(32))
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return
					} else {
						m.G0 = v13 + int32(544)
						return
					}
				}
			}
		} else {
			v33 = F___cxa_guard_acquire(m, int32(27751156))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				if v33 == int32(0) {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v54 != 0 {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
						v60 = v55
					} else {
						v56 = m.G1
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
						v60 = v59
					}
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751148, 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
					m.T0[v66].(func(*base.Module, int32, int32))(m, v13+int32(32), l1)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
						if v26 != 0 {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
							v73 = v72
							v74 = v71
						} else {
							v73 = int32(0)
							v74 = int32(0)
						}
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2516, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1464, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16248, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 64, 4)))
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v86
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v83
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v62
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v69
						if v74 != 0 {
							v94 = v74
						} else {
							v94 = int32(8953159)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v94
						if v73 != 0 {
							v97 = v73
						} else {
							v97 = int32(8953159)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v97
						v103 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v13+int32(32), int32(512), v80, v13)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return
						} else {
							F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), int32(1292), v13+int32(32))
							mBase = m.M
							v110 = m.ExcPending
							if v110 != 0 {
								return
							} else {
								m.G0 = v13 + int32(544)
								return
							}
						}
					}
				} else {
					v37 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv(m)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						v39 = int32(m.ExcTag)
						v40 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						F___cxa_guard_abort(m, int32(27751156))
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
						} else {
							{
								m.ExcTag = uint32(v39)
								m.ExcVals[0] = uint64(v40)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751148, 0, 8))) = v48
						F___cxa_guard_release(m, int32(27751156))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v54 != 0 {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
								v60 = v55
							} else {
								v56 = m.G1
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
								v60 = v59
							}
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751148, 0, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
							m.T0[v66].(func(*base.Module, int32, int32))(m, v13+int32(32), l1)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
								if v26 != 0 {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
									v73 = v72
									v74 = v71
								} else {
									v73 = int32(0)
									v74 = int32(0)
								}
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2516, 4)))
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1464, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16248, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 64, 4)))
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v86
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v83
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v62
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v69
								if v74 != 0 {
									v94 = v74
								} else {
									v94 = int32(8953159)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v94
								if v73 != 0 {
									v97 = v73
								} else {
									v97 = int32(8953159)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v97
								v103 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v13+int32(32), int32(512), v80, v13)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return
								} else {
									F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), int32(1292), v13+int32(32))
									mBase = m.M
									v110 = m.ExcPending
									if v110 != 0 {
										return
									} else {
										m.G0 = v13 + int32(544)
										return
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		m.G0 = v13 + int32(544)
		return
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	v4 = int32(0)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v5 == int32(1) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v8 == int32(0) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 484, 4)))
			if v12 == int32(0) {
				F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, l2)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v32, v32__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v31, int32(0), v32, v32__h)
					return int32(1)
				}
			} else {
				F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, l2)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v20 == int32(0) {
						v88 = int32(1)
						return v88
					} else {
						v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
						v25 = v23 | v24
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v25)
						return int32(1)
					}
				}
			}
		} else {
			F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, l2)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v20 == int32(0) {
					v88 = int32(1)
					return v88
				} else {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v25 = v23 | v24
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v25)
					return int32(1)
				}
			}
		}
	} else {
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765800, 0, 4)))
		if v39 != 0 {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765796, 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765792, 0, 4)))
			base.MemoryCopy(m, v37+v41, l1+v44, v39)
		} else {
		}
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765812, 0, 4)))
		if v48 != 0 {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765808, 0, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765804, 0, 4)))
			base.MemoryCopy(m, v37+v50, l1+v53, v48)
		} else {
		}
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765824, 0, 4)))
		if v57 != 0 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765820, 0, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765816, 0, 4)))
			base.MemoryCopy(m, v37+v59, l1+v62, v57)
		} else {
		}
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765836, 0, 4)))
		if v66 != 0 {
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765832, 0, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765828, 0, 4)))
			base.MemoryCopy(m, v37+v68, l1+v71, v66)
		} else {
		}
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765848, 0, 4)))
		if v75 == int32(0) {
			v88 = v4
		} else {
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765844, 0, 4)))
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765840, 0, 4)))
			base.MemoryCopy(m, v37+v79, l1+v82, v75)
			v88 = v4
		}
		return v88
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt6unpackEPhPKhS7_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(18521900)
	v18 = F__ZNK10StringPack6unpackEPhPKhS2_j(m, v8+int32(8), v8+v10, l2, l3, l4)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765800, 0, 4)))
		if v23 != 0 {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765796, 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765792, 0, 4)))
			base.MemoryCopy(m, l1+v25, v28+(v8+int32(16)), v23)
		} else {
		}
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765812, 0, 4)))
		if v34 != 0 {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765808, 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765804, 0, 4)))
			base.MemoryCopy(m, l1+v36, v39+(v8+int32(16)), v34)
		} else {
		}
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765824, 0, 4)))
		if v45 != 0 {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765820, 0, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765816, 0, 4)))
			base.MemoryCopy(m, l1+v47, v50+(v8+int32(16)), v45)
		} else {
		}
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765836, 0, 4)))
		if v56 != 0 {
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765832, 0, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765828, 0, 4)))
			base.MemoryCopy(m, l1+v58, v61+(v8+int32(16)), v56)
		} else {
		}
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765848, 0, 4)))
		if v67 != 0 {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765844, 0, 4)))
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765840, 0, 4)))
			base.MemoryCopy(m, l1+v69, v72+(v8+int32(16)), v67)
		} else {
		}
		m.G0 = v8 + int32(32)
		return v18
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE12cmp_item_fbt9make_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(16))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(18521900)
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 9, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16918092)
		} else {
		}
		return v6
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE13Item_copy_fbt4copyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(372))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 152, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, v3, v7, l0+int32(88))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
		return
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(1)
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	if v10&v9 != 0 {
		v57 = v9
		m.G0 = v7 + int32(16)
		return v57
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v22 = base.AtomicLoad32_8u(m, int32(27750828), int32(0))
			if v22&int32(1) != 0 {
				if v16 == int32(27750816) {
					v57 = int32(0)
					m.G0 = v7 + int32(16)
					return v57
				} else {
					v41 = int32(1)
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 284, 4)))
					v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						if v44 == int32(0) {
							v57 = v41
							m.G0 = v7 + int32(16)
							return v57
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 800, 4)))
							v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								if v50 != 0 {
									v57 = v41
									m.G0 = v7 + int32(16)
									return v57
								} else {
									v55 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(11), l0, int32(0))
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										v57 = v55
										m.G0 = v7 + int32(16)
										return v57
									}
								}
							}
						}
					}
				}
			} else {
				v26 = F___cxa_guard_acquire(m, int32(27750828))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					if v26 == int32(0) {
						if v16 == int32(27750816) {
							v57 = int32(0)
							m.G0 = v7 + int32(16)
							return v57
						} else {
							v41 = int32(1)
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 284, 4)))
							v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								if v44 == int32(0) {
									v57 = v41
									m.G0 = v7 + int32(16)
									return v57
								} else {
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 800, 4)))
									v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										return int32(0)
									} else {
										if v50 != 0 {
											v57 = v41
											m.G0 = v7 + int32(16)
											return v57
										} else {
											v55 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(11), l0, int32(0))
											mBase = m.M
											v56 = m.ExcPending
											if v56 != 0 {
												return int32(0)
											} else {
												v57 = v55
												m.G0 = v7 + int32(16)
												return v57
											}
										}
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750816, 0, 4))) = int32(16912536)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27750820, 0, 8))) = int64(0)
						F___cxa_guard_release(m, int32(27750828))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							if v16 == int32(27750816) {
								v57 = int32(0)
								m.G0 = v7 + int32(16)
								return v57
							} else {
								v41 = int32(1)
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 284, 4)))
								v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, l0)
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
									return int32(0)
								} else {
									if v44 == int32(0) {
										v57 = v41
										m.G0 = v7 + int32(16)
										return v57
									} else {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 800, 4)))
										v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v51 = m.ExcPending
										if v51 != 0 {
											return int32(0)
										} else {
											if v50 != 0 {
												v57 = v41
												m.G0 = v7 + int32(16)
												return v57
											} else {
												v55 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(11), l0, int32(0))
												mBase = m.M
												v56 = m.ExcPending
												if v56 != 0 {
													return int32(0)
												} else {
													v57 = v55
													m.G0 = v7 + int32(16)
													return v57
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
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v4 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	return l1
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE16Item_literal_fbt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v6) <= base.Ui32(int32(39)) {
		v12 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(40))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v22 = int32(0)
				return v22
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v19 = F__ZNK5Inet69to_stringEPcm(m, l0+int32(84), v18)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v19
					v22 = l1
					return v22
				}
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v19 = F__ZNK5Inet69to_stringEPcm(m, l0+int32(84), v18)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v19
			v22 = l1
			return v22
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 524, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(16060672)
	F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6+int32(8))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23, v23__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v22, int32(0), v23, v23__h)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt7val_strEP6StringS5_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = int32(0)
	v11, v11__h = base.Simd_p_v128_load(m, v9, v10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
	base.Simd_p_v128_store(m, v7, v10, v11, v11__h)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v16) <= base.Ui32(int32(39)) {
		v23 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(40))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v23 != 0 {
				v32 = int32(0)
				m.G0 = v7 + int32(16)
				return v32
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v29 = F__ZNK5Inet69to_stringEPcm(m, v7, v28)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v29
					v32 = l1
					m.G0 = v7 + int32(16)
					return v32
				}
			}
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v29 = F__ZNK5Inet69to_stringEPcm(m, v7, v28)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v29
			v32 = l1
			m.G0 = v7 + int32(16)
			return v32
		}
	}
}
