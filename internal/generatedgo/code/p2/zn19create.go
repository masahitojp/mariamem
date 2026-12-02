package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Create_func_dayname12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(136))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v39 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 2))) = uint16(v39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16650036)
		} else {
		}
		return v7
	}
}
func F__ZN19Create_func_radians12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(152))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(18519836)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 8))) = v24
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 136, 8))) = int64(4580687790476533049)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16393992)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4))) = int32(7)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(8477657)
		} else {
		}
		return v7
	}
}
func F__ZN19Create_func_to_char13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int64
	_ = v169
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l3 == int32(0) {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v40
		v42 = int32(0)
		F_my_error(m, int32(1582), v42, v9)
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			return int32(0)
		} else {
			v222 = v42
			m.G0 = v9 + int32(16)
			return v222
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		switch v13 - int32(1) {
		case 0:
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v16 == int32(18584248) {
				v27 = int32(0)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
				v27 = v25
			}
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v30 = F_alloc_root(m, v28, int32(84))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v30 != 0 {
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403932, 0, 4)))
					v142 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v30, l1, int32(8733449), int32(21), v141)
					mBase = m.M
					v143 = m.ExcPending
					if v143 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 80, 4))) = int32(16352904)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = int32(16352024)
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v151 = F_alloc_root(m, v149, int32(456))
						mBase = m.M
						v152 = m.ExcPending
						if v152 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v158 = m.ExcPending
							if v158 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v151 == int32(0) {
								v222 = int32(0)
								m.G0 = v9 + int32(16)
								return v222
							} else {
								v162 = F__ZN4ItemC2EP3THD(m, v151, l1)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4))) = int32(2)
								v165 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 80, 4))) = v165
								v167 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))) = uint8(v167)
								v169 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 104, 8))) = v169
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 92, 4))) = v30
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 88, 4))) = v27
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 120, 8))) = v169
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(16360184)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 84, 4))) = v162 + int32(88)
								v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 68, 2))))
								v182 = v180 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 68, 2))) = uint16(v182)
								v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 70, 2))))
								v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
								v186 = int32(39)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 8, 2))) = uint16(v186)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 136, 4))) = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 128, 4))) = v165
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(16665092)
								v194, v194__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v162, int32(140), v194, v194__h)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 156, 2))) = uint16(v165)
								v199 = v184 | v185
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 70, 2))) = uint16(v199)
								v206 = F__ZN13Binary_string10real_allocEm(m, v162+int32(140), int32(64))
								mBase = m.M
								v207 = m.ExcPending
								if v207 != 0 {
									v208 = int32(m.ExcTag)
									v209 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZN6StringD2Ev(m, v162+int32(136))
									mBase = m.M
									v213 = m.ExcPending
									if v213 != 0 {
									} else {
										v214 = F__ZN16Item_basic_valueD2Ev(m, v162)
										mBase = m.M
										v215 = m.ExcPending
										if v215 != 0 {
										} else {
											{
												m.ExcTag = uint32(v208)
												m.ExcVals[0] = uint64(v209)
												m.ExcPending = 1
											}
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 144, 4))) = int32(0)
									v222 = v162
									m.G0 = v9 + int32(16)
									return v222
								}
							}
						}
					}
				} else {
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v151 = F_alloc_root(m, v149, int32(456))
					mBase = m.M
					v152 = m.ExcPending
					if v152 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v158 = m.ExcPending
						if v158 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v151 == int32(0) {
							v222 = int32(0)
							m.G0 = v9 + int32(16)
							return v222
						} else {
							v162 = F__ZN4ItemC2EP3THD(m, v151, l1)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4))) = int32(2)
							v165 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 80, 4))) = v165
							v167 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 112, 1))) = uint8(v167)
							v169 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 104, 8))) = v169
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 92, 4))) = v30
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 88, 4))) = v27
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 120, 8))) = v169
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(16360184)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 84, 4))) = v162 + int32(88)
							v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 68, 2))))
							v182 = v180 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 68, 2))) = uint16(v182)
							v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 70, 2))))
							v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
							v186 = int32(39)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 8, 2))) = uint16(v186)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 136, 4))) = int32(18519724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 128, 4))) = v165
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(16665092)
							v194, v194__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v162, int32(140), v194, v194__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 156, 2))) = uint16(v165)
							v199 = v184 | v185
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 70, 2))) = uint16(v199)
							v206 = F__ZN13Binary_string10real_allocEm(m, v162+int32(140), int32(64))
							mBase = m.M
							v207 = m.ExcPending
							if v207 != 0 {
								v208 = int32(m.ExcTag)
								v209 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZN6StringD2Ev(m, v162+int32(136))
								mBase = m.M
								v213 = m.ExcPending
								if v213 != 0 {
								} else {
									v214 = F__ZN16Item_basic_valueD2Ev(m, v162)
									mBase = m.M
									v215 = m.ExcPending
									if v215 != 0 {
									} else {
										{
											m.ExcTag = uint32(v208)
											m.ExcVals[0] = uint64(v209)
											m.ExcPending = 1
										}
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 144, 4))) = int32(0)
								v222 = v162
								m.G0 = v9 + int32(16)
								return v222
							}
						}
					}
				}
			}
		case 1:
			v47 = int32(0)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v48 == int32(18584248) {
				v65 = v47
				v67 = int32(0)
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
				if v52 == int32(18584248) {
					v65 = v47
					v67 = v56
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
					v65 = v64
					v67 = v56
				}
			}
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v70 = F_alloc_root(m, v68, int32(456))
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v70 == int32(0) {
					v222 = int32(0)
					m.G0 = v9 + int32(16)
					return v222
				} else {
					v81 = F__ZN4ItemC2EP3THD(m, v70, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 96, 4))) = int32(2)
					v84 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 80, 4))) = v84
					v86 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 112, 1))) = uint8(v86)
					v88 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 8))) = v88
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 92, 4))) = v65
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 88, 4))) = v67
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 120, 8))) = v88
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(16360184)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 84, 4))) = v81 + int32(88)
					v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 2))))
					v101 = v99 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 2))) = uint16(v101)
					v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 70, 2))))
					v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
					v105 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 2))) = uint16(v105)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 136, 4))) = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 128, 4))) = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(16665092)
					v113, v113__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v81, int32(140), v113, v113__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 156, 2))) = uint16(v84)
					v118 = v103 | v104
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 70, 2))) = uint16(v118)
					v125 = F__ZN13Binary_string10real_allocEm(m, v81+int32(140), int32(64))
					mBase = m.M
					v126 = m.ExcPending
					if v126 != 0 {
						v127 = int32(m.ExcTag)
						v128 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN6StringD2Ev(m, v81+int32(136))
						mBase = m.M
						v132 = m.ExcPending
						if v132 != 0 {
						} else {
							v133 = F__ZN16Item_basic_valueD2Ev(m, v81)
							mBase = m.M
							v134 = m.ExcPending
							if v134 != 0 {
							} else {
								{
									m.ExcTag = uint32(v127)
									m.ExcVals[0] = uint64(v128)
									m.ExcPending = 1
								}
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 144, 4))) = int32(0)
						v222 = v81
						m.G0 = v9 + int32(16)
						return v222
					}
				}
			}
		default:
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v40
			v42 = int32(0)
			F_my_error(m, int32(1582), v42, v9)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return int32(0)
			} else {
				v222 = v42
				m.G0 = v9 + int32(16)
				return v222
			}
		}
	}
}
func F__ZN19Create_func_to_days12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v48 int64
	_ = v48
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(128))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16361128)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16637016)
			v53 = v48 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(int64(32))%64))) != 0 {
				v58 = int32(-1)
			} else {
				v58 = base.I32_wrap_i64(v53)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v58
		} else {
		}
		return v8
	}
}
func F__ZN19Create_func_uuid_v714create_builderEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4))) = v9 | int32(64)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4058, 4))) = v14 & int32(-2049)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2320, 4)))
	if v18 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4)))
	if v65 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v21 == int32(0) {
		v49 = v18
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 1))))
	v57 = v55 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 1))) = uint8(v57)
	goto L1
