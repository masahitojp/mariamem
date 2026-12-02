package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Item_cache_date11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v41 int32
	_ = v41
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int64
	_ = v66
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
	var v82 int64
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v9 != 0 {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v18 != 0 {
			v122 = int32(0)
			m.G0 = v7 + int32(80)
			return v122
		} else {
			v21 = m.G1
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458988, 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1880, 4)))
			F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v24, l0, v26|v27&int32(58720256))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
				if v33 == int32(1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(0)
					v38, v38__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v7, int32(56), v38, v38__h)
				} else {
				}
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v41
				v44, v44__h, v48, v48__h = base.Simd_p_fx120(m, v7)
				if v41 == int32(0) {
					v54 = v7 + int32(8)
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
					v60 = int32(100)
					v66 = base.I64_extend_i32_u(v57 + (v58+v59*v60)*v60)
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
					if int32(0) < v67 {
						v70 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4))))
						v71 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))))
						v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))))
						v73 = int64(100)
						v82 = v70 + (v71+(v72+v66*v73)*v73)*v73
					} else {
						v82 = v66
					}
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
					v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 28, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
					v90 = F_longlong2decimal(m, v82, l1)
					mBase = m.M
					if v83 != 0 {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v96 = base.I32_div_s(v92-int32(1), int32(9))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v96<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v83 * int32(1000)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v84&int32(255) != int32(0)))
					v122 = l1
				} else {
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v113 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v113
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v113)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
					v122 = v113
				}
				m.G0 = v7 + int32(80)
				return v122
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 876, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v18 != 0 {
					v122 = int32(0)
					m.G0 = v7 + int32(80)
					return v122
				} else {
					v21 = m.G1
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458988, 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1880, 4)))
					F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v24, l0, v26|v27&int32(58720256))
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
						if v33 == int32(1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(0)
							v38, v38__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v7, int32(56), v38, v38__h)
						} else {
						}
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v41
						v44, v44__h, v48, v48__h = base.Simd_p_fx120(m, v7)
						if v41 == int32(0) {
							v54 = v7 + int32(8)
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
							v60 = int32(100)
							v66 = base.I64_extend_i32_u(v57 + (v58+v59*v60)*v60)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
							if int32(0) < v67 {
								v70 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4))))
								v71 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))))
								v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))))
								v73 = int64(100)
								v82 = v70 + (v71+(v72+v66*v73)*v73)*v73
							} else {
								v82 = v66
							}
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 28, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
							v90 = F_longlong2decimal(m, v82, l1)
							mBase = m.M
							if v83 != 0 {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v96 = base.I32_div_s(v92-int32(1), int32(9))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v96<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v83 * int32(1000)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
							} else {
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v84&int32(255) != int32(0)))
							v122 = l1
						} else {
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v113 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v113
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v113)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
							v122 = v113
						}
						m.G0 = v7 + int32(80)
						return v122
					}
				}
			} else {
				v122 = int32(0)
				m.G0 = v7 + int32(80)
				return v122
			}
		}
	}
}
func F__ZN15Item_cache_time7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int64
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	v3 = int64(0)
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v10 != 0 {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v17 != 0 {
			v64 = v3
			m.G0 = v8 - int32(-64)
			return v64
		} else {
			v18 = m.G1
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(372))), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458972, 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458952, 0, 4)))
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1884, 1))))
			if v29&int32(4) != 0 {
				v32 = int32(64)
			} else {
				v32 = int32(32)
			}
			v36 = base.I64_extend_i32_u(v23|v25|v32) | int64(4294967296)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v36
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v36
			F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), v21, v6+int32(-4), l0, v8)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int64(0)
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
				if v45 != int32(2) {
					v64 = v3
				} else {
					v50 = v6 + int32(-52)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
					v60 = base.I64_extend_i32_u(v51 + (v52*int32(100) + v55*int32(10000)))
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
					if v62 != 0 {
						v63 = int64(0) - v60
					} else {
						v63 = v60
					}
					v64 = v63
				}
				m.G0 = v8 - int32(-64)
				return v64
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 876, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int64(0)
		} else {
			if v13 != 0 {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v17 != 0 {
					v64 = v3
					m.G0 = v8 - int32(-64)
					return v64
				} else {
					v18 = m.G1
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(372))), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458972, 0, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458952, 0, 4)))
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1884, 1))))
					if v29&int32(4) != 0 {
						v32 = int32(64)
					} else {
						v32 = int32(32)
					}
					v36 = base.I64_extend_i32_u(v23|v25|v32) | int64(4294967296)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v36
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v36
					F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), v21, v6+int32(-4), l0, v8)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int64(0)
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
						if v45 != int32(2) {
							v64 = v3
						} else {
							v50 = v6 + int32(-52)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
							v60 = base.I64_extend_i32_u(v51 + (v52*int32(100) + v55*int32(10000)))
							v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
							if v62 != 0 {
								v63 = int64(0) - v60
							} else {
								v63 = v60
							}
							v64 = v63
						}
						m.G0 = v8 - int32(-64)
						return v64
					}
				}
			} else {
				v64 = v3
				m.G0 = v8 - int32(-64)
				return v64
			}
		}
	}
}
func F__ZN15Item_cache_time8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int64
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v66 float64
	_ = v66
	var v68 float64
	_ = v68
	var v70 float64
	_ = v70
	v3 = float64(0)
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v10 != 0 {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v17 != 0 {
			v70 = v3
			m.G0 = v8 - int32(-64)
			return v70
		} else {
			v18 = m.G1
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(372))), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458972, 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458952, 0, 4)))
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1884, 1))))
			if v29&int32(4) != 0 {
				v32 = int32(64)
			} else {
				v32 = int32(32)
			}
			v36 = base.I64_extend_i32_u(v23|v25|v32) | int64(4294967296)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v36
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v36
			F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), v21, v6+int32(-4), l0, v8)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return float64(0)
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
				if v45 != int32(2) {
					v70 = v3
				} else {
					v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
					v50 = v6 + int32(-52)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
					v66 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v61), float64(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(v51+(v52*int32(100)+v55*int32(10000)))))
					if v48 != 0 {
						v68 = base.F64_neg(v66)
					} else {
						v68 = v66
					}
					v70 = v68
				}
				m.G0 = v8 - int32(-64)
				return v70
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 876, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return float64(0)
		} else {
			if v13 != 0 {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v17 != 0 {
					v70 = v3
					m.G0 = v8 - int32(-64)
					return v70
				} else {
					v18 = m.G1
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(372))), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458972, 0, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458952, 0, 4)))
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1884, 1))))
					if v29&int32(4) != 0 {
						v32 = int32(64)
					} else {
						v32 = int32(32)
					}
					v36 = base.I64_extend_i32_u(v23|v25|v32) | int64(4294967296)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v36
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v36
					F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), v21, v6+int32(-4), l0, v8)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return float64(0)
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
						if v45 != int32(2) {
							v70 = v3
						} else {
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
							v50 = v6 + int32(-52)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
							v66 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v61), float64(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(v51+(v52*int32(100)+v55*int32(10000)))))
							if v48 != 0 {
								v68 = base.F64_neg(v66)
							} else {
								v68 = v66
							}
							v70 = v68
						}
						m.G0 = v8 - int32(-64)
						return v70
					}
				}
			} else {
				v70 = v3
				m.G0 = v8 - int32(-64)
				return v70
			}
		}
	}
}
func F__ZN15Item_direct_ref19val_datetime_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 336, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32) int64)(m, v6, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int64(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
		return v9
	}
}
func F__ZN15Item_direct_ref8val_realEv(m *base.Module, l0 int32) float64 {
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
	var v8 float64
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
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) float64)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return float64(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
		return v8
	}
}
func F__ZN15Item_func_asciiC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v42 int64
	_ = v42
	var v47 int64
	_ = v47
	var v52 int32
	_ = v52
	v4 = int64(0)
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v6 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = v6
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = v8
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v24 = v22 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v24)
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4))) = int32(18519724)
	v36, v36__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v5, int32(132), v36, v36__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 148, 2))) = uint16(v8)
	v42 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16401412)
	v47 = v42 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v47)>>(uint(int64(32))%64))) != 0 {
		v52 = int32(-1)
	} else {
		v52 = base.I32_wrap_i64(v47)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v52
	return v5
}
func F__ZN15Item_func_crc32D0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16587816)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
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
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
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
func F__ZN15Item_func_lcaseD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16545132)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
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
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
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
func F__ZN15Item_func_matchD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16419148)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v38 == int32(1) {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					} else {
						return l0
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		}
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v38 == int32(1) {
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	}
}
func F__ZN15Item_func_minusC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v46 int32
	_ = v46
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = int32(0)
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v12)
	v14 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v7 + int32(88)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v27 = v25 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v27)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v31 = v29 | v30
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(128))), 0, 4))) = int32(18767672)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 8))) = int64(0)
	v46 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 1))) = uint8(v46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16369720)
	return v7
}
func F__ZN15Item_func_quoteD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16582200)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN15Item_func_regexD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v29 int32
	_ = v29
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(16248476)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16247576)
	F__ZN21Regexp_processor_pcreD2Ev(m, l0+int32(132))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v16 == int32(1) {
			v19 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v19)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v21)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN15Item_func_round10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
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
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v246 int32
	_ = v246
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v477 int32
	_ = v477
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v524 int32
	_ = v524
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v580 int32
	_ = v580
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v606 int32
	_ = v606
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v648 int32
	_ = v648
	var v664 int32
	_ = v664
	var v681 int32
	_ = v681
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = F__ZN4VDecC2EP4Item(m, v8+int32(-60), v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32) int64)(m, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v42 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	v36 = int64(-2147483648)
	if base.Ui64(v24) <= base.Ui64(v36) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	if v24 < int64(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10, 1))))
	if v30 != int32(1) {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v33 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	if base.Ui64(v24) < base.Ui64(v33) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L8
L10:
	;
	v35 = v24
	goto L12
L11:
	;
	v35 = v33
	goto L12
L12:
	;
	v41 = v35
	goto L3
L13:
	;
	v39 = v36
	goto L15
L14:
	;
	v39 = v24
	goto L15
L15:
	;
	v41 = v39
	goto L3
L16:
	;
	m.G0 = v10 - int32(-64)
	return v695
L17:
	;
	v695 = int32(0)
	goto L16
L18:
	;
	v691 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v691)
	goto L17
