package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9ha_myisam10index_initEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = l1
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 4)))
	if l1 == v5 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 556, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 552, 4))) = int32(929)
		v11 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 551, 1))) = uint8(v11)
	} else {
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
	if v17 == int32(0) {
	} else {
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 1))))
		if v20 == int32(0) {
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v24 = int32(930)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 564, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 560, 4))) = v24
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 552, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 551, 1))) = uint8(base.B2i32(v24|v27 != int32(0)))
		}
	}
	return int32(0)
}
func F__ZN9ha_myisam10index_prevEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v5 = F_mi_rprev(m, v3, l1, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN9ha_myisam12rnd_pos_timeEy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v7 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_mul(v7, base.F64_convert_i64_u(l2))
	return
}
func F__ZN9ha_myisam15disable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l2 == int32(0) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 8))) = int64(0)
		v29 = int32(0)
		m.G0 = v7 + int32(16)
		return v29
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = l1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v21 = F_mi_extra(m, v17, int32(16), v7+int32(8))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v26 = F__ZN9ha_myisam4infoEj(m, l0, int32(8))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v29 = int32(0)
				m.G0 = v7 + int32(16)
				return v29
			}
		}
	}
}
func F__ZN9ha_myisam16check_and_repairEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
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
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int64
	_ = v139
	var v140 int64
	_ = v140
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int64
	_ = v175
	var v177 int32
	_ = v177
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(128)
	m.G0 = v12
	v15 = v12 + int32(96)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = int64(0)
	v20 = F_my_hrtime(m)
	mBase = m.M
	v22 = base.I64_div_u_s(v20, int64(1000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = int32(16386)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 8)))
	if v28 != int64(0) {
	} else {
		v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999872, 0, 1))))
		if v32&int32(8) == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = int32(49154)
		}
	}
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 360, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v41
	F__Z17sql_print_warningPKcz(m, int32(8910058), v12+int32(32))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		return int32(0)
	} else {
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v50
		v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 8))) = v52
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
		v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 352, 8)))
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
		v60 = l1 + int32(5216)
		v61 = F___pthread_mutex_lock(m, v60)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v58
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v56
		v64 = F___pthread_mutex_unlock(m, v60)
		mBase = m.M
		v66 = l1 - int32(-64)
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
		v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 200, 1))))
		v71 = v69 & int32(2)
		if v71 == int32(0) {
			v76 = F__ZN9ha_myisam5checkEP3THDP15st_ha_check_opt(m, l0, l1, v12+int32(96))
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return int32(0)
			} else {
				if v76 == int32(0) {
					v170 = v3
					v172 = F___pthread_mutex_lock(m, v60)
					mBase = m.M
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4))) = v173
					v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8))) = v175
					v177 = F___pthread_mutex_unlock(m, v60)
					mBase = m.M
					m.G0 = v12 + int32(128)
					return v170
				} else {
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 360, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v82
					F__Z17sql_print_warningPKcz(m, int32(8909845), v12+int32(16))
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int32(0)
					} else {
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2304, 4)))
						v91 = int32(2)
						v93 = v89 | base.B2i32(base.Ui32(v91) < base.Ui32(v90))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v93)
						if v71 != 0 {
							v97 = v91
						} else {
							v97 = int32(32770)
						}
						v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999872, 0, 8)))
						if v99&int64(16) != int64(0) {
							v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 8)))
							F_my_create_backup_name(m, v12+int32(48), int32(8953159), v107)
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								return int32(0)
							} else {
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 464, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v112
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v12 + int32(48)
								F__Z21sql_print_informationPKcz(m, int32(8906851), v12)
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
									return int32(0)
								} else {
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 8)))
									v122 = m.G0
									v124 = v122 - int32(544)
									m.G0 = v124
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 464, 4)))
									F_my_create_backup_name(m, v124, v127, v121)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										return int32(0)
									} else {
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 464, 4)))
										v133 = F_my_copy(m, v131, v124, int32(2064))
										mBase = m.M
										v134 = m.ExcPending
										if v134 != 0 {
											return int32(0)
										} else {
											m.G0 = v124 + int32(544)
											v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999872, 0, 8)))
											v140 = v139
											if v140&int64(18) == int64(0) {
												v149 = int32(0)
											} else {
												v149 = int32(4)
											}
											if v140&int64(4) == int64(0) {
												v157 = int32(2097152)
											} else {
												v157 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v97 | v149 | v157
											v162 = F__ZN9ha_myisam6repairEP3THDP15st_ha_check_opt(m, l0, l1, v12+int32(96))
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v89)
												v170 = base.B2i32(v162 != int32(0))
												v172 = F___pthread_mutex_lock(m, v60)
												mBase = m.M
												v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4))) = v173
												v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8))) = v175
												v177 = F___pthread_mutex_unlock(m, v60)
												mBase = m.M
												m.G0 = v12 + int32(128)
												return v170
											}
										}
									}
								}
							}
						} else {
							v140 = v99
							if v140&int64(18) == int64(0) {
								v149 = int32(0)
							} else {
								v149 = int32(4)
							}
							if v140&int64(4) == int64(0) {
								v157 = int32(2097152)
							} else {
								v157 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v97 | v149 | v157
							v162 = F__ZN9ha_myisam6repairEP3THDP15st_ha_check_opt(m, l0, l1, v12+int32(96))
							mBase = m.M
							v163 = m.ExcPending
							if v163 != 0 {
								return int32(0)
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v89)
								v170 = base.B2i32(v162 != int32(0))
								v172 = F___pthread_mutex_lock(m, v60)
								mBase = m.M
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4))) = v173
								v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8))) = v175
								v177 = F___pthread_mutex_unlock(m, v60)
								mBase = m.M
								m.G0 = v12 + int32(128)
								return v170
							}
						}
					}
				}
			}
		} else {
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 360, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v82
			F__Z17sql_print_warningPKcz(m, int32(8909845), v12+int32(16))
			mBase = m.M
			v88 = m.ExcPending
			if v88 != 0 {
				return int32(0)
			} else {
				v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2304, 4)))
				v91 = int32(2)
				v93 = v89 | base.B2i32(base.Ui32(v91) < base.Ui32(v90))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v93)
				if v71 != 0 {
					v97 = v91
				} else {
					v97 = int32(32770)
				}
				v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999872, 0, 8)))
				if v99&int64(16) != int64(0) {
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 8)))
					F_my_create_backup_name(m, v12+int32(48), int32(8953159), v107)
					mBase = m.M
					v109 = m.ExcPending
					if v109 != 0 {
						return int32(0)
					} else {
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 464, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v112
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v12 + int32(48)
						F__Z21sql_print_informationPKcz(m, int32(8906851), v12)
						mBase = m.M
						v119 = m.ExcPending
						if v119 != 0 {
							return int32(0)
						} else {
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 8)))
							v122 = m.G0
							v124 = v122 - int32(544)
							m.G0 = v124
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 464, 4)))
							F_my_create_backup_name(m, v124, v127, v121)
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
								return int32(0)
							} else {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 464, 4)))
								v133 = F_my_copy(m, v131, v124, int32(2064))
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									m.G0 = v124 + int32(544)
									v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999872, 0, 8)))
									v140 = v139
									if v140&int64(18) == int64(0) {
										v149 = int32(0)
									} else {
										v149 = int32(4)
									}
									if v140&int64(4) == int64(0) {
										v157 = int32(2097152)
									} else {
										v157 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v97 | v149 | v157
									v162 = F__ZN9ha_myisam6repairEP3THDP15st_ha_check_opt(m, l0, l1, v12+int32(96))
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v89)
										v170 = base.B2i32(v162 != int32(0))
										v172 = F___pthread_mutex_lock(m, v60)
										mBase = m.M
										v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4))) = v173
										v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8))) = v175
										v177 = F___pthread_mutex_unlock(m, v60)
										mBase = m.M
										m.G0 = v12 + int32(128)
										return v170
									}
								}
							}
						}
					}
				} else {
					v140 = v99
					if v140&int64(18) == int64(0) {
						v149 = int32(0)
					} else {
						v149 = int32(4)
					}
					if v140&int64(4) == int64(0) {
						v157 = int32(2097152)
					} else {
						v157 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v97 | v149 | v157
					v162 = F__ZN9ha_myisam6repairEP3THDP15st_ha_check_opt(m, l0, l1, v12+int32(96))
					mBase = m.M
					v163 = m.ExcPending
					if v163 != 0 {
						return int32(0)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v89)
						v170 = base.B2i32(v162 != int32(0))
						v172 = F___pthread_mutex_lock(m, v60)
						mBase = m.M
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4))) = v173
						v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8))) = v175
						v177 = F___pthread_mutex_unlock(m, v60)
						mBase = m.M
						m.G0 = v12 + int32(128)
						return v170
					}
				}
			}
		}
	}
}
func F__ZN9ha_myisam17rowid_filter_pushEP12Rowid_filter(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4))) = l1
	return int32(0)
}
func F__ZN9ha_myisam20rowid_filter_changedEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
	if v3 != 0 {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 1))))
		if v5 != 0 {
			v7 = int32(930)
		} else {
			v7 = int32(0)
		}
	} else {
		v7 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 564, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 560, 4))) = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 552, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 551, 1))) = uint8(base.B2i32(v7|v10 != int32(0)))
	return
}
func F__ZN9ha_myisam5extraE17ha_extra_function(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v3 = int32(0)
	if l1 == int32(33) {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397926, 0, 1))))
		if v7 == int32(0) {
			v21 = v3
			return v21
		} else {
			if l1 == int32(14) {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 733, 1))))
				if v14 != 0 {
					v21 = v3
					return v21
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v17 = F_mi_extra(m, v15, l1, int32(0))
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						v21 = v17
						return v21
					}
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v17 = F_mi_extra(m, v15, l1, int32(0))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v21 = v17
					return v21
				}
			}
		}
	} else {
		if l1 == int32(14) {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 733, 1))))
			if v14 != 0 {
				v21 = v3
				return v21
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v17 = F_mi_extra(m, v15, l1, int32(0))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v21 = v17
					return v21
				}
			}
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v17 = F_mi_extra(m, v15, l1, int32(0))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v21 = v17
				return v21
			}
		}
	}
}
func F__ZN9ha_myisam6createEPKcP5TABLEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v279 int32
	_ = v279
	var v310 int32
	_ = v310
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323, v323__h uint64
	_, _ = v323, v323__h
	var v329 int64
	_ = v329
	var v331 int64
	_ = v331
	var v333 int32
	_ = v333
	var v337 int64
	_ = v337
	var v340 int64
	_ = v340
	var v342 int64
	_ = v342
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int64
	_ = v353
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v446 int32
	_ = v446
	var v450 int64
	_ = v450
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v531 int32
	_ = v531
	var v532 int64
	_ = v532
	var v533 int64
	_ = v533
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v585 int32
	_ = v585
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v681 int32
	_ = v681
	var v686 int32
	_ = v686
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v745 int32
	_ = v745
	var v752 int32
	_ = v752
	var v757 int32
	_ = v757
	var v768 int32
	_ = v768
	var v775 int32
	_ = v775
	var v816 int32
	_ = v816
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v839 int32
	_ = v839
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v857 int32
	_ = v857
	var v862 int32
	_ = v862
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v871 int64
	_ = v871
	var v872 int64
	_ = v872
	var v880 int32
	_ = v880
	var v881 int64
	_ = v881
	var v882 int64
	_ = v882
	var v888 int64
	_ = v888
	var v889 int64
	_ = v889
	var v891 int64
	_ = v891
	var v894 int64
	_ = v894
	var v895 int64
	_ = v895
	var v897 int64
	_ = v897
	var v898 int64
	_ = v898
	var v902 int64
	_ = v902
	var v909 int64
	_ = v909
	var v920 int64
	_ = v920
	var v923 int64
	_ = v923
	var v935 int64
	_ = v935
	var v937 int64
	_ = v937
	var v938 int64
	_ = v938
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v970 int64
	_ = v970
	var v973 int32
	_ = v973
	var v990 int32
	_ = v990
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v999 int32
	_ = v999
	var v1002 int64
	_ = v1002
	var v1010 int64
	_ = v1010
	var v1012 int64
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1036 int32
	_ = v1036
	var v1047 int32
	_ = v1047
	var v1050 int64
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1060 int32
	_ = v1060
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1076 int32
	_ = v1076
	var v1087 int32
	_ = v1087
	var v1093 int32
	_ = v1093
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1161 int32
	_ = v1161
	var v1173 int32
	_ = v1173
	var v1227 int32
	_ = v1227
	var v1233 int32
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1239 int32
	_ = v1239
	var v1244 int32
	_ = v1244
	var v1249 int32
	_ = v1249
	var v1253 int32
	_ = v1253
	var v1298 int32
	_ = v1298
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1315 int32
	_ = v1315
	var v1321 int32
	_ = v1321
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1328 int32
	_ = v1328
	var v1342 int32
	_ = v1342
	var v1387 int32
	_ = v1387
	var v1392 int32
	_ = v1392
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1417 int32
	_ = v1417
	var v1421 int32
	_ = v1421
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1426 int32
	_ = v1426
	var v1428 int32
	_ = v1428
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1443 int32
	_ = v1443
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1453 int32
	_ = v1453
	var v1457 int32
	_ = v1457
	var v1460 int32
	_ = v1460
	var v1464 int32
	_ = v1464
	var v1469 int32
	_ = v1469
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1483 int32
	_ = v1483
	var v1494 int32
	_ = v1494
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1521 int32
	_ = v1521
	var v1525 int32
	_ = v1525
	var v1537 int32
	_ = v1537
	var v1544 int32
	_ = v1544
	var v1547 int32
	_ = v1547
	var v1549 int32
	_ = v1549
	var v1555 int32
	_ = v1555
	var v1557 int32
	_ = v1557
	var v1560 int32
	_ = v1560
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1574 int32
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1587 int32
	_ = v1587
	var v1590 int32
	_ = v1590
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1610 int32
	_ = v1610
	var v1611 int32
	_ = v1611
	var v1613 int32
	_ = v1613
	var v1615 int32
	_ = v1615
	var v1617 int32
	_ = v1617
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1633 int32
	_ = v1633
	var v1642 int32
	_ = v1642
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1652 int32
	_ = v1652
	var v1674 int32
	_ = v1674
	var v1685 int32
	_ = v1685
	var v1687 int32
	_ = v1687
	var v1691 int32
	_ = v1691
	var v1696 int32
	_ = v1696
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1732 int32
	_ = v1732
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1751 int32
	_ = v1751
	var v1759 int32
	_ = v1759
	var v1768 int32
	_ = v1768
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1773 int32
	_ = v1773
	var v1776 int32
	_ = v1776
	var v1779 int32
	_ = v1779
	var v1786 int32
	_ = v1786
	var v1788 int32
	_ = v1788
	var v1791 int32
	_ = v1791
	var v1794 int32
	_ = v1794
	var v1795 int32
	_ = v1795
	var v1798 int32
	_ = v1798
	var v1801 int32
	_ = v1801
	var v1808 int32
	_ = v1808
	var v1815 int32
	_ = v1815
	var v1817 int64
	_ = v1817
	var v1819 int64
	_ = v1819
	var v1821 int32
	_ = v1821
	var v1823 int32
	_ = v1823
	var v1827 int32
	_ = v1827
	var v1842 int32
	_ = v1842
	var v1845 int64
	_ = v1845
	var v1847 int32
	_ = v1847
	var v1855 int32
	_ = v1855
	var v1866 int32
	_ = v1866
	var v1871 int32
	_ = v1871
	var v1883 int32
	_ = v1883
	var v1887 int32
	_ = v1887
	var v1902 int32
	_ = v1902
	var v1913 int32
	_ = v1913
	var v1922 int32
	_ = v1922
	var v1923 int32
	_ = v1923
	var v1925 int32
	_ = v1925
	var v1931 int32
	_ = v1931
	var v1940 int32
	_ = v1940
	var v1994 int32
	_ = v1994
	var v1997 int32
	_ = v1997
	var v2000 int32
	_ = v2000
	var v2003 int32
	_ = v2003
	var v2004 int32
	_ = v2004
	var v2008 int32
	_ = v2008
	var v2010 int32
	_ = v2010
	var v2017 int32
	_ = v2017
	var v2022 int32
	_ = v2022
	var v2025 int32
	_ = v2025
	var v2026 int32
	_ = v2026
	var v2030 int32
	_ = v2030
	var v2034 int32
	_ = v2034
	var v2036 int32
	_ = v2036
	var v2040 int32
	_ = v2040
	var v2041 int32
	_ = v2041
	var v2042 int32
	_ = v2042
	var v2043 int32
	_ = v2043
	var v2048 int32
	_ = v2048
	var v2049 int64
	_ = v2049
	var v2055 int32
	_ = v2055
	var v2057 int32
	_ = v2057
	var v2062 int64
	_ = v2062
	var v2065 int32
	_ = v2065
	var v2066 int64
	_ = v2066
	var v2068 int64
	_ = v2068
	var v2079 int64
	_ = v2079
	var v2081 int64
	_ = v2081
	var v2088 int64
	_ = v2088
	var v2093 int64
	_ = v2093
	var v2110 int32
	_ = v2110
	var v2112 int32
	_ = v2112
	var v2117 int32
	_ = v2117
	var v2121 int64
	_ = v2121
	var v2123 int64
	_ = v2123
	var v2127 int32
	_ = v2127
	var v2142 int32
	_ = v2142
	var v2144 int64
	_ = v2144
	var v2152 int64
	_ = v2152
	var v2156 int32
	_ = v2156
	var v2157 int32
	_ = v2157
	var v2158 int32
	_ = v2158
	var v2159 int32
	_ = v2159
	var v2162 int32
	_ = v2162
	var v2165 int32
	_ = v2165
	var v2168 int32
	_ = v2168
	var v2171 int32
	_ = v2171
	var v2172 int32
	_ = v2172
	var v2174 int32
	_ = v2174
	var v2179 int64
	_ = v2179
	var v2187 int32
	_ = v2187
	var v2188 int64
	_ = v2188
	var v2190 int32
	_ = v2190
	var v2195 int32
	_ = v2195
	var v2196 int32
	_ = v2196
	var v2197 int32
	_ = v2197
	var v2202 int32
	_ = v2202
	var v2209 int32
	_ = v2209
	var v2211 int32
	_ = v2211
	var v2216 int64
	_ = v2216
	var v2219 int32
	_ = v2219
	var v2220 int64
	_ = v2220
	var v2222 int64
	_ = v2222
	var v2231 int32
	_ = v2231
	var v2232 int32
	_ = v2232
	var v2238 int32
	_ = v2238
	var v2245 int32
	_ = v2245
	var v2247 int32
	_ = v2247
	var v2251 int32
	_ = v2251
	var v2252 int32
	_ = v2252
	var v2253 int32
	_ = v2253
	var v2257 int32
	_ = v2257
	var v2258 int32
	_ = v2258
	var v2260 int32
	_ = v2260
	var v2261 int32
	_ = v2261
	var v2264 int32
	_ = v2264
	var v2265 int32
	_ = v2265
	var v2271 int32
	_ = v2271
	var v2272 int32
	_ = v2272
	var v2275 int32
	_ = v2275
	var v2281 int32
	_ = v2281
	var v2282 int32
	_ = v2282
	var v2294 int32
	_ = v2294
	var v2295 int32
	_ = v2295
	var v2296 int32
	_ = v2296
	var v2306 int32
	_ = v2306
	var v2307 int32
	_ = v2307
	var v2308 int32
	_ = v2308
	var v2312 int32
	_ = v2312
	var v2324 int32
	_ = v2324
	var v2366 int32
	_ = v2366
	var v2367 int32
	_ = v2367
	var v2368 int32
	_ = v2368
	var v2371 int32
	_ = v2371
	var v2372 int32
	_ = v2372
	var v2380 int32
	_ = v2380
	var v2381 int32
	_ = v2381
	var v2384 int32
	_ = v2384
	var v2385 int32
	_ = v2385
	var v2388 int32
	_ = v2388
	var v2395 int32
	_ = v2395
	var v2396 int32
	_ = v2396
	var v2400 int32
	_ = v2400
	var v2401 int32
	_ = v2401
	var v2465 int32
	_ = v2465
	var v2517 int32
	_ = v2517
	var v2518 int32
	_ = v2518
	var v2520 int32
	_ = v2520
	var v2526 int32
	_ = v2526
	var v2531 int32
	_ = v2531
	var v2538 int32
	_ = v2538
	var v2539 int32
	_ = v2539
	var v2542 int32
	_ = v2542
	var v2599 int32
	_ = v2599
	var v2607 int32
	_ = v2607
	var v2608 int32
	_ = v2608
	var v2609 int32
	_ = v2609
	var v2614 int32
	_ = v2614
	var v2620 int32
	_ = v2620
	var v2627 int32
	_ = v2627
	var v2629 int32
	_ = v2629
	var v2633 int32
	_ = v2633
	var v2634 int32
	_ = v2634
	var v2635 int32
	_ = v2635
	var v2639 int32
	_ = v2639
	var v2640 int32
	_ = v2640
	var v2642 int32
	_ = v2642
	var v2643 int32
	_ = v2643
	var v2646 int32
	_ = v2646
	var v2647 int32
	_ = v2647
	var v2653 int32
	_ = v2653
	var v2654 int32
	_ = v2654
	var v2663 int32
	_ = v2663
	var v2664 int32
	_ = v2664
	var v2675 int32
	_ = v2675
	var v2676 int32
	_ = v2676
	var v2686 int32
	_ = v2686
	var v2687 int32
	_ = v2687
	var v2690 int32
	_ = v2690
	var v2691 int32
	_ = v2691
	var v2695 int32
	_ = v2695
	var v2698 int32
	_ = v2698
	var v2699 int32
	_ = v2699
	var v2703 int32
	_ = v2703
	var v2704 int32
	_ = v2704
	var v2705 int32
	_ = v2705
	var v2707 int32
	_ = v2707
	var v2710 int32
	_ = v2710
	var v2711 int32
	_ = v2711
	var v2712 int32
	_ = v2712
	var v2715 int32
	_ = v2715
	var v2717 int32
	_ = v2717
	var v2723 int32
	_ = v2723
	var v2735 int32
	_ = v2735
	var v2747 int32
	_ = v2747
	var v2759 int64
	_ = v2759
	var v2760 int64
	_ = v2760
	var v2764 int64
	_ = v2764
	var v2767 int32
	_ = v2767
	var v2769 int64
	_ = v2769
	var v2772 int32
	_ = v2772
	var v2774 int64
	_ = v2774
	var v2777 int32
	_ = v2777
	var v2779 int32
	_ = v2779
	var v2782 int32
	_ = v2782
	var v2786 int32
	_ = v2786
	var v2790 int32
	_ = v2790
	var v2792 int32
	_ = v2792
	var v2795 int32
	_ = v2795
	var v2797 int64
	_ = v2797
	var v2817 int64
	_ = v2817
	var v2822 int64
	_ = v2822
	var v2827 int64
	_ = v2827
	var v2835 int64
	_ = v2835
	var v2873, v2873__h uint64
	_, _ = v2873, v2873__h
	var v2874, v2874__h uint64
	_, _ = v2874, v2874__h
	var v2877 int64
	_ = v2877
	var v2915 int64
	_ = v2915
	var v2954, v2954__h uint64
	_, _ = v2954, v2954__h
	var v2957 int32
	_ = v2957
	var v2969 int32
	_ = v2969
	var v2971 int32
	_ = v2971
	var v2973 int32
	_ = v2973
	var v2975 int32
	_ = v2975
	var v2977 int32
	_ = v2977
	var v2982 int32
	_ = v2982
	var v2984 int32
	_ = v2984
	var v2989 int32
	_ = v2989
	var v2991 int32
	_ = v2991
	var v3003 int32
	_ = v3003
	var v3015 int32
	_ = v3015
	var v3027 int64
	_ = v3027
	var v3031 int32
	_ = v3031
	var v3033 int32
	_ = v3033
	var v3038 int32
	_ = v3038
	var v3040 int32
	_ = v3040
	var v3045 int32
	_ = v3045
	var v3047 int32
	_ = v3047
	var v3052 int32
	_ = v3052
	var v3056 int32
	_ = v3056
	var v3057 int32
	_ = v3057
	var v3061 int32
	_ = v3061
	var v3084 int32
	_ = v3084
	var v3118 int32
	_ = v3118
	var v3119 int32
	_ = v3119
	var v3120 int32
	_ = v3120
	var v3122 int32
	_ = v3122
	var v3124 int32
	_ = v3124
	var v3126 int32
	_ = v3126
	var v3128 int32
	_ = v3128
	var v3129 int32
	_ = v3129
	var v3133 int32
	_ = v3133
	var v3135 int32
	_ = v3135
	var v3140 int32
	_ = v3140
	var v3142 int32
	_ = v3142
	var v3147 int32
	_ = v3147
	var v3149 int32
	_ = v3149
	var v3154 int32
	_ = v3154
	var v3156 int32
	_ = v3156
	var v3161 int32
	_ = v3161
	var v3163 int32
	_ = v3163
	var v3167 int32
	_ = v3167
	var v3168 int32
	_ = v3168
	var v3175 int32
	_ = v3175
	var v3176 int32
	_ = v3176
	var v3177 int32
	_ = v3177
	var v3179 int32
	_ = v3179
	var v3183 int32
	_ = v3183
	var v3190 int32
	_ = v3190
	var v3234 int32
	_ = v3234
	var v3236 int32
	_ = v3236
	var v3237 int32
	_ = v3237
	var v3241 int32
	_ = v3241
	var v3242 int32
	_ = v3242
	var v3306 int32
	_ = v3306
	var v3307 int32
	_ = v3307
	var v3316 int32
	_ = v3316
	var v3317 int32
	_ = v3317
	var v3326 int32
	_ = v3326
	var v3327 int32
	_ = v3327
	var v3336 int32
	_ = v3336
	var v3337 int32
	_ = v3337
	var v3339 int32
	_ = v3339
	var v3340 int32
	_ = v3340
	var v3402, v3402__h uint64
	_, _ = v3402, v3402__h
	var v3405 int32
	_ = v3405
	var v3421 int32
	_ = v3421
	var v3461 int32
	_ = v3461
	var v3462 int32
	_ = v3462
	var v3463 int32
	_ = v3463
	var v3464 int32
	_ = v3464
	var v3465 int32
	_ = v3465
	var v3471 int32
	_ = v3471
	var v3524 int32
	_ = v3524
	var v3528 int32
	_ = v3528
	var v3532 int32
	_ = v3532
	var v3533 int32
	_ = v3533
	var v3537 int32
	_ = v3537
	var v3542 int32
	_ = v3542
	var v3545 int32
	_ = v3545
	var v3549 int32
	_ = v3549
	var v3550 int32
	_ = v3550
	var v3552 int32
	_ = v3552
	var v3608 int32
	_ = v3608
	var v3609 int32
	_ = v3609
	var v3664 int32
	_ = v3664
	var v3668 int32
	_ = v3668
	var v3669 int32
	_ = v3669
	var v3719 int32
	_ = v3719
	var v3721 int32
	_ = v3721
	var v3723 int32
	_ = v3723
	var v3725 int32
	_ = v3725
	var v3726 int32
	_ = v3726
	var v3730 int32
	_ = v3730
	var v3732 int32
	_ = v3732
	var v3737 int32
	_ = v3737
	var v3739 int32
	_ = v3739
	var v3744 int32
	_ = v3744
	var v3750 int32
	_ = v3750
	var v3751 int32
	_ = v3751
	var v3758 int32
	_ = v3758
	var v3759 int32
	_ = v3759
	var v3814 int64
	_ = v3814
	var v3815 int32
	_ = v3815
	var v3817 int32
	_ = v3817
	var v3818 int32
	_ = v3818
	var v3822 int32
	_ = v3822
	var v3823 int32
	_ = v3823
	var v3830 int32
	_ = v3830
	var v3831 int32
	_ = v3831
	var v3833 int32
	_ = v3833
	var v3834 int32
	_ = v3834
	var v3835 int32
	_ = v3835
	var v3838 int32
	_ = v3838
	var v3839 int32
	_ = v3839
	var v3840 int32
	_ = v3840
	var v3842 int32
	_ = v3842
	var v3843 int32
	_ = v3843
	var v3846 int32
	_ = v3846
	var v3847 int32
	_ = v3847
	var v3851 int32
	_ = v3851
	var v3852 int32
	_ = v3852
	var v3856 int32
	_ = v3856
	var v3860 int32
	_ = v3860
	var v3861 int32
	_ = v3861
	var v3868 int32
	_ = v3868
	var v3872 int32
	_ = v3872
	var v3909 int32
	_ = v3909
	var v3913 int32
	_ = v3913
	var v3914 int32
	_ = v3914
	var v3921 int32
	_ = v3921
	var v3925 int32
	_ = v3925
	var v3962 int32
	_ = v3962
	var v3964 int32
	_ = v3964
	var v3968 int32
	_ = v3968
	var v3969 int32
	_ = v3969
	var v3976 int32
	_ = v3976
	var v3980 int32
	_ = v3980
	var v4016 int32
	_ = v4016
	var v4019 int32
	_ = v4019
	var v4020 int32
	_ = v4020
	var v4024 int32
	_ = v4024
	var v4025 int32
	_ = v4025
	var v4029 int32
	_ = v4029
	var v4030 int32
	_ = v4030
	var v4032 int32
	_ = v4032
	var v4033 int32
	_ = v4033
	var v4035 int32
	_ = v4035
	var v4036 int32
	_ = v4036
	var v4038 int32
	_ = v4038
	var v4039 int32
	_ = v4039
	var v4043 int32
	_ = v4043
	var v4044 int32
	_ = v4044
	var v4048 int32
	_ = v4048
	var v4049 int32
	_ = v4049
	var v4051 int32
	_ = v4051
	var v4052 int32
	_ = v4052
	var v4055 int32
	_ = v4055
	var v4107 int32
	_ = v4107
	var v4108 int32
	_ = v4108
	var v4111 int32
	_ = v4111
	var v4115 int32
	_ = v4115
	var v4128 int32
	_ = v4128
	var v4169 int32
	_ = v4169
	var v4171 int32
	_ = v4171
	var v4173 int32
	_ = v4173
	var v4189 int32
	_ = v4189
	var v4192 int32
	_ = v4192
	v5 = int32(0)
	v54 = m.G0
	v56 = v54 - int32(624)
	m.G0 = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 596, 4)))
	if v59 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 120, 4)))
	v80 = int32(1)
	v84 = v60
	goto L4
