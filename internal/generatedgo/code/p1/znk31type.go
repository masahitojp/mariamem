package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK31Type_handler_temporal_with_date19create_literal_itemEP3THDPKcmPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v26 int64
	_ = v26
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v50 int32
	_ = v50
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
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	v7 = int32(0)
	v9 = int64(0)
	v10 = m.G0
	v12 = v10 - int32(608)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 604, 4))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 596, 8))) = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 1))) = uint8(v7)
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	if v26&int64(17179869184) == v9 {
		v31 = int32(32)
	} else {
		v31 = int32(64)
	}
	v36 = F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m, v12+int32(48), l1, v12+int32(596), l2, l3, l4, v31|base.I32_wrap_i64(v26)&int32(58720256))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		return int32(0)
	} else {
		if v36 != 0 {
			v41 = v12 + int32(48)
			v43, v43__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v41, int32(16), v43, v43__h)
			base.Simd_p_v128_store(m, v41, int32(0), v43, v43__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4))) = int32(-2)
		} else {
		}
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 596, 4)))
		if v50 != 0 {
			v55 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v12+int32(84), int32(512), l2, l3, int32(18519724))
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 596, 4)))
				v58 = v57
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
				if v59 != int32(1) {
					v90 = v58
					v91 = v7
					F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v91, l2, l3, l4, v90, int32(8777394), l5)
					mBase = m.M
					v94 = m.ExcPending
					if v94 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(608)
						return v91
					}
				} else {
					if v58&int32(-17) != 0 {
						v90 = v58
						v91 = v7
						F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v91, l2, l3, l4, v90, int32(8777394), l5)
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							return int32(0)
						} else {
							m.G0 = v12 + int32(608)
							return v91
						}
					} else {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v64
						v67, v67__h, v71, v71__h = base.Simd_p_fx346(m, v12)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v76 = F_alloc_root(m, v74, int32(120))
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v76 != 0 {
								v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 600, 2))))
								F__ZN21Item_datetime_literalC2EP3THDPK8Datetimet(m, v76, l1, v12+int32(8), v86)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 596, 4)))
									v90 = v89
									v91 = v76
									F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v91, l2, l3, l4, v90, int32(8777394), l5)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(608)
										return v91
									}
								}
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 596, 4)))
								v90 = v89
								v91 = v76
								F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v91, l2, l3, l4, v90, int32(8777394), l5)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return int32(0)
								} else {
									m.G0 = v12 + int32(608)
									return v91
								}
							}
						}
					}
				}
			}
		} else {
			v58 = v7
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
			if v59 != int32(1) {
				v90 = v58
				v91 = v7
				F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v91, l2, l3, l4, v90, int32(8777394), l5)
				mBase = m.M
				v94 = m.ExcPending
				if v94 != 0 {
					return int32(0)
				} else {
					m.G0 = v12 + int32(608)
					return v91
				}
			} else {
				if v58&int32(-17) != 0 {
					v90 = v58
					v91 = v7
					F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v91, l2, l3, l4, v90, int32(8777394), l5)
					mBase = m.M
					v94 = m.ExcPending
					if v94 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(608)
						return v91
					}
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v64
					v67, v67__h, v71, v71__h = base.Simd_p_fx346(m, v12)
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v76 = F_alloc_root(m, v74, int32(120))
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v76 != 0 {
							v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 600, 2))))
							F__ZN21Item_datetime_literalC2EP3THDPK8Datetimet(m, v76, l1, v12+int32(8), v86)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return int32(0)
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 596, 4)))
								v90 = v89
								v91 = v76
								F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v91, l2, l3, l4, v90, int32(8777394), l5)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return int32(0)
								} else {
									m.G0 = v12 + int32(608)
									return v91
								}
							}
						} else {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 596, 4)))
							v90 = v89
							v91 = v76
							F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v91, l2, l3, l4, v90, int32(8777394), l5)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								m.G0 = v12 + int32(608)
								return v91
							}
						}
					}
				}
			}
		}
	}
}