L19:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 74, 1))))
	if v47 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v48 = base.I32_wrap_i64(v41)
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v51 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v52 = int32(0)
	goto L23
L22:
	;
	v52 = int32(2)
	goto L23
L23:
	;
	v53 = int32(0)
	if v53 < v48 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v681&int32(30) != 0 {
		goto L164
	} else {
		goto L165
	}
L25:
	;
	v69 = base.I32_div_u_s(v48+int32(8), int32(9))
	v76 = v69
	goto L27
L26:
	;
	v70 = int32(0)
	v74 = base.I32_div_u_s(v70-v48, int32(9))
	v76 = v70 - v74
	goto L27
L27:
	;
	v78 = int32(0)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v78 < v79 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v82 = int32(8)
	goto L30
L29:
	;
	v82 = v78
	goto L30
L30:
	;
	v85 = base.I32_div_s(v82+v79, int32(9))
	v87 = int32(0)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v87 < v88 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v91 = int32(8)
	goto L33
L32:
	;
	v91 = v87
	goto L33
L33:
	;
	v94 = base.I32_div_s(v91+v88, int32(9))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	switch v52 {
	case 0:
		goto L35
	default:
		v106 = int32(5)
		goto L34
	case 3:
		goto L37
	case 4:
		goto L36
	}
