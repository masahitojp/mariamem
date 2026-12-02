package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL27btr_cur_trim_alter_metadataP8dtuple_tPK12dict_index_tPK5upd_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v113 int32
	_ = v113
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	v4 = l3
	v8 = m.G0
	v10 = v8 - int32(720)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if int32(base.Ui32(v12)>>(uint(int32(10))%32))&int32(1023) != v4&int32(65535) {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v4)
		m.G0 = v10 + int32(720)
		return
	} else {
		v21 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 688, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = v21
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = int64(68719476736)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l4
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 704, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v10 + int32(32)
		v35 = v10 + int32(164)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 176, 4))) = v35
		v38 = v10 + int32(172)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 168, 4))) = v38
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4))) = v38
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4))) = v35
		v42 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 688, 4))) = v42
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = v42
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 2))) = uint16(v42)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v42
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 696, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v42
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 712, 4))) = v42
		v59 = v10 + int32(164)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 176, 4))) = v59
		v62 = v10 + int32(172)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 168, 4))) = v62
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4))) = v62
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4))) = v59
		v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 1))))
		v68 = v66 & int32(192)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 1))) = uint8(v68)
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v76 = int32(8)
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 28, 4)))
		v84 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 32, 4))))
		v89 = int32(0)
		v92 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(int32(base.Ui32((v70^base.I32_rotr(v70, int32(16)))&int32(-16711936))>>(uint(v76)%32))^base.I32_rotr(v70, v76))|v84<<(uint(int64(32))%64), int32(1), v89, int32(10), v10, v89)
		mBase = m.M
		v93 = m.ExcPending
		if v93 != 0 {
			v108 = int32(m.ExcTag)
			v109 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			F__ZN5mtr_tD2Ev(m, v10)
			mBase = m.M
			v113 = m.ExcPending
			if v113 != 0 {
			} else {
				{
					m.ExcTag = uint32(v108)
					m.ExcVals[0] = uint64(v109)
					m.ExcPending = 1
				}
			}
			return
		} else {
			if v92 == int32(0) {
				F__ZN5mtr_t6commitEv(m, v10)
				mBase = m.M
				v97 = m.ExcPending
				if v97 != 0 {
					v108 = int32(m.ExcTag)
					v109 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F__ZN5mtr_tD2Ev(m, v10)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
					} else {
						{
							m.ExcTag = uint32(v108)
							m.ExcVals[0] = uint64(v109)
							m.ExcPending = 1
						}
					}
					return
				} else {
					F__ZN5mtr_tD2Ev(m, v10)
					mBase = m.M
					v134 = m.ExcPending
					if v134 != 0 {
						return
					} else {
						m.G0 = v10 + int32(720)
						return
					}
				}
			} else {
				F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v92, l1)
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					v108 = int32(m.ExcTag)
					v109 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F__ZN5mtr_tD2Ev(m, v10)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
					} else {
						{
							m.ExcTag = uint32(v108)
							m.ExcVals[0] = uint64(v109)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 168, 4)))
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 46, 4)))
					F__ZN5mtr_t6commitEv(m, v10)
					mBase = m.M
					v104 = m.ExcPending
					if v104 != 0 {
						v108 = int32(m.ExcTag)
						v109 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						F__ZN5mtr_tD2Ev(m, v10)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
						} else {
							{
								m.ExcTag = uint32(v108)
								m.ExcVals[0] = uint64(v109)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v129 = int32(base.Ui32(v100)>>(uint(int32(10))%32))&int32(1023) + int32(base.Ui32((v102^int32(base.Ui32(v102)>>(uint(int32(16))%32)))&int32(65280)^v102)>>(uint(int32(8))%32)) + int32(3)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v129)
						F__ZN5mtr_tD2Ev(m, v10)
						mBase = m.M
						v134 = m.ExcPending
						if v134 != 0 {
							return
						} else {
							m.G0 = v10 + int32(720)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	switch l0 {
	case 0:
		v262 = l0
		m.G0 = v8 + int32(112)
		return v262
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 15, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 46, 47, 56, 61, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 103, 105:
		v262 = int32(168)
		m.G0 = v8 + int32(112)
		return v262
	case 10, 16:
		if l2 == int32(0) {
			if l0 == int32(16) {
				v261 = int32(149)
			} else {
				v261 = int32(123)
			}
			v262 = v261
			m.G0 = v8 + int32(112)
			return v262
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v39<<(uint(int32(5))%32))), 7552, 4)))
			if v43 == int32(0) {
				v245 = int32(1)
				v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
				if v246 != 0 {
					v247 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v247)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(v245)
				if l0 == int32(16) {
					v261 = int32(149)
				} else {
					v261 = int32(123)
				}
				v262 = v261
				m.G0 = v8 + int32(112)
				return v262
			} else {
				v231 = int32(1)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v43, int32(112), 4))), uint32(v231))
				v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2304, 4)))
				if base.Ui32(v234) < base.Ui32(int32(4)) {
					v245 = int32(1)
					v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
					if v246 != 0 {
						v247 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v247)
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(v245)
					if l0 == int32(16) {
						v261 = int32(149)
					} else {
						v261 = int32(123)
					}
					v262 = v261
					m.G0 = v8 + int32(112)
					return v262
				} else {
					v237 = F__Z9ut_strerr7dberr_t(m, l0)
					mBase = m.M
					v238 = m.ExcPending
					if v238 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v255 = m.ExcPending
						if v255 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v237
						F__Z15sql_print_errorPKcz(m, int32(8509099), v8+int32(16))
						mBase = m.M
						v244 = m.ExcPending
						if v244 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v255 = m.ExcPending
							if v255 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v245 = int32(1)
							v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
							if v246 != 0 {
								v247 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v247)
							} else {
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(v245)
							if l0 == int32(16) {
								v261 = int32(149)
							} else {
								v261 = int32(123)
							}
							v262 = v261
							m.G0 = v8 + int32(112)
							return v262
						}
					}
				}
			}
		}
	case 12:
		v262 = int32(188)
		m.G0 = v8 + int32(112)
		return v262
	case 13, 58:
		v262 = int32(128)
		m.G0 = v8 + int32(112)
		return v262
	case 14:
		v262 = int32(135)
		m.G0 = v8 + int32(112)
		return v262
	case 17:
		v262 = int32(121)
		m.G0 = v8 + int32(112)
		return v262
	case 18:
		v262 = int32(159)
		m.G0 = v8 + int32(112)
		return v262
	case 31:
		v262 = int32(155)
		m.G0 = v8 + int32(112)
		return v262
	case 32:
		v81 = l1 & int32(32)
		if v81 != 0 {
			v82 = int32(8951523)
		} else {
			v82 = int32(8926292)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4))) = v82
		if v81 != 0 {
			v86 = int32(0)
		} else {
			v86 = int32(768)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4))) = v86
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		v93 = l1 & int32(1)
		if v93 != 0 {
			v94 = int32(-132)
		} else {
			v94 = int32(-137)
		}
		v97 = int32(base.Ui32(v89+v94) >> (uint(int32(1)) % 32))
		if base.Ui32(v97) < base.Ui32(v93+int32(16383)) {
			v103 = v97
		} else {
			v103 = v93 | int32(16382)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v103
		F_my_printf_error(m, int32(1118), int32(8846843), int32(0), v8+int32(80))
		mBase = m.M
		v111 = m.ExcPending
		if v111 != 0 {
			return int32(0)
		} else {
			v262 = int32(139)
			m.G0 = v8 + int32(112)
			return v262
		}
	case 33:
		v182 = int32(146)
		if l2 == int32(0) {
			v262 = v182
			m.G0 = v8 + int32(112)
			return v262
		} else {
			v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744488, 0, 1))))
			if v186 == int32(0) {
				v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
				if v219 != 0 {
					v220 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v220)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(base.B2i32(v186 != int32(0)))
				v262 = v182
				m.G0 = v8 + int32(112)
				return v262
			} else {
				v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
				v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
				v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v191<<(uint(int32(5))%32))), 7552, 4)))
				if v195 == int32(0) {
					v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
					if v219 != 0 {
						v220 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v220)
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(base.B2i32(v186 != int32(0)))
					v262 = v182
					m.G0 = v8 + int32(112)
					return v262
				} else {
					v201 = int32(1)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v195, int32(112), 4))), uint32(v201))
					v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2304, 4)))
					if base.Ui32(v204) < base.Ui32(int32(4)) {
						v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
						if v219 != 0 {
							v220 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v220)
						} else {
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(base.B2i32(v186 != int32(0)))
						v262 = v182
						m.G0 = v8 + int32(112)
						return v262
					} else {
						v208 = F__Z9ut_strerr7dberr_t(m, int32(33))
						mBase = m.M
						v209 = m.ExcPending
						if v209 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v228 = m.ExcPending
							if v228 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v208
							F__Z15sql_print_errorPKcz(m, int32(8509099), v8+int32(32))
							mBase = m.M
							v215 = m.ExcPending
							if v215 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v228 = m.ExcPending
								if v228 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
								if v219 != 0 {
									v220 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v220)
								} else {
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(base.B2i32(v186 != int32(0)))
								v262 = v182
								m.G0 = v8 + int32(112)
								return v262
							}
						}
					}
				}
			}
		}
	case 34:
		v262 = int32(151)
		m.G0 = v8 + int32(112)
		return v262
	case 35, 38:
		v262 = int32(152)
		m.G0 = v8 + int32(112)
		return v262
	case 36, 49, 50, 104:
		v262 = int32(150)
		m.G0 = v8 + int32(112)
		return v262
	case 37, 106:
		v262 = int32(126)
		m.G0 = v8 + int32(112)
		return v262
	case 39:
		v262 = int32(184)
		m.G0 = v8 + int32(112)
		return v262
	case 40, 41:
		v262 = int32(194)
		m.G0 = v8 + int32(112)
		return v262
	case 42:
		v57 = int32(147)
		if l2 == int32(0) {
			v262 = v57
		} else {
			v60 = int32(1)
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
			if v61 != 0 {
				v62 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v62)
			} else {
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(v60)
			v262 = v57
		}
		m.G0 = v8 + int32(112)
		return v262
	case 43:
		v262 = int32(163)
		m.G0 = v8 + int32(112)
		return v262
	case 44:
		v262 = int32(177)
		m.G0 = v8 + int32(112)
		return v262
	case 45:
		v262 = int32(138)
		m.G0 = v8 + int32(112)
		return v262
	case 48:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(15)
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l2, int32(1), int32(152), int32(8566086), v8)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v262 = int32(193)
			m.G0 = v8 + int32(112)
			return v262
		}
	case 51:
		if l1&int32(32) != 0 {
			v69 = int32(3072)
		} else {
			v69 = int32(767)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = v69
		F_my_error(m, int32(1709), int32(0), v8+int32(96))
		mBase = m.M
		v76 = m.ExcPending
		if v76 != 0 {
			return int32(0)
		} else {
			v262 = int32(179)
			m.G0 = v8 + int32(112)
			return v262
		}
	case 52:
		v262 = int32(180)
		m.G0 = v8 + int32(112)
		return v262
	case 53:
		v262 = int32(181)
		m.G0 = v8 + int32(112)
		return v262
	case 54:
		v262 = int32(165)
		m.G0 = v8 + int32(112)
		return v262
	case 55:
		v262 = int32(182)
		m.G0 = v8 + int32(112)
		return v262
	case 57:
		v262 = int32(122)
		m.G0 = v8 + int32(112)
		return v262
	case 59:
		if l2 != 0 {
			v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744488, 0, 1))))
			if v117 == int32(0) {
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
				if v150 != 0 {
					v151 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v151)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(base.B2i32(v117 != int32(0)))
				v163 = F__Z9ut_strerr7dberr_t(m, int32(59))
				mBase = m.M
				v164 = m.ExcPending
				if v164 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = int32(16878084)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v163
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = int32(59)
					F_my_error(m, int32(1296), int32(0), v8+int32(48))
					mBase = m.M
					v175 = m.ExcPending
					if v175 != 0 {
						return int32(0)
					} else {
						v262 = int32(122)
						m.G0 = v8 + int32(112)
						return v262
					}
				}
			} else {
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v122<<(uint(int32(5))%32))), 7552, 4)))
				if v126 == int32(0) {
					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
					if v150 != 0 {
						v151 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v151)
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(base.B2i32(v117 != int32(0)))
					v163 = F__Z9ut_strerr7dberr_t(m, int32(59))
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = int32(16878084)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v163
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = int32(59)
						F_my_error(m, int32(1296), int32(0), v8+int32(48))
						mBase = m.M
						v175 = m.ExcPending
						if v175 != 0 {
							return int32(0)
						} else {
							v262 = int32(122)
							m.G0 = v8 + int32(112)
							return v262
						}
					}
				} else {
					v132 = int32(1)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v126, int32(112), 4))), uint32(v132))
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2304, 4)))
					if base.Ui32(v135) < base.Ui32(int32(4)) {
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
						if v150 != 0 {
							v151 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v151)
						} else {
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(base.B2i32(v117 != int32(0)))
						v163 = F__Z9ut_strerr7dberr_t(m, int32(59))
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = int32(16878084)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v163
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = int32(59)
							F_my_error(m, int32(1296), int32(0), v8+int32(48))
							mBase = m.M
							v175 = m.ExcPending
							if v175 != 0 {
								return int32(0)
							} else {
								v262 = int32(122)
								m.G0 = v8 + int32(112)
								return v262
							}
						}
					} else {
						v139 = F__Z9ut_strerr7dberr_t(m, int32(59))
						mBase = m.M
						v140 = m.ExcPending
						if v140 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v159 = m.ExcPending
							if v159 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 4))) = v139
							F__Z15sql_print_errorPKcz(m, int32(8509099), v8-int32(-64))
							mBase = m.M
							v146 = m.ExcPending
							if v146 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v159 = m.ExcPending
								if v159 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7536, 4)))
								if v150 != 0 {
									v151 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10450, 1))) = uint8(v151)
								} else {
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10449, 1))) = uint8(base.B2i32(v117 != int32(0)))
								v163 = F__Z9ut_strerr7dberr_t(m, int32(59))
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = int32(16878084)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v163
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = int32(59)
									F_my_error(m, int32(1296), int32(0), v8+int32(48))
									mBase = m.M
									v175 = m.ExcPending
									if v175 != 0 {
										return int32(0)
									} else {
										v262 = int32(122)
										m.G0 = v8 + int32(112)
										return v262
									}
								}
							}
						}
					}
				}
			}
		} else {
			v163 = F__Z9ut_strerr7dberr_t(m, int32(59))
			mBase = m.M
			v164 = m.ExcPending
			if v164 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = int32(16878084)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v163
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = int32(59)
				F_my_error(m, int32(1296), int32(0), v8+int32(48))
				mBase = m.M
				v175 = m.ExcPending
				if v175 != 0 {
					return int32(0)
				} else {
					v262 = int32(122)
					m.G0 = v8 + int32(112)
					return v262
				}
			}
		}
	case 60:
		v22 = int32(0)
		F_my_error(m, int32(1416), v22, v22)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v262 = int32(158)
			m.G0 = v8 + int32(112)
			return v262
		}
	case 62:
		v262 = int32(191)
		m.G0 = v8 + int32(112)
		return v262
	case 63:
		v262 = int32(192)
		m.G0 = v8 + int32(112)
		return v262
	case 102:
		v262 = int32(127)
		m.G0 = v8 + int32(112)
		return v262
	default:
		if l0 == int32(1500) {
			v262 = int32(133)
		} else {
			v262 = int32(168)
		}
		m.G0 = v8 + int32(112)
		return v262
	}
}
func F__ZL27handle_sp_crosses_func_caseR14Gcalc_functionR27Gcalc_operation_transporterR32Geometry_ptr_with_buffer_and_mbrS4_RjS5_Rb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v11)), 0, 4))) = int32(536870914)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v15 + int32(4)
	v20 = F__ZN14Gcalc_function17reserve_op_bufferEj(m, l0, int32(3))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		if v20 != 0 {
			return
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v25)), 0, 4))) = int32(537919490)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v29 + int32(4)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 116, 4)))
			v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v35, l1)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(base.B2i32(v38 != int32(0)))
				if v38 != 0 {
					return
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v43
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 116, 4)))
					v48 = m.T0[v47].(func(*base.Module, int32, int32) int32)(m, v45, l1)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(base.B2i32(v48 != int32(0)))
						if v48 != 0 {
							return
						} else {
							v54 = F__ZN14Gcalc_function17reserve_op_bufferEj(m, l0, int32(7))
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return
							} else {
								if v54 != 0 {
									return
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v59)), 0, 4))) = int32(536870914)
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v63 + int32(4)
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v70)), 0, 4))) = int32(1074790402)
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v74 + int32(4)
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									F__ZN14Gcalc_function17repeat_expressionEj(m, l0, v78)
									mBase = m.M
									v80 = m.ExcPending
									if v80 != 0 {
										return
									} else {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										F__ZN14Gcalc_function17repeat_expressionEj(m, l0, v81)
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											return
										} else {
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v87)), 0, 4))) = int32(1074790402)
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v91 + int32(4)
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
											F__ZN14Gcalc_function17repeat_expressionEj(m, l0, v95)
											mBase = m.M
											v97 = m.ExcPending
											if v97 != 0 {
												return
											} else {
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
												F__ZN14Gcalc_function17repeat_expressionEj(m, l0, v98)
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
													return
												} else {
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
		}
	}
}
func F__ZL27my_xpath_parse_AdditiveExprP11my_xpath_st(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v198 int32
	_ = v198
	v13 = m.G0
	v14 = F__ZL33my_xpath_parse_MultiplicativeExprP11my_xpath_st(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v198
L2:
	;
	v198 = int32(0)
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v14 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v21 = l0 + int32(32)
	v23 = l0 + int32(20)
	v24 = int32(1)
	v25 = int32(16360184)
	goto L6
L6:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	switch v40 - int32(43) {
	case 0:
		goto L10
	default:
		v198 = v24
		goto L1
	case 2:
		goto L9
	}
L8:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v47
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v23, v51, v52)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L3
	} else {
		goto L13
	}
