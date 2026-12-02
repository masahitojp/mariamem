package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Protocol_text13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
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
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8))) = int64(356482285568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v8 + int32(26)
	v23 = int32(0)
	v26 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, l1, v8+int32(4), v23, v23, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v51 = int32(m.ExcTag)
		v52 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
		if v55 == int32(1) {
			v58 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v58)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			F_my_free(m, v60)
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v51)
					m.ExcVals[0] = uint64(v52)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v51)
				m.ExcVals[0] = uint64(v52)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2488, 4)))
		if v31 == int32(0) {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
			v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, l0, v29, v28)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				v51 = int32(m.ExcTag)
				v52 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
				if v55 == int32(1) {
					v58 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v58)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					F_my_free(m, v60)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v51)
						m.ExcVals[0] = uint64(v52)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v72 = v46
				v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
				if v73 == int32(1) {
					v76 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v76)
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					F_my_free(m, v78)
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v8 + int32(112)
						return v72
					}
				} else {
					m.G0 = v8 + int32(112)
					return v72
				}
			}
		} else {
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 13, 1))))
			if v34&int32(32) == int32(0) {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
				v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, l0, v29, v28)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
					if v55 == int32(1) {
						v58 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v58)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						F_my_free(m, v60)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v72 = v46
					v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
					if v73 == int32(1) {
						v76 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v76)
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						F_my_free(m, v78)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(112)
							return v72
						}
					} else {
						m.G0 = v8 + int32(112)
						return v72
					}
				}
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
				v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v29, v28, int32(18519836), v31)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
					if v55 == int32(1) {
						v58 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v58)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						F_my_free(m, v60)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v72 = v42
					v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))))
					if v73 == int32(1) {
						v76 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v76)
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						F_my_free(m, v78)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(112)
							return v72
						}
					} else {
						m.G0 = v8 + int32(112)
						return v72
					}
				}
			}
		}
	}
}
func F__ZN13Protocol_text14store_datetimeEP13st_mysql_timei(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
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
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int64
	_ = v73
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	v5 = m.G0
	v6 = int32(32)
	v7 = v5 - v6
	m.G0 = v7
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v12 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v12)
	v14 = int32(100)
	v15 = base.I32_div_u_s(v11, v14)
	v18 = int32(1)
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15&int32(255)<<(uint(v18)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v20)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v11-v15*v14)&int32(65535)<<(uint(v18)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))) = uint16(v29)
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 7, 1))) = uint8(v12)
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31<<(uint(v18)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 5, 2))) = uint16(v36)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10, 1))) = uint8(v6)
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38<<(uint(v18)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 2))) = uint16(v43)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v46 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 13, 1))) = uint8(v46)
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45<<(uint(v18)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 11, 2))) = uint16(v50)
	if l2 == int32(39) {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		if v56 != 0 {
			v57 = int32(6)
		} else {
			v57 = int32(0)
		}
		v58 = v57
	} else {
		v58 = l2
	}
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	v60 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v60)
	v62 = int32(1)
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59<<(uint(v62)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 2))) = uint16(v64)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66<<(uint(v62)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 17, 2))) = uint16(v69)
	if v58 != 0 {
		v71 = int32(46)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 19, 1))) = uint8(v71)
		v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
		v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v58)<<(uint(int32(3))%32))), 18548192, 8)))
		v79 = base.I64_div_s(v73, v78)
		v83 = F_fmt_usec(m, base.I32_wrap_i64(v79), v7+int32(20), v58)
		mBase = m.M
		v86 = v83
	} else {
		v86 = v7 + int32(19)
	}
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v87)
	v89 = v86 - v7
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 2488, 4)))
	if v91 == int32(0) {
		v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
		v108 = m.T0[v107].(func(*base.Module, int32, int32, int32) int32)(m, l0, v7, v89)
		mBase = m.M
		v109 = m.ExcPending
		if v109 != 0 {
			return int32(0)
		} else {
			v110 = v108
			m.G0 = v7 + int32(32)
			return v110
		}
	} else {
		v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 13, 1))))
		if v94&int32(32) == int32(0) {
			v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
			v108 = m.T0[v107].(func(*base.Module, int32, int32, int32) int32)(m, l0, v7, v89)
			mBase = m.M
			v109 = m.ExcPending
			if v109 != 0 {
				return int32(0)
			} else {
				v110 = v108
				m.G0 = v7 + int32(32)
				return v110
			}
		} else {
			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
			v102 = m.T0[v101].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v7, v89, int32(18519836), v91)
			mBase = m.M
			v105 = m.ExcPending
			if v105 != 0 {
				return int32(0)
			} else {
				v110 = v102
				m.G0 = v7 + int32(32)
				return v110
			}
		}
	}
}
func F__ZN13Protocol_text15remove_last_rowEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v34 int32
	_ = v34
	var v36 int64
	_ = v36
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v67 int64
	_ = v67
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 572, 1))))
	if v7 == int32(0) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 552, 4)))
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 8)))
		v13 = v11 - int64(1)
		if v13 == int64(0) {
			v58 = v10
		} else {
			v19 = v13 & int64(7)
			if v19 == int64(0) {
				v34 = v10
				v36 = v13
			} else {
				v22 = v10
				v24 = v13
				v25 = v19
				for {
					v27 = int64(1)
					v28 = v24 - v27
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v31 = v25 - v27
					if v31 != int64(0) {
						v22 = v29
						v24 = v28
						v25 = v31
						continue
					} else {
						break
					}
					break
				}
				v34 = v29
				v36 = v28
			}
			if base.Ui64(v11-int64(2)) < base.Ui64(int64(7)) {
				v58 = v34
			} else {
				v41 = v34
				v43 = v36
				for {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
					v55 = v43 - int64(8)
					if v55 != int64(0) {
						v41 = v53
						v43 = v55
						continue
					} else {
						break
					}
					break
				}
				v58 = v53
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = int32(0)
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v58
		v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 8))) = v67 - int64(1)
	} else {
	}
	return
}
func F__ZN13Protocol_text20store_field_metadataEPK3THDRK10Send_fieldPK15charset_info_stj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v75 int32
	_ = v75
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
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v368 int64
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int64
	_ = v374
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v421 int32
	_ = v421
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v833 int32
	_ = v833
	var v836 int64
	_ = v836
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v842 int64
	_ = v842
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v907 int32
	_ = v907
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v967 int32
	_ = v967
	var v974, v974__h uint64
	_, _ = v974, v974__h
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v987 int32
	_ = v987
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1013 int32
	_ = v1013
	var v1023 int32
	_ = v1023
	var v1027 int32
	_ = v1027
	var v1035 int32
	_ = v1035
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 572, 1))))
	if v20 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v1035
