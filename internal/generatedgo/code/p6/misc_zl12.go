package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL12item_val_intP14st_mysql_valuePx(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 132, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int64)(m, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v6
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 348, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v3)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return v13
		}
	}
}
func F__ZL12item_val_strP14st_mysql_valuePcPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v11
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v4)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 148, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, v22, v9+int32(8))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v50 = int32(m.ExcTag)
		v51 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
		if v54 == int32(1) {
			v57 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v57)
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			F_my_free(m, v59)
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v50)
					m.ExcVals[0] = uint64(v51)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v50)
				m.ExcVals[0] = uint64(v51)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v27 == int32(0) {
			v71 = v4
			v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
			if v72 == int32(1) {
				v75 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v75)
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				F_my_free(m, v77)
				mBase = m.M
				v79 = m.ExcPending
				if v79 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v9 + int32(32)
					return v71
				}
			} else {
				m.G0 = v9 + int32(32)
				return v71
			}
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			if v33 != l1 {
				v39 = m.G1
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(372))), 0, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
				v46 = F_strmake_root(m, v43, v44, v45)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					v50 = int32(m.ExcTag)
					v51 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v54 == int32(1) {
						v57 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v57)
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v59)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v50)
								m.ExcVals[0] = uint64(v51)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v50)
							m.ExcVals[0] = uint64(v51)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v71 = v46
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v72 == int32(1) {
						v75 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v75)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v77)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v9 + int32(32)
							return v71
						}
					} else {
						m.G0 = v9 + int32(32)
						return v71
					}
				}
			} else {
				if base.Ui32(v11) <= base.Ui32(v31) {
					v39 = m.G1
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(372))), 0, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
					v46 = F_strmake_root(m, v43, v44, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						v50 = int32(m.ExcTag)
						v51 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v54 == int32(1) {
							v57 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v57)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v59)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v50)
									m.ExcVals[0] = uint64(v51)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v50)
								m.ExcVals[0] = uint64(v51)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v71 = v46
						v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v72 == int32(1) {
							v75 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v75)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v77)
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(32)
								return v71
							}
						} else {
							m.G0 = v9 + int32(32)
							return v71
						}
					}
				} else {
					v37 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v31)), 0, 1))) = uint8(v37)
					v71 = l1
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v72 == int32(1) {
						v75 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v75)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v77)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v9 + int32(32)
							return v71
						}
					} else {
						m.G0 = v9 + int32(32)
						return v71
					}
				}
			}
		}
	}
}
func F__ZL12join_tab_cmpPvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(144))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4)))
	if v15 == int32(0) {
		v18 = int32(1)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 604, 4)))
		if v19 == int32(0) {
			v30 = v18
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4)))
			if v22 == int32(0) {
				v30 = v18
			} else {
				v26 = v22
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 588, 4)))
				v30 = v29
			}
		}
	} else {
		v26 = v15
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 588, 4)))
		v30 = v29
	}
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 144, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 96, 4)))
	if v34 == int32(0) {
		v37 = int32(1)
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 604, 4)))
		if v38 == int32(0) {
			v50 = v37
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 4)))
			if v41 == int32(0) {
				v50 = v37
			} else {
				v44 = v41
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 136, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 588, 4)))
				v50 = v48
			}
		}
	} else {
		v44 = v34
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 136, 4)))
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 588, 4)))
		v50 = v48
	}
	if v30 != v50 {
		return base.B2i32(base.Ui32(v50) < base.Ui32(v30)) - base.B2i32(base.Ui32(v30) < base.Ui32(v50))
	} else {
		v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 248, 8)))
		v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 248, 8)))
		if base.Ui64(v57) < base.Ui64(v56) {
			return int32(1)
		} else {
			if base.Ui64(v56) < base.Ui64(v57) {
				return int32(-1)
			} else {
				if base.Ui32(v10) < base.Ui32(v9) {
					v68 = int32(-1)
				} else {
					v68 = int32(0)
				}
				if base.Ui32(v9) < base.Ui32(v10) {
					v70 = int32(1)
				} else {
					v70 = v68
				}
				return v70
			}
		}
	}
}
func F__ZL12nametestfuncP11my_xpath_stiP4ItemPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int64
	_ = v35
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v65 int64
	_ = v65
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int64
	_ = v109
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v139 int64
	_ = v139
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v183 int64
	_ = v183
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v213 int64
	_ = v213
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v255 int64
	_ = v255
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v285 int64
	_ = v285
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v329 int64
	_ = v329
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v359 int64
	_ = v359
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v403 int64
	_ = v403
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v433 int64
	_ = v433
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v475 int64
	_ = v475
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v495 int32
	_ = v495
	var v505 int64
	_ = v505
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v547 int64
	_ = v547
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v567 int32
	_ = v567
	var v577 int64
	_ = v577
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	switch l1 {
	case 0:
		v13 = F_alloc_root(m, v11, int32(800))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v13 == int32(0) {
				return int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v28 = F__ZN4ItemC2EP3THD(m, v13, v10)
				mBase = m.M
				v29 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 96, 4))) = v29
				v31 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v31
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 1))) = uint8(v29)
				v35 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 104, 8))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 120, 8))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 84, 4))) = v28 + int32(88)
				v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 2))))
				v47 = v45 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 2))) = uint16(v47)
				v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 140, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 4))) = v28 + int32(146)
				v55 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 2))) = uint16(v55)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 70, 2))) = uint16(v49)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 144, 2))) = uint16(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 352, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 340, 4))) = v28 + int32(358)
				v65 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 8))) = v65
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 356, 2))) = uint16(v31)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 576, 4))) = v28 + int32(594)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 572, 4))) = v27
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 344, 8))) = v65
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 592, 2))) = uint16(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 788, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 580, 4))) = v31
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 796, 1))) = uint8(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(16697088)
				return v28
			}
		}
	case 1:
		v89 = F_alloc_root(m, v11, int32(800))
		mBase = m.M
		v90 = m.ExcPending
		if v90 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v96 = m.ExcPending
			if v96 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v89 == int32(0) {
				return int32(0)
			} else {
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v102 = F__ZN4ItemC2EP3THD(m, v89, v10)
				mBase = m.M
				v103 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 96, 4))) = v103
				v105 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 80, 4))) = v105
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 112, 1))) = uint8(v103)
				v109 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 104, 8))) = v109
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 120, 8))) = v109
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 84, 4))) = v102 + int32(88)
				v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 68, 2))))
				v121 = v119 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 68, 2))) = uint16(v121)
				v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 140, 4))) = v105
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 128, 4))) = v102 + int32(146)
				v129 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 2))) = uint16(v129)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 70, 2))) = uint16(v123)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 144, 2))) = uint16(v105)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 352, 4))) = v105
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 340, 4))) = v102 + int32(358)
				v139 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 8))) = v139
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 356, 2))) = uint16(v105)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 576, 4))) = v102 + int32(594)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 572, 4))) = v101
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 344, 8))) = v139
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 592, 2))) = uint16(v105)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 788, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 580, 4))) = v105
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 796, 1))) = uint8(v103)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(16697088)
				return v102
			}
		}
	case 2:
		v383 = F_alloc_root(m, v11, int32(800))
		mBase = m.M
		v384 = m.ExcPending
		if v384 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v390 = m.ExcPending
			if v390 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v383 == int32(0) {
				return int32(0)
			} else {
				v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v396 = F__ZN4ItemC2EP3THD(m, v383, v10)
				mBase = m.M
				v397 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 96, 4))) = v397
				v399 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 80, 4))) = v399
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 112, 1))) = uint8(v397)
				v403 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 104, 8))) = v403
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 120, 8))) = v403
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 84, 4))) = v396 + int32(88)
				v413 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 68, 2))))
				v415 = v413 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 68, 2))) = uint16(v415)
				v417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 140, 4))) = v399
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 128, 4))) = v396 + int32(146)
				v423 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 8, 2))) = uint16(v423)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 70, 2))) = uint16(v417)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 144, 2))) = uint16(v399)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 352, 4))) = v399
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 340, 4))) = v396 + int32(358)
				v433 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 132, 8))) = v433
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 356, 2))) = uint16(v399)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 576, 4))) = v396 + int32(594)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 572, 4))) = v395
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 344, 8))) = v433
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 592, 2))) = uint16(v399)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 788, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 580, 4))) = v399
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(16698968)
				return v396
			}
		}
	default:
		v527 = F_alloc_root(m, v11, int32(800))
		mBase = m.M
		v528 = m.ExcPending
		if v528 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v534 = m.ExcPending
			if v534 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v527 == int32(0) {
				return int32(0)
			} else {
				v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v540 = F__ZN4ItemC2EP3THD(m, v527, v10)
				mBase = m.M
				v541 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 96, 4))) = v541
				v543 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 80, 4))) = v543
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 112, 1))) = uint8(v541)
				v547 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 104, 8))) = v547
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 120, 8))) = v547
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 84, 4))) = v540 + int32(88)
				v557 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 68, 2))))
				v559 = v557 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 68, 2))) = uint16(v559)
				v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 140, 4))) = v543
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 128, 4))) = v540 + int32(146)
				v567 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 8, 2))) = uint16(v567)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 70, 2))) = uint16(v561)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 144, 2))) = uint16(v543)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 352, 4))) = v543
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 340, 4))) = v540 + int32(358)
				v577 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 132, 8))) = v577
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 356, 2))) = uint16(v543)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 576, 4))) = v540 + int32(594)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 572, 4))) = v539
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 344, 8))) = v577
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 592, 2))) = uint16(v543)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 788, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 580, 4))) = v543
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 4))) = int32(16695208)
				return v540
			}
		}
	case 4:
		v235 = F_alloc_root(m, v11, int32(800))
		mBase = m.M
		v236 = m.ExcPending
		if v236 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v242 = m.ExcPending
			if v242 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v235 == int32(0) {
				return int32(0)
			} else {
				v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v248 = F__ZN4ItemC2EP3THD(m, v235, v10)
				mBase = m.M
				v249 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 96, 4))) = v249
				v251 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 80, 4))) = v251
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 112, 1))) = uint8(v249)
				v255 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 104, 8))) = v255
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 120, 8))) = v255
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 84, 4))) = v248 + int32(88)
				v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 68, 2))))
				v267 = v265 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 68, 2))) = uint16(v267)
				v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 140, 4))) = v251
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 128, 4))) = v248 + int32(146)
				v275 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 2))) = uint16(v275)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 70, 2))) = uint16(v269)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 144, 2))) = uint16(v251)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 352, 4))) = v251
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 340, 4))) = v248 + int32(358)
				v285 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 132, 8))) = v285
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 356, 2))) = uint16(v251)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 576, 4))) = v248 + int32(594)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 572, 4))) = v247
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 344, 8))) = v285
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 592, 2))) = uint16(v251)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 788, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 580, 4))) = v251
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 796, 1))) = uint8(v251)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = int32(16696144)
				return v248
			}
		}
	case 5:
		v309 = F_alloc_root(m, v11, int32(800))
		mBase = m.M
		v310 = m.ExcPending
		if v310 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v316 = m.ExcPending
			if v316 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v309 == int32(0) {
				return int32(0)
			} else {
				v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v322 = F__ZN4ItemC2EP3THD(m, v309, v10)
				mBase = m.M
				v323 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 96, 4))) = v323
				v325 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 80, 4))) = v325
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 112, 1))) = uint8(v323)
				v329 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 104, 8))) = v329
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 120, 8))) = v329
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 84, 4))) = v322 + int32(88)
				v339 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 68, 2))))
				v341 = v339 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 68, 2))) = uint16(v341)
				v343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 140, 4))) = v325
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 128, 4))) = v322 + int32(146)
				v349 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 8, 2))) = uint16(v349)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 70, 2))) = uint16(v343)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 144, 2))) = uint16(v325)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 352, 4))) = v325
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 340, 4))) = v322 + int32(358)
				v359 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 132, 8))) = v359
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 356, 2))) = uint16(v325)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 576, 4))) = v322 + int32(594)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 572, 4))) = v321
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 344, 8))) = v359
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 592, 2))) = uint16(v325)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 788, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 580, 4))) = v325
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 796, 1))) = uint8(v323)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = int32(16696144)
				return v322
			}
		}
	case 9:
		v163 = F_alloc_root(m, v11, int32(800))
		mBase = m.M
		v164 = m.ExcPending
		if v164 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v170 = m.ExcPending
			if v170 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v163 == int32(0) {
				return int32(0)
			} else {
				v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v176 = F__ZN4ItemC2EP3THD(m, v163, v10)
				mBase = m.M
				v177 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 96, 4))) = v177
				v179 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 80, 4))) = v179
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 112, 1))) = uint8(v177)
				v183 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 104, 8))) = v183
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 120, 8))) = v183
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 84, 4))) = v176 + int32(88)
				v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 68, 2))))
				v195 = v193 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 68, 2))) = uint16(v195)
				v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 140, 4))) = v179
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 128, 4))) = v176 + int32(146)
				v203 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 2))) = uint16(v203)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 70, 2))) = uint16(v197)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 144, 2))) = uint16(v179)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 352, 4))) = v179
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 340, 4))) = v176 + int32(358)
				v213 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 132, 8))) = v213
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 356, 2))) = uint16(v179)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 576, 4))) = v176 + int32(594)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 572, 4))) = v175
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 344, 8))) = v213
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 592, 2))) = uint16(v179)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 788, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 580, 4))) = v179
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(16698028)
				return v176
			}
		}
	case 12:
		v455 = F_alloc_root(m, v11, int32(800))
		mBase = m.M
		v456 = m.ExcPending
		if v456 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v462 = m.ExcPending
			if v462 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v455 == int32(0) {
				return int32(0)
			} else {
				v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v468 = F__ZN4ItemC2EP3THD(m, v455, v10)
				mBase = m.M
				v469 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 96, 4))) = v469
				v471 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 80, 4))) = v471
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 112, 1))) = uint8(v469)
				v475 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 104, 8))) = v475
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 88, 4))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 120, 8))) = v475
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 84, 4))) = v468 + int32(88)
				v485 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 68, 2))))
				v487 = v485 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 68, 2))) = uint16(v487)
				v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 140, 4))) = v471
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 128, 4))) = v468 + int32(146)
				v495 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 2))) = uint16(v495)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 70, 2))) = uint16(v489)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 144, 2))) = uint16(v471)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 352, 4))) = v471
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 340, 4))) = v468 + int32(358)
				v505 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 132, 8))) = v505
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 356, 2))) = uint16(v471)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 576, 4))) = v468 + int32(594)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 572, 4))) = v467
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 344, 8))) = v505
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 592, 2))) = uint16(v471)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 788, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 580, 4))) = v471
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4))) = int32(16694228)
				return v468
			}
		}
	}
}