L9:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v46 != 0 {
		v198 = v24
		goto L1
	} else {
		goto L12
	}
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v43 == int32(0) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v198 = v24
	goto L1
L12:
	;
	goto L8
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v58 = F__ZL33my_xpath_parse_MultiplicativeExprP11my_xpath_st(m, l0)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	if v58 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
	goto L2
L16:
	;
	goto L17
L17:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
	if v57 == int32(43) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v68 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L19:
	;
	goto L22
L20:
	;
	goto L21
L21:
	;
	goto L27
L22:
	;
	v68 = F_alloc_root(m, v64, int32(144))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L3
	} else {
		goto L26
	}
L25:
	;
	goto L18
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v77 = F_alloc_root(m, v64, int32(144))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v77 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L3
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
	goto L6
L33:
	;
	goto L34
L34:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v90 = F__ZN4ItemC2EP3THD(m, v77, v55)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 80, 4))) = int32(0)
	v95 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 112, 1))) = uint8(v95)
	v97 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 104, 8))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 92, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 88, 4))) = v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 120, 8))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 84, 4))) = v90 + int32(88)
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 68, 2))))
	v109 = v107 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 68, 2))) = uint16(v109)
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 70, 2))))
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 70, 2))))
	v113 = v111 | v112
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 70, 2))) = uint16(v113)
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(128))), 0, 4))) = int32(18767672)
	goto L38
