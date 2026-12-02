package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Item_cache_date7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v39 int32
	_ = v39
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int64
	_ = v62
	v3 = int64(0)
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v9 != 0 {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v16 != 0 {
			v62 = v3
			m.G0 = v7 + int32(80)
			return v62
		} else {
			v19 = m.G1
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458988, 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1880, 4)))
			F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v22, l0, v24|v25&int32(58720256))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int64(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
				if v31 == int32(1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(0)
					v36, v36__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v7, int32(56), v36, v36__h)
				} else {
				}
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v39
				v42, v42__h, v46, v46__h = base.Simd_p_fx120(m, v7)
				if v39 != 0 {
					v62 = v3
				} else {
					v50 = v7 + int32(8)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v62 = base.I64_extend_i32_u(v51 + (v52*int32(100) + v55*int32(10000)))
				}
				m.G0 = v7 + int32(80)
				return v62
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 876, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int64(0)
		} else {
			if v12 != 0 {
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v16 != 0 {
					v62 = v3
					m.G0 = v7 + int32(80)
					return v62
				} else {
					v19 = m.G1
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458988, 0, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1880, 4)))
					F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v22, l0, v24|v25&int32(58720256))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int64(0)
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
						if v31 == int32(1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(0)
							v36, v36__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v7, int32(56), v36, v36__h)
						} else {
						}
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v39
						v42, v42__h, v46, v46__h = base.Simd_p_fx120(m, v7)
						if v39 != 0 {
							v62 = v3
						} else {
							v50 = v7 + int32(8)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v62 = base.I64_extend_i32_u(v51 + (v52*int32(100) + v55*int32(10000)))
						}
						m.G0 = v7 + int32(80)
						return v62
					}
				}
			} else {
				v62 = v3
				m.G0 = v7 + int32(80)
				return v62
			}
		}
	}
}
func F__ZN15Item_cache_time10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int64
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v10 != 0 {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v19 != 0 {
			v49 = int32(1)
			m.G0 = v8 - int32(-64)
			return v49
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458972, 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458952, 0, 4)))
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
			if v27&int32(4) != 0 {
				v30 = int32(64)
			} else {
				v30 = int32(32)
			}
			v34 = base.I64_extend_i32_u(v21|v23|v30) | int64(4294967296)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v34
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v34
			F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), l1, v6+int32(-4), l0, v8)
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
				v46 = F__ZNK4Time9to_nativeEP6Nativej(m, v6+int32(-52), l2, v45)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					v49 = v46
					m.G0 = v8 - int32(-64)
					return v49
				}
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 876, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 != 0 {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v19 != 0 {
					v49 = int32(1)
					m.G0 = v8 - int32(-64)
					return v49
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458972, 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458952, 0, 4)))
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
					if v27&int32(4) != 0 {
						v30 = int32(64)
					} else {
						v30 = int32(32)
					}
					v34 = base.I64_extend_i32_u(v21|v23|v30) | int64(4294967296)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v34
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v34
					F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), l1, v6+int32(-4), l0, v8)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
						v46 = F__ZNK4Time9to_nativeEP6Nativej(m, v6+int32(-52), l2, v45)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							v49 = v46
							m.G0 = v8 - int32(-64)
							return v49
						}
					}
				}
			} else {
				v49 = int32(1)
				m.G0 = v8 - int32(-64)
				return v49
			}
		}
	}
}
func F__ZN15Item_cache_time11cache_valueEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int64
	_ = v58
	var v68 int64
	_ = v68
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v111 int64
	_ = v111
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v123 int64
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	v4 = int64(0)
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v12 != 0 {
		v13 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v13)
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16248, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 556, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458948, 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458972, 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458952, 0, 4)))
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1884, 1))))
		if v34&int32(4) != 0 {
			v37 = int32(64)
		} else {
			v37 = int32(32)
		}
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 344, 4)))
		v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, v21, v18, v10+int32(44), v25|(v27|v29)|v37)
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			if v41 != 0 {
				v123 = v4
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4)))
				if v45 == int32(2) {
					v49 = v10 + int32(44)
					v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))))
					v53 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))))
					v54 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))))
					v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))))
					v56 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))))
					v57 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))))
					v58 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))))
					v68 = int64(60)
					v76 = v52 + (v53+(v54+(v55+(v56+(v57+v58*int64(13))<<(uint(int64(5))%64))*int64(24))*v68)*v68)*int64(1000000)
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 1))))
					if v78 != 0 {
						v79 = int64(0) - v76
					} else {
						v79 = v76
					}
					v123 = v79
				} else {
					v80 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v80
					v89 = F__ZN4TimeC2EPiPK13st_mysql_timel(m, v10+int32(4), v10+int32(40), v10+int32(44), v80)
					mBase = m.M
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 32, 4)))
					if v90 != int32(2) {
						v123 = v4
					} else {
						v95 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4))))
						v96 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4))))
						v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4))))
						v98 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4))))
						v99 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4))))
						v100 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))))
						v101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))))
						v111 = int64(60)
						v119 = v95 + (v96+(v97+(v98+(v99+(v100+v101*int64(13))<<(uint(int64(5))%64))*int64(24))*v111)*v111)*int64(1000000)
						v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 28, 1))))
						if v121 != 0 {
							v122 = int64(0) - v119
						} else {
							v122 = v119
						}
						v123 = v122
					}
				}
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v123
			if v20 == int32(5) {
			} else {
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16248, 4)))
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 556, 4)))
				if v129 != int32(5) {
				} else {
					v132 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v132)
				}
			}
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v135)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v135)
			m.G0 = v10 + int32(80)
			return base.B2i32(v12 != int32(0))
		}
	} else {
		m.G0 = v10 + int32(80)
		return base.B2i32(v12 != int32(0))
	}
}
func F__ZN15Item_direct_ref7is_nullEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 348, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN15Item_direct_ref7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v5, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
		return v8
	}
}
func F__ZN15Item_direct_ref8save_valEP5Field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 184, 4)))
	m.T0[v7].(func(*base.Module, int32, int32))(m, v5, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
		return
	}
}
func F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int64
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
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
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 8))) = int64(47244640267)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 2))) = uint16(v5)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v10 + int32(-35)
	goto L2
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v163)
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))))
	if v168 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v163 = v111
	goto L1
