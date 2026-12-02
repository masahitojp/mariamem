package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Field_assoc_array19element_addr_by_keyEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	if l2 == v4 {
		v83 = v4
		m.G0 = v7 + int32(32)
		return v83
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(18519724)
		v13, v13__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v7, int32(12), v13, v13__h)
		v16 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 2))) = uint16(v16)
		v20 = F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m, l0, l2, v7+int32(8))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			v43 = int32(m.ExcTag)
			v44 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
			if v47 == int32(1) {
				v50 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v50)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				F_my_free(m, v52)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v43)
						m.ExcVals[0] = uint64(v44)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v43)
					m.ExcVals[0] = uint64(v44)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			if v20 != 0 {
				v67 = v4
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v68 != int32(1) {
					v83 = v67
					m.G0 = v7 + int32(32)
					return v83
				} else {
					v71 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v71)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v73)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v83 = v67
						m.G0 = v7 + int32(32)
						return v83
					}
				}
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 116, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = F_tree_search(m, l0+int32(148), v7+int32(8), v28)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					v43 = int32(m.ExcTag)
					v44 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v47 == int32(1) {
						v50 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v50)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v52)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v43)
								m.ExcVals[0] = uint64(v44)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v43)
							m.ExcVals[0] = uint64(v44)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v29 == int32(0) {
						v67 = v4
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
						if v68 != int32(1) {
							v83 = v67
							m.G0 = v7 + int32(32)
							return v83
						} else {
							v71 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v71)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							F_my_free(m, v73)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v83 = v67
								m.G0 = v7 + int32(32)
								return v83
							}
						}
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v29 + int32(24)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
						v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v37)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							v43 = int32(m.ExcTag)
							v44 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
							if v47 == int32(1) {
								v50 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v50)
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								F_my_free(m, v52)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v43)
										m.ExcVals[0] = uint64(v44)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v43)
									m.ExcVals[0] = uint64(v44)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v67 = l0 + int32(500)
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
							if v68 != int32(1) {
								v83 = v67
								m.G0 = v7 + int32(32)
								return v83
							} else {
								v71 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v71)
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								F_my_free(m, v73)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v83 = v67
									m.G0 = v7 + int32(32)
									return v83
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN17Field_assoc_array21delete_element_by_keyEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	if l1 == int32(0) {
		v68 = int32(0)
		m.G0 = v6 + int32(32)
		return v68
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(18519724)
		v13, v13__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v6, int32(12), v13, v13__h)
		v16 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 2))) = uint16(v16)
		v20 = F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m, l0, l1, v6+int32(8))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			v33 = int32(m.ExcTag)
			v34 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
			if v37 == int32(1) {
				v40 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v40)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				F_my_free(m, v42)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v33)
						m.ExcVals[0] = uint64(v34)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v33)
					m.ExcVals[0] = uint64(v34)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			if v20 != 0 {
				v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
				if v54 != int32(1) {
					v68 = v20
					m.G0 = v6 + int32(32)
					return v68
				} else {
					v57 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v57)
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
					F_my_free(m, v59)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v68 = v20
						m.G0 = v6 + int32(32)
						return v68
					}
				}
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v30 = F_tree_delete(m, l0+int32(148), v6+int32(8), int32(0), v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					v33 = int32(m.ExcTag)
					v34 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
					if v37 == int32(1) {
						v40 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v40)
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
						F_my_free(m, v42)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v33)
								m.ExcVals[0] = uint64(v34)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v33)
							m.ExcVals[0] = uint64(v34)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
					if v54 != int32(1) {
						v68 = v20
						m.G0 = v6 + int32(32)
						return v68
					} else {
						v57 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v57)
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
						F_my_free(m, v59)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v68 = v20
							m.G0 = v6 + int32(32)
							return v68
						}
					}
				}
			}
		}
	}
}
func F__ZN17Field_assoc_array25sp_prepare_and_store_itemEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150, v150__h uint64
	_, _ = v150, v150__h
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v240, v240__h uint64
	_, _ = v240, v240__h
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v387 int32
	_ = v387
	var v388 int64
	_ = v388
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	v14 = m.G0
	v16 = v14 - int32(80)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(80)
	return v408
