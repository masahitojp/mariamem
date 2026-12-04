package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE12cmp_item_fbt11store_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13, v13__h uint64
	_, _ = v13, v13__h
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v9 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v6, l1, int32(1))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v9)
		base.Simd_p_fx197(m, v6, l0)
		m.G0 = v6 + int32(16)
		return
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE13Item_copy_fbt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v13 != 0 {
		v88 = v3
		m.G0 = v10 + int32(32)
		return v88
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		if v15 != int32(16) {
			v88 = int32(0)
			m.G0 = v10 + int32(32)
			return v88
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v19 = int32(0)
			v20, v20__h = base.Simd_p_v128_load(m, v18, v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v19)
			base.Simd_p_v128_store(m, v10, int32(8), v20, v20__h)
			v28 = l1 + int32(4)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(int32(36)) < base.Ui32(v29) {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v42 = v40
				v44 = v3
				v46 = int32(680)
				for {
					v51 = v10 + int32(8) + v44
					v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v52)>>(uint(int32(4))%32)))), 9692560, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v55)
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57&int32(15)+int32(9692560))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))) = uint8(v62)
					if v46&int32(1) != 0 {
						v66 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))) = uint8(v66)
						v72 = v42 + int32(3)
					} else {
						v72 = v42 + int32(2)
					}
					v73 = int32(1)
					v76 = v44 + v73
					if v76 != int32(16) {
						v42 = v72
						v44 = v76
						v46 = int32(base.Ui32(v46) >> (uint(v73) % 32))
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
				v88 = l1
				m.G0 = v10 + int32(32)
				return v88
			} else {
				v33 = F__ZN13Binary_string10real_allocEm(m, v28, int32(37))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					if v33 == int32(0) {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
						v42 = v40
						v44 = v3
						v46 = int32(680)
						for {
							v51 = v10 + int32(8) + v44
							v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v52)>>(uint(int32(4))%32)))), 9692560, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v55)
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
							v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57&int32(15)+int32(9692560))), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))) = uint8(v62)
							if v46&int32(1) != 0 {
								v66 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))) = uint8(v66)
								v72 = v42 + int32(3)
							} else {
								v72 = v42 + int32(2)
							}
							v73 = int32(1)
							v76 = v44 + v73
							if v76 != int32(16) {
								v42 = v72
								v44 = v76
								v46 = int32(base.Ui32(v46) >> (uint(v73) % 32))
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
						v88 = l1
					} else {
						v88 = int32(0)
					}
					m.G0 = v10 + int32(32)
					return v88
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt7val_strEP6StringS6_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 1))))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 6, 1))))
	if base.Ui32(int32(128)) <= base.Ui32((int32(0)-v13)&v15) {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765688, 0, 4)))
		if v20 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765680, 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765684, 0, 4)))
			base.MemoryCopy(m, v9+v22, v12+v25, v20)
		} else {
		}
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765700, 0, 4)))
		if v29 != 0 {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765692, 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765696, 0, 4)))
			base.MemoryCopy(m, v9+v31, v12+v34, v29)
		} else {
		}
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765712, 0, 4)))
		if v38 != 0 {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765704, 0, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765708, 0, 4)))
			base.MemoryCopy(m, v9+v40, v12+v43, v38)
		} else {
		}
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765724, 0, 4)))
		if v47 != 0 {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765716, 0, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765720, 0, 4)))
			base.MemoryCopy(m, v9+v49, v12+v52, v47)
		} else {
		}
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765736, 0, 4)))
		if v56 == int32(0) {
		} else {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765728, 0, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765732, 0, 4)))
			base.MemoryCopy(m, v9+v60, v12+v63, v56)
		}
	} else {
		v66 = int32(0)
		base.Simd_p_fx0(m, v12, v9)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
	v74 = l1 + int32(4)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v75) <= base.Ui32(int32(36)) {
		v80 = F__ZN13Binary_string10real_allocEm(m, v74, int32(37))
		mBase = m.M
		v83 = m.ExcPending
		if v83 != 0 {
			return int32(0)
		} else {
			if v80 != 0 {
				v126 = int32(0)
			} else {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
				v88 = v85
				v90 = int32(0)
				v92 = int32(680)
				for {
					v94 = v90 + v9
					v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
					v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v95)>>(uint(int32(4))%32)))), 9692560, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v98)
					v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
					v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100&int32(15)+int32(9692560))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1, 1))) = uint8(v105)
					if v92&int32(1) != 0 {
						v109 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 1))) = uint8(v109)
						v115 = v88 + int32(3)
					} else {
						v115 = v88 + int32(2)
					}
					v116 = int32(1)
					v119 = v90 + v116
					if v119 != int32(16) {
						v88 = v115
						v90 = v119
						v92 = int32(base.Ui32(v92) >> (uint(v116) % 32))
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
				v126 = l1
			}
			m.G0 = v9 + int32(16)
			return v126
		}
	} else {
		v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
		v88 = v85
		v90 = int32(0)
		v92 = int32(680)
		for {
			v94 = v90 + v9
			v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
			v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v95)>>(uint(int32(4))%32)))), 9692560, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v98)
			v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
			v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100&int32(15)+int32(9692560))), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1, 1))) = uint8(v105)
			if v92&int32(1) != 0 {
				v109 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 1))) = uint8(v109)
				v115 = v88 + int32(3)
			} else {
				v115 = v88 + int32(2)
			}
			v116 = int32(1)
			v119 = v90 + v116
			if v119 != int32(16) {
				v88 = v115
				v90 = v119
				v92 = int32(base.Ui32(v92) >> (uint(v116) % 32))
				continue
			} else {
				break
			}
			break
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
		v126 = l1
		m.G0 = v9 + int32(16)
		return v126
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE14Item_cache_fbtD0Ev(m *base.Module, l0 int32) {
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
	var v19 int32
	_ = v19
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
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16937756)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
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
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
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
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE16Item_literal_fbt5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(128)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(429496729600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(22)
	v25 = base.AtomicLoad32_8u(m, int32(27751144), v4)
	if v25&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L7
L2:
	;
	v29 = F___cxa_guard_acquire(m, int32(27751144))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	if v29 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751132, 0, 4))) = int32(16935240)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27751144))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L1
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751140, 0, 4)))
	v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
	if v189 == int32(1) {
		goto L47
	} else {
		goto L48
	}
