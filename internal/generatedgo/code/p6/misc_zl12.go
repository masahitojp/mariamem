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
		v11 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3))))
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
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12)) = l1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+8)) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v4
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+16)) = v11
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
			*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)) = uint8(v57)
			v59 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12))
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
			v72 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)))
			if v72 == int32(1) {
				v75 = int32(0)
				*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)) = uint8(v75)
				v77 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12))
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
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l2)))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+4))
			if v33 != l1 {
				v39 = m.G1
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(372))), 0, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+4))
				v45 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+8))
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
						*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)) = uint8(v57)
						v59 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12))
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
					v72 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)))
					if v72 == int32(1) {
						v75 = int32(0)
						*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)) = uint8(v75)
						v77 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12))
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
					v44 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+4))
					v45 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v27))+8))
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
							*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)) = uint8(v57)
							v59 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12))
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
						v72 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)))
						if v72 == int32(1) {
							v75 = int32(0)
							*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)) = uint8(v75)
							v77 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12))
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
					v72 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)))
					if v72 == int32(1) {
						v75 = int32(0)
						*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+28)) = uint8(v75)
						v77 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12))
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
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+80)) = v31
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 1))) = uint8(v29)
				v35 = int64(0)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+104)) = v35
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+88)) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 120, 8))) = v35
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28)))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+84)) = v28 + int32(88)
				v45 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v28))+68)))
				v47 = v45 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v28))+68)) = uint16(v47)
				v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 140, 4))) = v31
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+128)) = v28 + int32(146)
				v55 = int32(39)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v28))+8)) = uint16(v55)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v28))+70)) = uint16(v49)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 144, 2))) = uint16(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 352, 4))) = v31
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+340)) = v28 + int32(358)
				v65 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+132)) = v65
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 356, 2))) = uint16(v31)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+576)) = v28 + int32(594)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+572)) = v27
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v28))+344)) = v65
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 592, 2))) = uint16(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+788)) = l3
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+580)) = v31
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 796, 1))) = uint8(v31)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v28)))) = int32(16699264)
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
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+80)) = v105
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 112, 1))) = uint8(v103)
				v109 = int64(0)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v102))+104)) = v109
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+88)) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 120, 8))) = v109
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102)))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+84)) = v102 + int32(88)
				v119 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v102))+68)))
				v121 = v119 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v102))+68)) = uint16(v121)
				v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 140, 4))) = v105
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+128)) = v102 + int32(146)
				v129 = int32(39)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v102))+8)) = uint16(v129)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v102))+70)) = uint16(v123)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 144, 2))) = uint16(v105)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 352, 4))) = v105
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+340)) = v102 + int32(358)
				v139 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v102))+132)) = v139
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 356, 2))) = uint16(v105)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+576)) = v102 + int32(594)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+572)) = v101
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v102))+344)) = v139
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 592, 2))) = uint16(v105)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+788)) = l3
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102))+580)) = v105
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 796, 1))) = uint8(v103)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v102)))) = int32(16699264)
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
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396))+80)) = v399
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 112, 1))) = uint8(v397)
				v403 = int64(0)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v396))+104)) = v403
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396))+88)) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 120, 8))) = v403
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396)))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396))+84)) = v396 + int32(88)
				v413 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v396))+68)))
				v415 = v413 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v396))+68)) = uint16(v415)
				v417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 140, 4))) = v399
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396))+128)) = v396 + int32(146)
				v423 = int32(39)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v396))+8)) = uint16(v423)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v396))+70)) = uint16(v417)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 144, 2))) = uint16(v399)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 352, 4))) = v399
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396))+340)) = v396 + int32(358)
				v433 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v396))+132)) = v433
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 356, 2))) = uint16(v399)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396))+576)) = v396 + int32(594)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396))+572)) = v395
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v396))+344)) = v433
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 592, 2))) = uint16(v399)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396))+788)) = l3
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396))+580)) = v399
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v396)))) = int32(16701144)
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
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540))+80)) = v543
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 112, 1))) = uint8(v541)
				v547 = int64(0)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v540))+104)) = v547
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540))+88)) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 120, 8))) = v547
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540)))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540))+84)) = v540 + int32(88)
				v557 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v540))+68)))
				v559 = v557 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v540))+68)) = uint16(v559)
				v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 140, 4))) = v543
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540))+128)) = v540 + int32(146)
				v567 = int32(39)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v540))+8)) = uint16(v567)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v540))+70)) = uint16(v561)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 144, 2))) = uint16(v543)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 352, 4))) = v543
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540))+340)) = v540 + int32(358)
				v577 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v540))+132)) = v577
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 356, 2))) = uint16(v543)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540))+576)) = v540 + int32(594)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540))+572)) = v539
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v540))+344)) = v577
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 592, 2))) = uint16(v543)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540))+788)) = l3
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540))+580)) = v543
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v540)))) = int32(16697384)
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
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248))+80)) = v251
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 112, 1))) = uint8(v249)
				v255 = int64(0)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v248))+104)) = v255
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248))+88)) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 120, 8))) = v255
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248)))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248))+84)) = v248 + int32(88)
				v265 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v248))+68)))
				v267 = v265 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v248))+68)) = uint16(v267)
				v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 140, 4))) = v251
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248))+128)) = v248 + int32(146)
				v275 = int32(39)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v248))+8)) = uint16(v275)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v248))+70)) = uint16(v269)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 144, 2))) = uint16(v251)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 352, 4))) = v251
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248))+340)) = v248 + int32(358)
				v285 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v248))+132)) = v285
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 356, 2))) = uint16(v251)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248))+576)) = v248 + int32(594)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248))+572)) = v247
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v248))+344)) = v285
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 592, 2))) = uint16(v251)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248))+788)) = l3
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248))+580)) = v251
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 796, 1))) = uint8(v251)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v248)))) = int32(16698320)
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
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322))+80)) = v325
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 112, 1))) = uint8(v323)
				v329 = int64(0)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v322))+104)) = v329
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322))+88)) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 120, 8))) = v329
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322)))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322))+84)) = v322 + int32(88)
				v339 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v322))+68)))
				v341 = v339 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v322))+68)) = uint16(v341)
				v343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 140, 4))) = v325
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322))+128)) = v322 + int32(146)
				v349 = int32(39)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v322))+8)) = uint16(v349)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v322))+70)) = uint16(v343)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 144, 2))) = uint16(v325)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 352, 4))) = v325
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322))+340)) = v322 + int32(358)
				v359 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v322))+132)) = v359
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 356, 2))) = uint16(v325)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322))+576)) = v322 + int32(594)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322))+572)) = v321
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v322))+344)) = v359
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 592, 2))) = uint16(v325)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322))+788)) = l3
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322))+580)) = v325
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 796, 1))) = uint8(v323)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v322)))) = int32(16698320)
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
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176))+80)) = v179
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 112, 1))) = uint8(v177)
				v183 = int64(0)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v176))+104)) = v183
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176))+88)) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 120, 8))) = v183
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176)))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176))+84)) = v176 + int32(88)
				v193 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v176))+68)))
				v195 = v193 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v176))+68)) = uint16(v195)
				v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 140, 4))) = v179
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176))+128)) = v176 + int32(146)
				v203 = int32(39)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v176))+8)) = uint16(v203)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v176))+70)) = uint16(v197)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 144, 2))) = uint16(v179)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 352, 4))) = v179
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176))+340)) = v176 + int32(358)
				v213 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v176))+132)) = v213
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 356, 2))) = uint16(v179)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176))+576)) = v176 + int32(594)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176))+572)) = v175
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v176))+344)) = v213
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 592, 2))) = uint16(v179)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176))+788)) = l3
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176))+580)) = v179
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v176)))) = int32(16700204)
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
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468))+80)) = v471
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 112, 1))) = uint8(v469)
				v475 = int64(0)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v468))+104)) = v475
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468))+88)) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 120, 8))) = v475
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468)))) = int32(16362360)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468))+84)) = v468 + int32(88)
				v485 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v468))+68)))
				v487 = v485 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v468))+68)) = uint16(v487)
				v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 140, 4))) = v471
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468))+128)) = v468 + int32(146)
				v495 = int32(39)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v468))+8)) = uint16(v495)
				*(*uint16)(unsafe.Add(mBase, uint64(uint32(v468))+70)) = uint16(v489)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 144, 2))) = uint16(v471)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 352, 4))) = v471
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468))+340)) = v468 + int32(358)
				v505 = int64(824633720832)
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v468))+132)) = v505
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 356, 2))) = uint16(v471)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 584, 8))) = int64(192)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468))+576)) = v468 + int32(594)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468))+572)) = v467
				*(*int64)(unsafe.Add(mBase, uint64(uint32(v468))+344)) = v505
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 592, 2))) = uint16(v471)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 792, 4))) = l4
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468))+788)) = l3
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468))+580)) = v471
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v468)))) = int32(16696404)
				return v468
			}
		}
	}
}
func F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb(m *base.Module, l0 int32, l1 int32, l2 float32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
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
	var v91 float64
	_ = v91
	var v92 float64
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 float64
	_ = v97
	var v98 float64
	_ = v98
	var v99 int32
	_ = v99
	var v108 float64
	_ = v108
	var v109 float64
	_ = v109
	var v111 float64
	_ = v111
	var v112 int32
	_ = v112
	var v123 int32
	_ = v123
	var v125 float64
	_ = v125
	var v127 float64
	_ = v127
	var v131 float64
	_ = v131
	var v132 float64
	_ = v132
	var v135 float64
	_ = v135
	var v138 float64
	_ = v138
	var v143 float64
	_ = v143
	var v146 float64
	_ = v146
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v252 int64
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v319 int64
	_ = v319
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v337 int32
	_ = v337
	var v338 int64
	_ = v338
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v354 int64
	_ = v354
	var v357, v357__h uint64
	_, _ = v357, v357__h
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v390 float32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v410 int32
	_ = v410
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v475, v475__h uint64
	_, _ = v475, v475__h
	var v510 int32
	_ = v510
	var v511, v511__h uint64
	_, _ = v511, v511__h
	var v514, v514__h uint64
	_, _ = v514, v514__h
	var v517, v517__h uint64
	_, _ = v517, v517__h
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v528 int64
	_ = v528
	var v538 int64
	_ = v538
	var v560 int32
	_ = v560
	var v580 int32
	_ = v580
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int64
	_ = v593
	var v595 int32
	_ = v595
	var v633 int64
	_ = v633
	var v634 int64
	_ = v634
	var v636 int64
	_ = v636
	var v637 int32
	_ = v637
	var v642 int32
	_ = v642
	var v651 int64
	_ = v651
	var v704 float32
	_ = v704
	var v740 float32
	_ = v740
	var v741 float32
	_ = v741
	var v742 float32
	_ = v742
	var v743 float32
	_ = v743
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v768 float32
	_ = v768
	var v771 float32
	_ = v771
	var v772 float32
	_ = v772
	var v773 float32
	_ = v773
	var v776 float32
	_ = v776
	var v778 float32
	_ = v778
	var v784 float32
	_ = v784
	var v796 float32
	_ = v796
	var v797 float32
	_ = v797
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 float32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v817 int32
	_ = v817
	var v822 int32
	_ = v822
	var v827 int32
	_ = v827
	var v830 int32
	_ = v830
	var v833 float32
	_ = v833
	var v834 int32
	_ = v834
	var v835 float64
	_ = v835
	var v837 float32
	_ = v837
	var v842 int32
	_ = v842
	var v843 float64
	_ = v843
	var v844 float32
	_ = v844
	var v845 int32
	_ = v845
	var v847 float64
	_ = v847
	var v850 int32
	_ = v850
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 float32
	_ = v858
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v869 int32
	_ = v869
	var v870 int64
	_ = v870
	var v872 int64
	_ = v872
	var v875 int64
	_ = v875
	var v881 int64
	_ = v881
	var v882 int64
	_ = v882
	var v889 int64
	_ = v889
	var v892 int64
	_ = v892
	var v894 int32
	_ = v894
	var v899 int64
	_ = v899
	var v904 int64
	_ = v904
	var v905 int32
	_ = v905
	var v906 int64
	_ = v906
	var v915 int32
	_ = v915
	var v916 int64
	_ = v916
	var v924 int64
	_ = v924
	var v927 int64
	_ = v927
	var v929 int64
	_ = v929
	var v932 int64
	_ = v932
	var v938 int64
	_ = v938
	var v939 int64
	_ = v939
	var v946 int64
	_ = v946
	var v949 int64
	_ = v949
	var v951 int32
	_ = v951
	var v956 int64
	_ = v956
	var v961 int64
	_ = v961
	var v962 int32
	_ = v962
	var v963 int64
	_ = v963
	var v972 int32
	_ = v972
	var v973 int64
	_ = v973
	var v981 int64
	_ = v981
	var v984 int64
	_ = v984
	var v986 int64
	_ = v986
	var v989 int64
	_ = v989
	var v995 int64
	_ = v995
	var v996 int64
	_ = v996
	var v1003 int64
	_ = v1003
	var v1006 int64
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1013 int64
	_ = v1013
	var v1018 int64
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1020 int64
	_ = v1020
	var v1029 int32
	_ = v1029
	var v1030 int64
	_ = v1030
	var v1038 int64
	_ = v1038
	var v1041 int64
	_ = v1041
	var v1043 int64
	_ = v1043
	var v1046 int64
	_ = v1046
	var v1052 int64
	_ = v1052
	var v1053 int64
	_ = v1053
	var v1060 int64
	_ = v1060
	var v1063 int64
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1070 int64
	_ = v1070
	var v1075 int64
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1077 int64
	_ = v1077
	var v1086 int32
	_ = v1086
	var v1087 int64
	_ = v1087
	var v1095 int64
	_ = v1095
	var v1098 int64
	_ = v1098
	var v1100 int64
	_ = v1100
	var v1103 int64
	_ = v1103
	var v1109 int64
	_ = v1109
	var v1110 int64
	_ = v1110
	var v1117 int64
	_ = v1117
	var v1120 int64
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1127 int64
	_ = v1127
	var v1132 int64
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1134 int64
	_ = v1134
	var v1143 int32
	_ = v1143
	var v1144 int64
	_ = v1144
	var v1152 int64
	_ = v1152
	var v1155 int64
	_ = v1155
	var v1157 int64
	_ = v1157
	var v1160 int64
	_ = v1160
	var v1166 int64
	_ = v1166
	var v1167 int64
	_ = v1167
	var v1174 int64
	_ = v1174
	var v1177 int64
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1184 int64
	_ = v1184
	var v1189 int64
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1191 int64
	_ = v1191
	var v1200 int32
	_ = v1200
	var v1201 int64
	_ = v1201
	var v1209 int64
	_ = v1209
	var v1212 int64
	_ = v1212
	var v1214 int64
	_ = v1214
	var v1217 int64
	_ = v1217
	var v1223 int64
	_ = v1223
	var v1224 int64
	_ = v1224
	var v1231 int64
	_ = v1231
	var v1234 int64
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1241 int64
	_ = v1241
	var v1246 int64
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1248 int64
	_ = v1248
	var v1257 int32
	_ = v1257
	var v1258 int64
	_ = v1258
	var v1266 int64
	_ = v1266
	var v1269 int64
	_ = v1269
	var v1271 int64
	_ = v1271
	var v1274 int64
	_ = v1274
	var v1280 int64
	_ = v1280
	var v1281 int64
	_ = v1281
	var v1288 int64
	_ = v1288
	var v1291 int64
	_ = v1291
	var v1293 int32
	_ = v1293
	var v1298 int64
	_ = v1298
	var v1303 int64
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1305 int64
	_ = v1305
	var v1314 int32
	_ = v1314
	var v1315 int64
	_ = v1315
	var v1323 int64
	_ = v1323
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1330 int32
	_ = v1330
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1341 float32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1346 int32
	_ = v1346
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1359 int32
	_ = v1359
	var v1364 int32
	_ = v1364
	var v1367 int32
	_ = v1367
	var v1370 float32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1372 float64
	_ = v1372
	var v1374 float32
	_ = v1374
	var v1379 int32
	_ = v1379
	var v1380 float64
	_ = v1380
	var v1381 float32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1384 float64
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1389 int32
	_ = v1389
	var v1390 int64
	_ = v1390
	var v1392 int64
	_ = v1392
	var v1401 int64
	_ = v1401
	var v1402 int64
	_ = v1402
	var v1409 int64
	_ = v1409
	var v1412 int64
	_ = v1412
	var v1419 int64
	_ = v1419
	var v1424 int64
	_ = v1424
	var v1432 int64
	_ = v1432
	var v1433 int64
	_ = v1433
	var v1435 int64
	_ = v1435
	var v1444 int64
	_ = v1444
	var v1445 int64
	_ = v1445
	var v1452 int64
	_ = v1452
	var v1455 int64
	_ = v1455
	var v1462 int64
	_ = v1462
	var v1467 int64
	_ = v1467
	var v1475 int64
	_ = v1475
	var v1476 int64
	_ = v1476
	var v1478 int64
	_ = v1478
	var v1480 int64
	_ = v1480
	var v1489 int64
	_ = v1489
	var v1490 int64
	_ = v1490
	var v1497 int64
	_ = v1497
	var v1500 int64
	_ = v1500
	var v1507 int64
	_ = v1507
	var v1512 int64
	_ = v1512
	var v1520 int64
	_ = v1520
	var v1521 int64
	_ = v1521
	var v1523 int64
	_ = v1523
	var v1526 int64
	_ = v1526
	var v1530 int64
	_ = v1530
	var v1532 int64
	_ = v1532
	var v1541 int64
	_ = v1541
	var v1542 int64
	_ = v1542
	var v1549 int64
	_ = v1549
	var v1552 int64
	_ = v1552
	var v1559 int64
	_ = v1559
	var v1564 int64
	_ = v1564
	var v1572 int64
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1577 int64
	_ = v1577
	var v1584 int64
	_ = v1584
	var v1586 int64
	_ = v1586
	var v1595 int64
	_ = v1595
	var v1596 int64
	_ = v1596
	var v1603 int64
	_ = v1603
	var v1606 int64
	_ = v1606
	var v1613 int64
	_ = v1613
	var v1618 int64
	_ = v1618
	var v1626 int64
	_ = v1626
	var v1627 int64
	_ = v1627
	var v1630 int64
	_ = v1630
	var v1634 int32
	_ = v1634
	var v1637 int64
	_ = v1637
	var v1639 int32
	_ = v1639
	var v1650 int64
	_ = v1650
	var v1653 int64
	_ = v1653
	var v1655 int64
	_ = v1655
	var v1664 int64
	_ = v1664
	var v1665 int64
	_ = v1665
	var v1672 int64
	_ = v1672
	var v1675 int64
	_ = v1675
	var v1682 int64
	_ = v1682
	var v1687 int64
	_ = v1687
	var v1695 int64
	_ = v1695
	var v1696 int64
	_ = v1696
	var v1700 int32
	_ = v1700
	var v1703 int64
	_ = v1703
	var v1705 int32
	_ = v1705
	var v1714 int64
	_ = v1714
	var v1717 int64
	_ = v1717
	var v1719 int64
	_ = v1719
	var v1728 int64
	_ = v1728
	var v1729 int64
	_ = v1729
	var v1736 int64
	_ = v1736
	var v1739 int64
	_ = v1739
	var v1746 int64
	_ = v1746
	var v1751 int64
	_ = v1751
	var v1759 int64
	_ = v1759
	var v1760 int64
	_ = v1760
	var v1764 int32
	_ = v1764
	var v1767 int64
	_ = v1767
	var v1769 int32
	_ = v1769
	var v1784 int64
	_ = v1784
	var v1787 int64
	_ = v1787
	var v1789 int64
	_ = v1789
	var v1798 int64
	_ = v1798
	var v1799 int64
	_ = v1799
	var v1806 int64
	_ = v1806
	var v1809 int64
	_ = v1809
	var v1816 int64
	_ = v1816
	var v1821 int64
	_ = v1821
	var v1829 int64
	_ = v1829
	var v1837 int64
	_ = v1837
	var v1839 int32
	_ = v1839
	var v1849 int32
	_ = v1849
	var v1867 int32
	_ = v1867
	var v1884 float32
	_ = v1884
	var v1908 int32
	_ = v1908
	var v1909 int32
	_ = v1909
	var v1910 int32
	_ = v1910
	var v1913 int32
	_ = v1913
	var v1914 int32
	_ = v1914
	var v1915 int32
	_ = v1915
	var v1918 int32
	_ = v1918
	var v1919 int32
	_ = v1919
	var v1920 int32
	_ = v1920
	var v1921 int32
	_ = v1921
	var v1924 float32
	_ = v1924
	var v1925 int32
	_ = v1925
	var v1926 int32
	_ = v1926
	var v1927 int32
	_ = v1927
	var v1929 int32
	_ = v1929
	var v1933 int32
	_ = v1933
	var v1934 int32
	_ = v1934
	var v1938 int32
	_ = v1938
	var v1945 int32
	_ = v1945
	var v1946 int32
	_ = v1946
	var v1950 int32
	_ = v1950
	var v1953, v1953__h uint64
	_, _ = v1953, v1953__h
	var v1988 int32
	_ = v1988
	var v1989, v1989__h uint64
	_, _ = v1989, v1989__h
	var v1992, v1992__h uint64
	_, _ = v1992, v1992__h
	var v1995, v1995__h uint64
	_, _ = v1995, v1995__h
	var v1996 int32
	_ = v1996
	var v2001 int32
	_ = v2001
	var v2006 int64
	_ = v2006
	var v2016 int64
	_ = v2016
	var v2031 int32
	_ = v2031
	var v2058 int32
	_ = v2058
	var v2068 int32
	_ = v2068
	var v2069 int32
	_ = v2069
	var v2071 int64
	_ = v2071
	var v2073 int32
	_ = v2073
	var v2111 int64
	_ = v2111
	var v2112 int64
	_ = v2112
	var v2114 int64
	_ = v2114
	var v2115 int32
	_ = v2115
	var v2120 int32
	_ = v2120
	var v2129 int64
	_ = v2129
	var v2189 float32
	_ = v2189
	var v2218 float32
	_ = v2218
	var v2219 float32
	_ = v2219
	var v2220 float32
	_ = v2220
	var v2221 int32
	_ = v2221
	var v2223 int32
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2230 int32
	_ = v2230
	var v2231 int32
	_ = v2231
	var v2232 float32
	_ = v2232
	var v2233 int32
	_ = v2233
	var v2234 int32
	_ = v2234
	var v2235 int32
	_ = v2235
	var v2238 float32
	_ = v2238
	var v2246 int32
	_ = v2246
	var v2252 int32
	_ = v2252
	var v2253 int32
	_ = v2253
	var v2257 int32
	_ = v2257
	var v2260, v2260__h uint64
	_, _ = v2260, v2260__h
	var v2295 int32
	_ = v2295
	var v2296, v2296__h uint64
	_, _ = v2296, v2296__h
	var v2299, v2299__h uint64
	_, _ = v2299, v2299__h
	var v2302, v2302__h uint64
	_, _ = v2302, v2302__h
	var v2303 int32
	_ = v2303
	var v2308 int32
	_ = v2308
	var v2313 int64
	_ = v2313
	var v2323 int64
	_ = v2323
	var v2333 int32
	_ = v2333
	var v2365 int32
	_ = v2365
	var v2375 int32
	_ = v2375
	var v2376 int32
	_ = v2376
	var v2378 int64
	_ = v2378
	var v2380 int32
	_ = v2380
	var v2418 int64
	_ = v2418
	var v2419 int64
	_ = v2419
	var v2421 int64
	_ = v2421
	var v2422 int32
	_ = v2422
	var v2427 int32
	_ = v2427
	var v2436 int64
	_ = v2436
	var v2503 float32
	_ = v2503
	var v2525 float32
	_ = v2525
	var v2532 float32
	_ = v2532
	var v2541 int32
	_ = v2541
	var v2548, v2548__h uint64
	_, _ = v2548, v2548__h
	var v2583 int32
	_ = v2583
	var v2584 int32
	_ = v2584
	var v2586 int32
	_ = v2586
	var v2587, v2587__h uint64
	_, _ = v2587, v2587__h
	var v2589 int32
	_ = v2589
	var v2593, v2593__h uint64
	_, _ = v2593, v2593__h
	var v2596 int32
	_ = v2596
	var v2599, v2599__h uint64
	_, _ = v2599, v2599__h
	var v2604, v2604__h uint64
	_, _ = v2604, v2604__h
	var v2608, v2608__h uint64
	_, _ = v2608, v2608__h
	var v2610 int32
	_ = v2610
	var v2614 float32
	_ = v2614
	var v2620 float32
	_ = v2620
	var v2622 float32
	_ = v2622
	var v2623 float32
	_ = v2623
	var v2629 float32
	_ = v2629
	var v2635 int32
	_ = v2635
	var v2640 int32
	_ = v2640
	var v2646 int32
	_ = v2646
	var v2647 int32
	_ = v2647
	var v2651 int32
	_ = v2651
	var v2654, v2654__h uint64
	_, _ = v2654, v2654__h
	var v2689 int32
	_ = v2689
	var v2690, v2690__h uint64
	_, _ = v2690, v2690__h
	var v2693, v2693__h uint64
	_, _ = v2693, v2693__h
	var v2696, v2696__h uint64
	_, _ = v2696, v2696__h
	var v2697 int32
	_ = v2697
	var v2702 int32
	_ = v2702
	var v2707 int64
	_ = v2707
	var v2717 int64
	_ = v2717
	var v2727 int32
	_ = v2727
	var v2758 int32
	_ = v2758
	var v2771 int32
	_ = v2771
	var v2772 int32
	_ = v2772
	var v2774 int64
	_ = v2774
	var v2776 int32
	_ = v2776
	var v2814 int64
	_ = v2814
	var v2815 int64
	_ = v2815
	var v2817 int64
	_ = v2817
	var v2818 int32
	_ = v2818
	var v2823 int32
	_ = v2823
	var v2832 int64
	_ = v2832
	var v2886 float32
	_ = v2886
	var v2923 float32
	_ = v2923
	var v2924 float32
	_ = v2924
	var v2926 float32
	_ = v2926
	var v2928 float64
	_ = v2928
	var v2934 int64
	_ = v2934
	var v2936 int64
	_ = v2936
	var v2938 float64
	_ = v2938
	var v2939 float64
	_ = v2939
	var v2941 float64
	_ = v2941
	var v2944 float64
	_ = v2944
	var v2962 float32
	_ = v2962
	var v2998 int32
	_ = v2998
	var v3000 int32
	_ = v3000
	var v3001 int32
	_ = v3001
	var v3007 int32
	_ = v3007
	var v3010 int32
	_ = v3010
	var v3018 int32
	_ = v3018
	var v3026 int32
	_ = v3026
	var v3027 int64
	_ = v3027
	var v3029 int64
	_ = v3029
	var v3032 int64
	_ = v3032
	var v3038 int64
	_ = v3038
	var v3039 int64
	_ = v3039
	var v3046 int64
	_ = v3046
	var v3049 int64
	_ = v3049
	var v3051 int32
	_ = v3051
	var v3056 int64
	_ = v3056
	var v3061 int64
	_ = v3061
	var v3062 int32
	_ = v3062
	var v3063 int64
	_ = v3063
	var v3072 int32
	_ = v3072
	var v3073 int64
	_ = v3073
	var v3081 int64
	_ = v3081
	var v3084 int64
	_ = v3084
	var v3086 int64
	_ = v3086
	var v3089 int64
	_ = v3089
	var v3095 int64
	_ = v3095
	var v3096 int64
	_ = v3096
	var v3103 int64
	_ = v3103
	var v3106 int64
	_ = v3106
	var v3108 int32
	_ = v3108
	var v3113 int64
	_ = v3113
	var v3118 int64
	_ = v3118
	var v3119 int32
	_ = v3119
	var v3120 int64
	_ = v3120
	var v3129 int32
	_ = v3129
	var v3130 int64
	_ = v3130
	var v3138 int64
	_ = v3138
	var v3141 int64
	_ = v3141
	var v3143 int64
	_ = v3143
	var v3146 int64
	_ = v3146
	var v3152 int64
	_ = v3152
	var v3153 int64
	_ = v3153
	var v3160 int64
	_ = v3160
	var v3163 int64
	_ = v3163
	var v3165 int32
	_ = v3165
	var v3170 int64
	_ = v3170
	var v3175 int64
	_ = v3175
	var v3176 int32
	_ = v3176
	var v3177 int64
	_ = v3177
	var v3186 int32
	_ = v3186
	var v3187 int64
	_ = v3187
	var v3195 int64
	_ = v3195
	var v3198 int64
	_ = v3198
	var v3200 int64
	_ = v3200
	var v3203 int64
	_ = v3203
	var v3209 int64
	_ = v3209
	var v3210 int64
	_ = v3210
	var v3217 int64
	_ = v3217
	var v3220 int64
	_ = v3220
	var v3222 int32
	_ = v3222
	var v3227 int64
	_ = v3227
	var v3232 int64
	_ = v3232
	var v3233 int32
	_ = v3233
	var v3234 int64
	_ = v3234
	var v3243 int32
	_ = v3243
	var v3244 int64
	_ = v3244
	var v3252 int64
	_ = v3252
	var v3255 int64
	_ = v3255
	var v3257 int64
	_ = v3257
	var v3260 int64
	_ = v3260
	var v3266 int64
	_ = v3266
	var v3267 int64
	_ = v3267
	var v3274 int64
	_ = v3274
	var v3277 int64
	_ = v3277
	var v3279 int32
	_ = v3279
	var v3284 int64
	_ = v3284
	var v3289 int64
	_ = v3289
	var v3290 int32
	_ = v3290
	var v3291 int64
	_ = v3291
	var v3300 int32
	_ = v3300
	var v3301 int64
	_ = v3301
	var v3309 int64
	_ = v3309
	var v3312 int64
	_ = v3312
	var v3314 int64
	_ = v3314
	var v3317 int64
	_ = v3317
	var v3323 int64
	_ = v3323
	var v3324 int64
	_ = v3324
	var v3331 int64
	_ = v3331
	var v3334 int64
	_ = v3334
	var v3336 int32
	_ = v3336
	var v3341 int64
	_ = v3341
	var v3346 int64
	_ = v3346
	var v3347 int32
	_ = v3347
	var v3348 int64
	_ = v3348
	var v3357 int32
	_ = v3357
	var v3358 int64
	_ = v3358
	var v3366 int64
	_ = v3366
	var v3369 int64
	_ = v3369
	var v3371 int64
	_ = v3371
	var v3374 int64
	_ = v3374
	var v3380 int64
	_ = v3380
	var v3381 int64
	_ = v3381
	var v3388 int64
	_ = v3388
	var v3391 int64
	_ = v3391
	var v3393 int32
	_ = v3393
	var v3398 int64
	_ = v3398
	var v3403 int64
	_ = v3403
	var v3404 int32
	_ = v3404
	var v3405 int64
	_ = v3405
	var v3414 int32
	_ = v3414
	var v3415 int64
	_ = v3415
	var v3423 int64
	_ = v3423
	var v3426 int64
	_ = v3426
	var v3428 int64
	_ = v3428
	var v3431 int64
	_ = v3431
	var v3437 int64
	_ = v3437
	var v3438 int64
	_ = v3438
	var v3445 int64
	_ = v3445
	var v3448 int64
	_ = v3448
	var v3450 int32
	_ = v3450
	var v3455 int64
	_ = v3455
	var v3460 int64
	_ = v3460
	var v3461 int32
	_ = v3461
	var v3462 int64
	_ = v3462
	var v3471 int32
	_ = v3471
	var v3472 int64
	_ = v3472
	var v3480 int64
	_ = v3480
	var v3485 int32
	_ = v3485
	var v3489 float32
	_ = v3489
	var v3494 int32
	_ = v3494
	var v3495 int32
	_ = v3495
	var v3503 int32
	_ = v3503
	var v3504 int32
	_ = v3504
	var v3505 int32
	_ = v3505
	var v3508 float32
	_ = v3508
	var v3509 int32
	_ = v3509
	var v3510 int32
	_ = v3510
	var v3511 float32
	_ = v3511
	var v3520 int32
	_ = v3520
	var v3527 int32
	_ = v3527
	var v3535 int32
	_ = v3535
	var v3543 int32
	_ = v3543
	var v3544 int64
	_ = v3544
	var v3546 int64
	_ = v3546
	var v3549 int64
	_ = v3549
	var v3555 int64
	_ = v3555
	var v3556 int64
	_ = v3556
	var v3563 int64
	_ = v3563
	var v3566 int64
	_ = v3566
	var v3568 int32
	_ = v3568
	var v3573 int64
	_ = v3573
	var v3578 int64
	_ = v3578
	var v3579 int32
	_ = v3579
	var v3580 int64
	_ = v3580
	var v3589 int32
	_ = v3589
	var v3590 int64
	_ = v3590
	var v3598 int64
	_ = v3598
	var v3601 int64
	_ = v3601
	var v3603 int64
	_ = v3603
	var v3606 int64
	_ = v3606
	var v3612 int64
	_ = v3612
	var v3613 int64
	_ = v3613
	var v3620 int64
	_ = v3620
	var v3623 int64
	_ = v3623
	var v3625 int32
	_ = v3625
	var v3630 int64
	_ = v3630
	var v3635 int64
	_ = v3635
	var v3636 int32
	_ = v3636
	var v3637 int64
	_ = v3637
	var v3646 int32
	_ = v3646
	var v3647 int64
	_ = v3647
	var v3655 int64
	_ = v3655
	var v3658 int64
	_ = v3658
	var v3660 int64
	_ = v3660
	var v3663 int64
	_ = v3663
	var v3669 int64
	_ = v3669
	var v3670 int64
	_ = v3670
	var v3677 int64
	_ = v3677
	var v3680 int64
	_ = v3680
	var v3682 int32
	_ = v3682
	var v3687 int64
	_ = v3687
	var v3692 int64
	_ = v3692
	var v3693 int32
	_ = v3693
	var v3694 int64
	_ = v3694
	var v3703 int32
	_ = v3703
	var v3704 int64
	_ = v3704
	var v3712 int64
	_ = v3712
	var v3715 int64
	_ = v3715
	var v3717 int64
	_ = v3717
	var v3720 int64
	_ = v3720
	var v3726 int64
	_ = v3726
	var v3727 int64
	_ = v3727
	var v3734 int64
	_ = v3734
	var v3737 int64
	_ = v3737
	var v3739 int32
	_ = v3739
	var v3744 int64
	_ = v3744
	var v3749 int64
	_ = v3749
	var v3750 int32
	_ = v3750
	var v3751 int64
	_ = v3751
	var v3760 int32
	_ = v3760
	var v3761 int64
	_ = v3761
	var v3769 int64
	_ = v3769
	var v3772 int64
	_ = v3772
	var v3774 int64
	_ = v3774
	var v3777 int64
	_ = v3777
	var v3783 int64
	_ = v3783
	var v3784 int64
	_ = v3784
	var v3791 int64
	_ = v3791
	var v3794 int64
	_ = v3794
	var v3796 int32
	_ = v3796
	var v3801 int64
	_ = v3801
	var v3806 int64
	_ = v3806
	var v3807 int32
	_ = v3807
	var v3808 int64
	_ = v3808
	var v3817 int32
	_ = v3817
	var v3818 int64
	_ = v3818
	var v3826 int64
	_ = v3826
	var v3829 int64
	_ = v3829
	var v3831 int64
	_ = v3831
	var v3834 int64
	_ = v3834
	var v3840 int64
	_ = v3840
	var v3841 int64
	_ = v3841
	var v3848 int64
	_ = v3848
	var v3851 int64
	_ = v3851
	var v3853 int32
	_ = v3853
	var v3858 int64
	_ = v3858
	var v3863 int64
	_ = v3863
	var v3864 int32
	_ = v3864
	var v3865 int64
	_ = v3865
	var v3874 int32
	_ = v3874
	var v3875 int64
	_ = v3875
	var v3883 int64
	_ = v3883
	var v3886 int64
	_ = v3886
	var v3888 int64
	_ = v3888
	var v3891 int64
	_ = v3891
	var v3897 int64
	_ = v3897
	var v3898 int64
	_ = v3898
	var v3905 int64
	_ = v3905
	var v3908 int64
	_ = v3908
	var v3910 int32
	_ = v3910
	var v3915 int64
	_ = v3915
	var v3920 int64
	_ = v3920
	var v3921 int32
	_ = v3921
	var v3922 int64
	_ = v3922
	var v3931 int32
	_ = v3931
	var v3932 int64
	_ = v3932
	var v3940 int64
	_ = v3940
	var v3943 int64
	_ = v3943
	var v3945 int64
	_ = v3945
	var v3948 int64
	_ = v3948
	var v3954 int64
	_ = v3954
	var v3955 int64
	_ = v3955
	var v3962 int64
	_ = v3962
	var v3965 int64
	_ = v3965
	var v3967 int32
	_ = v3967
	var v3972 int64
	_ = v3972
	var v3977 int64
	_ = v3977
	var v3978 int32
	_ = v3978
	var v3979 int64
	_ = v3979
	var v3988 int32
	_ = v3988
	var v3989 int64
	_ = v3989
	var v3997 int64
	_ = v3997
	var v4002 int32
	_ = v4002
	var v4006 float32
	_ = v4006
	var v4008 float32
	_ = v4008
	var v4010 float32
	_ = v4010
	var v4012 int32
	_ = v4012
	var v4013 int32
	_ = v4013
	var v4021 int32
	_ = v4021
	var v4022 int32
	_ = v4022
	var v4023 int32
	_ = v4023
	var v4029 int32
	_ = v4029
	var v4078 int32
	_ = v4078
	var v4079 int32
	_ = v4079
	var v4081 int32
	_ = v4081
	var v4084 float32
	_ = v4084
	var v4085 float32
	_ = v4085
	var v4088 float32
	_ = v4088
	var v4090 float32
	_ = v4090
	var v4096 float32
	_ = v4096
	var v4137 float32
	_ = v4137
	var v4156 int32
	_ = v4156
	var v4157 int32
	_ = v4157
	var v4158 float32
	_ = v4158
	var v4159 int32
	_ = v4159
	var v4160 int32
	_ = v4160
	var v4163 int32
	_ = v4163
	var v4171 int32
	_ = v4171
	var v4176 int32
	_ = v4176
	var v4181 int32
	_ = v4181
	var v4184 int32
	_ = v4184
	var v4187 float32
	_ = v4187
	var v4188 int32
	_ = v4188
	var v4189 float64
	_ = v4189
	var v4191 float32
	_ = v4191
	var v4196 int32
	_ = v4196
	var v4197 float64
	_ = v4197
	var v4198 float32
	_ = v4198
	var v4199 int32
	_ = v4199
	var v4201 float64
	_ = v4201
	var v4202 int32
	_ = v4202
	var v4209 int32
	_ = v4209
	var v4210 float64
	_ = v4210
	var v4215 float64
	_ = v4215
	var v4216 float64
	_ = v4216
	var v4217 float64
	_ = v4217
	var v4218 float64
	_ = v4218
	var v4220 float64
	_ = v4220
	var v4274 int32
	_ = v4274
	var v4279 int32
	_ = v4279
	var v4280 int32
	_ = v4280
	var v4282 int32
	_ = v4282
	var v4291 int32
	_ = v4291
	var v4292 int32
	_ = v4292
	var v4340 int32
	_ = v4340
	var v4341 int32
	_ = v4341
	var v4343 int32
	_ = v4343
	var v4344 int32
	_ = v4344
	var v4346 int32
	_ = v4346
	var v4354 int32
	_ = v4354
	var v4357 int32
	_ = v4357
	var v4395 int32
	_ = v4395
	var v4397 int32
	_ = v4397
	var v4401 int32
	_ = v4401
	var v4405 int32
	_ = v4405
	var v4408 int64
	_ = v4408
	var v4413 int32
	_ = v4413
	var v4419 int32
	_ = v4419
	var v4423 int32
	_ = v4423
	var v4429 int32
	_ = v4429
	var v4440 int32
	_ = v4440
	var v4448 int32
	_ = v4448
	var v4456 int32
	_ = v4456
	var v4457 int64
	_ = v4457
	var v4459 int64
	_ = v4459
	var v4462 int64
	_ = v4462
	var v4468 int64
	_ = v4468
	var v4469 int64
	_ = v4469
	var v4476 int64
	_ = v4476
	var v4479 int64
	_ = v4479
	var v4481 int32
	_ = v4481
	var v4486 int64
	_ = v4486
	var v4491 int64
	_ = v4491
	var v4492 int32
	_ = v4492
	var v4493 int64
	_ = v4493
	var v4502 int32
	_ = v4502
	var v4503 int64
	_ = v4503
	var v4511 int64
	_ = v4511
	var v4514 int64
	_ = v4514
	var v4516 int64
	_ = v4516
	var v4519 int64
	_ = v4519
	var v4525 int64
	_ = v4525
	var v4526 int64
	_ = v4526
	var v4533 int64
	_ = v4533
	var v4536 int64
	_ = v4536
	var v4538 int32
	_ = v4538
	var v4543 int64
	_ = v4543
	var v4548 int64
	_ = v4548
	var v4549 int32
	_ = v4549
	var v4550 int64
	_ = v4550
	var v4559 int32
	_ = v4559
	var v4560 int64
	_ = v4560
	var v4568 int64
	_ = v4568
	var v4571 int64
	_ = v4571
	var v4573 int64
	_ = v4573
	var v4576 int64
	_ = v4576
	var v4582 int64
	_ = v4582
	var v4583 int64
	_ = v4583
	var v4590 int64
	_ = v4590
	var v4593 int64
	_ = v4593
	var v4595 int32
	_ = v4595
	var v4600 int64
	_ = v4600
	var v4605 int64
	_ = v4605
	var v4606 int32
	_ = v4606
	var v4607 int64
	_ = v4607
	var v4616 int32
	_ = v4616
	var v4617 int64
	_ = v4617
	var v4625 int64
	_ = v4625
	var v4628 int64
	_ = v4628
	var v4630 int64
	_ = v4630
	var v4633 int64
	_ = v4633
	var v4639 int64
	_ = v4639
	var v4640 int64
	_ = v4640
	var v4647 int64
	_ = v4647
	var v4650 int64
	_ = v4650
	var v4652 int32
	_ = v4652
	var v4657 int64
	_ = v4657
	var v4662 int64
	_ = v4662
	var v4663 int32
	_ = v4663
	var v4664 int64
	_ = v4664
	var v4673 int32
	_ = v4673
	var v4674 int64
	_ = v4674
	var v4682 int64
	_ = v4682
	var v4685 int64
	_ = v4685
	var v4687 int64
	_ = v4687
	var v4690 int64
	_ = v4690
	var v4696 int64
	_ = v4696
	var v4697 int64
	_ = v4697
	var v4704 int64
	_ = v4704
	var v4707 int64
	_ = v4707
	var v4709 int32
	_ = v4709
	var v4714 int64
	_ = v4714
	var v4719 int64
	_ = v4719
	var v4720 int32
	_ = v4720
	var v4721 int64
	_ = v4721
	var v4730 int32
	_ = v4730
	var v4731 int64
	_ = v4731
	var v4739 int64
	_ = v4739
	var v4742 int64
	_ = v4742
	var v4744 int64
	_ = v4744
	var v4747 int64
	_ = v4747
	var v4753 int64
	_ = v4753
	var v4754 int64
	_ = v4754
	var v4761 int64
	_ = v4761
	var v4764 int64
	_ = v4764
	var v4766 int32
	_ = v4766
	var v4771 int64
	_ = v4771
	var v4776 int64
	_ = v4776
	var v4777 int32
	_ = v4777
	var v4778 int64
	_ = v4778
	var v4787 int32
	_ = v4787
	var v4788 int64
	_ = v4788
	var v4796 int64
	_ = v4796
	var v4799 int64
	_ = v4799
	var v4801 int64
	_ = v4801
	var v4804 int64
	_ = v4804
	var v4810 int64
	_ = v4810
	var v4811 int64
	_ = v4811
	var v4818 int64
	_ = v4818
	var v4821 int64
	_ = v4821
	var v4823 int32
	_ = v4823
	var v4828 int64
	_ = v4828
	var v4833 int64
	_ = v4833
	var v4834 int32
	_ = v4834
	var v4835 int64
	_ = v4835
	var v4844 int32
	_ = v4844
	var v4845 int64
	_ = v4845
	var v4853 int64
	_ = v4853
	var v4856 int64
	_ = v4856
	var v4858 int64
	_ = v4858
	var v4861 int64
	_ = v4861
	var v4867 int64
	_ = v4867
	var v4868 int64
	_ = v4868
	var v4875 int64
	_ = v4875
	var v4878 int64
	_ = v4878
	var v4880 int32
	_ = v4880
	var v4885 int64
	_ = v4885
	var v4890 int64
	_ = v4890
	var v4891 int32
	_ = v4891
	var v4892 int64
	_ = v4892
	var v4901 int32
	_ = v4901
	var v4902 int64
	_ = v4902
	var v4910 int64
	_ = v4910
	var v4915 int32
	_ = v4915
	var v4919 float32
	_ = v4919
	var v4920 float32
	_ = v4920
	var v4922 float32
	_ = v4922
	var v4927 int32
	_ = v4927
	var v4930 int32
	_ = v4930
	var v4931 int32
	_ = v4931
	var v4941 int32
	_ = v4941
	var v4951 int32
	_ = v4951
	var v4992 int32
	_ = v4992
	var v4993 int64
	_ = v4993
	var v4996 int32
	_ = v4996
	var v4998 int32
	_ = v4998
	var v5002 int32
	_ = v5002
	var v5006 int32
	_ = v5006
	var v5009 int64
	_ = v5009
	var v5019 int32
	_ = v5019
	var v5060 int32
	_ = v5060
	var v5061 int64
	_ = v5061
	var v5067 int32
	_ = v5067
	var v5075 int32
	_ = v5075
	var v5079 int32
	_ = v5079
	var v5085 int32
	_ = v5085
	v7 = int32(0)
	v49 = m.G0
	v51 = v49 - int32(288)
	m.G0 = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 252, 4))) = v7
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v51))+216)) = v7
	v60 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 480, 4)))
	goto L1
