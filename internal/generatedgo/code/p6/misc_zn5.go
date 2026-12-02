package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5Field10val_nativeEP6Native(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 152, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = F__ZN13Binary_string4copyEPKcm(m, l1, v3, v6)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v10
		}
	}
}
func F__ZN5Field14make_new_fieldEP11st_mem_rootP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	v5, v5__h = 0x0, 0x0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 332, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = F_memdup_root(m, l1, l0, v8)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 484, 4)))
				v16 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4))) = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
				v19, v19__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v12, int32(48), v19, v19__h)
				base.Simd_p_v128_store(m, v12, int32(72), v5, v5__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 1))) = uint8(v16)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4)))
				if v15 != 0 {
					v29 = int32(2544)
				} else {
					v29 = int32(2545)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v26 & v29
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 196, 4)))
				m.T0[v33].(func(*base.Module, int32))(m, v12)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v36 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 89, 1))) = uint8(v36)
					return v12
				}
			} else {
				return v12
			}
		}
	}
}
func F__ZN5Field15val_time_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v49 int64
	_ = v49
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v63 int32
	_ = v63
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v108 int64
	_ = v108
	var v116 int64
	_ = v116
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	v6 = m.G0
	v8 = v6 - int32(96)
	m.G0 = v8
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v14&int32(4) != 0 {
		v17 = int32(64)
	} else {
		v17 = int32(32)
	}
	v19 = v17 | int32(33554437)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 428, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32, int32) int32)(m, l0, v8+int32(44), v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int64(0)
	} else {
		if v22 != 0 {
			v120 = int64(0)
			m.G0 = v8 + int32(96)
			return v120
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
			if v26 == int32(2) {
				v30 = v8 + int32(44)
				v33 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4))))
				v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))))
				v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))))
				v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))))
				v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))))
				v38 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))))
				v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))))
				v49 = int64(60)
				v57 = v33 + (v34+(v35+(v36+(v37+(v38+v39*int64(13))<<(uint(int64(5))%64))*int64(24))*v49)*v49)*int64(1000000)
				v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 1))))
				if v59 != 0 {
					v60 = int64(0) - v57
				} else {
					v60 = v57
				}
				v120 = v60
				m.G0 = v8 + int32(96)
				return v120
			} else {
				v63 = int32(8)
				base.Simd_p_fx803(m, v8)
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v69
				v73 = base.I64_extend_i32_u(v19) | int64(4294967296)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 8))) = v73
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v73
				F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m, v8+v63, l1, v8+int32(92), v8)
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					return int64(0)
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
					if v85 != int32(2) {
						v120 = int64(0)
					} else {
						v89 = v8 + int32(8)
						v92 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4))))
						v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4))))
						v94 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4))))
						v95 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4))))
						v96 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4))))
						v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))))
						v98 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))))
						v108 = int64(60)
						v116 = v92 + (v93+(v94+(v95+(v96+(v97+v98*int64(13))<<(uint(int64(5))%64))*int64(24))*v108)*v108)*int64(1000000)
						v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 28, 1))))
						if v118 != 0 {
							v119 = int64(0) - v116
						} else {
							v119 = v116
						}
						v120 = v119
					}
					m.G0 = v8 + int32(96)
					return v120
				}
			}
		}
	}
}
func F__ZN5Field16store_hex_hybridEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int64
	_ = v58
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v70 int32
	_ = v70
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
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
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
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int64
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	v4 = int64(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if base.Ui32(int32(9)) <= base.Ui32(l2) {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
		if v16&int32(32) != 0 {
			v19 = int64(-1)
		} else {
			v19 = int64(9223372036854775807)
		}
		v100 = v19
		v101 = int32(1)
		v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 72, 4)))
		v105 = m.T0[v104].(func(*base.Module, int32, int64, int32) int32)(m, l0, v100, v101)
		mBase = m.M
		v106 = m.ExcPending
		if v106 != 0 {
			return int32(0)
		} else {
			if v105 != 0 {
				v136 = v101
				m.G0 = v10 + int32(16)
				return v136
			} else {
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v107 != 0 {
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 32, 4)))
					v113 = v108
				} else {
					v109 = m.G1
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(372))), 0, 4)))
					v113 = v112
				}
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10364, 4)))
				if v114 < int32(2) {
					v136 = v101
					m.G0 = v10 + int32(16)
					return v136
				} else {
					v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10072, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10072, 8))) = v117 + int64(1)
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2516, 4)))
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1056, 4)))
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16248, 4)))
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 688, 4)))
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v127
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v124
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v113, int32(1), int32(1264), v123, v10)
					mBase = m.M
					v133 = m.ExcPending
					if v133 != 0 {
						return int32(0)
					} else {
						v136 = v101
						m.G0 = v10 + int32(16)
						return v136
					}
				}
			}
		}
	} else {
		if l2 == int32(0) {
			v91 = v4
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 72, 4)))
			v96 = m.T0[v95].(func(*base.Module, int32, int64, int32) int32)(m, l0, v91, int32(1))
			mBase = m.M
			v97 = m.ExcPending
			if v97 != 0 {
				return int32(0)
			} else {
				v136 = v96
				m.G0 = v10 + int32(16)
				return v136
			}
		} else {
			v22 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
			if l2 == int32(1) {
				v66 = v4
				v67 = v22
			} else {
				v26 = v22 << (uint(int64(8)) % 64)
				v27 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
				v28 = v26 | v27
				if l2 == int32(2) {
					v66 = v26
					v67 = v28
				} else {
					v32 = v28 << (uint(int64(8)) % 64)
					v33 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
					v34 = v32 | v33
					if l2 == int32(3) {
						v66 = v32
						v67 = v34
					} else {
						v38 = v34 << (uint(int64(8)) % 64)
						v39 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
						v40 = v38 | v39
						if l2 == int32(4) {
							v66 = v38
							v67 = v40
						} else {
							v44 = v40 << (uint(int64(8)) % 64)
							v45 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
							v46 = v44 | v45
							if l2 == int32(5) {
								v66 = v44
								v67 = v46
							} else {
								v50 = v46 << (uint(int64(8)) % 64)
								v51 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
								v52 = v50 | v51
								if l2 == int32(6) {
									v66 = v50
									v67 = v52
								} else {
									v56 = v52 << (uint(int64(8)) % 64)
									v57 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
									v58 = v56 | v57
									if l2 == int32(7) {
										v66 = v56
										v67 = v58
									} else {
										v62 = v58 << (uint(int64(8)) % 64)
										v63 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
										v66 = v62
										v67 = v62 | v63
									}
								}
							}
						}
					}
				}
			}
			if l2 != int32(8) {
				v91 = v67
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 72, 4)))
				v96 = m.T0[v95].(func(*base.Module, int32, int64, int32) int32)(m, l0, v91, int32(1))
				mBase = m.M
				v97 = m.ExcPending
				if v97 != 0 {
					return int32(0)
				} else {
					v136 = v96
					m.G0 = v10 + int32(16)
					return v136
				}
			} else {
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 236, 4)))
				v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					return int32(0)
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 56, 4)))
					v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, v72)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						if v78 != int32(2) {
							v91 = v67
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 72, 4)))
							v96 = m.T0[v95].(func(*base.Module, int32, int64, int32) int32)(m, l0, v91, int32(1))
							mBase = m.M
							v97 = m.ExcPending
							if v97 != 0 {
								return int32(0)
							} else {
								v136 = v96
								m.G0 = v10 + int32(16)
								return v136
							}
						} else {
							if int64(0) <= v66 {
								v91 = v67
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 72, 4)))
								v96 = m.T0[v95].(func(*base.Module, int32, int64, int32) int32)(m, l0, v91, int32(1))
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									v136 = v96
									m.G0 = v10 + int32(16)
									return v136
								}
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
								if v85&int32(32) == int32(0) {
									v100 = int64(9223372036854775807)
									v101 = int32(1)
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 72, 4)))
									v105 = m.T0[v104].(func(*base.Module, int32, int64, int32) int32)(m, l0, v100, v101)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										if v105 != 0 {
											v136 = v101
											m.G0 = v10 + int32(16)
											return v136
										} else {
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											if v107 != 0 {
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 32, 4)))
												v113 = v108
											} else {
												v109 = m.G1
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(372))), 0, 4)))
												v113 = v112
											}
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10364, 4)))
											if v114 < int32(2) {
												v136 = v101
												m.G0 = v10 + int32(16)
												return v136
											} else {
												v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10072, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10072, 8))) = v117 + int64(1)
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2516, 4)))
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1056, 4)))
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16248, 4)))
												v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 688, 4)))
												v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 64, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v127
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v124
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v113, int32(1), int32(1264), v123, v10)
												mBase = m.M
												v133 = m.ExcPending
												if v133 != 0 {
													return int32(0)
												} else {
													v136 = v101
													m.G0 = v10 + int32(16)
													return v136
												}
											}
										}
									}
								} else {
									v91 = v67
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 72, 4)))
									v96 = m.T0[v95].(func(*base.Module, int32, int64, int32) int32)(m, l0, v91, int32(1))
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										v136 = v96
										m.G0 = v10 + int32(16)
										return v136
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
func F__ZN5Field24convert_decimal2longlongEPK10my_decimalbPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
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
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v60 int64
	_ = v60
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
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
	var v80 int32
	_ = v80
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
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v104 int32
	_ = v104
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
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v128 int64
	_ = v128
	var v134 int32
	_ = v134
	var v140 int64
	_ = v140
	v6 = int64(0)
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	if l2 != 0 {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
		if v12 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v13 != 0 {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
				v19 = v14
			} else {
				v15 = m.G1
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
				v19 = v18
			}
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4)))
			if v20 < int32(2) {
				v128 = v6
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v128
				v134 = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = base.B2i32(v134 != int32(0))
				v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				m.G0 = v10 + int32(48)
				return v140
			} else {
				v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10072, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10072, 8))) = v23 + int64(1)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2516, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1056, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16248, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 688, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v30
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v19, int32(1), int32(1264), v29, v10+int32(16))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int64(0)
				} else {
					v128 = v6
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v128
					v134 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = base.B2i32(v134 != int32(0))
					v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
					m.G0 = v10 + int32(48)
					return v140
				}
			}
		} else {
			v49 = F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode(m, int32(28), l1, int32(1), v10+int32(40), int32(2))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int64(0)
			} else {
				if v49 != int32(2) {
					v134 = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = base.B2i32(v134 != int32(0))
					v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
					m.G0 = v10 + int32(48)
					return v140
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v53 != 0 {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 4)))
						v59 = v54
					} else {
						v55 = m.G1
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(372))), 0, 4)))
						v59 = v58
					}
					v60 = int64(-1)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 10364, 4)))
					if v61 < int32(2) {
						v128 = v60
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v128
						v134 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = base.B2i32(v134 != int32(0))
						v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
						m.G0 = v10 + int32(48)
						return v140
					} else {
						v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 10072, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 10072, 8))) = v64 + int64(1)
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2516, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1056, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16248, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 688, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v74
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v71
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v59, int32(1), int32(1264), v70, v10)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return int64(0)
						} else {
							v128 = v60
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v128
							v134 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = base.B2i32(v134 != int32(0))
							v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
							m.G0 = v10 + int32(48)
							return v140
						}
					}
				}
			}
		}
	} else {
		v86 = F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode(m, int32(28), l1, int32(0), v10+int32(40), int32(2))
		mBase = m.M
		v87 = m.ExcPending
		if v87 != 0 {
			return int64(0)
		} else {
			if v86 != int32(2) {
				v134 = v86
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = base.B2i32(v134 != int32(0))
				v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				m.G0 = v10 + int32(48)
				return v140
			} else {
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v90 != 0 {
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 32, 4)))
					v96 = v91
				} else {
					v92 = m.G1
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(372))), 0, 4)))
					v96 = v95
				}
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 10364, 4)))
				if int32(2) <= v97 {
					v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 10072, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 10072, 8))) = v100 + int64(1)
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 2516, 4)))
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1056, 4)))
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16248, 4)))
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 688, 4)))
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v110
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v107
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v96, int32(1), int32(1264), v106, v10+int32(32))
					mBase = m.M
					v118 = m.ExcPending
					if v118 != 0 {
						return int64(0)
					} else {
						v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
						if v123 != 0 {
							v124 = int64(-9223372036854775807 - 1)
						} else {
							v124 = int64(9223372036854775807)
						}
						v128 = v124
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v128
						v134 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = base.B2i32(v134 != int32(0))
						v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
						m.G0 = v10 + int32(48)
						return v140
					}
				} else {
					v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
					if v123 != 0 {
						v124 = int64(-9223372036854775807 - 1)
					} else {
						v124 = int64(9223372036854775807)
					}
					v128 = v124
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v128
					v134 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = base.B2i32(v134 != int32(0))
					v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
					m.G0 = v10 + int32(48)
					return v140
				}
			}
		}
	}
}
func F__ZN5Field25sp_prepare_and_store_itemEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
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
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	v6 = F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item(m, l1, l0, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			v33 = int32(1)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v34 == int32(0) {
				v42 = v33
			} else {
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
				v39 = v37 | v38
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v39)
				v42 = v33
			}
			return v42
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 260, 4)))
			v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v6)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
				if v14 == int32(0) {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
					m.T0[v19].(func(*base.Module, int32))(m, v6)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						v33 = int32(1)
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v34 == int32(0) {
							v42 = v33
						} else {
							v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
							v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
							v39 = v37 | v38
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v39)
							v42 = v33
						}
						return v42
					}
				} else {
					v22 = int32(0)
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4)))
					v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, v6, l0, v22)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4)))
						if v28 != int32(5) {
							v42 = v22
						} else {
							v33 = int32(1)
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v34 == int32(0) {
								v42 = v33
							} else {
								v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
								v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
								v39 = v37 | v38
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v39)
								v42 = v33
							}
						}
						return v42
					}
				}
			}
		}
	}
}
func F__ZN5Field34make_empty_rec_store_default_valueEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 64, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, int32(1))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v7 != int32(0)) & base.B2i32(v7 != int32(3))
	}
}
func F__ZN5Field4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	v5 = m.G0
	v7 = v5 - int32(800)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 444, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v7 + int32(34)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v11
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 2))) = uint16(v15)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 8))) = int64(3289944948736)
		v26 = v7 + int32(12)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
		v31 = m.T0[v30].(func(*base.Module, int32, int32, int32) int32)(m, l0, v26, v26)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			v42 = int32(m.ExcTag)
			v43 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))))
			if v46 == int32(1) {
				v49 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))) = uint8(v49)
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
				F_my_free(m, v51)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v42)
						m.ExcVals[0] = uint64(v43)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v42)
					m.ExcVals[0] = uint64(v43)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2488, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 4)))
			v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v33, v34, v35, v37)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				v42 = int32(m.ExcTag)
				v43 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))))
				if v46 == int32(1) {
					v49 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))) = uint8(v49)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
					F_my_free(m, v51)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v42)
							m.ExcVals[0] = uint64(v43)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v42)
						m.ExcVals[0] = uint64(v43)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))))
				if v61 == int32(1) {
					v64 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))) = uint8(v64)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
					F_my_free(m, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v7 + int32(800)
						return v40
					}
				} else {
					m.G0 = v7 + int32(800)
					return v40
				}
			}
		}
	}
}
func F__ZN5TABLE20prepare_for_positionEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 17, 1))))
	if v4&int32(128) == int32(0) {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 684, 4)))
		if base.Ui32(int32(63)) < base.Ui32(v10) {
			return
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
			F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb(m, l0, v10, v13, int32(1))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
				m.T0[v20].(func(*base.Module, int32, int32))(m, v17, int32(0))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F__ZN5TABLE21mark_table_for_reopenEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v4 = v2 + int32(10564)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
	if v8 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = v8
		for {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4)))
			if v15 == int32(0) {
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				if v18 != v9 {
				} else {
					v20 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 527, 1))) = uint8(v20)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 52, 1))) = uint8(v20)
				}
			}
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			if v24 != 0 {
				v12 = v24
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v30 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 527, 1))) = uint8(v30)
	return
}
func F__ZN5TABLE37check_virtual_columns_marked_for_readEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v5 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v48
L2:
	;
	v48 = int32(0)
	goto L1
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v8 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v16 = v5 + int32(4)
	v17 = v8
	goto L5