L2:
	;
	v184 = int32(0)
	goto L3
L3:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 644, 4)))
	if v185 == int32(0) {
		v279 = v184
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 96, 4)))
	v118 = v116 & int32(16384)
	if base.Ui32(v59) <= base.Ui32(v80) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v184 = int32(base.Ui32(v118) >> (uint(int32(7)) % 32))
	goto L3
L6:
	;
	goto L5
L7:
	;
	if v118 == int32(0) {
		v80 = v80 + int32(1)
		v84 = v84 + int32(4)
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 672, 4)))
	v317 = F__Z12table2myisamP5TABLEPP12st_mi_keydefPP12st_columndefPj(m, l2, v56+int32(92), v56+int32(88), v56+int32(620))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	if v184 != 0 {
		v279 = v184
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v208 = int32(1)
	v212 = v188
	goto L12
L12:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v245 = v243 & int32(16384)
	if base.Ui32(v185) <= base.Ui32(v208) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v279 = int32(base.Ui32(v245) >> (uint(int32(7)) % 32))
	goto L9
L14:
	;
	goto L13
L15:
	;
	if v245 == int32(0) {
		v208 = v208 + int32(1)
		v212 = v212 + int32(120)
		goto L12
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	return int32(0)
L18:
	;
	if v317 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v323, v323__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v56, int32(72), v323, v323__h)
	base.Simd_p_v128_store(m, v56, int32(56), v323, v323__h)
	v329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 408, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 32, 8))) = v329
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 400, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 40, 8))) = v331
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 692, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 82, 1))) = uint8(base.B2i32(v333 == int32(0)))
	v337 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 416, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 56, 8))) = v329 * v337
	v340 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 8))) = v340
	v342 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 8))) = v342 - base.I64_extend_i32_u(base.B2i32(v342 != v340))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 300, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 80, 2))) = uint16(v349)
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18919068, 0, 1))))
	if v352 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v4189 = v56
	v4192 = v317
	goto L21
