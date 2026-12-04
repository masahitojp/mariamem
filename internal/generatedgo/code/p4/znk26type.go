package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK26Type_handler_string_result13Item_eq_valueEP3THDPK19Type_cmp_attributesP4ItemS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v17 int64
	_ = v17
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v47 int32
	_ = v47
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
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	v6 = m.G0
	v8 = v6 - int32(304)
	m.G0 = v8
	v10 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4))) = v10
	v13 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v13
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 2))) = uint16(v10)
	v17 = int64(549755813888)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 160, 8))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = v8 + int32(174)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v13
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 2))) = uint16(v10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v17
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, l3, v8+int32(152))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		v59 = int32(m.ExcTag)
		v60 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
		if v63 == int32(1) {
			v66 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v66)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			F_my_free(m, v68)
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
				if v79 == int32(1) {
					v82 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v82)
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
					F_my_free(m, v84)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v59)
							m.ExcVals[0] = uint64(v60)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v59)
						m.ExcVals[0] = uint64(v60)
						m.ExcPending = 1
					}
					return int32(0)
				}
			}
		} else {
			v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
			if v79 == int32(1) {
				v82 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v82)
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
				F_my_free(m, v84)
				mBase = m.M
				v86 = m.ExcPending
				if v86 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v59)
						m.ExcVals[0] = uint64(v60)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v59)
					m.ExcVals[0] = uint64(v60)
					m.ExcPending = 1
				}
				return int32(0)
			}
		}
	} else {
		if v37 == int32(0) {
			v96 = v10
			v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
			if v99 == int32(1) {
				v102 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v102)
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				F_my_free(m, v104)
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v112 = m.ExcPending
					if v112 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
					if v113 == int32(1) {
						v116 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v116)
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
						F_my_free(m, v118)
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v126 = m.ExcPending
							if v126 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(304)
							return v96
						}
					} else {
						m.G0 = v8 + int32(304)
						return v96
					}
				}
			} else {
				v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
				if v113 == int32(1) {
					v116 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v116)
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
					F_my_free(m, v118)
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v8 + int32(304)
						return v96
					}
				} else {
					m.G0 = v8 + int32(304)
					return v96
				}
			}
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 148, 4)))
			v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, l4, v8)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				v59 = int32(m.ExcTag)
				v60 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
				if v63 == int32(1) {
					v66 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v66)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					F_my_free(m, v68)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
						if v79 == int32(1) {
							v82 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v82)
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
							F_my_free(m, v84)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v59)
									m.ExcVals[0] = uint64(v60)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v59)
								m.ExcVals[0] = uint64(v60)
								m.ExcPending = 1
							}
							return int32(0)
						}
					}
				} else {
					v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
					if v79 == int32(1) {
						v82 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v82)
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
						F_my_free(m, v84)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v59)
								m.ExcVals[0] = uint64(v60)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v59)
							m.ExcVals[0] = uint64(v60)
							m.ExcPending = 1
						}
						return int32(0)
					}
				}
			} else {
				if v43 == int32(0) {
					v96 = v10
					v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
					if v99 == int32(1) {
						v102 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v102)
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						F_my_free(m, v104)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
							if v113 == int32(1) {
								v116 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v116)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
								F_my_free(m, v118)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 + int32(304)
									return v96
								}
							} else {
								m.G0 = v8 + int32(304)
								return v96
							}
						}
					} else {
						v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
						if v113 == int32(1) {
							v116 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v116)
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
							F_my_free(m, v118)
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v126 = m.ExcPending
								if v126 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v8 + int32(304)
								return v96
							}
						} else {
							m.G0 = v8 + int32(304)
							return v96
						}
					}
				} else {
					v47 = int32(4)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
					v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, l2)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						v59 = int32(m.ExcTag)
						v60 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
						if v63 == int32(1) {
							v66 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v66)
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
							F_my_free(m, v68)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
								if v79 == int32(1) {
									v82 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v82)
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
									F_my_free(m, v84)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v59)
											m.ExcVals[0] = uint64(v60)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v59)
										m.ExcVals[0] = uint64(v60)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
							if v79 == int32(1) {
								v82 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v82)
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
								F_my_free(m, v84)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v59)
										m.ExcVals[0] = uint64(v60)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v59)
									m.ExcVals[0] = uint64(v60)
									m.ExcPending = 1
								}
								return int32(0)
							}
						}
					} else {
						v55 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v37+v47, v43+v47, v53)
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							v59 = int32(m.ExcTag)
							v60 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
							if v63 == int32(1) {
								v66 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v66)
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
								F_my_free(m, v68)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
									if v79 == int32(1) {
										v82 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v82)
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
										F_my_free(m, v84)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v92 = m.ExcPending
											if v92 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v59)
												m.ExcVals[0] = uint64(v60)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v59)
											m.ExcVals[0] = uint64(v60)
											m.ExcPending = 1
										}
										return int32(0)
									}
								}
							} else {
								v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
								if v79 == int32(1) {
									v82 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v82)
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
									F_my_free(m, v84)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v59)
											m.ExcVals[0] = uint64(v60)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v59)
										m.ExcVals[0] = uint64(v60)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							v96 = base.B2i32(v55 == int32(0))
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
							if v99 == int32(1) {
								v102 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v102)
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
								F_my_free(m, v104)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
									if v113 == int32(1) {
										v116 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v116)
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
										F_my_free(m, v118)
										mBase = m.M
										v120 = m.ExcPending
										if v120 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v126 = m.ExcPending
											if v126 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v8 + int32(304)
											return v96
										}
									} else {
										m.G0 = v8 + int32(304)
										return v96
									}
								}
							} else {
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))))
								if v113 == int32(1) {
									v116 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 1))) = uint8(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
									F_my_free(m, v118)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v126 = m.ExcPending
										if v126 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v8 + int32(304)
										return v96
									}
								} else {
									m.G0 = v8 + int32(304)
									return v96
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK26Type_handler_string_result13Item_val_boolEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 float64
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v92 float64
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(160)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = v8 + int32(74)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 148, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, l1, v8+int32(52))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		v71 = int32(m.ExcTag)
		v72 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
		if v75 == int32(1) {
			v78 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))) = uint8(v78)
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
			F_my_free(m, v80)
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v71)
					m.ExcVals[0] = uint64(v72)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v71)
				m.ExcVals[0] = uint64(v72)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v25 == int32(0) {
			v96 = v3
			v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
			if v99 == int32(1) {
				v102 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))) = uint8(v102)
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
				F_my_free(m, v104)
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v112 = m.ExcPending
					if v112 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v8 + int32(160)
					return v96
				}
			} else {
				m.G0 = v8 + int32(160)
				return v96
			}
		} else {
			v29 = m.G1
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(372))), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
			v37 = v8 + int32(16)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 104, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 72, 4)))
			v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v33, v34, v35, v37, v37|int32(4))
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				v71 = int32(m.ExcTag)
				v72 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
				if v75 == int32(1) {
					v78 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))) = uint8(v78)
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
					F_my_free(m, v80)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v71)
							m.ExcVals[0] = uint64(v72)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v71)
						m.ExcVals[0] = uint64(v72)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = v44
				v47 = int32(8757419)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v47
				v49 = int32(257)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 158, 2))) = uint16(v49)
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
				v56 = base.B2i32(v34 == v51) | base.B2i32(v53 != int32(0))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v56)
				v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 158, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 2))) = uint16(v58)
				F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v8+int32(16), v32, v8+int32(14), v47, v33, v34, v35)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					v71 = int32(m.ExcTag)
					v72 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
					if v75 == int32(1) {
						v78 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))) = uint8(v78)
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
						F_my_free(m, v80)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v71)
								m.ExcVals[0] = uint64(v72)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v71)
							m.ExcVals[0] = uint64(v72)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v92 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8)))
					v96 = base.F64_ne(v92, float64(0))
					v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
					if v99 == int32(1) {
						v102 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))) = uint8(v102)
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
						F_my_free(m, v104)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(160)
							return v96
						}
					} else {
						m.G0 = v8 + int32(160)
						return v96
					}
				}
			}
		}
	}
}
func F__ZNK26Type_handler_string_result22union_element_finalizeEP16Item_type_holder(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v7 == int32(1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(8754623)
		F_my_error(m, int32(1271), int32(0), v5)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			m.G0 = v5 + int32(16)
			return base.B2i32(v7 == int32(1))
		}
	} else {
		m.G0 = v5 + int32(16)
		return base.B2i32(v7 == int32(1))
	}
}
func F__ZNK26Type_handler_string_result32Item_decimal_notation_int_digitsEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(309)
}
func F__ZNK26Type_handler_sys_refcursor15type_collectionEv(m *base.Module, l0 int32) int32 {
	return int32(18763524)
}
func F__ZNK26Type_handler_sys_refcursor9Item_sendEP4ItemP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v5 = int32(18769776)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769776, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 480, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32, int32) int32)(m, v5, l1, l2, l3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