L5:
	;
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 2))))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(base.Ui32(v19)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v25)>>(uint(base.I64_extend_i32_u(v19))%64))&int64(1)) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L2
L7:
	;
	v31 = int32(1)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 124, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if v33 != v31 {
		v48 = v31
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v36 != 0 {
		v16 = v16 + int32(4)
		v17 = v36
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L9
L11:
	;
	goto L6
}
func F__ZN5tpool13waitable_task7add_refEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	v4 = l0 + int32(16)
	F__ZNSt3__25mutex4lockEv(m, v4)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v7 + int32(1)
		F__ZNSt3__25mutex6unlockEv(m, v4)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN5tpool13waitable_task7releaseEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v5 = l0 + int32(16)
	F__ZNSt3__25mutex4lockEv(m, v5)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		v10 = v8 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v10
		if v10 != 0 {
			F__ZNSt3__25mutex6unlockEv(m, v5)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				return
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			if v12 == int32(0) {
				F__ZNSt3__25mutex6unlockEv(m, v5)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					return
				}
			} else {
				F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(40))
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return
				} else {
					F__ZNSt3__25mutex6unlockEv(m, v5)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F__ZN5tpool14circular_queueIPNS_4taskEE6resizeEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v50 int32
	_ = v50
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
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int64
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int64
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v250 int64
	_ = v250
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(v18) < base.Ui32(v19) {
		v21 = v16
	} else {
		v21 = v3
	}
	v23 = v21 + (v18 - v19)
	if base.Ui32(l1) <= base.Ui32(v23) {
		m.G0 = v14 + int32(32)
		return
	} else {
		v25 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v25
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8))) = int64(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v25)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v14 + int32(12)
		v35 = l1 - int32(1)
		if v35 != 0 {
			if base.Ui32(int32(1073741824)) <= base.Ui32(v35) {
				F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					v45 = int32(m.ExcTag)
					v46 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v14
					v50 = v14 + int32(24)
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))))
					if v53 != 0 {
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
						if v55 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v55
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
							F___wrap_free(m, v60)
							mBase = m.M
						}
					}
					{
						m.ExcTag = uint32(v45)
						m.ExcVals[0] = uint64(v46)
						m.ExcPending = 1
					}
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v41 = v35 << (uint(int32(2)) % 32)
				v42 = F__Znwm(m, v41)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					v45 = int32(m.ExcTag)
					v46 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v14
					v50 = v14 + int32(24)
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))))
					if v53 != 0 {
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
						if v55 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v55
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
							F___wrap_free(m, v60)
							mBase = m.M
						}
					}
					{
						m.ExcTag = uint32(v45)
						m.ExcVals[0] = uint64(v46)
						m.ExcPending = 1
					}
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v42
					v68 = v41 + v42
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v68
					if v41 != 0 {
						base.MemoryFill(m, v42, int32(0), v41)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v68
					v74 = v42
					v75 = v68
					if v19 != v18 {
						v83 = v19
						v86 = int32(0)
						for {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v92 = base.I32_rem_u_s(v83+int32(1), v91)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v92
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v83<<(uint(int32(2))%32))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v86)), 0, 4))) = v100
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v104 != v105 {
								v83 = v104
								v86 = v86 + int32(4)
								continue
							} else {
								break
							}
							break
						}
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						v116 = v108
						v117 = v107
					} else {
						v116 = v74
						v117 = v75
					}
					v121 = int32(2)
					v122 = (v117 - v116) >> (uint(v121) % 32)
					v124 = l0 + int32(4)
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
					if base.Ui32(v122) <= base.Ui32((v125-v126)>>(uint(v121)%32)) {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
						v132 = v131 - v126
						if base.Ui32(v132>>(uint(int32(2))%32)) < base.Ui32(v122) {
							v136 = v116 + v132
							if v126 != v131 {
								if v132 != 0 {
									base.MemoryCopy(m, v126, v116, v132)
								} else {
								}
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
								v140 = v139
							} else {
								v140 = v131
							}
							v141 = v117 - v136
							if v136 == v117 {
							} else {
								if v141 == int32(0) {
								} else {
									base.MemoryCopy(m, v140, v136, v141)
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v141 + v140
						} else {
							v148 = v117 - v116
							if v116 == v117 {
							} else {
								if v148 == int32(0) {
								} else {
									base.MemoryCopy(m, v126, v116, v148)
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v126 + v148
						}
						v231 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v231
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v23
						v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						if v235 == v231 {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v235
							v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
							if v235 == int32(0) {
							} else {
								v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v243 == int32(0) {
								} else {
									v247 = F_malloc_usable_size(m, v235)
									mBase = m.M
									v250 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v247))
								}
							}
							F_dlfree(m, v235)
							mBase = m.M
						}
						m.G0 = v14 + int32(32)
						return
					} else {
						if v126 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v126
							if v126 == int32(0) {
							} else {
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v159 == int32(0) {
								} else {
									v163 = F_malloc_usable_size(m, v126)
									mBase = m.M
									v166 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v163))
								}
							}
							F_dlfree(m, v126)
							mBase = m.M
							v168 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = v168
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = int64(0)
							v173 = v168
						} else {
							v173 = v125
						}
						if base.Ui32(int32(1073741824)) <= base.Ui32(v122) {
							F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
							mBase = m.M
							v204 = m.ExcPending
							if v204 != 0 {
								v211 = int32(m.ExcTag)
								v212 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v14
								v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
								if v215 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v215
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
									if v215 == int32(0) {
									} else {
										v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v221 == int32(0) {
										} else {
											v225 = F_malloc_usable_size(m, v215)
											mBase = m.M
											v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
										}
									}
									F_dlfree(m, v215)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v211)
									m.ExcVals[0] = uint64(v212)
									m.ExcPending = 1
								}
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v178 = v173 >> (uint(int32(1)) % 32)
							if base.Ui32(v122) < base.Ui32(v178) {
								v180 = v178
							} else {
								v180 = v122
							}
							if base.Ui32(int32(2147483644)) <= base.Ui32(v173) {
								v183 = int32(1073741823)
							} else {
								v183 = v180
							}
							if base.Ui32(int32(1073741824)) <= base.Ui32(v183) {
								F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
								mBase = m.M
								v204 = m.ExcPending
								if v204 != 0 {
									v211 = int32(m.ExcTag)
									v212 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v14
									v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if v215 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v215
										v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
										if v215 == int32(0) {
										} else {
											v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v221 == int32(0) {
											} else {
												v225 = F_malloc_usable_size(m, v215)
												mBase = m.M
												v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
											}
										}
										F_dlfree(m, v215)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v211)
										m.ExcVals[0] = uint64(v212)
										m.ExcPending = 1
									}
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v187 = v183 << (uint(int32(2)) % 32)
								v188 = F__Znwm(m, v187)
								mBase = m.M
								v189 = m.ExcPending
								if v189 != 0 {
									v211 = int32(m.ExcTag)
									v212 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v14
									v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if v215 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v215
										v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
										if v215 == int32(0) {
										} else {
											v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v221 == int32(0) {
											} else {
												v225 = F_malloc_usable_size(m, v215)
												mBase = m.M
												v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
											}
										}
										F_dlfree(m, v215)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v211)
										m.ExcVals[0] = uint64(v212)
										m.ExcPending = 1
									}
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v188
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v188
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = v187 + v188
									v194 = v117 - v116
									if v116 == v117 {
									} else {
										if v194 == int32(0) {
										} else {
											base.MemoryCopy(m, v188, v116, v194)
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v194 + v188
									v231 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v231
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v23
									v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
									if v235 == v231 {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v235
										v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
										if v235 == int32(0) {
										} else {
											v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v243 == int32(0) {
											} else {
												v247 = F_malloc_usable_size(m, v235)
												mBase = m.M
												v250 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v247))
											}
										}
										F_dlfree(m, v235)
										mBase = m.M
									}
									m.G0 = v14 + int32(32)
									return
								}
							}
						}
					}
				}
			}
		} else {
			v74 = v3
			v75 = v3
			if v19 != v18 {
				v83 = v19
				v86 = int32(0)
				for {
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v92 = base.I32_rem_u_s(v83+int32(1), v91)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v92
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v83<<(uint(int32(2))%32))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v86)), 0, 4))) = v100
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v104 != v105 {
						v83 = v104
						v86 = v86 + int32(4)
						continue
					} else {
						break
					}
					break
				}
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				v116 = v108
				v117 = v107
			} else {
				v116 = v74
				v117 = v75
			}
			v121 = int32(2)
			v122 = (v117 - v116) >> (uint(v121) % 32)
			v124 = l0 + int32(4)
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
			if base.Ui32(v122) <= base.Ui32((v125-v126)>>(uint(v121)%32)) {
				v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
				v132 = v131 - v126
				if base.Ui32(v132>>(uint(int32(2))%32)) < base.Ui32(v122) {
					v136 = v116 + v132
					if v126 != v131 {
						if v132 != 0 {
							base.MemoryCopy(m, v126, v116, v132)
						} else {
						}
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
						v140 = v139
					} else {
						v140 = v131
					}
					v141 = v117 - v136
					if v136 == v117 {
					} else {
						if v141 == int32(0) {
						} else {
							base.MemoryCopy(m, v140, v136, v141)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v141 + v140
				} else {
					v148 = v117 - v116
					if v116 == v117 {
					} else {
						if v148 == int32(0) {
						} else {
							base.MemoryCopy(m, v126, v116, v148)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v126 + v148
				}
				v231 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v231
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v23
				v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				if v235 == v231 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v235
					v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
					if v235 == int32(0) {
					} else {
						v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v243 == int32(0) {
						} else {
							v247 = F_malloc_usable_size(m, v235)
							mBase = m.M
							v250 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v247))
						}
					}
					F_dlfree(m, v235)
					mBase = m.M
				}
				m.G0 = v14 + int32(32)
				return
			} else {
				if v126 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v126
					if v126 == int32(0) {
					} else {
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v159 == int32(0) {
						} else {
							v163 = F_malloc_usable_size(m, v126)
							mBase = m.M
							v166 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v163))
						}
					}
					F_dlfree(m, v126)
					mBase = m.M
					v168 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = v168
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = int64(0)
					v173 = v168
				} else {
					v173 = v125
				}
				if base.Ui32(int32(1073741824)) <= base.Ui32(v122) {
					F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v204 = m.ExcPending
					if v204 != 0 {
						v211 = int32(m.ExcTag)
						v212 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						if v215 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v215
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
							if v215 == int32(0) {
							} else {
								v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v221 == int32(0) {
								} else {
									v225 = F_malloc_usable_size(m, v215)
									mBase = m.M
									v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
								}
							}
							F_dlfree(m, v215)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v211)
							m.ExcVals[0] = uint64(v212)
							m.ExcPending = 1
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v178 = v173 >> (uint(int32(1)) % 32)
					if base.Ui32(v122) < base.Ui32(v178) {
						v180 = v178
					} else {
						v180 = v122
					}
					if base.Ui32(int32(2147483644)) <= base.Ui32(v173) {
						v183 = int32(1073741823)
					} else {
						v183 = v180
					}
					if base.Ui32(int32(1073741824)) <= base.Ui32(v183) {
						F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
						mBase = m.M
						v204 = m.ExcPending
						if v204 != 0 {
							v211 = int32(m.ExcTag)
							v212 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							if v215 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v215
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
								if v215 == int32(0) {
								} else {
									v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v221 == int32(0) {
									} else {
										v225 = F_malloc_usable_size(m, v215)
										mBase = m.M
										v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
									}
								}
								F_dlfree(m, v215)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v211)
								m.ExcVals[0] = uint64(v212)
								m.ExcPending = 1
							}
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v187 = v183 << (uint(int32(2)) % 32)
						v188 = F__Znwm(m, v187)
						mBase = m.M
						v189 = m.ExcPending
						if v189 != 0 {
							v211 = int32(m.ExcTag)
							v212 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							if v215 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v215
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
								if v215 == int32(0) {
								} else {
									v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v221 == int32(0) {
									} else {
										v225 = F_malloc_usable_size(m, v215)
										mBase = m.M
										v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
									}
								}
								F_dlfree(m, v215)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v211)
								m.ExcVals[0] = uint64(v212)
								m.ExcPending = 1
							}
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v188
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v188
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = v187 + v188
							v194 = v117 - v116
							if v116 == v117 {
							} else {
								if v194 == int32(0) {
								} else {
									base.MemoryCopy(m, v188, v116, v194)
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v194 + v188
							v231 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v231
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v23
							v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							if v235 == v231 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v235
								v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
								if v235 == int32(0) {
								} else {
									v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v243 == int32(0) {
									} else {
										v247 = F_malloc_usable_size(m, v235)
										mBase = m.M
										v250 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v247))
									}
								}
								F_dlfree(m, v235)
								mBase = m.M
							}
							m.G0 = v14 + int32(32)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN5tpool26create_thread_pool_genericEii(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int64
	_ = v98
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v150 int64
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int64
	_ = v235
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v298 int64
	_ = v298
	var v321 int32
	_ = v321
	var v322 int64
	_ = v322
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v340, v340__h uint64
	_, _ = v340, v340__h
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v392 int32
	_ = v392
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int64
	_ = v411
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v440 int64
	_ = v440
	var v442, v442__h uint64
	_, _ = v442, v442__h
	var v443 int32
	_ = v443
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v519, v519__h uint64
	_, _ = v519, v519__h
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532, v532__h uint64
	_, _ = v532, v532__h
	var v542 int32
	_ = v542
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v560 int64
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v582 int64
	_ = v582
	var v590 int32
	_ = v590
	var v591 int64
	_ = v591
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v607 int64
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v652 int64
	_ = v652
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v681 int32
	_ = v681
	var v682 int64
	_ = v682
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v701 int32
	_ = v701
	var v710 int32
	_ = v710
	var v711 int64
	_ = v711
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v724 int64
	_ = v724
	v1 = int32(0)
	v11 = m.G0
	goto L1
L1:
	;
	goto L4
L2:
	;
	return v13
L3:
	;
	v710 = int32(m.ExcTag)
	v711 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	if v701 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L4:
	;
	v13 = F__Znwm(m, int32(416))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(12333)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(12334)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16856128)
	goto L9