L2:
	;
	return int32(0)
L3:
	;
	if v21 == int32(5) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v27 = int32(0)
	v31 = F_delete_tree(m, l0+int32(148), v27)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v40 = F__ZN3THD16sp_fix_func_itemEPP4Item(m, l1, l2)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L2
	} else {
		goto L11
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v33 == int32(0) {
		v408 = v27
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v38 = v36 | v37
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v38)
	v408 = v27
	goto L1
L9:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 712, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, v40)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L2
	} else {
		goto L20
	}
L10:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v63
	F_my_error(m, int32(1241), int32(0), v16)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L2
	} else {
		goto L18
	}
L11:
	;
	if v40 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 92, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v40)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 56, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v46)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	if v50 != int32(3) {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 92, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, v40)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L2
	} else {
		goto L16
	}
L16:
	;
	if v56 == int32(18761152) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	goto L10
L18:
	;
	v408 = int32(1)
	goto L1
L19:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 704, 4)))
	m.T0[v80].(func(*base.Module, int32))(m, v40)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L2
	} else {
		goto L23
	}
L20:
	;
	if v72 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 152, 4)))
	if v76 != l0 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v408 = int32(0)
	goto L1
L23:
	;
	v86 = F___dynamic_cast(m, v40, int32(16263628), int32(16771908), int32(-2))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	v91 = F_delete_tree(m, l0+int32(148), int32(0))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L2
	} else {
		goto L25
	}
L25:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v93 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v96 = v94 | v95
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))) = uint8(v96)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v98 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 2))) = uint16(v98)
	v100, v100__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(60), v100, v100__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = int32(18519724)
	goto L30
L29:
	;
	v408 = v349
	goto L1
L30:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 12, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32, int32, int32) int32)(m, v86, v16+int32(56), int32(1))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L32
	} else {
		goto L34
	}
L31:
	;
	goto L29
L32:
	;
	v387 = int32(m.ExcTag)
	v388 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 1))))
	if v391 == int32(1) {
		goto L92
	} else {
		goto L93
	}
L33:
	;
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 1))))
	if v360 != int32(1) {
		goto L29
	} else {
		goto L86
	}
L34:
	;
	if v110 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v349 = int32(0)
	goto L33
L36:
	;
	goto L37
L37:
	;
	v114 = v16 + int32(36)
	v116 = v16 + int32(16)
	goto L39
L38:
	;
	v339 = int32(1)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v340 == int32(0) {
		v349 = v339
		goto L33
	} else {
		goto L85
	}
L39:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 24, 4)))
	v135 = m.T0[v134].(func(*base.Module, int32, int32, int32, int32) int32)(m, v86, l1, int32(0), v16+int32(56))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L32
	} else {
		goto L41
	}
L40:
	;
	v349 = int32(0)
	goto L33
L41:
	;
	if v135 == int32(0) {
		goto L38
	} else {
		goto L42
	}
L42:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 116, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 576, 4)))
	v144 = m.T0[v143].(func(*base.Module, int32, int32, int32) int32)(m, v141, l1, v135)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L32
	} else {
		goto L43
	}
L43:
	;
	if v144 != 0 {
		goto L38
	} else {
		goto L44
	}
L44:
	;
	v146 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 2))) = uint16(v146)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 2))) = uint16(v146)
	v150, v150__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v116, v146, v150, v150__h)
	base.Simd_p_v128_store(m, v114, v146, v150, v150__h)
	v156 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 33, 1))) = uint8(v156)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 53, 1))) = uint8(v156)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(18519724)
	goto L46
L45:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 1))))
	if v291 == int32(1) {
		goto L66
	} else {
		goto L67
	}