L4:
	;
	v141 = int32(m.ExcTag)
	v142 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))))
	if v145 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L5:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v30)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v34 == int32(2) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v98 = int32(1)
	if base.Ui64(int64(2147483647)) < base.Ui64(v97) {
		v163 = v98
		goto L1
	} else {
		goto L25
	}
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 132, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int64)(m, v37)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 148, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int32) int32)(m, v37, v10+int32(-60))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L4
	} else {
		goto L12
	}
L11:
	;
	v93 = int32(0)
	v97 = v43
	goto L7
L12:
	;
	if v48 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v163 = int32(1)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 74, 1))))
	if v56 != 0 {
		v163 = int32(1)
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(16))), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484496, 0, 4)))
	if v60 == v62 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = v64
	v93 = v10 + int32(-24)
	v97 = int64(0)
	goto L7
L18:
	;
	goto L19
L19:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484568, 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v75 = v71*v72 + int32(1)
	v76 = F_alloc_root(m, v69, v75)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v76
	if v76 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v85 = F_my_convert(m, v76, v75, int32(18484480), v80, v81, v82, v10+int32(-16))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L4
	} else {
		goto L24
	}
L22:
	;
	v88 = int32(0)
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v88
	v93 = v10 + int32(-24)
	v97 = int64(0)
	goto L7
L24:
	;
	v88 = v85
	goto L23
L25:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 74, 1))))
	if v103&int32(1) != 0 {
		v163 = v98
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 148, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32) int32)(m, v106, l3)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v111 = int32(1)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 74, 1))))
	if v114 != 0 {
		v163 = v111
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 8))) = v115
	if v93 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v130 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v123 = F_dynamic_column_get_internal(m, v10+int32(-16), l2, base.I32_wrap_i64(v97), int32(0))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L4
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v128 = F_dynamic_column_get_internal(m, v10+int32(-16), l2, int32(0), v93)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L4
	} else {
		goto L34
	}
L33:
	;
	v130 = v123
	goto L29
L34:
	;
	v130 = v128
	goto L29
L35:
	;
	v163 = int32(0)
	goto L1
L36:
	;
	goto L37