L21:
	;
	m.G0 = v4189 + int32(624)
	return v4192
L22:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 128, 4)))
	v388 = int32(8953159)
	v391 = F_fn_format(m, v56+int32(96), l1, v388, v388, int32(260))
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L17
	} else {
		goto L32
	}
L23:
	;
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 8))) = base.I64_rotl(v353, int64(32))
	goto L22
L24:
	;
	goto L25
L25:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 4)))
	if v358 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 2516, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 2472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4))) = int32(8717948)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v357, int32(1), int32(1618), v361, v56+int32(16))
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L17
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 64, 4)))
	if v371 == int32(0) {
		goto L22
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 2516, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 2472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(8717932)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v357, int32(1), int32(1618), v376, v56)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L17
	} else {
		goto L31
	}
L31:
	;
	goto L22
L32:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 644, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 92, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 620, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 4)))
	v399 = int32(2)
	v403 = int32(1)
	if v385&v403 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v416 = v279 | int32(68)
	goto L35
L34:
	;
	v416 = v279
	goto L35
L35:
	;
	v417 = v385&int32(16) | (int32(base.Ui32(v310)>>(uint(v399)%32))&int32(8) | (v310<<(uint(v403)%32)&v399 | v310&int32(64))) | v416
	v418 = int32(0)
	v420 = m.G0
	v422 = v420 - int32(5280)
	m.G0 = v422
	v425 = v56 + int32(24)
	if v425 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v395 != 0 {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v490 = v425
	v491 = v56 + int32(56)
	v492 = v56 + int32(32)
	v493 = v56 + int32(40)
	v494 = v56 + int32(72)
	v495 = v56 + int32(28)
	v496 = v56 + int32(64)
	v497 = v56 + int32(76)
	v498 = v56 + int32(48)
	v499 = v56 + int32(80)
	v500 = v56 + int32(82)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v446 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 116, 4))) = v446
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 120, 4))) = v446
	v450 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 104, 8))) = v450
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 96, 8))) = v450
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 88, 8))) = v450
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 80, 8))) = v450
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 72, 8))) = v450
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 64, 4))) = v446
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 60, 4))) = v446
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 56, 2))) = uint16(v446)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 54, 1))) = uint8(v446)
	v490 = v422 + int32(120)
	v491 = v422 + int32(80)
	v492 = v422 + int32(104)
	v493 = v422 + int32(96)
	v494 = v422 - int32(-64)
	v495 = v422 + int32(116)
	v496 = v422 + int32(72)
	v497 = v422 + int32(60)
	v498 = v422 + int32(88)
	v499 = v422 + int32(56)
	v500 = v422 + int32(54)
	goto L36
L40:
	;
	m.G0 = v422 + int32(5280)
	v4169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4128)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v4169
	v4171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4128)), 88, 4)))
	F_my_free(m, v4171)
	mBase = m.M
	v4173 = m.ExcPending
	if v4173 != 0 {
		goto L17
	} else {
		goto L542
	}
L41:
	;
	v513 = int32(0)
	base.MemoryFill(m, v422+int32(2392), v513, int32(840))
	v518 = v417 & int32(1)
	if v518 == v513 {
		v531 = v513
		goto L47
	} else {
		goto L48
	}
L42:
	;
	if base.Ui32(v393) < base.Ui32(int32(65)) {
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v505 = m.G1
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+int32(368))), 0, 4)))
	goto L46
L45:
	;
	goto L44
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4))) = int32(140)
	v4115 = int32(140)
	v4128 = v56
	goto L40
L47:
	;
	v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 8)))
	v533 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 8)))
	if base.Ui64(v532) < base.Ui64(v533) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4)))
	if v521&int32(32768) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v531 = v521 & int32(65653)
	goto L47
L50:
	;
	goto L51
L51:
	;
	v531 = v521 & int32(112)
	goto L47
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 8))) = v532
	goto L54
L53:
	;
	goto L54
L54:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999656, 0, 4)))
	v541 = F_my_malloc(m, v393<<(uint(int32(7))%32), int32(48))
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L17
	} else {
		goto L62
	}
L55:
	;
	F_my_free(m, v541)
	mBase = m.M
	v4107 = m.ExcPending
	if v4107 != 0 {
		goto L17
	} else {
		goto L540
	}
L56:
	;
	v4016 = m.G1
	v4019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4016+int32(368))), 0, 4)))
	goto L520
L57:
	;
	v3962 = F___pthread_mutex_unlock(m, int32(18968660))
	mBase = m.M
	v3964 = v3909
	v3968 = v3913
	v3969 = v3914
	v3976 = v3921
	v3980 = v3925
	goto L56
L58:
	;
	if v544 != 0 {
		v3964 = v3856
		v3968 = v3860
		v3969 = v3861
		v3976 = v3868
		v3980 = v3872
		goto L56
	} else {
		goto L519
	}
L59:
	;
	v3852 = int32(0)
	v3856 = v2112
	v3860 = v3852
	v3861 = v3851
	v3868 = v3852
	v3872 = v3852
	goto L58
L60:
	;
	v3856 = v2607
	v3860 = int32(1)
	v3861 = v2608
	v3868 = v2599
	v3872 = v2307
	goto L58
L61:
	;
	v3856 = v2690
	v3860 = int32(1)
	v3861 = v2608
	v3868 = v2686
	v3872 = v2307
	goto L58
L62:
	;
	if v541 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v544 = v417 & int32(256)
	v547 = v396
	v551 = v531
	v555 = v5
	v558 = v395
	v562 = v418
	v564 = v5
	v569 = v5
	v576 = v5
	v577 = v5
	v585 = v5
	goto L66
L64:
	;
	goto L65
L65:
	;
	v3843 = m.G1
	v3846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3843+int32(368))), 0, 4)))
	goto L518
L66:
	;
	v599 = v551 | int32(1024)
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547+int32(12))), 0, 1))))
	if v602 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v666&int32(7) != int32(1) {
		v768 = v665
		v775 = v666
		goto L98
	} else {
		goto L99
	}
L68:
	;
	v603 = v599
	goto L70
L69:
	;
	v603 = v551
	goto L70
L70:
	;
	v606 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547+int32(4))), 0, 2))))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 4)))
	switch v607 {
	case 0, 9:
		goto L73
	default:
		goto L74
	}
L71:
	;
	v671 = v606 + v569
	v675 = v558 - int32(1)
	if v675 != 0 {
		v547 = v547 + int32(36)
		v551 = v664
		v555 = v665
		v558 = v675
		v562 = v666
		v564 = v667
		v569 = v671
		v576 = v668
		v577 = v669
		v585 = v670
		goto L66
	} else {
		goto L97
	}
L72:
	;
	v664 = v658
	v665 = v663
	v666 = v562
	v667 = v660
	v668 = v576
	v669 = v661
	v670 = v662
	goto L71
L73:
	;
	v658 = v603
	v660 = v564
	v661 = v577
	v662 = v585
	v663 = v606 + v555
	goto L72
L74:
	;
	v609 = v562 + int32(1)
	if v607 == int32(4) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v613 = v576 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2704, 4))) = v613
	if v564 == int32(2147483647) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	if base.Ui32(v607) <= base.Ui32(int32(2)) {
		goto L84
	} else {
		goto L85
	}
L78:
	;
	v664 = v603
	v665 = v555
	v666 = v609
	v667 = int32(2147483647)
	v668 = v613
	v669 = v577
	v670 = v585
	goto L71
L79:
	;
	goto L80
L80:
	;
	if v606 == int32(12) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v664 = v603
	v665 = v555
	v666 = v609
	v667 = int32(2147483647)
	v668 = v613
	v669 = v577
	v670 = v585
	goto L71
L82:
	;
	goto L83
L83:
	;
	v664 = v603
	v665 = v555
	v666 = v609
	v667 = int32(1)<<(uint(v606<<(uint(int32(3))%32)+int32(-64))%32) + v564
	v668 = v613
	v669 = v577
	v670 = v585
	goto L71
L84:
	;
	if base.Ui32(int32(255)) < base.Ui32(v606) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	switch v607 - int32(3) {
	case 0:
		v664 = v603
		v665 = v555
		v666 = v609
		v667 = v564
		v668 = v576
		v669 = v577
		v670 = v585
		goto L71
	default:
		goto L73
	case 5:
		goto L93
	}
L87:
	;
	v635 = int32(2)
	goto L89
L88:
	;
	v635 = int32(1)
	goto L89
L89:
	;
	if v564 == int32(2147483647) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v639 = int32(2147483647)
	goto L92
L91:
	;
	v639 = v635 + v564
	goto L92
L92:
	;
	v664 = v603
	v665 = v555 + int32(1)
	v666 = v609
	v667 = v639
	v668 = v576
	v669 = v577
	v670 = v585
	goto L71
L93:
	;
	v645 = base.B2i32(base.Ui32(int32(256)) < base.Ui32(v606))
	v648 = int32(1)
	if base.Ui32(int32(256)) < base.Ui32(v606) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v652 = int32(3)
	goto L96
