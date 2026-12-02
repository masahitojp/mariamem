package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Field_int8val_uintEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 116, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int64(0)
	} else {
		if v5 < int64(0) {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
			if v12 != int32(1) {
				v15 = int64(0)
			} else {
				v15 = v5
			}
		} else {
			v15 = v5
		}
		return v15
	}
}
func F__ZN9Field_num13save_in_fieldEP5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 116, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int64, int32) int32)(m, l1, v5, int32(base.Ui32(v9&int32(32))>>(uint(int32(5))%32)))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			return v16
		}
	}
}
func F__ZN9Field_num20get_equal_const_itemEP3THDRKN12Value_source7ContextEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v6 != int32(1) {
		v9 = l3
	} else {
		v9 = int32(0)
	}
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	if v10&int32(64) != 0 {
		v13 = v9
	} else {
		v13 = l3
	}
	return v13
}
func F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(800)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(18519836)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v8 + int32(34)
	v22 = v8 + int32(12)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 132, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, l0, v22, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v53 = int32(m.ExcTag)
		v54 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))))
		if v57 == int32(1) {
			v60 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))) = uint8(v60)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
			F_my_free(m, v62)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v53)
					m.ExcVals[0] = uint64(v54)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v53)
				m.ExcVals[0] = uint64(v54)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2488, 4)))
		if v32 == int32(0) {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
			v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, l1, v29, v30)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				v53 = int32(m.ExcTag)
				v54 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))))
				if v57 == int32(1) {
					v60 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))) = uint8(v60)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
					F_my_free(m, v62)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v53)
						m.ExcVals[0] = uint64(v54)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v49 = v47
				v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))))
				if v74 == int32(1) {
					v77 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))) = uint8(v77)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
					F_my_free(m, v79)
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v8 + int32(800)
						return v49
					}
				} else {
					m.G0 = v8 + int32(800)
					return v49
				}
			}
		} else {
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 13, 1))))
			if v35&int32(32) == int32(0) {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, l1, v29, v30)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					v53 = int32(m.ExcTag)
					v54 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))))
					if v57 == int32(1) {
						v60 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))) = uint8(v60)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v49 = v47
					v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))))
					if v74 == int32(1) {
						v77 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))) = uint8(v77)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
						F_my_free(m, v79)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(800)
							return v49
						}
					} else {
						m.G0 = v8 + int32(800)
						return v49
					}
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
				v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v29, v30, int32(18519836), v32)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					v53 = int32(m.ExcTag)
					v54 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))))
					if v57 == int32(1) {
						v60 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))) = uint8(v60)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v49 = v43
					v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))))
					if v74 == int32(1) {
						v77 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))) = uint8(v77)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
						F_my_free(m, v79)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(800)
							return v49
						}
					} else {
						m.G0 = v8 + int32(800)
						return v49
					}
				}
			}
		}
	}
}
func F__ZN9Field_set5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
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
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int64
	_ = v81
	var v82 int32
	_ = v82
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int64
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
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
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int64
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int64
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v221 int64
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 159, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8))) = int64(343597383760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 2))) = uint16(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v9 - int32(-64)
	goto L3
L1:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
	if v229 == int32(1) {
		goto L70
	} else {
		goto L71
	}
L2:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v213 = int32(0)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	switch v214 - int32(1) {
	case 0:
		goto L69
	case 1:
		goto L68
	case 2:
		goto L67
	case 3:
		goto L66
	default:
		v226 = v213
		goto L1
	case 7:
		goto L65
	}
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if l3 == v26 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	goto L2
L5:
	;
	v188 = int32(m.ExcTag)
	v189 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
	if v192 == int32(1) {
		goto L56
	} else {
		goto L57
	}
L6:
	;
	if v61 != 0 {
		goto L19
	} else {
		goto L20
	}
L7:
	;
	goto L6
L8:
	;
	v46 = int32(0)
	if l3 != int32(18519724) {
		v61 = v46
		goto L7
	} else {
		goto L15
	}
L9:
	;
	if v26 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	if v26 == int32(18519724) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v33 = int32(16)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v33)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v33)), 0, 4)))
	if v35 == v38 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v40 = int32(1)
	if l3 != int32(18519724) {
		v61 = v40
		goto L7
	} else {
		goto L13
	}
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4)))
	v44 = base.I32_rem_u_s(l2, v43)
	if v44 != 0 {
		v61 = v40
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L8
L15:
	;
	if v26 == int32(18519724) {
		v61 = v46
		goto L7
	} else {
		goto L16
	}
L16:
	;
	v51 = int32(1)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v52) {
		v61 = v51
		goto L7
	} else {
		goto L17
	}
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
	if v52 != v55 {
		v61 = v51
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v57 = base.I32_rem_u_s(l2, v52)
	v61 = base.B2i32(v57 != int32(0))
	goto L7
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v67 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v9+int32(40), l1, l2, l3, v64, v9+int32(148))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L5
	} else {
		goto L22
	}
