package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL10do_field_4PK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))) = uint8(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1, 1))) = uint8(v8)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))) = uint8(v12)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))) = uint8(v16)
	return
}
func F__ZL10write_itemP11Json_writerP4Item(m *base.Module, l0 int32, l1 int32) {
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
	var v14 int64
	_ = v14
	var v18 int32
	_ = v18
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	v6 = m.G0
	v8 = v6 - int32(288)
	m.G0 = v8
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1904, 8))) = v14 & int64(-2049)
	v18 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v18)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(32)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 296, 4)))
	m.T0[v33].(func(*base.Module, int32, int32, int32))(m, l1, v8+int32(8), int32(105))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		v58 = int32(m.ExcTag)
		v59 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
		if v62 == int32(1) {
			v65 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			F_my_free(m, v67)
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v58)
					m.ExcVals[0] = uint64(v59)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v58)
				m.ExcVals[0] = uint64(v59)
				m.ExcPending = 1
			}
			return
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1904, 8))) = v14
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		if v38 != 0 {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
			if base.Ui32(v37) < base.Ui32(v39) {
				v48 = v38
				v50 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v48)), 0, 1))) = uint8(v50)
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				F__ZN11Json_writer7add_strEPKc(m, l0, v53)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					v58 = int32(m.ExcTag)
					v59 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v62 == int32(1) {
						v65 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v67)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v58)
								m.ExcVals[0] = uint64(v59)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v58)
							m.ExcVals[0] = uint64(v59)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v77 == int32(1) {
						v80 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v80)
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v82)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(288)
							return
						}
					} else {
						m.G0 = v8 + int32(288)
						return
					}
				}
			} else {
				v45 = F__ZN13Binary_string11realloc_rawEm(m, v8+int32(12), v37+int32(1))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					v58 = int32(m.ExcTag)
					v59 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v62 == int32(1) {
						v65 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v67)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v58)
								m.ExcVals[0] = uint64(v59)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v58)
							m.ExcVals[0] = uint64(v59)
							m.ExcPending = 1
						}
						return
					}
				} else {
					if v45 != 0 {
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v48 = v47
						v50 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v48)), 0, 1))) = uint8(v50)
					}
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					F__ZN11Json_writer7add_strEPKc(m, l0, v53)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						v58 = int32(m.ExcTag)
						v59 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v62 == int32(1) {
							v65 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v67)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v58)
									m.ExcVals[0] = uint64(v59)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v58)
								m.ExcVals[0] = uint64(v59)
								m.ExcPending = 1
							}
							return
						}
					} else {
						v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v77 == int32(1) {
							v80 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v80)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v82)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v8 + int32(288)
								return
							}
						} else {
							m.G0 = v8 + int32(288)
							return
						}
					}
				}
			}
		} else {
			v45 = F__ZN13Binary_string11realloc_rawEm(m, v8+int32(12), v37+int32(1))
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				v58 = int32(m.ExcTag)
				v59 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
				if v62 == int32(1) {
					v65 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					F_my_free(m, v67)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v58)
							m.ExcVals[0] = uint64(v59)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v58)
						m.ExcVals[0] = uint64(v59)
						m.ExcPending = 1
					}
					return
				}
			} else {
				if v45 != 0 {
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					v48 = v47
					v50 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v48)), 0, 1))) = uint8(v50)
				}
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				F__ZN11Json_writer7add_strEPKc(m, l0, v53)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					v58 = int32(m.ExcTag)
					v59 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v62 == int32(1) {
						v65 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v65)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v67)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v58)
								m.ExcVals[0] = uint64(v59)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v58)
							m.ExcVals[0] = uint64(v59)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v77 == int32(1) {
						v80 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v80)
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v82)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(288)
							return
						}
					} else {
						m.G0 = v8 + int32(288)
						return
					}
				}
			}
		}
	}
}
func F__ZL10write_keysP10Sort_paramP9SORT_INFOjP11st_io_cacheS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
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
	var v81 int32
	_ = v81
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v106 int64
	_ = v106
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v198 int32
	_ = v198
	var v199, v199__h uint64
	_, _ = v199, v199__h
	var v202 int32
	_ = v202
	var v203, v203__h uint64
	_, _ = v203, v203__h
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	v6 = int32(0)
	v12, v12__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v6
	base.Simd_p_v128_store(m, v17, int32(16), v12, v12__h)
	base.Simd_p_v128_store(m, v17, int32(32), v12, v12__h)
	F__ZN15Filesort_buffer11sort_bufferEPK10Sort_paramj(m, l1, l0, l2)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(24))), 0, 4)))
	if v32 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v17 + int32(48)
	return v220