L1:
	;
	if l5 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v5060 = int32(m.ExcTag)
	v5061 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v5019
	goto L466
L4:
	;
	v91 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v92 = *(*float64)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	v93 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v51)))) = v55
	goto L22
L5:
	;
	v62 = int32(10)
	if base.Ui32(l3) <= base.Ui32(v62) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(l3) <= base.Ui32(int32(1)) {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v65 = v62
	goto L10
L9:
	;
	v65 = l3
	goto L10
L10:
	;
	if base.Ui32(int32(1)) < base.Ui32(l3) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v68 = v65
	goto L13
L12:
	;
	v68 = l3
	goto L13
L13:
	;
	v88 = v68
	v89 = v7
	v90 = v61
	goto L4
L14:
	;
	if v69 != 0 {
		v88 = l3
		v89 = v7
		v90 = v61
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18634604, 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18634624, 0, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32) int32)(m, v54, v74)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		v5019 = v51
		goto L3
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if base.Ui32(l3) < base.Ui32(v81) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v83 = v81
	goto L21
L20:
	;
	v83 = l3
	goto L21
L21:
	;
	v84 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 480, 4)))
	v88 = v83
	v89 = base.B2i32(v69 == int32(0))
	v90 = v85
	goto L4
L22:
	;
	v96 = v51 + int32(8)
	v97 = base.F64_convert_i32_u(v88)
	v98 = F_pow(m, v97, v92)
	mBase = m.M
	goto L23