L95:
	;
	v652 = v648
	goto L96
L96:
	;
	v658 = v599
	v660 = v652 + v564
	v661 = v606 + v577 - v648
	v662 = v585 + v645
	v663 = v555 + int32(1)
	goto L72
L97:
	;
	goto L67
L98:
	;
	v816 = v664 | base.B2i32(v775|v417&int32(2) != int32(0))
	if v816&int32(1) != 0 {
		goto L107
	} else {
		goto L108
	}
L99:
	;
	v681 = v395 * int32(36)
	if v681 == int32(0) {
		v768 = v665
		v775 = v666
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v686 = v681
	goto L101
L101:
	;
	v737 = v686 + v396
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737-int32(36))), 0, 4)))
	if v740 != int32(3) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v768 = v665
	v775 = v666
	goto L98
L103:
	;
	v757 = v686 - int32(36)
	if v757 != 0 {
		v686 = v757
		goto L101
	} else {
		goto L106
	}
L104:
	;
	v745 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737-int32(32))), 0, 2))))
	if v745 != int32(1) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737-int32(36))), 0, 4))) = int32(0)
	v752 = int32(1)
	v768 = v665 + v752
	v775 = v666 - v752
	goto L98
L106:
	;
	goto L102
L107:
	;
	v821 = v816
	goto L109
L108:
	;
	v821 = v664 & int32(-34)
	goto L109
L109:
	;
	v823 = v417 & int32(4)
	v826 = v821 | v823<<(uint(int32(2))%32)
	v827 = int32(32)
	v833 = v417&int32(8) | v821&v827
	if v833 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v834 = v826 | v827
	goto L112
L111:
	;
	v834 = v826
	goto L112
L112:
	;
	if v834&int32(32) != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v839 = v834
	goto L115
L114:
	;
	v839 = v834 & int32(-1057)
	goto L115
L115:
	;
	if v821&int32(5) != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v849 = int32(0)
	goto L118
L117:
	;
	v849 = v669
	goto L118
L118:
	;
	v852 = int32(2147483647)
	if v667 != v852 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v857 = int32(33)
	v862 = v667 + v671 + v775 + base.B2i32(v839&v857 == v857)
	goto L121
L120:
	;
	v862 = v852
	goto L121
L121:
	;
	v867 = int32(base.Ui32(v775+int32(7)) >> (uint(int32(3)) % 32))
	v870 = v867 + v768 + v849 + base.B2i32(v833 != int32(0))
	v871 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 8)))
	v872 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 8)))
	if v872 == int64(0) {
		goto L132
	} else {
		goto L133
	}
L122:
	;
	v1016 = v839 | (v417<<(uint(int32(2))%32)&int32(512) | v417&int32(64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2512, 4))) = v541
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544308, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2524, 4))) = v422 + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2520, 4))) = v422 + int32(256)
	if v393 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L123:
	;
	v1002 = int64(-1)
	v1010 = base.I64_div_u_s(v1002<<(uint(base.I64_extend_i32_u(v999<<(uint(int32(3))%32)))%64)^v1002, base.I64_extend_i32_u(v870))
	v1012 = v1010
	v1013 = v999
	v1015 = base.B2i32(v942 == int32(0))
	goto L122
L124:
	;
	if v937 == int64(0) {
		v999 = v996
		goto L123
	} else {
		goto L170
	}
L125:
	;
	if base.Ui64(int64(65535)) < base.Ui64(v938) {
		goto L167
	} else {
		goto L168
	}
L126:
	;
	v973 = int32(1)
	if base.Ui64(int64(281474976710655)) < base.Ui64(v970) {
		goto L152
	} else {
		goto L153
	}
L127:
	;
	if v937 == int64(0) {
		v999 = v940
		goto L123
	} else {
		goto L151
	}
L128:
	;
	if base.Ui64(int64(1099511627775)) < base.Ui64(v938) {
		goto L144
	} else {
		goto L145
	}
L129:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 8))) = int64(-1)
	if v839&int32(5) == int32(0) {
		v970 = v871
		goto L126
	} else {
		goto L143
	}
L130:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544328, 0, 4)))
	v942 = v839 & int32(5)
	if v942 == int32(0) {
		goto L127
	} else {
		goto L140
	}
L131:
	;
	v935 = base.I64_div_u_s(v872, base.I64_extend_i32_u((int32(0)-v839&int32(1))&int32(3)+v870))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 8))) = v935
	v937 = v935
	v938 = v872
	goto L130
L132:
	;
	if v871 == int64(0) {
		goto L131
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	if v871 != int64(0) {
		v937 = v871
		v938 = v872
		goto L130
	} else {
		goto L139
	}
L135:
	;
	if v862 == int32(2147483647) {
		goto L129
	} else {
		goto L136
	}
L136:
	;
	v880 = v422 + int32(32)
	v881 = int64(0)
	v882 = base.I64_extend_i32_u(v862)
	v888 = int64(32)
	v889 = int64(base.Ui64(v882) >> (uint(v888) % 64))
	v891 = int64(base.Ui64(v871) >> (uint(v888) % 64))
	v894 = int64(4294967295)
	v895 = v882 & v894
	v897 = v871 & v894
	v898 = v895 * v897
	v902 = int64(base.Ui64(v898)>>(uint(v888)%64)) + v895*v891
	v909 = v897*v889 + v902&v894
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 8, 8))) = v871*v881 + v881*v882 + v889*v891 + int64(base.Ui64(v902)>>(uint(v888)%64)) + int64(base.Ui64(v909)>>(uint(v888)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 8))) = v898&v894 | v909<<(uint(v888)%64)
	goto L137
L137:
	;
	v920 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 40, 8)))
	if v920 != int64(0) {
		goto L129
	} else {
		goto L138
	}
L138:
	;
	v923 = v871 * v882
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 8))) = v923
	v937 = v871
	v938 = v923
	goto L130
L139:
	;
	goto L131
L140:
	;
	if v938 == int64(0) {
		v996 = v940
		goto L124
	} else {
		goto L141
	}
L141:
	;
	if base.Ui64(v938) <= base.Ui64(int64(281474976710655)) {
		goto L128
	} else {
		goto L142
	}
L142:
	;
	v996 = int32(7)
	goto L124
L143:
	;
	v1012 = v871
	v1013 = int32(7)
	v1015 = v5
	goto L122
L144:
	;
	v996 = int32(6)
	goto L124
L145:
	;
	goto L146
L146:
	;
	if base.Ui64(int64(4294967295)) < base.Ui64(v938) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v996 = int32(5)
	goto L124
L148:
	;
	goto L149
L149:
	;
	if base.Ui64(v938) <= base.Ui64(int64(16777215)) {
		goto L125
	} else {
		goto L150
	}
L150:
	;
	v996 = int32(4)
	goto L124
L151:
	;
	v970 = v937
	goto L126
L152:
	;
	v1012 = v970
	v1013 = int32(7)
	v1015 = v973
	goto L122
L153:
	;
	goto L154
L154:
	;
	if base.Ui64(int64(1099511627775)) < base.Ui64(v970) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v1012 = v970
	v1013 = int32(6)
	v1015 = v973
	goto L122
L156:
	;
	goto L157
L157:
	;
	if base.Ui64(int64(4294967295)) < base.Ui64(v970) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v1012 = v970
	v1013 = int32(5)
	v1015 = v973
	goto L122
L159:
	;
	goto L160
L160:
	;
	if base.Ui64(int64(16777215)) < base.Ui64(v970) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v1012 = v970
	v1013 = int32(4)
	v1015 = v973
	goto L122
L162:
	;
	goto L163
L163:
	;
	if base.Ui64(int64(65535)) < base.Ui64(v970) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v990 = int32(3)
	goto L166
L165:
	;
	v990 = int32(2)
	goto L166
L166:
	;
	v1012 = v970
	v1013 = v990
	v1015 = v973
	goto L122
L167:
	;
	v995 = int32(3)
	goto L169
L168:
	;
	v995 = int32(2)
	goto L169
L169:
	;
	v996 = v995
	goto L124
L170:
	;
	v1012 = v937
	v1013 = v996
	v1015 = v5
	goto L122
L171:
	;
	if base.Ui32(v1013) < base.Ui32(v671) {
		goto L290
	} else {
		goto L291
	}
L172:
	;
	v1994 = m.G1
	v1997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1994+int32(368))), 0, 4)))
	goto L288
L173:
	;
	v1883 = int32(base.Ui32(v1855) >> (uint(int32(10)) % 32))
	if v1883 == int32(0) {
		goto L275
	} else {
		goto L276
	}
L174:
	;
	v1842 = v1016
	v1845 = int64(0)
	v1847 = v418
	v1855 = v5
	v1866 = v5
	v1871 = v5
	goto L173
L175:
	;
	goto L176
L176:
	;
	v1036 = v394
	v1047 = v1016
	v1050 = int64(0)
	v1052 = v418
	v1060 = v5
	v1070 = v5
	v1071 = v5
	v1076 = v5
	goto L177
L177:
	;
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2520, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087+v1070<<(uint(int32(3))%32))), 0, 8))) = int64(-1)
	v1093 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 8, 1))))
	switch v1093 - int32(2) {
	case 0:
		goto L183
	default:
		goto L181
	case 2:
		goto L182
	}
L178:
	;
	v1842 = v1703
	v1845 = v1819
	v1847 = v1743
	v1855 = v1823
	v1866 = v1821
	v1871 = v1732
	goto L173
L179:
	;
	v1743 = v1696 + v1052
	v1744 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))))
	if v1744&int32(65) != int32(1) {
		goto L253
	} else {
		goto L254
	}
L180:
	;
	v1687 = v1642 & int32(65535)
	if base.Ui32(int32(32)) < base.Ui32(v1687) {
		goto L172
	} else {
		goto L252
	}
L181:
	;
	v1392 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))))
	if v1392&int32(2) == int32(0) {
		v1433 = v1392
		v1434 = v1047
		goto L210
	} else {
		goto L211
	}
L182:
	;
	v1233 = int32(138)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))) = uint16(v1233)
	v1235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 4, 2))))
	if v1235 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L183:
	;
	v1096 = int32(1024)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))) = uint16(v1096)
	if v518 != 0 {
		goto L186
	} else {
		goto L187
	}
L184:
	;
	v1227 = int32(5)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 4, 2))) = uint16(v1227)
	v1691 = v1013 + int32(32)
	v1696 = v1227
	v1703 = v1047
	v1704 = int32(1)
	v1709 = int32(0)
	v1710 = int32(32)
	v1732 = v1076
	goto L179
L185:
	;
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 32, 4)))
	v1113 = v1104
	v1114 = v1105 + int32(20)
	goto L190
L186:
	;
	v1098 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 4, 2))) = uint16(v1098)
	v1104 = v1098
	goto L185
L187:
	;
	goto L188
L188:
	;
	v1101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 4, 2))))
	if v1101 == int32(0) {
		goto L184
	} else {
		goto L189
	}
L189:
	;
	v1104 = v1101
	goto L185
L190:
	;
	v1161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 1))))
	if base.Ui32(int32(18)) < base.Ui32(v1161) {
		goto L172
	} else {
		goto L192
	}
L191:
	;
	goto L184
L192:
	;
	if int32(1)<<(uint(v1161)%32)&int32(327684) == int32(0) {
		goto L172
	} else {
		goto L193
	}
L193:
	;
	v1173 = v1113 - int32(1)
	if v1173 != 0 {
		v1113 = v1173
		v1114 = v1114 + int32(24)
		goto L190
	} else {
		goto L194
	}
L194:
	;
	goto L191
L195:
	;
	v1387 = int32(1)
	v1633 = v1013 + int32(258)
	v1642 = v1342
	v1645 = v1047 | int32(2)
	v1646 = v1387
	v1652 = int32(254)
	v1674 = v1076 + v1387
	v1685 = int32(-223)
	goto L180
L196:
	;
	v1342 = int32(0)
	goto L195
L197:
	;
	goto L198
L198:
	;
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 32, 4)))
	v1244 = int32(0)
	v1249 = v1239 + int32(22)
	v1253 = v1235
	goto L199
L199:
	;
	v1298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249-int32(2))), 0, 1))))
	if base.Ui32(int32(17)) < base.Ui32(v1298) {
		goto L172
	} else {
		goto L201
	}
L200:
	;
	v1342 = v1324
	goto L195
L201:
	;
	if int32(1)<<(uint(v1298)%32)&int32(163842) == int32(0) {
		goto L172
	} else {
		goto L202
	}
L202:
	;
	v1308 = v1249 - int32(8)
	v1309 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 2))))
	if v1309&int32(32) != 0 {
		v1324 = v1253
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v1328 = v1244 + int32(1)
	if base.Ui32(v1328) < base.Ui32(v1324&int32(65535)) {
		v1244 = v1328
		v1249 = v1249 + int32(24)
		v1253 = v1324
		goto L199
	} else {
		goto L209
	}
L204:
	;
	switch v1298 - int32(15) {
	case 0, 2:
		goto L205
	default:
		v1324 = v1253
		goto L203
	}
L205:
	;
	v1315 = v1309 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 2))) = uint16(v1315)
	if v1298 == int32(15) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v1321 = int32(1)
	goto L208
L207:
	;
	v1321 = int32(2)
	goto L208
L208:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 0, 1))) = uint8(v1321)
	v1323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 4, 2))))
	v1324 = v1323
	goto L203
L209:
	;
	goto L200
L210:
	;
	if v1433&int32(16) == int32(0) {
		goto L218
	} else {
		goto L219
	}
L211:
	;
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 32, 4)))
	v1398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 14, 2))))
	if v1398&int32(1) == int32(0) {
		v1411 = v1397
		v1412 = v1398
		goto L212
	} else {
		goto L213
	}
L212:
	;
	if v1412&int32(41) == int32(0) {
		goto L215
	} else {
		goto L216
	}