L34:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v108 = v76 + v85
	if v95 < v108 {
		goto L44
	} else {
		goto L45
	}
L35:
	;
	v106 = int32(10)
	goto L34
L36:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 1))))
	if v103 != 0 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 1))))
	if v99 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v100 = int32(10)
	goto L40
L39:
	;
	v100 = int32(0)
	goto L40
L40:
	;
	v106 = v100
	goto L34
L41:
	;
	v104 = int32(0)
	goto L43
L42:
	;
	v104 = int32(10)
	goto L43
L43:
	;
	v106 = v104
	goto L34
L44:
	;
	v111 = v95 - v85
	v114 = v111 * int32(9)
	v115 = v111
	v116 = int32(1)
	goto L46
L45:
	;
	v114 = v48
	v115 = v76
	v116 = v53
	goto L46
L46:
	;
	if v114+v79 < int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v120 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v120
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v120)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v681 = v120
	goto L24
L48:
	;
	goto L49
L49:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	if v42 != l1 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if v115 < v94 {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	v195 = v107
	v196 = v127
	goto L52
L52:
	;
	if v94 < v115 {
		goto L68
	} else {
		goto L69
	}
L53:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v183)
	if v85 < v95 {
		goto L63
	} else {
		goto L64
	}
L54:
	;
	v130 = v94
	goto L56