L23:
	;
	v99 = m.G0
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4))) = float32(0.01)
	v108 = base.F64_mul(base.F64_sqrt(base.F64_convert_i32_u(v90<<(uint(base.B2i32(v93 == int32(0)))%32))), float64(8))
	v109 = base.F64_mul(v98, v108)
	if base.F64_lt(v91, v109) != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v111 = v91
	goto L27
L26:
	;
	v111 = v109
	goto L27
L27:
	;
	v112 = base.I32_trunc_sat_f64_u(v111)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v96)))) = v112
	base.MemoryCopy(m, v51+int32(28), int32(16855588), int32(136))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 164, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v96))+156)) = int64(0)
	v123 = int32(512)
	v125 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16855176, 0, 8)))
	v127 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16855144, 0, 8)))
	v131 = base.F64_add(base.F64_mul(v127, float64(1.2799999713897705)), float64(-1))
	v132 = base.F64_mul(v131, v131)
	v135 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16855184, 0, 8)))
	v138 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16855192, 0, 8)))
	v143 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16855200, 0, 8)))
	v146 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16855152, 0, 8)))
	v159 = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_mul(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(v125, v132), base.F64_add(base.F64_mul(v135, v131), v138)), v132), base.F64_add(base.F64_mul(v143, v131), base.F64_add(v146, float64(-7)))))), float64(-1.44)), base.F64_convert_i32_s(v112)), float64(0.5)))
	if base.Ui32(v159) <= base.Ui32(v123) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v162 = v123
	goto L30
L29:
	;
	v162 = v159
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v96))+16)) = v162
	v165 = v51 + int32(164)
	if base.Ui32(int32(65536)) <= base.Ui32(v159) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if int32(0) <= v162 {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	if base.Ui32(v159) < base.Ui32(int32(32768)) {
		goto L60
	} else {
		goto L61
	}
L33:
	;
	v252 = int64(1) << (uint(base.I64_extend_i32_u(v248-int32(5))) % 64)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v96))+8)) = v252
	goto L71
L34:
	;
	v248 = v220 + int32(16)
	goto L33
L35:
	;
	if base.Ui32(int32(16777216)) <= base.Ui32(v159) {
		v220 = v192 + int32(8)
		goto L34
	} else {
		goto L47
	}
L36:
	;
	v175 = int32(2)
	goto L38
L37:
	;
	v175 = int32(3)
	goto L38
L38:
	;
	if base.Ui32(v159) < base.Ui32(int32(1073741824)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v178 = int32(base.Ui32(v162) >> (uint(int32(29)) % 32))
	goto L41
L40:
	;
	v178 = v175
	goto L41
L41:
	;
	if base.Ui32(int32(268435456)) <= base.Ui32(v159) {
		v192 = v178 | int32(4)
		goto L35
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(v159) < base.Ui32(int32(134217728)) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v187 = int32(2)
	goto L45
L44:
	;
	v187 = int32(3)
	goto L45
L45:
	;
	if base.Ui32(int32(67108864)) <= base.Ui32(v159) {
		v192 = v187
		goto L35
	} else {
		goto L46
	}
L46:
	;
	v192 = int32(base.Ui32(v162) >> (uint(int32(25)) % 32))
	goto L35
L47:
	;
	if base.Ui32(v159) < base.Ui32(int32(8388608)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v203 = int32(2)
	goto L50
L49:
	;
	v203 = int32(3)
	goto L50
L50:
	;
	if base.Ui32(v159) < base.Ui32(int32(4194304)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v206 = int32(base.Ui32(v162) >> (uint(int32(21)) % 32))
	goto L53
L52:
	;
	v206 = v203
	goto L53
L53:
	;
	if base.Ui32(int32(1048576)) <= base.Ui32(v159) {
		v220 = v206 | int32(4)
		goto L34
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(v159) < base.Ui32(int32(524288)) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v215 = int32(2)
	goto L57
L56:
	;
	v215 = int32(3)
	goto L57
L57:
	;
	if base.Ui32(int32(262144)) <= base.Ui32(v159) {
		v220 = v215
		goto L34
	} else {
		goto L58
	}
L58:
	;
	v220 = int32(base.Ui32(v162) >> (uint(int32(17)) % 32))
	goto L34
L59:
	;
	v248 = v245 + int32(8)
	goto L33
L60:
	;
	v229 = int32(2)
	goto L62
L61:
	;
	v229 = int32(3)
	goto L62
L62:
	;
	if base.Ui32(v159) < base.Ui32(int32(16384)) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v232 = int32(base.Ui32(v162) >> (uint(int32(13)) % 32))
	goto L65
L64:
	;
	v232 = v229
	goto L65
L65:
	;
	if base.Ui32(int32(4096)) <= base.Ui32(v159) {
		v245 = v232 | int32(4)
		goto L59
	} else {
		goto L66
	}
L66:
	;
	if base.Ui32(v159) < base.Ui32(int32(1024)) {
		v245 = int32(1)
		goto L59
	} else {
		goto L67
	}
L67:
	;
	if base.Ui32(v159) < base.Ui32(int32(2048)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v244 = int32(2)
	goto L70
L69:
	;
	v244 = int32(3)
	goto L70
L70:
	;
	v245 = v244
	goto L59
L71:
	;
	v254 = base.I32_wrap_i64(v252)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+4))
	if base.Ui32(v254) <= base.Ui32((v255-v256)>>(uint(int32(3))%32)) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v357, v357__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v51, int32(192), v357, v357__h)
	base.Simd_p_v128_store(m, v51, int32(176), v357, v357__h)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v51))+208)) = int64(1)
	goto L121
L73:
	;
	v337 = int32(m.ExcTag)
	v338 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v99
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	if v341 != 0 {
		goto L114
	} else {
		goto L115
	}
L74:
	;
	goto L72
L75:
	;
	if v254 != 0 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	v269 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v165))))
	v270 = v256 - v269
	v272 = v270 >> (uint(int32(3)) % 32)
	v273 = v272 + v254
	if base.Ui32(v273) < base.Ui32(int32(536870912)) {
		goto L85
	} else {
		goto L86
	}
L78:
	;
	v262 = v254 << (uint(int32(3)) % 32)
	if v262 != 0 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	v267 = v256
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+4)) = v267
	goto L74
L81:
	;
	base.MemoryFill(m, v256, int32(0), v262)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v267 = v262 + v256
	goto L80
L84:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L73
	} else {
		goto L113
	}
L85:
	;
	v278 = v255 - v269
	v280 = v278 >> (uint(int32(2)) % 32)
	if base.Ui32(v273) < base.Ui32(v280) {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	goto L87
L87:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L73
	} else {
		goto L112
	}
L88:
	;
	v282 = v280
	goto L90
L89:
	;
	v282 = v273
	goto L90
L90:
	;
	if base.Ui32(int32(2147483640)) <= base.Ui32(v278) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v285 = int32(536870911)
	goto L93
L92:
	;
	v285 = v282
	goto L93
L93:
	;
	if v285 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	if base.Ui32(int32(536870912)) <= base.Ui32(v285) {
		goto L84
	} else {
		goto L97
	}
L95:
	;
	v292 = int32(0)
	goto L96
L96:
	;
	v293 = v292 + v270
	v295 = v254 << (uint(int32(3)) % 32)
	if v295 != 0 {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	v290 = F__Znwm(m, v285<<(uint(int32(3))%32))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L73
	} else {
		goto L98
	}
L98:
	;
	v292 = v290
	goto L96
L99:
	;
	base.MemoryFill(m, v293, int32(0), v295)
	goto L101
L100:
	;
	goto L101
L101:
	;
	v300 = v293 - v272<<(uint(int32(3))%32)
	if v270 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	base.MemoryCopy(m, v300, v269, v270)
	goto L104
L103:
	;
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+8)) = v292 + v285<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+4)) = v295 + v293
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v165)))) = v300
	if v269 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	if v269 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	goto L107
L107:
	;
	goto L74
L108:
	;
	goto L107
L109:
	;
	F_dlfree(m, v269)
	mBase = m.M
	goto L108
L110:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v312 == int32(0) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v316 = F_malloc_usable_size(m, v269)
	mBase = m.M
	v319 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v316))
	goto L109
L112:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L113:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 160, 4))) = v341
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 164, 4)))
	if v341 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L115:
	;
	goto L116
L116:
	;
	{
		m.ExcTag = uint32(v337)
		m.ExcVals[0] = uint64(v338)
		m.ExcPending = 1
	}
	v5019 = v51
	goto L3
L117:
	;
	goto L116
L118:
	;
	F_dlfree(m, v341)
	mBase = m.M
	goto L117
L119:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v347 == int32(0) {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v351 = F_malloc_usable_size(m, v341)
	mBase = m.M
	v354 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v351))
	goto L118
L121:
	;
	v368 = int32(0)
	v374 = F_init_queue(m, v51+int32(252), int32(10000), v368, v368, int32(12210), v368, v368, v368)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		v4951 = v51
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v4992 = int32(m.ExcTag)
	v4993 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v4951
	v4996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4951)), 164, 4)))
	if v4996 != 0 {
		goto L459
	} else {
		goto L460
	}
L124:
	;
	v378 = int32(0)
	v384 = F_init_queue(m, v51+int32(216), v88, v378, int32(1), int32(12210), v378, v378, v378)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		v4951 = v51
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v390 = base.F32_add(base.F32_div(base.F32_convert_i32_u(v61), float32(500)), float32(1.1))
	v392 = v51 + int32(176)
	v394 = l1 + int32(12)
	v410 = int32(0)
	goto L126