L36:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 132, 8))) = int64(0)
	v128 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 140, 1))) = uint8(v128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(16369720)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v90
	goto L6
L38:
	;
	goto L36
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
	goto L6
L40:
	;
	goto L41
L41:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v137 = F__ZN4ItemC2EP3THD(m, v68, v55)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 80, 4))) = int32(0)
	v142 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 112, 1))) = uint8(v142)
	v144 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 104, 8))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 92, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 88, 4))) = v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 120, 8))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 84, 4))) = v137 + int32(88)
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 68, 2))))
	v156 = v154 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 68, 2))) = uint16(v156)
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 70, 2))))
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 70, 2))))
	v160 = v158 | v159
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 70, 2))) = uint16(v160)
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(128))), 0, 4))) = int32(18767672)
	goto L45
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 132, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = int32(16368764)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v137
	goto L6
L45:
	;
	goto L43
}
func F__ZL27prepare_inplace_add_virtualP18Alter_inplace_infoPK5TABLES3_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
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
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v298 int32
	_ = v298
	var v307 int32
	_ = v307
	var v330 int32
	_ = v330
	v16, v16__h = 0x0, 0x0
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(24))), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(36))), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 596, 4)))
	v33 = v30 + v32
	v35 = v33 << (uint(int32(5)) % 32)
	v36 = v29 + v35
	if base.Ui32(v26) < base.Ui32(v36) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v39 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v22, v35)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v49 = v29
	v50 = v23
	v51 = v36
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v51
	v59 = v49 + v50
	goto L1