L37:
	;
	F__Z28dynamic_column_error_message23enum_dyncol_func_result(m, v130)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L4
	} else {
		goto L38
	}
L38:
	;
	goto L3
L39:
	;
	v148 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(v148)
	goto L42
L40:
	;
	goto L41
L41:
	;
	{
		m.ExcTag = uint32(v141)
		m.ExcVals[0] = uint64(v142)
		m.ExcPending = 1
	}
	goto L46
L42:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	F_my_free(m, v150)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	return int32(0)
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(v171)
	goto L51
L49:
	;
	goto L50
L50:
	;
	m.G0 = v12 - int32(-64)
	return v163
L51:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	F_my_free(m, v173)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L50
L53:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L46
	} else {
		goto L55
	}
L54:
	;
	goto L52
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN15Item_dyncol_get7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v47 float64
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 float64
	_ = v51
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v284 int32
	_ = v284
	var v295 int32
	_ = v295
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v417 int64
	_ = v417
	var v420 int64
	_ = v420
	var v426 int64
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v460 int32
	_ = v460
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v502 int64
	_ = v502
	var v510 int64
	_ = v510
	var v516 int64
	_ = v516
	var v529 int64
	_ = v529
	var v538 int64
	_ = v538
	var v550 int64
	_ = v550
	var v552 int32
	_ = v552
	var v585 int64
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int64
	_ = v639
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v693 int64
	_ = v693
	var v695 int64
	_ = v695
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v741 int64
	_ = v741
	var v743 int64
	_ = v743
	var v752 int32
	_ = v752
	var v753 int64
	_ = v753
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v779 int64
	_ = v779
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v799 int32
	_ = v799
	v4 = int64(0)
	v11 = m.G0
	v13 = v11 - int32(720)
	m.G0 = v13
	v15 = m.G1
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v19 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 568, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = v13 + int32(574)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 2))) = uint16(v19)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 560, 8))) = int64(343597383680)
	goto L5
L2:
	;
	v786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 1))))
	if v786 == int32(1) {
		goto L167
	} else {
		goto L168
	}
L3:
	;
	v779 = int64(0) - v743
	goto L2
L4:
	;
	v773 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v773)
	v779 = v4
	goto L2
L5:
	;
	v34 = F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String(m, l0, v18, v13+int32(656), v13+int32(552))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v752 = int32(m.ExcTag)
	v753 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 1))))
	if v756 == int32(1) {
		goto L158
	} else {
		goto L159
	}
L8:
	;
	if v34 != 0 {
		v779 = v4
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 656, 4)))
	switch v36 - int32(1) {
	case 0:
		goto L14
	case 1:
		goto L15
	case 2:
		goto L13
	case 3:
		goto L12
	case 4:
		goto L11
	case 5, 6, 7:
		goto L10
	default:
		goto L4
	}
L10:
	;
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 692, 1))))
	v642 = base.B2i32(v640 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v642)
	v645 = v13 + int32(664)
	if v640 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L11:
	;
	v633 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	v637 = F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode(m, int32(30), v13+int32(700), v633, v13+int32(16), int32(2))
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L7
	} else {
		goto L144
	}
L12:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 664, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 668, 4)))
	v90 = v88 + v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 544, 4))) = v90
	v93 = v13 + int32(544)
	v95 = v13 + int32(548)
	v108 = m.G0
	v110 = v108 - int32(16)
	if v93 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L13:
	;
	v46 = v13 + int32(16)
	v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 664, 8)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v49)
	v51 = base.F64_nearest(v47)
	if v48 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v42 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v42)
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 664, 8)))
	v779 = v44
	goto L2
L15:
	;
	v39 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v39)
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 664, 8)))
	v779 = v41
	goto L2
L16:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if v82 == int32(1) {
		goto L32
	} else {
		goto L33
	}
L17:
	;
	if base.F64_lt(v51, float64(0)) != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	if base.F64_le(v51, float64(-9.223372036854776e+18)) != 0 {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	v54 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v54)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = int64(0)
	goto L16
L21:
	;
	goto L22
L22:
	;
	if base.F64_ge(v51, float64(1.8446744073709552e+19)) != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v60 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v60)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = int64(-1)
	goto L16