L126:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if base.Ui32(v410) < base.Ui32(v444) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v746 != 0 {
		goto L415
	} else {
		goto L416
	}
L129:
	;
	v446 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l4))))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+v410<<(uint(int32(2))%32))), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v450))))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 460, 4)))
	switch v456 {
	case 0:
		v704 = float32(0)
		goto L132
	case 1:
		v538 = int64(0)
		v560 = int32(0)
		goto L134
	default:
		goto L135
	}
L130:
	;
	goto L131
L131:
	;
	v754 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v51))+224))
	if v754 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L132:
	;
	v740 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 8, 4)))
	v741 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v451))))
	v742 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v743 = *(*float32)(unsafe.Add(mBase, uint64(uint32(l1))))
	goto L143
L133:
	;
	v704 = base.F32_convert_i64_s(v651)
	goto L132
L134:
	;
	v580 = v560 << (uint(int32(1)) % 32)
	v590 = v580 + v451 + int32(12)
	v591 = v394 + v580
	v593 = v538
	v595 = v456 - v560
	goto L140
L135:
	;
	v461 = v456 & int32(-2)
	v467 = v394
	v468 = v451 + int32(12)
	v472 = v461
	v475, v475__h = 0x0, 0x0
	goto L136
L136:
	;
	v510 = int32(0)
	v517, v517__h = base.Simd_p_fx594(m, v467, v468, v475, v475__h)
	v518 = int32(4)
	v523 = v472 - int32(2)
	if v523 != 0 {
		v467 = v467 + v518
		v468 = v468 + v518
		v472 = v523
		v475, v475__h = v517, v517__h
		goto L136
	} else {
		goto L138
	}
L137:
	;
	__sv1, __sv1__h = base.Simd_p_fx62(m, v517, v517__h)
	v528 = base.Simd_p_i64x2_extract_lane(__sv1, __sv1__h, int32(0))
	if v456 == v461 {
		v651 = v528
		goto L133
	} else {
		goto L139
	}
L138:
	;
	goto L137
L139:
	;
	v538 = v528
	v560 = v461
	goto L134
L140:
	;
	v633 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 2))))
	v634 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 2))))
	v636 = v633*v634 + v593
	v637 = int32(2)
	v642 = v595 - int32(1)
	if v642 != 0 {
		v590 = v590 + v637
		v591 = v591 + v637
		v593 = v636
		v595 = v642
		goto L140
	} else {
		goto L142
	}
L141:
	;
	v651 = v636
	goto L133
L142:
	;
	goto L141
L143:
	;
	v744 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v51))))
	v746 = F_alloc_root(m, v744, int32(8))
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	m.ExcPending = 0
	m.G0 = v51
	F__ZSt9terminatev(m)
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		v4951 = v51
		goto L123
	} else {
		goto L147
	}
L146:
	;
	goto L128
L147:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L148:
	;
	v802 = l0
	v803 = l1
	v804 = l2
	v805 = l3
	v806 = l4
	v809 = v51
	v817 = v96
	v822 = v394
	v827 = l1 + int32(396)
	v830 = v392
	v833 = v797
	v834 = v88
	v835 = v111
	v837 = v390
	v842 = v89
	v843 = v108
	v844 = v796
	v845 = l1 + int32(12)
	v847 = v97
	goto L153
L149:
	;
	v796 = base.F32_mul(base.F32_add(v390, float32(-1)), float32(0.5))
	v797 = float32(3.4028235e+38)
	goto L148
L150:
	;
	goto L151
L151:
	;
	v762 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v51))+216))
	v763 = int32(4)
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762+v763)), 0, 4)))
	v768 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765+v763)), 0, 4)))
	v771 = float32(0.5)
	v772 = base.F32_mul(base.F32_add(v390, float32(-1)), v771)
	v773 = *(*float32)(unsafe.Add(mBase, uint64(uint32(l0))+24))
	v776 = base.F32_mul(base.F32_mul(v390, v773), v771)
	v778 = base.F32_div(base.F32_sub(v768, v776), v776)
	v784 = float32(1)
	v796 = v772
	v797 = base.F32_mul(v768, base.F32_add(base.F32_mul(v772, base.F32_add(base.F32_div(base.F32_mul(v778, float32(-5)), base.F32_sqrt(base.F32_add(base.F32_mul(base.F32_mul(v778, float32(24)), v778), v784))), v784)), v784))
	goto L148
L152:
	;
	v4395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4354)), 164, 4)))
	if v4395 != 0 {
		goto L398
	} else {
		goto L399
	}
L153:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 260, 4)))
	if v850 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	if base.Ui32(v834) < base.Ui32(int32(2)) {
		goto L377
	} else {
		goto L378
	}
L155:
	;
	goto L154
L156:
	;
	v856 = F_queue_remove(m, v809+int32(252), int32(1))
	mBase = m.M
	v857 = m.ExcPending
	if v857 != 0 {
		v4951 = v809
		goto L123
	} else {
		goto L157
	}
L157:
	;
	v858 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 4, 4)))
	if base.F32_lt(v833, v858) != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v860 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v809))+224))
	v861 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v809))+228))
	if v860 == v861 {
		goto L155
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	v863 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v809))+208))
	if v863 != 0 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	goto L160
L162:
	;
	v869 = v817 + int32(20)
	v870 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 0, 4))))
	v872 = v870 ^ int64(-4090762196417718878)
	v875 = int64(16)
	v881 = int64(-6939452855193903323)
	v882 = (base.I64_rotl(v872, int64(40)) ^ (v872<<(uint(v875)%64) | int64(51002)) ^ v872) * v881
	v889 = (int64(base.Ui64(v882)>>(uint(int64(35))%64)) + int64(8) ^ v882) * v881
	v892 = int64(base.Ui64(v889)>>(uint(int64(28))%64)) ^ v889
	v894 = int32(3)
	v899 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+int32(base.Ui32(base.I32_wrap_i64(v892))>>(uint(v894)%32))&int32(127))), 0, 8)))
	v904 = int64(base.Ui64(v899)>>(uint(v892&int64(7))%64)) & int64(144115188075855871)
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 156, 4)))
	v906 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v817))+8))
	v915 = v905 + base.I32_wrap_i64((v906-int64(1))&int64(base.Ui64(v892)>>(uint(v875)%64)))<<(uint(v894)%32)
	v916 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 8)))
	if v892&int64(64512) != int64(0) {
		goto L166
	} else {
		goto L167
	}
L163:
	;
	goto L164
L164:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v809))+208)) = int32(0)
	v1328 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v856))))
	v1329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328)), 8, 4)))
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 8, 4)))
	v1333 = v1329 + v1330<<(uint(int32(3))%32)
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 4)))
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4, 4)))
	v1339 = v802
	v1340 = v803
	v1341 = v804
	v1342 = v805
	v1343 = v806
	v1346 = v809
	v1354 = v817
	v1355 = v1334
	v1359 = v822
	v1364 = v827
	v1367 = v830
	v1370 = v833
	v1371 = v834
	v1372 = v835
	v1374 = v837
	v1379 = v842
	v1380 = v843
	v1381 = v844
	v1382 = v845
	v1384 = v847
	v1385 = v1334 + v1335<<(uint(int32(2))%32)
	goto L190
L165:
	;
	goto L164
L166:
	;
	v924 = base.I64_rotl(v904, int64(base.Ui64(v892)>>(uint(int64(10))%64)))
	goto L168
L167:
	;
	v924 = v904
	goto L168
L168:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v915)))) = v916 | v924
	v927 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 4, 4))))
	v929 = v927 ^ int64(-4090762196417718878)
	v932 = int64(16)
	v938 = int64(-6939452855193903323)
	v939 = (base.I64_rotl(v929, int64(40)) ^ (v929<<(uint(v932)%64) | int64(51002)) ^ v929) * v938
	v946 = (int64(base.Ui64(v939)>>(uint(int64(35))%64)) + int64(8) ^ v939) * v938
	v949 = int64(base.Ui64(v946)>>(uint(int64(28))%64)) ^ v946
	v951 = int32(3)
	v956 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+int32(base.Ui32(base.I32_wrap_i64(v949))>>(uint(v951)%32))&int32(127))), 0, 8)))
	v961 = int64(base.Ui64(v956)>>(uint(v949&int64(7))%64)) & int64(144115188075855871)
	v962 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v817))+156))
	v963 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v817))+8))
	v972 = v962 + base.I32_wrap_i64((v963-int64(1))&int64(base.Ui64(v949)>>(uint(v932)%64)))<<(uint(v951)%32)
	v973 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 0, 8)))
	if v949&int64(64512) != int64(0) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v981 = base.I64_rotl(v961, int64(base.Ui64(v949)>>(uint(int64(10))%64)))
	goto L171
L170:
	;
	v981 = v961
	goto L171
L171:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v972)))) = v973 | v981
	v984 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 8, 4))))
	v986 = v984 ^ int64(-4090762196417718878)
	v989 = int64(16)
	v995 = int64(-6939452855193903323)
	v996 = (base.I64_rotl(v986, int64(40)) ^ (v986<<(uint(v989)%64) | int64(51002)) ^ v986) * v995
	v1003 = (int64(base.Ui64(v996)>>(uint(int64(35))%64)) + int64(8) ^ v996) * v995
	v1006 = int64(base.Ui64(v1003)>>(uint(int64(28))%64)) ^ v1003
	v1008 = int32(3)
	v1013 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+int32(base.Ui32(base.I32_wrap_i64(v1006))>>(uint(v1008)%32))&int32(127))), 0, 8)))
	v1018 = int64(base.Ui64(v1013)>>(uint(v1006&int64(7))%64)) & int64(144115188075855871)
	v1019 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v817))+156))
	v1020 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v817))+8))
	v1029 = v1019 + base.I32_wrap_i64((v1020-int64(1))&int64(base.Ui64(v1006)>>(uint(v989)%64)))<<(uint(v1008)%32)
	v1030 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 0, 8)))
	if v1006&int64(64512) != int64(0) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v1038 = base.I64_rotl(v1018, int64(base.Ui64(v1006)>>(uint(int64(10))%64)))
	goto L174
L173:
	;
	v1038 = v1018
	goto L174
L174:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1029)))) = v1030 | v1038
	v1041 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 12, 4))))
	v1043 = v1041 ^ int64(-4090762196417718878)
	v1046 = int64(16)
	v1052 = int64(-6939452855193903323)
	v1053 = (base.I64_rotl(v1043, int64(40)) ^ (v1043<<(uint(v1046)%64) | int64(51002)) ^ v1043) * v1052
	v1060 = (int64(base.Ui64(v1053)>>(uint(int64(35))%64)) + int64(8) ^ v1053) * v1052
	v1063 = int64(base.Ui64(v1060)>>(uint(int64(28))%64)) ^ v1060
	v1065 = int32(3)
	v1070 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+int32(base.Ui32(base.I32_wrap_i64(v1063))>>(uint(v1065)%32))&int32(127))), 0, 8)))
	v1075 = int64(base.Ui64(v1070)>>(uint(v1063&int64(7))%64)) & int64(144115188075855871)
	v1076 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v817))+156))
	v1077 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v817))+8))
	v1086 = v1076 + base.I32_wrap_i64((v1077-int64(1))&int64(base.Ui64(v1063)>>(uint(v1046)%64)))<<(uint(v1065)%32)
	v1087 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 0, 8)))
	if v1063&int64(64512) != int64(0) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v1095 = base.I64_rotl(v1075, int64(base.Ui64(v1063)>>(uint(int64(10))%64)))
	goto L177
L176:
	;
	v1095 = v1075
	goto L177
L177:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1086)))) = v1087 | v1095
	v1098 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 16, 4))))
	v1100 = v1098 ^ int64(-4090762196417718878)
	v1103 = int64(16)
	v1109 = int64(-6939452855193903323)
	v1110 = (base.I64_rotl(v1100, int64(40)) ^ (v1100<<(uint(v1103)%64) | int64(51002)) ^ v1100) * v1109
	v1117 = (int64(base.Ui64(v1110)>>(uint(int64(35))%64)) + int64(8) ^ v1110) * v1109
	v1120 = int64(base.Ui64(v1117)>>(uint(int64(28))%64)) ^ v1117
	v1122 = int32(3)
	v1127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+int32(base.Ui32(base.I32_wrap_i64(v1120))>>(uint(v1122)%32))&int32(127))), 0, 8)))
	v1132 = int64(base.Ui64(v1127)>>(uint(v1120&int64(7))%64)) & int64(144115188075855871)
	v1133 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v817))+156))
	v1134 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v817))+8))
	v1143 = v1133 + base.I32_wrap_i64((v1134-int64(1))&int64(base.Ui64(v1120)>>(uint(v1103)%64)))<<(uint(v1122)%32)
	v1144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 0, 8)))
	if v1120&int64(64512) != int64(0) {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v1152 = base.I64_rotl(v1132, int64(base.Ui64(v1120)>>(uint(int64(10))%64)))
	goto L180
L179:
	;
	v1152 = v1132
	goto L180
L180:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1143)))) = v1144 | v1152
	v1155 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 20, 4))))
	v1157 = v1155 ^ int64(-4090762196417718878)
	v1160 = int64(16)
	v1166 = int64(-6939452855193903323)
	v1167 = (base.I64_rotl(v1157, int64(40)) ^ (v1157<<(uint(v1160)%64) | int64(51002)) ^ v1157) * v1166
	v1174 = (int64(base.Ui64(v1167)>>(uint(int64(35))%64)) + int64(8) ^ v1167) * v1166
	v1177 = int64(base.Ui64(v1174)>>(uint(int64(28))%64)) ^ v1174
	v1179 = int32(3)
	v1184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+int32(base.Ui32(base.I32_wrap_i64(v1177))>>(uint(v1179)%32))&int32(127))), 0, 8)))
	v1189 = int64(base.Ui64(v1184)>>(uint(v1177&int64(7))%64)) & int64(144115188075855871)
	v1190 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v817))+156))
	v1191 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v817))+8))
	v1200 = v1190 + base.I32_wrap_i64((v1191-int64(1))&int64(base.Ui64(v1177)>>(uint(v1160)%64)))<<(uint(v1179)%32)
	v1201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 8)))
	if v1177&int64(64512) != int64(0) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v1209 = base.I64_rotl(v1189, int64(base.Ui64(v1177)>>(uint(int64(10))%64)))
	goto L183
L182:
	;
	v1209 = v1189
	goto L183
L183:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1200)))) = v1201 | v1209
	v1212 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 24, 4))))
	v1214 = v1212 ^ int64(-4090762196417718878)
	v1217 = int64(16)
	v1223 = int64(-6939452855193903323)
	v1224 = (base.I64_rotl(v1214, int64(40)) ^ (v1214<<(uint(v1217)%64) | int64(51002)) ^ v1214) * v1223
	v1231 = (int64(base.Ui64(v1224)>>(uint(int64(35))%64)) + int64(8) ^ v1224) * v1223
	v1234 = int64(base.Ui64(v1231)>>(uint(int64(28))%64)) ^ v1231
	v1236 = int32(3)
	v1241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+int32(base.Ui32(base.I32_wrap_i64(v1234))>>(uint(v1236)%32))&int32(127))), 0, 8)))
	v1246 = int64(base.Ui64(v1241)>>(uint(v1234&int64(7))%64)) & int64(144115188075855871)
	v1247 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v817))+156))
	v1248 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v817))+8))
	v1257 = v1247 + base.I32_wrap_i64((v1248-int64(1))&int64(base.Ui64(v1234)>>(uint(v1217)%64)))<<(uint(v1236)%32)
	v1258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1257)), 0, 8)))
	if v1234&int64(64512) != int64(0) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v1266 = base.I64_rotl(v1246, int64(base.Ui64(v1234)>>(uint(int64(10))%64)))
	goto L186
L185:
	;
	v1266 = v1246
	goto L186
L186:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1257)))) = v1258 | v1266
	v1269 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 28, 4))))
	v1271 = v1269 ^ int64(-4090762196417718878)
	v1274 = int64(16)
	v1280 = int64(-6939452855193903323)
	v1281 = (base.I64_rotl(v1271, int64(40)) ^ (v1271<<(uint(v1274)%64) | int64(51002)) ^ v1271) * v1280
	v1288 = (int64(base.Ui64(v1281)>>(uint(int64(35))%64)) + int64(8) ^ v1281) * v1280
	v1291 = int64(base.Ui64(v1288)>>(uint(int64(28))%64)) ^ v1288
	v1293 = int32(3)
	v1298 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+int32(base.Ui32(base.I32_wrap_i64(v1291))>>(uint(v1293)%32))&int32(127))), 0, 8)))
	v1303 = int64(base.Ui64(v1298)>>(uint(v1291&int64(7))%64)) & int64(144115188075855871)
	v1304 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v817))+156))
	v1305 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v817))+8))
	v1314 = v1304 + base.I32_wrap_i64((v1305-int64(1))&int64(base.Ui64(v1291)>>(uint(v1274)%64)))<<(uint(v1293)%32)
	v1315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1314)), 0, 8)))
	if v1291&int64(64512) != int64(0) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v1323 = base.I64_rotl(v1303, int64(base.Ui64(v1291)>>(uint(int64(10))%64)))
	goto L189
L188:
	;
	v1323 = v1303
	goto L189
L189:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1314)))) = v1315 | v1323
	goto L165
L190:
	;
	if base.Ui32(v1385) <= base.Ui32(v1355) {
		v802 = v1339
		v803 = v1340
		v804 = v1341
		v805 = v1342
		v806 = v1343
		v809 = v1346
		v817 = v1354
		v822 = v1359
		v827 = v1364
		v830 = v1367
		v833 = v1370
		v834 = v1371
		v835 = v1372
		v837 = v1374
		v842 = v1379
		v843 = v1380
		v844 = v1381
		v845 = v1382
		v847 = v1384
		goto L153
	} else {
		goto L192
	}
L192:
	;
	v1389 = v1354 + int32(20)
	v1390 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 0, 4))))
	v1392 = v1390 ^ int64(-4090762196417718878)
	v1401 = int64(-6939452855193903323)
	v1402 = (base.I64_rotl(v1392, int64(40)) ^ (v1392<<(uint(int64(16))%64) | int64(51002)) ^ v1392) * v1401
	v1409 = (int64(base.Ui64(v1402)>>(uint(int64(35))%64)) + int64(8) ^ v1402) * v1401
	v1412 = int64(base.Ui64(v1409)>>(uint(int64(28))%64)) ^ v1409
	v1419 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+int32(base.Ui32(base.I32_wrap_i64(v1412))>>(uint(int32(3))%32))&int32(127))), 0, 8)))
	v1424 = int64(base.Ui64(v1419)>>(uint(v1412&int64(7))%64)) & int64(144115188075855871)
	if v1412&int64(64512) != int64(0) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v1432 = base.I64_rotl(v1424, int64(base.Ui64(v1412)>>(uint(int64(10))%64)))
	goto L195
L194:
	;
	v1432 = v1424
	goto L195