L213:
	;
	v1403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 20, 1))))
	if v1403 != int32(7) {
		v1411 = v1397
		v1412 = v1398
		goto L212
	} else {
		goto L214
	}
L214:
	;
	v1407 = v1398 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 14, 2))) = uint16(v1407)
	v1409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 32, 4)))
	v1410 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1409)), 14, 2))))
	v1411 = v1409
	v1412 = v1410
	goto L212
L215:
	;
	v1417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))))
	v1421 = v1417&int32(-43) | int32(40)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))) = uint16(v1421)
	v1433 = v1421
	v1434 = v1047
	goto L210
L216:
	;
	goto L217
L217:
	;
	v1423 = int32(2)
	v1424 = v1412 | v1423
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 14, 2))) = uint16(v1424)
	v1426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))))
	v1428 = v1426 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))) = uint16(v1428)
	v1433 = v1428
	v1434 = v1047 | v1423
	goto L210
L218:
	;
	v1449 = int32(base.Ui32(v1433)>>(uint(int32(4))%32))&int32(2) | v1434
	v1450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 4, 2))))
	if v1450 == int32(0) {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	v1443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 1))))
	if v1443 == int32(0) {
		goto L218
	} else {
		goto L220
	}
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2700, 4))) = v1070 + int32(1)
	goto L218
L221:
	;
	v1453 = int32(0)
	v1691 = v1013
	v1696 = v1453
	v1703 = v1449
	v1704 = v1453
	v1709 = v1453
	v1710 = v1453
	v1732 = v1076
	goto L179
L222:
	;
	goto L223
L223:
	;
	v1457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 32, 4)))
	v1460 = int32(0)
	v1464 = v1013
	v1469 = v1457 + int32(22)
	v1476 = v1449
	v1477 = v1460
	v1483 = v1460
	v1494 = v1460
	goto L224
L224:
	;
	v1517 = v1469 - int32(8)
	v1518 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 2))))
	v1521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469-int32(2))), 0, 1))))
	if base.Ui32(int32(18)) < base.Ui32(v1521) {
		v1549 = v1518
		goto L226
	} else {
		goto L227
	}
L225:
	;
	v1633 = v1623
	v1642 = v1629
	v1645 = v1624
	v1646 = v1605
	v1652 = v1606
	v1674 = v1076
	v1685 = int32(0)
	goto L180
L226:
	;
	if v1549&int32(1) == int32(0) {
		v1574 = v1476
		v1575 = v1477
		v1576 = v1483
		goto L236
	} else {
		goto L237
	}
L227:
	;
	v1525 = int32(1) << (uint(v1521) % 32)
	if v1525&int32(32632) == int32(0) {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	if v1525&int32(491520) == int32(0) {
		v1549 = v1518
		goto L226
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	v1547 = v1518 | int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 2))) = uint16(v1547)
	v1549 = v1547
	goto L226
L231:
	;
	if v1518&int32(32) != 0 {
		v1549 = v1518
		goto L226
	} else {
		goto L232
	}
L232:
	;
	v1537 = v1518 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 2))) = uint16(v1537)
	if base.I32_extend8_s(v1521) < int32(17) {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v1544 = int32(1)
	goto L235
L234:
	;
	v1544 = int32(2)
	goto L235
L235:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 0, 1))) = uint8(v1544)
	v1549 = v1537
	goto L226
L236:
	;
	v1577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 1))))
	if v1577&int32(40) == int32(0) {
		goto L242
	} else {
		goto L243
	}
L237:
	;
	v1555 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))))
	v1557 = v1555 | int32(12)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))) = uint16(v1557)
	v1560 = v1476 | int32(2)
	v1563 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469-int32(6))), 0, 2))))
	v1564 = v1483 + v1563
	if base.Ui32(v1563) < base.Ui32(int32(255)) {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v1574 = v1560
	v1575 = v1477 + int32(1)
	v1576 = v1564
	goto L236
L239:
	;
	goto L240
L240:
	;
	v1574 = v1560
	v1575 = v1477 + int32(3)
	v1576 = v1564 + int32(2)
	goto L236
L241:
	;
	v1607 = v1464 + v1603
	v1610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469-int32(1))), 0, 1))))
	if v1610 != 0 {
		goto L248
	} else {
		goto L249
	}
L242:
	;
	v1584 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469-int32(6))), 0, 2))))
	v1603 = v1584
	v1604 = v1574
	v1605 = v1575
	v1606 = v1576
	goto L241
L243:
	;
	goto L244
L244:
	;
	v1585 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))))
	v1587 = v1585 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))) = uint16(v1587)
	v1590 = v1574 | int32(2)
	v1593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469-int32(6))), 0, 2))))
	v1594 = v1576 + v1593
	if base.Ui32(v1593) < base.Ui32(int32(255)) {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	v1603 = v1593
	v1604 = v1590
	v1605 = v1575 + int32(1)
	v1606 = v1594
	goto L241
L246:
	;
	goto L247
L247:
	;
	v1603 = v1593
	v1604 = v1590
	v1605 = v1575 + int32(3)
	v1606 = v1594 + int32(2)
	goto L241
L248:
	;
	v1611 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 2))))
	v1613 = v1611 | int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 2))) = uint16(v1613)
	v1615 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))))
	v1617 = v1615 | int32(72)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 6, 2))) = uint16(v1617)
	v1623 = v1607 + int32(1)
	v1624 = v1604 | int32(2)
	goto L250
L249:
	;
	v1623 = v1607
	v1624 = v1604
	goto L250
L250:
	;
	v1628 = v1494 + int32(1)
	v1629 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 4, 2))))
	if base.Ui32(v1628) < base.Ui32(v1629) {
		v1464 = v1623
		v1469 = v1469 + int32(24)
		v1476 = v1624
		v1477 = v1605
		v1483 = v1606
		v1494 = v1628
		goto L224
	} else {
		goto L251
	}
L251:
	;
	goto L225
L252:
	;
	v1691 = v1633
	v1696 = v1687
	v1703 = v1645
	v1704 = v1646
	v1709 = v1685
	v1710 = v1652
	v1732 = v1674
	goto L179
L253:
	;
	v1759 = v1691 + v1704
	v1768 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 10, 2))))
	if v1768 != 0 {
		goto L257
	} else {
		goto L258
	}
L254:
	;
	if v1743 == int32(0) {
		goto L253
	} else {
		goto L255
	}
L255:
	;
	v1751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1751+v1743<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(1)
	goto L253
L256:
	;
	if base.Ui32(v1788) <= base.Ui32(int32(1024)) {
		goto L260
	} else {
		goto L261
	}
L257:
	;
	v1769 = int32(1)
	v1770 = v1768 - v1769
	v1773 = int32(base.Ui32(v1770)>>(uint(v1769)%32)) | v1770
	v1776 = int32(base.Ui32(v1773)>>(uint(int32(2))%32)) | v1773
	v1779 = int32(base.Ui32(v1776)>>(uint(int32(4))%32)) | v1776
	v1788 = int32(base.Ui32(v1779)>>(uint(int32(8))%32)) | v1779 + v1769
	goto L256
L258:
	;
	goto L259
L259:
	;
	v1786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544308, 0, 4)))
	v1788 = v1786
	goto L256
L260:
	;
	v1791 = int32(1024)
	goto L262
L261:
	;
	v1791 = v1788
	goto L262
L262:
	;
	if base.Ui32(int32(16384)) <= base.Ui32(v1791) {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	v1794 = int32(16384)
	goto L265
L264:
	;
	v1794 = v1791
	goto L265
L265:
	;
	v1795 = base.I32_div_u_s((v1759+(v1013+v1709))<<(uint(int32(2))%32)+int32(27), v1794)
	v1798 = (v1795 + int32(1)) * v1794
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 10, 2))) = uint16(v1798)
	v1801 = v1798 & int32(65535)
	if base.Ui32(int32(16384)) < base.Ui32(v1801) {
		goto L172
	} else {
		goto L266
	}
L266:
	;
	if base.Ui32(int32(1207)) < base.Ui32(v1759) {
		goto L172
	} else {
		goto L267
	}
L267:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 18, 2))) = uint16(v1759)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 14, 2))) = uint16(v1691)
	v1808 = v1759 - v1710
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 16, 2))) = uint16(v1808)
	v1815 = base.I32_div_u_s(v1801-int32(5), v1759<<(uint(int32(1))%32))
	v1817 = base.I64_div_u_s(v1012, base.I64_extend_i32_u(v1815))
	v1819 = base.I64_extend_i32_u(v1801)*v1817 + v1050
	if base.Ui32(v1071) < base.Ui32(v1759) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v1821 = v1759
	goto L270
L269:
	;
	v1821 = v1071
	goto L270
L270:
	;
	if base.Ui32(v1801) < base.Ui32(v1060) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1823 = v1060
	goto L273
L272:
	;
	v1823 = v1801
	goto L273
L273:
	;
	v1827 = v1070 + int32(1)
	if v1827 != v393 {
		v1036 = v1036 + int32(68)
		v1047 = v1703
		v1050 = v1819
		v1052 = v1743
		v1060 = v1823
		v1070 = v1827
		v1071 = v1821
		v1076 = v1732
		goto L177
	} else {
		goto L274
	}
L274:
	;
	goto L178
L275:
	;
	v1902 = (v1883+v393)<<(uint(int32(3))%32) + v1847<<(uint(int32(2))%32) + int32(176)
	v1913 = v1902 + (v395*int32(7) + v393*int32(12)) + v1847*int32(18) + int32(100)
	if base.Ui32(v1913) < base.Ui32(int32(65536)) {
		goto L171
	} else {
		goto L278
	}
L276:
	;
	v1887 = v1883 << (uint(int32(3)) % 32)
	if v1887 == int32(0) {
		goto L275
	} else {
		goto L277
	}
L277:
	;
	base.MemoryFill(m, v422+int32(128), int32(255), v1887)
	goto L275
L278:
	;
	v1922 = v391
	v1923 = v391 - int32(1)
	goto L280
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = v1923 - v391 + int32(1) + v391
	F_my_printf_error(m, int32(140), int32(8833243), int32(0), v422)
	mBase = m.M
	v1940 = m.ExcPending
	if v1940 != 0 {
		goto L17
	} else {
		goto L287
	}
L280:
	;
	v1925 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1922)), 0, 1))))
	if v1925 != int32(47) {
		goto L283
	} else {
		goto L284
	}
L282:
	;
	v1922 = v1922 + int32(1)
	v1923 = v1931
	goto L280
L283:
	;
	if v1925 != 0 {
		v1931 = v1923
		goto L282
	} else {
		goto L286
	}
L284:
	;
	goto L285
L285:
	;
	v1931 = v1922
	goto L282
L286:
	;
	goto L279
L287:
	;
	goto L172
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1997)), 0, 4))) = int32(140)
	v2000 = m.G1
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+int32(368))), 0, 4)))
	goto L289
L289:
	;
	v2004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2003)), 0, 4)))
	v4055 = v2004
	goto L55
L290:
	;
	v2008 = v671
	goto L292
L291:
	;
	v2008 = v1013 + int32(1)
	goto L292
L292:
	;
	v2010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4)))
	v2017 = v2010<<(uint(int32(16))%32)>>(uint(int32(31))%32)&int32(32772) | v1842
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4))) = v2017
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2400, 4))) = int32(1677766656)
	v2022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544288, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2392, 4))) = v2022
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2399, 1))) = uint8(v1913)
	v2025 = int32(8)
	v2026 = int32(base.Ui32(v1913) >> (uint(v2025) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2398, 1))) = uint8(v2026)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2405, 1))) = uint8(v1902)
	v2030 = int32(base.Ui32(v1902) >> (uint(v2025) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2404, 1))) = uint8(v2030)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2397, 1))) = uint8(v2017)
	v2034 = int32(base.Ui32(v2017) >> (uint(v2025) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2396, 1))) = uint8(v2034)
	v2036 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 2))))
	if v2036 == int32(0) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v2040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521860, 0, 4)))
	v2041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2040)), 0, 4)))
	v2042 = v2041
	goto L295
L294:
	;
	v2042 = v2036
	goto L295
L295:
	;
	if v1015 != 0 {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v2043 = v2008
	goto L298
L297:
	;
	v2043 = v671 + v670
	goto L298
L298:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2480, 8))) = int64(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2413, 1))) = uint8(v1883)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2412, 1))) = uint8(v2042)
	v2048 = F_getpid(m)
	mBase = m.M
	v2049 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2500, 8))) = v2049
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2496, 4))) = v2048
	v2055 = m.G0
	v2057 = v2055 - int32(16)
	m.G0 = v2057
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 8, 8))) = v2049
	v2062 = int64(1000000000)
	v2065 = F___wasi_clock_time_get(m, int32(0), v2062, v2057+int32(8))
	mBase = m.M
	v2066 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 8, 8)))
	v2068 = base.I64_div_u_s(v2066, v2062)
	goto L301
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4))) = v1013
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2584, 4))) = int32(65535)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2552, 4))) = uint32(v2068)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2952, 4))) = v1842
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2688, 4))) = v1013
	v2079 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2488, 8))) = v2079
	v2081 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 8)))
	v2088 = int64(base.Ui64(v1845+base.I64_extend_i32_u(v1855*v393<<(uint(int32(4))%32))) >> (uint(int64(10)) % 64))
	if base.Ui64(v2088) < base.Ui64(v2081) {
		v2093 = v2081
		goto L304
	} else {
		goto L305
	}
L301:
	;
	goto L302
L302:
	;
	m.G0 = v2057 + int32(16)
	goto L299