L24:
	;
	goto L25
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = base.I64_trunc_sat_f64_u(v51)
	goto L16
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = int64(-9223372036854775807 - 1)
	v71 = base.F64_lt(v51, float64(-9.223372036854776e+18))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v71)
	goto L16
L27:
	;
	goto L28
L28:
	;
	if base.F64_ge(v51, float64(9.223372036854776e+18)) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = int64(9223372036854775807)
	v78 = base.F64_gt(v51, float64(9.223372036854776e+18))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v78)
	goto L16
L30:
	;
	goto L31
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = base.I64_trunc_sat_f64_s(v51)
	goto L16
L32:
	;
	F__ZN12Value_source28Converter_double_to_longlong12push_warningEP3THDdb(m, v18, v47, v48)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L7
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
	v779 = v87
	goto L2
L35:
	;
	goto L34
L36:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 544, 4)))
	if v90 == v586 {
		goto L135
	} else {
		goto L136
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4))) = v88
	v585 = int64(0)
	goto L36
L38:
	;
	if v212&int32(255) == int32(45) {
		goto L57
	} else {
		goto L58
	}
L39:
	;
	v205 = v110 + int32(12)
	v207 = v127
	v209 = v129
	v212 = v132
	v219 = v127 + int32(65535)
	goto L38
L40:
	;
	v114 = v110 + int32(12)
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v115 == int32(0) {
		v552 = v114
		goto L37
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	if base.Ui32(v152) <= base.Ui32(v88) {
		v186 = v88
		goto L48
	} else {
		goto L49
	}
L43:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v127 = v88
	v129 = v88 + int32(65535)
	v132 = v115
	goto L44
L44:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(1)+v132&int32(255))), 0, 1))))
	if v142&int32(8) == int32(0) {
		goto L39
	} else {
		goto L46
	}
L45:
	;
	v552 = v114
	goto L37
L46:
	;
	v147 = int32(1)
	v150 = v127 + v147
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	if v151 != 0 {
		v127 = v150
		v129 = v129 + v147
		v132 = v151
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	if v186 == v152 {
		v552 = v93
		goto L37
	} else {
		goto L54
	}
L49:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v161 = v88
	goto L50
L50:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(1)+v173)), 0, 1))))
	if v175&int32(8) == int32(0) {
		v186 = v161
		goto L48
	} else {
		goto L52
	}
L51:
	;
	v186 = v152
	goto L48
L52:
	;
	v181 = v161 + int32(1)
	if v181 != v152 {
		v161 = v181
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v205 = v93
	v207 = v186
	v209 = v152
	v212 = v199
	v219 = v152
	goto L38
L55:
	;
	if v253&int32(255) == int32(48) {
		goto L70
	} else {
		goto L71
	}
L56:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
	v252 = v246
	v253 = v251
	v254 = v248
	v255 = v250
	v256 = v249
	goto L55
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(-1)
	v227 = v207 + int32(1)
	if v227 == v219 {
		v552 = v205
		goto L37
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(0)
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	if v234 != int32(43) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v246 = v227
	v248 = int32(368547758)
	v249 = int32(8)
	v250 = int32(92233720)
	goto L56
L61:
	;
	v252 = v207
	v253 = v234
	v254 = int32(737095516)
	v255 = int32(184467440)
	v256 = int32(15)
	goto L55
L62:
	;
	goto L63
L63:
	;
	v241 = v207 + int32(1)
	if v241 == v219 {
		v552 = v205
		goto L37
	} else {
		goto L64
	}
L64:
	;
	v246 = v241
	v248 = int32(737095516)
	v249 = int32(15)
	v250 = int32(184467440)
	goto L56
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(34)
	if v212&int32(255) == int32(45) {
		goto L131
	} else {
		goto L132
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v436
	v529 = base.I64_extend_i32_u(v400)*int64(10) + base.I64_extend_i32_u(v357)*int64(10000000000) + base.I64_extend_i32_u(v429)&int64(255)
	if v212&int32(255) == int32(45) {
		goto L127
	} else {
		goto L128
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v403
	v510 = base.I64_extend_i32_u(v400) + base.I64_extend_i32_u(v357)*int64(1000000000)
	if v212&int32(255) == int32(45) {
		goto L124
	} else {
		goto L125
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v483
	if v212&int32(255) == int32(45) {
		goto L121
	} else {
		goto L122
	}
L69:
	;
	if base.Ui32(v219) < base.Ui32(v306) {
		goto L81
	} else {
		goto L82
	}
L70:
	;
	v261 = int32(0)
	if v252+int32(1) == v219 {
		v482 = v261
		v483 = v209
		goto L68
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v295 = v253 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v295&int32(255)) {
		v552 = v205
		goto L37
	} else {
		goto L80
	}
L73:
	;
	v267 = v252 + int32(10)
	goto L74
L74:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267-int32(9))), 0, 1))))
	if v284 == int32(48) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v306 = v267
	v310 = v261
	v321 = v267 - int32(9)
	goto L69