L9:
	;
	v170 = int32(m.ExcTag)
	v171 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
	if v174 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L10:
	;
	v48 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 127, 1))) = uint8(v48)
	v53 = F__ZN6String6appendEPKcm(m, l1, v10+int32(127), int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(18522012)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if base.Ui32(v57) <= base.Ui32(int32(36)) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v156 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 127, 1))) = uint8(v156)
	v161 = F__ZN6String6appendEPKcm(m, l1, v10+int32(127), int32(1))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L9
	} else {
		goto L38
	}
L13:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v119 = v118 + v110
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v120) <= base.Ui32(v119) {
		goto L27
	} else {
		goto L28
	}
L14:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	if v107 == int32(0) {
		goto L12
	} else {
		goto L26
	}
L15:
	;
	v63 = F__ZN13Binary_string10real_allocEm(m, v10+int32(4), int32(37))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L9
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v69 = v68
	v72 = int32(680)
	v73 = v4
	goto L20
L18:
	;
	if v63 != 0 {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v76 = v73 + (l0 + int32(84))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v77)>>(uint(int32(4))%32)))), 9692560, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v80)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82&int32(15)+int32(9692560))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1, 1))) = uint8(v87)
	if v72&int32(1) != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v104 = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v104
	v110 = v104
	goto L13
L22:
	;
	v91 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2, 1))) = uint8(v91)
	v97 = v69 + int32(3)
	goto L24
L23:
	;
	v97 = v69 + int32(2)
	goto L24
