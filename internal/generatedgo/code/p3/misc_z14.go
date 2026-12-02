package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z14calc_time_diffPK13st_mysql_timeS1_iPS_11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v30 int32
	_ = v30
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int64
	_ = v59
	var v70 int64
	_ = v70
	var v73 int64
	_ = v73
	var v74 int32
	_ = v74
	var v82 int64
	_ = v82
	var v84 int64
	_ = v84
	var v85 int64
	_ = v85
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v94 int64
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v110 int32
	_ = v110
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v121 int64
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	v7 = int32(0)
	v9, v9__h = 0x0, 0x0
	v10 = m.G0
	v11 = int32(16)
	v12 = v10 - v11
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v7
	base.Simd_p_v128_store(m, l3, v11, v9, v9__h)
	base.Simd_p_v128_store(m, l3, v7, v9, v9__h)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v30 == int32(2) {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v47 = v33
		v48 = v34
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v38 = F_calc_daynr(m, v35, v36, v37)
		mBase = m.M
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		if v39 == int32(2) {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v47 = v38
			v48 = v42
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v46 = F_calc_daynr(m, v43, v44, v45)
			mBase = m.M
			v47 = v38
			v48 = v46
		}
	}
	v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
	v50 = base.I64_extend_i32_s(l2)
	v51 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v54 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v56 = int32(60)
	v59 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v70 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
	v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v82 = int64(1000000)
	v84 = v49 - v50*v51 + (v54+(base.I64_extend_i32_u(v55*v56)+(v59*int64(3600)+base.I64_extend_i32_s(v47-l2*v48)*int64(86400)))+(v70*int64(-3600)-(v73+base.I64_extend_i32_u(v74*v56)))*v50)*v82
	v85 = int64(63)
	v86 = v84 >> (uint(v85) % 64)
	v88 = v84 ^ v86 - v86
	v90 = base.I64_div_u_s(v88, v82)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 8))) = v90
	v94 = v88 - v90*v82
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(4))), 0, 4))) = uint32(v94)
	v98 = base.I32_wrap_i64(int64(base.Ui64(v84) >> (uint(v85) % 64)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v98)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v102 != 0 {
		v103 = int64(0)
		if base.B2i32(v100 == int32(0))&base.B2i32(v101 == v103) != 0 {
			v116 = v7
			v117 = v103
		} else {
			v110 = v98 ^ int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v110)
			v112 = int64(2147483647)
			if base.Ui64(v112) <= base.Ui64(v101) {
				v115 = v112
			} else {
				v115 = v101
			}
			v116 = v100
			v117 = v115
		}
	} else {
		v112 = int64(2147483647)
		if base.Ui64(v112) <= base.Ui64(v101) {
			v115 = v112
		} else {
			v115 = v101
		}
		v116 = v100
		v117 = v115
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v116
	v119 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v119
	v121 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(2)
	v125 = base.I32_wrap_i64(v117)
	v126 = int32(3600)
	v127 = base.I32_div_u_s(v125, v126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v127
	v131 = v125 - v127*v126
	v132 = int32(65535)
	v134 = int32(60)
	v135 = base.I32_div_u_s(v131&v132, v134)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = (v131 - v135*v134) & v132
	m.G0 = v12 + int32(16)
	return base.B2i32(v116 == v119) & base.B2i32(v117 == v121) & int32(base.Ui32(l4&int32(16777216))>>(uint(int32(24))%32))
}
func F__Z14fseg_free_pagePhP11fil_space_tjP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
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
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l4 == int32(0) {
		F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, l3, l1)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
			if v22&int32(16) == int32(0) {
			} else {
			}
			v37 = int32(37)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v44 = int32(8)
			if v21 != int32(base.Ui32((v38^base.I32_rotr(v38, int32(16)))&int32(-16711936))>>(uint(v44)%32))^base.I32_rotr(v38, v44) {
				v131 = v37
				m.G0 = v13 + int32(16)
				return v131
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v51 = int32(16)
				v56 = int32(8)
				v71 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(int32(base.Ui32((v50^base.I32_rotr(v50, v51))&int32(-16711936))>>(uint(v56)%32))^base.I32_rotr(v50, v56))|base.I64_extend_i32_u(v21)<<(uint(int64(32))%64), int32(4), int32(0), v51, l3, v13+int32(12))
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					if v71 == int32(0) {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
						v131 = v75
						m.G0 = v13 + int32(16)
						return v131
					} else {
						v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
						v77 = int32(8)
						v83 = (v76<<(uint(v77)%32) | int32(base.Ui32(v76)>>(uint(v77)%32))) & int32(65535)
						v86 = base.AtomicLoad32_16u(m, v71, int32(178))
						v88 = v86 & int32(7)
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
						if v88 != 0 {
							v92 = int32(512) << (uint(v88) % 32)
						} else {
							v92 = v91
						}
						if base.Ui32(v92) <= base.Ui32(v83) {
							v131 = v37
							m.G0 = v13 + int32(16)
							return v131
						} else {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 168, 4)))
							v95 = v94 + v83
							v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
							if v96 == int64(0) {
								v131 = v37
								m.G0 = v13 + int32(16)
								return v131
							} else {
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 60, 4)))
								v105 = int32(8)
								v109 = int32(base.Ui32((v99^base.I32_rotr(v99, int32(16)))&int32(-16711936))>>(uint(v105)%32)) ^ base.I32_rotr(v99, v105)
								v110 = int32(97937874)
								if base.B2i32(base.Ui32(v109) < base.Ui32(v110))-base.B2i32(base.Ui32(v110) < base.Ui32(v109)) != 0 {
									v131 = v37
									m.G0 = v13 + int32(16)
									return v131
								} else {
									v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 1))))
									if v115&int32(16) != 0 {
										v125 = F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb(m, l1, v95, v71, l3, l2, int32(0))
										mBase = m.M
										v126 = m.ExcPending
										if v126 != 0 {
											return int32(0)
										} else {
											v131 = v125
											m.G0 = v13 + int32(16)
											return v131
										}
									} else {
										v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 24, 2))))
										if v118 == int32(768) {
											v125 = F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb(m, l1, v95, v71, l3, l2, int32(0))
											mBase = m.M
											v126 = m.ExcPending
											if v126 != 0 {
												return int32(0)
											} else {
												v131 = v125
												m.G0 = v13 + int32(16)
												return v131
											}
										} else {
											F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m, v71, int32(3), l3)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												v125 = F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb(m, l1, v95, v71, l3, l2, int32(0))
												mBase = m.M
												v126 = m.ExcPending
												if v126 != 0 {
													return int32(0)
												} else {
													v131 = v125
													m.G0 = v13 + int32(16)
													return v131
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
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
		if v22&int32(16) == int32(0) {
		} else {
		}
		v37 = int32(37)
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v44 = int32(8)
		if v21 != int32(base.Ui32((v38^base.I32_rotr(v38, int32(16)))&int32(-16711936))>>(uint(v44)%32))^base.I32_rotr(v38, v44) {
			v131 = v37
			m.G0 = v13 + int32(16)
			return v131
		} else {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v51 = int32(16)
			v56 = int32(8)
			v71 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(int32(base.Ui32((v50^base.I32_rotr(v50, v51))&int32(-16711936))>>(uint(v56)%32))^base.I32_rotr(v50, v56))|base.I64_extend_i32_u(v21)<<(uint(int64(32))%64), int32(4), int32(0), v51, l3, v13+int32(12))
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				if v71 == int32(0) {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
					v131 = v75
					m.G0 = v13 + int32(16)
					return v131
				} else {
					v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
					v77 = int32(8)
					v83 = (v76<<(uint(v77)%32) | int32(base.Ui32(v76)>>(uint(v77)%32))) & int32(65535)
					v86 = base.AtomicLoad32_16u(m, v71, int32(178))
					v88 = v86 & int32(7)
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
					if v88 != 0 {
						v92 = int32(512) << (uint(v88) % 32)
					} else {
						v92 = v91
					}
					if base.Ui32(v92) <= base.Ui32(v83) {
						v131 = v37
						m.G0 = v13 + int32(16)
						return v131
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 168, 4)))
						v95 = v94 + v83
						v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
						if v96 == int64(0) {
							v131 = v37
							m.G0 = v13 + int32(16)
							return v131
						} else {
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 60, 4)))
							v105 = int32(8)
							v109 = int32(base.Ui32((v99^base.I32_rotr(v99, int32(16)))&int32(-16711936))>>(uint(v105)%32)) ^ base.I32_rotr(v99, v105)
							v110 = int32(97937874)
							if base.B2i32(base.Ui32(v109) < base.Ui32(v110))-base.B2i32(base.Ui32(v110) < base.Ui32(v109)) != 0 {
								v131 = v37
								m.G0 = v13 + int32(16)
								return v131
							} else {
								v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 1))))
								if v115&int32(16) != 0 {
									v125 = F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb(m, l1, v95, v71, l3, l2, int32(0))
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										return int32(0)
									} else {
										v131 = v125
										m.G0 = v13 + int32(16)
										return v131
									}
								} else {
									v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 24, 2))))
									if v118 == int32(768) {
										v125 = F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb(m, l1, v95, v71, l3, l2, int32(0))
										mBase = m.M
										v126 = m.ExcPending
										if v126 != 0 {
											return int32(0)
										} else {
											v131 = v125
											m.G0 = v13 + int32(16)
											return v131
										}
									} else {
										F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m, v71, int32(3), l3)
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											v125 = F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb(m, l1, v95, v71, l3, l2, int32(0))
											mBase = m.M
											v126 = m.ExcPending
											if v126 != 0 {
												return int32(0)
											} else {
												v131 = v125
												m.G0 = v13 + int32(16)
												return v131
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
func F__Z14ha_show_statusP3THDP10handlerton12ha_stat_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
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
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v288 int32
	_ = v288
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v12 + int32(16)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	goto L1
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v25 = F_alloc_root(m, v23, int32(84))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v25 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(8631870)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = int64(0)
	v49 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v25, l0, v12+int32(32), v12+int32(40), int32(18482912), int32(6))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L11
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v40 * int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 80, 4))) = int32(16282788)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(16281908)
	goto L9