L76:
	;
	if v267-int32(8) != v219 {
		v267 = v267 + int32(1)
		goto L74
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	goto L75
L79:
	;
	v482 = v261
	v483 = v209
	goto L68
L80:
	;
	v306 = v252 + int32(9)
	v310 = v295 & int32(255)
	v321 = v252 + int32(1)
	goto L69
L81:
	;
	v323 = v219
	goto L83
L82:
	;
	v323 = v306
	goto L83
L83:
	;
	if v321 != v323 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v329 = v310
	v330 = v321
	goto L87
L85:
	;
	v357 = v310
	v358 = v321
	goto L86
L86:
	;
	if v358 == v219 {
		v482 = v357
		v483 = v358
		goto L68
	} else {
		goto L91
	}
L87:
	;
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))))
	v344 = (v340 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v344) {
		v482 = v329
		v483 = v330
		goto L68
	} else {
		goto L89
	}
L88:
	;
	v357 = v349
	v358 = v351
	goto L86
L89:
	;
	v349 = v329*int32(10) + v344
	v351 = v330 + int32(1)
	if v351 != v323 {
		v329 = v349
		v330 = v351
		goto L87
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	v370 = v358 + int32(9)
	if base.Ui32(v219) < base.Ui32(v370) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v372 = v219
	goto L94
L93:
	;
	v372 = v370
	goto L94
L94:
	;
	v373 = int32(0)
	v378 = v373
	v382 = v373
	goto L97
L95:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	v429 = v427 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v429&int32(255)) {
		goto L67
	} else {
		goto L106
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v408
	v417 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v408-v358)<<(uint(int32(2))%32))), 8963936, 4))))
	v420 = base.I64_extend_i32_u(v410) + v417*base.I64_extend_i32_u(v357)
	if v212&int32(255) == int32(45) {
		goto L103
	} else {
		goto L104
	}
L97:
	;
	v390 = v378 + v358
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))))
	v395 = (v391 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v395) {
		v408 = v390
		v410 = v382
		goto L96
	} else {
		goto L99
	}
L98:
	;
	if v219 != v372 {
		goto L95
	} else {
		goto L101
	}
L99:
	;
	v400 = v382*int32(10) + v395
	v402 = v378 + int32(1)
	v403 = v358 + v402
	if v403 != v372 {
		v378 = v402
		v382 = v400
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	if v402 == int32(9) {
		goto L67
	} else {
		goto L102
	}
L102:
	;
	v408 = v403
	v410 = v400
	goto L96
L103:
	;
	v426 = int64(0) - v420
	goto L105
L104:
	;
	v426 = v420
	goto L105
L105:
	;
	v585 = v426
	goto L36
L106:
	;
	v434 = v402 + v358
	v436 = v434 + int32(1)
	if v436 == v219 {
		goto L66
	} else {
		goto L107
	}
L107:
	;
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))))
	v440 = v438 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v440&int32(255)) {
		goto L66
	} else {
		goto L108
	}
L108:
	;
	v446 = v434 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v446
	if v446 != v219 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v460 = v440 + v429*int32(10)
	if v357 != v255 {
		goto L116
	} else {
		goto L117
	}