L2:
	;
	v23 = m.G0
	v25 = v23 - int32(32)
	m.G0 = v25
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7193, 1))))
	if v27&int32(2) != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	goto L4
L4:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
	v431 = v429 + int32(8)
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 544, 4)))
	v436 = v433 + l4*int32(84)
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2488, 4)))
	if v441 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L5:
	;
	m.G0 = v25 + int32(32)
	v1035 = v421
	goto L1
L6:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v409 - v411
	v421 = int32(0)
	goto L5
L7:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v310 = v308 + int32(4)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 8, 4)))
	v314 = F__ZN13Binary_string11realloc_rawEm(m, v310, v311+int32(13))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L12
	} else {
		goto L71
	}
L8:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 1))))
	if v289&int32(1) != 0 {
		goto L62
	} else {
		goto L63
	}
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2488, 4)))
	v31 = int32(1)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2488, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, int32(8609833), int32(3), v35, v37)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v227 = int32(1)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 2488, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 84, 4)))
	v236 = m.T0[v235].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v228, v229, v231, v233)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L12
	} else {
		goto L55
	}
L12:
	;
	return int32(0)
L13:
	;
	if v40 != 0 {
		v421 = v31
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2488, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 84, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v44, v45, v47, v49)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	if v52 != 0 {
		v421 = v31
		goto L5
	} else {
		goto L16
	}
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2488, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 84, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v54, v55, v57, v59)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	if v62 != 0 {
		v421 = v31
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 2488, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v64, v65, v67, v69)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	if v72 != 0 {
		v421 = v31
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 2488, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 84, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v74, v75, v77, v79)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L12
	} else {
		goto L21
	}
L21:
	;
	if v82 != 0 {
		v421 = v31
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2488, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 84, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v84, v85, v87, v89)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	if v92 != 0 {
		v421 = v31
		goto L5
	} else {
		goto L24
	}
L24:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7196, 1))))
	if v94&int32(8) == int32(0) {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	v99 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 2))) = uint16(v99)
	v101, v101__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v25, int32(8), v101, v101__h)
	goto L26
L26:
	;
	v105 = v25 + int32(8)
	v107 = l2 + int32(4)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v108 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v208 = int32(m.ExcTag)
	v209 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 1))))
	if v212&int32(1) != 0 {
		goto L47
	} else {
		goto L48
	}
L29:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v198 = int32(18519724)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 84, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v196, v197, v198, v198)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L28
	} else {
		goto L46
	}
L30:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	v111 = v109 + v110
	v114 = F__ZN13Binary_string11realloc_rawEm(m, v105, v111+int32(3))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	if v150 == int32(0) {
		goto L29
	} else {
		goto L39
	}
L33:
	;
	if v114 != 0 {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v120 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+(v111+int32(2)))), 0, 1))) = uint8(v120)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v123)), 0, 1))) = uint8(v120)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	v128 = int32(1)
	v129 = v127 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v129)), 0, 1))) = uint8(v109)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v134 + v128
	v140 = v109 + v128
	if v140 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L32
L36:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	base.MemoryCopy(m, v141+v142, v108, v140)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v145 + v109
	goto L35
L39:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	v155 = v153 + v154
	v158 = F__ZN13Binary_string11realloc_rawEm(m, v105, v155+int32(3))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L28
	} else {
		goto L40
	}
L40:
	;
	if v158 != 0 {
		goto L29
	} else {
		goto L41
	}
L41:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v164 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+(v155+int32(2)))), 0, 1))) = uint8(v164)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	v169 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v167)), 0, 1))) = uint8(v169)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	v173 = v171 + v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v173
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v173)), 0, 1))) = uint8(v153)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v178 + v169
	v184 = v153 + v169
	if v184 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L29