L195:
	;
	v1433 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 4, 4))))
	v1435 = v1433 ^ int64(-4090762196417718878)
	v1444 = int64(-6939452855193903323)
	v1445 = (base.I64_rotl(v1435, int64(40)) ^ (v1435<<(uint(int64(16))%64) | int64(51002)) ^ v1435) * v1444
	v1452 = (int64(base.Ui64(v1445)>>(uint(int64(35))%64)) + int64(8) ^ v1445) * v1444
	v1455 = int64(base.Ui64(v1452)>>(uint(int64(28))%64)) ^ v1452
	v1462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+int32(base.Ui32(base.I32_wrap_i64(v1455))>>(uint(int32(3))%32))&int32(127))), 0, 8)))
	v1467 = int64(base.Ui64(v1462)>>(uint(v1455&int64(7))%64)) & int64(144115188075855871)
	if v1455&int64(64512) != int64(0) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v1475 = base.I64_rotl(v1467, int64(base.Ui64(v1455)>>(uint(int64(10))%64)))
	goto L198
L197:
	;
	v1475 = v1467
	goto L198
L198:
	;
	v1476 = int64(16)
	v1478 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 8, 4))))
	v1480 = v1478 ^ int64(-4090762196417718878)
	v1489 = int64(-6939452855193903323)
	v1490 = (base.I64_rotl(v1480, int64(40)) ^ (v1480<<(uint(v1476)%64) | int64(51002)) ^ v1480) * v1489
	v1497 = (int64(base.Ui64(v1490)>>(uint(int64(35))%64)) + int64(8) ^ v1490) * v1489
	v1500 = int64(base.Ui64(v1497)>>(uint(int64(28))%64)) ^ v1497
	v1507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+int32(base.Ui32(base.I32_wrap_i64(v1500))>>(uint(int32(3))%32))&int32(127))), 0, 8)))
	v1512 = int64(base.Ui64(v1507)>>(uint(v1500&int64(7))%64)) & int64(144115188075855871)
	if v1500&int64(64512) != int64(0) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v1520 = base.I64_rotl(v1512, int64(base.Ui64(v1500)>>(uint(int64(10))%64)))
	goto L201
L200:
	;
	v1520 = v1512
	goto L201
L201:
	;
	v1521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 8, 8)))
	v1523 = v1521 + int64(4294967295)
	v1526 = int64(16)
	v1530 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 16, 4))))
	v1532 = v1530 ^ int64(-4090762196417718878)
	v1541 = int64(-6939452855193903323)
	v1542 = (base.I64_rotl(v1532, int64(40)) ^ (v1532<<(uint(v1526)%64) | int64(51002)) ^ v1532) * v1541
	v1549 = (int64(base.Ui64(v1542)>>(uint(int64(35))%64)) + int64(8) ^ v1542) * v1541
	v1552 = int64(base.Ui64(v1549)>>(uint(int64(28))%64)) ^ v1549
	v1559 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+int32(base.Ui32(base.I32_wrap_i64(v1552))>>(uint(int32(3))%32))&int32(127))), 0, 8)))
	v1564 = int64(base.Ui64(v1559)>>(uint(v1552&int64(7))%64)) & int64(144115188075855871)
	if v1552&int64(64512) != int64(0) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v1572 = base.I64_rotl(v1564, int64(base.Ui64(v1552)>>(uint(int64(10))%64)))
	goto L204
L203:
	;
	v1572 = v1564
	goto L204
L204:
	;
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 156, 4)))
	v1574 = int32(3)
	v1577 = int64(16)
	v1584 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 24, 4))))
	v1586 = v1584 ^ int64(-4090762196417718878)
	v1595 = int64(-6939452855193903323)
	v1596 = (base.I64_rotl(v1586, int64(40)) ^ (v1586<<(uint(v1577)%64) | int64(51002)) ^ v1586) * v1595
	v1603 = (int64(base.Ui64(v1596)>>(uint(int64(35))%64)) + int64(8) ^ v1596) * v1595
	v1606 = int64(base.Ui64(v1603)>>(uint(int64(28))%64)) ^ v1603
	v1613 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+int32(base.Ui32(base.I32_wrap_i64(v1606))>>(uint(v1574)%32))&int32(127))), 0, 8)))
	v1618 = int64(base.Ui64(v1613)>>(uint(v1606&int64(7))%64)) & int64(144115188075855871)
	if v1606&int64(64512) != int64(0) {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v1626 = base.I64_rotl(v1618, int64(base.Ui64(v1606)>>(uint(int64(10))%64)))
	goto L207
L206:
	;
	v1626 = v1618
	goto L207
L207:
	;
	v1627 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573+base.I32_wrap_i64(int64(base.Ui64(v1412)>>(uint(v1476)%64))&v1523)<<(uint(v1574)%32))), 0, 8)))
	v1630 = int64(16)
	v1634 = int32(3)
	v1637 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1523&int64(base.Ui64(v1455)>>(uint(v1630)%64)))<<(uint(v1634)%32)+v1573)), 0, 8)))
	v1639 = int32(1)
	v1650 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1523&int64(base.Ui64(v1500)>>(uint(v1526)%64)))<<(uint(v1634)%32)+v1573)), 0, 8)))
	v1653 = int64(*(*uint32)(unsafe.Add(mBase, uint64(uint32(v1355))+12)))
	v1655 = v1653 ^ int64(-4090762196417718878)
	v1664 = int64(-6939452855193903323)
	v1665 = (base.I64_rotl(v1655, int64(40)) ^ (v1655<<(uint(v1630)%64) | int64(51002)) ^ v1655) * v1664
	v1672 = (int64(base.Ui64(v1665)>>(uint(int64(35))%64)) + int64(8) ^ v1665) * v1664
	v1675 = int64(base.Ui64(v1672)>>(uint(int64(28))%64)) ^ v1672
	v1682 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+int32(base.Ui32(base.I32_wrap_i64(v1675))>>(uint(v1634)%32))&int32(127))), 0, 8)))
	v1687 = int64(base.Ui64(v1682)>>(uint(v1675&int64(7))%64)) & int64(144115188075855871)
	if v1675&int64(64512) != int64(0) {
		goto L209
	} else {
		goto L210
	}
L208:
	;
	v1339 = v4156
	v1340 = v4157
	v1341 = v4158
	v1342 = v4159
	v1343 = v4160
	v1346 = v4163
	v1354 = v4171
	v1355 = v1355 + int32(32)
	v1359 = v4176
	v1364 = v4181
	v1367 = v4184
	v1370 = v4187
	v1371 = v4188
	v1372 = v4189
	v1374 = v4191
	v1379 = v4196
	v1380 = v4197
	v1381 = v4198
	v1382 = v4199
	v1384 = v4201
	v1385 = v4202
	goto L190
L209:
	;
	v1695 = base.I64_rotl(v1687, int64(base.Ui64(v1675)>>(uint(int64(10))%64)))
	goto L211
L210:
	;
	v1695 = v1687
	goto L211
L211:
	;
	v1696 = int64(16)
	v1700 = int32(3)
	v1703 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1523&int64(base.Ui64(v1675)>>(uint(v1696)%64)))<<(uint(v1700)%32)+v1573)), 0, 8)))
	v1705 = int32(1)
	v1714 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1523&int64(base.Ui64(v1552)>>(uint(v1577)%64)))<<(uint(v1574)%32)+v1573)), 0, 8)))
	v1717 = int64(*(*uint32)(unsafe.Add(mBase, uint64(uint32(v1355))+20)))
	v1719 = v1717 ^ int64(-4090762196417718878)
	v1728 = int64(-6939452855193903323)
	v1729 = (base.I64_rotl(v1719, int64(40)) ^ (v1719<<(uint(v1696)%64) | int64(51002)) ^ v1719) * v1728
	v1736 = (int64(base.Ui64(v1729)>>(uint(int64(35))%64)) + int64(8) ^ v1729) * v1728
	v1739 = int64(base.Ui64(v1736)>>(uint(int64(28))%64)) ^ v1736
	v1746 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+int32(base.Ui32(base.I32_wrap_i64(v1739))>>(uint(v1700)%32))&int32(127))), 0, 8)))
	v1751 = int64(base.Ui64(v1746)>>(uint(v1739&int64(7))%64)) & int64(144115188075855871)
	if v1739&int64(64512) != int64(0) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v1759 = base.I64_rotl(v1751, int64(base.Ui64(v1739)>>(uint(int64(10))%64)))
	goto L214
L213:
	;
	v1759 = v1751
	goto L214
L214:
	;
	v1760 = int64(16)
	v1764 = int32(3)
	v1767 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573+base.I32_wrap_i64(v1523&int64(base.Ui64(v1739)>>(uint(v1760)%64)))<<(uint(v1764)%32))), 0, 8)))
	v1769 = int32(1)
	v1784 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573+base.I32_wrap_i64(v1523&int64(base.Ui64(v1606)>>(uint(v1760)%64)))<<(uint(v1764)%32))), 0, 8)))
	v1787 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 28, 4))))
	v1789 = v1787 ^ int64(-4090762196417718878)
	v1798 = int64(-6939452855193903323)
	v1799 = (base.I64_rotl(v1789, int64(40)) ^ (v1789<<(uint(v1760)%64) | int64(51002)) ^ v1789) * v1798
	v1806 = (int64(base.Ui64(v1799)>>(uint(int64(35))%64)) + int64(8) ^ v1799) * v1798
	v1809 = int64(base.Ui64(v1806)>>(uint(int64(28))%64)) ^ v1806
	v1816 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1389+int32(base.Ui32(base.I32_wrap_i64(v1809))>>(uint(v1764)%32))&int32(127))), 0, 8)))
	v1821 = int64(base.Ui64(v1816)>>(uint(v1809&int64(7))%64)) & int64(144115188075855871)
	if v1809&int64(64512) != int64(0) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v1829 = base.I64_rotl(v1821, int64(base.Ui64(v1809)>>(uint(int64(10))%64)))
	goto L217
L216:
	;
	v1829 = v1821
	goto L217
L217:
	;
	v1837 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573+base.I32_wrap_i64(v1523&int64(base.Ui64(v1809)>>(uint(int64(16))%64)))<<(uint(int32(3))%32))), 0, 8)))
	v1839 = int32(1)
	__sv5, __sv5__h = base.Simd_p_i64x2_splat(v1627 & v1432)
	__sv4, __sv4__h = base.Simd_p_i64x2_replace_lane(__sv5, __sv5__h, v1639, v1637&v1475)
	__sv7, __sv7__h = base.Simd_p_i64x2_splat(v1432)
	__sv6, __sv6__h = base.Simd_p_i64x2_replace_lane(__sv7, __sv7__h, v1639, v1475)
	__sv9, __sv9__h = base.Simd_p_i64x2_splat(v1650 & v1520)
	__sv8, __sv8__h = base.Simd_p_i64x2_replace_lane(__sv9, __sv9__h, v1705, v1695&v1703)
	__sv11, __sv11__h = base.Simd_p_i64x2_splat(v1520)
	__sv10, __sv10__h = base.Simd_p_i64x2_replace_lane(__sv11, __sv11__h, v1705, v1695)
	__sv3, __sv3__h = base.Simd_p_fx839(m, __sv4, __sv4__h, __sv6, __sv6__h, 0xffff, 0xffff, __sv8, __sv8__h, __sv10, __sv10__h, 0xffff, 0xffff)
	__sv14, __sv14__h = base.Simd_p_i64x2_splat(v1714 & v1572)
	__sv13, __sv13__h = base.Simd_p_i64x2_replace_lane(__sv14, __sv14__h, v1769, v1759&v1767)
	__sv16, __sv16__h = base.Simd_p_i64x2_splat(v1572)
	__sv15, __sv15__h = base.Simd_p_i64x2_replace_lane(__sv16, __sv16__h, v1769, v1759)
	__sv18, __sv18__h = base.Simd_p_i64x2_splat(v1626 & v1784)
	__sv17, __sv17__h = base.Simd_p_i64x2_replace_lane(__sv18, __sv18__h, v1839, v1829&v1837)
	__sv20, __sv20__h = base.Simd_p_i64x2_splat(v1626)
	__sv19, __sv19__h = base.Simd_p_i64x2_replace_lane(__sv20, __sv20__h, v1839, v1829)
	__sv12, __sv12__h = base.Simd_p_fx839(m, __sv13, __sv13__h, __sv15, __sv15__h, 0xffff, 0xffff, __sv17, __sv17__h, __sv19, __sv19__h, 0xffff, 0xffff)
	__sv2, __sv2__h = base.Simd_p_i16x8_narrow_i32x4_u(__sv3, __sv3__h, __sv12, __sv12__h)
	v1849 = base.Simd_p_i16x8_bitmask(__sv2, __sv2__h)
	if v1849 == int32(255) {
		v4156 = v1339
		v4157 = v1340
		v4158 = v1341
		v4159 = v1342
		v4160 = v1343
		v4163 = v1346
		v4171 = v1354
		v4176 = v1359
		v4181 = v1364
		v4184 = v1367
		v4187 = v1370
		v4188 = v1371
		v4189 = v1372
		v4191 = v1374
		v4196 = v1379
		v4197 = v1380
		v4198 = v1381
		v4199 = v1382
		v4201 = v1384
		v4202 = v1385
		goto L208
	} else {
		goto L218
	}
L218:
	;
	v1867 = int32(0)
	v1884 = v1370
	goto L219
L219:
	;
	if base.Ui32(int32(7)) < base.Ui32(v1867) {
		v4156 = v1339
		v4157 = v1340
		v4158 = v1341
		v4159 = v1342
		v4160 = v1343
		v4163 = v1346
		v4171 = v1354
		v4176 = v1359
		v4181 = v1364
		v4184 = v1367
		v4187 = v1884
		v4188 = v1371
		v4189 = v1372
		v4191 = v1374
		v4196 = v1379
		v4197 = v1380
		v4198 = v1381
		v4199 = v1382
		v4201 = v1384
		v4202 = v1385
		goto L208
	} else {
		goto L221
	}
L221:
	;
	if int32(base.Ui32(v1849)>>(uint(v1867)%32))&int32(1) != 0 {
		v4137 = v1884
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v1867 = v1867 + int32(1)
	v1884 = v4137
	goto L219
L223:
	;
	v1908 = v1355 + v1867<<(uint(int32(2))%32)
	v1909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 0, 4)))
	v1910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1909)), 4, 4)))
	if v1910 == int32(0) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v1913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 4, 4)))
	v1914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1913)), 4, 4)))
	v1915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1913)), 36, 4)))
	v1918 = F__ZN7handler10ha_rnd_posEPhS0_(m, v1914, v1915, v1909+int32(14))
	mBase = m.M
	v1919 = m.ExcPending
	if v1919 != 0 {
		v4951 = v1346
		goto L123
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	v1924 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1340)), 8, 4)))
	v1925 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1908))))
	v1926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 224, 4)))
	v1927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 228, 4)))
	if v1926 != v1927 {
		goto L233
	} else {
		goto L234
	}
L227:
	;
	if v1918 != 0 {
		v4354 = v1346
		v4357 = v1918
		goto L152
	} else {
		goto L228
	}
L228:
	;
	v1920 = F__ZN11FVectorNode16load_from_recordEP5TABLE(m, v1909, v1913)
	mBase = m.M
	v1921 = m.ExcPending
	if v1921 != 0 {
		v4951 = v1346
		goto L123
	} else {
		goto L229
	}
L229:
	;
	if v1920 != 0 {
		v4354 = v1346
		v4357 = v1920
		goto L152
	} else {
		goto L230
	}
L230:
	;
	goto L226
L231:
	;
	v4078 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+216))
	v4079 = int32(4)
	v4081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4078+v4079)), 0, 4)))
	v4084 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4081+v4079)), 0, 4)))
	v4085 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v1339))+24))
	v4088 = base.F32_mul(base.F32_mul(v1374, v4085), float32(0.5))
	v4090 = base.F32_div(base.F32_sub(v4084, v4088), v4088)
	v4096 = float32(1)
	v4137 = base.F32_mul(v4084, base.F32_add(base.F32_mul(v1381, base.F32_add(base.F32_div(base.F32_mul(v4090, float32(-5)), base.F32_sqrt(base.F32_add(base.F32_mul(base.F32_mul(v4090, float32(24)), v4090), v4096))), v4096)), v4096))
	goto L222
L232:
	;
	if v2223 != 0 {
		goto L333
	} else {
		goto L334
	}
L233:
	;
	v1929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925)), 4, 4)))
	v1933 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1925))))
	v1934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1933)), 460, 4)))
	switch v1934 {
	case 0:
		v2189 = float32(0)
		goto L236
	case 1:
		v2016 = int64(0)
		v2031 = int32(0)
		goto L238
	default:
		goto L239
	}
L234:
	;
	goto L235
L235:
	;
	v2231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925)), 4, 4)))
	v2232 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2231)), 8, 4)))
	v2233 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1925))))
	v2234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2233)), 460, 4)))
	v2235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 72, 4)))
	if v2235 == int32(0) {
		goto L253
	} else {
		goto L254
	}
L236:
	;
	v2218 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1929)), 8, 4)))
	v2219 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v1929))))
	v2220 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v1340))))
	goto L247
L237:
	;
	v2189 = base.F32_convert_i64_s(v2129)
	goto L236
L238:
	;
	v2058 = v2031 << (uint(int32(1)) % 32)
	v2068 = v2058 + v1929 + int32(12)
	v2069 = v1382 + v2058
	v2071 = v2016
	v2073 = v1934 - v2031
	goto L244
L239:
	;
	v1938 = v1934 & int32(-2)
	v1945 = v1359
	v1946 = v1929 + int32(12)
	v1950 = v1938
	v1953, v1953__h = 0x0, 0x0
	goto L240
L240:
	;
	v1988 = int32(0)
	v1995, v1995__h = base.Simd_p_fx594(m, v1945, v1946, v1953, v1953__h)
	v1996 = int32(4)
	v2001 = v1950 - int32(2)
	if v2001 != 0 {
		v1945 = v1945 + v1996
		v1946 = v1946 + v1996
		v1950 = v2001
		v1953, v1953__h = v1995, v1995__h
		goto L240
	} else {
		goto L242
	}
L241:
	;
	__sv21, __sv21__h = base.Simd_p_fx62(m, v1995, v1995__h)
	v2006 = base.Simd_p_i64x2_extract_lane(__sv21, __sv21__h, int32(0))
	if v1934 == v1938 {
		v2129 = v2006
		goto L237
	} else {
		goto L243
	}
L242:
	;
	goto L241
L243:
	;
	v2016 = v2006
	v2031 = v1938
	goto L238
L244:
	;
	v2111 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2069)), 0, 2))))
	v2112 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2068)), 0, 2))))
	v2114 = v2111*v2112 + v2071
	v2115 = int32(2)
	v2120 = v2073 - int32(1)
	if v2120 != 0 {
		v2068 = v2068 + v2115
		v2069 = v2069 + v2115
		v2071 = v2114
		v2073 = v2120
		goto L244
	} else {
		goto L246
	}