L4:
	;
	v25 = v13 + int32(120)
	if v21 == v25 {
		v49 = v18
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v27 = v18
	v29 = v21
	goto L6
L6:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
	v34 = int32(2)
	v35 = v33 | v34
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))) = uint8(v35)
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 1))))
	v39 = v37 | v34
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 1))) = uint8(v39)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	goto L8
L7:
	;
	v49 = v42
	goto L3
L8:
	;
	if v42 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	if v45 == int32(0) {
		v49 = v42
		goto L3
	} else {
		goto L10
	}
L10:
	;
	if v45 != v25 {
		v27 = v42
		v29 = v45
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 1))))
	v68 = v66 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 40, 1))) = uint8(v68)
	goto L14
L13:
	;
	goto L14
L14:
	;
	goto L15
L15:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v72 = F_alloc_root(m, v70, int32(128))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v72 != 0 {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	return int32(0)
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v82 = F__ZN4ItemC2EP3THD(m, v72, l1)
	mBase = m.M
	v83 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 120, 8))) = v83
	v85 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 112, 1))) = uint8(v85)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 104, 8))) = v83
	v89 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 96, 4))) = v89
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 80, 8))) = v83
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 70, 2))) = uint16(v89)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(16932092)
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 68, 2))))
	v99 = v97 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 68, 2))) = uint16(v99)
	goto L23