L43:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	base.MemoryCopy(m, v185+v186, v150, v184)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v189 + v153
	goto L42
L46:
	;
	goto L8
L47:
	;
	v215 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 1))) = uint8(v215)
	goto L50
L48:
	;
	goto L49
L49:
	;
	{
		m.ExcTag = uint32(v208)
		m.ExcVals[0] = uint64(v209)
		m.ExcPending = 1
	}
	goto L12
L50:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	F_my_free(m, v217)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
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
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L12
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
L55:
	;
	if v236 != 0 {
		v421 = v227
		goto L5
	} else {
		goto L56
	}
L56:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 2488, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 84, 4)))
	v246 = m.T0[v245].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v238, v239, v241, v243)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L12
	} else {
		goto L57
	}
L57:
	;
	if v246 != 0 {
		v421 = v227
		goto L5
	} else {
		goto L58
	}
L58:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v250 = v248 + int32(4)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	v254 = F__ZN13Binary_string11realloc_rawEm(m, v250, v251+int32(11))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L12
	} else {
		goto L59
	}
L59:
	;
	if v254 != 0 {
		v421 = v227
		goto L5
	} else {
		goto L60
	}
L60:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v260 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v251+int32(10))), 0, 1))) = uint8(v260)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	v265 = v263 + v264
	v266 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))) = uint8(v266)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v269 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 1))) = uint8(v269)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 1, 2))) = uint16(v268)
	v273 = int32(base.Ui32(v268) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 3, 1))) = uint8(v273)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 40, 4)))
	v278 = m.T0[v277].(func(*base.Module, int32) int32)(m, v275)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L12
	} else {
		goto L61
	}
L61:
	;
	v280 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 6, 1))) = uint8(v280)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 5, 1))) = uint8(v278)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 7, 2))) = uint16(v283)
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 9, 1))) = uint8(v285)
	v409 = v265 + int32(10)
	goto L6
L62:
	;
	v292 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 1))) = uint8(v292)
	goto L65
L63:
	;
	goto L64
L64:
	;
	if v202 != 0 {
		v421 = v31
		goto L5
	} else {
		goto L70
	}
L65:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	F_my_free(m, v294)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L64
L67:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L12
	} else {
		goto L69
	}
L68:
	;
	goto L66
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L70:
	;
	goto L7
L71:
	;
	if v314 != 0 {
		v421 = v31
		goto L5
	} else {
		goto L72
	}
L72:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	v318 = int32(12)
	v320 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316+v311+v318)), 0, 1))) = uint8(v320)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 8, 4)))
	v325 = v323 + v324
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 1))) = uint8(v318)
	if v30 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 3, 4))) = v383
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 40, 4)))
	v388 = m.T0[v387].(func(*base.Module, int32) int32)(m, v385)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L12
	} else {
		goto L92
	}
L74:
	;
	v331 = base.B2i32(l3 != int32(18519724))
	goto L76
L75:
	;
	v331 = v320
	goto L76
L76:
	;
	if v331 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 108, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 52, 4)))
	v337 = m.T0[v336].(func(*base.Module, int32, int32) int32)(m, l3, int32(1))
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L12
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 108, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 52, 4)))
	v344 = m.T0[v343].(func(*base.Module, int32, int32) int32)(m, v30, int32(1))
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L12
	} else {
		goto L81
	}
L80:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 1, 2))) = uint16(v337)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v383 = v340
	goto L73
L81:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 1, 2))) = uint16(v344)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 28, 4)))
	v350 = m.T0[v349].(func(*base.Module, int32) int32)(m, v347)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L12
	} else {
		goto L83
	}
L82:
	;
	v368 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 4))))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v366)), 0, 4)))
	v372 = base.I32_div_u_s(v369, v371)
	v374 = v368 * base.I64_extend_i32_u(v372)
	if base.I32_wrap_i64(int64(base.Ui64(v374)>>(uint(int64(32))%64))) != 0 {
		goto L89
	} else {
		goto L90
	}
L83:
	;
	if int32(249) <= v350 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 28, 4)))
	v358 = m.T0[v357].(func(*base.Module, int32) int32)(m, v355)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L12
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v366 = int32(88)
	goto L82
L87:
	;
	if v358 < int32(253) {
		v366 = int32(84)
		goto L82
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	v379 = int32(-1)
	goto L91
L90:
	;
	v379 = base.I32_wrap_i64(v374)
	goto L91
L91:
	;
	v383 = v379
	goto L73
L92:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 7, 1))) = uint8(v388)
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 2))) = uint16(v391)
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 1))))
	v394 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 11, 2))) = uint16(v394)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 10, 1))) = uint8(v393)
	v409 = v325 + int32(13)
	goto L6
L93:
	;
	v793 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786+v787)), 0, 1))) = uint8(v793)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 4, 4))) = v787
	if v441 != 0 {
		goto L192
	} else {
		goto L193
	}
L94:
	;
	v781 = F_alloc_root(m, v431, v774+int32(1))
	mBase = m.M
	v782 = m.ExcPending
	if v782 != 0 {
		goto L12
	} else {
		goto L189
	}
