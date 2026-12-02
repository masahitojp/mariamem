package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Field_datetime04sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v3
	v21 = base.I64_div_s(v13, int64(1000000))
	v22 = base.I32_wrap_i64(v21)
	v23 = int32(10000)
	v24 = base.I32_div_u_s(v22, v23)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v24
	v26 = int32(100)
	v27 = base.I32_div_u_s(v22, v26)
	v29 = base.I32_rem_u_s(v27, v26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v29
	v34 = base.I32_wrap_i64(v13 + v21*int64(4293967296))
	v36 = base.I32_div_u_s(v34, v23)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v22 - v27*v26
	v43 = base.I32_div_u_s(v34, v26)
	v45 = base.I32_rem_u_s(v43, v26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v34 - v43*v26
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 96, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, l1, v10+int32(12), v3)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		return int32(0)
	} else {
		m.G0 = v10 + int32(48)
		return v56
	}
}
func F__ZN15Field_datetimef5resetEv(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v35 int32
	_ = v35
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	v2 = int64(0)
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v6 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v2)
	v12 = base.I32_wrap_i64(v2)
	__sv5, __sv5__h = base.Simd_p_i8x16_splat(v12)
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(1), int32(base.Ui32(v12)>>(uint(int32(24))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v12)>>(uint(int32(16))%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), int32(base.Ui32(v12)>>(uint(int32(8))%32)))
	__sv1, __sv1__h = base.Simd_p_v128_xor(__sv2, __sv2__h, 0x80, 0x0)
	base.Simd_p_v128_store32_lane(m, v3, v6, v6, __sv1, __sv1__h)
	if base.Ui32(int32(6)) < base.Ui32(v4) {
	} else {
		v35 = int32(1) << (uint(v4) % 32)
		if v35&int32(6) == int32(0) {
			if v35&int32(24) != 0 {
				v69 = base.I64_rem_s(v2, int64(16777216))
				v72 = base.I32_div_s(base.I32_wrap_i64(v69), int32(100))
				v73 = int32(8)
				v79 = v72<<(uint(v73)%32) | int32(base.Ui32(v72&int32(65280))>>(uint(v73)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 5, 2))) = uint16(v79)
			} else {
				if int32(1)<<(uint(v4)%32)&int32(96) == int32(0) {
				} else {
					v49 = base.I64_rem_s(v2, int64(16777216))
					v51 = int64(base.Ui64(v49) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 5, 1))) = uint8(v51)
					v53 = base.I32_wrap_i64(v49)
					v54 = int32(8)
					v60 = v53<<(uint(v54)%32) | int32(base.Ui32(v53&int32(65280))>>(uint(v54)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 6, 2))) = uint16(v60)
				}
			}
		} else {
			v63 = base.I64_rem_s(v2, int64(16777216))
			v66 = base.I32_div_s(base.I32_wrap_i64(v63), int32(10000))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 5, 1))) = uint8(v66)
		}
	}
	return int32(0)
}
func F__ZN15Field_varstring13hash_not_nullEP6Hasher(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v5 == int32(1) {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		v10 = v8
	} else {
		v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))))
		v10 = v9
	}
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 444, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
		m.T0[v19].(func(*base.Module, int32, int32, int32, int32))(m, l1, v13, v15+v16, v10)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN15field_ulonglong12get_opt_typeEP6Stringy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	v6 = m.G0
	v8 = v6 - int32(848)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
	if base.Ui64(v10) <= base.Ui64(int64(255)) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v13
		v19 = F_snprintf(m, v8+int32(80), int32(766), int32(8792827), v8)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v68 = v8 + int32(80)
			v71 = F_strlen(m, v68)
			mBase = m.M
			v72 = F__ZN6String6appendEPKcm(m, l1, v68, v71)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return
			} else {
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 4)))
				v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					return
				} else {
					if v77 != 0 {
						m.G0 = v8 + int32(848)
						return
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if v79 == int32(1) {
							m.G0 = v8 + int32(848)
							return
						} else {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 152, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 138, 1))))
							if v84 != int32(1) {
								m.G0 = v8 + int32(848)
								return
							} else {
								v89 = F__ZN6String6appendEPKcm(m, l1, int32(8760993), int32(9))
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									return
								} else {
									m.G0 = v8 + int32(848)
									return
								}
							}
						}
					}
				}
			}
		}
	} else {
		if base.Ui64(v10) <= base.Ui64(int64(65535)) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v23
			v31 = F_snprintf(m, v8+int32(80), int32(766), int32(8792871), v8+int32(16))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return
			} else {
				v68 = v8 + int32(80)
				v71 = F_strlen(m, v68)
				mBase = m.M
				v72 = F__ZN6String6appendEPKcm(m, l1, v68, v71)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 4)))
					v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						return
					} else {
						if v77 != 0 {
							m.G0 = v8 + int32(848)
							return
						} else {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v79 == int32(1) {
								m.G0 = v8 + int32(848)
								return
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 152, 4)))
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 138, 1))))
								if v84 != int32(1) {
									m.G0 = v8 + int32(848)
									return
								} else {
									v89 = F__ZN6String6appendEPKcm(m, l1, int32(8760993), int32(9))
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										return
									} else {
										m.G0 = v8 + int32(848)
										return
									}
								}
							}
						}
					}
				}
			}
		} else {
			if base.Ui64(v10) <= base.Ui64(int64(16777215)) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v35
				v43 = F_snprintf(m, v8+int32(80), int32(766), int32(8792848), v8+int32(32))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return
				} else {
					v68 = v8 + int32(80)
					v71 = F_strlen(m, v68)
					mBase = m.M
					v72 = F__ZN6String6appendEPKcm(m, l1, v68, v71)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 4)))
						v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return
						} else {
							if v77 != 0 {
								m.G0 = v8 + int32(848)
								return
							} else {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								if v79 == int32(1) {
									m.G0 = v8 + int32(848)
									return
								} else {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 152, 4)))
									v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 138, 1))))
									if v84 != int32(1) {
										m.G0 = v8 + int32(848)
										return
									} else {
										v89 = F__ZN6String6appendEPKcm(m, l1, int32(8760993), int32(9))
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return
										} else {
											m.G0 = v8 + int32(848)
											return
										}
									}
								}
							}
						}
					}
				}
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				if base.Ui64(v10) <= base.Ui64(int64(4294967295)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = v45
					v55 = F_snprintf(m, v8+int32(80), int32(766), int32(8792896), v8+int32(48))
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return
					} else {
						v68 = v8 + int32(80)
						v71 = F_strlen(m, v68)
						mBase = m.M
						v72 = F__ZN6String6appendEPKcm(m, l1, v68, v71)
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 4)))
							v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return
							} else {
								if v77 != 0 {
									m.G0 = v8 + int32(848)
									return
								} else {
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									if v79 == int32(1) {
										m.G0 = v8 + int32(848)
										return
									} else {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 152, 4)))
										v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 138, 1))))
										if v84 != int32(1) {
											m.G0 = v8 + int32(848)
											return
										} else {
											v89 = F__ZN6String6appendEPKcm(m, l1, int32(8760993), int32(9))
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return
											} else {
												m.G0 = v8 + int32(848)
												return
											}
										}
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 4))) = v45
					v64 = F_snprintf(m, v8+int32(80), int32(766), int32(8792893), v8-int32(-64))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return
					} else {
						v68 = v8 + int32(80)
						v71 = F_strlen(m, v68)
						mBase = m.M
						v72 = F__ZN6String6appendEPKcm(m, l1, v68, v71)
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 4)))
							v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return
							} else {
								if v77 != 0 {
									m.G0 = v8 + int32(848)
									return
								} else {
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									if v79 == int32(1) {
										m.G0 = v8 + int32(848)
										return
									} else {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 152, 4)))
										v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 138, 1))))
										if v84 != int32(1) {
											m.G0 = v8 + int32(848)
											return
										} else {
											v89 = F__ZN6String6appendEPKcm(m, l1, int32(8760993), int32(9))
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return
											} else {
												m.G0 = v8 + int32(848)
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