L110:
	;
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 1))))
	if base.Ui32((v449-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L65
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	if base.Ui32(v255) < base.Ui32(v357) {
		goto L65
	} else {
		goto L115
	}
L113:
	;
	if base.Ui32(v357) <= base.Ui32(v255) {
		goto L109
	} else {
		goto L114
	}
L114:
	;
	goto L65
L115:
	;
	goto L109
L116:
	;
	v585 = base.I64_extend_i32_u(v400)*int64(100) + base.I64_extend_i32_u(v357)*int64(100000000000) + base.I64_extend_i32_u(v460)&int64(255)
	goto L36
L117:
	;
	if base.Ui32(v254) < base.Ui32(v400) {
		goto L65
	} else {
		goto L118
	}
L118:
	;
	if v400 != v254 {
		goto L116
	} else {
		goto L119
	}
L119:
	;
	if base.Ui32(v256) < base.Ui32(v460&int32(255)) {
		goto L65
	} else {
		goto L120
	}
L120:
	;
	goto L116
L121:
	;
	v502 = base.I64_extend_i32_s(int32(0) - v482)
	goto L123
L122:
	;
	v502 = base.I64_extend_i32_u(v482)
	goto L123
L123:
	;
	v585 = v502
	goto L36
L124:
	;
	v516 = int64(0) - v510
	goto L126
L125:
	;
	v516 = v510
	goto L126
L126:
	;
	v585 = v516
	goto L36
L127:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v529) {
		goto L65
	} else {
		goto L130
	}
L128:
	;
	v538 = v529
	goto L129
L129:
	;
	v585 = v538
	goto L36
L130:
	;
	v538 = int64(0) - v529
	goto L129
L131:
	;
	v550 = int64(-9223372036854775807 - 1)
	goto L133
L132:
	;
	v550 = int64(-1)
	goto L133
L133:
	;
	v585 = v550
	goto L36
L134:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(base.B2i32(int32(0) <= v622))
	v779 = v585
	goto L2
L135:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 4)))
	if v588 <= int32(0) {
		v622 = v588
		goto L134
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2516, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 3672, 4)))
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 664, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 668, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 672, 4)))
	v599 = v13 + int32(20)
	v601 = int32(512)
	base.MemoryFill(m, v599, int32(0), v601)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 540, 4))) = v597
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 536, 4))) = v596
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 532, 4))) = v595
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(16058220)
	v609 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v599, v601, v595, v596, v597)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L7
	} else {
		goto L139
	}
L138:
	;
	goto L137
L139:
	;
	v613 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	if v613 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v614 = int32(8725899)
	goto L142
L141:
	;
	v614 = int32(8725908)
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v614
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v599
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v18, int32(1), int32(1918), v594, v13)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L7
	} else {
		goto L143
	}
L143:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 4)))
	v622 = v621
	goto L134
L144:
	;
	v639 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8)))
	v779 = v639
	goto L2
L145:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 32, 4)))
	switch v649 {
	case 0:
		goto L151
	case 1:
		goto L152
	case 2:
		goto L150
	default:
		v693 = int64(0)
		goto L149
	}
L146:
	;
	goto L147
L147:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 32, 4)))
	switch v697 {
	case 0:
		goto L156
	case 1:
		goto L157
	case 2:
		goto L155
	default:
		v741 = int64(0)
		goto L154
	}
L148:
	;
	v779 = v695
	goto L2
L149:
	;
	v695 = v693
	goto L148
L150:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 20, 4)))
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 16, 4)))
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 12, 4)))
	v693 = base.I64_extend_i32_u(v683 + (v684*int32(100) + v687*int32(10000)))
	goto L149
L151:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 8, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 4, 4)))
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	v695 = base.I64_extend_i32_u(v673 + (v674*int32(100) + v677*int32(10000)))
	goto L148
L152:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 20, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 16, 4)))
	v652 = int32(100)
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 12, 4)))
	v655 = int32(10000)
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 8, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 4, 4)))
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	v695 = base.I64_extend_i32_u(v650+(v651*v652+v654*v655)) + base.I64_extend_i32_u(v660+(v661*v652+v664*v655))*int64(1000000)
	goto L148
L153:
	;
	goto L3
L154:
	;
	v743 = v741
	goto L153
L155:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 20, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 16, 4)))
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 12, 4)))
	v741 = base.I64_extend_i32_u(v731 + (v732*int32(100) + v735*int32(10000)))
	goto L154
L156:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 8, 4)))
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 4, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	v743 = base.I64_extend_i32_u(v721 + (v722*int32(100) + v725*int32(10000)))
	goto L153