L11:
	;
	v61 = F_alloc_root(m, v23, int32(8))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v61 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L5
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	goto L20
L17:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(0)
	goto L16
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(18584248)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v61
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v82 + int32(1)
	goto L16
L20:
	;
	v87 = F_alloc_root(m, v23, int32(84))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v87 != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L5
	} else {
		goto L24
	}
L23:
	;
	goto L21
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(8638045)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = int64(0)
	v109 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v87, l0, v12+int32(32), v12+int32(40), int32(18482912), int32(6))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L5
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L29
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = v100 << (uint(int32(9)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 80, 4))) = int32(16282788)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(16281908)
	goto L27
L29:
	;
	v121 = F_alloc_root(m, v23, int32(8))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v121 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L5
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	goto L38
L35:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = int32(0)
	goto L34
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = int32(18584248)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v121
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v140
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v142 + int32(1)
	goto L34
L38:
	;
	v147 = F_alloc_root(m, v23, int32(84))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v147 != 0 {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L5
	} else {
		goto L42
	}
L41:
	;
	goto L39
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	v155 = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(8460032)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483000, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = int64(0)
	v169 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v147, l0, v12+int32(32), v12+int32(40), int32(18482912), v155)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L5
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L47
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4))) = v160 * int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 80, 4))) = int32(16282788)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = int32(16281908)
	goto L45