L5:
	;
	return int32(0)
L6:
	;
	if v39 == int32(0) {
		v59 = int32(0)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(36))), 0, 4)))
	v49 = v47
	v50 = v39
	v51 = v47 + v35
	goto L4
L8:
	;
	base.MemoryFill(m, v59, int32(0), v35)
	goto L10
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4))) = v59
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(24))), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(36))), 0, 4)))
	v72 = v33 << (uint(int32(2)) % 32)
	v76 = (v72 + int32(4)) & int32(-8)
	v77 = v70 + v76
	if base.Ui32(v67) < base.Ui32(v77) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v98
	v100 = int32(0)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 64, 4)))
	if v102 != int32(18584248) {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	v80 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v63, v72)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L5
	} else {
		goto L15
	}
L13:
	;
	v88 = v77
	v89 = v64
	v90 = v70
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(36))), 0, 4))) = v88
	v98 = v89 + v90
	goto L11
L15:
	;
	if v80 == int32(0) {
		v98 = int32(0)
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(36))), 0, 4)))
	v88 = v86 + v76
	v89 = v80
	v90 = v86
	goto L14
L17:
	;
	m.G0 = v19 + int32(16)
	return v330
L18:
	;
	v111 = v102
	v112 = v100
	v113 = int32(0)
	goto L21