L24:
	;
	v98 = int32(1)
	v101 = v73 + v98
	if v101 != int32(16) {
		v69 = v97
		v72 = int32(base.Ui32(v72) >> (uint(v98) % 32))
		v73 = v101
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v110 = v107
	goto L13
L27:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v124) <= base.Ui32(int32(4095)) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v140 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v119)), 0, 1))) = uint8(v140)
	if v110 != 0 {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v130 = v124<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v130
	v132 = v130
	goto L32
L31:
	;
	v132 = v124
	goto L32
L32:
	;
	v134 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v132+v119)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L9
	} else {
		goto L33
	}
L33:
	;
	if v134 != 0 {
		goto L12
	} else {
		goto L34
	}
L34:
	;
	goto L29
L35:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v142+v143, v117, v110)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v146 + v110
	goto L12
L38:
	;
	goto L8
L39:
	;
	v177 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v177)
	goto L42
L40:
	;
	goto L41
L41:
	;
	{
		m.ExcTag = uint32(v170)
		m.ExcVals[0] = uint64(v171)
		m.ExcPending = 1
	}
	goto L3
L42:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	F_my_free(m, v179)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L3
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	v192 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v192)
	goto L50
L48:
	;
	goto L49
L49:
	;
	m.G0 = v10 + int32(128)
	return
L50:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	F_my_free(m, v194)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L49
L52:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L3
	} else {
		goto L54
	}