L95:
	;
	v731 = int32(0)
	v733 = v17 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733)), 0, 4))) = v731
	if v440 == v441 {
		v759 = v731
		goto L177
	} else {
		goto L178
	}
L96:
	;
	v713 = F_alloc_root(m, v431, v706+int32(1))
	mBase = m.M
	v714 = m.ExcPending
	if v714 != 0 {
		goto L12
	} else {
		goto L171
	}
L97:
	;
	v655 = int32(0)
	v657 = v17 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 4))) = v655
	if v440 == v441 {
		v683 = v655
		goto L159
	} else {
		goto L160
	}
L98:
	;
	v639 = F_alloc_root(m, v431, v633+int32(1))
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L12
	} else {
		goto L153
	}
L99:
	;
	v584 = int32(0)
	v586 = v17 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4))) = v584
	if v440 == v441 {
		v612 = v584
		goto L141
	} else {
		goto L142
	}
L100:
	;
	v567 = F_alloc_root(m, v431, v561+int32(1))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L12
	} else {
		goto L135
	}
L101:
	;
	v510 = int32(0)
	v512 = v17 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = v510
	if v440 == v441 {
		v538 = v510
		goto L123
	} else {
		goto L124
	}
L102:
	;
	v495 = F_alloc_root(m, v431, v437+int32(1))
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L12
	} else {
		goto L117
	}
L103:
	;
	v444 = int32(0)
	v446 = v17 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4))) = v444
	if v440 == v441 {
		v472 = v444
		goto L105
	} else {
		goto L106
	}
L104:
	;
	if v472 == int32(0) {
		goto L102
	} else {
		goto L114
	}
L105:
	;
	goto L104
L106:
	;
	if v441 == int32(0) {
		v472 = v444
		goto L105
	} else {
		goto L107
	}
L107:
	;
	if v441 == int32(18519724) {
		v472 = v444
		goto L105
	} else {
		goto L108
	}
L108:
	;
	v455 = int32(16)
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+v455)), 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v455)), 0, 4)))
	if v457 == v460 {
		v472 = v444
		goto L105
	} else {
		goto L109
	}
L109:
	;
	if v440 == int32(18519724) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 84, 4)))
	v465 = base.I32_rem_u_s(v444, v464)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4))) = v465
	if v465 == int32(0) {
		v472 = v444
		goto L105
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v472 = int32(1)
	goto L105
L113:
	;
	goto L112
L114:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 88, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 84, 4)))
	v478 = base.I32_div_u_s(v475*v437, v477)
	v480 = v478 + int32(1)
	v481 = F_alloc_root(m, v431, v480)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L12
	} else {
		goto L115
	}
L115:
	;
	v485 = F_my_convert(m, v481, v480, v441, v438, v437, v440, v17+int32(8))
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L12
	} else {
		goto L116
	}
L116:
	;
	v488 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485+v481)), 0, 1))) = uint8(v488)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4))) = v481
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v506 = v491
	v508 = v492
	goto L101
L117:
	;
	if v437 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	base.MemoryCopy(m, v495, v438, v437)
	goto L120
L119:
	;
	goto L120
L120:
	;
	v499 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+v495)), 0, 1))) = uint8(v499)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4))) = v495
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v441 == v499 {
		v561 = v502
		v563 = v503
		goto L100
	} else {
		goto L121
	}
L121:
	;
	v506 = v502
	v508 = v503
	goto L101
L122:
	;
	if v538 == int32(0) {
		v561 = v506
		v563 = v508
		goto L100
	} else {
		goto L132
	}
L123:
	;
	goto L122
L124:
	;
	if v441 == int32(0) {
		v538 = v510
		goto L123
	} else {
		goto L125
	}
L125:
	;
	if v441 == int32(18519724) {
		v538 = v510
		goto L123
	} else {
		goto L126
	}
L126:
	;
	v521 = int32(16)
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+v521)), 0, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v521)), 0, 4)))
	if v523 == v526 {
		v538 = v510
		goto L123
	} else {
		goto L127
	}
L127:
	;
	if v440 == int32(18519724) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 84, 4)))
	v531 = base.I32_rem_u_s(v510, v530)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = v531
	if v531 == int32(0) {
		v538 = v510
		goto L123
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v538 = int32(1)
	goto L123
L131:
	;
	goto L130
L132:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 88, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 84, 4)))
	v544 = base.I32_div_u_s(v541*v506, v543)
	v546 = v544 + int32(1)
	v547 = F_alloc_root(m, v431, v546)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L12
	} else {
		goto L133
	}
L133:
	;
	v551 = F_my_convert(m, v547, v546, v441, v508, v506, v440, v17+int32(8))
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L12
	} else {
		goto L134
	}
L134:
	;
	v554 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v547)), 0, 1))) = uint8(v554)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 8, 4))) = v547
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v580 = v559
	v582 = v560
	v583 = v436 + int32(8)
	goto L99
L135:
	;
	if v561 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	base.MemoryCopy(m, v567, v563, v561)
	goto L138
L137:
	;
	goto L138
