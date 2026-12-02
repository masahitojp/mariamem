package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13MYSQL_BIN_LOG12get_log_fileEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(776)
}
func F__ZN13MYSQL_BIN_LOG13find_next_logEP11st_log_infob(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	v8 = m.G0
	v10 = v8 - int32(512)
	m.G0 = v10
	v14 = F___pthread_mutex_lock(m, l0+int32(1140))
	mBase = m.M
	v16 = l0 + int32(1368)
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8)))
	v20 = F_reinit_io_cache(m, v16, int32(1), v18, int32(0))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 8))) = v24
		v27 = F_my_b_gets(m, v16, v10, int32(512))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if base.Ui32(v27) <= base.Ui32(int32(1)) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4)))
				if v33 != 0 {
					v34 = int32(-2)
				} else {
					v34 = int32(-1)
				}
				v66 = v34
				v70 = F___pthread_mutex_unlock(m, l0+int32(1140))
				mBase = m.M
				m.G0 = v10 + int32(512)
				return v66
			} else {
				v36 = l1 + int32(8)
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
				if v37 != 0 {
					v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2996, 1))))
					v40 = F__Z21normalize_binlog_namePcPKcb(m, v36, v10, v39)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						if v40 != 0 {
							v66 = int32(-1)
						} else {
							v42 = F_strlen(m, v36)
							mBase = m.M
							v43 = v42
							v45 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v36-int32(1))), 0, 1))) = uint8(v45)
							v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1368, 8)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 4)))
							if v54 == int32(2) {
								v57 = int32(40)
							} else {
								v57 = int32(16)
							}
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v57)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8))) = v51 + base.I64_extend_i32_s(v59-v60)
							v66 = v45
						}
						v70 = F___pthread_mutex_unlock(m, l0+int32(1140))
						mBase = m.M
						m.G0 = v10 + int32(512)
						return v66
					}
				} else {
					v43 = v27
					v45 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v36-int32(1))), 0, 1))) = uint8(v45)
					v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1368, 8)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 4)))
					if v54 == int32(2) {
						v57 = int32(40)
					} else {
						v57 = int32(16)
					}
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v57)), 0, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8))) = v51 + base.I64_extend_i32_s(v59-v60)
					v66 = v45
					v70 = F___pthread_mutex_unlock(m, l0+int32(1140))
					mBase = m.M
					m.G0 = v10 + int32(512)
					return v66
				}
			}
		}
	}
}
func F__ZN13MYSQL_BIN_LOG13log_and_orderEP3THDybbb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int64
	_ = v44
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v77 int64
	_ = v77
	var v80 int64
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v12 = F__ZN3THD21binlog_setup_trx_dataEv(m, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			v144 = int32(0)
			m.G0 = v9 - int32(-64)
			return v144
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1216, 8))) = l2
			v19 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1214, 1))) = uint8(v19)
			v22 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16749940)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v34
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v36
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7420, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v38
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
			v49 = base.I32_wrap_i64(int64(base.Ui64(v44)>>(uint(int64(22))%64))) & int32(32768)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 2))) = uint16(v49)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16753196)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = int32(3)
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 508, 4)))
			if v56 != 0 {
			} else {
				v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7424, 8)))
				if v57 != int64(0) {
				} else {
					v63 = m.G0
					v64 = int32(16)
					v65 = v63 - v64
					m.G0 = v65
					v68 = F___clock_gettime(m, int32(0), v65)
					mBase = m.M
					v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8)))
					v70 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))))
					m.G0 = v65 + v64
					v77 = base.I64_div_u_s(v70, int64(1000))
					v80 = base.I64_div_u_s(v69*int64(1000000)+v77, int64(1000000))
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = uint32(v80)
				}
			}
			v82 = int32(1)
			v85 = F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m, l1, v12, v9, l3, v82, v82, int32(0))
			mBase = m.M
			v86 = m.ExcPending
			if v86 != 0 {
				v87 = int32(m.ExcTag)
				v88 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v91 = F__ZN9Log_eventD2Ev(m, v9)
				mBase = m.M
				v92 = m.ExcPending
				if v92 != 0 {
				} else {
					{
						m.ExcTag = uint32(v87)
						m.ExcVals[0] = uint64(v88)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16749940)
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
				if v96 == int32(0) {
					v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1227, 1))))
					v113 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1227, 1))) = uint8(v113)
					v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1224, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1224, 1))) = uint8(v113)
					if v85 != 0 {
						v144 = v113
					} else {
						if v112&int32(1) != 0 {
							v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1232, 1))))
							v144 = v121 | int32(4)
						} else {
							if v115&int32(1)&base.B2i32(l2 != int64(0)) == int32(0) {
								v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1232, 1))))
								v144 = v131 | int32(2)
							} else {
								v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1232, 1))))
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1228, 4)))
								v144 = v134 | v135<<(uint(int32(1))%32) + int32(6)
							}
						}
					}
					m.G0 = v9 - int32(-64)
					return v144
				} else {
					v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 42, 1))))
					if v99&int32(1) == int32(0) {
						v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1227, 1))))
						v113 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1227, 1))) = uint8(v113)
						v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1224, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1224, 1))) = uint8(v113)
						if v85 != 0 {
							v144 = v113
						} else {
							if v112&int32(1) != 0 {
								v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1232, 1))))
								v144 = v121 | int32(4)
							} else {
								if v115&int32(1)&base.B2i32(l2 != int64(0)) == int32(0) {
									v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1232, 1))))
									v144 = v131 | int32(2)
								} else {
									v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1232, 1))))
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1228, 4)))
									v144 = v134 | v135<<(uint(int32(1))%32) + int32(6)
								}
							}
						}
						m.G0 = v9 - int32(-64)
						return v144
					} else {
						F_my_free(m, v96)
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							m.ExcPending = 0
							m.G0 = v9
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
							v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1227, 1))))
							v113 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1227, 1))) = uint8(v113)
							v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1224, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1224, 1))) = uint8(v113)
							if v85 != 0 {
								v144 = v113
							} else {
								if v112&int32(1) != 0 {
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1232, 1))))
									v144 = v121 | int32(4)
								} else {
									if v115&int32(1)&base.B2i32(l2 != int64(0)) == int32(0) {
										v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1232, 1))))
										v144 = v131 | int32(2)
									} else {
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1232, 1))))
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1228, 4)))
										v144 = v134 | v135<<(uint(int32(1))%32) + int32(6)
									}
								}
							}
							m.G0 = v9 - int32(-64)
							return v144
						}
					}
				}
			}
		}
	}
}
func F__ZN13MYSQL_BIN_LOG14write_incidentEP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int64
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v128 int64
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int64
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int64
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v293 int32
	_ = v293
	v2 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v15 != 0 {
		v293 = v2
		m.G0 = v12 + int32(16)
		return v293
	} else {
		v17 = F___pthread_mutex_lock(m, int32(27464524))
		mBase = m.M
		v18 = int32(1)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
		if v20 != v18 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468056, 0, 4)))
			v25 = F__ZN13MYSQL_BIN_LOG29write_incident_already_lockedEP3THD(m, l0)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					v167 = v2
					v169 = v18
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
					if v174 == int32(2) {
						v177 = int32(27465328)
					} else {
						v177 = int32(27465304)
					}
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
					v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
					v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
					v184 = F___pthread_mutex_lock(m, int32(27465520))
					mBase = m.M
					v188 = v180 + base.I64_extend_i32_s(v178-v182)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468072, 0, 8))) = v188
					v190 = int32(27465812)
					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 0, 4)))
					if v192 == int32(0) {
						v196 = F___private_cond_signal(m, v190, int32(-1))
						mBase = m.M
					} else {
						v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 12, 4)))
						if v197 != 0 {
							v199 = int32(27465820)
							for {
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465820, 0, 4)))
								v206 = base.AtomicRmwCmpxchg32(m, v199, int32(0), v202, v202+int32(1))
								if v202 != v206 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v199, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
					v217 = F___pthread_mutex_unlock(m, int32(27465520))
					mBase = m.M
					v218 = int32(27468704)
					v219 = F___pthread_mutex_lock(m, v218)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468048, 0, 8))) = v188
					v223 = F___pthread_mutex_unlock(m, v218)
					mBase = m.M
					v225 = F___pthread_mutex_unlock(m, int32(27464524))
					mBase = m.M
					if v167&int32(1) == int32(0) {
						v263 = v169
						v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
						v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
						if v269 == int32(5) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
							F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
							mBase = m.M
							v277 = m.ExcPending
							if v277 != 0 {
								return int32(0)
							} else {
								if v263 == int32(0) {
									v293 = v2
									m.G0 = v12 + int32(16)
									return v293
								} else {
									F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
									mBase = m.M
									v283 = m.ExcPending
									if v283 != 0 {
										return int32(0)
									} else {
										v293 = int32(1)
										m.G0 = v12 + int32(16)
										return v293
									}
								}
							}
						} else {
							if v263 == int32(0) {
								v293 = v2
								m.G0 = v12 + int32(16)
								return v293
							} else {
								F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
								mBase = m.M
								v283 = m.ExcPending
								if v283 != 0 {
									return int32(0)
								} else {
									v293 = int32(1)
									m.G0 = v12 + int32(16)
									return v293
								}
							}
						}
					} else {
						v231 = F___pthread_mutex_lock(m, int32(27465680))
						mBase = m.M
						v234 = int32(27467360)
						for {
							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
							v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
							if v245 != v24 {
								v234 = v242 + int32(8)
								continue
							} else {
								break
							}
							break
						}
						v248 = F___pthread_mutex_unlock(m, int32(27465680))
						mBase = m.M
						F__Z28ha_commit_checkpoint_requestPvPFvS_E(m, v242, int32(9371))
						mBase = m.M
						v251 = m.ExcPending
						if v251 != 0 {
							return int32(0)
						} else {
							F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), v24, int32(1))
							mBase = m.M
							v255 = m.ExcPending
							if v255 != 0 {
								return int32(0)
							} else {
								v263 = v169
								v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
								v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
								if v269 == int32(5) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
									F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
									mBase = m.M
									v277 = m.ExcPending
									if v277 != 0 {
										return int32(0)
									} else {
										if v263 == int32(0) {
											v293 = v2
											m.G0 = v12 + int32(16)
											return v293
										} else {
											F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
											mBase = m.M
											v283 = m.ExcPending
											if v283 != 0 {
												return int32(0)
											} else {
												v293 = int32(1)
												m.G0 = v12 + int32(16)
												return v293
											}
										}
									}
								} else {
									if v263 == int32(0) {
										v293 = v2
										m.G0 = v12 + int32(16)
										return v293
									} else {
										F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
										mBase = m.M
										v283 = m.ExcPending
										if v283 != 0 {
											return int32(0)
										} else {
											v293 = int32(1)
											m.G0 = v12 + int32(16)
											return v293
										}
									}
								}
							}
						}
					}
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465412, 0, 4)))
					v33 = F_my_b_flush_io_cache(m, int32(27465288), int32(1))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						if v33 != 0 {
							v167 = v2
							v169 = v18
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
							if v174 == int32(2) {
								v177 = int32(27465328)
							} else {
								v177 = int32(27465304)
							}
							v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
							v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
							v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
							v184 = F___pthread_mutex_lock(m, int32(27465520))
							mBase = m.M
							v188 = v180 + base.I64_extend_i32_s(v178-v182)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468072, 0, 8))) = v188
							v190 = int32(27465812)
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 0, 4)))
							if v192 == int32(0) {
								v196 = F___private_cond_signal(m, v190, int32(-1))
								mBase = m.M
							} else {
								v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 12, 4)))
								if v197 != 0 {
									v199 = int32(27465820)
									for {
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465820, 0, 4)))
										v206 = base.AtomicRmwCmpxchg32(m, v199, int32(0), v202, v202+int32(1))
										if v202 != v206 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v199, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
							v217 = F___pthread_mutex_unlock(m, int32(27465520))
							mBase = m.M
							v218 = int32(27468704)
							v219 = F___pthread_mutex_lock(m, v218)
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468048, 0, 8))) = v188
							v223 = F___pthread_mutex_unlock(m, v218)
							mBase = m.M
							v225 = F___pthread_mutex_unlock(m, int32(27464524))
							mBase = m.M
							if v167&int32(1) == int32(0) {
								v263 = v169
								v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
								v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
								if v269 == int32(5) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
									F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
									mBase = m.M
									v277 = m.ExcPending
									if v277 != 0 {
										return int32(0)
									} else {
										if v263 == int32(0) {
											v293 = v2
											m.G0 = v12 + int32(16)
											return v293
										} else {
											F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
											mBase = m.M
											v283 = m.ExcPending
											if v283 != 0 {
												return int32(0)
											} else {
												v293 = int32(1)
												m.G0 = v12 + int32(16)
												return v293
											}
										}
									}
								} else {
									if v263 == int32(0) {
										v293 = v2
										m.G0 = v12 + int32(16)
										return v293
									} else {
										F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
										mBase = m.M
										v283 = m.ExcPending
										if v283 != 0 {
											return int32(0)
										} else {
											v293 = int32(1)
											m.G0 = v12 + int32(16)
											return v293
										}
									}
								}
							} else {
								v231 = F___pthread_mutex_lock(m, int32(27465680))
								mBase = m.M
								v234 = int32(27467360)
								for {
									v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
									v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
									if v245 != v24 {
										v234 = v242 + int32(8)
										continue
									} else {
										break
									}
									break
								}
								v248 = F___pthread_mutex_unlock(m, int32(27465680))
								mBase = m.M
								F__Z28ha_commit_checkpoint_requestPvPFvS_E(m, v242, int32(9371))
								mBase = m.M
								v251 = m.ExcPending
								if v251 != 0 {
									return int32(0)
								} else {
									F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), v24, int32(1))
									mBase = m.M
									v255 = m.ExcPending
									if v255 != 0 {
										return int32(0)
									} else {
										v263 = v169
										v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
										v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
										if v269 == int32(5) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
											F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
											mBase = m.M
											v277 = m.ExcPending
											if v277 != 0 {
												return int32(0)
											} else {
												if v263 == int32(0) {
													v293 = v2
													m.G0 = v12 + int32(16)
													return v293
												} else {
													F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
													mBase = m.M
													v283 = m.ExcPending
													if v283 != 0 {
														return int32(0)
													} else {
														v293 = int32(1)
														m.G0 = v12 + int32(16)
														return v293
													}
												}
											}
										} else {
											if v263 == int32(0) {
												v293 = v2
												m.G0 = v12 + int32(16)
												return v293
											} else {
												F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
												mBase = m.M
												v283 = m.ExcPending
												if v283 != 0 {
													return int32(0)
												} else {
													v293 = int32(1)
													m.G0 = v12 + int32(16)
													return v293
												}
											}
										}
									}
								}
							}
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467348, 0, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							if v37 == int32(0) {
								v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27467508, 0, 1))))
								if v57 == int32(1) {
									v60 = int32(27467512)
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467512, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467512, 0, 4))) = v62 + int32(1)
									v66 = int32(27465760)
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465760, 0, 4)))
									if v68 == int32(0) {
										v72 = F___private_cond_signal(m, v66, int32(-1))
										mBase = m.M
									} else {
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465760, 12, 4)))
										if v73 != 0 {
											v75 = int32(27465768)
											for {
												v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465768, 0, 4)))
												v82 = base.AtomicRmwCmpxchg32(m, v75, int32(0), v78, v78+int32(1))
												if v78 != v82 {
													continue
												} else {
													break
												}
												break
											}
											F___wasilibc_futex_wake_wasix(m, v75, int32(2147483647))
											mBase = m.M
										} else {
										}
									}
								} else {
									v93 = F___pthread_mutex_lock(m, int32(27465520))
									mBase = m.M
									v95 = int32(27465288)
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 104, 4)))
									if v99 == int32(3) {
										v103 = int32(27465336)
										v104 = F___pthread_mutex_lock(m, v103)
										mBase = m.M
										v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 8, 8)))
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 36, 4)))
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 40, 4)))
										v108 = F___pthread_mutex_unlock(m, v103)
										mBase = m.M
										v128 = v105 + base.I64_extend_i32_s(v107-v106)
									} else {
										v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
										if v99 == int32(2) {
											v117 = int32(40)
										} else {
											v117 = int32(16)
										}
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v117)), 0, 4)))
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 28, 4)))
										v128 = v112 + base.I64_extend_i32_s(v119-v120)
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468072, 0, 8))) = v128
									v130 = int32(27465812)
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 0, 4)))
									if v132 == int32(0) {
										v136 = F___private_cond_signal(m, v130, int32(-1))
										mBase = m.M
									} else {
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 12, 4)))
										if v137 != 0 {
											v139 = int32(27465820)
											for {
												v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465820, 0, 4)))
												v146 = base.AtomicRmwCmpxchg32(m, v139, int32(0), v142, v142+int32(1))
												if v142 != v146 {
													continue
												} else {
													break
												}
												break
											}
											F___wasilibc_futex_wake_wasix(m, v139, int32(2147483647))
											mBase = m.M
										} else {
										}
									}
									v157 = F___pthread_mutex_unlock(m, int32(27465520))
									mBase = m.M
								}
								v158 = int32(0)
								v163 = F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m, v158, v12+int32(15), v158)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
									return int32(0)
								} else {
									if v163 != 0 {
										v167 = v158
										v169 = v163
									} else {
										v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
										v167 = v166
										v169 = int32(0)
									}
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
									if v174 == int32(2) {
										v177 = int32(27465328)
									} else {
										v177 = int32(27465304)
									}
									v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
									v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
									v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
									v184 = F___pthread_mutex_lock(m, int32(27465520))
									mBase = m.M
									v188 = v180 + base.I64_extend_i32_s(v178-v182)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468072, 0, 8))) = v188
									v190 = int32(27465812)
									v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 0, 4)))
									if v192 == int32(0) {
										v196 = F___private_cond_signal(m, v190, int32(-1))
										mBase = m.M
									} else {
										v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 12, 4)))
										if v197 != 0 {
											v199 = int32(27465820)
											for {
												v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465820, 0, 4)))
												v206 = base.AtomicRmwCmpxchg32(m, v199, int32(0), v202, v202+int32(1))
												if v202 != v206 {
													continue
												} else {
													break
												}
												break
											}
											F___wasilibc_futex_wake_wasix(m, v199, int32(2147483647))
											mBase = m.M
										} else {
										}
									}
									v217 = F___pthread_mutex_unlock(m, int32(27465520))
									mBase = m.M
									v218 = int32(27468704)
									v219 = F___pthread_mutex_lock(m, v218)
									mBase = m.M
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468048, 0, 8))) = v188
									v223 = F___pthread_mutex_unlock(m, v218)
									mBase = m.M
									v225 = F___pthread_mutex_unlock(m, int32(27464524))
									mBase = m.M
									if v167&int32(1) == int32(0) {
										v263 = v169
										v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
										v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
										if v269 == int32(5) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
											F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
											mBase = m.M
											v277 = m.ExcPending
											if v277 != 0 {
												return int32(0)
											} else {
												if v263 == int32(0) {
													v293 = v2
													m.G0 = v12 + int32(16)
													return v293
												} else {
													F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
													mBase = m.M
													v283 = m.ExcPending
													if v283 != 0 {
														return int32(0)
													} else {
														v293 = int32(1)
														m.G0 = v12 + int32(16)
														return v293
													}
												}
											}
										} else {
											if v263 == int32(0) {
												v293 = v2
												m.G0 = v12 + int32(16)
												return v293
											} else {
												F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
												mBase = m.M
												v283 = m.ExcPending
												if v283 != 0 {
													return int32(0)
												} else {
													v293 = int32(1)
													m.G0 = v12 + int32(16)
													return v293
												}
											}
										}
									} else {
										v231 = F___pthread_mutex_lock(m, int32(27465680))
										mBase = m.M
										v234 = int32(27467360)
										for {
											v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
											v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
											if v245 != v24 {
												v234 = v242 + int32(8)
												continue
											} else {
												break
											}
											break
										}
										v248 = F___pthread_mutex_unlock(m, int32(27465680))
										mBase = m.M
										F__Z28ha_commit_checkpoint_requestPvPFvS_E(m, v242, int32(9371))
										mBase = m.M
										v251 = m.ExcPending
										if v251 != 0 {
											return int32(0)
										} else {
											F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), v24, int32(1))
											mBase = m.M
											v255 = m.ExcPending
											if v255 != 0 {
												return int32(0)
											} else {
												v263 = v169
												v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
												v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
												if v269 == int32(5) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
													F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
													mBase = m.M
													v277 = m.ExcPending
													if v277 != 0 {
														return int32(0)
													} else {
														if v263 == int32(0) {
															v293 = v2
															m.G0 = v12 + int32(16)
															return v293
														} else {
															F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
															mBase = m.M
															v283 = m.ExcPending
															if v283 != 0 {
																return int32(0)
															} else {
																v293 = int32(1)
																m.G0 = v12 + int32(16)
																return v293
															}
														}
													}
												} else {
													if v263 == int32(0) {
														v293 = v2
														m.G0 = v12 + int32(16)
														return v293
													} else {
														F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
														mBase = m.M
														v283 = m.ExcPending
														if v283 != 0 {
															return int32(0)
														} else {
															v293 = int32(1)
															m.G0 = v12 + int32(16)
															return v293
														}
													}
												}
											}
										}
									}
								}
							} else {
								v40 = int32(27467352)
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467352, 0, 4)))
								v44 = v42 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467352, 0, 4))) = v44
								if base.Ui32(v44) < base.Ui32(v37) {
									v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27467508, 0, 1))))
									if v57 == int32(1) {
										v60 = int32(27467512)
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467512, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467512, 0, 4))) = v62 + int32(1)
										v66 = int32(27465760)
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465760, 0, 4)))
										if v68 == int32(0) {
											v72 = F___private_cond_signal(m, v66, int32(-1))
											mBase = m.M
										} else {
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465760, 12, 4)))
											if v73 != 0 {
												v75 = int32(27465768)
												for {
													v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465768, 0, 4)))
													v82 = base.AtomicRmwCmpxchg32(m, v75, int32(0), v78, v78+int32(1))
													if v78 != v82 {
														continue
													} else {
														break
													}
													break
												}
												F___wasilibc_futex_wake_wasix(m, v75, int32(2147483647))
												mBase = m.M
											} else {
											}
										}
									} else {
										v93 = F___pthread_mutex_lock(m, int32(27465520))
										mBase = m.M
										v95 = int32(27465288)
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 104, 4)))
										if v99 == int32(3) {
											v103 = int32(27465336)
											v104 = F___pthread_mutex_lock(m, v103)
											mBase = m.M
											v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 8, 8)))
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 36, 4)))
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 40, 4)))
											v108 = F___pthread_mutex_unlock(m, v103)
											mBase = m.M
											v128 = v105 + base.I64_extend_i32_s(v107-v106)
										} else {
											v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
											if v99 == int32(2) {
												v117 = int32(40)
											} else {
												v117 = int32(16)
											}
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v117)), 0, 4)))
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 28, 4)))
											v128 = v112 + base.I64_extend_i32_s(v119-v120)
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468072, 0, 8))) = v128
										v130 = int32(27465812)
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 0, 4)))
										if v132 == int32(0) {
											v136 = F___private_cond_signal(m, v130, int32(-1))
											mBase = m.M
										} else {
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 12, 4)))
											if v137 != 0 {
												v139 = int32(27465820)
												for {
													v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465820, 0, 4)))
													v146 = base.AtomicRmwCmpxchg32(m, v139, int32(0), v142, v142+int32(1))
													if v142 != v146 {
														continue
													} else {
														break
													}
													break
												}
												F___wasilibc_futex_wake_wasix(m, v139, int32(2147483647))
												mBase = m.M
											} else {
											}
										}
										v157 = F___pthread_mutex_unlock(m, int32(27465520))
										mBase = m.M
									}
									v158 = int32(0)
									v163 = F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m, v158, v12+int32(15), v158)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
										return int32(0)
									} else {
										if v163 != 0 {
											v167 = v158
											v169 = v163
										} else {
											v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
											v167 = v166
											v169 = int32(0)
										}
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
										if v174 == int32(2) {
											v177 = int32(27465328)
										} else {
											v177 = int32(27465304)
										}
										v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
										v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
										v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
										v184 = F___pthread_mutex_lock(m, int32(27465520))
										mBase = m.M
										v188 = v180 + base.I64_extend_i32_s(v178-v182)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468072, 0, 8))) = v188
										v190 = int32(27465812)
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 0, 4)))
										if v192 == int32(0) {
											v196 = F___private_cond_signal(m, v190, int32(-1))
											mBase = m.M
										} else {
											v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 12, 4)))
											if v197 != 0 {
												v199 = int32(27465820)
												for {
													v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465820, 0, 4)))
													v206 = base.AtomicRmwCmpxchg32(m, v199, int32(0), v202, v202+int32(1))
													if v202 != v206 {
														continue
													} else {
														break
													}
													break
												}
												F___wasilibc_futex_wake_wasix(m, v199, int32(2147483647))
												mBase = m.M
											} else {
											}
										}
										v217 = F___pthread_mutex_unlock(m, int32(27465520))
										mBase = m.M
										v218 = int32(27468704)
										v219 = F___pthread_mutex_lock(m, v218)
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468048, 0, 8))) = v188
										v223 = F___pthread_mutex_unlock(m, v218)
										mBase = m.M
										v225 = F___pthread_mutex_unlock(m, int32(27464524))
										mBase = m.M
										if v167&int32(1) == int32(0) {
											v263 = v169
											v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
											v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
											if v269 == int32(5) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
												F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
												mBase = m.M
												v277 = m.ExcPending
												if v277 != 0 {
													return int32(0)
												} else {
													if v263 == int32(0) {
														v293 = v2
														m.G0 = v12 + int32(16)
														return v293
													} else {
														F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
														mBase = m.M
														v283 = m.ExcPending
														if v283 != 0 {
															return int32(0)
														} else {
															v293 = int32(1)
															m.G0 = v12 + int32(16)
															return v293
														}
													}
												}
											} else {
												if v263 == int32(0) {
													v293 = v2
													m.G0 = v12 + int32(16)
													return v293
												} else {
													F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
													mBase = m.M
													v283 = m.ExcPending
													if v283 != 0 {
														return int32(0)
													} else {
														v293 = int32(1)
														m.G0 = v12 + int32(16)
														return v293
													}
												}
											}
										} else {
											v231 = F___pthread_mutex_lock(m, int32(27465680))
											mBase = m.M
											v234 = int32(27467360)
											for {
												v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
												v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
												if v245 != v24 {
													v234 = v242 + int32(8)
													continue
												} else {
													break
												}
												break
											}
											v248 = F___pthread_mutex_unlock(m, int32(27465680))
											mBase = m.M
											F__Z28ha_commit_checkpoint_requestPvPFvS_E(m, v242, int32(9371))
											mBase = m.M
											v251 = m.ExcPending
											if v251 != 0 {
												return int32(0)
											} else {
												F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), v24, int32(1))
												mBase = m.M
												v255 = m.ExcPending
												if v255 != 0 {
													return int32(0)
												} else {
													v263 = v169
													v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
													v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
													if v269 == int32(5) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
														F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
														mBase = m.M
														v277 = m.ExcPending
														if v277 != 0 {
															return int32(0)
														} else {
															if v263 == int32(0) {
																v293 = v2
																m.G0 = v12 + int32(16)
																return v293
															} else {
																F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
																mBase = m.M
																v283 = m.ExcPending
																if v283 != 0 {
																	return int32(0)
																} else {
																	v293 = int32(1)
																	m.G0 = v12 + int32(16)
																	return v293
																}
															}
														}
													} else {
														if v263 == int32(0) {
															v293 = v2
															m.G0 = v12 + int32(16)
															return v293
														} else {
															F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
															mBase = m.M
															v283 = m.ExcPending
															if v283 != 0 {
																return int32(0)
															} else {
																v293 = int32(1)
																m.G0 = v12 + int32(16)
																return v293
															}
														}
													}
												}
											}
										}
									}
								} else {
									v47 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467352, 0, 4))) = v47
									v52 = F_my_sync(m, v30, int32(16))
									mBase = m.M
									v53 = m.ExcPending
									if v53 != 0 {
										return int32(0)
									} else {
										if v52 != 0 {
											v167 = v47
											v169 = v18
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
											if v174 == int32(2) {
												v177 = int32(27465328)
											} else {
												v177 = int32(27465304)
											}
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
											v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
											v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
											v184 = F___pthread_mutex_lock(m, int32(27465520))
											mBase = m.M
											v188 = v180 + base.I64_extend_i32_s(v178-v182)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468072, 0, 8))) = v188
											v190 = int32(27465812)
											v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 0, 4)))
											if v192 == int32(0) {
												v196 = F___private_cond_signal(m, v190, int32(-1))
												mBase = m.M
											} else {
												v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 12, 4)))
												if v197 != 0 {
													v199 = int32(27465820)
													for {
														v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465820, 0, 4)))
														v206 = base.AtomicRmwCmpxchg32(m, v199, int32(0), v202, v202+int32(1))
														if v202 != v206 {
															continue
														} else {
															break
														}
														break
													}
													F___wasilibc_futex_wake_wasix(m, v199, int32(2147483647))
													mBase = m.M
												} else {
												}
											}
											v217 = F___pthread_mutex_unlock(m, int32(27465520))
											mBase = m.M
											v218 = int32(27468704)
											v219 = F___pthread_mutex_lock(m, v218)
											mBase = m.M
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468048, 0, 8))) = v188
											v223 = F___pthread_mutex_unlock(m, v218)
											mBase = m.M
											v225 = F___pthread_mutex_unlock(m, int32(27464524))
											mBase = m.M
											if v167&int32(1) == int32(0) {
												v263 = v169
												v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
												v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
												if v269 == int32(5) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
													F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
													mBase = m.M
													v277 = m.ExcPending
													if v277 != 0 {
														return int32(0)
													} else {
														if v263 == int32(0) {
															v293 = v2
															m.G0 = v12 + int32(16)
															return v293
														} else {
															F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
															mBase = m.M
															v283 = m.ExcPending
															if v283 != 0 {
																return int32(0)
															} else {
																v293 = int32(1)
																m.G0 = v12 + int32(16)
																return v293
															}
														}
													}
												} else {
													if v263 == int32(0) {
														v293 = v2
														m.G0 = v12 + int32(16)
														return v293
													} else {
														F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
														mBase = m.M
														v283 = m.ExcPending
														if v283 != 0 {
															return int32(0)
														} else {
															v293 = int32(1)
															m.G0 = v12 + int32(16)
															return v293
														}
													}
												}
											} else {
												v231 = F___pthread_mutex_lock(m, int32(27465680))
												mBase = m.M
												v234 = int32(27467360)
												for {
													v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
													v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
													if v245 != v24 {
														v234 = v242 + int32(8)
														continue
													} else {
														break
													}
													break
												}
												v248 = F___pthread_mutex_unlock(m, int32(27465680))
												mBase = m.M
												F__Z28ha_commit_checkpoint_requestPvPFvS_E(m, v242, int32(9371))
												mBase = m.M
												v251 = m.ExcPending
												if v251 != 0 {
													return int32(0)
												} else {
													F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), v24, int32(1))
													mBase = m.M
													v255 = m.ExcPending
													if v255 != 0 {
														return int32(0)
													} else {
														v263 = v169
														v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
														v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
														if v269 == int32(5) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
															F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
															mBase = m.M
															v277 = m.ExcPending
															if v277 != 0 {
																return int32(0)
															} else {
																if v263 == int32(0) {
																	v293 = v2
																	m.G0 = v12 + int32(16)
																	return v293
																} else {
																	F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
																	mBase = m.M
																	v283 = m.ExcPending
																	if v283 != 0 {
																		return int32(0)
																	} else {
																		v293 = int32(1)
																		m.G0 = v12 + int32(16)
																		return v293
																	}
																}
															}
														} else {
															if v263 == int32(0) {
																v293 = v2
																m.G0 = v12 + int32(16)
																return v293
															} else {
																F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
																mBase = m.M
																v283 = m.ExcPending
																if v283 != 0 {
																	return int32(0)
																} else {
																	v293 = int32(1)
																	m.G0 = v12 + int32(16)
																	return v293
																}
															}
														}
													}
												}
											}
										} else {
											v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27467508, 0, 1))))
											if v57 == int32(1) {
												v60 = int32(27467512)
												v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467512, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467512, 0, 4))) = v62 + int32(1)
												v66 = int32(27465760)
												v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465760, 0, 4)))
												if v68 == int32(0) {
													v72 = F___private_cond_signal(m, v66, int32(-1))
													mBase = m.M
												} else {
													v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465760, 12, 4)))
													if v73 != 0 {
														v75 = int32(27465768)
														for {
															v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465768, 0, 4)))
															v82 = base.AtomicRmwCmpxchg32(m, v75, int32(0), v78, v78+int32(1))
															if v78 != v82 {
																continue
															} else {
																break
															}
															break
														}
														F___wasilibc_futex_wake_wasix(m, v75, int32(2147483647))
														mBase = m.M
													} else {
													}
												}
											} else {
												v93 = F___pthread_mutex_lock(m, int32(27465520))
												mBase = m.M
												v95 = int32(27465288)
												v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 104, 4)))
												if v99 == int32(3) {
													v103 = int32(27465336)
													v104 = F___pthread_mutex_lock(m, v103)
													mBase = m.M
													v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 8, 8)))
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 36, 4)))
													v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 40, 4)))
													v108 = F___pthread_mutex_unlock(m, v103)
													mBase = m.M
													v128 = v105 + base.I64_extend_i32_s(v107-v106)
												} else {
													v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
													if v99 == int32(2) {
														v117 = int32(40)
													} else {
														v117 = int32(16)
													}
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v117)), 0, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 28, 4)))
													v128 = v112 + base.I64_extend_i32_s(v119-v120)
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468072, 0, 8))) = v128
												v130 = int32(27465812)
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 0, 4)))
												if v132 == int32(0) {
													v136 = F___private_cond_signal(m, v130, int32(-1))
													mBase = m.M
												} else {
													v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 12, 4)))
													if v137 != 0 {
														v139 = int32(27465820)
														for {
															v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465820, 0, 4)))
															v146 = base.AtomicRmwCmpxchg32(m, v139, int32(0), v142, v142+int32(1))
															if v142 != v146 {
																continue
															} else {
																break
															}
															break
														}
														F___wasilibc_futex_wake_wasix(m, v139, int32(2147483647))
														mBase = m.M
													} else {
													}
												}
												v157 = F___pthread_mutex_unlock(m, int32(27465520))
												mBase = m.M
											}
											v158 = int32(0)
											v163 = F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m, v158, v12+int32(15), v158)
											mBase = m.M
											v164 = m.ExcPending
											if v164 != 0 {
												return int32(0)
											} else {
												if v163 != 0 {
													v167 = v158
													v169 = v163
												} else {
													v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
													v167 = v166
													v169 = int32(0)
												}
												v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
												if v174 == int32(2) {
													v177 = int32(27465328)
												} else {
													v177 = int32(27465304)
												}
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
												v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
												v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
												v184 = F___pthread_mutex_lock(m, int32(27465520))
												mBase = m.M
												v188 = v180 + base.I64_extend_i32_s(v178-v182)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468072, 0, 8))) = v188
												v190 = int32(27465812)
												v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 0, 4)))
												if v192 == int32(0) {
													v196 = F___private_cond_signal(m, v190, int32(-1))
													mBase = m.M
												} else {
													v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 12, 4)))
													if v197 != 0 {
														v199 = int32(27465820)
														for {
															v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465820, 0, 4)))
															v206 = base.AtomicRmwCmpxchg32(m, v199, int32(0), v202, v202+int32(1))
															if v202 != v206 {
																continue
															} else {
																break
															}
															break
														}
														F___wasilibc_futex_wake_wasix(m, v199, int32(2147483647))
														mBase = m.M
													} else {
													}
												}
												v217 = F___pthread_mutex_unlock(m, int32(27465520))
												mBase = m.M
												v218 = int32(27468704)
												v219 = F___pthread_mutex_lock(m, v218)
												mBase = m.M
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468048, 0, 8))) = v188
												v223 = F___pthread_mutex_unlock(m, v218)
												mBase = m.M
												v225 = F___pthread_mutex_unlock(m, int32(27464524))
												mBase = m.M
												if v167&int32(1) == int32(0) {
													v263 = v169
													v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
													v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
													if v269 == int32(5) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
														F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
														mBase = m.M
														v277 = m.ExcPending
														if v277 != 0 {
															return int32(0)
														} else {
															if v263 == int32(0) {
																v293 = v2
																m.G0 = v12 + int32(16)
																return v293
															} else {
																F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
																mBase = m.M
																v283 = m.ExcPending
																if v283 != 0 {
																	return int32(0)
																} else {
																	v293 = int32(1)
																	m.G0 = v12 + int32(16)
																	return v293
																}
															}
														}
													} else {
														if v263 == int32(0) {
															v293 = v2
															m.G0 = v12 + int32(16)
															return v293
														} else {
															F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
															mBase = m.M
															v283 = m.ExcPending
															if v283 != 0 {
																return int32(0)
															} else {
																v293 = int32(1)
																m.G0 = v12 + int32(16)
																return v293
															}
														}
													}
												} else {
													v231 = F___pthread_mutex_lock(m, int32(27465680))
													mBase = m.M
													v234 = int32(27467360)
													for {
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
														v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
														if v245 != v24 {
															v234 = v242 + int32(8)
															continue
														} else {
															break
														}
														break
													}
													v248 = F___pthread_mutex_unlock(m, int32(27465680))
													mBase = m.M
													F__Z28ha_commit_checkpoint_requestPvPFvS_E(m, v242, int32(9371))
													mBase = m.M
													v251 = m.ExcPending
													if v251 != 0 {
														return int32(0)
													} else {
														F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), v24, int32(1))
														mBase = m.M
														v255 = m.ExcPending
														if v255 != 0 {
															return int32(0)
														} else {
															v263 = v169
															v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
															v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
															if v269 == int32(5) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
																F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
																mBase = m.M
																v277 = m.ExcPending
																if v277 != 0 {
																	return int32(0)
																} else {
																	if v263 == int32(0) {
																		v293 = v2
																		m.G0 = v12 + int32(16)
																		return v293
																	} else {
																		F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
																		mBase = m.M
																		v283 = m.ExcPending
																		if v283 != 0 {
																			return int32(0)
																		} else {
																			v293 = int32(1)
																			m.G0 = v12 + int32(16)
																			return v293
																		}
																	}
																}
															} else {
																if v263 == int32(0) {
																	v293 = v2
																	m.G0 = v12 + int32(16)
																	return v293
																} else {
																	F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
																	mBase = m.M
																	v283 = m.ExcPending
																	if v283 != 0 {
																		return int32(0)
																	} else {
																		v293 = int32(1)
																		m.G0 = v12 + int32(16)
																		return v293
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
				}
			}
		} else {
			v257 = F___pthread_mutex_unlock(m, int32(27464524))
			mBase = m.M
			v263 = int32(0)
			v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
			v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 556, 4)))
			if v269 == int32(5) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v268 + int32(18)
				F__Z15sql_print_errorPKcz(m, int32(8948175), v12)
				mBase = m.M
				v277 = m.ExcPending
				if v277 != 0 {
					return int32(0)
				} else {
					if v263 == int32(0) {
						v293 = v2
						m.G0 = v12 + int32(16)
						return v293
					} else {
						F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
						mBase = m.M
						v283 = m.ExcPending
						if v283 != 0 {
							return int32(0)
						} else {
							v293 = int32(1)
							m.G0 = v12 + int32(16)
							return v293
						}
					}
				}
			} else {
				if v263 == int32(0) {
					v293 = v2
					m.G0 = v12 + int32(16)
					return v293
				} else {
					F__Z15sql_print_errorPKcz(m, int32(8853646), int32(0))
					mBase = m.M
					v283 = m.ExcPending
					if v283 != 0 {
						return int32(0)
					} else {
						v293 = int32(1)
						m.G0 = v12 + int32(16)
						return v293
					}
				}
			}
		}
	}
}
func F__ZN13MYSQL_BIN_LOGD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2860, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2856, 4)))
	if v5 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v4
	} else {
	}
	if v4 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2856, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v7
	} else {
	}
	if l0 == int32(0) {
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v12 == int32(0) {
		} else {
			v16 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v19 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v16))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