L55:
	;
	v130 = v115
	goto L56
L56:
	;
	v133 = (v85 + v130) << (uint(int32(2)) % 32)
	if v133 <= int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v173 = v107
	v174 = v107
	goto L53
L58:
	;
	goto L59
L59:
	;
	v136 = int32(2)
	v149 = v85<<(uint(v136)%32) + v130<<(uint(v136)%32) + v107 - int32(4)
	v150 = v127 + v133
	goto L60
L60:
	;
	v160 = int32(4)
	v161 = v150 - v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = v162
	if base.Ui32(v127) < base.Ui32(v161) {
		v149 = v149 - v160
		v150 = v161
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v173 = v167
	v174 = v167
	goto L53
L62:
	;
	goto L61
L63:
	;
	v186 = v85
	goto L65
L64:
	;
	v186 = v95
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v186 * int32(9)
	v195 = v173
	v196 = v174
	goto L52
L66:
	;
	v681 = v664
	goto L24
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v637
	v664 = v648
	goto L66
L68:
	;
	if v95 < v108 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v222 <= v114 {
		v637 = v114
		v648 = v116
		goto L67
	} else {
		goto L75
	}
L71:
	;
	v207 = v95
	goto L73
L72:
	;
	v207 = v108
	goto L73
L73:
	;
	v211 = (v207 - (v85 + v94)) << (uint(int32(2)) % 32)
	if v211 == int32(0) {
		v637 = v114
		v648 = v116
		goto L67
	} else {
		goto L74
	}
L74:
	;
	v214 = int32(2)
	base.MemoryFill(m, v195+v85<<(uint(v214)%32)+v94<<(uint(v214)%32), int32(0), v211)
	v637 = v114
	v648 = v116
	goto L67
L75:
	;
	v224 = v115 + v85
	v228 = v224<<(uint(int32(2))%32) - int32(4)
	v229 = v195 + v228
	v231 = v115 * int32(9)
	if v231 == v114 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	if v394 <= int32(999999999) {
		goto L107
	} else {
		goto L108
	}
L77:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4))) = v384 + int32(1)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v393 = v229
	v394 = v388
	goto L76
L78:
	;
	if int32(0) < v224 {
		goto L77
	} else {
		goto L105
	}
L79:
	;
	v233 = v228 + v196
	switch v106 {
	case 0:
		goto L86
	default:
		goto L84
	case 5:
		goto L85
	}
L80:
	;
	goto L81
L81:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v314 = int32(2)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231<<(uint(v314)%32)+(v114^int32(-1))<<(uint(v314)%32)+int32(16035024))), 0, 4)))
	v324 = base.I32_div_s(v313, v323)
	v325 = int32(10)
	v326 = base.I32_div_s(v324, v325)
	v329 = v324 - v326*v325
	if v106 < v329 {
		goto L99
	} else {
		goto L100
	}
L82:
	;
	v306 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v306
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v306)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v681 = v306
	goto L24
L83:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v393 = v229
	v394 = v305
	goto L76
L84:
	;
	if v224 == int32(0) {
		goto L82
	} else {
		goto L97
	}
L85:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4)))
	if int32(599999999) < v259 {
		goto L78
	} else {
		goto L92
	}
L86:
	;
	v234 = v94 - v115
	if v234 <= int32(0) {
		goto L84
	} else {
		goto L87
	}
L87:
	;
	v246 = v233 + v234<<(uint(int32(2))%32)
	goto L88
L88:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	if v255 != 0 {
		goto L78
	} else {
		goto L90
	}
L89:
	;
	goto L84
L90:
	;
	v257 = v246 - int32(4)
	if base.Ui32(v233) < base.Ui32(v257) {
		v246 = v257
		goto L88
	} else {
		goto L91
	}