L47:
	;
	v181 = F_alloc_root(m, v23, int32(8))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v181 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L5
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	v206 = int32(1)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 36, 4)))
	v212 = m.T0[v211].(func(*base.Module, int32, int32, int32) int32)(m, v22, v12+int32(16), int32(3))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L5
	} else {
		goto L57
	}
L53:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(0)
	goto L52
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = int32(18584248)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v181
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v200
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v202 + int32(1)
	goto L52
L56:
	;
	m.G0 = v12 + int32(48)
	return v288
L57:
	;
	if v212 != 0 {
		v288 = v206
		goto L56
	} else {
		goto L58
	}
L58:
	;
	if l1 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = int64(-1)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 556, 4)))
	switch v258 - int32(4) {
	case 0:
		goto L76
	case 1, 2:
		goto L74
	default:
		goto L75
	}
L60:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 556, 4)))
	if v240 == int32(5) {
		v288 = v238
		goto L56
	} else {
		goto L71
	}
L61:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 556, 4)))
	if v234 != int32(5) {
		goto L59
	} else {
		goto L70
	}
L62:
	;
	v221 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(3308), int32(1), int32(8), v12+int32(28))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L5
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	if v223 == int32(0) {
		goto L61
	} else {
		goto L67
	}
L65:
	;
	if v221 != 0 {
		v238 = v206
		goto L60
	} else {
		goto L66
	}
L66:
	;
	goto L61
L67:
	;
	v227 = m.T0[v223].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l0, int32(3309), l2)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L5
	} else {
		goto L68
	}
L68:
	;
	if v227 == int32(0) {
		goto L61
	} else {
		goto L69
	}
L69:
	;
	v238 = int32(1)
	goto L60
L70:
	;
	v238 = int32(0)
	goto L60
L71:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243<<(uint(int32(2))%32))), 27458080, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v248 = m.G1
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v247
	F_my_error(m, int32(1030), int32(0), v12)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L5
	} else {
		goto L72
	}
L72:
	;
	v288 = v238
	goto L56
L73:
	;
	v288 = int32(0)
	goto L56
L74:
	;
	goto L73
L75:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4)))
	if v267 != 0 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4)))
	if v261 != 0 {
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 552, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 688, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 552, 4))) = v262 + v264
	goto L73
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 552, 4))) = v273
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 564, 1))))
	if v277 != 0 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 536, 8))) = int64(0)
	v273 = int32(0)
	goto L78
L80:
	;
	goto L81
L81:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 688, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 60, 4)))
	v273 = v272
	goto L78
L82:
	;
	v278 = int32(4)
	goto L84