L245:
	;
	v2129 = v2114
	goto L237
L246:
	;
	goto L245
L247:
	;
	v2221 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))))
	v2223 = F_alloc_root(m, v2221, int32(8))
	mBase = m.M
	v2224 = m.ExcPending
	if v2224 != 0 {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	m.ExcPending = 0
	m.G0 = v1346
	F__ZSt9terminatev(m)
	mBase = m.M
	v2230 = m.ExcPending
	if v2230 != 0 {
		v4951 = v1346
		goto L123
	} else {
		goto L251
	}
L250:
	;
	goto L232
L251:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L252:
	;
	goto L285
L253:
	;
	v2238 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v2231))))
	switch v2234 {
	case 0:
		v2503 = float32(0)
		goto L256
	case 1:
		v2323 = int64(0)
		v2333 = int32(0)
		goto L258
	default:
		goto L259
	}
L254:
	;
	goto L255
L255:
	;
	v2532 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235<<(uint(int32(2))%32))), 16855208, 4)))
	v2541 = int32(0)
	v2548, v2548__h = 0x0, 0x0
	goto L267
L256:
	;
	v2525 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v1340))))
	v2962 = base.F32_sub(base.F32_add(v2238, v2525), base.F32_mul(base.F32_mul(v2232, v1924), v2503))
	goto L252
L257:
	;
	v2503 = base.F32_convert_i64_s(v2436)
	goto L256
L258:
	;
	v2365 = v2333 << (uint(int32(1)) % 32)
	v2375 = v2365 + v2231 + int32(12)
	v2376 = v1382 + v2365
	v2378 = v2323
	v2380 = v2234 - v2333
	goto L264
L259:
	;
	v2246 = v2234 & int32(-2)
	v2252 = v1359
	v2253 = v2231 + int32(12)
	v2257 = v2246
	v2260, v2260__h = 0x0, 0x0
	goto L260
L260:
	;
	v2295 = int32(0)
	v2302, v2302__h = base.Simd_p_fx594(m, v2252, v2253, v2260, v2260__h)
	v2303 = int32(4)
	v2308 = v2257 - int32(2)
	if v2308 != 0 {
		v2252 = v2252 + v2303
		v2253 = v2253 + v2303
		v2257 = v2308
		v2260, v2260__h = v2302, v2302__h
		goto L260
	} else {
		goto L262
	}
L261:
	;
	__sv22, __sv22__h = base.Simd_p_fx62(m, v2302, v2302__h)
	v2313 = base.Simd_p_i64x2_extract_lane(__sv22, __sv22__h, int32(0))
	if v2246 == v2234 {
		v2436 = v2313
		goto L257
	} else {
		goto L263
	}
L262:
	;
	goto L261
L263:
	;
	v2323 = v2313
	v2333 = v2246
	goto L258
L264:
	;
	v2418 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2376)), 0, 2))))
	v2419 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2375)), 0, 2))))
	v2421 = v2418*v2419 + v2378
	v2422 = int32(2)
	v2427 = v2380 - int32(1)
	if v2427 != 0 {
		v2375 = v2375 + v2422
		v2376 = v2376 + v2422
		v2378 = v2421
		v2380 = v2427
		goto L264
	} else {
		goto L266
	}
L265:
	;
	v2436 = v2421
	goto L257
L266:
	;
	goto L265
L267:
	;
	v2583 = v1340 + v2541
	v2584 = int32(16)
	v2586 = int32(0)
	v2589 = v2541 + v2231
	v2596 = int32(12)
	v2608, v2608__h = base.Simd_p_fx840(m, v2583, v2589, v2548, v2548__h)
	v2610 = v2541 + int32(8)
	if v2610 != int32(384) {
		v2541 = v2610
		v2548, v2548__h = v2608, v2608__h
		goto L267
	} else {
		goto L269
	}
L268:
	;
	v2614 = base.F32_mul(v2232, base.F32_neg(v1924))
	__sv23, __sv23__h = base.Simd_p_fx62(m, v2608, v2608__h)
	v2620 = base.F32_convert_i64_s(base.Simd_p_i64x2_extract_lane(__sv23, __sv23__h, int32(0)))
	v2622 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v2231))+4))
	v2623 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v1340))+4))
	v2629 = base.F32_mul(base.F32_div(base.F32_add(base.F32_mul(v2614, v2620), base.F32_add(v2622, v2623)), float32(192)), base.F32_convert_i32_u(v2234))
	if base.F32_gt(v2629, base.F32_mul(v1884, v2532)) != 0 {
		goto L270
	} else {
		goto L271
	}
L269:
	;
	goto L268
L270:
	;
	v2962 = v2629
	goto L252
L271:
	;
	goto L272
L272:
	;
	v2635 = v2234 - int32(192)
	switch v2635 {
	case 0:
		v2886 = v2620
		goto L273
	case 1:
		v2717 = int64(0)
		v2727 = int32(0)
		goto L275
	default:
		goto L276
	}
L273:
	;
	v2923 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v2231))))
	v2924 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v1340))))
	v2926 = base.F32_add(base.F32_mul(v2614, v2886), base.F32_add(v2923, v2924))
	v2928 = base.F64_promote_f32(base.F32_div(v2629, v2926))
	if base.Ui64(int64(-9007199254740993)) < base.Ui64(base.I64_reinterpret_f64(v2928)<<(uint(int64(1))%64)) {
		v2962 = v2926
		goto L252
	} else {
		goto L284
	}
L274:
	;
	v2886 = base.F32_add(v2620, base.F32_convert_i64_s(v2832))
	goto L273
L275:
	;
	v2758 = v2727 << (uint(int32(1)) % 32)
	v2771 = v2758 + v2231 + int32(396)
	v2772 = v1364 + v2758
	v2774 = v2717
	v2776 = v2234 - v2727 - int32(192)
	goto L281
L276:
	;
	v2640 = v2635 & int32(-2)
	v2646 = v1364
	v2647 = v2231 + int32(396)
	v2651 = v2640
	v2654, v2654__h = 0x0, 0x0
	goto L277
L277:
	;
	v2689 = int32(0)
	v2696, v2696__h = base.Simd_p_fx594(m, v2646, v2647, v2654, v2654__h)
	v2697 = int32(4)
	v2702 = v2651 - int32(2)
	if v2702 != 0 {
		v2646 = v2646 + v2697
		v2647 = v2647 + v2697
		v2651 = v2702
		v2654, v2654__h = v2696, v2696__h
		goto L277
	} else {
		goto L279
	}
L278:
	;
	__sv24, __sv24__h = base.Simd_p_fx62(m, v2696, v2696__h)
	v2707 = base.Simd_p_i64x2_extract_lane(__sv24, __sv24__h, int32(0))
	if v2640 == v2635 {
		v2832 = v2707
		goto L274
	} else {
		goto L280
	}
L279:
	;
	goto L278
L280:
	;
	v2717 = v2707
	v2727 = v2640
	goto L275
L281:
	;
	v2814 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2772)), 0, 2))))
	v2815 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 0, 2))))
	v2817 = v2814*v2815 + v2774
	v2818 = int32(2)
	v2823 = v2776 - int32(1)
	if v2823 != 0 {
		v2771 = v2771 + v2818
		v2772 = v2772 + v2818
		v2774 = v2817
		v2776 = v2823
		goto L281
	} else {
		goto L283
	}
L282:
	;
	v2832 = v2817
	goto L274
L283:
	;
	goto L282
L284:
	;
	v2934 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1339))+32))
	v2936 = v2934 + int64(1)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1339))+32)) = v2936
	v2938 = *(*float64)(unsafe.Add(mBase, uint64(uint32(v1339))+40))
	v2939 = base.F64_sub(v2928, v2938)
	v2941 = base.F64_div(v2939, base.F64_convert_i64_u(v2936))
	*(*float64)(unsafe.Add(mBase, uint64(uint32(v1339))+40)) = base.F64_add(v2938, v2941)
	v2944 = *(*float64)(unsafe.Add(mBase, uint64(uint32(v1339))+48))
	*(*float64)(unsafe.Add(mBase, uint64(uint32(v1339))+48)) = base.F64_add(v2944, base.F64_mul(base.F64_mul(v2939, v2941), base.F64_convert_i64_u(v2934)))
	v2962 = v2926
	goto L252
L285:
	;
	v2998 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))))
	v3000 = F_alloc_root(m, v2998, int32(8))
	mBase = m.M
	v3001 = m.ExcPending
	if v3001 != 0 {
		goto L287
	} else {
		goto L288
	}
L286:
	;
	if v3000 != 0 {
		goto L290
	} else {
		goto L291
	}
L287:
	;
	m.ExcPending = 0
	m.G0 = v1346
	F__ZSt9terminatev(m)
	mBase = m.M
	v3007 = m.ExcPending
	if v3007 != 0 {
		v4951 = v1346
		goto L123
	} else {
		goto L289
	}
L288:
	;
	goto L286
L289:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L290:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3000)), 4, 4))) = v2962
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3000)))) = v1925
	goto L292
L291:
	;
	goto L292
L292:
	;
	v3010 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+208))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+208)) = v3010 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367+v3010<<(uint(int32(2))%32))), 0, 4))) = v1925
	v3018 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+208))
	if v3018 == int32(8) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v3026 = v1354 + int32(20)
	v3027 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 0, 4))))
	v3029 = v3027 ^ int64(-4090762196417718878)
	v3032 = int64(16)
	v3038 = int64(-6939452855193903323)
	v3039 = (base.I64_rotl(v3029, int64(40)) ^ (v3029<<(uint(v3032)%64) | int64(51002)) ^ v3029) * v3038
	v3046 = (int64(base.Ui64(v3039)>>(uint(int64(35))%64)) + int64(8) ^ v3039) * v3038
	v3049 = int64(base.Ui64(v3046)>>(uint(int64(28))%64)) ^ v3046
	v3051 = int32(3)
	v3056 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3026+int32(base.Ui32(base.I32_wrap_i64(v3049))>>(uint(v3051)%32))&int32(127))), 0, 8)))
	v3061 = int64(base.Ui64(v3056)>>(uint(v3049&int64(7))%64)) & int64(144115188075855871)
	v3062 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3063 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3072 = v3062 + base.I32_wrap_i64((v3063-int64(1))&int64(base.Ui64(v3049)>>(uint(v3032)%64)))<<(uint(v3051)%32)
	v3073 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3072)), 0, 8)))
	if v3049&int64(64512) != int64(0) {
		goto L297
	} else {
		goto L298
	}
L294:
	;
	goto L295
L295:
	;
	v3485 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+212))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+212)) = v3485 + int32(1)
	v3489 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3000)), 4, 4)))
	if base.F32_le(v3489, v1341) != 0 {
		v4137 = v1884
		goto L222
	} else {
		goto L321
	}
L296:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+208)) = int32(0)
	goto L295
L297:
	;
	v3081 = base.I64_rotl(v3061, int64(base.Ui64(v3049)>>(uint(int64(10))%64)))
	goto L299
L298:
	;
	v3081 = v3061
	goto L299
L299:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3072)))) = v3073 | v3081
	v3084 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 4, 4))))
	v3086 = v3084 ^ int64(-4090762196417718878)
	v3089 = int64(16)
	v3095 = int64(-6939452855193903323)
	v3096 = (base.I64_rotl(v3086, int64(40)) ^ (v3086<<(uint(v3089)%64) | int64(51002)) ^ v3086) * v3095
	v3103 = (int64(base.Ui64(v3096)>>(uint(int64(35))%64)) + int64(8) ^ v3096) * v3095
	v3106 = int64(base.Ui64(v3103)>>(uint(int64(28))%64)) ^ v3103
	v3108 = int32(3)
	v3113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3026+int32(base.Ui32(base.I32_wrap_i64(v3106))>>(uint(v3108)%32))&int32(127))), 0, 8)))
	v3118 = int64(base.Ui64(v3113)>>(uint(v3106&int64(7))%64)) & int64(144115188075855871)
	v3119 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3120 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3129 = v3119 + base.I32_wrap_i64((v3120-int64(1))&int64(base.Ui64(v3106)>>(uint(v3089)%64)))<<(uint(v3108)%32)
	v3130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3129)), 0, 8)))
	if v3106&int64(64512) != int64(0) {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	v3138 = base.I64_rotl(v3118, int64(base.Ui64(v3106)>>(uint(int64(10))%64)))
	goto L302
L301:
	;
	v3138 = v3118
	goto L302
L302:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3129)))) = v3130 | v3138
	v3141 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 8, 4))))
	v3143 = v3141 ^ int64(-4090762196417718878)
	v3146 = int64(16)
	v3152 = int64(-6939452855193903323)
	v3153 = (base.I64_rotl(v3143, int64(40)) ^ (v3143<<(uint(v3146)%64) | int64(51002)) ^ v3143) * v3152
	v3160 = (int64(base.Ui64(v3153)>>(uint(int64(35))%64)) + int64(8) ^ v3153) * v3152
	v3163 = int64(base.Ui64(v3160)>>(uint(int64(28))%64)) ^ v3160
	v3165 = int32(3)
	v3170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3026+int32(base.Ui32(base.I32_wrap_i64(v3163))>>(uint(v3165)%32))&int32(127))), 0, 8)))
	v3175 = int64(base.Ui64(v3170)>>(uint(v3163&int64(7))%64)) & int64(144115188075855871)
	v3176 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3177 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3186 = v3176 + base.I32_wrap_i64((v3177-int64(1))&int64(base.Ui64(v3163)>>(uint(v3146)%64)))<<(uint(v3165)%32)
	v3187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3186)), 0, 8)))
	if v3163&int64(64512) != int64(0) {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v3195 = base.I64_rotl(v3175, int64(base.Ui64(v3163)>>(uint(int64(10))%64)))
	goto L305
L304:
	;
	v3195 = v3175
	goto L305
L305:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3186)))) = v3187 | v3195
	v3198 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 12, 4))))
	v3200 = v3198 ^ int64(-4090762196417718878)
	v3203 = int64(16)
	v3209 = int64(-6939452855193903323)
	v3210 = (base.I64_rotl(v3200, int64(40)) ^ (v3200<<(uint(v3203)%64) | int64(51002)) ^ v3200) * v3209
	v3217 = (int64(base.Ui64(v3210)>>(uint(int64(35))%64)) + int64(8) ^ v3210) * v3209
	v3220 = int64(base.Ui64(v3217)>>(uint(int64(28))%64)) ^ v3217
	v3222 = int32(3)
	v3227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3026+int32(base.Ui32(base.I32_wrap_i64(v3220))>>(uint(v3222)%32))&int32(127))), 0, 8)))
	v3232 = int64(base.Ui64(v3227)>>(uint(v3220&int64(7))%64)) & int64(144115188075855871)
	v3233 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3234 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3243 = v3233 + base.I32_wrap_i64((v3234-int64(1))&int64(base.Ui64(v3220)>>(uint(v3203)%64)))<<(uint(v3222)%32)
	v3244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3243)), 0, 8)))
	if v3220&int64(64512) != int64(0) {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v3252 = base.I64_rotl(v3232, int64(base.Ui64(v3220)>>(uint(int64(10))%64)))
	goto L308
L307:
	;
	v3252 = v3232
	goto L308
L308:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3243)))) = v3244 | v3252
	v3255 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 16, 4))))
	v3257 = v3255 ^ int64(-4090762196417718878)
	v3260 = int64(16)
	v3266 = int64(-6939452855193903323)
	v3267 = (base.I64_rotl(v3257, int64(40)) ^ (v3257<<(uint(v3260)%64) | int64(51002)) ^ v3257) * v3266
	v3274 = (int64(base.Ui64(v3267)>>(uint(int64(35))%64)) + int64(8) ^ v3267) * v3266
	v3277 = int64(base.Ui64(v3274)>>(uint(int64(28))%64)) ^ v3274
	v3279 = int32(3)
	v3284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3026+int32(base.Ui32(base.I32_wrap_i64(v3277))>>(uint(v3279)%32))&int32(127))), 0, 8)))
	v3289 = int64(base.Ui64(v3284)>>(uint(v3277&int64(7))%64)) & int64(144115188075855871)
	v3290 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3291 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3300 = v3290 + base.I32_wrap_i64((v3291-int64(1))&int64(base.Ui64(v3277)>>(uint(v3260)%64)))<<(uint(v3279)%32)
	v3301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3300)), 0, 8)))
	if v3277&int64(64512) != int64(0) {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	v3309 = base.I64_rotl(v3289, int64(base.Ui64(v3277)>>(uint(int64(10))%64)))
	goto L311
L310:
	;
	v3309 = v3289
	goto L311
L311:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3300)))) = v3301 | v3309
	v3312 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 20, 4))))
	v3314 = v3312 ^ int64(-4090762196417718878)
	v3317 = int64(16)
	v3323 = int64(-6939452855193903323)
	v3324 = (base.I64_rotl(v3314, int64(40)) ^ (v3314<<(uint(v3317)%64) | int64(51002)) ^ v3314) * v3323
	v3331 = (int64(base.Ui64(v3324)>>(uint(int64(35))%64)) + int64(8) ^ v3324) * v3323
	v3334 = int64(base.Ui64(v3331)>>(uint(int64(28))%64)) ^ v3331
	v3336 = int32(3)
	v3341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3026+int32(base.Ui32(base.I32_wrap_i64(v3334))>>(uint(v3336)%32))&int32(127))), 0, 8)))
	v3346 = int64(base.Ui64(v3341)>>(uint(v3334&int64(7))%64)) & int64(144115188075855871)
	v3347 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3348 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3357 = v3347 + base.I32_wrap_i64((v3348-int64(1))&int64(base.Ui64(v3334)>>(uint(v3317)%64)))<<(uint(v3336)%32)
	v3358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3357)), 0, 8)))
	if v3334&int64(64512) != int64(0) {
		goto L312
	} else {
		goto L313
	}
L312:
	;
	v3366 = base.I64_rotl(v3346, int64(base.Ui64(v3334)>>(uint(int64(10))%64)))
	goto L314
L313:
	;
	v3366 = v3346
	goto L314
L314:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3357)))) = v3358 | v3366
	v3369 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 24, 4))))
	v3371 = v3369 ^ int64(-4090762196417718878)
	v3374 = int64(16)
	v3380 = int64(-6939452855193903323)
	v3381 = (base.I64_rotl(v3371, int64(40)) ^ (v3371<<(uint(v3374)%64) | int64(51002)) ^ v3371) * v3380
	v3388 = (int64(base.Ui64(v3381)>>(uint(int64(35))%64)) + int64(8) ^ v3381) * v3380
	v3391 = int64(base.Ui64(v3388)>>(uint(int64(28))%64)) ^ v3388
	v3393 = int32(3)
	v3398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3026+int32(base.Ui32(base.I32_wrap_i64(v3391))>>(uint(v3393)%32))&int32(127))), 0, 8)))
	v3403 = int64(base.Ui64(v3398)>>(uint(v3391&int64(7))%64)) & int64(144115188075855871)
	v3404 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3405 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3414 = v3404 + base.I32_wrap_i64((v3405-int64(1))&int64(base.Ui64(v3391)>>(uint(v3374)%64)))<<(uint(v3393)%32)
	v3415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3414)), 0, 8)))
	if v3391&int64(64512) != int64(0) {
		goto L315
	} else {
		goto L316
	}