L91:
	;
	goto L89
L92:
	;
	if v259 < int32(500000000) {
		goto L84
	} else {
		goto L93
	}
L93:
	;
	if v52 == int32(2) {
		goto L78
	} else {
		goto L94
	}
L94:
	;
	if v224 <= int32(0) {
		goto L84
	} else {
		goto L95
	}
L95:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	if v268&int32(1) == int32(0) {
		goto L83
	} else {
		goto L96
	}
L96:
	;
	goto L77
L97:
	;
	goto L83
L98:
	;
	v345 = (v343 - v329) * v323
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4))) = v345
	v393 = v229
	v394 = v345
	goto L76
L99:
	;
	v343 = v324 + int32(10)
	goto L98
L100:
	;
	if v106 != int32(5) {
		v343 = v324
		goto L98
	} else {
		goto L101
	}
L101:
	;
	if v329 != int32(5) {
		v343 = v324
		goto L98
	} else {
		goto L102
	}
L102:
	;
	if v52 == int32(2) {
		goto L99
	} else {
		goto L103
	}
L103:
	;
	if v326&int32(1) == int32(0) {
		v343 = v324
		goto L98
	} else {
		goto L104
	}
L104:
	;
	goto L99
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 4, 4))) = int32(1000000000)
	v367 = v229 + int32(4)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
	v393 = v367
	v394 = v368
	goto L76
L106:
	;
	if v94 <= v574 {
		goto L148
	} else {
		goto L149
	}
L107:
	;
	v406 = int32(2)
	v412 = int32(8)
	v418 = int32(-5) - v393
	v422 = v393
	v423 = v393 + v224<<(uint(v406)%32) - v85<<(uint(v406)%32) + v412
	v424 = v393 + v412
	goto L110
L108:
	;
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4))) = v394 - int32(1000000000)
	v477 = v393 - int32(4)
	goto L123
L110:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
	if v433 != 0 {
		v569 = v114
		v571 = v422
		v574 = v115
		v575 = v85
		v580 = v116
		goto L106
	} else {
		goto L112
	}
L111:
	;
	v444 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v444)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	if v444 < v114 {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	v434 = int32(4)
	v435 = v418 + v434
	v437 = v424 - v434
	v439 = v423 - v434
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v422 != v440 {
		v418 = v435
		v422 = v422 - v434
		v423 = v439
		v424 = v437
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v452 = v114
	goto L116
L115:
	;
	v452 = v444
	goto L116
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v452
	if v115 < int32(0) {
		v664 = v444
		goto L66
	} else {
		goto L117
	}
L117:
	;
	if base.Ui32(v437) < base.Ui32(v439) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v457 = v439
	goto L120
L119:
	;
	v457 = v437
	goto L120
L120:
	;
	v462 = (v457+v435)&int32(-4) + int32(4)
	if v462 == int32(0) {
		v664 = v444
		goto L66
	} else {
		goto L121
	}
L121:
	;
	v465 = int32(0)
	base.MemoryFill(m, v440, v465, v462)
	v681 = v465
	goto L24
L122:
	;
	v505 = v115 - int32(1)
	v506 = base.B2i32(v224 < v95)
	if v224 < v95 {
		goto L130
	} else {
		goto L131
	}
L123:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v477) < base.Ui32(v488) {
		goto L122
	} else {
		goto L125
	}
L124:
	;
	v569 = v114
	v571 = v499 + int32(4)
	v574 = v115
	v575 = v85
	v580 = v116
	goto L106
L125:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	v494 = base.B2i32(v492 < int32(999999999))
	if v492 < int32(999999999) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v495 = int32(1)
	goto L128
L127:
	;
	v495 = int32(-999999999)
	goto L128
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v495 + v492
	v499 = v477 - int32(4)
	if v494 == int32(0) {
		v477 = v499
		goto L123
	} else {
		goto L129
	}
L129:
	;
	goto L124
L130:
	;
	v507 = v115
	goto L132
L131:
	;
	v507 = v505
	goto L132
L132:
	;
	v508 = int32(0)
	if v508 < v507 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v511 = v507
	goto L135
L134:
	;
	v511 = v508
	goto L135
L135:
	;
	v512 = v85 + v511
	v515 = v488 + v512<<(uint(int32(2))%32)
	if int32(0) < v512 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v524 = v515
	goto L139
L137:
	;
	v545 = v515
	goto L138
L138:
	;
	if v224 < v95 {
		goto L142
	} else {
		goto L143
	}
L139:
	;
	v536 = v524 - int32(4)
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 4))) = v537
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v539) < base.Ui32(v536) {
		v524 = v536
		goto L139
	} else {
		goto L141
	}
