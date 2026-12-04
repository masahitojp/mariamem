package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z14btr_pcur_resetP10btr_pcur_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v16 int32
	_ = v16
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v2 == int32(0) {
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v6 == int32(0) {
		} else {
			v10 = F_malloc_usable_size(m, v2)
			mBase = m.M
			v13 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v10))
		}
	}
	F_dlfree(m, v2)
	mBase = m.M
	v15, v15__h = 0x0, 0x0
	v16 = int32(0)
	base.Simd_p_v128_store(m, l0, v16, v15, v15__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(8)
	return
}
func F__Z14buf_load_abortv(m *base.Module) {
	var v2 int32
	_ = v2
	v2 = int32(1)
	base.AtomicStore32_8(m, int32(27619334), int32(0), v2)
	return
}
func F__Z14fill_variablesP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	v4 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2384, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		v16 = v14
	} else {
		v16 = int32(0)
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	if base.Ui32(v17) < base.Ui32(int32(18625632)) {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
		if v30 == int32(15) {
			v41 = int32(52)
			v43 = int32(1)
			if v41 == int32(17) {
				v54 = v43
				v55 = v4
				v60 = int32(0)
				v61 = v54
				v62 = v55
				v63 = int32(2)
			} else {
				v46 = int32(1)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4096, 4)))
				if v48 != int32(2) {
					v60 = v46
					v61 = v43
					v62 = v4
					v63 = v46
				} else {
					v54 = v43
					v55 = v4
					v60 = int32(0)
					v61 = v54
					v62 = v55
					v63 = int32(2)
				}
			}
		} else {
			v33 = int32(1)
			v60 = v33
			v61 = v4
			v62 = v33
			v63 = v33
		}
	} else {
		if base.Ui32(int32(18627876)) < base.Ui32(v17) {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			if v30 == int32(15) {
				v41 = int32(52)
				v43 = int32(1)
				if v41 == int32(17) {
					v54 = v43
					v55 = v4
					v60 = int32(0)
					v61 = v54
					v62 = v55
					v63 = int32(2)
				} else {
					v46 = int32(1)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4096, 4)))
					if v48 != int32(2) {
						v60 = v46
						v61 = v43
						v62 = v4
						v63 = v46
					} else {
						v54 = v43
						v55 = v4
						v60 = int32(0)
						v61 = v54
						v62 = v55
						v63 = int32(2)
					}
				}
			} else {
				v33 = int32(1)
				v60 = v33
				v61 = v4
				v62 = v33
				v63 = v33
			}
		} else {
			v23 = v17 - int32(18625632)
			v25 = base.I32_div_s(v23, int32(44))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			if v26 != int32(15) {
				v36 = int32(1)
				if v23 != int32(748) {
					v60 = v36
					v61 = v4
					v62 = v36
					v63 = v36
				} else {
					v54 = v4
					v55 = v36
					v60 = int32(0)
					v61 = v54
					v62 = v55
					v63 = int32(2)
				}
			} else {
				v41 = v25
				v43 = int32(1)
				if v41 == int32(17) {
					v54 = v43
					v55 = v4
					v60 = int32(0)
					v61 = v54
					v62 = v55
					v63 = int32(2)
				} else {
					v46 = int32(1)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4096, 4)))
					if v48 != int32(2) {
						v60 = v46
						v61 = v43
						v62 = v4
						v63 = v46
					} else {
						v54 = v43
						v55 = v4
						v60 = int32(0)
						v61 = v54
						v62 = v55
						v63 = int32(2)
					}
				}
			}
		}
	}
	v64 = F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST(m, l0, l2, l1)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		return int32(0)
	} else {
		v68 = int32(27406960)
		v69 = F___pthread_mutex_lock(m, v68)
		mBase = m.M
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v70 + int32(1)
		v74 = F___pthread_mutex_unlock(m, v68)
		mBase = m.M
		if v60 == int32(0) {
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
			v88 = int32(12)
			v92 = F_alloc_root(m, v85, v87*v88+v88)
			mBase = m.M
			v93 = m.ExcPending
			if v93 != 0 {
				return int32(0)
			} else {
				if v92 != 0 {
					if v87 <= int32(0) {
						v173 = v92
					} else {
						if v63 != int32(2) {
							v99 = v92
							v103 = int32(0)
							for {
								v110 = int32(27473164)
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 12, 4)))
								if base.Ui32(v103) < base.Ui32(v112) {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 20, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v103*int32(12))), 8, 4)))
									v119 = v118
								} else {
									v119 = int32(0)
								}
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(8))), 0, 4))) = int32(19)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(4))), 0, 4))) = v119
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v120
								v130 = v99 + int32(12)
								v132 = v103 + int32(1)
								if v87 != v132 {
									v99 = v130
									v103 = v132
									continue
								} else {
									break
								}
								break
							}
							v173 = v130
						} else {
							v135 = v92
							v139 = int32(0)
							for {
								v146 = int32(27473164)
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 12, 4)))
								if base.Ui32(v139) < base.Ui32(v148) {
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 20, 4)))
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v139*int32(12))), 8, 4)))
									v155 = v154
								} else {
									v155 = int32(0)
								}
								v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 104, 2))))
								if v156&int32(1022) == int32(0) {
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4))) = int32(19)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v155
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v161
									v168 = v135 + int32(12)
								} else {
									v168 = v135
								}
								v171 = v139 + int32(1)
								if v87 != v171 {
									v135 = v168
									v139 = v171
									continue
								} else {
									break
								}
								break
							}
							v173 = v168
						}
					}
					if v61 != 0 {
						v185 = int32(12)
						v186 = base.I32_div_s(v173-v92, v185)
						F_my_qsort(m, v92, v186, v185, int32(9906))
						mBase = m.M
						v190 = m.ExcPending
						if v190 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8))) = int64(0)
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
							v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
							mBase = m.M
							v210 = m.ExcPending
							if v210 != 0 {
								return int32(0)
							} else {
								v211 = int32(27406960)
								v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
								if v213 != 0 {
									v214 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
									if v216 != 0 {
										v228 = F_pthread_cond_signal(m, int32(27406984))
										mBase = m.M
									} else {
									}
								} else {
									v217 = F___pthread_mutex_lock(m, v211)
									mBase = m.M
									v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
									v220 = v218 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
									if v220 != 0 {
									} else {
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
										if v222 == int32(0) {
										} else {
											v228 = F_pthread_cond_signal(m, int32(27406984))
											mBase = m.M
										}
									}
								}
								v230 = F___pthread_mutex_unlock(m, v211)
								mBase = m.M
								return v209
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8))) = int64(0)
						v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
						v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
						mBase = m.M
						v210 = m.ExcPending
						if v210 != 0 {
							return int32(0)
						} else {
							v211 = int32(27406960)
							v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
							if v213 != 0 {
								v214 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
								if v216 != 0 {
									v228 = F_pthread_cond_signal(m, int32(27406984))
									mBase = m.M
								} else {
								}
							} else {
								v217 = F___pthread_mutex_lock(m, v211)
								mBase = m.M
								v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
								v220 = v218 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
								if v220 != 0 {
								} else {
									v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
									if v222 == int32(0) {
									} else {
										v228 = F_pthread_cond_signal(m, int32(27406984))
										mBase = m.M
									}
								}
							}
							v230 = F___pthread_mutex_unlock(m, v211)
							mBase = m.M
							return v209
						}
					}
				} else {
					v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
					v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
					mBase = m.M
					v210 = m.ExcPending
					if v210 != 0 {
						return int32(0)
					} else {
						v211 = int32(27406960)
						v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
						if v213 != 0 {
							v214 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
							if v216 != 0 {
								v228 = F_pthread_cond_signal(m, int32(27406984))
								mBase = m.M
							} else {
							}
						} else {
							v217 = F___pthread_mutex_lock(m, v211)
							mBase = m.M
							v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
							v220 = v218 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
							if v220 != 0 {
							} else {
								v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
								if v222 == int32(0) {
								} else {
									v228 = F_pthread_cond_signal(m, int32(27406984))
									mBase = m.M
								}
							}
						}
						v230 = F___pthread_mutex_unlock(m, v211)
						mBase = m.M
						return v209
					}
				}
			}
		} else {
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1804, 4)))
			if v77 != 0 {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402864, 0, 4)))
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1808, 4)))
				if base.Ui32(v79) <= base.Ui32(v80) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
					v88 = int32(12)
					v92 = F_alloc_root(m, v85, v87*v88+v88)
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						if v92 != 0 {
							if v87 <= int32(0) {
								v173 = v92
							} else {
								if v63 != int32(2) {
									v99 = v92
									v103 = int32(0)
									for {
										v110 = int32(27473164)
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 12, 4)))
										if base.Ui32(v103) < base.Ui32(v112) {
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 20, 4)))
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v103*int32(12))), 8, 4)))
											v119 = v118
										} else {
											v119 = int32(0)
										}
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(8))), 0, 4))) = int32(19)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(4))), 0, 4))) = v119
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v120
										v130 = v99 + int32(12)
										v132 = v103 + int32(1)
										if v87 != v132 {
											v99 = v130
											v103 = v132
											continue
										} else {
											break
										}
										break
									}
									v173 = v130
								} else {
									v135 = v92
									v139 = int32(0)
									for {
										v146 = int32(27473164)
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 12, 4)))
										if base.Ui32(v139) < base.Ui32(v148) {
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 20, 4)))
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v139*int32(12))), 8, 4)))
											v155 = v154
										} else {
											v155 = int32(0)
										}
										v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 104, 2))))
										if v156&int32(1022) == int32(0) {
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4))) = int32(19)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v155
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v161
											v168 = v135 + int32(12)
										} else {
											v168 = v135
										}
										v171 = v139 + int32(1)
										if v87 != v171 {
											v135 = v168
											v139 = v171
											continue
										} else {
											break
										}
										break
									}
									v173 = v168
								}
							}
							if v61 != 0 {
								v185 = int32(12)
								v186 = base.I32_div_s(v173-v92, v185)
								F_my_qsort(m, v92, v186, v185, int32(9906))
								mBase = m.M
								v190 = m.ExcPending
								if v190 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8))) = int64(0)
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
									v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										return int32(0)
									} else {
										v211 = int32(27406960)
										v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
										if v213 != 0 {
											v214 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
											v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
											if v216 != 0 {
												v228 = F_pthread_cond_signal(m, int32(27406984))
												mBase = m.M
											} else {
											}
										} else {
											v217 = F___pthread_mutex_lock(m, v211)
											mBase = m.M
											v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
											v220 = v218 - int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
											if v220 != 0 {
											} else {
												v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
												if v222 == int32(0) {
												} else {
													v228 = F_pthread_cond_signal(m, int32(27406984))
													mBase = m.M
												}
											}
										}
										v230 = F___pthread_mutex_unlock(m, v211)
										mBase = m.M
										return v209
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8))) = int64(0)
								v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
								v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
								mBase = m.M
								v210 = m.ExcPending
								if v210 != 0 {
									return int32(0)
								} else {
									v211 = int32(27406960)
									v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
									if v213 != 0 {
										v214 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
										if v216 != 0 {
											v228 = F_pthread_cond_signal(m, int32(27406984))
											mBase = m.M
										} else {
										}
									} else {
										v217 = F___pthread_mutex_lock(m, v211)
										mBase = m.M
										v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
										v220 = v218 - int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
										if v220 != 0 {
										} else {
											v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
											if v222 == int32(0) {
											} else {
												v228 = F_pthread_cond_signal(m, int32(27406984))
												mBase = m.M
											}
										}
									}
									v230 = F___pthread_mutex_unlock(m, v211)
									mBase = m.M
									return v209
								}
							}
						} else {
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
							v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
							mBase = m.M
							v210 = m.ExcPending
							if v210 != 0 {
								return int32(0)
							} else {
								v211 = int32(27406960)
								v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
								if v213 != 0 {
									v214 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
									if v216 != 0 {
										v228 = F_pthread_cond_signal(m, int32(27406984))
										mBase = m.M
									} else {
									}
								} else {
									v217 = F___pthread_mutex_lock(m, v211)
									mBase = m.M
									v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
									v220 = v218 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
									if v220 != 0 {
									} else {
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
										if v222 == int32(0) {
										} else {
											v228 = F_pthread_cond_signal(m, int32(27406984))
											mBase = m.M
										}
									}
								}
								v230 = F___pthread_mutex_unlock(m, v211)
								mBase = m.M
								return v209
							}
						}
					}
				} else {
					F__Z30sync_dynamic_session_variablesP3THDb(m, l0, int32(1))
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return int32(0)
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
						v88 = int32(12)
						v92 = F_alloc_root(m, v85, v87*v88+v88)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							if v92 != 0 {
								if v87 <= int32(0) {
									v173 = v92
								} else {
									if v63 != int32(2) {
										v99 = v92
										v103 = int32(0)
										for {
											v110 = int32(27473164)
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 12, 4)))
											if base.Ui32(v103) < base.Ui32(v112) {
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 20, 4)))
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v103*int32(12))), 8, 4)))
												v119 = v118
											} else {
												v119 = int32(0)
											}
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(8))), 0, 4))) = int32(19)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(4))), 0, 4))) = v119
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v120
											v130 = v99 + int32(12)
											v132 = v103 + int32(1)
											if v87 != v132 {
												v99 = v130
												v103 = v132
												continue
											} else {
												break
											}
											break
										}
										v173 = v130
									} else {
										v135 = v92
										v139 = int32(0)
										for {
											v146 = int32(27473164)
											v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 12, 4)))
											if base.Ui32(v139) < base.Ui32(v148) {
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 20, 4)))
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v139*int32(12))), 8, 4)))
												v155 = v154
											} else {
												v155 = int32(0)
											}
											v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 104, 2))))
											if v156&int32(1022) == int32(0) {
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4))) = int32(19)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v155
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v161
												v168 = v135 + int32(12)
											} else {
												v168 = v135
											}
											v171 = v139 + int32(1)
											if v87 != v171 {
												v135 = v168
												v139 = v171
												continue
											} else {
												break
											}
											break
										}
										v173 = v168
									}
								}
								if v61 != 0 {
									v185 = int32(12)
									v186 = base.I32_div_s(v173-v92, v185)
									F_my_qsort(m, v92, v186, v185, int32(9906))
									mBase = m.M
									v190 = m.ExcPending
									if v190 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8))) = int64(0)
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
										v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
										mBase = m.M
										v210 = m.ExcPending
										if v210 != 0 {
											return int32(0)
										} else {
											v211 = int32(27406960)
											v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
											if v213 != 0 {
												v214 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
												if v216 != 0 {
													v228 = F_pthread_cond_signal(m, int32(27406984))
													mBase = m.M
												} else {
												}
											} else {
												v217 = F___pthread_mutex_lock(m, v211)
												mBase = m.M
												v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
												v220 = v218 - int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
												if v220 != 0 {
												} else {
													v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
													if v222 == int32(0) {
													} else {
														v228 = F_pthread_cond_signal(m, int32(27406984))
														mBase = m.M
													}
												}
											}
											v230 = F___pthread_mutex_unlock(m, v211)
											mBase = m.M
											return v209
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8))) = int64(0)
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
									v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										return int32(0)
									} else {
										v211 = int32(27406960)
										v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
										if v213 != 0 {
											v214 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
											v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
											if v216 != 0 {
												v228 = F_pthread_cond_signal(m, int32(27406984))
												mBase = m.M
											} else {
											}
										} else {
											v217 = F___pthread_mutex_lock(m, v211)
											mBase = m.M
											v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
											v220 = v218 - int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
											if v220 != 0 {
											} else {
												v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
												if v222 == int32(0) {
												} else {
													v228 = F_pthread_cond_signal(m, int32(27406984))
													mBase = m.M
												}
											}
										}
										v230 = F___pthread_mutex_unlock(m, v211)
										mBase = m.M
										return v209
									}
								}
							} else {
								v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
								v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
								mBase = m.M
								v210 = m.ExcPending
								if v210 != 0 {
									return int32(0)
								} else {
									v211 = int32(27406960)
									v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
									if v213 != 0 {
										v214 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
										if v216 != 0 {
											v228 = F_pthread_cond_signal(m, int32(27406984))
											mBase = m.M
										} else {
										}
									} else {
										v217 = F___pthread_mutex_lock(m, v211)
										mBase = m.M
										v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
										v220 = v218 - int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
										if v220 != 0 {
										} else {
											v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
											if v222 == int32(0) {
											} else {
												v228 = F_pthread_cond_signal(m, int32(27406984))
												mBase = m.M
											}
										}
									}
									v230 = F___pthread_mutex_unlock(m, v211)
									mBase = m.M
									return v209
								}
							}
						}
					}
				}
			} else {
				F__Z30sync_dynamic_session_variablesP3THDb(m, l0, int32(1))
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return int32(0)
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
					v88 = int32(12)
					v92 = F_alloc_root(m, v85, v87*v88+v88)
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						if v92 != 0 {
							if v87 <= int32(0) {
								v173 = v92
							} else {
								if v63 != int32(2) {
									v99 = v92
									v103 = int32(0)
									for {
										v110 = int32(27473164)
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 12, 4)))
										if base.Ui32(v103) < base.Ui32(v112) {
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 20, 4)))
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v103*int32(12))), 8, 4)))
											v119 = v118
										} else {
											v119 = int32(0)
										}
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(8))), 0, 4))) = int32(19)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(4))), 0, 4))) = v119
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v120
										v130 = v99 + int32(12)
										v132 = v103 + int32(1)
										if v87 != v132 {
											v99 = v130
											v103 = v132
											continue
										} else {
											break
										}
										break
									}
									v173 = v130
								} else {
									v135 = v92
									v139 = int32(0)
									for {
										v146 = int32(27473164)
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 12, 4)))
										if base.Ui32(v139) < base.Ui32(v148) {
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473164, 20, 4)))
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v139*int32(12))), 8, 4)))
											v155 = v154
										} else {
											v155 = int32(0)
										}
										v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 104, 2))))
										if v156&int32(1022) == int32(0) {
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4))) = int32(19)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v155
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v161
											v168 = v135 + int32(12)
										} else {
											v168 = v135
										}
										v171 = v139 + int32(1)
										if v87 != v171 {
											v135 = v168
											v139 = v171
											continue
										} else {
											break
										}
										break
									}
									v173 = v168
								}
							}
							if v61 != 0 {
								v185 = int32(12)
								v186 = base.I32_div_s(v173-v92, v185)
								F_my_qsort(m, v92, v186, v185, int32(9906))
								mBase = m.M
								v190 = m.ExcPending
								if v190 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8))) = int64(0)
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
									v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										return int32(0)
									} else {
										v211 = int32(27406960)
										v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
										if v213 != 0 {
											v214 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
											v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
											if v216 != 0 {
												v228 = F_pthread_cond_signal(m, int32(27406984))
												mBase = m.M
											} else {
											}
										} else {
											v217 = F___pthread_mutex_lock(m, v211)
											mBase = m.M
											v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
											v220 = v218 - int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
											if v220 != 0 {
											} else {
												v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
												if v222 == int32(0) {
												} else {
													v228 = F_pthread_cond_signal(m, int32(27406984))
													mBase = m.M
												}
											}
										}
										v230 = F___pthread_mutex_unlock(m, v211)
										mBase = m.M
										return v209
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8))) = int64(0)
								v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
								v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
								mBase = m.M
								v210 = m.ExcPending
								if v210 != 0 {
									return int32(0)
								} else {
									v211 = int32(27406960)
									v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
									if v213 != 0 {
										v214 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
										if v216 != 0 {
											v228 = F_pthread_cond_signal(m, int32(27406984))
											mBase = m.M
										} else {
										}
									} else {
										v217 = F___pthread_mutex_lock(m, v211)
										mBase = m.M
										v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
										v220 = v218 - int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
										if v220 != 0 {
										} else {
											v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
											if v222 == int32(0) {
											} else {
												v228 = F_pthread_cond_signal(m, int32(27406984))
												mBase = m.M
											}
										}
									}
									v230 = F___pthread_mutex_unlock(m, v211)
									mBase = m.M
									return v209
								}
							}
						} else {
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
							v209 = F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m, l0, v16, v92, v63, int32(0), int32(16786528), v208, v62, v64)
							mBase = m.M
							v210 = m.ExcPending
							if v210 != 0 {
								return int32(0)
							} else {
								v211 = int32(27406960)
								v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
								if v213 != 0 {
									v214 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v214)
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
									if v216 != 0 {
										v228 = F_pthread_cond_signal(m, int32(27406984))
										mBase = m.M
									} else {
									}
								} else {
									v217 = F___pthread_mutex_lock(m, v211)
									mBase = m.M
									v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
									v220 = v218 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v220
									if v220 != 0 {
									} else {
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
										if v222 == int32(0) {
										} else {
											v228 = F_pthread_cond_signal(m, int32(27406984))
											mBase = m.M
										}
									}
								}
								v230 = F___pthread_mutex_unlock(m, v211)
								mBase = m.M
								return v209
							}
						}
					}
				}
			}
		}
	}
}
func F__Z14free_tmp_tableP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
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
	var v81 int32
	_ = v81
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
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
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
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155, v155__h uint64
	_, _ = v155, v155__h
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v14, v14__h = base.Simd_p_v128_load_rng(m, l1, int32(560), int32(560), int32(32))
	v16, v16__h = base.Simd_p_v128_load_nc(m, l1, int32(576))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 592, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18549856, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18549860, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v17
	base.Simd_p_v128_store(m, v11, int32(24), v16, v16__h)
	base.Simd_p_v128_store(m, v11, int32(8), v14, v14__h)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v30 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	if v93 != 0 {
		goto L19
	} else {
		goto L20
	}