L83:
	;
	v278 = int32(2)
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 556, 4))) = v278
	if v277 == int32(0) {
		goto L74
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 560, 4))) = int32(4)
	goto L74
}
func F__Z14log_drop_tableP3THDPK25st_mysql_const_lex_stringS3_S3_bPK34st_mysql_const_unsigned_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	v5 = l4
	v8 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(576)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 8))) = int64(1992864825808)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 2))) = uint16(v8)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4))) = v12 + int32(112)
	if v24 != int32(1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = int32(0)
		v36 = F__ZN6String6appendEPKcm(m, v12+int32(88), int32(8925731), int32(5))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			v113 = int32(m.ExcTag)
			v114 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
			if v117 == int32(1) {
				v120 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
				F_my_free(m, v122)
				mBase = m.M
				v124 = m.ExcPending
				if v124 != 0 {
					m.ExcPending = 0
					m.G0 = v12
					F__ZSt9terminatev(m)
					mBase = m.M
					v130 = m.ExcPending
					if v130 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v113)
						m.ExcVals[0] = uint64(v114)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v113)
					m.ExcVals[0] = uint64(v114)
					m.ExcPending = 1
				}
				return
			}
		} else {
			if l6 != 0 {
				v42 = F__ZN6String6appendEPKcm(m, v12+int32(88), int32(8925157), int32(10))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					v113 = int32(m.ExcTag)
					v114 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
					if v117 == int32(1) {
						v120 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
						F_my_free(m, v122)
						mBase = m.M
						v124 = m.ExcPending
						if v124 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v113)
								m.ExcVals[0] = uint64(v114)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v113)
							m.ExcVals[0] = uint64(v114)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v48 = F__ZN6String6appendEPKcm(m, v12+int32(88), int32(8925490), int32(16))
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						v113 = int32(m.ExcTag)
						v114 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
						if v117 == int32(1) {
							v120 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
							F_my_free(m, v122)
							mBase = m.M
							v124 = m.ExcPending
							if v124 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v113)
									m.ExcVals[0] = uint64(v114)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v113)
								m.ExcVals[0] = uint64(v114)
								m.ExcPending = 1
							}
							return
						}
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
						v56 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v12+int32(88), v52, v55)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							v113 = int32(m.ExcTag)
							v114 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
							if v117 == int32(1) {
								v120 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
								F_my_free(m, v122)
								mBase = m.M
								v124 = m.ExcPending
								if v124 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v113)
										m.ExcVals[0] = uint64(v114)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v113)
									m.ExcVals[0] = uint64(v114)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v58 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v58)
							v65 = F__ZN6String6appendEPKcm(m, v12+int32(88), v12+int32(12), int32(1))
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								v113 = int32(m.ExcTag)
								v114 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
								if v117 == int32(1) {
									v120 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
									F_my_free(m, v122)
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v130 = m.ExcPending
										if v130 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v113)
											m.ExcVals[0] = uint64(v114)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v113)
										m.ExcVals[0] = uint64(v114)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
								v73 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v12+int32(88), v69, v72)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									v113 = int32(m.ExcTag)
									v114 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
									if v117 == int32(1) {
										v120 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
										F_my_free(m, v122)
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v130 = m.ExcPending
											if v130 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v113)
												m.ExcVals[0] = uint64(v114)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v113)
											m.ExcVals[0] = uint64(v114)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v79 = F__ZN6String6appendEPKcm(m, v12+int32(88), int32(8825402), int32(50))
									mBase = m.M
									v80 = m.ExcPending
									if v80 != 0 {
										v113 = int32(m.ExcTag)
										v114 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
										if v117 == int32(1) {
											v120 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
											F_my_free(m, v122)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v130 = m.ExcPending
												if v130 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v113)
													m.ExcVals[0] = uint64(v114)
													m.ExcPending = 1
												}
												return
											}
										} else {
											{
												m.ExcTag = uint32(v113)
												m.ExcVals[0] = uint64(v114)
												m.ExcPending = 1
											}
											return
										}
									} else {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4)))
										v84 = int32(0)
										v86 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), v82, v83, v84, l6, v84)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											v113 = int32(m.ExcTag)
											v114 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
											if v117 == int32(1) {
												v120 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
												F_my_free(m, v122)
												mBase = m.M
												v124 = m.ExcPending
												if v124 != 0 {
													m.ExcPending = 0
													m.G0 = v12
													F__ZSt9terminatev(m)
													mBase = m.M
													v130 = m.ExcPending
													if v130 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v113)
														m.ExcVals[0] = uint64(v114)
														m.ExcPending = 1
													}
													return
												}
											} else {
												{
													m.ExcTag = uint32(v113)
													m.ExcVals[0] = uint64(v114)
													m.ExcPending = 1
												}
												return
											}
										} else {
											if l6 != 0 {
												v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
												if v132 == int32(1) {
													v135 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v135)
													v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
													F_my_free(m, v137)
													mBase = m.M
													v139 = m.ExcPending
													if v139 != 0 {
														m.ExcPending = 0
														m.G0 = v12
														F__ZSt9terminatev(m)
														mBase = m.M
														v145 = m.ExcPending
														if v145 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v12 + int32(576)
														return
													}
												} else {
													m.G0 = v12 + int32(576)
													return
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = int32(0)
												v90, v90__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v12, int32(68), v90, v90__h)
												base.Simd_p_v128_store(m, v12, int32(52), v90, v90__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(17)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(8773938)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 1))) = uint8(v5)
												v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 8))) = v101
												v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 8))) = v103
												v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 8))) = v105
												v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = v107
												F__Z14backup_log_ddlPK15backup_log_info(m, v12+int32(12))
												mBase = m.M
												v112 = m.ExcPending
												if v112 != 0 {
													v113 = int32(m.ExcTag)
													v114 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v12
													v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
													if v117 == int32(1) {
														v120 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
														F_my_free(m, v122)
														mBase = m.M
														v124 = m.ExcPending
														if v124 != 0 {
															m.ExcPending = 0
															m.G0 = v12
															F__ZSt9terminatev(m)
															mBase = m.M
															v130 = m.ExcPending
															if v130 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v113)
																m.ExcVals[0] = uint64(v114)
																m.ExcPending = 1
															}
															return
														}
													} else {
														{
															m.ExcTag = uint32(v113)
															m.ExcVals[0] = uint64(v114)
															m.ExcPending = 1
														}
														return
													}
												} else {
													v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
													if v132 == int32(1) {
														v135 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v135)
														v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
														F_my_free(m, v137)
														mBase = m.M
														v139 = m.ExcPending
														if v139 != 0 {
															m.ExcPending = 0
															m.G0 = v12
															F__ZSt9terminatev(m)
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															m.G0 = v12 + int32(576)
															return
														}
													} else {
														m.G0 = v12 + int32(576)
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
			} else {
				v48 = F__ZN6String6appendEPKcm(m, v12+int32(88), int32(8925490), int32(16))
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v113 = int32(m.ExcTag)
					v114 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
					if v117 == int32(1) {
						v120 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
						F_my_free(m, v122)
						mBase = m.M
						v124 = m.ExcPending
						if v124 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v113)
								m.ExcVals[0] = uint64(v114)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v113)
							m.ExcVals[0] = uint64(v114)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
					v56 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v12+int32(88), v52, v55)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						v113 = int32(m.ExcTag)
						v114 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
						if v117 == int32(1) {
							v120 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
							F_my_free(m, v122)
							mBase = m.M
							v124 = m.ExcPending
							if v124 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v113)
									m.ExcVals[0] = uint64(v114)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v113)
								m.ExcVals[0] = uint64(v114)
								m.ExcPending = 1
							}
							return
						}
					} else {
						v58 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v58)
						v65 = F__ZN6String6appendEPKcm(m, v12+int32(88), v12+int32(12), int32(1))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							v113 = int32(m.ExcTag)
							v114 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
							if v117 == int32(1) {
								v120 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
								F_my_free(m, v122)
								mBase = m.M
								v124 = m.ExcPending
								if v124 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v113)
										m.ExcVals[0] = uint64(v114)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v113)
									m.ExcVals[0] = uint64(v114)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
							v73 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v12+int32(88), v69, v72)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								v113 = int32(m.ExcTag)
								v114 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
								if v117 == int32(1) {
									v120 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
									F_my_free(m, v122)
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										m.ExcPending = 0
										m.G0 = v12
										F__ZSt9terminatev(m)
										mBase = m.M
										v130 = m.ExcPending
										if v130 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v113)
											m.ExcVals[0] = uint64(v114)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v113)
										m.ExcVals[0] = uint64(v114)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v79 = F__ZN6String6appendEPKcm(m, v12+int32(88), int32(8825402), int32(50))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									v113 = int32(m.ExcTag)
									v114 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
									if v117 == int32(1) {
										v120 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
										F_my_free(m, v122)
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v130 = m.ExcPending
											if v130 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v113)
												m.ExcVals[0] = uint64(v114)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v113)
											m.ExcVals[0] = uint64(v114)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4)))
									v84 = int32(0)
									v86 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), v82, v83, v84, l6, v84)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										v113 = int32(m.ExcTag)
										v114 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
										if v117 == int32(1) {
											v120 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
											F_my_free(m, v122)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v130 = m.ExcPending
												if v130 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v113)
													m.ExcVals[0] = uint64(v114)
													m.ExcPending = 1
												}
												return
											}
										} else {
											{
												m.ExcTag = uint32(v113)
												m.ExcVals[0] = uint64(v114)
												m.ExcPending = 1
											}
											return
										}
									} else {
										if l6 != 0 {
											v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
											if v132 == int32(1) {
												v135 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v135)
												v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
												F_my_free(m, v137)
												mBase = m.M
												v139 = m.ExcPending
												if v139 != 0 {
													m.ExcPending = 0
													m.G0 = v12
													F__ZSt9terminatev(m)
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v12 + int32(576)
													return
												}
											} else {
												m.G0 = v12 + int32(576)
												return
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = int32(0)
											v90, v90__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v12, int32(68), v90, v90__h)
											base.Simd_p_v128_store(m, v12, int32(52), v90, v90__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(17)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(8773938)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 1))) = uint8(v5)
											v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 8))) = v101
											v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 8))) = v103
											v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 8))) = v105
											v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = v107
											F__Z14backup_log_ddlPK15backup_log_info(m, v12+int32(12))
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												v113 = int32(m.ExcTag)
												v114 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
												if v117 == int32(1) {
													v120 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
													F_my_free(m, v122)
													mBase = m.M
													v124 = m.ExcPending
													if v124 != 0 {
														m.ExcPending = 0
														m.G0 = v12
														F__ZSt9terminatev(m)
														mBase = m.M
														v130 = m.ExcPending
														if v130 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v113)
															m.ExcVals[0] = uint64(v114)
															m.ExcPending = 1
														}
														return
													}
												} else {
													{
														m.ExcTag = uint32(v113)
														m.ExcVals[0] = uint64(v114)
														m.ExcPending = 1
													}
													return
												}
											} else {
												v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
												if v132 == int32(1) {
													v135 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v135)
													v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
													F_my_free(m, v137)
													mBase = m.M
													v139 = m.ExcPending
													if v139 != 0 {
														m.ExcPending = 0
														m.G0 = v12
														F__ZSt9terminatev(m)
														mBase = m.M
														v145 = m.ExcPending
														if v145 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v12 + int32(576)
														return
													}
												} else {
													m.G0 = v12 + int32(576)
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
	} else {
		if l6 != 0 {
			v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
			if v132 == int32(1) {
				v135 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v135)
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
				F_my_free(m, v137)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					m.ExcPending = 0
					m.G0 = v12
					F__ZSt9terminatev(m)
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v12 + int32(576)
					return
				}
			} else {
				m.G0 = v12 + int32(576)
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = int32(0)
			v90, v90__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v12, int32(68), v90, v90__h)
			base.Simd_p_v128_store(m, v12, int32(52), v90, v90__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(17)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(8773938)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 1))) = uint8(v5)
			v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 8))) = v101
			v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 8))) = v103
			v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 8))) = v105
			v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = v107
			F__Z14backup_log_ddlPK15backup_log_info(m, v12+int32(12))
			mBase = m.M
			v112 = m.ExcPending
			if v112 != 0 {
				v113 = int32(m.ExcTag)
				v114 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
				if v117 == int32(1) {
					v120 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v120)
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
					F_my_free(m, v122)
					mBase = m.M
					v124 = m.ExcPending
					if v124 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v130 = m.ExcPending
						if v130 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v113)
							m.ExcVals[0] = uint64(v114)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v113)
						m.ExcVals[0] = uint64(v114)
						m.ExcPending = 1
					}
					return
				}
			} else {
				v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))))
				if v132 == int32(1) {
					v135 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 1))) = uint8(v135)
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
					F_my_free(m, v137)
					mBase = m.M
					v139 = m.ExcPending
					if v139 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v145 = m.ExcPending
						if v145 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v12 + int32(576)
						return
					}
				} else {
					m.G0 = v12 + int32(576)
					return
				}
			}
		}
	}
}
func F__Z14mysql_rm_tableP3THDP10TABLE_LISTbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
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
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v156 int32
	_ = v156
	var v160 int64
	_ = v160
	var v162 int64
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v219 int64
	_ = v219
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int64
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v253 int32
	_ = v253
	var v266 int32
	_ = v266
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = int32(16781396)
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v266
L2:
	;
	v25 = l1
	goto L5