L138:
	;
	v571 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561+v567)), 0, 1))) = uint8(v571)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 8, 4))) = v567
	v575 = v436 + int32(8)
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	if v441 == v571 {
		v633 = v576
		v635 = v577
		v636 = v575
		goto L98
	} else {
		goto L139
	}
L139:
	;
	v580 = v576
	v582 = v577
	v583 = v575
	goto L99
L140:
	;
	if v612 == int32(0) {
		v633 = v580
		v635 = v582
		v636 = v583
		goto L98
	} else {
		goto L150
	}
L141:
	;
	goto L140
L142:
	;
	if v441 == int32(0) {
		v612 = v584
		goto L141
	} else {
		goto L143
	}
L143:
	;
	if v441 == int32(18519724) {
		v612 = v584
		goto L141
	} else {
		goto L144
	}
L144:
	;
	v595 = int32(16)
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+v595)), 0, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v595)), 0, 4)))
	if v597 == v600 {
		v612 = v584
		goto L141
	} else {
		goto L145
	}
L145:
	;
	if v440 == int32(18519724) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 84, 4)))
	v605 = base.I32_rem_u_s(v584, v604)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4))) = v605
	if v605 == int32(0) {
		v612 = v584
		goto L141
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v612 = int32(1)
	goto L141
L149:
	;
	goto L148
L150:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 88, 4)))
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 84, 4)))
	v618 = base.I32_div_u_s(v615*v580, v617)
	v620 = v618 + int32(1)
	v621 = F_alloc_root(m, v431, v620)
	mBase = m.M
	v622 = m.ExcPending
	if v622 != 0 {
		goto L12
	} else {
		goto L151
	}
L151:
	;
	v625 = F_my_convert(m, v621, v620, v441, v582, v580, v440, v17+int32(8))
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L12
	} else {
		goto L152
	}
L152:
	;
	v628 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625+v621)), 0, 1))) = uint8(v628)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4))) = v621
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v650 = v631
	v652 = v632
	v654 = v583
	goto L97
L153:
	;
	if v633 != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	base.MemoryCopy(m, v639, v635, v633)
	goto L156
L155:
	;
	goto L156
L156:
	;
	v643 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633+v639)), 0, 1))) = uint8(v643)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4))) = v639
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	if v441 == v643 {
		v706 = v646
		v708 = v647
		v710 = v636
		goto L96
	} else {
		goto L157
	}
L157:
	;
	v650 = v646
	v652 = v647
	v654 = v636
	goto L97
L158:
	;
	if v683 == int32(0) {
		v706 = v650
		v708 = v652
		v710 = v654
		goto L96
	} else {
		goto L168
	}
L159:
	;
	goto L158
L160:
	;
	if v441 == int32(0) {
		v683 = v655
		goto L159
	} else {
		goto L161
	}
L161:
	;
	if v441 == int32(18519724) {
		v683 = v655
		goto L159
	} else {
		goto L162
	}
L162:
	;
	v666 = int32(16)
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+v666)), 0, 4)))
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v666)), 0, 4)))
	if v668 == v671 {
		v683 = v655
		goto L159
	} else {
		goto L163
	}
L163:
	;
	if v440 == int32(18519724) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 84, 4)))
	v676 = base.I32_rem_u_s(v655, v675)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 4))) = v676
	if v676 == int32(0) {
		v683 = v655
		goto L159
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v683 = int32(1)
	goto L159
L167:
	;
	goto L166
L168:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 88, 4)))
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 84, 4)))
	v689 = base.I32_div_u_s(v686*v650, v688)
	v691 = v689 + int32(1)
	v692 = F_alloc_root(m, v431, v691)
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L12
	} else {
		goto L169
	}
L169:
	;
	v696 = F_my_convert(m, v692, v691, v441, v652, v650, v440, v17+int32(8))
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L12
	} else {
		goto L170
	}
L170:
	;
	v699 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696+v692)), 0, 1))) = uint8(v699)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4))) = v692
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	v726 = v704
	v728 = v705
	v729 = v436 + int32(12)
	v730 = v654
	goto L95
L171:
	;
	if v706 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	base.MemoryCopy(m, v713, v708, v706)
	goto L174
L173:
	;
	goto L174
L174:
	;
	v717 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+v713)), 0, 1))) = uint8(v717)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4))) = v713
	v721 = v436 + int32(12)
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	if v441 == v717 {
		v774 = v722
		v776 = v723
		v777 = v721
		v778 = v710
		goto L94
	} else {
		goto L175
	}
L175:
	;
	v726 = v722
	v728 = v723
	v729 = v721
	v730 = v710
	goto L95
L176:
	;
	if v759 == int32(0) {
		v774 = v726
		v776 = v728
		v777 = v729
		v778 = v730
		goto L94
	} else {
		goto L186
	}
L177:
	;
	goto L176
L178:
	;
	if v441 == int32(0) {
		v759 = v731
		goto L177
	} else {
		goto L179
	}
L179:
	;
	if v441 == int32(18519724) {
		v759 = v731
		goto L177
	} else {
		goto L180
	}
L180:
	;
	v742 = int32(16)
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+v742)), 0, 4)))
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v742)), 0, 4)))
	if v744 == v747 {
		v759 = v731
		goto L177
	} else {
		goto L181
	}