L315:
	;
	v3423 = base.I64_rotl(v3403, int64(base.Ui64(v3391)>>(uint(int64(10))%64)))
	goto L317
L316:
	;
	v3423 = v3403
	goto L317
L317:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3414)))) = v3415 | v3423
	v3426 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 28, 4))))
	v3428 = v3426 ^ int64(-4090762196417718878)
	v3431 = int64(16)
	v3437 = int64(-6939452855193903323)
	v3438 = (base.I64_rotl(v3428, int64(40)) ^ (v3428<<(uint(v3431)%64) | int64(51002)) ^ v3428) * v3437
	v3445 = (int64(base.Ui64(v3438)>>(uint(int64(35))%64)) + int64(8) ^ v3438) * v3437
	v3448 = int64(base.Ui64(v3445)>>(uint(int64(28))%64)) ^ v3445
	v3450 = int32(3)
	v3455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3026+int32(base.Ui32(base.I32_wrap_i64(v3448))>>(uint(v3450)%32))&int32(127))), 0, 8)))
	v3460 = int64(base.Ui64(v3455)>>(uint(v3448&int64(7))%64)) & int64(144115188075855871)
	v3461 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3462 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3471 = v3461 + base.I32_wrap_i64((v3462-int64(1))&int64(base.Ui64(v3448)>>(uint(v3431)%64)))<<(uint(v3450)%32)
	v3472 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3471)), 0, 8)))
	if v3448&int64(64512) != int64(0) {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	v3480 = base.I64_rotl(v3460, int64(base.Ui64(v3448)>>(uint(int64(10))%64)))
	goto L320
L319:
	;
	v3480 = v3460
	goto L320
L320:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3471)))) = v3472 | v3480
	goto L296
L321:
	;
	if base.F32_lt(v3489, v1884) == int32(0) {
		v4137 = v1884
		goto L222
	} else {
		goto L322
	}
L322:
	;
	v3494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 260, 4)))
	v3495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 264, 4)))
	if v3494 == v3495 {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+260)) = v3494 - int32(1)
	goto L325
L324:
	;
	goto L325
L325:
	;
	F_queue_insert(m, v1346+int32(252), v3000)
	mBase = m.M
	v3503 = m.ExcPending
	if v3503 != 0 {
		v4951 = v1346
		goto L123
	} else {
		goto L326
	}
L326:
	;
	if v1379 != 0 {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	v3504 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3000))))
	v3505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3504)), 13, 1))))
	if v3505&int32(2) != 0 {
		v4137 = v1884
		goto L222
	} else {
		goto L330
	}
L328:
	;
	goto L329
L329:
	;
	v3508 = *(*float32)(unsafe.Add(mBase, uint64(uint32(v3000))+4))
	v3509 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+216))
	v3510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3509)), 4, 4)))
	v3511 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3510)), 4, 4)))
	if base.F32_lt(v3508, v3511) == int32(0) {
		v4137 = v1884
		goto L222
	} else {
		goto L331
	}
L330:
	;
	goto L329
L331:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3509))+4)) = v3000
	F__downheap(m, v1346+int32(216), int32(1))
	mBase = m.M
	v3520 = m.ExcPending
	if v3520 != 0 {
		v4951 = v1346
		goto L123
	} else {
		goto L332
	}
L332:
	;
	goto L231
L333:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2223)), 4, 4))) = base.F32_sub(base.F32_add(v2219, v2220), base.F32_mul(base.F32_mul(v2218, v1924), v2189))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2223)))) = v1925
	goto L335
L334:
	;
	goto L335
L335:
	;
	v3527 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+208))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+208)) = v3527 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367+v3527<<(uint(int32(2))%32))), 0, 4))) = v1925
	v3535 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+208))
	if v3535 == int32(8) {
		goto L336
	} else {
		goto L337
	}
L336:
	;
	v3543 = v1354 + int32(20)
	v3544 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 0, 4))))
	v3546 = v3544 ^ int64(-4090762196417718878)
	v3549 = int64(16)
	v3555 = int64(-6939452855193903323)
	v3556 = (base.I64_rotl(v3546, int64(40)) ^ (v3546<<(uint(v3549)%64) | int64(51002)) ^ v3546) * v3555
	v3563 = (int64(base.Ui64(v3556)>>(uint(int64(35))%64)) + int64(8) ^ v3556) * v3555
	v3566 = int64(base.Ui64(v3563)>>(uint(int64(28))%64)) ^ v3563
	v3568 = int32(3)
	v3573 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3543+int32(base.Ui32(base.I32_wrap_i64(v3566))>>(uint(v3568)%32))&int32(127))), 0, 8)))
	v3578 = int64(base.Ui64(v3573)>>(uint(v3566&int64(7))%64)) & int64(144115188075855871)
	v3579 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3580 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3589 = v3579 + base.I32_wrap_i64((v3580-int64(1))&int64(base.Ui64(v3566)>>(uint(v3549)%64)))<<(uint(v3568)%32)
	v3590 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3589)), 0, 8)))
	if v3566&int64(64512) != int64(0) {
		goto L340
	} else {
		goto L341
	}
L337:
	;
	goto L338
L338:
	;
	v4002 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+212))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+212)) = v4002 + int32(1)
	v4006 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2223)), 4, 4)))
	if base.F32_le(v4006, v1341) != 0 {
		v4137 = v1884
		goto L222
	} else {
		goto L364
	}
L339:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+208)) = int32(0)
	goto L338
L340:
	;
	v3598 = base.I64_rotl(v3578, int64(base.Ui64(v3566)>>(uint(int64(10))%64)))
	goto L342
L341:
	;
	v3598 = v3578
	goto L342
L342:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3589)))) = v3590 | v3598
	v3601 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 4, 4))))
	v3603 = v3601 ^ int64(-4090762196417718878)
	v3606 = int64(16)
	v3612 = int64(-6939452855193903323)
	v3613 = (base.I64_rotl(v3603, int64(40)) ^ (v3603<<(uint(v3606)%64) | int64(51002)) ^ v3603) * v3612
	v3620 = (int64(base.Ui64(v3613)>>(uint(int64(35))%64)) + int64(8) ^ v3613) * v3612
	v3623 = int64(base.Ui64(v3620)>>(uint(int64(28))%64)) ^ v3620
	v3625 = int32(3)
	v3630 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3543+int32(base.Ui32(base.I32_wrap_i64(v3623))>>(uint(v3625)%32))&int32(127))), 0, 8)))
	v3635 = int64(base.Ui64(v3630)>>(uint(v3623&int64(7))%64)) & int64(144115188075855871)
	v3636 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3637 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3646 = v3636 + base.I32_wrap_i64((v3637-int64(1))&int64(base.Ui64(v3623)>>(uint(v3606)%64)))<<(uint(v3625)%32)
	v3647 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3646)), 0, 8)))
	if v3623&int64(64512) != int64(0) {
		goto L343
	} else {
		goto L344
	}
L343:
	;
	v3655 = base.I64_rotl(v3635, int64(base.Ui64(v3623)>>(uint(int64(10))%64)))
	goto L345
L344:
	;
	v3655 = v3635
	goto L345
L345:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3646)))) = v3647 | v3655
	v3658 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 8, 4))))
	v3660 = v3658 ^ int64(-4090762196417718878)
	v3663 = int64(16)
	v3669 = int64(-6939452855193903323)
	v3670 = (base.I64_rotl(v3660, int64(40)) ^ (v3660<<(uint(v3663)%64) | int64(51002)) ^ v3660) * v3669
	v3677 = (int64(base.Ui64(v3670)>>(uint(int64(35))%64)) + int64(8) ^ v3670) * v3669
	v3680 = int64(base.Ui64(v3677)>>(uint(int64(28))%64)) ^ v3677
	v3682 = int32(3)
	v3687 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3543+int32(base.Ui32(base.I32_wrap_i64(v3680))>>(uint(v3682)%32))&int32(127))), 0, 8)))
	v3692 = int64(base.Ui64(v3687)>>(uint(v3680&int64(7))%64)) & int64(144115188075855871)
	v3693 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3694 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3703 = v3693 + base.I32_wrap_i64((v3694-int64(1))&int64(base.Ui64(v3680)>>(uint(v3663)%64)))<<(uint(v3682)%32)
	v3704 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3703)), 0, 8)))
	if v3680&int64(64512) != int64(0) {
		goto L346
	} else {
		goto L347
	}
L346:
	;
	v3712 = base.I64_rotl(v3692, int64(base.Ui64(v3680)>>(uint(int64(10))%64)))
	goto L348
L347:
	;
	v3712 = v3692
	goto L348
L348:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3703)))) = v3704 | v3712
	v3715 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 12, 4))))
	v3717 = v3715 ^ int64(-4090762196417718878)
	v3720 = int64(16)
	v3726 = int64(-6939452855193903323)
	v3727 = (base.I64_rotl(v3717, int64(40)) ^ (v3717<<(uint(v3720)%64) | int64(51002)) ^ v3717) * v3726
	v3734 = (int64(base.Ui64(v3727)>>(uint(int64(35))%64)) + int64(8) ^ v3727) * v3726
	v3737 = int64(base.Ui64(v3734)>>(uint(int64(28))%64)) ^ v3734
	v3739 = int32(3)
	v3744 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3543+int32(base.Ui32(base.I32_wrap_i64(v3737))>>(uint(v3739)%32))&int32(127))), 0, 8)))
	v3749 = int64(base.Ui64(v3744)>>(uint(v3737&int64(7))%64)) & int64(144115188075855871)
	v3750 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3751 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3760 = v3750 + base.I32_wrap_i64((v3751-int64(1))&int64(base.Ui64(v3737)>>(uint(v3720)%64)))<<(uint(v3739)%32)
	v3761 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3760)), 0, 8)))
	if v3737&int64(64512) != int64(0) {
		goto L349
	} else {
		goto L350
	}
L349:
	;
	v3769 = base.I64_rotl(v3749, int64(base.Ui64(v3737)>>(uint(int64(10))%64)))
	goto L351
L350:
	;
	v3769 = v3749
	goto L351
L351:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3760)))) = v3761 | v3769
	v3772 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 16, 4))))
	v3774 = v3772 ^ int64(-4090762196417718878)
	v3777 = int64(16)
	v3783 = int64(-6939452855193903323)
	v3784 = (base.I64_rotl(v3774, int64(40)) ^ (v3774<<(uint(v3777)%64) | int64(51002)) ^ v3774) * v3783
	v3791 = (int64(base.Ui64(v3784)>>(uint(int64(35))%64)) + int64(8) ^ v3784) * v3783
	v3794 = int64(base.Ui64(v3791)>>(uint(int64(28))%64)) ^ v3791
	v3796 = int32(3)
	v3801 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3543+int32(base.Ui32(base.I32_wrap_i64(v3794))>>(uint(v3796)%32))&int32(127))), 0, 8)))
	v3806 = int64(base.Ui64(v3801)>>(uint(v3794&int64(7))%64)) & int64(144115188075855871)
	v3807 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3808 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3817 = v3807 + base.I32_wrap_i64((v3808-int64(1))&int64(base.Ui64(v3794)>>(uint(v3777)%64)))<<(uint(v3796)%32)
	v3818 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3817)), 0, 8)))
	if v3794&int64(64512) != int64(0) {
		goto L352
	} else {
		goto L353
	}
L352:
	;
	v3826 = base.I64_rotl(v3806, int64(base.Ui64(v3794)>>(uint(int64(10))%64)))
	goto L354
L353:
	;
	v3826 = v3806
	goto L354
L354:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3817)))) = v3818 | v3826
	v3829 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 20, 4))))
	v3831 = v3829 ^ int64(-4090762196417718878)
	v3834 = int64(16)
	v3840 = int64(-6939452855193903323)
	v3841 = (base.I64_rotl(v3831, int64(40)) ^ (v3831<<(uint(v3834)%64) | int64(51002)) ^ v3831) * v3840
	v3848 = (int64(base.Ui64(v3841)>>(uint(int64(35))%64)) + int64(8) ^ v3841) * v3840
	v3851 = int64(base.Ui64(v3848)>>(uint(int64(28))%64)) ^ v3848
	v3853 = int32(3)
	v3858 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3543+int32(base.Ui32(base.I32_wrap_i64(v3851))>>(uint(v3853)%32))&int32(127))), 0, 8)))
	v3863 = int64(base.Ui64(v3858)>>(uint(v3851&int64(7))%64)) & int64(144115188075855871)
	v3864 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3865 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3874 = v3864 + base.I32_wrap_i64((v3865-int64(1))&int64(base.Ui64(v3851)>>(uint(v3834)%64)))<<(uint(v3853)%32)
	v3875 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3874)), 0, 8)))
	if v3851&int64(64512) != int64(0) {
		goto L355
	} else {
		goto L356
	}
L355:
	;
	v3883 = base.I64_rotl(v3863, int64(base.Ui64(v3851)>>(uint(int64(10))%64)))
	goto L357
L356:
	;
	v3883 = v3863
	goto L357
L357:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3874)))) = v3875 | v3883
	v3886 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 24, 4))))
	v3888 = v3886 ^ int64(-4090762196417718878)
	v3891 = int64(16)
	v3897 = int64(-6939452855193903323)
	v3898 = (base.I64_rotl(v3888, int64(40)) ^ (v3888<<(uint(v3891)%64) | int64(51002)) ^ v3888) * v3897
	v3905 = (int64(base.Ui64(v3898)>>(uint(int64(35))%64)) + int64(8) ^ v3898) * v3897
	v3908 = int64(base.Ui64(v3905)>>(uint(int64(28))%64)) ^ v3905
	v3910 = int32(3)
	v3915 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3543+int32(base.Ui32(base.I32_wrap_i64(v3908))>>(uint(v3910)%32))&int32(127))), 0, 8)))
	v3920 = int64(base.Ui64(v3915)>>(uint(v3908&int64(7))%64)) & int64(144115188075855871)
	v3921 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3922 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3931 = v3921 + base.I32_wrap_i64((v3922-int64(1))&int64(base.Ui64(v3908)>>(uint(v3891)%64)))<<(uint(v3910)%32)
	v3932 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3931)), 0, 8)))
	if v3908&int64(64512) != int64(0) {
		goto L358
	} else {
		goto L359
	}
L358:
	;
	v3940 = base.I64_rotl(v3920, int64(base.Ui64(v3908)>>(uint(int64(10))%64)))
	goto L360
L359:
	;
	v3940 = v3920
	goto L360
L360:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3931)))) = v3932 | v3940
	v3943 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 28, 4))))
	v3945 = v3943 ^ int64(-4090762196417718878)
	v3948 = int64(16)
	v3954 = int64(-6939452855193903323)
	v3955 = (base.I64_rotl(v3945, int64(40)) ^ (v3945<<(uint(v3948)%64) | int64(51002)) ^ v3945) * v3954
	v3962 = (int64(base.Ui64(v3955)>>(uint(int64(35))%64)) + int64(8) ^ v3955) * v3954
	v3965 = int64(base.Ui64(v3962)>>(uint(int64(28))%64)) ^ v3962
	v3967 = int32(3)
	v3972 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3543+int32(base.Ui32(base.I32_wrap_i64(v3965))>>(uint(v3967)%32))&int32(127))), 0, 8)))
	v3977 = int64(base.Ui64(v3972)>>(uint(v3965&int64(7))%64)) & int64(144115188075855871)
	v3978 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1354))+156))
	v3979 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1354))+8))
	v3988 = v3978 + base.I32_wrap_i64((v3979-int64(1))&int64(base.Ui64(v3965)>>(uint(v3948)%64)))<<(uint(v3967)%32)
	v3989 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3988)), 0, 8)))
	if v3965&int64(64512) != int64(0) {
		goto L361
	} else {
		goto L362
	}
L361:
	;
	v3997 = base.I64_rotl(v3977, int64(base.Ui64(v3965)>>(uint(int64(10))%64)))
	goto L363
L362:
	;
	v3997 = v3977
	goto L363
L363:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3988)))) = v3989 | v3997
	goto L339
L364:
	;
	v4008 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 24, 4)))
	if base.F32_gt(v4006, v4008) != 0 {
		goto L365
	} else {
		goto L366
	}
L365:
	;
	v4010 = v4006
	goto L367
L366:
	;
	v4010 = v4008
	goto L367
L367:
	;
	*(*float32)(unsafe.Add(mBase, uint64(uint32(v1339))+24)) = v4010
	v4012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 260, 4)))
	v4013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1346)), 264, 4)))
	if v4012 == v4013 {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1346))+260)) = v4012 - int32(1)
	goto L370
L369:
	;
	goto L370
L370:
	;
	F_queue_insert(m, v1346+int32(252), v2223)
	mBase = m.M
	v4021 = m.ExcPending
	if v4021 != 0 {
		v4951 = v1346
		goto L123
	} else {
		goto L371
	}
L371:
	;
	if v1379 != 0 {
		goto L372
	} else {
		goto L373
	}
L372:
	;
	v4022 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2223))))
	v4023 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4022)), 13, 1))))
	if v4023&int32(2) != 0 {
		v4137 = v1884
		goto L222
	} else {
		goto L375
	}
L373:
	;
	goto L374
L374:
	;
	F_queue_insert(m, v1346+int32(216), v2223)
	mBase = m.M
	v4029 = m.ExcPending
	if v4029 != 0 {
		v4951 = v1346
		goto L123
	} else {
		goto L376
	}
L375:
	;
	goto L374
L376:
	;
	goto L231
L377:
	;
	goto L386
L378:
	;
	v4209 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v809))+212))
	v4210 = base.F64_convert_i32_u(v4209)
	if base.F64_lt(v835, v4210) == int32(0) {
		goto L377
	} else {
		goto L379
	}
L379:
	;
	goto L380
L380:
	;
	v4215 = F_log(m, base.F64_div(v4210, v843))
	mBase = m.M
	v4216 = F_log(m, v847)
	mBase = m.M
	goto L381
L381:
	;
	v4217 = base.F64_div(v4215, v4216)
	v4218 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 16, 8)))
	if base.F64_gt(v4217, v4218) != 0 {
		goto L383
	} else {
		goto L384
	}
L383:
	;
	v4220 = v4217
	goto L385
L384:
	;
	v4220 = v4218
	goto L385
L385:
	;
	*(*float64)(unsafe.Add(mBase, uint64(uint32(v802))+16)) = v4220
	goto L377
L386:
	;
	v4274 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v809))+224))
	if base.Ui32(v805) < base.Ui32(v4274) {
		goto L388
	} else {
		goto L389
	}
L387:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 4, 4))) = v4274
	v4282 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v806))))
	v4291 = v4282 + v4274<<(uint(int32(2))%32)
	v4292 = v4274
	goto L392
L388:
	;
	v4279 = F_queue_remove(m, v809+int32(216), int32(1))
	mBase = m.M
	v4280 = m.ExcPending
	if v4280 != 0 {
		v4951 = v809
		goto L123
	} else {
		goto L391
	}