L53:
	;
	goto L51
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE17Item_typecast_fbt10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v16 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v8+int32(15), v14, v10)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 31, 1))) = uint8(v16)
		if v16 == int32(0) {
			v26 = F__ZN13Binary_string4copyEPKcm(m, l2, v8+int32(15), int32(16))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v28 = v26
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
				m.G0 = v8 + int32(32)
				return v28
			}
		} else {
			v28 = v10
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
			m.G0 = v8 + int32(32)
			return v28
		}
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE6in_fbt3setEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v9 + l1<<(uint(int32(4))%32)
	v16 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l2, int32(1))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v20, v20__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v12, int32(0), v20, v20__h)
		} else {
			base.Simd_p_fx473(m, v7, v12)
		}
		m.G0 = v7 + int32(32)
		return v16
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE6in_fbt7cmp_fbtEPvPKvS7_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = l2
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8))), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765840, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765848, 0, 4)))
	v25 = F_memcmp(m, v17+v19, v19+v21, v24)
	mBase = m.M
	if v25 != 0 {
		v54 = v25
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765828, 0, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765836, 0, 4)))
		v32 = F_memcmp(m, v17+v27, v21+v27, v31)
		mBase = m.M
		if v32 != 0 {
			v54 = v32
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765816, 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765824, 0, 4)))
			v39 = F_memcmp(m, v17+v34, v21+v34, v38)
			mBase = m.M
			if v39 != 0 {
				v54 = v39
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765804, 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765812, 0, 4)))
				v46 = F_memcmp(m, v17+v41, v21+v41, v45)
				mBase = m.M
				if v46 != 0 {
					v54 = v46
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765792, 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765800, 0, 4)))
					v53 = F_memcmp(m, v17+v48, v21+v48, v52)
					mBase = m.M
					v54 = v53
				}
			}
		}
	}
	m.G0 = v6 + int32(16)
	return v54
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	F__ZN5Field15make_send_fieldEP10Send_field(m, l0, l1)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		v7 = base.AtomicLoad32_8u(m, int32(27751144), int32(0))
		if v7&int32(1) != 0 {
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v25
			return
		} else {
			v11 = F___cxa_guard_acquire(m, int32(27751144))
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				if v11 == int32(0) {
					v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v25
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751132, 0, 4))) = int32(16935240)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8))) = int64(0)
					F___cxa_guard_release(m, int32(27751144))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return
					} else {
						v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751136, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v25
						return
					}
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbt10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v4 != 0 {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v13 != 0 {
			return int32(1)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			v18 = F__ZN13Binary_string4copyEPKcm(m, l2, v16, v17)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				return v18
			}
		}
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 876, 4)))
		v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 != 0 {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v13 != 0 {
					return int32(1)
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v18 = F__ZN13Binary_string4copyEPKcm(m, l2, v16, v17)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						return v18
					}
				}
			} else {
				return int32(1)
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbt11cache_valueEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v5 != 0 {
		v6 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v6)
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 596, 4)))
			v22 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32) int32)(m, v14, v11, v5, l0+int32(108))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v22)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v22)
				return base.B2i32(v5 != int32(0))
			}
		}
	} else {
		return base.B2i32(v5 != int32(0))
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbt11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v3 != 0 {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v12 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v16 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v16
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v16)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
			return l1
		}
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 876, 4)))
		v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 != 0 {
				v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v12 != 0 {
					return int32(0)
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v16 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v16
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
					return l1
				}
			} else {
				return int32(0)
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbt19val_datetime_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v3 == int32(0) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 876, 4)))
		v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int64(0)
		} else {
			return int64(0)
		}
	} else {
		return int64(0)
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE14Item_cache_fbt8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v2 == int32(0) {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 876, 4)))
		v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return float64(0)
		} else {
			return float64(0)
		}
	} else {
		return float64(0)
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13hash_not_nullEP6Hasher(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522008, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
	m.T0[v8].(func(*base.Module, int32, int32, int32, int32))(m, l1, int32(18521900), v4, int32(4))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		return
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32) {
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
		v29 = base.AtomicLoad32_8u(m, int32(27750844), int32(0))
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
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750836, 0, 4)))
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
			v33 = F___cxa_guard_acquire(m, int32(27750844))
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
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750836, 0, 4)))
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
					v37 = F__ZL5inet4v(m)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						v39 = int32(m.ExcTag)
						v40 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						F___cxa_guard_abort(m, int32(27750844))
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
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27750836, 0, 8))) = v48
						F___cxa_guard_release(m, int32(27750844))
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
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750836, 0, 4)))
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
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt6unpackEPhPKhS6_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(18521900)
	v16 = F__ZNK10StringPack6unpackEPhPKhS2_j(m, v8+int32(8), l1, l2, l3, l4)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		m.G0 = v8 + int32(16)
		return v16
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt8get_dateEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	v5, v5__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l1, int32(16), v5, v5__h)
	base.Simd_p_v128_store(m, l1, int32(0), v5, v5__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = int32(2)
	return int32(0)
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE17Item_typecast_fbt5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = F__ZN6String6appendEPKcm(m, l1, int32(8897171), int32(5))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 296, 4)))
		m.T0[v16].(func(*base.Module, int32, int32, int32))(m, v14, l1, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v21 = F__ZN6String6appendEPKcm(m, l1, int32(8919266), int32(4))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				v25 = base.AtomicLoad32_8u(m, int32(27750904), int32(0))
				if v25&int32(1) != 0 {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750896, 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750900, 0, 4)))
					v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						v48 = int32(41)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
						v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return
						} else {
							m.G0 = v7 + int32(16)
							return
						}
					}
				} else {
					v29 = F___cxa_guard_acquire(m, int32(27750904))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						if v29 == int32(0) {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750896, 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750900, 0, 4)))
							v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								v48 = int32(41)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
								v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return
								} else {
									m.G0 = v7 + int32(16)
									return
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750892, 0, 4))) = int32(16918488)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27750896, 0, 8))) = int64(0)
							F___cxa_guard_release(m, int32(27750904))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750896, 0, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750900, 0, 4)))
								v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									v48 = int32(41)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
									v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return
									} else {
										m.G0 = v7 + int32(16)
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
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt10store_textEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67 int32
	_ = v67
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v73 int32
	_ = v73
	v8 = m.G0
	v10 = v8 - int32(560)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 13, 1))))
	if v12&int32(32) != 0 {
		v21 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v10+int32(548), int32(18522012), v10, int32(40), l3, l1, l2, l2)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = F__ZN5Inet612ascii_to_fbtEPKcm(m, v10+int32(531), v10, v21)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v31 = v25
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 547, 1))) = uint8(v31)
				base.MemoryFill(m, v10+int32(4), int32(0), int32(512))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 524, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 520, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 516, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16060348)
				if v31 != 0 {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v43 == int32(0) {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 484, 4)))
						if v47 == int32(0) {
							F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v64, v64__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v63, int32(0), v64, v64__h)
								v73 = int32(1)
								m.G0 = v10 + int32(560)
								return v73
							}
						} else {
							v50 = int32(1)
							F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v53 == int32(0) {
									v73 = v50
								} else {
									v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
									v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
									v58 = v56 | v57
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v58)
									v73 = v50
								}
								m.G0 = v10 + int32(560)
								return v73
							}
						}
					} else {
						v50 = int32(1)
						F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v53 == int32(0) {
								v73 = v50
							} else {
								v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
								v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
								v58 = v56 | v57
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v58)
								v73 = v50
							}
							m.G0 = v10 + int32(560)
							return v73
						}
					}
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v69, v69__h = base.Simd_p_fx854(m, v10, v67)
					v73 = int32(0)
					m.G0 = v10 + int32(560)
					return v73
				}
			}
		}
	} else {
		v29 = F__ZN5Inet612ascii_to_fbtEPKcm(m, v10+int32(531), l1, l2)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = v29
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 547, 1))) = uint8(v31)
			base.MemoryFill(m, v10+int32(4), int32(0), int32(512))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 524, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 520, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 516, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16060348)
			if v31 != 0 {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v43 == int32(0) {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 484, 4)))
					if v47 == int32(0) {
						F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v64, v64__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v63, int32(0), v64, v64__h)
							v73 = int32(1)
							m.G0 = v10 + int32(560)
							return v73
						}
					} else {
						v50 = int32(1)
						F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v53 == int32(0) {
								v73 = v50
							} else {
								v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
								v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
								v58 = v56 | v57
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v58)
								v73 = v50
							}
							m.G0 = v10 + int32(560)
							return v73
						}
					}
				} else {
					v50 = int32(1)
					F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v10)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v53 == int32(0) {
							v73 = v50
						} else {
							v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
							v58 = v56 | v57
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v58)
							v73 = v50
						}
						m.G0 = v10 + int32(560)
						return v73
					}
				}
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v69, v69__h = base.Simd_p_fx854(m, v10, v67)
				v73 = int32(0)
				m.G0 = v10 + int32(560)
				return v73
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13hash_not_nullEP6Hasher(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522008, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
	m.T0[v8].(func(*base.Module, int32, int32, int32, int32))(m, l1, int32(18521900), v4, int32(16))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		return
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	F__ZN5Field15make_send_fieldEP10Send_field(m, l0, l1)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		v7 = base.AtomicLoad32_8u(m, int32(27750904), int32(0))
		if v7&int32(1) != 0 {
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27750896, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v25
			return
		} else {
			v11 = F___cxa_guard_acquire(m, int32(27750904))
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				if v11 == int32(0) {
					v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27750896, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v25
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750892, 0, 4))) = int32(16918488)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27750896, 0, 8))) = int64(0)
					F___cxa_guard_release(m, int32(27750904))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return
					} else {
						v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27750896, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v25
						return
					}
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt20get_equal_const_itemEP3THDRKN12Value_source7ContextEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v40 int32
	_ = v40
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l3, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))) = uint8(v12)
		v17 = int32(0)
		if v12 != 0 {
			v40 = v17
			m.G0 = v7 + int32(32)
			return v40
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v20 = F_alloc_root(m, v18, int32(100))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v20 == int32(0) {
					v40 = v17
				} else {
					v30 = F__ZN4ItemC2EP3THD(m, v20, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16919992)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = int32(16920864)
					base.Simd_p_fx200(m, v7, v30)
					v40 = v30
				}
				m.G0 = v7 + int32(32)
				return v40
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = int32(0)
	goto L1
L1:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v5)), 0, 1))))
	if v12 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return base.B2i32(v12 != int32(0))
L3:
	;
	if v7 != int32(15) {
		v7 = v7 + int32(1)
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	goto L5
}