L22:
	;
	goto L23
L23:
	;
	return v72
}
func F__ZN19create_table_info_t20prepare_create_tableEPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))) = uint8(v15)
	if v15 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v46 = v42 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1051, 1))) = uint8(v46)
	v51 = F__Z20normalize_table_namePcmPKc(m, l0+int32(20), int32(512), l1)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 128, 4)))
	v23 = int32(1)
	v24 = (v20 ^ int32(-1)) & v23
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1050, 1))) = uint8(v24)
	v26 = int32(0)
	if v20&v23 != 0 {
		v42 = v26
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1050, 1))) = uint8(v39)
	v42 = v39
	goto L1
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4)))
	if v29 == int32(0) {
		v42 = v26
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v32 == int32(0) {
		v42 = v26
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18916892, 0, 1))))
	if v37 != 0 {
		v42 = int32(1)
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 170, 1))))
	v42 = v38
	goto L1
L9:
	;
	return int32(0)
L10:
	;
	v55 = int32(140)
	v56 = F__ZN19create_table_info_t19check_table_optionsEv(m, l0)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L9
	} else {
		goto L12
	}
L11:
	;
	m.G0 = v13 + int32(16)
	return v383
L12:
	;
	if v56 != 0 {
		v383 = v55
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if l2 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v58 = F__ZN19create_table_info_t26create_options_are_invalidEv(m, l0)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L9
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v60 = F__ZN19create_table_info_t20innobase_table_flagsEv(m, l0)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L9
	} else {
		goto L19
	}
L17:
	;
	if v58 != 0 {
		v383 = v55
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	if v60 == int32(0) {
		v383 = v55
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v66 != 0 {
		v383 = int32(165)
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 644, 4)))
	if v69 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v370&int32(32) != 0 {
		goto L100
	} else {
		goto L101
	}
L23:
	;
	v363 = int32(0)
	F_my_error(m, int32(1907), v363, v363)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L9
	} else {
		goto L99
	}
L24:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 112, 4)))
	v76 = int32(0)
	goto L27
L25:
	;
	goto L26
L26:
	;
	v215 = m.G0
	v217 = v215 - int32(32)
	m.G0 = v217
	v219 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 1))) = uint8(v219)
	v222 = l0 + int32(536)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 60, 4)))
	if v224 == v219 {
		goto L57
	} else {
		goto L58
	}
L27:
	;
	v84 = v70 + v76*int32(120)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 64, 4)))
	switch v85 - int32(2) {
	case 0, 2:
		goto L30
	default:
		goto L29
	}
L28:
	;
	v127 = int32(0)
	v129 = int32(64)
	v131 = v67
	v132 = v68
	goto L40
L29:
	;
	v122 = v76 + int32(1)
	if v122 != v69 {
		v76 = v122
		goto L27
	} else {
		goto L39
	}
L30:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
	if v88 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 72, 4)))
	v93 = v88
	v95 = v91
	goto L32
L32:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 124, 4)))
	if v103 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L29
L34:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	if v104 != int32(1) {
		goto L23
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v110 = v93 - int32(1)
	if v110 != 0 {
		v93 = v110
		v95 = v95 + int32(28)
		goto L32
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	goto L33
L39:
	;
	goto L28
L40:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 112, 4)))
	v137 = v136 + v129
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	if v138 != int32(4) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L26
L42:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v143&int32(32) != 0 {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v194 = v131
	v195 = v132
	goto L44
L44:
	;
	v202 = v127 + int32(1)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 644, 4)))
	if base.Ui32(v202) < base.Ui32(v203) {
		v127 = v202
		v129 = v129 + int32(120)
		v131 = v194
		v132 = v195
		goto L40
	} else {
		goto L56
	}