L181:
	;
	if v440 == int32(18519724) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 84, 4)))
	v752 = base.I32_rem_u_s(v731, v751)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733)), 0, 4))) = v752
	if v752 == int32(0) {
		v759 = v731
		goto L177
	} else {
		goto L185
	}
L183:
	;
	goto L184
L184:
	;
	v759 = int32(1)
	goto L177
L185:
	;
	goto L184
L186:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 88, 4)))
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 84, 4)))
	v765 = base.I32_div_u_s(v762*v726, v764)
	v767 = v765 + int32(1)
	v768 = F_alloc_root(m, v431, v767)
	mBase = m.M
	v769 = m.ExcPending
	if v769 != 0 {
		goto L12
	} else {
		goto L187
	}
L187:
	;
	v772 = F_my_convert(m, v768, v767, v441, v728, v726, v440, v17+int32(8))
	mBase = m.M
	v773 = m.ExcPending
	if v773 != 0 {
		goto L12
	} else {
		goto L188
	}
L188:
	;
	v786 = v772
	v787 = v768
	v789 = v729
	v790 = v730
	goto L93
L189:
	;
	if v774 == int32(0) {
		v786 = v774
		v787 = v781
		v789 = v777
		v790 = v778
		goto L93
	} else {
		goto L190
	}
L190:
	;
	base.MemoryCopy(m, v781, v776, v774)
	v786 = v774
	v787 = v781
	v789 = v777
	v790 = v778
	goto L93
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 28, 4))) = v851
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 0, 4)))
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 40, 4)))
	v856 = m.T0[v855].(func(*base.Module, int32) int32)(m, v853)
	mBase = m.M
	v857 = m.ExcPending
	if v857 != 0 {
		goto L12
	} else {
		goto L210
	}
L192:
	;
	v799 = base.B2i32(l3 != int32(18519724))
	goto L194
L193:
	;
	v799 = v793
	goto L194
L194:
	;
	if v799 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 108, 4)))
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 52, 4)))
	v805 = m.T0[v804].(func(*base.Module, int32, int32) int32)(m, l3, int32(1))
	mBase = m.M
	v806 = m.ExcPending
	if v806 != 0 {
		goto L12
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 108, 4)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 52, 4)))
	v812 = m.T0[v811].(func(*base.Module, int32, int32) int32)(m, v441, int32(1))
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L12
	} else {
		goto L199
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 72, 4))) = v805
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v851 = v808
	goto L191
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 72, 4))) = v812
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 4)))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 28, 4)))
	v818 = m.T0[v817].(func(*base.Module, int32) int32)(m, v815)
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L12
	} else {
		goto L201
	}
L200:
	;
	v836 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 88, 4))))
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v833)), 0, 4)))
	v840 = base.I32_div_u_s(v837, v839)
	v842 = v836 * base.I64_extend_i32_u(v840)
	if base.I32_wrap_i64(int64(base.Ui64(v842)>>(uint(int64(32))%64))) != 0 {
		goto L207
	} else {
		goto L208
	}
L201:
	;
	if int32(249) <= v818 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 0, 4)))
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 28, 4)))
	v826 = m.T0[v825].(func(*base.Module, int32) int32)(m, v823)
	mBase = m.M
	v827 = m.ExcPending
	if v827 != 0 {
		goto L12
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v833 = int32(88)
	goto L200
L205:
	;
	if v826 < int32(253) {
		v833 = int32(84)
		goto L200
	} else {
		goto L206
	}
L206:
	;
	goto L204
L207:
	;
	v847 = int32(-1)
	goto L209
L208:
	;
	v847 = base.I32_wrap_i64(v842)
	goto L209
L209:
	;
	v851 = v847
	goto L191
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 76, 4))) = v856
	v859 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 64, 4))) = v859
	v861 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 68, 4))) = v861
	v863 = int32(1)
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4)))
	if v864 == int32(0) {
		v1035 = v863
		goto L1
	} else {
		goto L211
	}
L211:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 4)))
	if v867 == int32(0) {
		v1035 = v863
		goto L1
	} else {
		goto L212
	}
L212:
	;
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	if v870 == int32(0) {
		v1035 = v863
		goto L1
	} else {
		goto L213
	}
L213:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 4)))
	if v873 == int32(0) {
		v1035 = v863
		goto L1
	} else {
		goto L214
	}
L214:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 4, 4)))
	if v876 == int32(0) {
		v1035 = v863
		goto L1
	} else {
		goto L215
	}
L215:
	;
	v879 = F_strlen(m, v864)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 52, 4))) = v879
	v881 = F_strlen(m, v867)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 44, 4))) = v881
	v883 = F_strlen(m, v870)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 36, 4))) = v883
	v885 = F_strlen(m, v876)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 40, 4))) = v885
	v887 = F_strlen(m, v873)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 48, 4))) = v887
	if v441 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L216:
	;
	v951 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949+v947)), 0, 1))) = uint8(v951)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 56, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 20, 4))) = v947
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v956|v957 != 0 {
		goto L235
	} else {
		goto L236
	}