L4:
	;
	v71 = int32(1)
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	if v75 == int32(2) {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	v33 = int32(27403808)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 36, 4)))
	if v37 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v66 = F_open_cached_file(m, l4, v62, int32(8718449), int32(65536), int32(2097168))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L13
	}
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 28, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v62 = v41
	goto L6
L8:
	;
	goto L9
L9:
	;
	v43 = int32(27403848)
	v44 = F___pthread_mutex_lock(m, v43)
	mBase = m.M
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 28, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 32, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v46<<(uint(int32(2))%32))), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 36, 4)))
	if v46 != v54 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v56 = v46 + int32(1)
	goto L12
L11:
	;
	v56 = int32(0)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403808, 32, 4))) = v56
	v58 = F___pthread_mutex_unlock(m, v43)
	mBase = m.M
	v62 = v50
	goto L6
L13:
	;
	if v66 == int32(0) {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v220 = int32(1)
	goto L3
L15:
	;
	v78 = int32(40)
	goto L17
L16:
	;
	v78 = int32(16)
	goto L17
L17:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v78)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if base.Ui64(v72+base.I64_extend_i32_s(v80-v81)-int64(4294967248)) < base.Ui64(int64(-4294967296)) {
		v220 = v71
		goto L3
	} else {
		goto L18
	}
L18:
	;
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 104, 4)))
	if v92 == int32(2) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v95 = int32(40)
	goto L21
L20:
	;
	v95 = int32(16)
	goto L21
L21:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v95)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v89 + base.I64_extend_i32_s(v97-v98)
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	v104 = base.I64_extend_i32_u(l2)
	if base.Ui64(v103) < base.Ui64(v104) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v106 = v103
	goto L24
L23:
	;
	v106 = v104
	goto L24
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = v106
	if v106 != int64(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v120 = v6
	v121 = base.I32_wrap_i64(v106)
	goto L28
L26:
	;
	goto L27
L27:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	if base.Ui32(v190+int32(48)) <= base.Ui32(v189) {
		goto L56
	} else {
		goto L57
	}
L28:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v120)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 44, 4)))
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 130, 1))))
	if v129 == int32(1) {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	goto L27
L30:
	;
	v174 = v121 - int32(1)
	if v174 != 0 {
		v120 = v120 + int32(4)
		v121 = v174
		goto L28
	} else {
		goto L54
	}
L31:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	if base.Ui32(v157+v158) <= base.Ui32(v128) {
		goto L45
	} else {
		goto L46
	}
L32:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
	if v132 == int32(1) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	goto L34
L34:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v157 = v155
	goto L31
L35:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
	if v145 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L36:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v138 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v144 = v143
	goto L35
L39:
	;
	v139 = int32(0)
	goto L41
L40:
	;
	v139 = v137
	goto L41
L41:
	;
	v144 = v135 + v139 + int32(4)
	goto L35
L42:
	;
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v127)), 0, 2))))
	v157 = v149 + int32(2) + v144
	goto L31
L43:
	;
	goto L44
L44:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v157 = v153 + v144
	goto L31
L45:
	;
	if v157 == int32(0) {
		goto L30
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v167 = F__my_b_write(m, l4, v127, v157)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L1
	} else {
		goto L52
	}
L48:
	;
	if v157 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	base.MemoryCopy(m, v158, v127, v157)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4))) = v164 + v157
	goto L30
L52:
	;
	if v167 == int32(0) {
		goto L30
	} else {
		goto L53
	}
L53:
	;
	v220 = v71
	goto L3
L54:
	;
	goto L29
L55:
	;
	v220 = int32(0)
	goto L3
L56:
	;
	v194 = int32(32)
	v198 = int32(16)
	v202 = int32(0)
	base.Simd_p_fx38(m, v17, v190)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4))) = v206 + int32(48)
	goto L55
L57:
	;
	goto L58
L58:
	;
	v211 = F__my_b_write(m, l3, v17, int32(48))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	if v211 != 0 {
		v220 = v71
		goto L3
	} else {
		goto L60
	}
L60:
	;
	goto L55
}