L6:
	;
	v701 = v1
	goto L3
L7:
	;
	goto L5
L8:
	;
	m.G0 = v17 + int32(16)
	goto L2
L9:
	;
	v27 = m.G0
	v29 = v27 - int32(16)
	m.G0 = v29
	v32 = v13 + int32(24)
	v33 = int32(0)
	base.MemoryFill(m, v32, v33, int32(84))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 1))) = uint8(v33)
	v39 = v13 + int32(96)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = v39
	goto L12
L10:
	;
	goto L8
L11:
	;
	v681 = int32(m.ExcTag)
	v682 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16856244)
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(0)
	if v687 != 0 {
		goto L125
	} else {
		goto L126
	}
L12:
	;
	goto L15
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 4))) = v232
	v333 = int32(2000)
	v334 = v232 + v333
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4))) = v334
	base.MemoryFill(m, v232, int32(0), v333)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4))) = v334
	v340, v340__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v32, int32(96), v340, v340__h)
	v345 = int32(432)
	v347 = int32(12)
	v353 = v1
	goto L63
L14:
	;
	v321 = int32(m.ExcTag)
	v322 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	v327 = F__ZNSt3__218condition_variableD2Ev(m, v13+int32(48))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L11
	} else {
		goto L61
	}
L15:
	;
	v42 = F__Znwm(m, int32(72000))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 76, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 4))) = v42
	v114 = v42 + int32(72000)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 80, 4))) = v114
	v117 = v42
	v119 = int32(576)
	goto L33