L19:
	;
	v307 = v100
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = v307
	v330 = int32(0)
	goto L17
L21:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 132, 4)))
	if v123 != 0 {
		v290 = v112
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v307 = v290
	goto L20
L23:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	if v298 != int32(18584248) {
		v111 = v298
		v112 = v290
		v113 = v113 + int32(1)
		goto L21
	} else {
		goto L52
	}
L24:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+v113&int32(65535)<<(uint(int32(2))%32))), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 124, 4)))
	if v131 == int32(0) {
		v290 = v112
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4)))
	if v134 == int32(1) {
		v290 = v112
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v139 = F__Z33get_innobase_type_from_mysql_typePjPK5Field(m, v19+int32(12), v130)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 152, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v130)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L5
	} else {
		goto L28
	}
L28:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 240, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32) int32)(m, v130)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L5
	} else {
		goto L29
	}
L29:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 208, 4)))
	v153 = m.T0[v152].(func(*base.Module, int32) int32)(m, v130)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L5
	} else {
		goto L30
	}
L30:
	;
	if base.Ui32(v139) < base.Ui32(int32(6)) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v179 = v147 | v149
	if v150 != 0 {
		goto L38
	} else {
		goto L39
	}
L32:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 444, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32) int32)(m, v130)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L5
	} else {
		goto L35
	}