L46:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4)))
	v167 = m.T0[v166].(func(*base.Module, int32) int32)(m, v164)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v252 != 0 {
		v284 = v175
		goto L45
	} else {
		goto L64
	}
L48:
	;
	v265 = int32(m.ExcTag)
	v266 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN16Assoc_array_dataD2Ev(m, v16+int32(12))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L32
	} else {
		goto L63
	}
L49:
	;
	v173 = F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m, l0, v16+int32(56), v16+int32(12))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v175 = int32(0)
	if v173 != 0 {
		v284 = v175
		goto L45
	} else {
		goto L51
	}
L51:
	;
	v176 = int32(0)
	v177 = m.G0
	v179 = v177 - int32(544)
	m.G0 = v179
	v184 = v16 + int32(12)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 116, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v189 = F_tree_insert(m, l0+int32(148), v184, v176, v188)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L48
	} else {
		goto L53
	}
L52:
	;
	m.G0 = v179 + int32(544)
	goto L47
L53:
	;
	if v189 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 556, 4)))
	if v194 != int32(5) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	v236 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 40, 2))) = uint16(v236)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 20, 2))) = uint16(v236)
	v240, v240__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v184, int32(4), v240, v240__h)
	base.Simd_p_v128_store(m, v184, int32(24), v240, v240__h)
	v246 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 41, 1))) = uint8(v246)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 21, 1))) = uint8(v246)
	v252 = v176
	goto L52
L57:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 3436, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 116, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 444, 4)))
	v207 = m.T0[v206].(func(*base.Module, int32) int32)(m, v204)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L48
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 556, 4)))
	v252 = base.B2i32(v233 == int32(5))
	goto L52
L60:
	;
	v210 = v179 + int32(20)
	v212 = int32(512)
	base.MemoryFill(m, v210, int32(0), v212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 540, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 536, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 532, 4))) = v200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 4))) = int32(16058220)
	v220 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v210, v212, v200, v201, v207)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L48
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v210
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1859), v199, v179)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L48
	} else {
		goto L62
	}
L62:
	;
	goto L59
L63:
	;
	{
		m.ExcTag = uint32(v265)
		m.ExcVals[0] = uint64(v266)
		m.ExcPending = 1
	}
	goto L32
L64:
	;
	v274 = int32(1)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v275 == int32(0) {
		v284 = v274
		goto L45
	} else {
		goto L65
	}
L65:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v282 = v278 & (v279 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))) = uint8(v282)
	v284 = v274
	goto L45
L66:
	;
	v294 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 1))) = uint8(v294)
	goto L69
L67:
	;
	goto L68
L68:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 1))))
	if v305 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L69:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	F_my_free(m, v296)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L68
L71:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L32
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	v308 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 1))) = uint8(v308)
	goto L77
L75:
	;
	goto L76
L76:
	;
	if v284 == int32(0) {
		goto L38
	} else {
		goto L82
	}
L77:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	F_my_free(m, v310)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L76
L79:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L32
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L82:
	;
	v322 = v16 + int32(56)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 16, 4)))
	v327 = m.T0[v326].(func(*base.Module, int32, int32, int32) int32)(m, v86, v322, v322)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L32
	} else {
		goto L83
	}
L83:
	;
	if v327 == int32(0) {
		goto L39
	} else {
		goto L84
	}
L84:
	;
	goto L40
L85:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v345 = v343 | v344
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v345)
	v349 = v339
	goto L33
L86:
	;
	v363 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 1))) = uint8(v363)
	goto L87
L87:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	F_my_free(m, v365)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L31
L89:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L32
	} else {
		goto L91
	}
L90:
	;
	goto L88
L91:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L92:
	;
	v394 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 1))) = uint8(v394)
	goto L95
L93:
	;
	goto L94
L94:
	;
	{
		m.ExcTag = uint32(v387)
		m.ExcVals[0] = uint64(v388)
		m.ExcPending = 1
	}
	goto L2
L95:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	F_my_free(m, v396)
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L94
L97:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L2
	} else {
		goto L99
	}