L20:
	;
	v71 = l1
	v72 = l2
	goto L21
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v81 = F__Z8find_setPK10st_typelibPKcmPK15charset_info_stPPcPjPb(m, v73, v71, v72, v74, v9+int32(148), v9+int32(144), v9+int32(159))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L5
	} else {
		goto L23
	}
L22:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	v71 = v70
	v72 = v69
	goto L21
L23:
	;
	if base.Ui32(int32(20)) < base.Ui32(v72-int32(1)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 159, 1))))
	if v152 != int32(1) {
		goto L2
	} else {
		goto L48
	}
L25:
	;
	if v81 != int64(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 68, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, l3, v71, v72, int32(10), v9+int32(36), v9+int32(152))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4)))
	if v98 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v150 = F__ZN9Field_set5storeExb(m, l0, v96, v9)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L5
	} else {
		goto L47
	}
L29:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
	if v101 == v71+v72 {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v104 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L31
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 10364, 4)))
	if int32(2) <= v111 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 32, 4)))
	v110 = v105
	goto L33
L35:
	;
	goto L36
L36:
	;
	v106 = m.G1
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(372))), 0, 4)))
	goto L37
L37:
	;
	v110 = v109
	goto L33
L38:
	;
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 10072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 10072, 8))) = v114 + int64(1)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2516, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1060, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16248, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 688, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v121
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v110, int32(1), int32(1265), v120, v9)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L5
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v134 = int32(1)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	switch v135 - v134 {
	case 0:
		goto L46
	case 1:
		goto L45
	case 2:
		goto L44
	case 3:
		goto L43
	default:
		v226 = v134
		goto L1
	case 7:
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8))) = int64(0)
	v226 = v134
	goto L1
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(0)
	v226 = v134
	goto L1
L44:
	;
	v142 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 2, 1))) = uint8(v142)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 2))) = uint16(v142)
	v226 = v134
	goto L1
L45:
	;
	v140 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 2))) = uint16(v140)
	v226 = v134
	goto L1
L46:
	;
	v138 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v138)
	v226 = v134
	goto L1
L47:
	;
	v226 = v150
	goto L1
L48:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v155 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 10364, 4)))
	if v162 < int32(2) {
		goto L2
	} else {
		goto L54
	}
L50:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 32, 4)))
	v161 = v156
	goto L49
L51:
	;
	goto L52
L52:
	;
	v157 = m.G1
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(372))), 0, 4)))
	goto L53
L53:
	;
	v161 = v160
	goto L49
L54:
	;
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 10072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 10072, 8))) = v165 + int64(1)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 2516, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 1060, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16248, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 688, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v172
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v161, int32(1), int32(1265), v171, v9+int32(16))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L5
	} else {
		goto L55
	}
L55:
	;
	goto L4
L56:
	;
	v195 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v195)
	goto L59
L57:
	;
	goto L58
L58:
	;
	{
		m.ExcTag = uint32(v188)
		m.ExcVals[0] = uint64(v189)
		m.ExcPending = 1
	}
	goto L63
L59:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	F_my_free(m, v197)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L58
L61:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L60
L63:
	;
	return int32(0)
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v81
	v226 = v213
	goto L1
L66:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4))) = uint32(v81)
	v226 = v213
	goto L1
L67:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 2))) = uint16(v81)
	v221 = int64(base.Ui64(v81) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 2, 1))) = uint8(v221)
	v226 = v213
	goto L1