L17:
	;
	v44 = int32(m.ExcTag)
	v45 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	v49 = v29 + int32(8)
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 1))))
	if v50 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	{
		m.ExcTag = uint32(v44)
		m.ExcVals[0] = uint64(v45)
		m.ExcPending = 1
	}
	goto L14
L20:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v52 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	if v55 != v52 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v59 = v55 - int32(144)
	goto L25
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = v52
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
	if v86 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L25:
	;
	v69 = F__ZNSt3__218condition_variableD2Ev(m, v59)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L14
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	if v52 != v69 {
		v59 = v59 - int32(144)
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	goto L19
L30:
	;
	F_dlfree(m, v86)
	mBase = m.M
	goto L29
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v91 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v95 = F_malloc_usable_size(m, v86)
	mBase = m.M
	v98 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v95))
	goto L30
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(136))), 0, 8))) = int64(0)
	base.MemoryFill(m, v117, int32(0), int32(68))
	v134 = int32(144)
	v135 = v117 + v134
	v137 = v119 - v134
	if v137 != 0 {
		v117 = v135
		v119 = v137
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v138 = v135
	goto L36
L35:
	;
	goto L34
L36:
	;
	v150 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(136))), 0, 8))) = v150
	v152 = int32(0)
	v153 = int32(68)
	base.MemoryFill(m, v138, v152, v153)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(280))), 0, 8))) = v150
	base.MemoryFill(m, v138+int32(144), v152, v153)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(424))), 0, 8))) = v150
	base.MemoryFill(m, v138+int32(288), v152, v153)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(568))), 0, 8))) = v150
	base.MemoryFill(m, v138+int32(432), v152, v153)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(712))), 0, 8))) = v150
	base.MemoryFill(m, v138+int32(576), v152, v153)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(856))), 0, 8))) = v150
	base.MemoryFill(m, v138+int32(720), v152, v153)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(1000))), 0, 8))) = v150
	base.MemoryFill(m, v138+int32(864), v152, v153)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(1144))), 0, 8))) = v150
	base.MemoryFill(m, v138+int32(1008), v152, v153)
	v219 = v138 + int32(1152)
	if v219 != v114 {
		v138 = v219
		goto L36
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 76, 4))) = v114
	v222 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4))) = v222
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 1))) = uint8(v222)
	v229 = v13 + int32(108)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = v229
	goto L39