L157:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 20, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 16, 4)))
	v700 = int32(100)
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 12, 4)))
	v703 = int32(10000)
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 8, 4)))
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 4, 4)))
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	v743 = base.I64_extend_i32_u(v698+(v699*v700+v702*v703)) + base.I64_extend_i32_u(v708+(v709*v700+v712*v703))*int64(1000000)
	goto L153
L158:
	;
	v759 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 1))) = uint8(v759)
	goto L161
L159:
	;
	goto L160
L160:
	;
	{
		m.ExcTag = uint32(v752)
		m.ExcVals[0] = uint64(v753)
		m.ExcPending = 1
	}
	goto L165
L161:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4)))
	F_my_free(m, v761)
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	goto L160
L163:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v771 = m.ExcPending
	if v771 != 0 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	goto L162
L165:
	;
	return int64(0)
L166:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L167:
	;
	v789 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 1))) = uint8(v789)
	goto L170
L168:
	;
	goto L169
L169:
	;
	m.G0 = v13 + int32(720)
	return v779
L170:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4)))
	F_my_free(m, v791)
	mBase = m.M
	v793 = m.ExcPending
	if v793 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	goto L169
L172:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L165
	} else {
		goto L174
	}
L173:
	;
	goto L171
L174:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN15Item_func_floor7real_opEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 float64
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 float64
	_ = v22
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) float64)(m, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return float64(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v19)
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = v13
		v22 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
		m.G0 = v7 + int32(16)
		return base.F64_floor(v22)
	}
}
func F__ZN15Item_func_match25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = int32(32)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6 | v4
	if base.Ui32(v6) < base.Ui32(v4) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(8892613)
	} else {
	}
	return int32(0)
}
func F__ZN15Item_func_match7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29, v29__h uint64
	_, _ = v29, v29__h
	v2 = int32(0)
	v3 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v2)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v7 != 0 {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v8
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v14 = v12 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v14)
	v16 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v20 != 0 {
		v29, v29__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(152), v29, v29__h)
		return
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		if v21 == int32(0) {
			v29, v29__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(152), v29, v29__h)
			return
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			m.T0[v25].(func(*base.Module, int32))(m, v21)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				v29, v29__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(152), v29, v29__h)
				return
			}
		}
	}
}
func F__ZN15Item_func_regex18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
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
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v14
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v3)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 860, 4)))
	m.T0[v23].(func(*base.Module, int32, int32))(m, v12+int32(8), l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		v31 = l0 + int32(256)
		v37 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v31, v12+int32(8), v19, int32(2), int32(23), int32(1))
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			if v37 != 0 {
				v124 = v14
				m.G0 = v12 + int32(16)
				return v124 & int32(1)
			} else {
				v44 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v31, v12+int32(8), v19, int32(2), int32(1), int32(0))
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					if v44 != 0 {
						v124 = v14
						m.G0 = v12 + int32(16)
						return v124 & int32(1)
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
						v47 = m.G1
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(372))), 0, 4)))
						v51 = F__Z24default_regex_flags_pcreP3THD(m, v50)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
							v54 = int32(18519724)
							v57 = base.B2i32(v46 == v54)
							if v46 == v54 {
								v58 = v54
							} else {
								v58 = int32(18484480)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v58
							v60 = int32(0)
							if v46 == v54 {
								v63 = v60
							} else {
								v63 = int32(655360)
							}
							if v53&int32(1040) != 0 {
								v69 = int32(0)
							} else {
								v69 = int32(8)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v51 | v63 | v69
							if v46 == v54 {
								v78 = v60
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(16))), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484496, 0, 4)))
								v78 = base.B2i32(v74 != v76)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))) = uint8(v78)
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							if v80 != 0 {
								v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
								v118 = v116 | int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v118)
								v124 = int32(0)
								m.G0 = v12 + int32(16)
								return v124 & int32(1)
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 284, 4)))
								v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v83)
								mBase = m.M
								v87 = m.ExcPending
								if v87 != 0 {
									return int32(0)
								} else {
									if v86 == int32(0) {
										v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
										v118 = v116 | int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v118)
										v124 = int32(0)
										m.G0 = v12 + int32(16)
										return v124 & int32(1)
									} else {
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 800, 4)))
										v92 = m.T0[v91].(func(*base.Module, int32) int32)(m, v83)
										mBase = m.M
										v93 = m.ExcPending
										if v93 != 0 {
											return int32(0)
										} else {
											if v92 != 0 {
												v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
												v118 = v116 | int32(1)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v118)
												v124 = int32(0)
												m.G0 = v12 + int32(16)
												return v124 & int32(1)
											} else {
												v97 = F__ZN21Regexp_processor_pcre7compileEP4Itemb(m, l0+int32(132), v83, int32(1))
												mBase = m.M
												v98 = m.ExcPending
												if v98 != 0 {
													return int32(0)
												} else {
													if v97 != 0 {
														v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
														v100 = int32(1)
														v101 = v99 | v100
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v101)
														v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 74, 1))))
														v124 = v103 ^ v100
													} else {
														v106 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))) = uint8(v106)
														v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
														v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 68, 2))))
														v112 = v108 | v109&v106
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v112)
														v124 = int32(0)
													}
													m.G0 = v12 + int32(16)
													return v124 & int32(1)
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
func F__ZN15Item_func_regexD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(16248476)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16247576)
	F__ZN21Regexp_processor_pcreD2Ev(m, l0+int32(132))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v14 == int32(1) {
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v17)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v19)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN15Item_func_rightC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v40 int32
	_ = v40
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = int32(2)
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = v8
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v10)
	v12 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v25 = v23 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v25)
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v29 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 2))) = uint16(v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16548824)
	v35, v35__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v5, int32(132), v35, v35__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 148, 2))) = uint16(v8)
	v40 = v28 | v27
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v40)
	return v5
}
func F__ZN15Item_func_round6int_opEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v45 int64
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v60 int32
	_ = v60
	var v67 int64
	_ = v67
	var v73 int64
	_ = v73
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v84 int64
	_ = v84
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int64(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int64)(m, v15)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int64(0)
		} else {
			v20 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v20)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 74, 1))))
			if v24 == v20 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
				if v28 != 0 {
					v89 = int64(0)
					return v89
				} else {
					if int64(0) <= v18 {
						return v10
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10, 1))))
						if v35 != 0 {
							return v10
						} else {
							v37 = int64(0)
							v39 = v37 - v18
							if base.Ui64(int64(19)) < base.Ui64(v39) {
								v89 = v37
								return v89
							} else {
								v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v39)<<(uint(int32(3))%32))), 18548192, 8)))
								v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
								if v47 == int32(1) {
									if v46&int32(1) != 0 {
										v52 = base.I64_rem_u_s(v10, v45)
										return v10 - v52
									} else {
										v55 = base.I64_rem_s(v10, v45)
										return v10 - v55
									}
								} else {
									v60 = int32(0)
									if base.B2i32(v46&int32(1) == v60)&base.B2i32(v10 < int64(0)) == v60 {
										v67 = base.I64_rem_u_s(v10, v45)
										if base.Ui64(int64(base.Ui64(v45)>>(uint(int64(1))%64))) <= base.Ui64(v67) {
											v73 = v45
										} else {
											v73 = int64(0)
										}
										return v10 - v67 + v73
									} else {
										v76 = int64(0)
										v78 = base.I64_rem_u_s(v76-v10, v45)
										if base.Ui64(int64(base.Ui64(v45)>>(uint(int64(1))%64))) <= base.Ui64(v78) {
											v84 = v45
										} else {
											v84 = v76
										}
										v89 = v10 + v78 - v84
										return v89
									}
								}
							}
						}
					}
				}
			} else {
				v91 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v91)
				return int64(0)
			}
		}
	}
}
func F__ZN15Item_name_const5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = F__ZN6String6appendEPKcm(m, l1, int32(8895740), int32(11))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 296, 4)))
		m.T0[v16].(func(*base.Module, int32, int32, int32))(m, v14, l1, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = int32(44)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v19)
			v24 = F__ZN6String6appendEPKcm(m, l1, v8+int32(14), int32(1))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 296, 4)))
				m.T0[v28].(func(*base.Module, int32, int32, int32))(m, v26, l1, l2)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return
				} else {
					v31 = int32(41)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v31)
					v36 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return
					} else {
						m.G0 = v8 + int32(16)
						return
					}
				}
			}
		}
	}
}
