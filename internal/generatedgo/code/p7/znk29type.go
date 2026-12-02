package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK29Type_handler_timestamp_common13Item_eq_valueEP3THDPK19Type_cmp_attributesP4ItemS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = v10
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 2))) = uint16(v10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 62, 1))) = uint8(v10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v6 + int32(-10)
	v23 = F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native(m, v8, l1, l3, v6+int32(-28))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		v25 = int32(m.ExcTag)
		v26 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
		if v29 == int32(1) {
			v32 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v32)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
			F_my_free(m, v34)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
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
				{
					m.ExcTag = uint32(v25)
					m.ExcVals[0] = uint64(v26)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v25)
				m.ExcVals[0] = uint64(v26)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v23 != 0 {
			v46 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 62, 1))) = uint8(v46)
		} else {
		}
		v48 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v48
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 2))) = uint16(v48)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 34, 1))) = uint8(v48)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8))) = int64(34359738368)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v6 + int32(-38)
		v61 = F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native(m, v8, l1, l4, v6+int32(-56))
		mBase = m.M
		v62 = m.ExcPending
		if v62 != 0 {
			v63 = int32(m.ExcTag)
			v64 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
			if v67 == int32(1) {
				v70 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v70)
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				F_my_free(m, v72)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						v118 = int32(m.ExcTag)
						v119 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
						if v122 == int32(1) {
							v125 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v125)
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
							F_my_free(m, v127)
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v118)
									m.ExcVals[0] = uint64(v119)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v118)
								m.ExcVals[0] = uint64(v119)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v63)
						m.ExcVals[0] = uint64(v64)
						m.ExcPending = 1
					}
					v118 = int32(m.ExcTag)
					v119 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
					if v122 == int32(1) {
						v125 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v125)
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
						F_my_free(m, v127)
						mBase = m.M
						v129 = m.ExcPending
						if v129 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v118)
								m.ExcVals[0] = uint64(v119)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v118)
							m.ExcVals[0] = uint64(v119)
							m.ExcPending = 1
						}
						return int32(0)
					}
				}
			} else {
				{
					m.ExcTag = uint32(v63)
					m.ExcVals[0] = uint64(v64)
					m.ExcPending = 1
				}
				v118 = int32(m.ExcTag)
				v119 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
				if v122 == int32(1) {
					v125 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v125)
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
					F_my_free(m, v127)
					mBase = m.M
					v129 = m.ExcPending
					if v129 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v135 = m.ExcPending
						if v135 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v118)
							m.ExcVals[0] = uint64(v119)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v118)
						m.ExcVals[0] = uint64(v119)
						m.ExcPending = 1
					}
					return int32(0)
				}
			}
		} else {
			if v61 != 0 {
				v82 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 34, 1))) = uint8(v82)
				v139 = int32(0)
				v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
				if v140 == int32(1) {
					v143 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v143)
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					F_my_free(m, v145)
					mBase = m.M
					v147 = m.ExcPending
					if v147 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v153 = m.ExcPending
						if v153 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
						if v154 == int32(1) {
							v157 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v157)
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
							F_my_free(m, v159)
							mBase = m.M
							v161 = m.ExcPending
							if v161 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v167 = m.ExcPending
								if v167 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v8 - int32(-64)
								return v139
							}
						} else {
							m.G0 = v8 - int32(-64)
							return v139
						}
					}
				} else {
					v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
					if v154 == int32(1) {
						v157 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v157)
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
						F_my_free(m, v159)
						mBase = m.M
						v161 = m.ExcPending
						if v161 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v167 = m.ExcPending
							if v167 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 - int32(-64)
							return v139
						}
					} else {
						m.G0 = v8 - int32(-64)
						return v139
					}
				}
			} else {
				v85 = int32(0)
				v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 62, 1))))
				if v86 != 0 {
					v139 = v85
					v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
					if v140 == int32(1) {
						v143 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v143)
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						F_my_free(m, v145)
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v153 = m.ExcPending
							if v153 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
							if v154 == int32(1) {
								v157 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v157)
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
								F_my_free(m, v159)
								mBase = m.M
								v161 = m.ExcPending
								if v161 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v167 = m.ExcPending
									if v167 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 - int32(-64)
									return v139
								}
							} else {
								m.G0 = v8 - int32(-64)
								return v139
							}
						}
					} else {
						v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
						if v154 == int32(1) {
							v157 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v157)
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
							F_my_free(m, v159)
							mBase = m.M
							v161 = m.ExcPending
							if v161 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v167 = m.ExcPending
								if v167 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v8 - int32(-64)
								return v139
							}
						} else {
							m.G0 = v8 - int32(-64)
							return v139
						}
					}
				} else {
					v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 34, 1))))
					if v87&int32(1) != 0 {
						v139 = v85
						v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
						if v140 == int32(1) {
							v143 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v143)
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
							F_my_free(m, v145)
							mBase = m.M
							v147 = m.ExcPending
							if v147 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v153 = m.ExcPending
								if v153 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
								if v154 == int32(1) {
									v157 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v157)
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
									F_my_free(m, v159)
									mBase = m.M
									v161 = m.ExcPending
									if v161 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v8 - int32(-64)
										return v139
									}
								} else {
									m.G0 = v8 - int32(-64)
									return v139
								}
							}
						} else {
							v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
							if v154 == int32(1) {
								v157 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v157)
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
								F_my_free(m, v159)
								mBase = m.M
								v161 = m.ExcPending
								if v161 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v167 = m.ExcPending
									if v167 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 - int32(-64)
									return v139
								}
							} else {
								m.G0 = v8 - int32(-64)
								return v139
							}
						}
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 548, 4)))
						v96 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, l0, v6+int32(-28), v6+int32(-56))
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
							v98 = int32(m.ExcTag)
							v99 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
							if v102 == int32(1) {
								v105 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v105)
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
								F_my_free(m, v107)
								mBase = m.M
								v109 = m.ExcPending
								if v109 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
										v118 = int32(m.ExcTag)
										v119 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
										if v122 == int32(1) {
											v125 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v125)
											v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
											F_my_free(m, v127)
											mBase = m.M
											v129 = m.ExcPending
											if v129 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v135 = m.ExcPending
												if v135 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v118)
													m.ExcVals[0] = uint64(v119)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v118)
												m.ExcVals[0] = uint64(v119)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v98)
										m.ExcVals[0] = uint64(v99)
										m.ExcPending = 1
									}
									v118 = int32(m.ExcTag)
									v119 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
									if v122 == int32(1) {
										v125 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v125)
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
										F_my_free(m, v127)
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v118)
												m.ExcVals[0] = uint64(v119)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v118)
											m.ExcVals[0] = uint64(v119)
											m.ExcPending = 1
										}
										return int32(0)
									}
								}
							} else {
								{
									m.ExcTag = uint32(v98)
									m.ExcVals[0] = uint64(v99)
									m.ExcPending = 1
								}
								v118 = int32(m.ExcTag)
								v119 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
								if v122 == int32(1) {
									v125 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v125)
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
									F_my_free(m, v127)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v135 = m.ExcPending
										if v135 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v118)
											m.ExcVals[0] = uint64(v119)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v118)
										m.ExcVals[0] = uint64(v119)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							v139 = base.B2i32(v96 == int32(0))
							v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
							if v140 == int32(1) {
								v143 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v143)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
								F_my_free(m, v145)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
									if v154 == int32(1) {
										v157 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v157)
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
										F_my_free(m, v159)
										mBase = m.M
										v161 = m.ExcPending
										if v161 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v167 = m.ExcPending
											if v167 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v8 - int32(-64)
											return v139
										}
									} else {
										m.G0 = v8 - int32(-64)
										return v139
									}
								}
							} else {
								v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
								if v154 == int32(1) {
									v157 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v157)
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
									F_my_free(m, v159)
									mBase = m.M
									v161 = m.ExcPending
									if v161 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v8 - int32(-64)
										return v139
									}
								} else {
									m.G0 = v8 - int32(-64)
									return v139
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK29Type_handler_timestamp_common25Item_func_min_max_val_intEP17Item_func_min_max(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	v3 = int64(0)
	v5 = m.G0
	v7 = v5 + int32(-64)
	m.G0 = v7
	v9 = m.G1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
	v13 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v5 + int32(-46)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 2))) = uint16(v13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 26, 1))) = uint8(v13)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 8))) = int64(34359738368)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, l1, v12, v7)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v28 = int32(m.ExcTag)
		v29 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
		if v32 == int32(1) {
			v35 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v35)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			F_my_free(m, v37)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v28)
					m.ExcVals[0] = uint64(v29)
					m.ExcPending = 1
				}
				return int64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v28)
				m.ExcVals[0] = uint64(v29)
				m.ExcPending = 1
			}
			return int64(0)
		}
	} else {
		if v26 != 0 {
			v49 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 26, 1))) = uint8(v49)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 60, 4))) = int32(-2)
			v108 = v3
			v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
			if v109 == int32(1) {
				v112 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v112)
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				F_my_free(m, v114)
				mBase = m.M
				v116 = m.ExcPending
				if v116 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v122 = m.ExcPending
					if v122 != 0 {
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 - int32(-64)
					return v108
				}
			} else {
				m.G0 = v7 - int32(-64)
				return v108
			}
		} else {
			v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 26, 1))))
			if v51 != int32(1) {
				F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m, v5+int32(-36), v7, v12)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					v88 = int32(m.ExcTag)
					v89 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
					if v92 == int32(1) {
						v95 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v95)
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
						F_my_free(m, v97)
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v88)
								m.ExcVals[0] = uint64(v89)
								m.ExcPending = 1
							}
							return int64(0)
						}
					} else {
						{
							m.ExcTag = uint32(v88)
							m.ExcVals[0] = uint64(v89)
							m.ExcPending = 1
						}
						return int64(0)
					}
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 60, 4)))
					if v60 != int32(1) {
						v107 = v3
					} else {
						v64 = v5 + int32(-36)
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4)))
						v67 = int32(100)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4)))
						v70 = int32(10000)
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
						v107 = base.I64_extend_i32_u(v65+(v66*v67+v69*v70)) + base.I64_extend_i32_u(v75+(v76*v67+v79*v70))*int64(1000000)
					}
					v108 = v107
					v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
					if v109 == int32(1) {
						v112 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v112)
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
						F_my_free(m, v114)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v122 = m.ExcPending
							if v122 != 0 {
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v7 - int32(-64)
							return v108
						}
					} else {
						m.G0 = v7 - int32(-64)
						return v108
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 60, 4))) = int32(-2)
				v108 = v3
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
				if v109 == int32(1) {
					v112 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v112)
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
					F_my_free(m, v114)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v122 = m.ExcPending
						if v122 != 0 {
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v7 - int32(-64)
						return v108
					}
				} else {
					m.G0 = v7 - int32(-64)
					return v108
				}
			}
		}
	}
}