L68:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 2))) = uint16(v81)
	v226 = v213
	goto L1
L69:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v81)
	v226 = v213
	goto L1
L70:
	;
	v232 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v232)
	goto L73
L71:
	;
	goto L72
L72:
	;
	m.G0 = v9 + int32(160)
	return v226
L73:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	F_my_free(m, v234)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L72
L75:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L63
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN9Field_set5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN9Field_set5storeExb(m, l0, base.I64_trunc_sat_f64_s(l1), l0)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN9Field_str11get_mm_leafEP15RANGE_OPT_PARAMP8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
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
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m, l0, l1, l2, l3, l4, l5)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			v142 = v7
			m.G0 = v12 + int32(32)
			return v142
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 444, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1868, 1))))
				if base.B2i32(v21 == int32(18482912))&base.B2i32(v18 == int32(18484480))&int32(base.Ui32(v30&int32(32))>>(uint(int32(5))%32)) == int32(0) {
					v38 = F__ZN4Item25save_in_field_no_warningsEP5Fieldb(m, l5, l0)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						v74 = v38
						if l4 != int32(1) {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v78 != 0 {
								v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
								v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
								v84 = base.B2i32(v79&v80 != int32(0))
							} else {
								v84 = v7
							}
							v85 = int32(18558896)
							if v74 < int32(0) {
								v142 = v85
								m.G0 = v12 + int32(32)
								return v142
							} else {
								if v84 != 0 {
									v142 = v85
									m.G0 = v12 + int32(32)
									return v142
								} else {
									if v74 == int32(0) {
										v98 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
										mBase = m.M
										v99 = m.ExcPending
										if v99 != 0 {
											return int32(0)
										} else {
											v142 = v98
											m.G0 = v12 + int32(32)
											return v142
										}
									} else {
										if l4 == int32(0) {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
											v104 = F_alloc_root(m, v102, int32(64))
											mBase = m.M
											v105 = m.ExcPending
											if v105 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v112 = int32(0)
												if v104 == v112 {
													v142 = v112
												} else {
													v115 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2, 1))) = uint8(v115)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 2))) = uint16(v115)
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													v120 = int64(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 48, 8))) = v120
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 36, 8))) = v120
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 20, 8))) = v120
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4))) = l0
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 8))) = int64(4294967297)
													v129 = int32(18558896)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 32, 4))) = v129
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 28, 4))) = v129
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 56, 8))) = int64(4294967296)
													v135 = int32(1)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 6, 2))) = uint16(v135)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 1))) = uint8(base.B2i32(v119 != v115))
													v142 = v104
												}
												m.G0 = v12 + int32(32)
												return v142
											}
										} else {
											v142 = int32(0)
											m.G0 = v12 + int32(32)
											return v142
										}
									}
								}
							}
						} else {
							if v74 < int32(0) {
								v142 = int32(18558896)
								m.G0 = v12 + int32(32)
								return v142
							} else {
								if v74 != 0 {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
									v104 = F_alloc_root(m, v102, int32(64))
									mBase = m.M
									v105 = m.ExcPending
									if v105 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v112 = int32(0)
										if v104 == v112 {
											v142 = v112
										} else {
											v115 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2, 1))) = uint8(v115)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 2))) = uint16(v115)
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v120 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 48, 8))) = v120
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 36, 8))) = v120
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 20, 8))) = v120
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4))) = l0
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 8))) = int64(4294967297)
											v129 = int32(18558896)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 32, 4))) = v129
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 28, 4))) = v129
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 56, 8))) = int64(4294967296)
											v135 = int32(1)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 6, 2))) = uint16(v135)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 1))) = uint8(base.B2i32(v119 != v115))
											v142 = v104
										}
										m.G0 = v12 + int32(32)
										return v142
									}
								} else {
									v98 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
									mBase = m.M
									v99 = m.ExcPending
									if v99 != 0 {
										return int32(0)
									} else {
										v142 = v98
										m.G0 = v12 + int32(32)
										return v142
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(2)
					v42 = int32(27457776)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v42
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27457776, 13, 1))))
					if v46&int32(16) != 0 {
						v49 = int32(223)
					} else {
						v49 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v49
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 452, 4)))
					v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v56
						v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v58
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 448, 4)))
						m.T0[v63].(func(*base.Module, int32, int32))(m, l0, v12+int32(20))
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v66 = F__ZN4Item25save_in_field_no_warningsEP5Fieldb(m, l5, l0)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 448, 4)))
								m.T0[v71].(func(*base.Module, int32, int32))(m, l0, v12+int32(8))
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									v74 = v66
									if l4 != int32(1) {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v78 != 0 {
											v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
											v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
											v84 = base.B2i32(v79&v80 != int32(0))
										} else {
											v84 = v7
										}
										v85 = int32(18558896)
										if v74 < int32(0) {
											v142 = v85
											m.G0 = v12 + int32(32)
											return v142
										} else {
											if v84 != 0 {
												v142 = v85
												m.G0 = v12 + int32(32)
												return v142
											} else {
												if v74 == int32(0) {
													v98 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
													mBase = m.M
													v99 = m.ExcPending
													if v99 != 0 {
														return int32(0)
													} else {
														v142 = v98
														m.G0 = v12 + int32(32)
														return v142
													}
												} else {
													if l4 == int32(0) {
														v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
														v104 = F_alloc_root(m, v102, int32(64))
														mBase = m.M
														v105 = m.ExcPending
														if v105 != 0 {
															m.ExcPending = 0
															m.G0 = v12
															F__ZSt9terminatev(m)
															mBase = m.M
															v111 = m.ExcPending
															if v111 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v112 = int32(0)
															if v104 == v112 {
																v142 = v112
															} else {
																v115 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2, 1))) = uint8(v115)
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 2))) = uint16(v115)
																v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																v120 = int64(0)
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 48, 8))) = v120
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 36, 8))) = v120
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 20, 8))) = v120
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4))) = l0
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 8))) = int64(4294967297)
																v129 = int32(18558896)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 32, 4))) = v129
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 28, 4))) = v129
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 56, 8))) = int64(4294967296)
																v135 = int32(1)
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 6, 2))) = uint16(v135)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 1))) = uint8(base.B2i32(v119 != v115))
																v142 = v104
															}
															m.G0 = v12 + int32(32)
															return v142
														}
													} else {
														v142 = int32(0)
														m.G0 = v12 + int32(32)
														return v142
													}
												}
											}
										}
									} else {
										if v74 < int32(0) {
											v142 = int32(18558896)
											m.G0 = v12 + int32(32)
											return v142
										} else {
											if v74 != 0 {
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
												v104 = F_alloc_root(m, v102, int32(64))
												mBase = m.M
												v105 = m.ExcPending
												if v105 != 0 {
													m.ExcPending = 0
													m.G0 = v12
													F__ZSt9terminatev(m)
													mBase = m.M
													v111 = m.ExcPending
													if v111 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v112 = int32(0)
													if v104 == v112 {
														v142 = v112
													} else {
														v115 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2, 1))) = uint8(v115)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 2))) = uint16(v115)
														v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														v120 = int64(0)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 48, 8))) = v120
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 36, 8))) = v120
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 20, 8))) = v120
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4))) = l0
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 8))) = int64(4294967297)
														v129 = int32(18558896)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 32, 4))) = v129
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 28, 4))) = v129
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 56, 8))) = int64(4294967296)
														v135 = int32(1)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 6, 2))) = uint16(v135)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 1))) = uint8(base.B2i32(v119 != v115))
														v142 = v104
													}
													m.G0 = v12 + int32(32)
													return v142
												}
											} else {
												v98 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
												mBase = m.M
												v99 = m.ExcPending
												if v99 != 0 {
													return int32(0)
												} else {
													v142 = v98
													m.G0 = v12 + int32(32)
													return v142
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
func F__ZN9Field_str14change_charsetERK11DTCollation(m *base.Module, l0 int32, l1 int32) {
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
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 464, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		if v5 != 0 {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4)))
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 4)))
			v13 = base.I32_div_u_s(v8*v9, v12)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v13
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = v15
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v17
		} else {
		}
		return
	}
}
func F__ZN9Field_str8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 float64
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 112, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) float64)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return base.F64_ne(v4, float64(0))
	}
}
func F__ZN9field_str11get_max_argEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	return l0 + int32(408)
}