L3:
	;
	goto L4
L4:
	;
	if l3 != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v29 = int32(1)
	v32 = F__Z18check_if_log_tablePK10TABLE_LISTbPKc(m, v25, v29, int32(8747399))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v32 != 0 {
		v266 = v29
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v36 != 0 {
		v25 = v36
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v193 = v13 + int32(24)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v195 != 0 {
		goto L62
	} else {
		goto L63
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v47 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if l1 == int32(0) {
		goto L11
	} else {
		goto L49
	}
L14:
	;
	if l1 == int32(0) {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if l1 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L17:
	;
	v56 = l1
	goto L18
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 244, 4)))
	if v60 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L13
L20:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if v82 != 0 {
		v56 = v82
		goto L18
	} else {
		goto L31
	}
L21:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 28, 4)))
	v73 = F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi(m, l0, v70, v71, int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L7
	} else {
		goto L27
	}
L22:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 224, 4)))
	if v61 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 148, 4)))
	if v62 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v65 == int32(0) {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 552, 4)))
	if v68 != 0 {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	goto L21
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 148, 4))) = v73
	if v73 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v266 = int32(1)
	goto L1
L29:
	;
	goto L30
L30:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 664, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 772, 4))) = v79
	goto L20
L31:
	;
	goto L19
L32:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v130 = int32(0)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v133 = F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m, l0, v127+int32(3528), l1, v130, v131, v130)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L7
	} else {
		goto L47
	}