L303:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2696, 4))) = v393
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2410, 1))) = uint8(v393)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2692, 4))) = v2112
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2414, 1))) = uint8(v1871)
	v2117 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2411, 1))) = uint8(v2117)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2672, 4))) = v862
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2660, 4))) = v671
	v2121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2640, 8))) = v2121
	v2123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2648, 8))) = v2123
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2407, 1))) = uint8(v1847)
	v2127 = int32(base.Ui32(v1847) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2406, 1))) = uint8(v2127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2409, 1))) = uint8(v2117)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2408, 1))) = uint8(v2117)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2716, 4))) = (v1866 + int32(11)) & int32(-8)
	v2142 = int32(base.Ui32(v1842)>>(uint(int32(5))%32))&int32(1) + v2043
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2664, 4))) = v2142
	v2144 = int64(-1)
	if base.Ui32(int32(64)) <= base.Ui32(v393) {
		goto L314
	} else {
		goto L315
	}
L304:
	;
	if base.Ui64(int64(281474976710655)) < base.Ui64(v2093) {
		v2112 = int32(7)
		goto L303
	} else {
		goto L307
	}
L305:
	;
	if v2088 != int64(0) {
		v2093 = v2088
		goto L304
	} else {
		goto L306
	}
L306:
	;
	v2112 = int32(3)
	goto L303
L307:
	;
	if base.Ui64(int64(1099511627775)) < base.Ui64(v2093) {
		v2112 = int32(6)
		goto L303
	} else {
		goto L308
	}
L308:
	;
	if base.Ui64(int64(4294967295)) < base.Ui64(v2093) {
		v2112 = int32(5)
		goto L303
	} else {
		goto L309
	}
L309:
	;
	if base.Ui64(int64(16777215)) < base.Ui64(v2093) {
		v2112 = int32(4)
		goto L303
	} else {
		goto L310
	}
L310:
	;
	if base.Ui64(int64(65535)) < base.Ui64(v2093) {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v2110 = int32(3)
	goto L313
L312:
	;
	v2110 = int32(2)
	goto L313
L313:
	;
	v2112 = v2110
	goto L303
L314:
	;
	v2152 = v2144
	goto L316
L315:
	;
	v2152 = v2144<<(uint(base.I64_extend_i32_u(v393))%64) ^ v2144
	goto L316
L316:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2544, 8))) = v2152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2712, 4))) = v1855
	v2156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544308, 0, 4)))
	if v1855 != 0 {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	v2157 = v1855
	goto L319
L318:
	;
	v2157 = v2156
	goto L319
L319:
	;
	v2158 = int32(1)
	v2159 = v2157 - v2158
	v2162 = int32(base.Ui32(v2159)>>(uint(v2158)%32)) | v2159
	v2165 = int32(base.Ui32(v2162)>>(uint(int32(2))%32)) | v2162
	v2168 = int32(base.Ui32(v2165)>>(uint(int32(4))%32)) | v2165
	v2171 = int32(base.Ui32(v2168)>>(uint(int32(8))%32)) | v2168
	v2172 = int32(16)
	v2174 = int32(base.Ui32(v2171)>>(uint(v2172)%32)) | v2171
	v2179 = base.I64_extend_i32_u((v2174 + v1913) & (v2174 ^ int32(-1)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2608, 8))) = v2179
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2448, 8))) = v2179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2708, 4))) = v867
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2668, 4))) = v870
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2680, 4))) = v395
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2684, 4))) = v775
	v2187 = v1842 & v2172
	if v2187 != 0 {
		goto L320
	} else {
		goto L321
	}
L320:
	;
	v2188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2616, 8))) = v2188
	goto L322
L321:
	;
	goto L322
L322:
	;
	v2190 = int32(20)
	if base.Ui32(v2142) <= base.Ui32(v2190) {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v2195 = v2190
	goto L325
L324:
	;
	v2195 = v2142
	goto L325
L325:
	;
	v2196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2704, 4)))
	if v2196 != 0 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v2197 = v2190
	goto L328
L327:
	;
	v2197 = v2195
	goto L328
L328:
	;
	if base.Ui32(v2142-int32(17)) < base.Ui32(int32(-20)) {
		goto L329
	} else {
		goto L330
	}
L329:
	;
	v2202 = v2190
	goto L331
L330:
	;
	v2202 = v2197
	goto L331
L331:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2676, 4))) = v2202
	if v518 == int32(0) {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	v2209 = m.G0
	v2211 = v2209 - int32(16)
	m.G0 = v2211
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2211)), 8, 8))) = int64(0)
	v2216 = int64(1000000000)
	v2219 = F___wasi_clock_time_get(m, int32(0), v2216, v2211+int32(8))
	mBase = m.M
	v2220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2211)), 8, 8)))
	v2222 = base.I64_div_u_s(v2220, v2216)
	goto L337
L333:
	;
	goto L334
L334:
	;
	if v544 == int32(0) {
		goto L339
	} else {
		goto L340
	}
L335:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2560, 8))) = v2222
	goto L334
L337:
	;
	goto L338
L338:
	;
	m.G0 = v2211 + int32(16)
	goto L335
L339:
	;
	v2231 = F___pthread_mutex_lock(m, int32(18968660))
	mBase = m.M
	goto L341
L340:
	;
	goto L341
L341:
	;
	v2232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4)))
	if v2232 != 0 {
		goto L343
	} else {
		goto L344
	}
L342:
	;
	if v544 != 0 {
		goto L370
	} else {
		goto L371
	}
L343:
	;
	if v2187 != 0 {
		goto L347
	} else {
		goto L348
	}
L344:
	;
	goto L345
L345:
	;
	if v544 != 0 {
		goto L365
	} else {
		goto L366
	}
L346:
	;
	v2281 = F_fn_format(m, v422+int32(4256), v391, int32(8953159), int32(8764617), int32(70))
	mBase = m.M
	v2282 = m.ExcPending
	if v2282 != 0 {
		goto L17
	} else {
		goto L363
	}
L347:
	;
	v2238 = F_strlen(m, v2232)
	mBase = m.M
	v2245 = v2238 + int32(1)
	goto L352
L348:
	;
	goto L349
L349:
	;
	v2271 = F_fn_format(m, v422+int32(4768), v2232, int32(8953159), int32(8764617), int32(102))
	mBase = m.M
	v2272 = m.ExcPending
	if v2272 != 0 {
		goto L17
	} else {
		goto L361
	}
L350:
	;
	if v2257 != 0 {
		goto L356
	} else {
		goto L357
	}
L351:
	;
	goto L350
L352:
	;
	v2247 = int32(0)
	if v2245 == v2247 {
		v2257 = v2247
		goto L351
	} else {
		goto L354
	}
L353:
	;
	v2257 = v2252
	goto L351
L354:
	;
	v2251 = v2245 - int32(1)
	v2252 = v2251 + v2232
	v2253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2252)), 0, 1))))
	if v2253 != int32(47) {
		v2245 = v2251
		goto L352
	} else {
		goto L355
	}
L355:
	;
	goto L353
L356:
	;
	v2258 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2257)), 0, 1))) = uint8(v2258)
	v2260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4)))
	v2261 = v2260
	goto L358
L357:
	;
	v2261 = v2232
	goto L358
L358:
	;
	v2264 = F_fn_format(m, v422+int32(4768), v391, v2261, int32(8764617), int32(103))
	mBase = m.M
	v2265 = m.ExcPending
	if v2265 != 0 {
		goto L17
	} else {
		goto L359
	}
L359:
	;
	if v2264 != 0 {
		v2275 = v2257
		goto L346
	} else {
		goto L360
	}
L360:
	;
	v3851 = v2257
	goto L59
L361:
	;
	if v2271 == int32(0) {
		v3851 = v1913
		goto L59
	} else {
		goto L362
	}
L362:
	;
	v2275 = v1913
	goto L346
L363:
	;
	if v2281 == int32(0) {
		v3851 = v2275
		goto L59
	} else {
		goto L364
	}
L364:
	;
	v2306 = v2275
	v2307 = v422 + int32(4256)
	v2308 = int32(16)
	goto L342
L365:
	;
	v2294 = int32(70)
	goto L367
L366:
	;
	v2294 = int32(102)
	goto L367
L367:
	;
	v2295 = F_fn_format(m, v422+int32(4768), v391, int32(8953159), int32(8764617), v2294)
	mBase = m.M
	v2296 = m.ExcPending
	if v2296 != 0 {
		goto L17
	} else {
		goto L368
	}
L368:
	;
	if v2295 == int32(0) {
		v3851 = v1913
		goto L59
	} else {
		goto L369
	}
L369:
	;
	v2306 = v1913
	v2307 = int32(0)
	v2308 = v417<<(uint(int32(4))%32)&int32(256) ^ int32(272)
	goto L342
L370:
	;
	v2599 = int32(0)
	if v823 != 0 {
		goto L402
	} else {
		goto L403
	}
L371:
	;
	v2312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999636, 0, 4)))
	if v2312 != 0 {
		goto L373
	} else {
		goto L374
	}
L372:
	;
	if v2465 == int32(0) {
		goto L370
	} else {
		goto L391
	}
L373:
	;
	v2324 = v2312
	goto L376
L374:
	;
	goto L375
L375:
	;
	v2465 = int32(0)
	goto L372
L376:
	;
	v2366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2324)), 8, 4)))
	v2367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2366)), 0, 4)))
	v2368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2367)), 456, 4)))
	v2371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+int32(4768))), 0, 1))))
	v2372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2368)), 0, 1))))
	if v2372 == int32(0) {
		v2395 = v2371
		v2396 = v2372
		goto L379
	} else {
		goto L380
	}
L377:
	;
	goto L375
L378:
	;
	if v2396-v2395 == int32(0) {
		goto L386
	} else {
		goto L387
	}
L379:
	;
	goto L378
L380:
	;
	if v2371 != v2372 {
		v2395 = v2371
		v2396 = v2372
		goto L379
	} else {
		goto L381
	}
L381:
	;
	v2380 = v2368 + int32(1)
	v2381 = v422 + int32(4769)
	goto L382
L382:
	;
	v2384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2381)), 0, 1))))
	v2385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2380)), 0, 1))))
	if v2385 == int32(0) {
		v2395 = v2384
		v2396 = v2385
		goto L379
	} else {
		goto L384
	}
L383:
	;
	v2395 = v2384
	v2396 = v2385
	goto L379
L384:
	;
	v2388 = int32(1)
	if v2384 == v2385 {
		v2380 = v2380 + v2388
		v2381 = v2381 + v2388
		goto L382
	} else {
		goto L385
	}
L385:
	;
	goto L383
L386:
	;
	v2400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2367)), 556, 4)))
	if v2400 != 0 {
		v2465 = v2366
		goto L372
	} else {
		goto L389
	}
L387:
	;
	goto L388
L388:
	;
	v2401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2324)), 4, 4)))
	if v2401 != 0 {
		v2324 = v2401
		goto L376
	} else {
		goto L390
	}
L389:
	;
	goto L388
L390:
	;
	goto L377
L391:
	;
	v2517 = v391
	v2518 = v391 - int32(1)
	goto L393
L392:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 16, 4))) = v2518 - v391 + int32(1) + v391
	v2531 = int32(0)
	F_my_printf_error(m, int32(156), int32(8858357), v2531, v422+int32(16))
	mBase = m.M
	v2538 = m.ExcPending
	if v2538 != 0 {
		goto L17
	} else {
		goto L400
	}
L393:
	;
	v2520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2517)), 0, 1))))
	if v2520 != int32(47) {
		goto L396
	} else {
		goto L397
	}
L395:
	;
	v2517 = v2517 + int32(1)
	v2518 = v2526
	goto L393
L396:
	;
	if v2520 != 0 {
		v2526 = v2518
		goto L395
	} else {
		goto L399
	}
L397:
	;
	goto L398
L398:
	;
	v2526 = v2517
	goto L395
L399:
	;
	goto L392
L400:
	;
	v2539 = m.G1
	v2542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2539+int32(368))), 0, 4)))
	goto L401
L401:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2542)), 0, 4))) = int32(156)
	v3909 = v2112
	v3913 = v2531
	v3914 = v2306
	v3921 = int32(0)
	v3925 = v2307
	goto L57
L402:
	;
	v2607 = v544<<(uint(int32(6))%32) ^ int32(352370688)
	goto L404
L403:
	;
	v2607 = int32(335577088)
	goto L404
L404:
	;
	v2608 = F_my_create_with_symlink(m, v2307, v422+int32(4768), v2607, v2308)
	mBase = m.M
	v2609 = m.ExcPending
	if v2609 != 0 {
		goto L17
	} else {
		goto L405
	}
L405:
	;
	if v2608 < int32(0) {
		goto L406
	} else {
		goto L407
	}
L406:
	;
	v3856 = v2607
	v3860 = int32(0)
	v3861 = v2608
	v3868 = v2599
	v3872 = v2307
	goto L58
L407:
	;
	goto L408
L408:
	;
	if v518 != 0 {
		goto L409
	} else {
		goto L410
	}
L409:
	;
	v2695 = v2607
	v2698 = v2599
	v2699 = int32(1)
	goto L411
L410:
	;
	v2614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	if v2614 != 0 {
		goto L413
	} else {
		goto L414
	}
L411:
	;
	v2703 = F_mi_state_info_write(m, v2608, v422+int32(2392), int32(2))
	mBase = m.M
	v2704 = m.ExcPending
	if v2704 != 0 {
		goto L17
	} else {
		goto L439
	}
L412:
	;
	v2690 = F_my_create_with_symlink(m, v2686, v422+int32(3744), v2607, v2687)
	mBase = m.M
	v2691 = m.ExcPending
	if v2691 != 0 {
		goto L17
	} else {
		goto L437
	}
L413:
	;
	if v2187 != 0 {
		goto L417
	} else {
		goto L418
	}
L414:
	;
	goto L415
L415:
	;
	v2675 = F_fn_format(m, v422+int32(3744), v391, int32(8953159), int32(8785391), int32(70))
	mBase = m.M
	v2676 = m.ExcPending
	if v2676 != 0 {
		goto L17
	} else {
		goto L435
	}
L416:
	;
	v2663 = F_fn_format(m, v422+int32(3232), v391, int32(8953159), int32(8785391), int32(70))
	mBase = m.M
	v2664 = m.ExcPending
	if v2664 != 0 {
		goto L17
	} else {
		goto L433
	}