L217:
	;
	v938 = F_alloc_root(m, v431, int32(4))
	mBase = m.M
	v939 = m.ExcPending
	if v939 != 0 {
		goto L12
	} else {
		goto L232
	}
L218:
	;
	v891 = int32(0)
	v893 = v17 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 0, 4))) = v891
	if v440 == v441 {
		v919 = v891
		goto L220
	} else {
		goto L221
	}
L219:
	;
	if v919 == int32(0) {
		goto L217
	} else {
		goto L229
	}
L220:
	;
	goto L219
L221:
	;
	if v441 == int32(0) {
		v919 = v891
		goto L220
	} else {
		goto L222
	}
L222:
	;
	if v441 == int32(18519724) {
		v919 = v891
		goto L220
	} else {
		goto L223
	}
L223:
	;
	v902 = int32(16)
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+v902)), 0, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v902)), 0, 4)))
	if v904 == v907 {
		v919 = v891
		goto L220
	} else {
		goto L224
	}
L224:
	;
	if v440 == int32(18519724) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 84, 4)))
	v912 = base.I32_rem_u_s(v891, v911)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 0, 4))) = v912
	if v912 == int32(0) {
		v919 = v891
		goto L220
	} else {
		goto L228
	}
L226:
	;
	goto L227
L227:
	;
	v919 = int32(1)
	goto L220
L228:
	;
	goto L227
L229:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 88, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 84, 4)))
	v926 = base.I32_div_u_s(v922*int32(3), v925)
	v928 = v926 + int32(1)
	v929 = F_alloc_root(m, v431, v928)
	mBase = m.M
	v930 = m.ExcPending
	if v930 != 0 {
		goto L12
	} else {
		goto L230
	}
L230:
	;
	v935 = F_my_convert(m, v929, v928, v441, int32(8609833), int32(3), v440, v17+int32(8))
	mBase = m.M
	v936 = m.ExcPending
	if v936 != 0 {
		goto L12
	} else {
		goto L231
	}
L231:
	;
	v947 = v929
	v949 = v935
	goto L216
L232:
	;
	v941 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8609835, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 2, 1))) = uint8(v941)
	v944 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8609833, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 0, 2))) = uint16(v944)
	v947 = v938
	v949 = int32(3)
	goto L216
L233:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 76, 4)))
	if base.B2i32(v1013 <= int32(9))&base.B2i32(v1013 != int32(7)) != 0 {
		goto L259
	} else {
		goto L260
	}
L234:
	;
	if v960 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L235:
	;
	goto L238
L236:
	;
	goto L237
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 80, 4))) = int32(0)
	goto L233
L238:
	;
	v960 = F_alloc_root(m, v431, int32(16))
	mBase = m.M
	v961 = m.ExcPending
	if v961 != 0 {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v967 = m.ExcPending
	if v967 != 0 {
		goto L12
	} else {
		goto L242
	}
L241:
	;
	goto L234
L242:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 80, 4))) = int32(0)
	goto L233
L244:
	;
	goto L245
L245:
	;
	v974, v974__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v960, int32(0), v974, v974__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 80, 4))) = v960
	v979 = l2 + int32(4)
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 0, 4)))
	if v980 != 0 {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 4, 4))) = v990
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 0, 4))) = v991
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 8, 4)))
	if v994 != 0 {
		goto L253
	} else {
		goto L254
	}
L247:
	;
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 4, 4)))
	v982 = F_strmake_root(m, v431, v980, v981)
	mBase = m.M
	v983 = m.ExcPending
	if v983 != 0 {
		goto L12
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 4)))
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784348, 0, 4)))
	v990 = v989
	v991 = v987
	goto L246
L250:
	;
	if v982 != 0 {
		v990 = v981
		v991 = v982
		goto L246
	} else {
		goto L251
	}
L251:
	;
	goto L249
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 12, 4))) = v1004
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 8, 4))) = v1005
	goto L233
L253:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 12, 4)))
	v996 = F_strmake_root(m, v431, v994, v995)
	mBase = m.M
	v997 = m.ExcPending
	if v997 != 0 {
		goto L12
	} else {
		goto L256
	}
L254:
	;
	goto L255
L255:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 4)))
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784348, 0, 4)))
	v1004 = v1003
	v1005 = v1001
	goto L252
L256:
	;
	if v996 != 0 {
		v1004 = v995
		v1005 = v996
		goto L252
	} else {
		goto L257
	}
L257:
	;
	goto L255
L258:
	;
	v1027 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 24, 4))) = v1027
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 32, 4))) = v1027
	v1035 = v1027
	goto L1
L259:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 64, 4))) = v1023 | int32(32768)
	goto L258
L260:
	;
	if v1013 == int32(246) {
		goto L259
	} else {
		goto L261
	}
L261:
	;
	if v1013 != int32(13) {
		goto L258
	} else {
		goto L262
	}