L33:
	;
	if l4 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v93 = l1
	goto L35
L35:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 616, 4)))
	if v97 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L32
L37:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v116 != 0 {
		v93 = v116
		goto L35
	} else {
		goto L46
	}
L38:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 244, 4)))
	if v98 != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 224, 4)))
	if v99 != 0 {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 148, 4)))
	if v100 == int32(0) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	if v103 == int32(0) {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 552, 4)))
	if v106 == int32(0) {
		goto L37
	} else {
		goto L43
	}
L43:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 752, 4)))
	if v109 != 0 {
		goto L37
	} else {
		goto L44
	}
L44:
	;
	F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m, l0, v100)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L7
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 148, 4))) = int32(0)
	goto L37
L46:
	;
	goto L36
L47:
	;
	if v133 == int32(0) {
		goto L13
	} else {
		goto L48
	}
L48:
	;
	v266 = int32(1)
	goto L1
L49:
	;
	v156 = l1
	goto L50
L50:
	;
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v160
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v162
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 244, 4)))
	if v164 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L11
L52:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if v181 != 0 {
		v156 = v181
		goto L50
	} else {
		goto L60
	}
L53:
	;
	F__Z27delete_statistics_for_tableP3THDPK25st_mysql_const_lex_stringS3_(m, l0, v13+int32(16), v13+int32(8))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L7
	} else {
		goto L59
	}
L54:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 224, 4)))
	if v165 != 0 {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 148, 4)))
	if v166 == int32(0) {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	if v169 == int32(0) {
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 552, 4)))
	if v172 != 0 {
		goto L52
	} else {
		goto L58
	}
L58:
	;
	goto L53
L59:
	;
	goto L52
L60:
	;
	goto L51
L61:
	;
	v200 = int32(0)
	v203 = F__Z23mysql_rm_table_no_locksP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringP16st_ddl_log_statebbbbbb(m, l0, l1, l0+int32(100), v200, l2, l3, v200, l4, l5, v200)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L7
	} else {
		goto L65
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4))) = v195
	goto L64
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v193
	goto L61
L65:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v206
	goto L66
L66:
	;
	if l5 != 0 {
		v266 = v203
		goto L1
	} else {
		goto L67
	}
L67:
	;
	if v203 != 0 {
		v266 = v203
		goto L1
	} else {
		goto L68
	}
L68:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = int64(0)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v211 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v219 = int64(0)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 556, 4)))
	switch v223 - int32(3) {
	case 0:
		goto L76
	default:
		goto L75
	case 2, 3:
		goto L73
	}
L70:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 564, 1))))
	if v214 == int32(0) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v266 = int32(0)
	goto L1
L72:
	;
	v266 = int32(0)
	goto L1
L73:
	;
	goto L72
L74:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 544, 8))) = v219
	goto L82
L75:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 688, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 552, 4))) = v235
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 536, 8))) = v219
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 564, 1))))
	if v240 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 688, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 60, 4)))
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 536, 8))) = v228 + v219
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 552, 4))) = v227 + v231
	goto L74
L77:
	;
	v241 = int32(3)
	goto L79
L78:
	;
	v241 = int32(1)
	goto L79
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 556, 4))) = v241
	if v240 == int32(0) {
		goto L74
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 560, 4))) = int32(3)
	goto L74
L82:
	;
	goto L83
L83:
	;
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(18))), 0, 1))) = uint8(v253)
	goto L73
}
func F__Z14row_ext_createmPKmRK12dict_table_tPK8dtuple_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int64
	_ = v146
	var v147 int64
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v194 int32
	_ = v194
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v18 = int32(24)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v18)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(36))), 0, 4)))
	v25 = l0 << (uint(int32(2)) % 32)
	v29 = v25&int32(-8) + v18
	v30 = v23 + v29
	if base.Ui32(v20) < base.Ui32(v30) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v34 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v25+int32(20))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v42 = v30
	v43 = v17
	v44 = v23
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(36))), 0, 4))) = v42
	v48 = v43 + v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = l0
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	if v53&int32(32) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	return int32(0)
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(36))), 0, 4)))
	v42 = v40 + v29
	v43 = v34
	v44 = v40
	goto L6
L9:
	;
	v56 = int32(3072)
	goto L11