L417:
	;
	v2620 = F_strlen(m, v2614)
	mBase = m.M
	v2627 = v2620 + int32(1)
	goto L422
L418:
	;
	goto L419
L419:
	;
	v2653 = F_fn_format(m, v422+int32(3744), v2614, int32(8953159), int32(8785391), int32(70))
	mBase = m.M
	v2654 = m.ExcPending
	if v2654 != 0 {
		goto L17
	} else {
		goto L431
	}
L420:
	;
	if v2639 != 0 {
		goto L426
	} else {
		goto L427
	}
L421:
	;
	goto L420
L422:
	;
	v2629 = int32(0)
	if v2627 == v2629 {
		v2639 = v2629
		goto L421
	} else {
		goto L424
	}
L423:
	;
	v2639 = v2634
	goto L421
L424:
	;
	v2633 = v2627 - int32(1)
	v2634 = v2633 + v2614
	v2635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2634)), 0, 1))))
	if v2635 != int32(47) {
		v2627 = v2633
		goto L422
	} else {
		goto L425
	}
L425:
	;
	goto L423
L426:
	;
	v2640 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2639)), 0, 1))) = uint8(v2640)
	v2642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	v2643 = v2642
	goto L428
L427:
	;
	v2643 = v2614
	goto L428
L428:
	;
	v2646 = F_fn_format(m, v422+int32(3744), v391, v2643, int32(8785391), int32(71))
	mBase = m.M
	v2647 = m.ExcPending
	if v2647 != 0 {
		goto L17
	} else {
		goto L429
	}
L429:
	;
	if v2646 != 0 {
		goto L416
	} else {
		goto L430
	}
L430:
	;
	goto L60
L431:
	;
	if v2653 == int32(0) {
		goto L60
	} else {
		goto L432
	}
L432:
	;
	goto L416
L433:
	;
	if v2663 == int32(0) {
		goto L60
	} else {
		goto L434
	}
L434:
	;
	v2686 = v422 + int32(3232)
	v2687 = int32(16)
	goto L412
L435:
	;
	if v2675 == int32(0) {
		goto L60
	} else {
		goto L436
	}
L436:
	;
	v2686 = v2599
	v2687 = v417<<(uint(int32(4))%32)&int32(256) ^ int32(272)
	goto L412
L437:
	;
	if v2690 < int32(0) {
		goto L61
	} else {
		goto L438
	}
L438:
	;
	v2695 = v2690
	v2698 = v2686
	v2699 = int32(3)
	goto L411
L439:
	;
	if v2703 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L440
	}
L440:
	;
	v2705 = m.G0
	v2707 = v2705 - int32(112)
	m.G0 = v2707
	v2710 = v422 + int32(2608)
	v2711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 48, 4)))
	v2712 = int32(16)
	v2715 = int32(-16711936)
	v2717 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 40, 4))) = int32(base.Ui32((v2711^base.I32_rotr(v2711, v2712))&v2715)>>(uint(v2717)%32)) ^ base.I32_rotr(v2711, v2717)
	v2723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 44, 4))) = int32(base.Ui32((v2723^base.I32_rotr(v2723, v2712))&v2715)>>(uint(v2717)%32)) ^ base.I32_rotr(v2723, v2717)
	v2735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 48, 4))) = int32(base.Ui32((v2735^base.I32_rotr(v2735, v2712))&v2715)>>(uint(v2717)%32)) ^ base.I32_rotr(v2735, v2717)
	v2747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 52, 4))) = int32(base.Ui32((v2747^base.I32_rotr(v2747, v2712))&v2715)>>(uint(v2717)%32)) ^ base.I32_rotr(v2747, v2717)
	v2759 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 40, 8)))
	v2760 = int64(56)
	v2764 = int64(48)
	v2767 = int32(1)
	v2769 = int64(40)
	v2772 = int32(2)
	v2774 = int64(32)
	v2777 = int32(3)
	v2779 = base.I32_wrap_i64(v2759)
	v2782 = int32(4)
	v2786 = int32(5)
	v2790 = int32(6)
	v2792 = int32(7)
	v2795 = int32(0)
	__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v2759) >> (uint(v2760) % 64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v2767, base.I32_wrap_i64(int64(base.Ui64(v2759)>>(uint(v2764)%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, v2772, base.I32_wrap_i64(int64(base.Ui64(v2759)>>(uint(v2769)%64))))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, v2777, base.I32_wrap_i64(int64(base.Ui64(v2759)>>(uint(v2774)%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v2782, int32(base.Ui32(v2779)>>(uint(int32(24))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, v2786, int32(base.Ui32(v2779)>>(uint(v2712)%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, v2790, int32(base.Ui32(v2779)>>(uint(v2717)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, v2792, v2779)
	base.Simd_p_v128_store64_lane(m, v2707, int32(32), v2795, __sv1, __sv1__h)
	v2797 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 0, 8)))
	v2817 = int64(24)
	v2822 = int64(16)
	v2827 = int64(8)
	v2835 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 8, 8)))
	v2873, v2873__h = 0x706050403020100, 0x1716151413121110
	__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v2797) >> (uint(v2760) % 64))))
	__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, v2767, base.I32_wrap_i64(int64(base.Ui64(v2797)>>(uint(v2764)%64))))
	__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, v2772, base.I32_wrap_i64(int64(base.Ui64(v2797)>>(uint(v2769)%64))))
	__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, v2777, base.I32_wrap_i64(int64(base.Ui64(v2797)>>(uint(v2774)%64))))
	__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, v2782, base.I32_wrap_i64(int64(base.Ui64(v2797)>>(uint(v2817)%64))))
	__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, v2786, base.I32_wrap_i64(int64(base.Ui64(v2797)>>(uint(v2822)%64))))
	__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, v2790, base.I32_wrap_i64(int64(base.Ui64(v2797)>>(uint(v2827)%64))))
	__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, v2792, base.I32_wrap_i64(v2797))
	__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v2835) >> (uint(v2760) % 64))))
	__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, v2767, base.I32_wrap_i64(int64(base.Ui64(v2835)>>(uint(v2764)%64))))
	__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, v2772, base.I32_wrap_i64(int64(base.Ui64(v2835)>>(uint(v2769)%64))))
	__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, v2777, base.I32_wrap_i64(int64(base.Ui64(v2835)>>(uint(v2774)%64))))
	__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, v2782, base.I32_wrap_i64(int64(base.Ui64(v2835)>>(uint(v2817)%64))))
	__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, v2786, base.I32_wrap_i64(int64(base.Ui64(v2835)>>(uint(v2822)%64))))
	__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, v2790, base.I32_wrap_i64(int64(base.Ui64(v2835)>>(uint(v2827)%64))))
	__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, v2792, base.I32_wrap_i64(v2835))
	base.Simd_p_fx646(m, v2707, __sv9, __sv9__h, __sv17, __sv17__h, v2873, v2873__h)
	v2877 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 16, 8)))
	v2915 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 32, 8)))
	__sv32, __sv32__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v2877) >> (uint(v2760) % 64))))
	__sv31, __sv31__h = base.Simd_p_i8x16_replace_lane(__sv32, __sv32__h, v2767, base.I32_wrap_i64(int64(base.Ui64(v2877)>>(uint(v2764)%64))))
	__sv30, __sv30__h = base.Simd_p_i8x16_replace_lane(__sv31, __sv31__h, v2772, base.I32_wrap_i64(int64(base.Ui64(v2877)>>(uint(v2769)%64))))
	__sv29, __sv29__h = base.Simd_p_i8x16_replace_lane(__sv30, __sv30__h, v2777, base.I32_wrap_i64(int64(base.Ui64(v2877)>>(uint(v2774)%64))))
	__sv28, __sv28__h = base.Simd_p_i8x16_replace_lane(__sv29, __sv29__h, v2782, base.I32_wrap_i64(int64(base.Ui64(v2877)>>(uint(v2817)%64))))
	__sv27, __sv27__h = base.Simd_p_i8x16_replace_lane(__sv28, __sv28__h, v2786, base.I32_wrap_i64(int64(base.Ui64(v2877)>>(uint(v2822)%64))))
	__sv26, __sv26__h = base.Simd_p_i8x16_replace_lane(__sv27, __sv27__h, v2790, base.I32_wrap_i64(int64(base.Ui64(v2877)>>(uint(v2827)%64))))
	__sv25, __sv25__h = base.Simd_p_i8x16_replace_lane(__sv26, __sv26__h, v2792, base.I32_wrap_i64(v2877))
	__sv40, __sv40__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v2915) >> (uint(v2760) % 64))))
	__sv39, __sv39__h = base.Simd_p_i8x16_replace_lane(__sv40, __sv40__h, v2767, base.I32_wrap_i64(int64(base.Ui64(v2915)>>(uint(v2764)%64))))
	__sv38, __sv38__h = base.Simd_p_i8x16_replace_lane(__sv39, __sv39__h, v2772, base.I32_wrap_i64(int64(base.Ui64(v2915)>>(uint(v2769)%64))))
	__sv37, __sv37__h = base.Simd_p_i8x16_replace_lane(__sv38, __sv38__h, v2777, base.I32_wrap_i64(int64(base.Ui64(v2915)>>(uint(v2774)%64))))
	__sv36, __sv36__h = base.Simd_p_i8x16_replace_lane(__sv37, __sv37__h, v2782, base.I32_wrap_i64(int64(base.Ui64(v2915)>>(uint(v2817)%64))))
	__sv35, __sv35__h = base.Simd_p_i8x16_replace_lane(__sv36, __sv36__h, v2786, base.I32_wrap_i64(int64(base.Ui64(v2915)>>(uint(v2822)%64))))
	__sv34, __sv34__h = base.Simd_p_i8x16_replace_lane(__sv35, __sv35__h, v2790, base.I32_wrap_i64(int64(base.Ui64(v2915)>>(uint(v2827)%64))))
	__sv33, __sv33__h = base.Simd_p_i8x16_replace_lane(__sv34, __sv34__h, v2792, base.I32_wrap_i64(v2915))
	base.Simd_p_fx274(m, v2707, __sv25, __sv25__h, __sv33, __sv33__h, v2873, v2873__h)
	v2957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 56, 4))) = int32(base.Ui32((v2957^base.I32_rotr(v2957, v2712))&v2715)>>(uint(v2717)%32)) ^ base.I32_rotr(v2957, v2717)
	v2969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 80, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 72, 1))) = uint8(v2969)
	v2971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 84, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 73, 1))) = uint8(v2971)
	v2973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 88, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 74, 1))) = uint8(v2973)
	v2975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 92, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 75, 1))) = uint8(v2975)
	v2977 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 100, 2))))
	v2982 = v2977<<(uint(v2717)%32) | int32(base.Ui32(v2977)>>(uint(v2717)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 76, 2))) = uint16(v2982)
	v2984 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 96, 2))))
	v2989 = v2984<<(uint(v2717)%32) | int32(base.Ui32(v2984)>>(uint(v2717)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 78, 2))) = uint16(v2989)
	v2991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 60, 4))) = int32(base.Ui32((v2991^base.I32_rotr(v2991, v2712))&v2715)>>(uint(v2717)%32)) ^ base.I32_rotr(v2991, v2717)
	v3003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 64, 4))) = int32(base.Ui32((v3003^base.I32_rotr(v3003, v2712))&v2715)>>(uint(v2717)%32)) ^ base.I32_rotr(v3003, v2717)
	v3015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 68, 4))) = int32(base.Ui32((v3015^base.I32_rotr(v3015, v2712))&v2715)>>(uint(v2717)%32)) ^ base.I32_rotr(v3015, v2717)
	v3027 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 87, 8))) = v3027
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 92, 8))) = v3027
	v3031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 116, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 86, 1))) = uint8(v3031)
	v3033 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 104, 2))))
	v3038 = v3033<<(uint(v2717)%32) | int32(base.Ui32(v3033)>>(uint(v2717)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 80, 2))) = uint16(v3038)
	v3040 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 108, 2))))
	v3045 = v3040<<(uint(v2717)%32) | int32(base.Ui32(v3040)>>(uint(v2717)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 82, 2))) = uint16(v3045)
	v3047 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2710)), 112, 2))))
	v3052 = v3047<<(uint(v2717)%32) | int32(base.Ui32(v3047)>>(uint(v2717)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2707)), 84, 2))) = uint16(v3052)
	v3056 = F_my_write(m, v2608, v2707, int32(100), v2782)
	mBase = m.M
	v3057 = m.ExcPending
	if v3057 != 0 {
		goto L17
	} else {
		goto L441
	}
L441:
	;
	m.G0 = v2707 + int32(112)
	if v3056 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L442
	}
L442:
	;
	v3061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2696, 4)))
	if v3061 != 0 {
		goto L443
	} else {
		goto L444
	}
L443:
	;
	v3084 = int32(0)
	goto L446
L444:
	;
	goto L445
L445:
	;
	base.MemoryFill(m, v422+int32(2324), int32(0), int32(68))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2312, 8))) = int64(0)
	v3402, v3402__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v422, int32(2296), v3402, v3402__h)
	v3405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2411, 1))))
	if v3405 != 0 {
		goto L473
	} else {
		goto L474
	}