L33:
	;
	if base.Ui32(v139-int32(12)) <= base.Ui32(int32(1)) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v178 = int32(0)
	goto L31
L35:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	if base.Ui32(v166) < base.Ui32(int32(32768)) {
		v178 = v166
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(8797228)
	F_my_error(m, int32(1167), int32(0), v19)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L5
	} else {
		goto L37
	}
L37:
	;
	v330 = int32(1)
	goto L17
L38:
	;
	v182 = v179
	goto L40
L39:
	;
	v182 = v179 | int32(256)
	goto L40
L40:
	;
	if v153 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v185 = v182 | int32(1024)
	goto L43
L42:
	;
	v185 = v182
	goto L43
L43:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 240, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32) int32)(m, v130)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L5
	} else {
		goto L44
	}
L44:
	;
	if v188 == int32(15) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 148, 4)))
	if v194 == int32(2) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v200 = v185
	v201 = v143
	goto L47
L47:
	;
	v203 = v112 << (uint(int32(5)) % 32)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	v205 = v203 + v204
	v206, v206__h = 0x0, 0x0
	v207 = int32(16)
	base.Simd_p_v128_store(m, v205, v207, v206, v206__h)
	v209 = int32(0)
	base.Simd_p_v128_store(m, v205, v209, v16, v16__h)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v203)), 0, 4))) = v200 | v178<<(uint(v207)%32)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	v218 = v217 + v203
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v219 | int32(8192)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+v203)), 4, 1))) = uint8(v139)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	v227 = v226 + v203
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4))) = v228&int32(-16776961) | v201<<(uint(int32(8))%32)&int32(16776960)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	v238 = v237 + v203
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 4)))
	v240 = int32(-1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 4))) = v239&v240 | v113&int32(1023)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	v247 = v246 + v203
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 24, 4))) = v248 & v240
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+v112<<(uint(int32(2))%32))), 0, 4))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v203)), 20, 4))) = v209
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	v263 = v262 + v203
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 44, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 24, 4))) = (v112-v264+int32(base.Ui32(v267)>>(uint(int32(20))%32)))<<(uint(int32(10))%32)&int32(1047552) | v275&int32(-1047553)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t(m, v280, v130, v281+v203)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L5
	} else {
		goto L51
	}