L38:
	;
	goto L37
L39:
	;
	v232 = F__Znwm(m, int32(2000))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L13
L41:
	;
	v234 = int32(m.ExcTag)
	v235 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	v239 = v29 + int32(8)
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 1))))
	if v242 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L40
L43:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v255 != 0 {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	goto L43
L45:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	if v244 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4))) = v244
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	F___wrap_free(m, v249)
	mBase = m.M
	goto L44
L47:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v255 != v256 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	{
		m.ExcTag = uint32(v234)
		m.ExcVals[0] = uint64(v235)
		m.ExcPending = 1
	}
	goto L14
L50:
	;
	v260 = v256 - int32(144)
	goto L53
L51:
	;
	v276 = v255
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v255
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if v276 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	v270 = F__ZNSt3__218condition_variableD2Ev(m, v260)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L14
	} else {
		goto L55
	}
L54:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v276 = v275
	goto L52
L55:
	;
	if v255 != v270 {
		v260 = v260 - int32(144)
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	goto L49
L58:
	;
	F_dlfree(m, v276)
	mBase = m.M
	goto L57
L59:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v291 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v295 = F_malloc_usable_size(m, v276)
	mBase = m.M
	v298 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v295))
	goto L58
L61:
	;
	v329 = F__ZNSt3__25mutexD2Ev(m, v32)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L11
	} else {
		goto L62
	}