L10:
	;
	v56 = int32(767)
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v56
	v58 = int32(0)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v62 = v60 & int32(30)
	if v62 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v67 = int32(512) << (uint(int32(base.Ui32(v62)>>(uint(int32(1))%32))) % 32)
	goto L14
L13:
	;
	v67 = v58
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4))) = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(24))), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(36))), 0, 4)))
	v76 = l0 * v56
	v80 = (v76 + int32(7)) & int32(-8)
	v81 = v75 + v80
	if base.Ui32(v72) < base.Ui32(v81) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v100
	if l0 != 0 {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v83 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v76)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L7
	} else {
		goto L19
	}
L17:
	;
	v91 = v69
	v92 = v81
	v93 = v75
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(36))), 0, 4))) = v92
	v100 = v91 + v93
	goto L15
L19:
	;
	if v83 == int32(0) {
		v100 = v58
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(36))), 0, 4)))
	v91 = v83
	v92 = v89 + v80
	v93 = v89
	goto L18
L21:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8770869), int32(8701744), int32(51))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L7
	} else {
		goto L36
	}
L22:
	;
	v107 = l1
	v112 = v48 + int32(20)
	v114 = int32(0)
	goto L25
L23:
	;
	goto L24
L24:
	;
	return v48
L25:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v121 = v117 + v118*int32(20)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(8))), 0, 4)))
	if base.Ui32(v124) <= base.Ui32(int32(19)) {
		goto L21
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v134 = v131 + v124 - int32(20)
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8)))
	v137 = int32(16)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v137)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v137)), 0, 4)))
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 8)))
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 8)))
	if v130^v135|base.I64_extend_i32_u(v139^v142)|(v146^v147) == int64(0) {
		v168 = int32(0)
		goto L28
	} else {
		goto L29
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v168
	v171 = int32(4)
	v176 = v114 + int32(1)
	if l0 != v176 {
		v107 = v107 + v171
		v112 = v112 + v171
		v114 = v176
		goto L25
	} else {
		goto L35
	}
L29:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	v155 = v152 + v153*v114
	if v124 == int32(20) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
	v166 = F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm(m, v155, v153, v165, v131, v124)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L7
	} else {
		goto L34
	}
L31:
	;
	if v153 != int32(3072) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v161 = v124 - int32(20)
	if v161 == int32(0) {
		v168 = v161
		goto L28
	} else {
		goto L33
	}
L33:
	;
	base.MemoryCopy(m, v155, v131, v161)
	v168 = v161
	goto L28
L34:
	;
	v168 = v166
	goto L28
L35:
	;
	goto L26
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z14servers_reloadP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int64
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v28 int32
	_ = v28
	var v32 int64
	_ = v32
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	v2 = int32(0)
	v5, v5__h = 0x0, 0x0
	v6 = int64(0)
	v9 = m.G0
	v11 = v9 - int32(1344)
	m.G0 = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 8))) = v6
	base.Simd_p_v128_store(m, v11, int32(536), v5, v5__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 720, 4))) = v2
	base.Simd_p_v128_store(m, v11, int32(52), v5, v5__h)
	base.Simd_p_v128_store(m, v11, int32(68), v5, v5__h)
	base.Simd_p_v128_store(m, v11, int32(412), v5, v5__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 732, 4))) = v2
	v28 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 712, 4))) = v28
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1300, 8))) = v6
	v32 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1292, 8))) = v32
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1284, 8))) = v32
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1252, 8))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1244, 8))) = v32
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1236, 8))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 804, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 788, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 724, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 716, 4))) = v11 + int32(712)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 728, 4))) = v11 + int32(724)
	v54 = int32(27477060)
	v57 = F___pthread_rwlock_trywrlock(m, v54)
	mBase = m.M
	if v57 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	base.MemoryFill(m, v11+int32(32), int32(0), int32(1304))
	v128 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 4))) = v128
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16834376, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 8))) = v131
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 8))) = v131
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 8))) = v135
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v11+int32(788), int32(2), base.I32_wrap_i64(v135), base.I32_wrap_i64(v131), v128, int32(1), int32(8595233), int32(2687))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	goto L1
L3:
	;
	v62 = int32(-100)
	goto L4
L4:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477060, 0, 4)))
	if v64 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v77 = F___pthread_rwlock_trywrlock(m, v54)
	mBase = m.M
	if v77 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477060, 4, 4)))
	if v67 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v68 = base.AtomicFence(m)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477060, 0, 4)))
	if v69 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477060, 4, 4)))
	if v72 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v73 = base.AtomicFence(m)
	v75 = v62 + int32(2)
	if v75 != 0 {
		v62 = v75
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	goto L13
L13:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477060, 0, 4)))
	if v83 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v117 = F___pthread_rwlock_trywrlock(m, v54)
	mBase = m.M
	if v117 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477060, 4, 4)))
	v93 = base.AtomicRmwCmpxchg32(m, v54, int32(4), v89, v89+int32(1))
	if v89 != v93 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v96 = v83 | int32(-2147483648)
	v98 = base.AtomicRmwCmpxchg32(m, v54, int32(0), v83, v96)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477060, 8, 4)))
	v100 = F___timedwait(m, v54, v96)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477060, 4, 4)))
	v108 = base.AtomicRmwCmpxchg32(m, v54, int32(4), v104, v104-int32(1))
	if v104 != v108 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v100 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v100 != int32(27) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	goto L14
L26:
	;
	return int32(0)
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1340, 4))) = int32(16768944)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v161 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l0, v152+int32(3528), v11+int32(32), int32(0), int32(2048), v11+int32(1340))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L26
	} else {
		goto L29
	}