L389:
	;
	goto L390
L390:
	;
	goto L387
L391:
	;
	goto L386
L392:
	;
	if v4292 == int32(0) {
		goto L394
	} else {
		goto L395
	}
L394:
	;
	v4354 = v809
	v4357 = int32(0)
	goto L152
L395:
	;
	goto L396
L396:
	;
	v4340 = F_queue_remove(m, v809+int32(216), int32(1))
	mBase = m.M
	v4341 = m.ExcPending
	if v4341 != 0 {
		v4951 = v809
		goto L123
	} else {
		goto L397
	}
L397:
	;
	v4343 = v4291 - int32(4)
	v4344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4340)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4343)), 0, 4))) = v4344
	v4346 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v809))+224))
	v4291 = v4343
	v4292 = v4346
	goto L392
L398:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4354)), 168, 4))) = v4395
	v4397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4354)), 172, 4)))
	if v4395 == int32(0) {
		goto L402
	} else {
		goto L403
	}
L399:
	;
	goto L400
L400:
	;
	goto L405
L401:
	;
	goto L400
L402:
	;
	F_dlfree(m, v4395)
	mBase = m.M
	goto L401
L403:
	;
	v4401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v4401 == int32(0) {
		goto L402
	} else {
		goto L404
	}
L404:
	;
	v4405 = F_malloc_usable_size(m, v4395)
	mBase = m.M
	v4408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v4405))
	goto L402
L405:
	;
	F_delete_queue(m, v4354+int32(216))
	mBase = m.M
	v4413 = m.ExcPending
	if v4413 != 0 {
		goto L407
	} else {
		goto L408
	}
L406:
	;
	goto L410
L407:
	;
	m.ExcPending = 0
	m.G0 = v4354
	F__ZSt9terminatev(m)
	mBase = m.M
	v4419 = m.ExcPending
	if v4419 != 0 {
		v4951 = v4354
		goto L123
	} else {
		goto L409
	}
L408:
	;
	goto L406
L409:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L410:
	;
	F_delete_queue(m, v4354+int32(252))
	mBase = m.M
	v4423 = m.ExcPending
	if v4423 != 0 {
		goto L412
	} else {
		goto L413
	}
L411:
	;
	m.G0 = v4354 + int32(288)
	return v4357
L412:
	;
	m.ExcPending = 0
	m.G0 = v4354
	F__ZSt9terminatev(m)
	mBase = m.M
	v4429 = m.ExcPending
	if v4429 != 0 {
		v4951 = v4354
		goto L123
	} else {
		goto L414
	}
L413:
	;
	goto L411
L414:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L415:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 4, 4))) = base.F32_sub(base.F32_add(v741, v743), base.F32_mul(base.F32_mul(v740, v742), v704))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v746)))) = v450
	goto L417
L416:
	;
	goto L417
L417:
	;
	v4440 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v51))+208))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v51))+208)) = v4440 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v4440<<(uint(int32(2))%32))), 0, 4))) = v450
	v4448 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v51))+208))
	if v4448 == int32(8) {
		goto L418
	} else {
		goto L419
	}
L418:
	;
	v4456 = v51 + int32(28)
	v4457 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4))))
	v4459 = v4457 ^ int64(-4090762196417718878)
	v4462 = int64(16)
	v4468 = int64(-6939452855193903323)
	v4469 = (base.I64_rotl(v4459, int64(40)) ^ (v4459<<(uint(v4462)%64) | int64(51002)) ^ v4459) * v4468
	v4476 = (int64(base.Ui64(v4469)>>(uint(int64(35))%64)) + int64(8) ^ v4469) * v4468
	v4479 = int64(base.Ui64(v4476)>>(uint(int64(28))%64)) ^ v4476
	v4481 = int32(3)
	v4486 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4456+int32(base.Ui32(base.I32_wrap_i64(v4479))>>(uint(v4481)%32))&int32(127))), 0, 8)))
	v4491 = int64(base.Ui64(v4486)>>(uint(v4479&int64(7))%64)) & int64(144115188075855871)
	v4492 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v96))+156))
	v4493 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v96))+8))
	v4502 = v4492 + base.I32_wrap_i64((v4493-int64(1))&int64(base.Ui64(v4479)>>(uint(v4462)%64)))<<(uint(v4481)%32)
	v4503 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4502)), 0, 8)))
	if v4479&int64(64512) != int64(0) {
		goto L422
	} else {
		goto L423
	}
L419:
	;
	goto L420
L420:
	;
	v4915 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v51))+212))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v51))+212)) = v4915 + int32(1)
	v4919 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 4, 4)))
	v4920 = *(*float32)(unsafe.Add(mBase, uint64(uint32(l0))+24))
	if base.F32_gt(v4919, v4920) != 0 {
		goto L446
	} else {
		goto L447
	}
L421:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v51))+208)) = int32(0)
	goto L420
L422:
	;
	v4511 = base.I64_rotl(v4491, int64(base.Ui64(v4479)>>(uint(int64(10))%64)))
	goto L424
L423:
	;
	v4511 = v4491
	goto L424
L424:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v4502)))) = v4503 | v4511
	v4514 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 4, 4))))
	v4516 = v4514 ^ int64(-4090762196417718878)
	v4519 = int64(16)
	v4525 = int64(-6939452855193903323)
	v4526 = (base.I64_rotl(v4516, int64(40)) ^ (v4516<<(uint(v4519)%64) | int64(51002)) ^ v4516) * v4525
	v4533 = (int64(base.Ui64(v4526)>>(uint(int64(35))%64)) + int64(8) ^ v4526) * v4525
	v4536 = int64(base.Ui64(v4533)>>(uint(int64(28))%64)) ^ v4533
	v4538 = int32(3)
	v4543 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4456+int32(base.Ui32(base.I32_wrap_i64(v4536))>>(uint(v4538)%32))&int32(127))), 0, 8)))
	v4548 = int64(base.Ui64(v4543)>>(uint(v4536&int64(7))%64)) & int64(144115188075855871)
	v4549 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v96))+156))
	v4550 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v96))+8))
	v4559 = v4549 + base.I32_wrap_i64((v4550-int64(1))&int64(base.Ui64(v4536)>>(uint(v4519)%64)))<<(uint(v4538)%32)
	v4560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4559)), 0, 8)))
	if v4536&int64(64512) != int64(0) {
		goto L425
	} else {
		goto L426
	}
L425:
	;
	v4568 = base.I64_rotl(v4548, int64(base.Ui64(v4536)>>(uint(int64(10))%64)))
	goto L427
L426:
	;
	v4568 = v4548
	goto L427
L427:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v4559)))) = v4560 | v4568
	v4571 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 8, 4))))
	v4573 = v4571 ^ int64(-4090762196417718878)
	v4576 = int64(16)
	v4582 = int64(-6939452855193903323)
	v4583 = (base.I64_rotl(v4573, int64(40)) ^ (v4573<<(uint(v4576)%64) | int64(51002)) ^ v4573) * v4582
	v4590 = (int64(base.Ui64(v4583)>>(uint(int64(35))%64)) + int64(8) ^ v4583) * v4582
	v4593 = int64(base.Ui64(v4590)>>(uint(int64(28))%64)) ^ v4590
	v4595 = int32(3)
	v4600 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4456+int32(base.Ui32(base.I32_wrap_i64(v4593))>>(uint(v4595)%32))&int32(127))), 0, 8)))
	v4605 = int64(base.Ui64(v4600)>>(uint(v4593&int64(7))%64)) & int64(144115188075855871)
	v4606 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v96))+156))
	v4607 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v96))+8))
	v4616 = v4606 + base.I32_wrap_i64((v4607-int64(1))&int64(base.Ui64(v4593)>>(uint(v4576)%64)))<<(uint(v4595)%32)
	v4617 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4616)), 0, 8)))
	if v4593&int64(64512) != int64(0) {
		goto L428
	} else {
		goto L429
	}
L428:
	;
	v4625 = base.I64_rotl(v4605, int64(base.Ui64(v4593)>>(uint(int64(10))%64)))
	goto L430
L429:
	;
	v4625 = v4605
	goto L430
L430:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v4616)))) = v4617 | v4625
	v4628 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 12, 4))))
	v4630 = v4628 ^ int64(-4090762196417718878)
	v4633 = int64(16)
	v4639 = int64(-6939452855193903323)
	v4640 = (base.I64_rotl(v4630, int64(40)) ^ (v4630<<(uint(v4633)%64) | int64(51002)) ^ v4630) * v4639
	v4647 = (int64(base.Ui64(v4640)>>(uint(int64(35))%64)) + int64(8) ^ v4640) * v4639
	v4650 = int64(base.Ui64(v4647)>>(uint(int64(28))%64)) ^ v4647
	v4652 = int32(3)
	v4657 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4456+int32(base.Ui32(base.I32_wrap_i64(v4650))>>(uint(v4652)%32))&int32(127))), 0, 8)))
	v4662 = int64(base.Ui64(v4657)>>(uint(v4650&int64(7))%64)) & int64(144115188075855871)
	v4663 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v96))+156))
	v4664 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v96))+8))
	v4673 = v4663 + base.I32_wrap_i64((v4664-int64(1))&int64(base.Ui64(v4650)>>(uint(v4633)%64)))<<(uint(v4652)%32)
	v4674 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4673)), 0, 8)))
	if v4650&int64(64512) != int64(0) {
		goto L431
	} else {
		goto L432
	}
L431:
	;
	v4682 = base.I64_rotl(v4662, int64(base.Ui64(v4650)>>(uint(int64(10))%64)))
	goto L433
L432:
	;
	v4682 = v4662
	goto L433
L433:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v4673)))) = v4674 | v4682
	v4685 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 16, 4))))
	v4687 = v4685 ^ int64(-4090762196417718878)
	v4690 = int64(16)
	v4696 = int64(-6939452855193903323)
	v4697 = (base.I64_rotl(v4687, int64(40)) ^ (v4687<<(uint(v4690)%64) | int64(51002)) ^ v4687) * v4696
	v4704 = (int64(base.Ui64(v4697)>>(uint(int64(35))%64)) + int64(8) ^ v4697) * v4696
	v4707 = int64(base.Ui64(v4704)>>(uint(int64(28))%64)) ^ v4704
	v4709 = int32(3)
	v4714 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4456+int32(base.Ui32(base.I32_wrap_i64(v4707))>>(uint(v4709)%32))&int32(127))), 0, 8)))
	v4719 = int64(base.Ui64(v4714)>>(uint(v4707&int64(7))%64)) & int64(144115188075855871)
	v4720 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v96))+156))
	v4721 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v96))+8))
	v4730 = v4720 + base.I32_wrap_i64((v4721-int64(1))&int64(base.Ui64(v4707)>>(uint(v4690)%64)))<<(uint(v4709)%32)
	v4731 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4730)), 0, 8)))
	if v4707&int64(64512) != int64(0) {
		goto L434
	} else {
		goto L435
	}
L434:
	;
	v4739 = base.I64_rotl(v4719, int64(base.Ui64(v4707)>>(uint(int64(10))%64)))
	goto L436
L435:
	;
	v4739 = v4719
	goto L436
L436:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v4730)))) = v4731 | v4739
	v4742 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 20, 4))))
	v4744 = v4742 ^ int64(-4090762196417718878)
	v4747 = int64(16)
	v4753 = int64(-6939452855193903323)
	v4754 = (base.I64_rotl(v4744, int64(40)) ^ (v4744<<(uint(v4747)%64) | int64(51002)) ^ v4744) * v4753
	v4761 = (int64(base.Ui64(v4754)>>(uint(int64(35))%64)) + int64(8) ^ v4754) * v4753
	v4764 = int64(base.Ui64(v4761)>>(uint(int64(28))%64)) ^ v4761
	v4766 = int32(3)
	v4771 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4456+int32(base.Ui32(base.I32_wrap_i64(v4764))>>(uint(v4766)%32))&int32(127))), 0, 8)))
	v4776 = int64(base.Ui64(v4771)>>(uint(v4764&int64(7))%64)) & int64(144115188075855871)
	v4777 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v96))+156))
	v4778 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v96))+8))
	v4787 = v4777 + base.I32_wrap_i64((v4778-int64(1))&int64(base.Ui64(v4764)>>(uint(v4747)%64)))<<(uint(v4766)%32)
	v4788 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4787)), 0, 8)))
	if v4764&int64(64512) != int64(0) {
		goto L437
	} else {
		goto L438
	}
L437:
	;
	v4796 = base.I64_rotl(v4776, int64(base.Ui64(v4764)>>(uint(int64(10))%64)))
	goto L439
L438:
	;
	v4796 = v4776
	goto L439
L439:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v4787)))) = v4788 | v4796
	v4799 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 24, 4))))
	v4801 = v4799 ^ int64(-4090762196417718878)
	v4804 = int64(16)
	v4810 = int64(-6939452855193903323)
	v4811 = (base.I64_rotl(v4801, int64(40)) ^ (v4801<<(uint(v4804)%64) | int64(51002)) ^ v4801) * v4810
	v4818 = (int64(base.Ui64(v4811)>>(uint(int64(35))%64)) + int64(8) ^ v4811) * v4810
	v4821 = int64(base.Ui64(v4818)>>(uint(int64(28))%64)) ^ v4818
	v4823 = int32(3)
	v4828 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4456+int32(base.Ui32(base.I32_wrap_i64(v4821))>>(uint(v4823)%32))&int32(127))), 0, 8)))
	v4833 = int64(base.Ui64(v4828)>>(uint(v4821&int64(7))%64)) & int64(144115188075855871)
	v4834 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v96))+156))
	v4835 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v96))+8))
	v4844 = v4834 + base.I32_wrap_i64((v4835-int64(1))&int64(base.Ui64(v4821)>>(uint(v4804)%64)))<<(uint(v4823)%32)
	v4845 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4844)), 0, 8)))
	if v4821&int64(64512) != int64(0) {
		goto L440
	} else {
		goto L441
	}
L440:
	;
	v4853 = base.I64_rotl(v4833, int64(base.Ui64(v4821)>>(uint(int64(10))%64)))
	goto L442
L441:
	;
	v4853 = v4833
	goto L442
L442:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v4844)))) = v4845 | v4853
	v4856 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 28, 4))))
	v4858 = v4856 ^ int64(-4090762196417718878)
	v4861 = int64(16)
	v4867 = int64(-6939452855193903323)
	v4868 = (base.I64_rotl(v4858, int64(40)) ^ (v4858<<(uint(v4861)%64) | int64(51002)) ^ v4858) * v4867
	v4875 = (int64(base.Ui64(v4868)>>(uint(int64(35))%64)) + int64(8) ^ v4868) * v4867
	v4878 = int64(base.Ui64(v4875)>>(uint(int64(28))%64)) ^ v4875
	v4880 = int32(3)
	v4885 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4456+int32(base.Ui32(base.I32_wrap_i64(v4878))>>(uint(v4880)%32))&int32(127))), 0, 8)))
	v4890 = int64(base.Ui64(v4885)>>(uint(v4878&int64(7))%64)) & int64(144115188075855871)
	v4891 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v96))+156))
	v4892 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v96))+8))
	v4901 = v4891 + base.I32_wrap_i64((v4892-int64(1))&int64(base.Ui64(v4878)>>(uint(v4861)%64)))<<(uint(v4880)%32)
	v4902 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4901)), 0, 8)))
	if v4878&int64(64512) != int64(0) {
		goto L443
	} else {
		goto L444
	}
L443:
	;
	v4910 = base.I64_rotl(v4890, int64(base.Ui64(v4878)>>(uint(int64(10))%64)))
	goto L445
L444:
	;
	v4910 = v4890
	goto L445
L445:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v4901)))) = v4902 | v4910
	goto L421
L446:
	;
	v4922 = v4919
	goto L448
L447:
	;
	v4922 = v4920
	goto L448
L448:
	;
	*(*float32)(unsafe.Add(mBase, uint64(uint32(l0))+24)) = v4922
	F_queue_insert(m, v51+int32(252), v746)
	mBase = m.M
	v4927 = m.ExcPending
	if v4927 != 0 {
		v4951 = v51
		goto L123
	} else {
		goto L449
	}
L449:
	;
	if v89 != 0 {
		goto L452
	} else {
		goto L453
	}
L450:
	;
	v410 = v410 + int32(1)
	goto L126
L451:
	;
	F_queue_insert(m, v51+int32(216), v746)
	mBase = m.M
	v4941 = m.ExcPending
	if v4941 != 0 {
		v4951 = v51
		goto L123
	} else {
		goto L458
	}
L452:
	;
	if base.F32_gt(l2, float32(-1)) != 0 {
		goto L450
	} else {
		goto L455
	}
L453:
	;
	goto L454
L454:
	;
	if base.F32_gt(l2, float32(-1)) != 0 {
		goto L450
	} else {
		goto L457
	}
L455:
	;
	v4930 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v746))))
	v4931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4930)), 13, 1))))
	if v4931&int32(2) == int32(0) {
		goto L451
	} else {
		goto L456
	}
L456:
	;
	goto L450
L457:
	;
	goto L451
L458:
	;
	goto L450
L459:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4951)), 168, 4))) = v4996
	v4998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4951)), 172, 4)))
	if v4996 == int32(0) {
		goto L463
	} else {
		goto L464
	}
L460:
	;
	goto L461
L461:
	;
	{
		m.ExcTag = uint32(v4992)
		m.ExcVals[0] = uint64(v4993)
		m.ExcPending = 1
	}
	v5019 = v4951
	goto L3
L462:
	;
	goto L461
L463:
	;
	F_dlfree(m, v4996)
	mBase = m.M
	goto L462
L464:
	;
	v5002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v5002 == int32(0) {
		goto L463
	} else {
		goto L465
	}
L465:
	;
	v5006 = F_malloc_usable_size(m, v4996)
	mBase = m.M
	v5009 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v5006))
	goto L463
L466:
	;
	F_delete_queue(m, v5019+int32(216))
	mBase = m.M
	v5067 = m.ExcPending
	if v5067 != 0 {
		goto L468
	} else {
		goto L469
	}
L467:
	;
	goto L472
L468:
	;
	m.ExcPending = 0
	m.G0 = v5019
	F__ZSt9terminatev(m)
	mBase = m.M
	v5075 = m.ExcPending
	if v5075 != 0 {
		goto L470
	} else {
		goto L471
	}
L469:
	;
	goto L467
L470:
	;
	return int32(0)
L471:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L472:
	;
	F_delete_queue(m, v5019+int32(252))
	mBase = m.M
	v5079 = m.ExcPending
	if v5079 != 0 {
		goto L474
	} else {
		goto L475
	}
L473:
	;
	{
		m.ExcTag = uint32(v5060)
		m.ExcVals[0] = uint64(v5061)
		m.ExcPending = 1
	}
	goto L470
L474:
	;
	m.ExcPending = 0
	m.G0 = v5019
	F__ZSt9terminatev(m)
	mBase = m.M
	v5085 = m.ExcPending
	if v5085 != 0 {
		goto L470
	} else {
		goto L476
	}
L475:
	;
	goto L473
L476:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