L2:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 1))))
	if v33 != int32(1) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 476, 4)))
	if v36 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 404, 4)))
	switch v37 - int32(1) {
	case 0:
		goto L10
	case 1:
		goto L9
	default:
		v61 = v30
		goto L7
	}
L5:
	;
	v75 = v30
	goto L6
L6:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 360, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 780, 4)))
	m.T0[v79].(func(*base.Module, int32, int32))(m, v75, v77)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L11
	} else {
		goto L14
	}
L7:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 320, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v61, int32(16))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L11
	} else {
		goto L13
	}
L8:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v55)), 0, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, v30)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v49 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 352, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 404, 4))) = v49
	v54 = int32(644)
	goto L8
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 388, 4))) = int32(64)
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 404, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 352, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 332, 4))) = v42
	v54 = int32(636)
	goto L8
L11:
	;
	return
L12:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v61 = v60
	goto L7
L13:
	;
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10240, 8)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 160, 8)))
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 144, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10240, 8))) = v67 + (v69 + v70)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v75 = v74
	goto L6
L14:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v82 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 4)))
	m.T0[v84].(func(*base.Module, int32))(m, v82)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L11
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 1))) = uint8(v87)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v87
	goto L1
L18:
	;
	goto L17
L19:
	;
	v98 = v93
	v100 = v92 + int32(4)
	goto L22