L446:
	;
	v3118 = v394 + v3084*int32(68)
	v3119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 8, 1))))
	v3120 = m.G0
	v3122 = v3120 - int32(16)
	m.G0 = v3122
	v3124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3122)), 4, 1))) = uint8(v3124)
	v3126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3122)), 5, 1))) = uint8(v3126)
	v3128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 6, 2))))
	v3129 = int32(8)
	v3133 = v3128<<(uint(v3129)%32) | int32(base.Ui32(v3128)>>(uint(v3129)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3122)), 6, 2))) = uint16(v3133)
	v3135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 10, 2))))
	v3140 = v3135<<(uint(v3129)%32) | int32(base.Ui32(v3135)>>(uint(v3129)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3122)), 8, 2))) = uint16(v3140)
	v3142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 14, 2))))
	v3147 = v3142<<(uint(v3129)%32) | int32(base.Ui32(v3142)>>(uint(v3129)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3122)), 10, 2))) = uint16(v3147)
	v3149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 16, 2))))
	v3154 = v3149<<(uint(v3129)%32) | int32(base.Ui32(v3149)>>(uint(v3129)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3122)), 12, 2))) = uint16(v3154)
	v3156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 18, 2))))
	v3161 = v3156<<(uint(v3129)%32) | int32(base.Ui32(v3156)>>(uint(v3129)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3122)), 14, 2))) = uint16(v3161)
	v3163 = int32(4)
	v3167 = F_my_write(m, v2608, v3122+v3163, int32(12), v3163)
	mBase = m.M
	v3168 = m.ExcPending
	if v3168 != 0 {
		goto L17
	} else {
		goto L448
	}
L447:
	;
	goto L445
L448:
	;
	m.G0 = v3122 + int32(16)
	if v3167 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L449
	}
L449:
	;
	v3175 = base.B2i32(v3119 == int32(2))
	if v3119 == int32(2) {
		goto L450
	} else {
		goto L451
	}
L450:
	;
	v3176 = int32(4)
	goto L452
L451:
	;
	v3176 = int32(0)
	goto L452
L452:
	;
	v3177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 4, 2))))
	if v3176 != v3177 {
		goto L453
	} else {
		goto L454
	}
L453:
	;
	v3179 = int32(0)
	v3183 = v3179
	v3190 = v3179
	goto L456
L454:
	;
	goto L455
L455:
	;
	if v3119 == int32(2) {
		goto L461
	} else {
		goto L462
	}
L456:
	;
	v3234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 32, 4)))
	v3236 = F_mi_keyseg_write(m, v2608, v3234+v3183)
	mBase = m.M
	v3237 = m.ExcPending
	if v3237 != 0 {
		goto L17
	} else {
		goto L458
	}
L457:
	;
	goto L455
L458:
	;
	if v3236 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L459
	}
L459:
	;
	v3241 = v3190 + int32(1)
	v3242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3118)), 4, 2))))
	if base.Ui32(v3241) < base.Ui32(v3242-v3176) {
		v3183 = v3183 + int32(24)
		v3190 = v3241
		goto L456
	} else {
		goto L460
	}
L460:
	;
	goto L457
L461:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2344, 4))) = int32(6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2336, 8))) = int64(1970359200907264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2328, 8))) = int64(0)
	v3306 = F_mi_keyseg_write(m, v2608, v422+int32(2324))
	mBase = m.M
	v3307 = m.ExcPending
	if v3307 != 0 {
		goto L17
	} else {
		goto L464
	}
L462:
	;
	goto L463
L463:
	;
	v3339 = v3084 + int32(1)
	v3340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2696, 4)))
	if base.Ui32(v3339) < base.Ui32(v3340) {
		v3084 = v3339
		goto L446
	} else {
		goto L472
	}
L464:
	;
	if v3306 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L465
	}
L465:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2344, 4))) = int32(6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2336, 8))) = int64(1970359200907264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2328, 8))) = int64(8)
	v3316 = F_mi_keyseg_write(m, v2608, v422+int32(2324))
	mBase = m.M
	v3317 = m.ExcPending
	if v3317 != 0 {
		goto L17
	} else {
		goto L466
	}
L466:
	;
	if v3316 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L467
	}
L467:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2344, 4))) = int32(6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2336, 8))) = int64(1970359200907264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2328, 8))) = int64(16)
	v3326 = F_mi_keyseg_write(m, v2608, v422+int32(2324))
	mBase = m.M
	v3327 = m.ExcPending
	if v3327 != 0 {
		goto L17
	} else {
		goto L468
	}
L468:
	;
	if v3326 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L469
	}
L469:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2344, 4))) = int32(6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2336, 8))) = int64(1970359200907264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2328, 8))) = int64(24)
	v3336 = F_mi_keyseg_write(m, v2608, v422+int32(2324))
	mBase = m.M
	v3337 = m.ExcPending
	if v3337 != 0 {
		goto L17
	} else {
		goto L470
	}
L470:
	;
	if v3336 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L471
	}
L471:
	;
	goto L463
L472:
	;
	goto L447
L473:
	;
	v3421 = int32(0)
	goto L476
L474:
	;
	goto L475
L475:
	;
	v3664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2680, 4)))
	if v3664 != 0 {
		goto L495
	} else {
		goto L496
	}
L476:
	;
	v3461 = v3421 * int32(12)
	v3462 = F_mi_uniquedef_write(m, v2608, v3461)
	mBase = m.M
	v3463 = m.ExcPending
	if v3463 != 0 {
		goto L17
	} else {
		goto L478
	}
L477:
	;
	goto L475
L478:
	;
	if v3462 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L479
	}
L479:
	;
	v3464 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3461)), 0, 2))))
	if v3464 != 0 {
		goto L480
	} else {
		goto L481
	}
L480:
	;
	v3465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3461)), 4, 4)))
	v3471 = v3465
	goto L483
L481:
	;
	goto L482
L482:
	;
	v3608 = v3421 + int32(1)
	v3609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2411, 1))))
	if base.Ui32(v3608) < base.Ui32(v3609) {
		v3421 = v3608
		goto L476
	} else {
		goto L494
	}
L483:
	;
	v3524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3471+int32(20))), 0, 1))))
	v3528 = (v3524 - int32(15)) & int32(255)
	if base.Ui32(int32(3)) < base.Ui32(v3528) {
		goto L485
	} else {
		goto L486
	}
L484:
	;
	goto L482
L485:
	;
	v3549 = F_mi_keyseg_write(m, v2608, v3471)
	mBase = m.M
	v3550 = m.ExcPending
	if v3550 != 0 {
		goto L17
	} else {
		goto L491
	}
L486:
	;
	v3532 = v3471 + int32(14)
	v3533 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3532)), 0, 2))))
	if v3533&int32(32) != 0 {
		goto L485
	} else {
		goto L487
	}
L487:
	;
	v3537 = v3533 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3532)), 0, 2))) = uint16(v3537)
	v3542 = int32(2)
	if base.Ui32(v3528) < base.Ui32(v3542) {
		goto L488
	} else {
		goto L489
	}
L488:
	;
	v3545 = int32(1)
	goto L490
L489:
	;
	v3545 = v3542
	goto L490
L490:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3471+int32(22))), 0, 1))) = uint8(v3545)
	goto L485
L491:
	;
	if v3549 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L492
	}
L492:
	;
	v3552 = v3471 + int32(24)
	if base.Ui32(v3552) < base.Ui32(v3465+v3464*int32(24)) {
		v3471 = v3552
		goto L483
	} else {
		goto L493
	}
L493:
	;
	goto L484
L494:
	;
	goto L477
L495:
	;
	v3668 = int32(0)
	v3669 = v396
	goto L498
L496:
	;
	goto L497
L497:
	;
	v3814 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2608, 4))))
	v3815 = int32(0)
	v3817 = F_my_chsize(m, v2608, v3814, v3815, v3815)
	mBase = m.M
	v3818 = m.ExcPending
	if v3818 != 0 {
		goto L17
	} else {
		goto L503
	}
L498:
	;
	v3719 = m.G0
	v3721 = v3719 - int32(16)
	m.G0 = v3721
	v3723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3669)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3721)), 13, 1))) = uint8(v3723)
	v3725 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3669)), 0, 2))))
	v3726 = int32(8)
	v3730 = v3725<<(uint(v3726)%32) | int32(base.Ui32(v3725)>>(uint(v3726)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3721)), 9, 2))) = uint16(v3730)
	v3732 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3669)), 4, 2))))
	v3737 = v3732<<(uint(v3726)%32) | int32(base.Ui32(v3732)>>(uint(v3726)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3721)), 11, 2))) = uint16(v3737)
	v3739 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3669)), 14, 2))))
	v3744 = v3739<<(uint(v3726)%32) | int32(base.Ui32(v3739)>>(uint(v3726)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3721)), 14, 2))) = uint16(v3744)
	v3750 = F_my_write(m, v2608, v3721+int32(9), int32(7), int32(4))
	mBase = m.M
	v3751 = m.ExcPending
	if v3751 != 0 {
		goto L17
	} else {
		goto L500
	}
L499:
	;
	goto L497
L500:
	;
	m.G0 = v3721 + int32(16)
	if v3750 != 0 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L501
	}
L501:
	;
	v3758 = v3668 + int32(1)
	v3759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2680, 4)))
	if base.Ui32(v3758) < base.Ui32(v3759) {
		v3668 = v3758
		v3669 = v3669 + int32(36)
		goto L498
	} else {
		goto L502
	}
L502:
	;
	goto L499
L503:
	;
	if int32(0) < v3817 {
		v3856 = v2695
		v3860 = v2699
		v3861 = v2608
		v3868 = v2698
		v3872 = v2307
		goto L58
	} else {
		goto L504
	}
L504:
	;
	if v518 != 0 {
		goto L505
	} else {
		goto L506
	}
L505:
	;
	if v544 == int32(0) {
		goto L509
	} else {
		goto L510
	}
L506:
	;
	v3822 = F_my_close(m, v2695, int32(0))
	mBase = m.M
	v3823 = m.ExcPending
	if v3823 != 0 {
		goto L17
	} else {
		goto L507
	}
L507:
	;
	if v3822 == int32(0) {
		goto L505
	} else {
		goto L508
	}
L508:
	;
	v3856 = v2695
	v3860 = int32(2)
	v3861 = v2608
	v3868 = v2698
	v3872 = v2307
	goto L58
L509:
	;
	v3830 = F___pthread_mutex_unlock(m, int32(18968660))
	mBase = m.M
	goto L511
L510:
	;
	goto L511
L511:
	;
	v3831 = int32(0)
	v3833 = F_my_close(m, v2608, v3831)
	mBase = m.M
	v3834 = m.ExcPending
	if v3834 != 0 {
		goto L17
	} else {
		goto L512
	}
L512:
	;
	if v3833 != 0 {
		goto L513
	} else {
		goto L514
	}
L513:
	;
	v3835 = m.G1
	v3838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3835+int32(368))), 0, 4)))
	goto L516
L514:
	;
	v3840 = v3831
	goto L515
L515:
	;
	F_my_free(m, v541)
	mBase = m.M
	v3842 = m.ExcPending
	if v3842 != 0 {
		goto L17
	} else {
		goto L517
	}
L516:
	;
	v3839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3838)), 0, 4)))
	v3840 = v3839
	goto L515
L517:
	;
	v4115 = v3840
	v4128 = v56
	goto L40
L518:
	;
	v3847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3846)), 0, 4)))
	v4115 = v3847
	v4128 = v56
	goto L40
L519:
	;
	v3909 = v3856
	v3913 = v3860
	v3914 = v3861
	v3921 = v3868
	v3925 = v3872
	goto L57
L520:
	;
	v4020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4019)), 0, 4)))
	switch v3968 - int32(1) {
	case 0:
		goto L523
	case 1:
		goto L524
	case 2:
		goto L525
	default:
		v4055 = v4020
		goto L55
	}
L521:
	;
	v4051 = F_my_close(m, v3969, int32(0))
	mBase = m.M
	v4052 = m.ExcPending
	if v4052 != 0 {
		goto L17
	} else {
		goto L539
	}
L522:
	;
	v4043 = F_my_delete(m, v422+int32(4768), int32(0))
	mBase = m.M
	v4044 = m.ExcPending
	if v4044 != 0 {
		goto L17
	} else {
		goto L536
	}
L523:
	;
	v4038 = F_my_close(m, v3969, int32(0))
	mBase = m.M
	v4039 = m.ExcPending
	if v4039 != 0 {
		goto L17
	} else {
		goto L534
	}
L524:
	;
	if v518 != 0 {
		goto L521
	} else {
		goto L527
	}
L525:
	;
	v4024 = F_my_close(m, v3964, int32(0))
	mBase = m.M
	v4025 = m.ExcPending
	if v4025 != 0 {
		goto L17
	} else {
		goto L526
	}
L526:
	;
	goto L524
L527:
	;
	v4029 = F_my_delete(m, v422+int32(3744), int32(0))
	mBase = m.M
	v4030 = m.ExcPending
	if v4030 != 0 {
		goto L17
	} else {
		goto L528
	}
L528:
	;
	if v3976 != 0 {
		goto L529
	} else {
		goto L530
	}
L529:
	;
	v4032 = F_my_delete(m, v3976, int32(0))
	mBase = m.M
	v4033 = m.ExcPending
	if v4033 != 0 {
		goto L17
	} else {
		goto L532
	}
L530:
	;
	goto L531
L531:
	;
	v4035 = F_my_close(m, v3969, int32(0))
	mBase = m.M
	v4036 = m.ExcPending
	if v4036 != 0 {
		goto L17
	} else {
		goto L533
	}
L532:
	;
	goto L531
L533:
	;
	goto L522
L534:
	;
	if v518 != 0 {
		v4055 = v4020
		goto L55
	} else {
		goto L535
	}
L535:
	;
	goto L522
L536:
	;
	if v3980 == int32(0) {
		v4055 = v4020
		goto L55
	} else {
		goto L537
	}
L537:
	;
	v4048 = F_my_delete(m, v3980, int32(0))
	mBase = m.M
	v4049 = m.ExcPending
	if v4049 != 0 {
		goto L17
	} else {
		goto L538
	}
L538:
	;
	v4055 = v4020
	goto L55
L539:
	;
	v4055 = v4020
	goto L55
L540:
	;
	v4108 = m.G1
	v4111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4108+int32(368))), 0, 4)))
	goto L541
L541:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4111)), 0, 4))) = v4055
	v4115 = v4055
	v4128 = v56
	goto L40
L542:
	;
	v4189 = v4128
	v4192 = v4115
	goto L21
}