L28:
	;
	F__Z18close_mysql_tablesP3THD(m, l0)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L26
	} else {
		goto L47
	}
L29:
	;
	if v161 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 556, 4)))
	if v164 != int32(5) {
		v216 = v2
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 180, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 588, 4)))
	if base.Ui32(int32(9)) <= base.Ui32(v175) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v163 + int32(18)
	F__Z17sql_print_warningPKcz(m, int32(8513405), v11)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	v216 = v2
	goto L28
L35:
	;
	v200 = F__ZL12servers_loadP3THDP10TABLE_LIST(m, l0, v173)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L26
	} else {
		goto L42
	}
L36:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 684, 4)))
	if v178 != int32(64) {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v182 = m.G1
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+int32(368))), 0, 4)))
	goto L40
L39:
	;
	goto L38
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = int32(1)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 344, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v189
	F_my_error(m, int32(1728), int32(0), v11+int32(16))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L26
	} else {
		goto L41
	}
L41:
	;
	v216 = int32(1)
	goto L28
L42:
	;
	if v200 == int32(0) {
		v216 = int32(0)
		goto L28
	} else {
		goto L43
	}
L43:
	;
	v204 = int32(1)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477104, 0, 4)))
	if v206 == int32(0) {
		v216 = v204
		goto L28
	} else {
		goto L44
	}
L44:
	;
	F_free_root(m, int32(27477160), int32(2))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L26
	} else {
		goto L45
	}
L45:
	;
	F_my_hash_reset(m, int32(27477096))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L26
	} else {
		goto L46
	}
L46:
	;
	v216 = v204
	goto L28
L47:
	;
	v221 = int32(27477060)
	goto L49
L48:
	;
	m.G0 = v11 + int32(1344)
	return v216
L49:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477060, 4, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477060, 0, 4)))
	v233 = int32(1)
	v237 = v232 & int32(2147483647)
	if v237 != v233 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v244 != 0 {
		goto L58
	} else {
		goto L59
	}
L51:
	;
	v240 = v232 - v233
	goto L53
L52:
	;
	v240 = int32(0)
	goto L53
L53:
	;
	if v237 != int32(2147483647) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v244 = v240
	goto L56
L55:
	;
	v244 = int32(0)
	goto L56
L56:
	;
	v246 = base.AtomicRmwCmpxchg32(m, v221, int32(0), v232, v244)
	if v246 != v232 {
		goto L49
	} else {
		goto L57
	}
L57:
	;
	goto L50
L58:
	;
	goto L48
L59:
	;
	v248 = int32(0)
	if base.B2i32(v231 == v248)&base.B2i32(v248 <= v232) != 0 {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	F___wasilibc_futex_wake_wasix(m, v221, v237)
	mBase = m.M
	goto L58
}
func F__Z14tdc_lock_shareP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	v6 = m.G0
	v8 = v6 - int32(400)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	if v10 != 0 {
		v18 = v10
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(400)
	return v98
L2:
	;
	goto L9
L3:
	;
	v12 = F_lf_pinbox_get_pins(m, int32(27749792))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4))) = v12
	if v12 != 0 {
		v18 = v12
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v98 = int32(1)
	goto L1
L7:
	;
	goto L18
L8:
	;
	goto L7
L9:
	;
	v22 = v8
	v23 = l1
	v24 = int32(192)
	goto L12
L11:
	;
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v40)
	v42 = v31
	goto L8
L12:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v26)
	if v26 == int32(0) {
		v42 = v22
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	v30 = int32(1)
	v31 = v22 + v30
	v35 = v24 - v30
	if v35 != 0 {
		v22 = v31
		v23 = v23 + v30
		v24 = v35
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v77 = F_lf_hash_search(m, int32(27749772), v18, v8, v70-v8+int32(1))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L4
	} else {
		goto L25
	}
L17:
	;
	goto L16
L18:
	;
	v50 = v42 + int32(1)
	v51 = l2
	v52 = int32(192)
	goto L21
L20:
	;
	v68 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v68)
	v70 = v59
	goto L17
L21:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v54)
	if v54 == int32(0) {
		v70 = v50
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	v58 = int32(1)
	v59 = v50 + v58
	v63 = v52 - v58
	if v63 != 0 {
		v50 = v59
		v51 = v51 + v58
		v52 = v63
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	if v77 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v98 = int32(0)
	goto L1
L27:
	;
	goto L28
L28:
	;
	v83 = v77 + int32(400)
	v84 = F___pthread_mutex_lock(m, v83)
	mBase = m.M
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 396, 4)))
	if v85 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
	v93 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v92, int32(8), 4))), uint32(v93))
	v98 = v91
	goto L1
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 700, 4)))
	if v86 == int32(0) {
		v91 = v77
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v89 = F___pthread_mutex_unlock(m, v83)
	mBase = m.M
	v91 = int32(0)
	goto L29
L33:
	;
	goto L32
}
func F__Z14trans_rollbackP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v5 != 0 {
		v7 = int32(0)
		F_my_error(m, int32(1422), v7, v7)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return int32(1)
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
		if v16 != 0 {
			F__ZNK9XID_STATE14er_xaer_rmfailEv(m, v15+int32(40))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				return int32(1)
			}
		} else {
			v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8)))
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547608, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v25, int64(32))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v29 & int32(-8194)
			v34 = F__Z17ha_rollback_transP3THDb(m, l0, int32(1))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v36 & int64(-42991617)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
				v41 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v41
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 1))) = uint8(v41)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))) = uint8(v41)
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4140, 4))) = v41
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = v23
				return base.B2i32(v34 != v41)
			}
		}
	}
}