L20:
	;
	goto L21
L21:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 468, 4)))
	if v119 != int32(-1) {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 372, 4)))
	m.T0[v105].(func(*base.Module, int32))(m, v98)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L11
	} else {
		goto L24
	}
L23:
	;
	goto L21
L24:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	if v108 != 0 {
		v98 = v108
		v100 = v100 + int32(4)
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v123 = int32(27406052)
	v124 = F___pthread_mutex_lock(m, v123)
	mBase = m.M
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406080, 0, 4)))
	v131 = v126 + int32(base.Ui32(v119)>>(uint(int32(3))%32))&int32(536870904)
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 8))) = v132 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(v119))
	v139 = F___pthread_mutex_unlock(m, v123)
	mBase = m.M
	goto L29
L27:
	;
	goto L28
L28:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 432, 4)))
	F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L11
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v147 == int32(1) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v150 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))) = uint8(v150)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	F_my_free(m, v152)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L11
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v155, v155__h = 0x0, 0x0
	v156 = int32(0)
	base.Simd_p_v128_store(m, l1+int32(168), v156, v155, v155__h)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
	if v158 == v156 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L33
L35:
	;
	F_free_root(m, v11+int32(8), int32(0))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L11
	} else {
		goto L38
	}
L36:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 148, 4)))
	if v161 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 148, 4))) = int32(0)
	goto L35