L45:
	;
	if v186 != 0 {
		goto L22
	} else {
		goto L55
	}
L46:
	;
	v146 = int32(3072)
	goto L48
L47:
	;
	v146 = int32(767)
	goto L48
L48:
	;
	v147 = int32(0)
	v149 = v137 + int32(-64)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 16, 4)))
	if v150 == v147 {
		v186 = v147
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 72, 4)))
	v162 = v150 - int32(1)
	v163 = v155 + int32(12)
	goto L50
L50:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v169 = base.B2i32(base.Ui32(v146) < base.Ui32(v168))
	if base.Ui32(v146) < base.Ui32(v168) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v186 = v169
	goto L45
L52:
	;
	goto L51
L53:
	;
	if v162 != 0 {
		v162 = v162 - int32(1)
		v163 = v163 + int32(28)
		goto L50
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v194 = v187
	v195 = v188
	goto L44
L56:
	;
	goto L41
L57:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 64, 4)))
	if v310 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L58:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	if v227 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18916892, 0, 1))))
	if v231 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 170, 1))))
	if v234 != int32(1) {
		goto L57
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v237 == int32(1) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	goto L62
L64:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403956, 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 60, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 2472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 16, 4))) = int32(8717793)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v288, int32(1), int32(1618), v294, v217+int32(16))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L9
	} else {
		goto L82
	}
L65:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v282, int32(1), int32(1478), int32(8834362))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L9
	} else {
		goto L81
	}
L66:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 128, 4)))
	if v240&int32(1) != 0 {
		goto L65
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v270, int32(1), int32(1478), int32(8848446))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L9
	} else {
		goto L79
	}
L69:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 60, 4)))
	goto L72
L70:
	;
	goto L57
L71:
	;
	goto L70
L72:
	;
	v246 = v222
	v247 = v243
	v248 = int32(510)
	goto L75
L74:
	;
	v264 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v264)
	goto L71
L75:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v250)
	if v250 == int32(0) {
		goto L71
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	v254 = int32(1)
	v255 = v246 + v254
	v259 = v248 - v254
	if v259 != 0 {
		v246 = v255
		v247 = v247 + v254
		v248 = v259
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 128, 4)))
	if v277&int32(1) == int32(0) {
		goto L64
	} else {
		goto L80
	}
L80:
	;
	goto L65
L81:
	;
	goto L64
L82:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4))) = v303 & int32(-65)
	goto L57
L83:
	;
	m.G0 = v217 + int32(32)
	v383 = int32(0)
	goto L11
L84:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 644, 4)))
	if v315 == int32(0) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 1))))
	if v318&int32(64) != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))))
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	if v324 == int32(0) {
		v347 = v323
		v348 = v324
		goto L90
	} else {
		goto L91
	}
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(8717777)
	F_my_error(m, int32(1618), int32(1024), v217)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L9
	} else {
		goto L98
	}
L89:
	;
	if v348-v347 == int32(0) {
		goto L83
	} else {
		goto L97
	}
L90:
	;
	goto L89
L91:
	;
	if v323 != v324 {
		v347 = v323
		v348 = v324
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v332 = l0 + int32(537)
	v333 = v310 + int32(1)
	goto L93
L93:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	if v337 == int32(0) {
		v347 = v336
		v348 = v337
		goto L90
	} else {
		goto L95
	}
L94:
	;
	v347 = v336
	v348 = v337
	goto L90
L95:
	;
	v340 = int32(1)
	if v336 == v337 {
		v332 = v332 + v340
		v333 = v333 + v340
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	goto L88
L98:
	;
	goto L83
L99:
	;
	v383 = int32(138)
	goto L11
L100:
	;
	v373 = int32(3072)
	goto L102
L101:
	;
	v373 = int32(767)
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v373
	F_my_error(m, int32(1709), int32(0), v13)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L9
	} else {
		goto L103
	}
L103:
	;
	v383 = int32(179)
	goto L11
}