L62:
	;
	{
		m.ExcTag = uint32(v321)
		m.ExcVals[0] = uint64(v322)
		m.ExcPending = 1
	}
	goto L11
L63:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+v347-int32(12))), 0, 4))) = v359 + v345 - int32(432)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v347-int32(8))), 0, 4))) = v368 + v345 - int32(288)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v375 = int32(4)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v347-v375)), 0, 4))) = v377 + v345 - int32(144)
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+v347)), 0, 4))) = v384 + v345
	v392 = v353 + v375
	if v392 != int32(500) {
		v345 = v345 + int32(576)
		v347 = v347 + int32(16)
		v353 = v392
		goto L63
	} else {
		goto L65
	}
L64:
	;
	m.G0 = v29 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 8))) = int64(10001)
	v402 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v402)
	v405 = v13 + int32(140)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v405
	goto L66
L65:
	;
	goto L64
L66:
	;
	goto L69
L67:
	;
	goto L10
L68:
	;
	v590 = int32(m.ExcTag)
	v591 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 4)))
	if v594 != 0 {
		goto L102
	} else {
		goto L103
	}
L69:
	;
	v408 = F__Znwm(m, int32(40004))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 140, 4))) = v408
	v433 = int32(40004)
	v434 = v408 + v433
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4))) = v434
	v436 = int32(0)
	base.MemoryFill(m, v408, v436, v433)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4))) = v434
	v440 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 200, 8))) = v440
	v442, v442__h = 0x0, 0x0
	v443 = int32(184)
	base.Simd_p_v128_store(m, v13, v443, v442, v442__h)
	base.Simd_p_v128_store(m, v13, int32(168), v442, v442__h)
	base.Simd_p_v128_store(m, v13, int32(152), v442, v442__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 348, 1))) = uint8(v436)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 216, 8))) = int64(400)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 208, 8))) = int64(60000)
	v458 = v13 + int32(224)
	base.MemoryFill(m, v458, v436, int32(120))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 360, 8))) = v440
	v464 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 352, 4))) = v464
	base.Simd_p_v128_store(m, v13, int32(368), v442, v442__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 412, 4))) = v436
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 408, 1))) = uint8(v436)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 400, 8))) = v440
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 392, 4))) = v436
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 388, 4))) = int32(500)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 384, 4))) = v464
	goto L77