L262:
	;
	goto L259
}
func F__ZN13Protocol_text36store_field_metadata_for_list_fieldsEPK3THDP5FieldPK10TABLE_LISTj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	v9 = m.G0
	v11 = v9 - int32(80)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 244, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 236, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l2)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v16
			v21, v21__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v11, int32(12), v21, v21__h)
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 380, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 8))) = v24
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 388, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 8))) = v26
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 8))) = v26
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 8))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 8))) = v29
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 484, 4)))
			if v38 != 0 {
				v39 = v34 & int32(-2)
			} else {
				v39 = v34
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v39
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 304, 4)))
			v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 2))) = uint16(v43)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 56, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v16)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					if v48 != int32(1) {
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 456, 4)))
						v115 = m.T0[v114].(func(*base.Module, int32) int32)(m, l2)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							return int32(0)
						} else {
							v117 = F__ZN13Protocol_text20store_field_metadataEPK3THDRK10Send_fieldPK15charset_info_stj(m, l0, l1, v11+int32(8), v115, l4)
							mBase = m.M
							v118 = m.ExcPending
							if v118 != 0 {
								return int32(0)
							} else {
								m.G0 = v11 + int32(80)
								return v117
							}
						}
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4)))
						v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v16)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							if v54 != int32(4) {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
								v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v16)
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									return int32(0)
								} else {
									if v60 != int32(5) {
									} else {
										if base.Ui32(int32(31)) < base.Ui32(v43) {
											v68 = int32(31)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 2))) = uint16(v68)
										} else {
										}
									}
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 456, 4)))
									v115 = m.T0[v114].(func(*base.Module, int32) int32)(m, l2)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
										return int32(0)
									} else {
										v117 = F__ZN13Protocol_text20store_field_metadataEPK3THDRK10Send_fieldPK15charset_info_stj(m, l0, l1, v11+int32(8), v115, l4)
										mBase = m.M
										v118 = m.ExcPending
										if v118 != 0 {
											return int32(0)
										} else {
											m.G0 = v11 + int32(80)
											return v117
										}
									}
								}
							} else {
								if base.Ui32(v43) < base.Ui32(int32(32)) {
								} else {
									v68 = int32(31)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 2))) = uint16(v68)
								}
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 456, 4)))
								v115 = m.T0[v114].(func(*base.Module, int32) int32)(m, l2)
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
									return int32(0)
								} else {
									v117 = F__ZN13Protocol_text20store_field_metadataEPK3THDRK10Send_fieldPK15charset_info_stj(m, l0, l1, v11+int32(8), v115, l4)
									mBase = m.M
									v118 = m.ExcPending
									if v118 != 0 {
										return int32(0)
									} else {
										m.G0 = v11 + int32(80)
										return v117
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v71 = v11 + int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(18767672)
		v74, v74__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v71, int32(4), v74, v74__h)
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 360, 4)))
		m.T0[v78].(func(*base.Module, int32, int32))(m, l2, v71)
		mBase = m.M
		v80 = m.ExcPending
		if v80 != 0 {
			return int32(0)
		} else {
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 56, 4)))
			v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, v81)
			mBase = m.M
			v85 = m.ExcPending
			if v85 != 0 {
				return int32(0)
			} else {
				if v84 != int32(1) {
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 456, 4)))
					v115 = m.T0[v114].(func(*base.Module, int32) int32)(m, l2)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
						return int32(0)
					} else {
						v117 = F__ZN13Protocol_text20store_field_metadataEPK3THDRK10Send_fieldPK15charset_info_stj(m, l0, l1, v11+int32(8), v115, l4)
						mBase = m.M
						v118 = m.ExcPending
						if v118 != 0 {
							return int32(0)
						} else {
							m.G0 = v11 + int32(80)
							return v117
						}
					}
				} else {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 28, 4)))
					v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v88)
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						if v91 != int32(4) {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 28, 4)))
							v98 = m.T0[v97].(func(*base.Module, int32) int32)(m, v95)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return int32(0)
							} else {
								if v98 != int32(5) {
								} else {
									v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 68, 2))))
									if base.Ui32(v103) < base.Ui32(int32(32)) {
									} else {
										v106 = int32(31)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 68, 2))) = uint16(v106)
									}
								}
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 456, 4)))
								v115 = m.T0[v114].(func(*base.Module, int32) int32)(m, l2)
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
									return int32(0)
								} else {
									v117 = F__ZN13Protocol_text20store_field_metadataEPK3THDRK10Send_fieldPK15charset_info_stj(m, l0, l1, v11+int32(8), v115, l4)
									mBase = m.M
									v118 = m.ExcPending
									if v118 != 0 {
										return int32(0)
									} else {
										m.G0 = v11 + int32(80)
										return v117
									}
								}
							}
						} else {
							v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 68, 2))))
							if base.Ui32(v103) < base.Ui32(int32(32)) {
							} else {
								v106 = int32(31)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 68, 2))) = uint16(v106)
							}
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 456, 4)))
							v115 = m.T0[v114].(func(*base.Module, int32) int32)(m, l2)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
								return int32(0)
							} else {
								v117 = F__ZN13Protocol_text20store_field_metadataEPK3THDRK10Send_fieldPK15charset_info_stj(m, l0, l1, v11+int32(8), v115, l4)
								mBase = m.M
								v118 = m.ExcPending
								if v118 != 0 {
									return int32(0)
								} else {
									m.G0 = v11 + int32(80)
									return v117
								}
							}
						}
					}
				}
			}
		}
	}
}