L38:
	;
	if l0 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	m.G0 = v11 + int32(48)
	return
L40:
	;
	v176 = F__current_thd(m)
	mBase = m.M
	v177 = v176
	goto L42
L41:
	;
	v177 = l0
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 7168, 4))) = int32(0)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 7164, 4))) = v21
	goto L39
}
func F__Z14ha_lock_engineP3THDPK10handlerton(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	if l1 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7<<(uint(int32(2))%32))), 27460256, 4)))
		v11 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l0, v10)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
func F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(4294967296)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v12 == v9 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	if l4 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v77
L5:
	;
	v21 = v9
	goto L8
L6:
	;
	goto L7
L7:
	;
	v50 = v9
	goto L19
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v21
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v27 = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, v24, l2, v21+int32(16))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v27
	if int32(0) < v27 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v40 = int32(8)
	goto L14
L13:
	;
	if int32(0) <= v27 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v21)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v42 != v43 {
		v21 = v42
		goto L8
	} else {
		goto L18
	}
L15:
	;
	return int32(0)
L16:
	;
	goto L17
L17:
	;
	v40 = int32(4)
	goto L14
L18:
	;
	v77 = v27
	goto L4
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v50
	v55 = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l2, v50+int32(16))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L10
	} else {
		goto L21
	}