L71:
	;
	v410 = int32(m.ExcTag)
	v411 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v415 = v17 + int32(8)
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 4, 1))))
	if v418 != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L70
L73:
	;
	{
		m.ExcTag = uint32(v410)
		m.ExcVals[0] = uint64(v411)
		m.ExcPending = 1
	}
	goto L68
L74:
	;
	goto L73
L75:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4)))
	if v420 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 4, 4))) = v420
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 8, 4)))
	F___wrap_free(m, v425)
	mBase = m.M
	goto L74
L77:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 12, 4)))
	m.T0[v487].(func(*base.Module, int32, int32))(m, v13, int32(0))
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L67
L79:
	;
	v559 = int32(m.ExcTag)
	v560 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v563 = F__ZNSt3__218condition_variableD2Ev(m, v13+int32(272))
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L68
	} else {
		goto L92
	}
L80:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 384, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 388, 4)))
	if v490 == v491 {
		goto L8
	} else {
		goto L81
	}
L81:
	;
	v494 = F__Znwm(m, int32(208))
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L79
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 56, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4))) = int32(16856284)
	goto L83
L83:
	;
	v501 = v494 + int32(60)
	v503 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 12, 4))) = v503
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 8, 4))) = v494
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 4, 4))) = int32(12335)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 4))) = int32(16856024)
	base.MemoryFill(m, v494+int32(76), v503, int32(84))
	goto L86
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 412, 4))) = v494
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 216, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 4)))
	m.T0[v554].(func(*base.Module, int32, int32, int32))(m, v494, int32(0), v552)
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L79
	} else {
		goto L91
	}