L140:
	;
	v545 = v536
	goto L138
L141:
	;
	goto L140
L142:
	;
	v556 = v114
	goto L144
L143:
	;
	v556 = v505 * int32(9)
	goto L144
L144:
	;
	if v224 < v95 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v558 = v116
	goto L147
L146:
	;
	v558 = int32(1)
	goto L147
L147:
	;
	v559 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4))) = v559
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v561 + v559
	v569 = v556
	v571 = v545
	v574 = v507
	v575 = v85 + v559
	v580 = v558
	goto L106
L148:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v618 = base.I32_rem_s(v616, int32(9))
	if v618 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L149:
	;
	if v569|v575 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v586 = v574 + v575
	goto L152
L151:
	;
	v586 = int32(1)
	goto L152
L152:
	;
	if v95 <= v586 {
		goto L148
	} else {
		goto L153
	}
L153:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v589 = int32(2)
	v590 = v586 << (uint(v589) % 32)
	v591 = v588 + v590
	v593 = v591 + int32(4)
	v596 = v95<<(uint(v589)%32) + v588
	if base.Ui32(v596) < base.Ui32(v593) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v598 = v593
	goto L156
L155:
	;
	v598 = v596
	goto L156
L156:
	;
	v606 = (v598+(v588^int32(-1))-v590)&int32(-4) + int32(4)
	if v606 == int32(0) {
		goto L148
	} else {
		goto L157
	}
L157:
	;
	base.MemoryFill(m, v591, int32(0), v606)
	goto L148
L158:
	;
	v631 = int32(0)
	if v631 < v569 {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618<<(uint(int32(2))%32)+int32(16035024))), 0, 4)))
	if v621 < v626 {
		goto L158
	} else {
		goto L160
	}
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v616 + int32(1)
	goto L158
L161:
	;
	v634 = v569
	goto L163
L162:
	;
	v634 = v631
	goto L163
L163:
	;
	v637 = v634
	v648 = v580
	goto L67
L164:
	;
	v686 = F__Z25decimal_operation_resultsiPKcS0_(m, v681, int32(8951523), int32(8762854))
	mBase = m.M
	v687 = m.ExcPending
	if v687 != 0 {
		goto L1
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v689 = base.B2i32(int32(1) < v681)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v689)
	if int32(1) < v681 {
		goto L17
	} else {
		goto L168
	}
L167:
	;
	goto L166