L48:
	;
	v197 = v185 | int32(4096)
	goto L50
L49:
	;
	v197 = v185
	goto L50
L50:
	;
	v200 = v197
	v201 = v143 - v194
	goto L47
L51:
	;
	v290 = v112 + int32(1)
	goto L23
L52:
	;
	goto L22
}
func F__ZL27row_sel_reset_old_vers_heapP14row_prebuilt_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v5 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(40))), 0, 4)))
	v10 = v5 + v9
	if base.Ui32(v6) <= base.Ui32(v10) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v45 = int32(0)
	v48 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v45, int32(200), v45)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L12
	} else {
		goto L19
	}
L5:
	;
	v36 = v10 - v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(36))), 0, 4))) = v36
	if v31 == v5 {
		goto L1
	} else {
		goto L16
	}
L6:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(36))), 0, 4)))
	if base.Ui32(v10) <= base.Ui32(v6+v14) {
		v31 = v6
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v18 = v6
	goto L10
L9:
	;
	goto L8
L10:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v5, v18)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v31 = v21
	goto L5
L12:
	;
	return
L13:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(36))), 0, 4)))
	if base.Ui32(v10) < base.Ui32(v21) {
		v18 = v21
		goto L10
	} else {
		goto L14
	}
L14:
	;
	if base.Ui32(v21+v26) < base.Ui32(v10) {
		v18 = v21
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(40))), 0, 4)))
	if v36 != v41 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v5, v31)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	return
L19:
	;
	if v48 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v48
	goto L22
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v48
	goto L1
}
func F__ZL27row_undo_ins_remove_sec_low14btr_latch_modeP12dict_index_tP8dtuple_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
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
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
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
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v329 int64
	_ = v329
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v348 int32
	_ = v348
	var v356 int32
	_ = v356
	var v357 int64
	_ = v357
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(992)
	m.G0 = v10
	v12 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 912, 8))) = v12
	v14, v14__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(896), v14, v14__h)
	base.Simd_p_v128_store(m, v10, int32(880), v14, v14__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 928, 8))) = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 920, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 936, 4))) = v5
	base.Simd_p_v128_store(m, v10, int32(944), v14, v14__h)
	base.Simd_p_v128_store(m, v10, int32(960), v14, v14__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 976, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 876, 4))) = v5
	v37 = v10 + int32(152)
	v38 = int32(40)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v38)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v38)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 688, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 160, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 704, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4))) = v10 + int32(184)
	v58 = v10 + int32(316)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 176, 4))) = v58
	v61 = v10 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 164, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 172, 4))) = v58
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 880, 4))) = l1
	goto L2
L2:
	;
	v66 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 688, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 160, 4))) = v66
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 2))) = uint16(v66)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v66
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 712, 4))) = v66
	v83 = v10 + int32(316)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 176, 4))) = v83
	v86 = v10 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 164, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 172, 4))) = v83
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 6, 1))))
	v92 = v90 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 6, 1))) = uint8(v92)
	goto L5
L3:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 876, 4)))
	F__ZN5mtr_tD2Ev(m, v37)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L83
	} else {
		goto L85
	}
L4:
	;
	v356 = int32(m.ExcTag)
	v357 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN5mtr_tD2Ev(m, v37)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L83
	} else {
		goto L84
	}
L5:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 32, 4)))
	switch v95 + int32(2) {
	case 0:
		goto L8
	default:
		goto L7
	case 2:
		goto L6
	}
L6:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L4
	} else {
		goto L10
	}
L7:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 28, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 32, 4)))
	if v103 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L8:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 6, 1))))
	v100 = v98 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 6, 1))) = uint8(v100)
	goto L6
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))) = v102
	goto L6
L10:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v110&int32(16) != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 972, 4)))
	if v318 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L12:
	;
	if l0 == int32(2) {
		goto L69
	} else {
		goto L70
	}
L13:
	;
	F__ZN2ib5errorD2Ev(m, v142)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L4
	} else {
		goto L68
	}
L14:
	;
	if l0 == int32(2) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	if l0 == int32(2) {
		goto L32
	} else {
		goto L33
	}
L17:
	;
	v117 = int32(386)
	goto L19
L18:
	;
	v117 = int32(170)
	goto L19