L86:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 168, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 164, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 160, 4))) = int32(12336)
	v519, v519__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v494, int32(176), v519, v519__h)
	v522 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 192, 4))) = v522
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 200, 4))) = v522
	v526 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 196, 1))) = uint8(v526)
	goto L87
L87:
	;
	v529 = v494 + int32(8)
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 64, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 68, 4)))
	v532, v532__h = 0x0, 0x0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v529, int32(16), v532, v532__h)
	base.Simd_p_v128_store(m, v529, int32(0), v532, v532__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 44, 4))) = v531
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 40, 4))) = v530
	v542 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 32, 1))) = uint8(v542)
	goto L90
L88:
	;
	goto L84
L90:
	;
	goto L88
L91:
	;
	goto L78
L92:
	;
	v565 = F__ZNSt3__218condition_variableD2Ev(m, v458)
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L68
	} else {
		goto L93
	}
L93:
	;
	v567 = F__ZNSt3__25mutexD2Ev(m, v13+v443)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L68
	} else {
		goto L94
	}
L94:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4)))
	if v569 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4))) = v569
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
	if v569 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L97
L97:
	;
	{
		m.ExcTag = uint32(v559)
		m.ExcVals[0] = uint64(v560)
		m.ExcPending = 1
	}
	goto L68
L98:
	;
	goto L97
L99:
	;
	F_dlfree(m, v569)
	mBase = m.M
	goto L98
L100:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v575 == int32(0) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v579 = F_malloc_usable_size(m, v569)
	mBase = m.M
	v582 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v579))
	goto L99
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4))) = v594
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4)))
	if v594 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	goto L104
L104:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 4)))
	if v609 != 0 {
		goto L109
	} else {
		goto L110
	}
L105:
	;
	goto L104
L106:
	;
	F_dlfree(m, v594)
	mBase = m.M
	goto L105
L107:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v600 == int32(0) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v604 = F_malloc_usable_size(m, v594)
	mBase = m.M
	v607 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v604))
	goto L106
L109:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 76, 4)))
	if v609 != v610 {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	goto L111
L111:
	;
	v666 = F__ZNSt3__218condition_variableD2Ev(m, v13+int32(48))
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L11
	} else {
		goto L123
	}
L112:
	;
	v614 = v610 - int32(144)
	goto L115
L113:
	;
	v630 = v609
	goto L114
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 76, 4))) = v609
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 80, 4)))
	if v630 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L115:
	;
	v624 = F__ZNSt3__218condition_variableD2Ev(m, v614)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L11
	} else {
		goto L117
	}
L116:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 4)))
	v630 = v629
	goto L114
L117:
	;
	if v609 != v624 {
		v614 = v614 - int32(144)
		goto L115
	} else {
		goto L118
	}
L118:
	;
	goto L116
L119:
	;
	goto L111
L120:
	;
	F_dlfree(m, v630)
	mBase = m.M
	goto L119
L121:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v645 == int32(0) {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v649 = F_malloc_usable_size(m, v630)
	mBase = m.M
	v652 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v649))
	goto L120
L123:
	;
	v668 = F__ZNSt3__25mutexD2Ev(m, v32)
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		goto L11
	} else {
		goto L124
	}
L124:
	;
	{
		m.ExcTag = uint32(v590)
		m.ExcVals[0] = uint64(v591)
		m.ExcPending = 1
	}
	goto L11
L125:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 20, 4)))
	m.T0[v691].(func(*base.Module, int32))(m, v687)
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		v701 = v13
		goto L3
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	{
		m.ExcTag = uint32(v681)
		m.ExcVals[0] = uint64(v682)
		m.ExcPending = 1
	}
	v701 = v13
	goto L3
L128:
	;
	goto L127
L129:
	;
	{
		m.ExcTag = uint32(v710)
		m.ExcVals[0] = uint64(v711)
		m.ExcPending = 1
	}
	goto L133
L130:
	;
	F_dlfree(m, v701)
	mBase = m.M
	goto L129
L131:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v717 == int32(0) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v721 = F_malloc_usable_size(m, v701)
	mBase = m.M
	v724 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v721))
	goto L130
L133:
	;
	return int32(0)
}
func F__ZN5tpool5cacheINS_5aiocbELb1EE3getEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v49 float64
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = l0
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v23 = base.I32_div_s(v19-v20, int32(80))
	if v18 != v23 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v9 + int32(16)
	return v83
L4:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v80)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L15
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v18 + int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v18<<(uint(int32(2))%32))), 0, 4)))
	v74 = v32
	goto L4
L6:
	;
	goto L7
L7:
	;
	goto L8
L8:
	;
	v41 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v63 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v56 + v63
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v56<<(uint(int32(2))%32))), 0, 4)))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
	if v71 != v63 {
		v83 = v70
		goto L3
	} else {
		goto L14
	}
L10:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, l0+int32(24), v9+int32(8))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v47 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = base.F64_add(v49, base.F64_div(base.F64_convert_i64_s(v47-v41), float64(1e+09)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v61 = base.I32_div_s(v57-v58, int32(80))
	if v56 == v61 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	v74 = v70
	goto L4
L15:
	;
	v83 = v74
	goto L3
}