L98:
	;
	goto L96
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN17Field_new_decimal11sort_stringEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	if l2 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		base.MemoryCopy(m, l1, v4, l2)
	} else {
	}
	return
}
func F__ZN17Field_new_decimal5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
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
	var v46 int64
	_ = v46
	var v50 int32
	_ = v50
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
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v204, v204__h uint64
	_, _ = v204, v204__h
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v250 int32
	_ = v250
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int64
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	v9 = m.G0
	v11 = v9 - int32(96)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v11 + int32(56)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v18 != 0 {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
		v24 = v19
	} else {
		v20 = m.G1
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
		v24 = v23
	}
	v30 = F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m, int32(20), l1, l2, l3, v11+int32(36), v11+int32(32))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return int32(0)
	} else {
		if v30 == int32(2) {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v36 != 0 {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
				v42 = v37
			} else {
				v38 = m.G1
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(372))), 0, 4)))
				v42 = v41
			}
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10364, 4)))
			if int32(2) <= v43 {
				v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10072, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10072, 8))) = v46 + int64(1)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2516, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1056, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16248, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 688, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v56
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v53
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v42, int32(1), int32(1264), v52, v11)
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					return int32(0)
				} else {
					v65 = int32(1)
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10460, 1))))
					if v66 != 0 {
						v370 = v65
						m.G0 = v11 + int32(96)
						return v370
					} else {
						v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 1))))
						v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
						v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
						v71 = v11 + int32(36)
						v72 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 1))) = uint8(v72)
						v79 = v68 - v69
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v79
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
						v83 = v79 & int32(65535)
						if v83 == v72 {
							v162 = v81
						} else {
							v86 = int32(9)
							v87 = base.I32_div_u_s(v83, v86)
							v90 = v79 - v87*v86
							if v90&int32(65535) != 0 {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v97 - int32(1)
								v103 = v81 + int32(4)
							} else {
								v103 = v81
							}
							if base.Ui32(v79&int32(65535)) < base.Ui32(int32(9)) {
								v162 = v103
							} else {
								v109 = v87 - int32(1)
								if base.Ui32(v109) < base.Ui32(int32(3)) {
									v138 = v103
									v142 = v87
									v146 = v138
									v150 = v142
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(999999999)
										v157 = v146 + int32(4)
										v159 = v150 - int32(1)
										if v159&int32(65535) != 0 {
											v146 = v157
											v150 = v159
											continue
										} else {
											break
										}
										break
									}
									v162 = v157
								} else {
									v115 = v109&int32(65535) + int32(1)
									v117 = v115 & int32(131068)
									v121 = v103 + v117<<(uint(int32(2))%32)
									v125 = v103
									v127 = v117
									for {
										v130, v130__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v125, int32(0), v130, v130__h)
										v136 = v127 - int32(4)
										if v136 != 0 {
											v125 = v125 + int32(16)
											v127 = v136
											continue
										} else {
											break
										}
										break
									}
									if v117 == v115 {
										v162 = v121
									} else {
										v138 = v121
										v142 = v87 - v117
										v146 = v138
										v150 = v142
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(999999999)
											v157 = v146 + int32(4)
											v159 = v150 - int32(1)
											if v159&int32(65535) != 0 {
												v146 = v157
												v150 = v159
												continue
											} else {
												break
											}
											break
										}
										v162 = v157
									}
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v69
						if v69 == int32(0) {
						} else {
							v173 = int32(9)
							v174 = base.I32_div_u_s(v69, v173)
							v179 = (v69 - v174*v173) & int32(65535)
							if base.Ui32(v69) < base.Ui32(v173) {
								v239 = v162
							} else {
								v183 = v174 - int32(1)
								if base.Ui32(v183) < base.Ui32(int32(3)) {
									v215 = v162
									v216 = v174
									v223 = v215
									v224 = v216
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = int32(999999999)
										v231 = v223 + int32(4)
										v233 = v224 - int32(1)
										if v233&int32(65535) != 0 {
											v223 = v231
											v224 = v233
											continue
										} else {
											break
										}
										break
									}
									v239 = v231
								} else {
									v189 = v183&int32(65535) + int32(1)
									v191 = v189 & int32(131068)
									v195 = v162 + v191<<(uint(int32(2))%32)
									v196 = v162
									v201 = v191
									for {
										v204, v204__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v196, int32(0), v204, v204__h)
										v210 = v201 - int32(4)
										if v210 != 0 {
											v196 = v196 + int32(16)
											v201 = v210
											continue
										} else {
											break
										}
										break
									}
									if v191 == v189 {
										v239 = v195
									} else {
										v215 = v195
										v216 = v174 - v191
										v223 = v215
										v224 = v216
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = int32(999999999)
											v231 = v223 + int32(4)
											v233 = v224 - int32(1)
											if v233&int32(65535) != 0 {
												v223 = v231
												v224 = v233
												continue
											} else {
												break
											}
											break
										}
										v239 = v231
									}
								}
							}
							if v179 == int32(0) {
							} else {
								v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179<<(uint(int32(2))%32)+int32(16035068))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = v250
							}
						}
						if v67 != 0 {
							v260 = int32(1)
							v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
							if v261 == v260 {
								v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
								v265 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4))) = v265
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 8))) = int64(1)
								v270 = v265
							} else {
								v270 = v260
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 1))) = uint8(v270)
						} else {
						}
						v277 = F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m, l0, v11+int32(36), v11+int32(92))
						mBase = m.M
						v278 = m.ExcPending
						if v278 != 0 {
							return int32(0)
						} else {
							if v277 != 0 {
								v370 = v65
								m.G0 = v11 + int32(96)
								return v370
							} else {
								v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
								if v279 != int32(1) {
									v370 = v65
									m.G0 = v11 + int32(96)
									return v370
								} else {
									F__ZNK5Field8set_noteEji(m, l0)
									mBase = m.M
									v283 = m.ExcPending
									if v283 != 0 {
										return int32(0)
									} else {
										v370 = v65
										m.G0 = v11 + int32(96)
										return v370
									}
								}
							}
						}
					}
				}
			} else {
				v65 = int32(1)
				v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10460, 1))))
				if v66 != 0 {
					v370 = v65
					m.G0 = v11 + int32(96)
					return v370
				} else {
					v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 1))))
					v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
					v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
					v71 = v11 + int32(36)
					v72 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 1))) = uint8(v72)
					v79 = v68 - v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v79
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
					v83 = v79 & int32(65535)
					if v83 == v72 {
						v162 = v81
					} else {
						v86 = int32(9)
						v87 = base.I32_div_u_s(v83, v86)
						v90 = v79 - v87*v86
						if v90&int32(65535) != 0 {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v97 - int32(1)
							v103 = v81 + int32(4)
						} else {
							v103 = v81
						}
						if base.Ui32(v79&int32(65535)) < base.Ui32(int32(9)) {
							v162 = v103
						} else {
							v109 = v87 - int32(1)
							if base.Ui32(v109) < base.Ui32(int32(3)) {
								v138 = v103
								v142 = v87
								v146 = v138
								v150 = v142
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(999999999)
									v157 = v146 + int32(4)
									v159 = v150 - int32(1)
									if v159&int32(65535) != 0 {
										v146 = v157
										v150 = v159
										continue
									} else {
										break
									}
									break
								}
								v162 = v157
							} else {
								v115 = v109&int32(65535) + int32(1)
								v117 = v115 & int32(131068)
								v121 = v103 + v117<<(uint(int32(2))%32)
								v125 = v103
								v127 = v117
								for {
									v130, v130__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v125, int32(0), v130, v130__h)
									v136 = v127 - int32(4)
									if v136 != 0 {
										v125 = v125 + int32(16)
										v127 = v136
										continue
									} else {
										break
									}
									break
								}
								if v117 == v115 {
									v162 = v121
								} else {
									v138 = v121
									v142 = v87 - v117
									v146 = v138
									v150 = v142
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(999999999)
										v157 = v146 + int32(4)
										v159 = v150 - int32(1)
										if v159&int32(65535) != 0 {
											v146 = v157
											v150 = v159
											continue
										} else {
											break
										}
										break
									}
									v162 = v157
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v69
					if v69 == int32(0) {
					} else {
						v173 = int32(9)
						v174 = base.I32_div_u_s(v69, v173)
						v179 = (v69 - v174*v173) & int32(65535)
						if base.Ui32(v69) < base.Ui32(v173) {
							v239 = v162
						} else {
							v183 = v174 - int32(1)
							if base.Ui32(v183) < base.Ui32(int32(3)) {
								v215 = v162
								v216 = v174
								v223 = v215
								v224 = v216
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = int32(999999999)
									v231 = v223 + int32(4)
									v233 = v224 - int32(1)
									if v233&int32(65535) != 0 {
										v223 = v231
										v224 = v233
										continue
									} else {
										break
									}
									break
								}
								v239 = v231
							} else {
								v189 = v183&int32(65535) + int32(1)
								v191 = v189 & int32(131068)
								v195 = v162 + v191<<(uint(int32(2))%32)
								v196 = v162
								v201 = v191
								for {
									v204, v204__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v196, int32(0), v204, v204__h)
									v210 = v201 - int32(4)
									if v210 != 0 {
										v196 = v196 + int32(16)
										v201 = v210
										continue
									} else {
										break
									}
									break
								}
								if v191 == v189 {
									v239 = v195
								} else {
									v215 = v195
									v216 = v174 - v191
									v223 = v215
									v224 = v216
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = int32(999999999)
										v231 = v223 + int32(4)
										v233 = v224 - int32(1)
										if v233&int32(65535) != 0 {
											v223 = v231
											v224 = v233
											continue
										} else {
											break
										}
										break
									}
									v239 = v231
								}
							}
						}
						if v179 == int32(0) {
						} else {
							v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179<<(uint(int32(2))%32)+int32(16035068))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = v250
						}
					}
					if v67 != 0 {
						v260 = int32(1)
						v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
						if v261 == v260 {
							v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
							v265 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4))) = v265
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 8))) = int64(1)
							v270 = v265
						} else {
							v270 = v260
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 1))) = uint8(v270)
					} else {
					}
					v277 = F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m, l0, v11+int32(36), v11+int32(92))
					mBase = m.M
					v278 = m.ExcPending
					if v278 != 0 {
						return int32(0)
					} else {
						if v277 != 0 {
							v370 = v65
							m.G0 = v11 + int32(96)
							return v370
						} else {
							v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
							if v279 != int32(1) {
								v370 = v65
								m.G0 = v11 + int32(96)
								return v370
							} else {
								F__ZNK5Field8set_noteEji(m, l0)
								mBase = m.M
								v283 = m.ExcPending
								if v283 != 0 {
									return int32(0)
								} else {
									v370 = v65
									m.G0 = v11 + int32(96)
									return v370
								}
							}
						}
					}
				}
			}
		} else {
			v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10364, 4)))
			if v284 < int32(2) {
				v323 = F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m, l0, v11+int32(36), v11+int32(92))
				mBase = m.M
				v324 = m.ExcPending
				if v324 != 0 {
					return int32(0)
				} else {
					if v323 != 0 {
						v370 = int32(1)
						m.G0 = v11 + int32(96)
						return v370
					} else {
						v325 = int32(0)
						v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10364, 4)))
						if v326 < int32(2) {
							v370 = v325
							m.G0 = v11 + int32(96)
							return v370
						} else {
							if v30 == int32(1) {
								v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v337 != 0 {
									v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 32, 4)))
									v343 = v338
								} else {
									v339 = m.G1
									v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(372))), 0, 4)))
									v343 = v342
								}
								v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10364, 4)))
								if v344 < int32(2) {
									v370 = v325
									m.G0 = v11 + int32(96)
									return v370
								} else {
									v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8))) = v347 + int64(1)
									v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 2516, 4)))
									v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
									v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1060, 4)))
									v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 16248, 4)))
									v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 688, 4)))
									v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 64, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v357
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v354
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v343, int32(0), int32(1265), v353, v11+int32(16))
									mBase = m.M
									v365 = m.ExcPending
									if v365 != 0 {
										return int32(0)
									} else {
										v370 = v325
										m.G0 = v11 + int32(96)
										return v370
									}
								}
							} else {
								v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
								if v331 == int32(1) {
									v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if v337 != 0 {
										v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 32, 4)))
										v343 = v338
									} else {
										v339 = m.G1
										v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(372))), 0, 4)))
										v343 = v342
									}
									v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10364, 4)))
									if v344 < int32(2) {
										v370 = v325
										m.G0 = v11 + int32(96)
										return v370
									} else {
										v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8))) = v347 + int64(1)
										v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 2516, 4)))
										v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
										v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1060, 4)))
										v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 16248, 4)))
										v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 688, 4)))
										v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 64, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v357
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v354
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v343, int32(0), int32(1265), v353, v11+int32(16))
										mBase = m.M
										v365 = m.ExcPending
										if v365 != 0 {
											return int32(0)
										} else {
											v370 = v325
											m.G0 = v11 + int32(96)
											return v370
										}
									}
								} else {
									v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
									if base.Ui32(l1+l2) <= base.Ui32(v334) {
										v370 = v325
										m.G0 = v11 + int32(96)
										return v370
									} else {
										v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if v337 != 0 {
											v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 32, 4)))
											v343 = v338
										} else {
											v339 = m.G1
											v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(372))), 0, 4)))
											v343 = v342
										}
										v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10364, 4)))
										if v344 < int32(2) {
											v370 = v325
											m.G0 = v11 + int32(96)
											return v370
										} else {
											v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8))) = v347 + int64(1)
											v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 2516, 4)))
											v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
											v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1060, 4)))
											v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 16248, 4)))
											v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 688, 4)))
											v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 64, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v357
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v354
											F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v343, int32(0), int32(1265), v353, v11+int32(16))
											mBase = m.M
											v365 = m.ExcPending
											if v365 != 0 {
												return int32(0)
											} else {
												v370 = v325
												m.G0 = v11 + int32(96)
												return v370
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v287 = int32(1)
				v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
				v292 = F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_(m, l0, int32(8578715), base.B2i32(base.Ui32(v287) < base.Ui32(v30)), l3, l1, l2, v291)
				mBase = m.M
				v293 = m.ExcPending
				if v293 != 0 {
					return int32(0)
				} else {
					if v292 == int32(0) {
						v323 = F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m, l0, v11+int32(36), v11+int32(92))
						mBase = m.M
						v324 = m.ExcPending
						if v324 != 0 {
							return int32(0)
						} else {
							if v323 != 0 {
								v370 = int32(1)
								m.G0 = v11 + int32(96)
								return v370
							} else {
								v325 = int32(0)
								v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10364, 4)))
								if v326 < int32(2) {
									v370 = v325
									m.G0 = v11 + int32(96)
									return v370
								} else {
									if v30 == int32(1) {
										v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if v337 != 0 {
											v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 32, 4)))
											v343 = v338
										} else {
											v339 = m.G1
											v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(372))), 0, 4)))
											v343 = v342
										}
										v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10364, 4)))
										if v344 < int32(2) {
											v370 = v325
											m.G0 = v11 + int32(96)
											return v370
										} else {
											v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8))) = v347 + int64(1)
											v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 2516, 4)))
											v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
											v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1060, 4)))
											v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 16248, 4)))
											v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 688, 4)))
											v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 64, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v357
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v354
											F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v343, int32(0), int32(1265), v353, v11+int32(16))
											mBase = m.M
											v365 = m.ExcPending
											if v365 != 0 {
												return int32(0)
											} else {
												v370 = v325
												m.G0 = v11 + int32(96)
												return v370
											}
										}
									} else {
										v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
										if v331 == int32(1) {
											v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											if v337 != 0 {
												v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 32, 4)))
												v343 = v338
											} else {
												v339 = m.G1
												v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(372))), 0, 4)))
												v343 = v342
											}
											v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10364, 4)))
											if v344 < int32(2) {
												v370 = v325
												m.G0 = v11 + int32(96)
												return v370
											} else {
												v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8))) = v347 + int64(1)
												v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 2516, 4)))
												v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
												v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1060, 4)))
												v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 16248, 4)))
												v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 688, 4)))
												v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 64, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v357
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v354
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v343, int32(0), int32(1265), v353, v11+int32(16))
												mBase = m.M
												v365 = m.ExcPending
												if v365 != 0 {
													return int32(0)
												} else {
													v370 = v325
													m.G0 = v11 + int32(96)
													return v370
												}
											}
										} else {
											v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
											if base.Ui32(l1+l2) <= base.Ui32(v334) {
												v370 = v325
												m.G0 = v11 + int32(96)
												return v370
											} else {
												v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												if v337 != 0 {
													v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 32, 4)))
													v343 = v338
												} else {
													v339 = m.G1
													v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(372))), 0, 4)))
													v343 = v342
												}
												v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10364, 4)))
												if v344 < int32(2) {
													v370 = v325
													m.G0 = v11 + int32(96)
													return v370
												} else {
													v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 10072, 8))) = v347 + int64(1)
													v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 2516, 4)))
													v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
													v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1060, 4)))
													v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 16248, 4)))
													v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 688, 4)))
													v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 64, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v357
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v354
													F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v343, int32(0), int32(1265), v353, v11+int32(16))
													mBase = m.M
													v365 = m.ExcPending
													if v365 != 0 {
														return int32(0)
													} else {
														v370 = v325
														m.G0 = v11 + int32(96)
														return v370
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10460, 1))))
						if v296 != 0 {
							v370 = v287
							m.G0 = v11 + int32(96)
							return v370
						} else {
							if base.Ui32(int32(2)) <= base.Ui32(v30) {
								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
								v300 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = v300
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 1))) = uint8(v300)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 8))) = int64(1)
							} else {
							}
							v310 = F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m, l0, v11+int32(36), v11+int32(92))
							mBase = m.M
							v311 = m.ExcPending
							if v311 != 0 {
								return int32(0)
							} else {
								if v310 != 0 {
									v370 = v287
									m.G0 = v11 + int32(96)
									return v370
								} else {
									v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
									if v312 != int32(1) {
										v370 = v287
										m.G0 = v11 + int32(96)
										return v370
									} else {
										F__ZNK5Field8set_noteEji(m, l0)
										mBase = m.M
										v316 = m.ExcPending
										if v316 != 0 {
											return int32(0)
										} else {
											v370 = v287
											m.G0 = v11 + int32(96)
											return v370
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
func F__ZN17Field_new_decimal8get_dateEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v7 + int32(-36)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v21 = F_bin2decimal(m, v16, v7+int32(-56), v19, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		if v21&int32(30) != 0 {
			v29 = F__Z25decimal_operation_resultsiPKcS0_(m, v21, int32(8951523), int32(8762854))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v31 != 0 {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
					v38 = v31
					v39 = v32
				} else {
					v33 = m.G1
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(372))), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v38 = v37
					v39 = v36
				}
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v44 = F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m, v39, v7+int32(-56), l1, l2, v42, v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 - int32(-64)
					return v44
				}
			}
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v31 != 0 {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
				v38 = v31
				v39 = v32
			} else {
				v33 = m.G1
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(372))), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v38 = v37
				v39 = v36
			}
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v44 = F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m, v39, v7+int32(-56), l1, l2, v42, v43)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 - int32(-64)
				return v44
			}
		}
	}
}