L20:
	;
	v77 = v55
	goto L4
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v55
	if int32(0) < v55 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v66 = int32(8)
	goto L24
L23:
	;
	if int32(0) <= v55 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v50)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v68 != v69 {
		v50 = v68
		goto L19
	} else {
		goto L28
	}
L25:
	;
	return int32(0)
L26:
	;
	goto L27
L27:
	;
	v66 = int32(4)
	goto L24
L28:
	;
	goto L20
}
func F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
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
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v13 = base.I64_extend_i32_u(v10) * base.I64_extend_i32_u(l1)
	v15 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16859808), v8, l2, v13, v10, int32(0))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4))))
			F_posix_fadvise(m, v43, v13, v45, int32(4))
			mBase = m.M
			v48 = base.B2i32(v15 == int32(0))
			return v48
		} else {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
			if v20 == int32(0) {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4))))
				F_posix_fadvise(m, v43, v13, v45, int32(4))
				mBase = m.M
				v48 = base.B2i32(v15 == int32(0))
				return v48
			} else {
				v23 = int32(0)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
				v27 = F__Z21log_tmp_block_encryptPKhmPhyb(m, l2, v25, l3, v13, v23)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					if v27 == int32(0) {
						v48 = v23
					} else {
						v33 = int32(0)
						v34 = base.AtomicRmwAdd32(m, int32(27686976), v33, int32(1))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
						if v36 == v33 {
						} else {
							base.MemoryCopy(m, l2, l3, v36)
						}
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4))))
						F_posix_fadvise(m, v43, v13, v45, int32(4))
						mBase = m.M
						v48 = base.B2i32(v15 == int32(0))
					}
					return v48
				}
			}
		}
	}
}
func F__Z14wsrep_xid_uuidPK5xid_t(m *base.Module, l0 int32) int32 {
	return int32(17017312)
}