L19:
	;
	v120 = F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t(m, l2, v117, v10+int32(880), l3, v37)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v120 != 0 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 884, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 36, 4)))
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v124&int32(1)-int32(6))), 0, 1))))
	if v130&int32(32) == int32(0) {
		goto L12
	} else {
		goto L22
	}
L22:
	;
	v136 = v10 + int32(12)
	base.MemoryFill(m, v136, int32(0), int32(140))
	v142 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v136)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 988, 4))) = int32(8915891)
	goto L24
L24:
	;
	v148 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v142, v10+int32(988))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v161 = int32(m.ExcTag)
	v162 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN2ib5errorD2Ev(m, v142)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L4
	} else {
		goto L30
	}
L27:
	;
	v152 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v148, l1+int32(12))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 988, 4))) = int32(8842682)
	v158 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v152, v10+int32(988))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L13
L30:
	;
	{
		m.ExcTag = uint32(v161)
		m.ExcVals[0] = uint64(v162)
		m.ExcPending = 1
	}
	goto L4
L31:
	;
	v281 = F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t(m, l2, v278, v10+int32(880), v37)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L4
	} else {
		goto L66
	}
L32:
	;
	v174 = int32(0)
	goto L35
L33:
	;
	goto L34
L34:
	;
	v219 = l1 + int32(160)
	v220 = m.G1
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(4))), 0, 4)))
	goto L50
L35:
	;
	v181 = base.AtomicRmwCmpxchg32(m, l1, int32(284), v174, v174+int32(1))
	v182 = base.B2i32(v181 == v174)
	if v182 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v189 = l1 + int32(160)
	if v182 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	if int32(0) <= v181 {
		v174 = v181
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	goto L39
L41:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v189)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L4
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
	if base.Ui32(v195) <= base.Ui32(v194) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L43
L45:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v10+int32(172), v10+int32(184), int32(8))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L4
	} else {
		goto L48
	}
L46:
	;
	v205 = v194
	goto L47
L47:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	v209 = v206 + v205<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = v189
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4))) = v213 + int32(1)
	v278 = int32(18)
	goto L31
L48:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	v205 = v204
	goto L47
L49:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
	if base.Ui32(v248) <= base.Ui32(v247) {
		goto L62
	} else {
		goto L63
	}
L50:
	;
	v225 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4)))))
	if v223 == v225 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = v227 + int32(1)
	goto L49
L52:
	;
	goto L53
L53:
	;
	v231 = int32(0)
	v234 = base.AtomicRmwCmpxchg32(m, v219, v231, v231, int32(3))
	if v234 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v219)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L4
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v239 = base.AtomicRmwOr32(m, l1, int32(284), int32(-2147483648))
	if v239 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L56
L58:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v219, v239)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L4
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(292), 4))), uint32(v223))
	goto L49
L61:
	;
	goto L60
L62:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v10+int32(172), v10+int32(184), int32(8))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L4
	} else {
		goto L65
	}
L63:
	;
	v258 = v247
	goto L64
L64:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	v262 = v259 + v258<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4))) = int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v219
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4))) = v266 + int32(1)
	v278 = int32(58)
	goto L31
L65:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	v258 = v257
	goto L64
L66:
	;
	if v281 == int32(0) {
		goto L11
	} else {
		goto L67
	}
L67:
	;
	goto L12
L68:
	;
	goto L12
L69:
	;
	v299 = F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m, v10+int32(880), int32(0), v37)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L4
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v304 = int32(0)
	v309 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v10+int32(876), v304, v10+int32(880), v304, v304, v37)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L4
	} else {
		goto L73
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 876, 4))) = v299
	goto L11
L73:
	;
	goto L11
L74:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 920, 4)))
	if v331 != 0 {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	F_dlfree(m, v318)
	mBase = m.M
	goto L74
L76:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v322 == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v326 = F_malloc_usable_size(m, v318)
	mBase = m.M
	v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
	goto L75
L78:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v331, int32(1))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L4
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v335 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 928, 4))) = v335
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 920, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 968, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 960, 4))) = v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 892, 4))) = v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 884, 4))) = v335
	F__ZN5mtr_t6commitEv(m, v37)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L4
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	goto L3
L83:
	;
	return int32(0)
L84:
	;
	{
		m.ExcTag = uint32(v356)
		m.ExcVals[0] = uint64(v357)
		m.ExcPending = 1
	}
	goto L83
L85:
	;
	m.G0 = v10 + int32(992)
	return v365
}