L168:
	;
	v695 = l1
	goto L16
}
func F__ZN15Item_func_round11fix_arg_intEPK12Type_handlerPK19Type_std_attributesb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9, v9__h uint64
	_, _ = v9, v9__h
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v6
	base.Simd_p_fx121(m, l2, l0)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v12 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l1
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 284, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			if v17 == int32(0) {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v48 = v46 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v48
				if l3 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18767708)
					return
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 88, 4)))
					v54 = base.I32_div_u_s(v48, v53)
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
					v59 = base.B2i32(base.Ui32(v54) < base.Ui32(int32(10)))
					if base.Ui32(v54) < base.Ui32(int32(10)) {
						v60 = int32(18767612)
					} else {
						v60 = int32(18767636)
					}
					if base.Ui32(v54) < base.Ui32(int32(10)) {
						v63 = int32(18767540)
					} else {
						v63 = int32(18767576)
					}
					if v55 != 0 {
						v64 = v60
					} else {
						v64 = v63
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v64
					return
				}
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 800, 4)))
				v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v14)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return
				} else {
					if v23 != 0 {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v48 = v46 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v48
						if l3 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18767708)
							return
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 88, 4)))
							v54 = base.I32_div_u_s(v48, v53)
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
							v59 = base.B2i32(base.Ui32(v54) < base.Ui32(int32(10)))
							if base.Ui32(v54) < base.Ui32(int32(10)) {
								v60 = int32(18767612)
							} else {
								v60 = int32(18767636)
							}
							if base.Ui32(v54) < base.Ui32(int32(10)) {
								v63 = int32(18767540)
							} else {
								v63 = int32(18767576)
							}
							if v55 != 0 {
								v64 = v60
							} else {
								v64 = v63
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v64
							return
						}
					} else {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4)))
						v29 = m.T0[v28].(func(*base.Module, int32) int64)(m, v26)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
							v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))))
							if v33 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l1
								return
							} else {
								if int64(0) <= v29 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l1
									return
								} else {
									v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10, 1))))
									if v36&int32(1) == int32(0) {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v48 = v46 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v48
										if l3 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18767708)
											return
										} else {
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 88, 4)))
											v54 = base.I32_div_u_s(v48, v53)
											v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
											v59 = base.B2i32(base.Ui32(v54) < base.Ui32(int32(10)))
											if base.Ui32(v54) < base.Ui32(int32(10)) {
												v60 = int32(18767612)
											} else {
												v60 = int32(18767636)
											}
											if base.Ui32(v54) < base.Ui32(int32(10)) {
												v63 = int32(18767540)
											} else {
												v63 = int32(18767576)
											}
											if v55 != 0 {
												v64 = v60
											} else {
												v64 = v63
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v64
											return
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l1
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
func F__ZN15Item_hex_hybrid8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v60 int64
	_ = v60
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v4 == int32(0) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v11 = int32(8)
		if base.Ui32(v11) <= base.Ui32(v4) {
			v14 = v11
		} else {
			v14 = v4
		}
		v15 = v9 + v4 - v14
		v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		if v4 == int32(1) {
			v60 = v16
		} else {
			v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
			v22 = v19 | v16<<(uint(int64(8))%64)
			if v4 == int32(2) {
				v60 = v22
			} else {
				v25 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 1))))
				v28 = v25 | v22<<(uint(int64(8))%64)
				if v4 == int32(3) {
					v60 = v28
				} else {
					v31 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3, 1))))
					v34 = v31 | v28<<(uint(int64(8))%64)
					if v4 == int32(4) {
						v60 = v34
					} else {
						v37 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))))
						v40 = v37 | v34<<(uint(int64(8))%64)
						if v4 == int32(5) {
							v60 = v40
						} else {
							v43 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 5, 1))))
							v46 = v43 | v40<<(uint(int64(8))%64)
							if v4 == int32(6) {
								v60 = v46
							} else {
								v49 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 6, 1))))
								v52 = v49 | v46<<(uint(int64(8))%64)
								if v4 == int32(7) {
									v60 = v52
								} else {
									v55 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7, 1))))
									v60 = v55 | v52<<(uint(int64(8))%64)
								}
							}
						}
					}
				}
			}
		}
		return base.B2i32(v60 != int64(0))
	}
}
func F__ZN15Item_hex_hybridC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v6 = m.G0
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = int32(16318056)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16317180)
	F__ZN17Item_hex_constant15hex_string_initEP3THDPKcm(m, v7, l1, l2, l3)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		v14 = int32(m.ExcTag)
		v15 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v18 = F__ZN16Item_basic_valueD2Ev(m, v7)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
		} else {
			{
				m.ExcTag = uint32(v14)
				m.ExcVals[0] = uint64(v15)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = int32(16283788)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16282912)
		return v7
	}
}
func F__ZN15Item_hex_string8val_boolEv(m *base.Module, l0 int32) int32 {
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
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 float64
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 float64
	_ = v47
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v14 = v8 + int32(8)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v10, v11, v12, v14, v14|int32(4))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v21
		v26 = int32(8779917)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v26
		v28 = int32(257)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 46, 2))) = uint16(v28)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 2))) = uint16(v28)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		v35 = int32(0)
		v37 = base.B2i32(v11 == v32) | base.B2i32(v34 != v35)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v37)
		F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v8+int32(8), v35, v8+int32(6), v26, v10, v11, v12)
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			return int32(0)
		} else {
			v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
			m.G0 = v8 + int32(48)
			return base.F64_ne(v47, float64(0))
		}
	}
}
