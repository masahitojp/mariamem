package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL30binlog_commit_flush_stmt_cacheP3THDbP17binlog_cache_mngr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	v6 = m.G0
	v8 = v6 - int32(224)
	m.G0 = v8
	v14 = int32(0)
	v15 = int32(1)
	v18 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v8+int32(8), l0, int32(8728740), int32(6), v14, v15, v15, v14)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		v25 = int32(0)
		v26 = int32(m.ExcTag)
		v27 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v30 = F__ZN15Query_log_eventD2Ev(m, v25)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
		} else {
			{
				m.ExcTag = uint32(v26)
				m.ExcVals[0] = uint64(v27)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v21 = int32(0)
		v23 = F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m, l0, l2, v18, l1, int32(1), v21, v21)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			v25 = v18
			v26 = int32(m.ExcTag)
			v27 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v30 = F__ZN15Query_log_eventD2Ev(m, v25)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
			} else {
				{
					m.ExcTag = uint32(v26)
					m.ExcVals[0] = uint64(v27)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16754308)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 4)))
			if v37 != 0 {
				F_my_free(m, v37)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16752116)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
					if v48 == int32(0) {
						m.G0 = v8 + int32(224)
						return v23
					} else {
						v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 42, 1))))
						if v51&int32(1) == int32(0) {
							m.G0 = v8 + int32(224)
							return v23
						} else {
							F_my_free(m, v48)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v8 + int32(224)
								return v23
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16752116)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
				if v48 == int32(0) {
					m.G0 = v8 + int32(224)
					return v23
				} else {
					v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 42, 1))))
					if v51&int32(1) == int32(0) {
						m.G0 = v8 + int32(224)
						return v23
					} else {
						F_my_free(m, v48)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(224)
							return v23
						}
					}
				}
			}
		}
	}
}
func F__ZL30fix_binlog_format_after_updateP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	if l2 != int32(1) {
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
		if v6 != 0 {
		} else {
			v7 = int32(2)
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
			if v9 == v7 {
				v12 = v7
			} else {
				v12 = int32(1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9620, 4))) = v12
		}
	}
	return int32(0)
}
func F__ZL30innodb_stopword_table_validateP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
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
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	v7 = m.G0
	v9 = v7 - int32(96)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(80)
	if l2 != 0 {
		if l3 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v18 = m.T0[v17].(func(*base.Module, int32, int32, int32) int32)(m, l3, v9+int32(16), v9+int32(12))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v22 = F__ZL16check_trx_existsP3THD(m, l0)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					v26 = int32(0)
					v30 = base.AtomicRmwCmpxchg32(m, int32(18741824), v26, v26, int32(2147483647))
					if v30 != 0 {
						F__ZN10dict_sys_t9lock_waitEv(m)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							v47 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1439, 1))) = uint8(v47)
							if v18 != 0 {
								v51 = F__Z24fts_valid_stopword_tablePKcPS0_(m, v18, int32(0))
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									v55 = base.B2i32(v51 == int32(0))
									v56 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1439, 1))) = uint8(v56)
									v58 = int32(18741824)
									for {
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
										v70 = int32(1)
										v74 = v69 & int32(2147483647)
										if v74 != v70 {
											v77 = v69 - v70
										} else {
											v77 = int32(0)
										}
										if v74 != int32(2147483647) {
											v81 = v77
										} else {
											v81 = int32(0)
										}
										v83 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v69, v81)
										if v83 != v69 {
											continue
										} else {
											break
										}
										break
									}
									if v81 != 0 {
									} else {
										v85 = int32(0)
										if base.B2i32(v68 == v85)&base.B2i32(v85 <= v69) != 0 {
										} else {
											F___wasilibc_futex_wake_wasix(m, v58, v74)
											mBase = m.M
										}
									}
									if v55 == int32(0) {
										if v9+int32(16) == v18 {
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											v100 = F_thd_strmake(m, l0, v18, v99)
											mBase = m.M
											v101 = m.ExcPending
											if v101 != 0 {
												return int32(0)
											} else {
												v102 = v100
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v102
												m.G0 = v9 + int32(96)
												return v55
											}
										} else {
											v102 = v18
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v102
											m.G0 = v9 + int32(96)
											return v55
										}
									} else {
										m.G0 = v9 + int32(96)
										return v55
									}
								}
							} else {
								v55 = int32(0)
								v56 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1439, 1))) = uint8(v56)
								v58 = int32(18741824)
								for {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
									v70 = int32(1)
									v74 = v69 & int32(2147483647)
									if v74 != v70 {
										v77 = v69 - v70
									} else {
										v77 = int32(0)
									}
									if v74 != int32(2147483647) {
										v81 = v77
									} else {
										v81 = int32(0)
									}
									v83 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v69, v81)
									if v83 != v69 {
										continue
									} else {
										break
									}
									break
								}
								if v81 != 0 {
								} else {
									v85 = int32(0)
									if base.B2i32(v68 == v85)&base.B2i32(v85 <= v69) != 0 {
									} else {
										F___wasilibc_futex_wake_wasix(m, v58, v74)
										mBase = m.M
									}
								}
								if v55 == int32(0) {
									if v9+int32(16) == v18 {
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										v100 = F_thd_strmake(m, l0, v18, v99)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											v102 = v100
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v102
											m.G0 = v9 + int32(96)
											return v55
										}
									} else {
										v102 = v18
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v102
										m.G0 = v9 + int32(96)
										return v55
									}
								} else {
									m.G0 = v9 + int32(96)
									return v55
								}
							}
						}
					} else {
						v47 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1439, 1))) = uint8(v47)
						if v18 != 0 {
							v51 = F__Z24fts_valid_stopword_tablePKcPS0_(m, v18, int32(0))
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v55 = base.B2i32(v51 == int32(0))
								v56 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1439, 1))) = uint8(v56)
								v58 = int32(18741824)
								for {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
									v70 = int32(1)
									v74 = v69 & int32(2147483647)
									if v74 != v70 {
										v77 = v69 - v70
									} else {
										v77 = int32(0)
									}
									if v74 != int32(2147483647) {
										v81 = v77
									} else {
										v81 = int32(0)
									}
									v83 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v69, v81)
									if v83 != v69 {
										continue
									} else {
										break
									}
									break
								}
								if v81 != 0 {
								} else {
									v85 = int32(0)
									if base.B2i32(v68 == v85)&base.B2i32(v85 <= v69) != 0 {
									} else {
										F___wasilibc_futex_wake_wasix(m, v58, v74)
										mBase = m.M
									}
								}
								if v55 == int32(0) {
									if v9+int32(16) == v18 {
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										v100 = F_thd_strmake(m, l0, v18, v99)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											v102 = v100
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v102
											m.G0 = v9 + int32(96)
											return v55
										}
									} else {
										v102 = v18
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v102
										m.G0 = v9 + int32(96)
										return v55
									}
								} else {
									m.G0 = v9 + int32(96)
									return v55
								}
							}
						} else {
							v55 = int32(0)
							v56 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1439, 1))) = uint8(v56)
							v58 = int32(18741824)
							for {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
								v70 = int32(1)
								v74 = v69 & int32(2147483647)
								if v74 != v70 {
									v77 = v69 - v70
								} else {
									v77 = int32(0)
								}
								if v74 != int32(2147483647) {
									v81 = v77
								} else {
									v81 = int32(0)
								}
								v83 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v69, v81)
								if v83 != v69 {
									continue
								} else {
									break
								}
								break
							}
							if v81 != 0 {
							} else {
								v85 = int32(0)
								if base.B2i32(v68 == v85)&base.B2i32(v85 <= v69) != 0 {
								} else {
									F___wasilibc_futex_wake_wasix(m, v58, v74)
									mBase = m.M
								}
							}
							if v55 == int32(0) {
								if v9+int32(16) == v18 {
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v100 = F_thd_strmake(m, l0, v18, v99)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										return int32(0)
									} else {
										v102 = v100
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v102
										m.G0 = v9 + int32(96)
										return v55
									}
								} else {
									v102 = v18
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v102
									m.G0 = v9 + int32(96)
									return v55
								}
							} else {
								m.G0 = v9 + int32(96)
								return v55
							}
						}
					}
				}
			}
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760729), int32(8706166), int32(18082))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760716), int32(8706166), int32(18081))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL30innodb_write_io_threads_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621308, 0, 4))) = v6
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621304, 0, 4)))
	F__Z13os_aio_resizemm(m, v9, v6)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		return
	}
}
func F__ZL30row_ins_foreign_report_add_errP5trx_tP14dict_foreign_tPKhPK8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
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
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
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
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int64
	_ = v269
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v285 int64
	_ = v285
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v301 int64
	_ = v301
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(48)
	m.G0 = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v5
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(48)
	return
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	goto L3
L3:
	;
	F__ZL20row_ins_set_detailedP5trx_tP14dict_foreign_t(m, l0, l1)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		v264 = v5
		v265 = v5
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if int32(0) <= v52 {
		goto L1
	} else {
		goto L69
	}
L5:
	;
	v268 = int32(m.ExcTag)
	v269 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	if v265 < int32(0) {
		goto L61
	} else {
		goto L62
	}
L6:
	;
	F__ZL25row_ins_foreign_trx_printP5trx_t(m, l0)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		v264 = v5
		v265 = v5
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v30 = F_fwrite(m, int32(8923731), int32(39), int32(1), v22)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		v264 = v5
		v265 = v5
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v22, l0, v32)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		v264 = v5
		v265 = v5
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v38 = F_fwrite(m, int32(8947620), int32(2), int32(1), v22)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		v264 = v5
		v265 = v5
		goto L5
	} else {
		goto L10
	}
L10:
	;
	F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m, v13+int32(20), l0, l1, int32(1))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		v264 = v5
		v265 = v5
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v45
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8))) = v47
	v49 = base.I32_wrap_i64(v47)
	v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 43, 1))))
	if v52 < int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v55 = v49
	goto L14
L13:
	;
	v55 = v13 + int32(32)
	goto L14
L14:
	;
	v56 = F_fputs(m, v55, v22)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		v264 = v49
		v265 = v52
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v58 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v74 = F_fwrite(m, int32(8947234), int32(8), int32(1), v22)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		v264 = v49
		v265 = v52
		goto L5
	} else {
		goto L22
	}
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v59
	v64 = F_fprintf(m, v22, int32(8506647), v13+int32(16))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		v264 = v49
		v265 = v52
		goto L5
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v69 = F_fwrite(m, int32(8643658), int32(16), int32(1), v22)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		v264 = v49
		v265 = v52
		goto L5
	} else {
		goto L21
	}
L20:
	;
	goto L16
L21:
	;
	goto L16
L22:
	;
	F__Z12dtuple_printP8_IO_FILEPK8dtuple_t(m, v22, l3)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		v264 = v49
		v265 = v52
		goto L5
	} else {
		goto L23
	}
L23:
	;
	v81 = F_fwrite(m, int32(8923686), int32(21), int32(1), v22)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		v264 = v49
		v265 = v52
		goto L5
	} else {
		goto L24
	}
L24:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v22, l0, v83)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		v264 = v49
		v265 = v52
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v87
	v90 = F_fprintf(m, v22, int32(8947243), v13)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		v264 = v49
		v265 = v52
		goto L5
	} else {
		goto L26
	}
L26:
	;
	if l2 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	F_fputc(m, int32(10), v22)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		v264 = v49
		v265 = v52
		goto L5
	} else {
		goto L60
	}
L28:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if l2&(v95-int32(1))&int32(65531) == int32(112) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v103 = int32(0)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v112 = F__Z24page_dir_find_owner_slotPKh(m, l2)
	mBase = m.M
	if v112 <= v103 {
		v249 = v103
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v253 = l2
	goto L31
L31:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t(m, v22, v253, v254)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		v264 = v49
		v265 = v52
		goto L5
	} else {
		goto L59
	}
L32:
	;
	if v249 == int32(0) {
		goto L27
	} else {
		goto L58
	}
L33:
	;
	goto L32
L34:
	;
	v116 = int32(0) - v111
	v117 = v116 & l2
	v122 = int32(8)
	v123 = v117 + v111 - v112<<(uint(int32(1))%32) - v122
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 2))))
	v129 = v124<<(uint(v122)%32) | int32(base.Ui32(v124)>>(uint(v122)%32))
	v131 = v129 & int32(65535)
	if base.Ui32(v131) < base.Ui32(int32(99)) {
		v249 = v103
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v134 = v116 & v123
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(40))), 0, 2))))
	v138 = int32(8)
	if base.Ui32((v137<<(uint(v138)%32)|int32(base.Ui32(v137)>>(uint(v138)%32)))&int32(65535)) < base.Ui32(v131) {
		v249 = v103
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v148 = v134 + v129&int32(65535)
	v149 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 42, 1))))
	if v149 < int32(0) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v249 = v237
	goto L33
L38:
	;
	v205 = v148
	goto L53
L39:
	;
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 64, 2))))
	if v201 != 0 {
		v237 = v157
		goto L37
	} else {
		goto L52
	}
L40:
	;
	v198 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 64, 2))))
	if v198 == int32(0) {
		v237 = v157
		goto L37
	} else {
		goto L51
	}
L41:
	;
	v157 = v148
	goto L44
L42:
	;
	goto L43
L43:
	;
	if l2 != v148 {
		goto L38
	} else {
		goto L50
	}
L44:
	;
	v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157-int32(2))), 0, 2))))
	if v166 == int32(0) {
		v249 = v103
		goto L33
	} else {
		goto L46
	}
L45:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157-int32(3))), 0, 1))))
	switch v193 & int32(7) {
	case 0, 4:
		goto L40
	case 1:
		goto L39
	case 2:
		v237 = v157
		goto L37
	default:
		v249 = v103
		goto L33
	}
L46:
	;
	v169 = int32(8)
	v177 = (v111 - int32(1)) & (v157 + (v166<<(uint(v169)%32)|int32(base.Ui32(v166)>>(uint(v169)%32)))&int32(65535))
	if base.Ui32(v177) < base.Ui32(int32(99)) {
		v249 = v103
		goto L33
	} else {
		goto L47
	}
L47:
	;
	v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(40))), 0, 2))))
	v181 = int32(8)
	if base.Ui32((v180<<(uint(v181)%32)|int32(base.Ui32(v180)>>(uint(v181)%32)))&int32(65535)) < base.Ui32(v177) {
		v249 = v103
		goto L33
	} else {
		goto L48
	}
L48:
	;
	v189 = v177 + v117
	if l2 != v189 {
		v157 = v189
		goto L44
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	v237 = int32(0)
	goto L37
L51:
	;
	v249 = v103
	goto L33
L52:
	;
	v249 = v103
	goto L33
L53:
	;
	v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205-int32(2))), 0, 2))))
	v215 = int32(8)
	v221 = (v214<<(uint(v215)%32) | int32(base.Ui32(v214)>>(uint(v215)%32))) & int32(65535)
	if base.Ui32(v221) < base.Ui32(int32(101)) {
		v249 = v103
		goto L33
	} else {
		goto L55
	}
L54:
	;
	v237 = v205
	goto L37
L55:
	;
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(40))), 0, 2))))
	v225 = int32(8)
	if base.Ui32((v224<<(uint(v225)%32)|int32(base.Ui32(v224)>>(uint(v225)%32)))&int32(65535)) < base.Ui32(v221) {
		v249 = v103
		goto L33
	} else {
		goto L56
	}
L56:
	;
	v233 = v221 + v117
	if l2 != v233 {
		v205 = v233
		goto L53
	} else {
		goto L57
	}
L57:
	;
	goto L54
L58:
	;
	v253 = v249
	goto L31
L59:
	;
	goto L27
L60:
	;
	v262 = F___pthread_mutex_unlock(m, int32(27619004))
	mBase = m.M
	goto L4
L61:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
	if v264 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L63
L63:
	;
	{
		m.ExcTag = uint32(v268)
		m.ExcVals[0] = uint64(v269)
		m.ExcPending = 1
	}
	goto L68
L64:
	;
	goto L63
L65:
	;
	F_dlfree(m, v264)
	mBase = m.M
	goto L64
L66:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v278 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v282 = F_malloc_usable_size(m, v264)
	mBase = m.M
	v285 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v282))
	goto L65
L68:
	;
	return
L69:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
	if v49 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L1
L71:
	;
	F_dlfree(m, v49)
	mBase = m.M
	goto L70
L72:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v294 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v298 = F_malloc_usable_size(m, v49)
	mBase = m.M
	v301 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v298))
	goto L71
}
func F__ZL31create_json_schema_prefix_itemsP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(48))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v16)
			v18 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16748048)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v6 + int32(32)
		} else {
		}
		return v6
	}
}
func F__ZL31fil_crypt_complete_rotate_spaceP15rotate_thread_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int64
	_ = v126
	var v129 int64
	_ = v129
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int64
	_ = v205
	var v208 int32
	_ = v208
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int64
	_ = v235
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v278 int32
	_ = v278
	v14 = m.G0
	v16 = v14 - int32(720)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4)))
	v21 = v19 + int32(100)
	v22 = F___pthread_mutex_lock(m, v21)
	mBase = m.M
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	v278 = F___pthread_mutex_unlock(m, v21)
	mBase = m.M
	m.G0 = v16 + int32(720)
	return
L2:
	;
	v262 = F___pthread_mutex_lock(m, v21)
	mBase = m.M
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 161, 1))) = uint8(v263)
	goto L1
L3:
	;
	F__ZN5mtr_tD2Ev(m, v16)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L27
	} else {
		goto L65
	}
L4:
	;
	v27 = v23 - int32(16)
	goto L6
L5:
	;
	v27 = int32(0)
	goto L6
L6:
	;
	v29 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v27, int32(92), 4)))))
	if base.Ui32(v29) <= base.Ui32(int32(1073741823)) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 156, 4)))
	if base.Ui32(v32) < base.Ui32(v33) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 144, 4)))
	if v246 != 0 {
		goto L61
	} else {
		goto L62
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 156, 4))) = v32
	v36 = v32
	goto L12
L11:
	;
	v36 = v33
	goto L12
L12:
	;
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 168, 8)))
	if base.Ui64(v38) < base.Ui64(v37) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 168, 8))) = v37
	goto L15
L14:
	;
	goto L15
L15:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 144, 4)))
	if v41 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v43 = v41 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 144, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 148, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 4)))
	if base.Ui32(v45) < base.Ui32(v46) {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824251), int32(8702263), int32(2152))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L27
	} else {
		goto L60
	}
L19:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 162, 1))))
	if v43|v48 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4))) = v36
	v51 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 161, 1))) = uint8(v51)
	v53 = F___pthread_mutex_unlock(m, v21)
	mBase = m.M
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v56 = v54 - int32(16)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 116, 4)))
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 168, 8)))
	if v58 == int64(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 92, 4)))
	if v145 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L22:
	;
	v62 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(76), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v62) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(0)
	v70 = m.G0
	v71 = int32(16)
	v72 = v70 - v71
	m.G0 = v72
	v75 = F___clock_gettime(m, int32(1), v72)
	mBase = m.M
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	v77 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))))
	m.G0 = v72 + v71
	goto L24
L24:
	;
	goto L25
L25:
	;
	v97 = F__Z20buf_flush_list_spaceP11fil_space_tPm(m, v56, v16)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v99 == int32(0) {
		goto L21
	} else {
		goto L30
	}
L27:
	;
	return
L28:
	;
	if v97 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	goto L26
L30:
	;
	v105 = m.G0
	v106 = int32(16)
	v107 = v105 - v106
	m.G0 = v107
	v110 = F___clock_gettime(m, int32(1), v107)
	mBase = m.M
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
	v112 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4))))
	m.G0 = v107 + v106
	goto L31
L31:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v119 + v120
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v119 + v123
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v129 = base.I64_div_u_s(v112+v111*int64(1000000000)-(v77+v76*int64(1000000000)), int64(1000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v126 + v129
	goto L21
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 84, 4))) = int32(0)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v151 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v54, int32(76), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v151) {
		goto L2
	} else {
		goto L35
	}
L35:
	;
	goto L36
L36:
	;
	goto L39
L38:
	;
	v234 = int32(m.ExcTag)
	v235 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN5mtr_tD2Ev(m, v16)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L27
	} else {
		goto L59
	}
L39:
	;
	v155 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 688, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4))) = v155
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v155
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v16 + int32(32)
	v170 = v16 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 176, 4))) = v170
	v173 = v16 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 4))) = v170
	goto L42
L40:
	;
	v177 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 688, 4))) = v177
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4))) = v177
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 2))) = uint16(v177)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v177
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v177
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 712, 4))) = v177
	v194 = v16 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 176, 4))) = v194
	v197 = v16 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 4))) = v194
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 6, 1))))
	v203 = v201 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 6, 1))) = uint8(v203)
	goto L43
L42:
	;
	goto L40
L43:
	;
	v205 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 176, 4)))
	if v208&int32(16) != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	goto L46
L45:
	;
	goto L47
L46:
	;
	v222 = int32(0)
	v225 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v205<<(uint(int64(32))%64), int32(2), v222, int32(16), v16, v222)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L38
	} else {
		goto L50
	}
L47:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	if v225 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
	if v227 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	F__ZN5mtr_t6commitEv(m, v16)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L38
	} else {
		goto L58
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v56
	goto L56
L55:
	;
	goto L56
L56:
	;
	F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t(m, v57, v225, v16)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L38
	} else {
		goto L57
	}
L57:
	;
	goto L53
L58:
	;
	goto L3
L59:
	;
	{
		m.ExcTag = uint32(v234)
		m.ExcVals[0] = uint64(v235)
		m.ExcPending = 1
	}
	goto L27
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 144, 4))) = v246 - int32(1)
	goto L1
L62:
	;
	goto L63
L63:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824251), int32(8702263), int32(2178))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L27
	} else {
		goto L64
	}
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	goto L2
}
func F__ZL31multi_update_check_table_accessP3THDP10TABLE_LISTyPb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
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
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v70 int64
	_ = v70
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	if v10 != 0 {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
		if v13 != 0 {
			v17 = v13
			for {
				v20 = v8 + int32(15)
				v23 = m.G0
				v25 = v23 - int32(16)
				m.G0 = v25
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 244, 4)))
				if v27 != 0 {
					v28 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 15, 1))) = uint8(v28)
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 260, 4)))
					if v30 != 0 {
						v34 = v30
						for {
							v38 = F__ZL31multi_update_check_table_accessP3THDP10TABLE_LISTyPb(m, v34, l1, v25+int32(15))
							mBase = m.M
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
							if v39 != 0 {
								v34 = v39
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 15, 1))))
					v47 = v45 | v46
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v47)
					v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 504, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 512, 8))) = (v49 ^ int64(-1)) & int64(1)
				} else {
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 481, 1))))
					if v55&int32(2) != 0 {
					} else {
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 4)))
						v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 440, 8)))
						v64 = v58 | base.B2i32(v60&l1 != int64(0))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v64)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 180, 4)))
						if v66 != 0 {
						} else {
							v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 504, 8)))
							v68 = int64(-1)
							v70 = int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 512, 8))) = (v67 ^ v68) & v70
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 4)))
							v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 616, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 624, 8))) = (v74 ^ v68) & v70
						}
					}
				}
				m.G0 = v25 + int32(16)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				if v89 != 0 {
					v17 = v89
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))))
		v97 = v95 | v96
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
		v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 8))) = (v99 ^ int64(-1)) & int64(1)
	} else {
		v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 481, 1))))
		if v105&int32(2) != 0 {
		} else {
			v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 440, 8)))
			v114 = v108 | base.B2i32(v110&l1 != int64(0))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v114)
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
			if v116 != 0 {
			} else {
				v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 8)))
				v118 = int64(-1)
				v120 = int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 8))) = (v117 ^ v118) & v120
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 616, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 624, 8))) = (v124 ^ v118) & v120
			}
		}
	}
	m.G0 = v8 + int32(16)
	return int32(0)
}
func F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v6 - int32(16) {
	case 0:
		goto L2
	default:
		goto L3
	case 2:
		goto L4
	}
L1:
	;
	return v58
L2:
	;
	v32 = int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v33 != int32(96) {
		v58 = v32
		goto L1
	} else {
		goto L15
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8758895), int32(8702402), int32(112))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L8
	} else {
		goto L14
	}
L4:
	;
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v10 == int32(0) {
		v58 = v9
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v13 = v10
	goto L6
L6:
	;
	v18 = F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm(m, v13, l1, l2)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	return int32(0)
L8:
	;
	return int32(0)
L9:
	;
	if v18 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8))), 0, 4)))
	if v24 != 0 {
		v13 = v24
		goto L6
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L7
L13:
	;
	v58 = v9
	goto L1
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	if l2 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	goto L18
L18:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v42 = v41
	v44 = l2
	goto L19
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v40 == v47 {
		v58 = v32
		goto L1
	} else {
		goto L21
	}
L20:
	;
	return int32(0)
L21:
	;
	v52 = v44 - int32(1)
	if v52 != 0 {
		v42 = v42 + int32(336)
		v44 = v52
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
}
func F__ZL32btr_search_build_page_hash_indexP12dict_index_tP11buf_block_tRN7btr_sea9partitionEj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v330 int32
	_ = v330
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v408 int64
	_ = v408
	var v410 int64
	_ = v410
	var v413 int64
	_ = v413
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v455 int32
	_ = v455
	var v464 int32
	_ = v464
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v550 int32
	_ = v550
	var v552 int64
	_ = v552
	var v554 int64
	_ = v554
	var v557 int64
	_ = v557
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v598 int64
	_ = v598
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v618 int64
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v659 int32
	_ = v659
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v714 int64
	_ = v714
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v760 int32
	_ = v760
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v785 int32
	_ = v785
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v802 int32
	_ = v802
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	v1 = l0
	v4 = l3
	v5 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(512)
	m.G0 = v20
	v24 = base.AtomicLoad32_8u(m, int32(18673664), v5)
	if v24 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v20 + int32(512)
	return
L2:
	;
	goto L3
L3:
	;
	goto L9
L4:
	;
	if v47 != 0 {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	goto L4
L7:
	;
	v47 = v45
	goto L6
L8:
	;
	v45 = int32(10)
	goto L7
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	switch v33&int32(2147483647) - int32(2147483646) {
	case 0:
		v45 = int32(6)
		goto L7
	case 1:
		goto L8
	default:
		goto L11
	}
L10:
	;
	v47 = int32(0)
	goto L6
L11:
	;
	v41 = base.AtomicRmwCmpxchg32(m, l2, int32(0), v33, v33+int32(1))
	if v41 != v33 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, l2)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v53 = int32(0)
	v55 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
	if v55 == v53 {
		v63 = v53
		goto L18
	} else {
		goto L19
	}
L16:
	;
	return
L17:
	;
	goto L15
L18:
	;
	v66 = base.AtomicLoad32_8u(m, int32(18673664), int32(0))
	goto L21
L19:
	;
	if v1 != v55 {
		v63 = int32(1)
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v61 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(208), 4)))))
	v63 = base.B2i32(v61 != v4)
	goto L18
L21:
	;
	goto L25
L22:
	;
	if v66 == int32(0) {
		goto L1
	} else {
		goto L37
	}
L24:
	;
	goto L22
L25:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v78 = int32(1)
	v82 = v77 & int32(2147483647)
	if v82 != v78 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v89 != 0 {
		goto L34
	} else {
		goto L35
	}
L27:
	;
	v85 = v77 - v78
	goto L29
L28:
	;
	v85 = int32(0)
	goto L29
L29:
	;
	if v82 != int32(2147483647) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v89 = v85
	goto L32
L31:
	;
	v89 = int32(0)
	goto L32
L32:
	;
	v91 = base.AtomicRmwCmpxchg32(m, l2, int32(0), v77, v89)
	if v91 != v77 {
		goto L25
	} else {
		goto L33
	}
L33:
	;
	goto L26
L34:
	;
	goto L24
L35:
	;
	v93 = int32(0)
	if base.B2i32(v76 == v93)&base.B2i32(v93 <= v77) != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	F___wasilibc_futex_wake_wasix(m, l2, v82)
	mBase = m.M
	goto L34
L37:
	;
	if v63 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m, l1, int32(0), v20)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L16
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v108 = v4 & int32(2147483647)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v110 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 42, 1))))
	if v110 < int32(0) {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	goto L40
L42:
	;
	v256 = v251
	v257 = v246
	v261 = v5
	v262 = v248
	v264 = v250
	goto L73
L43:
	;
	v246 = v240
	v248 = v243
	v250 = v5
	v251 = int32(2)
	goto L42
L44:
	;
	v237 = int32(0)
	v240 = v237
	v243 = v237
	goto L43
L45:
	;
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 97, 2))))
	if v113 == int32(0) {
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 99, 2))))
	v179 = int32(8)
	v185 = (v178<<(uint(v179)%32) | int32(base.Ui32(v178)>>(uint(v179)%32))) & int32(65535)
	if base.Ui32(v185) < base.Ui32(int32(116)) {
		goto L60
	} else {
		goto L61
	}
L48:
	;
	v116 = int32(0)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v121 = v119 - int32(1)
	v122 = int32(8)
	v132 = v121 & (v109 + (v113<<(uint(v122)%32)|int32(base.Ui32(v113)>>(uint(v122)%32)))&int32(65535) + int32(99))
	if base.Ui32(v132) < base.Ui32(int32(112)) {
		v240 = v116
		v243 = v116
		goto L43
	} else {
		goto L49
	}
L49:
	;
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(40))), 0, 2))))
	v138 = int32(8)
	v144 = (v137<<(uint(v138)%32) | int32(base.Ui32(v137)>>(uint(v138)%32))) & int32(65535)
	if base.Ui32(v144) < base.Ui32(v132) {
		goto L44
	} else {
		goto L50
	}
L50:
	;
	v146 = v132 + v109
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146-int32(5))), 0, 1))))
	if v149&int32(16) != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146-int32(2))), 0, 2))))
	if v154 == int32(0) {
		goto L44
	} else {
		goto L54
	}
L52:
	;
	v175 = v146
	v176 = int32(0)
	goto L53
L53:
	;
	v246 = v175
	v248 = v5
	v250 = v176
	v251 = int32(0)
	goto L42
L54:
	;
	v157 = int32(8)
	v165 = v121 & (v146 + (v154<<(uint(v157)%32)|int32(base.Ui32(v154)>>(uint(v157)%32)))&int32(65535))
	if base.Ui32(v165) < base.Ui32(int32(112)) {
		goto L44
	} else {
		goto L55
	}
L55:
	;
	if base.Ui32(v165) <= base.Ui32(v144) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v171 = v165 + v109
	goto L58
L57:
	;
	v171 = int32(0)
	goto L58
L58:
	;
	v175 = v171
	v176 = int32(0)
	goto L53
L59:
	;
	v246 = v230
	v248 = v5
	v250 = v5
	v251 = int32(1)
	goto L42
L60:
	;
	v230 = int32(0)
	goto L59
L61:
	;
	goto L62
L62:
	;
	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(40))), 0, 2))))
	v192 = int32(8)
	v196 = v191<<(uint(v192)%32) | int32(base.Ui32(v191)>>(uint(v192)%32))
	if base.Ui32(v196&int32(65535)) < base.Ui32(v185) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v230 = int32(0)
	goto L59
L64:
	;
	goto L65
L65:
	;
	v201 = v185 + v109
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201-int32(6))), 0, 1))))
	if v204&int32(16) == int32(0) {
		v230 = v201
		goto L59
	} else {
		goto L66
	}
L66:
	;
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201-int32(2))), 0, 2))))
	v212 = int32(8)
	v217 = int32(65535)
	v218 = (v211<<(uint(v212)%32) | int32(base.Ui32(v211)>>(uint(v212)%32))) & v217
	if base.Ui32(v218) <= base.Ui32(v196&v217) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v224 = v109 + v218
	goto L69
L68:
	;
	v224 = int32(0)
	goto L69
L69:
	;
	if base.Ui32(int32(116)) <= base.Ui32(v218) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v228 = v224
	goto L72
L71:
	;
	v228 = int32(0)
	goto L72
L72:
	;
	v230 = v228
	goto L59
L73:
	;
	switch v256 {
	case 0:
		goto L85
	case 1:
		goto L84
	default:
		goto L83
	}
L74:
	;
	goto L277
L75:
	;
	goto L74
L76:
	;
	v256 = int32(0)
	v257 = v779
	v262 = v815
	v264 = v816
	goto L73
L77:
	;
	v256 = int32(2)
	v257 = v802
	v261 = v806
	v262 = v807
	v264 = v809
	goto L73
L78:
	;
	v734 = F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m, v257, v1, v108)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L16
	} else {
		goto L260
	}
L79:
	;
	v714 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 504, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v714
	v727 = v455
	v729 = int32(1)
	goto L78
L80:
	;
	goto L244
L81:
	;
	v676 = base.AtomicLoad32_8u(m, int32(18673664), int32(0))
	if v676 != 0 {
		goto L80
	} else {
		goto L242
	}
L82:
	;
	v618 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1)), 0, 8)))
	v619 = F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj(m, v257, v618, v108)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L16
	} else {
		goto L224
	}
L83:
	;
	v280 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(80), 4)))))
	if v280 != 0 {
		goto L94
	} else {
		goto L95
	}
L84:
	;
	if v257 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L85:
	;
	if v257 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v802 = v257
	v806 = v261
	v807 = v264
	v809 = v264
	goto L77
L87:
	;
	goto L88
L88:
	;
	if v257 == v109+int32(112) {
		v802 = v257
		v806 = v261
		v807 = v264
		v809 = v264
		goto L77
	} else {
		goto L89
	}
L89:
	;
	v727 = v264
	v729 = v264
	goto L78
L90:
	;
	v802 = v257
	v806 = v261
	v807 = v261
	v809 = v264
	goto L77
L91:
	;
	goto L92
L92:
	;
	if v257 == v109+int32(116) {
		v802 = v257
		v806 = v261
		v807 = v261
		v809 = v264
		goto L77
	} else {
		goto L93
	}
L93:
	;
	v610 = v261
	v611 = v261
	goto L82
L94:
	;
	goto L103
L95:
	;
	goto L96
L96:
	;
	v282 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v291 = base.AtomicRmwXchg32(m, l2, int32(80), v282)
	if v291 == int32(0) {
		goto L94
	} else {
		goto L101
	}
L98:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L16
	} else {
		goto L100
	}
L99:
	;
	goto L97
L100:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L101:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v291)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L16
	} else {
		goto L102
	}
L102:
	;
	goto L94
L103:
	;
	v298 = int32(0)
	v302 = base.AtomicRmwCmpxchg32(m, l2, v298, v298, int32(2147483647))
	goto L107
L104:
	;
	if v302 != 0 {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	goto L104
L107:
	;
	goto L109
L109:
	;
	goto L106
L110:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, l2)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L16
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v310 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
	if v310 != 0 {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	goto L112
L114:
	;
	goto L123
L115:
	;
	v312 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(208), 4)))))
	if v312 == v4 {
		goto L114
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v315 = int32(0)
	v316 = base.AtomicLoad32_8u(m, int32(18673664), v315)
	if v316 == v315 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L75
L119:
	;
	F__ZN7btr_sea9partition15rollback_insertEv(m, l2)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L16
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v321 = int32(0)
	base.AtomicStore32_16(m, l1, int32(212), v321)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4))), uint32(v1))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(208), 4))), uint32(v4))
	v330 = base.AtomicRmwAdd32(m, v1, int32(76), int32(1))
	goto L114
L122:
	;
	goto L75
L123:
	;
	goto L127
L124:
	;
	goto L139
L126:
	;
	goto L124
L127:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v342 = int32(1)
	v346 = v341 & int32(2147483647)
	if v346 != v342 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v353 != 0 {
		goto L136
	} else {
		goto L137
	}
L129:
	;
	v349 = v341 - v342
	goto L131
L130:
	;
	v349 = int32(0)
	goto L131
L131:
	;
	if v346 != int32(2147483647) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v353 = v349
	goto L134
L133:
	;
	v353 = int32(0)
	goto L134
L134:
	;
	v355 = base.AtomicRmwCmpxchg32(m, l2, int32(0), v341, v353)
	if v355 != v341 {
		goto L127
	} else {
		goto L135
	}
L135:
	;
	goto L128
L136:
	;
	goto L126
L137:
	;
	v357 = int32(0)
	if base.B2i32(v340 == v357)&base.B2i32(v357 <= v341) != 0 {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	F___wasilibc_futex_wake_wasix(m, l2, v346)
	mBase = m.M
	goto L136
L139:
	;
	goto L145
L140:
	;
	if v386 != 0 {
		goto L149
	} else {
		goto L150
	}
L142:
	;
	goto L140
L143:
	;
	v386 = v384
	goto L142
L144:
	;
	v384 = int32(10)
	goto L143
L145:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	switch v372&int32(2147483647) - int32(2147483646) {
	case 0:
		v384 = int32(6)
		goto L143
	case 1:
		goto L144
	default:
		goto L147
	}
L146:
	;
	v386 = int32(0)
	goto L142
L147:
	;
	v380 = base.AtomicRmwCmpxchg32(m, l2, int32(0), v372, v372+int32(1))
	if v380 != v372 {
		goto L145
	} else {
		goto L148
	}
L148:
	;
	goto L146
L149:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, l2)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L16
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v393 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
	if v393 == int32(0) {
		goto L81
	} else {
		goto L153
	}
L152:
	;
	goto L151
L153:
	;
	v397 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(208), 4)))))
	if v397 != v4 {
		goto L80
	} else {
		goto L154
	}
L154:
	;
	v400 = int32(0)
	v401 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
	if v401&int32(64) == v400 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	if v262 != 0 {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	v406 = int32(27566600)
	v408 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566600, 0, 8)))
	v410 = v408 + base.I64_extend_i32_u(v262)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566600, 0, 8))) = v410
	v413 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566608, 0, 8)))
	if v410 <= v413 {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566608, 0, 8))) = v410
	goto L155
L158:
	;
	v422 = v20
	v428 = v262
	goto L161
L159:
	;
	v455 = v262
	goto L160
L160:
	;
	if v257 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L161:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+int32(4))), 0, 4)))
	F__ZN7btr_sea9partition6insertEjPKh(m, l2, v435, v438)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L16
	} else {
		goto L163
	}
L162:
	;
	v455 = v444
	goto L160
L163:
	;
	v444 = v428 - int32(1)
	if v444 != 0 {
		v422 = v422 + int32(8)
		v428 = v444
		goto L161
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	v598 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 504, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v598
	v610 = int32(1)
	v611 = v455
	goto L82
L166:
	;
	v544 = int32(0)
	v545 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
	if v545&int32(16) == v544 {
		goto L205
	} else {
		goto L206
	}
L167:
	;
	v464 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 42, 1))))
	if v464 < int32(0) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	if v257 == v109+int32(112) {
		goto L166
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	if v257 == v109+int32(116) {
		goto L166
	} else {
		goto L188
	}
L171:
	;
	goto L172
L172:
	;
	goto L176
L175:
	;
	goto L79
L176:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v481 = int32(1)
	v485 = v480 & int32(2147483647)
	if v485 != v481 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	if v492 != 0 {
		goto L185
	} else {
		goto L186
	}
L178:
	;
	v488 = v480 - v481
	goto L180
L179:
	;
	v488 = int32(0)
	goto L180
L180:
	;
	if v485 != int32(2147483647) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v492 = v488
	goto L183
L182:
	;
	v492 = int32(0)
	goto L183
L183:
	;
	v494 = base.AtomicRmwCmpxchg32(m, l2, int32(0), v480, v492)
	if v494 != v480 {
		goto L176
	} else {
		goto L184
	}
L184:
	;
	goto L177
L185:
	;
	goto L175
L186:
	;
	v496 = int32(0)
	if base.B2i32(v479 == v496)&base.B2i32(v496 <= v480) != 0 {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	F___wasilibc_futex_wake_wasix(m, l2, v485)
	mBase = m.M
	goto L185
L188:
	;
	goto L189
L189:
	;
	goto L193
L192:
	;
	goto L165
L193:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v519 = int32(1)
	v523 = v518 & int32(2147483647)
	if v523 != v519 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	if v530 != 0 {
		goto L202
	} else {
		goto L203
	}
L195:
	;
	v526 = v518 - v519
	goto L197
L196:
	;
	v526 = int32(0)
	goto L197
L197:
	;
	if v523 != int32(2147483647) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v530 = v526
	goto L200
L199:
	;
	v530 = int32(0)
	goto L200
L200:
	;
	v532 = base.AtomicRmwCmpxchg32(m, l2, int32(0), v518, v530)
	if v532 != v518 {
		goto L193
	} else {
		goto L201
	}
L201:
	;
	goto L194
L202:
	;
	goto L192
L203:
	;
	v534 = int32(0)
	if base.B2i32(v517 == v534)&base.B2i32(v534 <= v518) != 0 {
		goto L202
	} else {
		goto L204
	}
L204:
	;
	F___wasilibc_futex_wake_wasix(m, l2, v523)
	mBase = m.M
	goto L202
L205:
	;
	goto L208
L206:
	;
	v550 = int32(27566408)
	v552 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566408, 0, 8)))
	v554 = v552 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566408, 0, 8))) = v554
	v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566416, 0, 8)))
	if v552 < v557 {
		goto L205
	} else {
		goto L207
	}
L207:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566416, 0, 8))) = v554
	goto L205
L208:
	;
	goto L212
L211:
	;
	goto L1
L212:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v574 = int32(1)
	v578 = v573 & int32(2147483647)
	if v578 != v574 {
		goto L214
	} else {
		goto L215
	}
L213:
	;
	if v585 != 0 {
		goto L221
	} else {
		goto L222
	}
L214:
	;
	v581 = v573 - v574
	goto L216
L215:
	;
	v581 = int32(0)
	goto L216
L216:
	;
	if v578 != int32(2147483647) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v585 = v581
	goto L219
L218:
	;
	v585 = int32(0)
	goto L219
L219:
	;
	v587 = base.AtomicRmwCmpxchg32(m, l2, int32(0), v573, v585)
	if v587 != v573 {
		goto L212
	} else {
		goto L220
	}
L220:
	;
	goto L213
L221:
	;
	goto L211
L222:
	;
	v589 = int32(0)
	if base.B2i32(v572 == v589)&base.B2i32(v589 <= v573) != 0 {
		goto L221
	} else {
		goto L223
	}
L223:
	;
	F___wasilibc_futex_wake_wasix(m, l2, v578)
	mBase = m.M
	goto L221
L224:
	;
	v623 = v20 + v610<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 4, 4))) = v257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 4))) = v619
	v629 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257-int32(2))), 0, 2))))
	v630 = int32(8)
	v636 = (v629<<(uint(v630)%32) | int32(base.Ui32(v629)>>(uint(v630)%32))) & int32(65535)
	if base.Ui32(int32(116)) <= base.Ui32(v636) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v643 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(40))), 0, 2))))
	v644 = int32(8)
	if base.Ui32(v636) <= base.Ui32((v643<<(uint(v644)%32)|int32(base.Ui32(v643)>>(uint(v644)%32)))&int32(65535)) {
		goto L228
	} else {
		goto L229
	}
L226:
	;
	v653 = int32(0)
	goto L227
L227:
	;
	if v610 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L228:
	;
	v652 = v109 + v636
	goto L230
L229:
	;
	v652 = int32(0)
	goto L230
L230:
	;
	v653 = v652
	goto L227
L231:
	;
	v256 = int32(1)
	v257 = v653
	v261 = v671
	v262 = v672
	goto L73
L232:
	;
	v671 = int32(1)
	v672 = v611
	goto L231
L233:
	;
	goto L234
L234:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623-int32(8))), 0, 4)))
	if v619 == v659 {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	if v4 < int32(0) {
		goto L238
	} else {
		goto L239
	}
L236:
	;
	goto L237
L237:
	;
	v666 = int32(64)
	v668 = v610 + int32(1)
	if v668 == v666 {
		v802 = v653
		v806 = v668
		v807 = v666
		v809 = v264
		goto L77
	} else {
		goto L241
	}
L238:
	;
	v671 = v610
	v672 = v611
	goto L231
L239:
	;
	goto L240
L240:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623-int32(4))), 0, 4))) = v257
	v671 = v610
	v672 = v611
	goto L231
L241:
	;
	v671 = v668
	v672 = v666
	goto L231
L242:
	;
	F__ZN7btr_sea9partition15rollback_insertEv(m, l2)
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L16
	} else {
		goto L243
	}
L243:
	;
	goto L80
L244:
	;
	goto L248
L247:
	;
	goto L1
L248:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v690 = int32(1)
	v694 = v689 & int32(2147483647)
	if v694 != v690 {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	if v701 != 0 {
		goto L257
	} else {
		goto L258
	}
L250:
	;
	v697 = v689 - v690
	goto L252
L251:
	;
	v697 = int32(0)
	goto L252
L252:
	;
	if v694 != int32(2147483647) {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v701 = v697
	goto L255
L254:
	;
	v701 = int32(0)
	goto L255
L255:
	;
	v703 = base.AtomicRmwCmpxchg32(m, l2, int32(0), v689, v701)
	if v703 != v689 {
		goto L248
	} else {
		goto L256
	}
L256:
	;
	goto L249
L257:
	;
	goto L247
L258:
	;
	v705 = int32(0)
	if base.B2i32(v688 == v705)&base.B2i32(v705 <= v689) != 0 {
		goto L257
	} else {
		goto L259
	}
L259:
	;
	F___wasilibc_futex_wake_wasix(m, l2, v694)
	mBase = m.M
	goto L257
L260:
	;
	v738 = v20 + v729<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 4, 4))) = v257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4))) = v734
	v741 = int32(0)
	v744 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257-int32(2))), 0, 2))))
	if v744 == v741 {
		v779 = v741
		goto L261
	} else {
		goto L262
	}
L261:
	;
	if v729 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L262:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v752 = int32(8)
	v760 = (v749 - int32(1)) & (v257 + (v744<<(uint(v752)%32)|int32(base.Ui32(v744)>>(uint(v752)%32)))&int32(65535))
	if base.Ui32(v760) < base.Ui32(int32(112)) {
		v779 = int32(0)
		goto L261
	} else {
		goto L263
	}
L263:
	;
	v767 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(40))), 0, 2))))
	v768 = int32(8)
	if base.Ui32(v760) <= base.Ui32((v767<<(uint(v768)%32)|int32(base.Ui32(v767)>>(uint(v768)%32)))&int32(65535)) {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v776 = v109 + v760
	goto L266
L265:
	;
	v776 = int32(0)
	goto L266
L266:
	;
	v779 = v776
	goto L261
L267:
	;
	v815 = v727
	v816 = int32(1)
	goto L76
L268:
	;
	goto L269
L269:
	;
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738-int32(8))), 0, 4)))
	if v734 == v785 {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	if v4 < int32(0) {
		goto L273
	} else {
		goto L274
	}
L271:
	;
	goto L272
L272:
	;
	v792 = int32(64)
	v794 = v729 + int32(1)
	if v794 != v792 {
		v815 = v792
		v816 = v794
		goto L76
	} else {
		goto L276
	}
L273:
	;
	v815 = v727
	v816 = v729
	goto L76
L274:
	;
	goto L275
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738-int32(4))), 0, 4))) = v257
	v815 = v727
	v816 = v729
	goto L76
L276:
	;
	v802 = v779
	v806 = v261
	v807 = v792
	v809 = v794
	goto L77
L277:
	;
	goto L281
L278:
	;
	goto L1
L280:
	;
	goto L278
L281:
	;
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v829 = int32(1)
	v833 = v828 & int32(2147483647)
	if v833 != v829 {
		goto L283
	} else {
		goto L284
	}
L282:
	;
	if v840 != 0 {
		goto L290
	} else {
		goto L291
	}
L283:
	;
	v836 = v828 - v829
	goto L285
L284:
	;
	v836 = int32(0)
	goto L285
L285:
	;
	if v833 != int32(2147483647) {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v840 = v836
	goto L288
L287:
	;
	v840 = int32(0)
	goto L288
L288:
	;
	v842 = base.AtomicRmwCmpxchg32(m, l2, int32(0), v828, v840)
	if v842 != v828 {
		goto L281
	} else {
		goto L289
	}
L289:
	;
	goto L282
L290:
	;
	goto L280
L291:
	;
	v844 = int32(0)
	if base.B2i32(v827 == v844)&base.B2i32(v844 <= v828) != 0 {
		goto L290
	} else {
		goto L292
	}
L292:
	;
	F___wasilibc_futex_wake_wasix(m, l2, v833)
	mBase = m.M
	goto L290
}
func F__ZL32fts_tokenize_add_word_for_parserP23st_mysql_ftparser_paramPKciP30st_mysql_ftparser_boolean_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = l1 + l2
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v22 = l1
	v24 = v5
	goto L4
L2:
	;
	v53 = v5
	goto L3
L3:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v58 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v53
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v66
	F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm(m, v16, v13, v58)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L6
	} else {
		goto L15
	}
L4:
	;
	v30 = v24 + int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32) int32)(m, v18, v13+int32(28), v22, v17)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v53 = v30
	goto L3
L6:
	;
	return int32(0)
L7:
	;
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v42 = int32(0) - v35
	goto L10
L9:
	;
	v42 = int32(1)
	goto L10
L10:
	;
	if int32(0) < v35 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v45 = v35
	goto L13
L12:
	;
	v45 = v42
	goto L13
L13:
	;
	v46 = v22 + v45
	if base.Ui32(v46) < base.Ui32(v17) {
		v22 = v46
		v24 = v30
		goto L4
	} else {
		goto L14
	}
L14:
	;
	goto L5
L15:
	;
	m.G0 = v13 + int32(32)
	return int32(0)
}
func F__ZL32innodb_max_purge_lag_wait_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v118 int64
	_ = v118
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v155 int64
	_ = v155
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int64
	_ = v181
	var v185 int64
	_ = v185
	var v189 int64
	_ = v189
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v227 int32
	_ = v227
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v16 = F__ZN9trx_sys_t15history_exceedsEm(m, v15)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	if v16 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v21 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	v22 = F__ZN9trx_sys_t15history_exceedsEm(m, v15)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L3
	} else {
		goto L7
	}
L6:
	;
	v227 = F___pthread_mutex_lock(m, int32(27406416))
	mBase = m.M
	goto L1
L7:
	;
	if v22 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v26 = int32(27746216)
	goto L9
L9:
	;
	v35 = F_thd_kill_level(m, l0)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L11
	}
L10:
	;
	goto L6
L11:
	;
	if v35 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L13
L13:
	;
	v39 = F___pthread_rwlock_trywrlock(m, v26)
	mBase = m.M
	if v39 != int32(10) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v109 = int32(0)
	v110 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746432, 0, 8)))
	v115 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v118 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	goto L41
L16:
	;
	goto L14
L17:
	;
	goto L16
L18:
	;
	v44 = int32(-100)
	goto L19
L19:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v46 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v59 = F___pthread_rwlock_trywrlock(m, v26)
	mBase = m.M
	if v59 != int32(10) {
		goto L17
	} else {
		goto L27
	}
L21:
	;
	goto L20
L22:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v49 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v50 = base.AtomicFence(m)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v51 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v54 != 0 {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v55 = base.AtomicFence(m)
	v57 = v44 + int32(2)
	if v57 != 0 {
		v44 = v57
		goto L19
	} else {
		goto L26
	}
L26:
	;
	goto L21
L27:
	;
	goto L28
L28:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v65 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L17
L30:
	;
	v99 = F___pthread_rwlock_trywrlock(m, v26)
	mBase = m.M
	if v99 == int32(10) {
		goto L28
	} else {
		goto L40
	}
L31:
	;
	goto L32
L32:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v75 = base.AtomicRmwCmpxchg32(m, v26, int32(4), v71, v71+int32(1))
	if v71 != v75 {
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v78 = v65 | int32(-2147483648)
	v80 = base.AtomicRmwCmpxchg32(m, v26, int32(0), v65, v78)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v82 = F___timedwait(m, v26, v78)
	mBase = m.M
	goto L35
L34:
	;
	goto L33
L35:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v90 = base.AtomicRmwCmpxchg32(m, v26, int32(4), v86, v86-int32(1))
	if v86 != v90 {
		goto L35
	} else {
		goto L37
	}
L36:
	;
	if v82 == int32(0) {
		goto L30
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	if v82 != int32(27) {
		goto L17
	} else {
		goto L39
	}
L39:
	;
	goto L30
L40:
	;
	goto L29
L41:
	;
	goto L45
L42:
	;
	v155 = base.I64_div_u_s(v112, int64(5))
	if base.Ui64(v155) <= base.Ui64(int64(base.Ui64(v115-v110+v118&int64(8589934591))>>(uint(int64(2))%64))) {
		goto L57
	} else {
		goto L58
	}
L44:
	;
	goto L42
L45:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v130 = int32(1)
	v134 = v129 & int32(2147483647)
	if v134 != v130 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v141 != 0 {
		goto L54
	} else {
		goto L55
	}
L47:
	;
	v137 = v129 - v130
	goto L49
L48:
	;
	v137 = int32(0)
	goto L49
L49:
	;
	if v134 != int32(2147483647) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v141 = v137
	goto L52
L51:
	;
	v141 = int32(0)
	goto L52
L52:
	;
	v143 = base.AtomicRmwCmpxchg32(m, v26, int32(0), v129, v141)
	if v143 != v129 {
		goto L45
	} else {
		goto L53
	}
L53:
	;
	goto L46
L54:
	;
	goto L44
L55:
	;
	v145 = int32(0)
	if base.B2i32(v128 == v145)&base.B2i32(v145 <= v129) != 0 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	F___wasilibc_futex_wake_wasix(m, v26, v134)
	mBase = m.M
	goto L54
L57:
	;
	F__Z15buf_flush_aheadyb(m, v155+v110, int32(0))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L3
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	F__ZN11purge_sys_t18wake_if_not_activeEv(m)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L3
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = int64(100000000)
	v177 = m.G0
	v179 = v177 - int32(16)
	m.G0 = v179
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 8)))
	if v181 <= int64(0) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v216 = F__ZN9trx_sys_t15history_exceedsEm(m, v15)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L3
	} else {
		goto L72
	}
L63:
	;
	m.G0 = v179 + int32(16)
	goto L62
L64:
	;
	v185 = base.I64_div_u_s(v181, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 8))) = v185
	v189 = v185*int64(3294967296) + v181
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4))) = uint32(v189)
	v191 = m.G1
	goto L65
L65:
	;
	v197 = F_clock_nanosleep(m, v179)
	mBase = m.M
	if v197 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L63
L67:
	;
	v198 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))) = v197
	v202 = int32(-1)
	goto L69
L68:
	;
	v202 = int32(0)
	goto L69
L69:
	;
	if v202 != int32(-1) {
		goto L63
	} else {
		goto L70
	}
L70:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	if v205 == int32(27) {
		goto L65
	} else {
		goto L71
	}
L71:
	;
	goto L66
L72:
	;
	if v216 != 0 {
		goto L9
	} else {
		goto L73
	}
L73:
	;
	goto L10
}
func F__ZL32row_sel_sec_rec_is_for_clust_recPKhP12dict_index_tS0_S2_P9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v275 float64
	_ = v275
	var v276 float64
	_ = v276
	var v277 float64
	_ = v277
	var v278 float64
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v348 int32
	_ = v348
	var v349 float64
	_ = v349
	var v351 float64
	_ = v351
	var v355 float64
	_ = v355
	var v357 int32
	_ = v357
	var v359 float64
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380, v380__h uint64
	_, _ = v380, v380__h
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v418 int32
	_ = v418
	var v431 int32
	_ = v431
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v602 int32
	_ = v602
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v821 int32
	_ = v821
	var v822 int64
	_ = v822
	var v828 int32
	_ = v828
	var v838 int32
	_ = v838
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v880 int32
	_ = v880
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v947 int32
	_ = v947
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v962 int32
	_ = v962
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v1000 int32
	_ = v1000
	v6 = int32(0)
	v33 = m.G0
	v35 = v33 - int32(688)
	m.G0 = v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4)))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v38&int32(1)-int32(6))), 0, 1))))
	if v44&int32(32) != 0 {
		v1000 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v35 + int32(688)
	return v1000
L2:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v47&int32(16) != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v952 = int32(0)
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 8, 4)))
	if v954 == v952 {
		v1000 = v952
		goto L1
	} else {
		goto L148
	}
L4:
	;
	v50 = int32(0)
	v53 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v50, int32(256), v50)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v362 = int32(0)
	v365 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v362, int32(256), v362)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L7
	} else {
		goto L59
	}
L7:
	;
	return int32(0)
L8:
	;
	if v53 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v53
	goto L11
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v53
	v66 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 2))) = uint16(v66)
	v68 = int32(-1)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v73 = int32(base.Ui32(v69)>>(uint(int32(20))%32)) & int32(1023)
	if v73 == int32(0) {
		v135 = v68
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v168 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l2, l3, v35+int32(80), int32(base.Ui32(v159)>>(uint(int32(20))%32))&int32(1023), v135+int32(1), v35+int32(8))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L7
	} else {
		goto L20
	}
L13:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v86 = v80
	v88 = v6
	goto L14
L14:
	;
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(8))), 0, 2))))
	if v115&int32(4095) != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v135 = v68
	goto L12
L16:
	;
	v123 = v88 + int32(1)
	if v73 != v123 {
		v86 = v86 + int32(12)
		v88 = v123
		goto L14
	} else {
		goto L19
	}
L17:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	if v118 != v79 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v135 = v88
	goto L12
L19:
	;
	goto L15
L20:
	;
	if v135 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v135<<(uint(int32(1))%32))), 4, 2))))
	v177 = v173 & int32(16383)
	goto L23
L22:
	;
	v177 = int32(0)
	goto L23
L23:
	;
	v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v135<<(uint(int32(1))%32)+int32(6))), 0, 2))))
	v184 = int32(49152)
	v185 = v183 & v184
	if v185 != v184 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v235 = int32(4)
	v236 = v232 + v235
	v240 = v35 + int32(32)
	v244 = m.G0
	v246 = v244 - int32(16)
	m.G0 = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 12, 4))) = v236
	v253 = v240
	v255 = int32(2)
	goto L41
L25:
	;
	v198 = v183&int32(16383) - v177
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4))) = v198
	if base.Ui32(v198+int32(1)) <= base.Ui32(int32(4)) {
		goto L3
	} else {
		goto L30
	}
L26:
	;
	if v185 != int32(32768) {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v192 = int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4))) = v192
	v232 = l2 + v177
	v233 = v192
	goto L24
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4))) = int32(-1)
	goto L3
L30:
	;
	v204 = l2 + v177
	if v185 != int32(16384) {
		v232 = v204
		v233 = v198
		goto L24
	} else {
		goto L31
	}
L31:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 28, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 192, 4)))
	if v212&int32(16) != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v224 = int32(0)
	goto L34
L33:
	;
	v219 = int32(base.Ui32(v212)>>(uint(int32(1))%32)) & int32(7)
	if v219 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v226 = F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m, v35+int32(76), v204, v224, v198, v225)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L7
	} else {
		goto L38
	}
L35:
	;
	v222 = int32(512) << (uint(v219) % 32)
	goto L37
L36:
	;
	v222 = int32(0)
	goto L37
L37:
	;
	v224 = v222
	goto L34
L38:
	;
	if v226 == int32(0) {
		goto L3
	} else {
		goto L39
	}
L39:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4)))
	v232 = v226
	v233 = v230
	goto L24
L40:
	;
	v275 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v276 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v277 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v278 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 8, 4)))
	if v280 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 8))) = int64(9218868437227405311)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+int32(8))), 0, 8))) = int64(-4503599627370497)
	v265 = v255 - int32(1)
	if v265 != 0 {
		v253 = v253 + int32(16)
		v255 = v265
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v271 = F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi(m, v246+int32(12), v236+(v233-v235), int32(2), v240, int32(1))
	mBase = m.M
	m.G0 = v246 + int32(16)
	goto L40
L43:
	;
	goto L42
L44:
	;
	v286 = v280
	goto L47
L45:
	;
	goto L46
L46:
	;
	v348 = int32(0)
	v349 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 8)))
	if base.F64_ne(v349, v278) != 0 {
		v1000 = v348
		goto L1
	} else {
		goto L51
	}
L47:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v279, v286)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L7
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	if v313 != 0 {
		v286 = v313
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v351 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 8)))
	if base.F64_ne(v351, v277) != 0 {
		v1000 = v348
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v355 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 8)))
	if base.F64_eq(v355, v275) != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v357 = int32(9)
	goto L55
L54:
	;
	v357 = int32(0)
	goto L55
L55:
	;
	v359 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 8)))
	if base.F64_eq(v359, v276) != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v361 = v357
	goto L58
L57:
	;
	v361 = int32(0)
	goto L58
L58:
	;
	v1000 = v361
	goto L1
L59:
	;
	if v365 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 8, 4))) = v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 4))) = v365
	goto L62
L61:
	;
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4))) = v365
	v376 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 2))) = uint16(v376)
	v378 = int32(18)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 2))) = uint16(v378)
	v380, v380__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v35, int32(8), v380, v380__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v365
	goto L64
L63:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	if v862 == int32(0) {
		v1000 = v838
		goto L1
	} else {
		goto L134
	}
L64:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v394 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l2, l3, v35+int32(80), int32(base.Ui32(v386)>>(uint(int32(20))%32))&int32(1023), int32(-1), v35+int32(76))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v821 = int32(m.ExcTag)
	v822 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v35
	F__ZN11ib_vcol_rowD2Ev(m, v35+int32(8))
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L7
	} else {
		goto L133
	}
L67:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v404 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l0, l1, v35+int32(32), v398&int32(1023), int32(-1), v35+int32(76))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v408 = int32(4)
	v410 = int32(6)
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
	v431 = v6
	goto L69
L69:
	;
	if base.Ui32(v418&int32(1023)) <= base.Ui32(v431) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v838 = int32(9)
	goto L63
L72:
	;
	goto L73
L73:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v458 = v455 + v431*int32(12)
	if v431 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404+v408+v431<<(uint(int32(1))%32))), 0, 2))))
	v466 = v462 & int32(16383)
	goto L76
L75:
	;
	v466 = int32(0)
	goto L76
L76:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	v472 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404+v410+v431<<(uint(int32(1))%32))), 0, 2))))
	v474 = v472 & int32(49152)
	if v474 == int32(32768) {
		v483 = int32(-1)
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v484 = l0 + v466
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
	if v485&int32(8192) != 0 {
		goto L83
	} else {
		goto L84
	}
L78:
	;
	if v474 == int32(49152) {
		v483 = int32(-2)
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v483 = v472&int32(16383) - v466
	goto L77
L80:
	;
	v431 = v431 + int32(1)
	goto L69
L81:
	;
	v749 = int32(0)
	v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 4, 1))))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
	v753 = F__Z8cmp_datammbPKhmS0_m(m, v750, v751, v749, v724, v722, v484, v483)
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L66
	} else {
		goto L131
	}
L82:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 4)))
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 8, 4)))
	v722 = v716
	v724 = v715
	goto L81
L83:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if v488 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	goto L85
L85:
	;
	v537 = int32(-1)
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v542 = int32(base.Ui32(v538)>>(uint(int32(20))%32)) & int32(1023)
	if v542 == int32(0) {
		v602 = v537
		goto L97
	} else {
		goto L98
	}
L86:
	;
	v491 = int32(40)
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v491)), 0, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+v491)), 0, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 1464, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
	v503 = F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE(m, v497, l3, v35+int32(24), v498+int32(252), v35+int32(8))
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L66
	} else {
		goto L89
	}
L87:
	;
	v508 = v488
	goto L88
L88:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4)))
	v514 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(2), l3, l2, v394, int32(0), v35+int32(4), v513)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L66
	} else {
		goto L93
	}
L89:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if v503 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v507 = v505
	goto L92
L91:
	;
	v507 = int32(0)
	goto L92
L92:
	;
	v508 = v507
	goto L88
L93:
	;
	v516 = int32(40)
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v516)), 0, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518+v516)), 0, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 1464, 4)))
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 252, 4)))
	v527 = int32(0)
	v532 = F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m, v514, v467, l3, v35+int32(76), v527, v527, v524, v508, v527, v527, int32(1))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L66
	} else {
		goto L94
	}
L94:
	;
	if v532 != 0 {
		goto L82
	} else {
		goto L95
	}
L95:
	;
	F__Z37innobase_report_computed_value_failedP8dtuple_t(m, v514)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L66
	} else {
		goto L96
	}
L96:
	;
	v838 = int32(103)
	goto L63
L97:
	;
	v624 = v602 << (uint(int32(1)) % 32)
	v625 = v394 + v410 + v624
	v626 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 2))))
	if base.Ui32(v626) <= base.Ui32(int32(49151)) {
		goto L108
	} else {
		goto L109
	}
L98:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v552 = v545
	v554 = int32(0)
	goto L99
L99:
	;
	v581 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552+int32(8))), 0, 2))))
	if v581&int32(4095) != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v602 = v537
	goto L97
L101:
	;
	v589 = v554 + int32(1)
	if v542 != v589 {
		v552 = v552 + int32(12)
		v554 = v589
		goto L99
	} else {
		goto L104
	}
L102:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4)))
	if v584 != v467 {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v602 = v554
	goto L97
L104:
	;
	goto L100
L105:
	;
	v660 = int32(0)
	if v483 == int32(-1) {
		v838 = v660
		goto L63
	} else {
		goto L117
	}
L106:
	;
	if v483 == int32(-1) {
		goto L80
	} else {
		goto L116
	}
L107:
	;
	if v651 != int32(-1) {
		goto L105
	} else {
		goto L115
	}
L108:
	;
	if v602 != 0 {
		goto L111
	} else {
		goto L112
	}
L109:
	;
	goto L110
L110:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+v602*int32(12))), 0, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 12, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 16, 4)))
	v650 = v647
	v651 = v648
	goto L107
L111:
	;
	v630 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624+(v394+v408))), 0, 2))))
	v634 = v630 & int32(16383)
	goto L113
L112:
	;
	v634 = int32(0)
	goto L113
L113:
	;
	if base.I32_extend16_s(v626) < int32(-16384) {
		goto L106
	} else {
		goto L114
	}
L114:
	;
	v650 = l2 + v634
	v651 = v626&int32(16383) - v634
	goto L107
L115:
	;
	goto L106
L116:
	;
	v838 = int32(0)
	goto L63
L117:
	;
	v663 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 8, 2))))
	v665 = v663 & int32(4095)
	if v626&int32(49152) == int32(16384) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 4, 4)))
	v704 = int32(7)
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v711 = F__ZL27row_sel_sec_rec_is_for_blobmmmmPKhmS0_mmP12dict_table_t(m, v699&int32(255), v698, int32(base.Ui32(v699)>>(uint(int32(24))%32))&v704, int32(base.Ui32(v699)>>(uint(int32(27))%32))&v704, v650, v651, v484, v483, v665, v710)
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L66
	} else {
		goto L129
	}
L119:
	;
	v671 = v651 - int32(20)
	if v671 == int32(0) {
		v698 = v485
		goto L118
	} else {
		goto L122
	}
L120:
	;
	v674 = v651
	goto L121
L121:
	;
	if v665 != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v674 = v671
	goto L121
L123:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 4, 4)))
	v678 = int32(7)
	v684 = F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m, v485, int32(base.Ui32(v675)>>(uint(int32(24))%32))&v678, int32(base.Ui32(v675)>>(uint(int32(27))%32))&v678, v665, v674, v650)
	mBase = m.M
	v685 = m.ExcPending
	if v685 != 0 {
		goto L66
	} else {
		goto L126
	}
L124:
	;
	v688 = v674
	v690 = v626
	goto L125
L125:
	;
	if v690&int32(49152) != int32(16384) {
		v722 = v688
		v724 = v650
		goto L81
	} else {
		goto L128
	}
L126:
	;
	if base.Ui32(v483) <= base.Ui32(v684) {
		v722 = v684
		v724 = v650
		goto L81
	} else {
		goto L127
	}
L127:
	;
	v687 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 2))))
	v688 = v684
	v690 = v687
	goto L125
L128:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
	v698 = v695
	goto L118
L129:
	;
	if v711 == int32(0) {
		v838 = v660
		goto L63
	} else {
		goto L130
	}
L130:
	;
	goto L80
L131:
	;
	if v753 != 0 {
		v838 = v749
		goto L63
	} else {
		goto L132
	}
L132:
	;
	goto L80
L133:
	;
	{
		m.ExcTag = uint32(v821)
		m.ExcVals[0] = uint64(v822)
		m.ExcPending = 1
	}
	goto L7
L134:
	;
	goto L135
L135:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if v865 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	m.ExcPending = 0
	m.G0 = v35
	F__ZSt9terminatev(m)
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L7
	} else {
		goto L147
	}
L138:
	;
	F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE(m, v35+int32(8))
	mBase = m.M
	v869 = m.ExcPending
	if v869 != 0 {
		goto L137
	} else {
		goto L141
	}
L139:
	;
	v871 = v862
	goto L140
L140:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 8, 4)))
	if v872 == int32(0) {
		v1000 = v838
		goto L1
	} else {
		goto L142
	}
L141:
	;
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	v871 = v870
	goto L140
L142:
	;
	v880 = v872
	goto L143
L143:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v871, v880)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L137
	} else {
		goto L145
	}
L144:
	;
	v1000 = v838
	goto L1
L145:
	;
	if v907 != 0 {
		v880 = v907
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L148:
	;
	v962 = v954
	goto L149
L149:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v953, v962)
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		goto L7
	} else {
		goto L151
	}
L150:
	;
	v1000 = v952
	goto L1
L151:
	;
	if v989 != 0 {
		v962 = v989
		goto L149
	} else {
		goto L152
	}
L152:
	;
	goto L150
}
func F__ZL33create_json_schema_property_namesP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v2, v2__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(48))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			v20 = int32(32)
			base.Simd_p_v128_store(m, v7, v20, v2, v2__h)
			base.Simd_p_v128_store(m, v7, int32(0), v2, v2__h)
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v7 + v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16750192)
		} else {
		}
		return v7
	}
}
func F__ZL34get_referential_constraints_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v76 int32
	_ = v76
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
	var v86 int32
	_ = v86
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
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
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
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v210 int32
	_ = v210
	v7 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v16 != 0 {
		v210 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v210
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v14 + int32(4)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 320, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, v27, int32(22))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 420, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v35, l0, v14+int32(4))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v54 = v14 + int32(4)
	goto L6
L6:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v56 == int32(0) {
		v210 = v7
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v210 = int32(1)
	goto L1
L8:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 424, 4)))
	if v60 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 288, 4)))
	base.MemoryCopy(m, v61, v62, v60)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 48, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32, int32, int32) int32)(m, v65, int32(8609852), int32(3), v18)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 48, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32) int32)(m, v73, v74, v75, v18)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 36, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 48, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32, int32) int32)(m, v81, v82, v83, v18)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 48, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32, int32, int32, int32) int32)(m, v89, v91, v92, v18)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 48, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32, int32, int32, int32) int32)(m, v98, int32(8609852), int32(3), v18)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 48, 4)))
	v112 = m.T0[v111].(func(*base.Module, int32, int32, int32, int32) int32)(m, v106, v108, v109, v18)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L3
	} else {
		goto L17
	}
L17:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 40, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	if v116 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 102, 1))))
	v121 = v117 & (v118 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))) = uint8(v121)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 40, 4)))
	v125 = v124
	goto L20
L19:
	;
	v125 = v115
	goto L20
L20:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32, int32, int32, int32) int32)(m, v125, v127, v128, v18)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 20, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 28, 4)))
	if v135 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 24, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 48, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int32, int32, int32) int32)(m, v163, int32(8776696), int32(4), v18)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L3
	} else {
		goto L29
	}
L23:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 48, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32, int32, int32, int32) int32)(m, v134, v136, v137, v18)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L3
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	if v153 == int32(0) {
		goto L22
	} else {
		goto L28
	}
L26:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 20, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
	if v144 == int32(0) {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 102, 1))))
	v151 = v147 & (v148 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v151)
	goto L22
L28:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 102, 1))))
	v158 = v156 | v157
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v158)
	goto L22
L29:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4)))
	v174 = v170<<(uint(int32(3))%32) + int32(18632672)
	goto L30
L30:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 28, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 48, 4)))
	v181 = m.T0[v180].(func(*base.Module, int32, int32, int32, int32) int32)(m, v176, v177, v178, v18)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L3
	} else {
		goto L31
	}
L31:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 4)))
	v187 = v183<<(uint(int32(3))%32) + int32(18632672)
	goto L32
L32:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 32, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 48, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32, int32, int32, int32) int32)(m, v189, v190, v191, v18)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L3
	} else {
		goto L33
	}
L33:
	;
	v196 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L3
	} else {
		goto L34
	}
L34:
	;
	if v196 == int32(0) {
		v54 = v55
		goto L6
	} else {
		goto L35
	}
L35:
	;
	goto L7
}
func F__ZL34initialize_tables_for_help_commandP3THDP10TABLE_LIST(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v17 int64
	_ = v17
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v42 int64
	_ = v42
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v67 int64
	_ = v67
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v92 int64
	_ = v92
	var v104 int32
	_ = v104
	base.MemoryFill(m, l0, int32(0), int32(1304))
	v10 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v10
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16825008, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8))) = v13
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = v17
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l0+int32(756), int32(2), base.I32_wrap_i64(v17), base.I32_wrap_i64(v13), v10, int32(1), int32(8595252), int32(2687))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return
	} else {
		v30 = int32(1304)
		v31 = l0 + v30
		base.MemoryFill(m, v31, int32(0), v30)
		v35 = int32(3)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1860, 4))) = v35
		v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16825016, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 8))) = v38
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1332, 8))) = v38
		v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 8))) = v42
		F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l0+int32(2060), int32(2), base.I32_wrap_i64(v42), base.I32_wrap_i64(v38), v35, int32(1), int32(8595252), int32(2687))
		mBase = m.M
		v54 = m.ExcPending
		if v54 != 0 {
			return
		} else {
			v56 = l0 + int32(2608)
			base.MemoryFill(m, v56, int32(0), int32(1304))
			v60 = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3164, 4))) = v60
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16825024, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2652, 8))) = v63
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2636, 8))) = v63
			v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2628, 8))) = v67
			F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l0+int32(3364), int32(2), base.I32_wrap_i64(v67), base.I32_wrap_i64(v63), v60, int32(1), int32(8595252), int32(2687))
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				return
			} else {
				v81 = l0 + int32(3912)
				base.MemoryFill(m, v81, int32(0), int32(1304))
				v85 = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4468, 4))) = v85
				v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16825032, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3956, 8))) = v88
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3940, 8))) = v88
				v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3932, 8))) = v92
				F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l0+int32(4668), int32(2), base.I32_wrap_i64(v92), base.I32_wrap_i64(v88), v85, int32(1), int32(8595252), int32(2687))
				mBase = m.M
				v104 = m.ExcPending
				if v104 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1444, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v31
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v31
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v31
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2748, 4))) = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2612, 4))) = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2608, 4))) = v81
					return
				}
			}
		}
	}
}
func F__ZL34row_purge_remove_clust_if_poss_lowP12purge_node_t14btr_latch_mode(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v160 int64
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int64
	_ = v182
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v238 int64
	_ = v238
	var v240 int64
	_ = v240
	var v242 int64
	_ = v242
	var v245 int64
	_ = v245
	var v247 int64
	_ = v247
	var v249 int64
	_ = v249
	var v251 int64
	_ = v251
	var v276 int32
	_ = v276
	var v287 int64
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v373 int32
	_ = v373
	var v389 int32
	_ = v389
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v557 int32
	_ = v557
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int64
	_ = v614
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v652 int64
	_ = v652
	var v656 int32
	_ = v656
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v699 int32
	_ = v699
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v728 int32
	_ = v728
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v759 int32
	_ = v759
	var v760 int64
	_ = v760
	var v766 int32
	_ = v766
	var v774 int32
	_ = v774
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v819 int32
	_ = v819
	v15 = m.G0
	v17 = v15 - int32(1344)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4)))
	goto L2
L1:
	;
	if v774 != 0 {
		goto L205
	} else {
		goto L206
	}
L2:
	;
	v28 = int32(0)
	v29 = int32(1)
	goto L7
L3:
	;
	v774 = v741
	v778 = int32(1)
	goto L1
L4:
	;
	v759 = int32(m.ExcTag)
	v760 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	F__ZN5mtr_tD2Ev(m, v748)
	mBase = m.M
	v766 = m.ExcPending
	if v766 != 0 {
		goto L203
	} else {
		goto L204
	}
L5:
	;
	F__ZN5mtr_t6commitEv(m, v37)
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L202
	}
L6:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v598 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 2))) = uint16(v598)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(0)
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
	v612 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v597, v20, v17+int32(16), int32(base.Ui32(v604)>>(uint(int32(20))%32))&int32(1023), int32(-1), v17+int32(12))
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L177
	}
L7:
	;
	goto L9
L8:
	;
	v461 = F__Z20dict_drop_index_treeP10btr_pcur_tP5trx_tP5mtr_t(m, l0+int32(104), v37)
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L121
	}
L9:
	;
	v37 = v17 + int32(624)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 688, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 160, 4))) = v39
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4))) = v17 + int32(656)
	v53 = v17 + int32(788)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 176, 4))) = v53
	v56 = v17 + int32(796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 164, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 172, 4))) = v53
	goto L12
L10:
	;
	v60 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 688, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 160, 4))) = v60
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 2))) = uint16(v60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v60
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 712, 4))) = v60
	v77 = v17 + int32(788)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 176, 4))) = v77
	v80 = v17 + int32(796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 164, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 172, 4))) = v77
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 6, 1))))
	v86 = v84 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 6, 1))) = uint8(v86)
	goto L13
L12:
	;
	goto L10
L13:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 28, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 32, 4)))
	if v90 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 640, 4))) = v89
	goto L16
L15:
	;
	goto L16
L16:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L17
	}
L17:
	;
	v94 = F__ZL25row_purge_reposition_pcur14btr_latch_modeP12purge_node_tP5mtr_t(m, l1, l0, v37)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if v94 == int32(0) {
		v741 = v28
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	if v99 != int64(3) {
		v596 = v28
		goto L6
	} else {
		goto L20
	}
L20:
	;
	if v29&int32(1) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	goto L8
L22:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
	if v107 == int64(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 8)))
	F__ZN5mtr_t6commitEv(m, v37)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L24
	}
L24:
	;
	F__ZN5mtr_tD2Ev(m, v37)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L25
	}
L25:
	;
	goto L26
L26:
	;
	v117 = int32(0)
	v121 = base.AtomicRmwCmpxchg32(m, int32(18741824), v117, v117, int32(2147483647))
	if v121 != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v126 = int64(56)
	v128 = int64(65280)
	v130 = int64(40)
	v133 = int64(16711680)
	v135 = int64(24)
	v137 = int64(4278190080)
	v139 = int64(8)
	v160 = v107<<(uint(v126)%64) | v107&v128<<(uint(v130)%64) | (v107&v133<<(uint(v135)%64) | v107&v137<<(uint(v139)%64)) | (int64(base.Ui64(v107)>>(uint(v139)%64))&v137 | int64(base.Ui64(v107)>>(uint(v135)%64))&v133 | (int64(base.Ui64(v107)>>(uint(v130)%64))&v128 | int64(base.Ui64(v107)>>(uint(v126)%64))))
	if v121 != 0 {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	goto L27
L30:
	;
	v122 = int32(10)
	goto L32
L31:
	;
	v122 = v117
	goto L32
L32:
	;
	goto L29
L33:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		v748 = v122
		goto L4
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741864, 0, 4)))
	v175 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v160)>>(uint(int64(32))%64)))+base.I32_wrap_i64(v160)*int32(31), v174)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v175<<(uint(int32(2))%32))), 0, 4)))
	if v179 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L35
L37:
	;
	if v190 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L38:
	;
	v181 = v179
	goto L41
L39:
	;
	goto L40
L40:
	;
	v190 = int32(0)
	goto L37
L41:
	;
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 8)))
	if v160 == v182 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L40
L43:
	;
	v190 = v181
	goto L37
L44:
	;
	goto L45
L45:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 8, 4)))
	if v184 != 0 {
		v181 = v184
		goto L41
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	goto L50
L48:
	;
	goto L49
L49:
	;
	v230 = int32(0)
	v232 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v190, int32(348), 4)))))
	if v232 == v230 {
		v28 = v190
		v29 = v230
		goto L7
	} else {
		goto L66
	}
L50:
	;
	v194 = int32(18741824)
	goto L54
L53:
	;
	v28 = v190
	v29 = int32(0)
	goto L7
L54:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v206 = int32(1)
	v210 = v205 & int32(2147483647)
	if v210 != v206 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v217 != 0 {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v213 = v205 - v206
	goto L58
L57:
	;
	v213 = int32(0)
	goto L58
L58:
	;
	if v210 != int32(2147483647) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v217 = v213
	goto L61
L60:
	;
	v217 = int32(0)
	goto L61
L61:
	;
	v219 = base.AtomicRmwCmpxchg32(m, v194, int32(0), v205, v217)
	if v219 != v205 {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	goto L55
L63:
	;
	goto L53
L64:
	;
	v221 = int32(0)
	if base.B2i32(v204 == v221)&base.B2i32(v221 <= v205) != 0 {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	F___wasilibc_futex_wake_wasix(m, v194, v210)
	mBase = m.M
	goto L63
L66:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 92, 4)))
	if v235 == int32(0) {
		v28 = v190
		v29 = v230
		goto L7
	} else {
		goto L67
	}
L67:
	;
	v238 = int64(56)
	v240 = int64(65280)
	v242 = int64(40)
	v245 = int64(16711680)
	v247 = int64(24)
	v249 = int64(4278190080)
	v251 = int64(8)
	v276 = v235
	goto L68
L68:
	;
	v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 8)))
	if v110<<(uint(v238)%64)|v110&v240<<(uint(v242)%64)|(v110&v245<<(uint(v247)%64)|v110&v249<<(uint(v251)%64))|(int64(base.Ui64(v110)>>(uint(v251)%64))&v249|int64(base.Ui64(v110)>>(uint(v247)%64))&v245|(int64(base.Ui64(v110)>>(uint(v242)%64))&v240|int64(base.Ui64(v110)>>(uint(v238)%64)))) == v287 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v28 = v190
	v29 = v230
	goto L7
L70:
	;
	goto L73
L71:
	;
	goto L72
L72:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 60, 4)))
	if v456 != 0 {
		v276 = v456
		goto L68
	} else {
		goto L120
	}
L73:
	;
	v290 = m.G0
	v292 = v290 - int32(16)
	m.G0 = v292
	goto L76
L74:
	;
	goto L72
L75:
	;
	v748 = v276
	goto L4
L76:
	;
	v297 = int32(0)
	v301 = base.AtomicRmwCmpxchg32(m, int32(27587584), v297, v297, int32(2147483647))
	goto L80
L77:
	;
	if v301 != 0 {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	goto L77
L80:
	;
	goto L82
L82:
	;
	goto L79
L83:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27587584))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L75
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587688, 0, 4)))
	v312 = base.I32_div_u_s(v310, int32(15))
	v315 = v310 + v312 + int32(1)
	if v315 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L85
L87:
	;
	v326 = int32(0)
	goto L90
L88:
	;
	goto L89
L89:
	;
	goto L104
L90:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587692, 0, 4)))
	v334 = v331 + v326<<(uint(int32(2))%32)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	if v335 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	goto L89
L92:
	;
	v338 = v335
	goto L95
L93:
	;
	goto L94
L94:
	;
	v373 = v326 + int32(1)
	if v373 != v315 {
		v326 = v373
		goto L90
	} else {
		goto L103
	}
L95:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 12, 4)))
	if v276 == v350 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L94
L97:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	if v357 != 0 {
		v338 = v357
		goto L95
	} else {
		goto L102
	}
L98:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v338, v334)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L75
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v356 = v338 + int32(16)
	goto L97
L101:
	;
	v356 = v334
	goto L97
L102:
	;
	goto L96
L103:
	;
	goto L91
L104:
	;
	v389 = int32(27587584)
	goto L108
L105:
	;
	m.G0 = v292 + int32(16)
	goto L74
L107:
	;
	goto L105
L108:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v401 = int32(1)
	v405 = v400 & int32(2147483647)
	if v405 != v401 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	if v412 != 0 {
		goto L117
	} else {
		goto L118
	}
L110:
	;
	v408 = v400 - v401
	goto L112
L111:
	;
	v408 = int32(0)
	goto L112
L112:
	;
	if v405 != int32(2147483647) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v412 = v408
	goto L115
L114:
	;
	v412 = int32(0)
	goto L115
L115:
	;
	v414 = base.AtomicRmwCmpxchg32(m, v389, int32(0), v400, v412)
	if v414 != v400 {
		goto L108
	} else {
		goto L116
	}
L116:
	;
	goto L109
L117:
	;
	goto L107
L118:
	;
	v416 = int32(0)
	if base.B2i32(v399 == v416)&base.B2i32(v416 <= v400) != 0 {
		goto L117
	} else {
		goto L119
	}
L119:
	;
	F___wasilibc_futex_wake_wasix(m, v389, v405)
	mBase = m.M
	goto L117
L120:
	;
	goto L69
L121:
	;
	if v461 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	if v28 != 0 {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	v518 = v28
	goto L124
L124:
	;
	F__ZN5mtr_t6commitEv(m, v37)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L151
	}
L125:
	;
	v464 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v28, int32(352), 4)))))
	if v464 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L126:
	;
	goto L127
L127:
	;
	v515 = F__Z21fil_delete_tablespacej(m, v461)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L150
	}
L128:
	;
	goto L134
L129:
	;
	v467 = int32(0)
	F__ZN10dict_sys_t6removeEP12dict_table_tbb(m, v28, v467, v467)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
	if v471 != v461 {
		goto L128
	} else {
		goto L133
	}
L132:
	;
	goto L128
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = int32(0)
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4))) = v475 | int32(8388608)
	goto L128
L134:
	;
	v479 = int32(18741824)
	goto L138
L135:
	;
	goto L127
L137:
	;
	goto L135
L138:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v491 = int32(1)
	v495 = v490 & int32(2147483647)
	if v495 != v491 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	if v502 != 0 {
		goto L147
	} else {
		goto L148
	}
L140:
	;
	v498 = v490 - v491
	goto L142
L141:
	;
	v498 = int32(0)
	goto L142
L142:
	;
	if v495 != int32(2147483647) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v502 = v498
	goto L145
L144:
	;
	v502 = int32(0)
	goto L145
L145:
	;
	v504 = base.AtomicRmwCmpxchg32(m, v479, int32(0), v490, v502)
	if v504 != v490 {
		goto L138
	} else {
		goto L146
	}
L146:
	;
	goto L139
L147:
	;
	goto L137
L148:
	;
	v506 = int32(0)
	if base.B2i32(v489 == v506)&base.B2i32(v506 <= v490) != 0 {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	F___wasilibc_futex_wake_wasix(m, v479, v495)
	mBase = m.M
	goto L147
L150:
	;
	v518 = int32(0)
	goto L124
L151:
	;
	if v518 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	goto L155
L153:
	;
	goto L154
L154:
	;
	v557 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 688, 4))) = v557
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 160, 4))) = v557
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 2))) = uint16(v557)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v557
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))) = v557
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 712, 4))) = v557
	v574 = v17 + int32(788)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 176, 4))) = v574
	v577 = v17 + int32(796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4))) = v577
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 164, 4))) = v577
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 172, 4))) = v574
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 6, 1))))
	v583 = v581 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 6, 1))) = uint8(v583)
	goto L171
L155:
	;
	v521 = int32(18741824)
	goto L159
L156:
	;
	goto L154
L158:
	;
	goto L156
L159:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v533 = int32(1)
	v537 = v532 & int32(2147483647)
	if v537 != v533 {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	if v544 != 0 {
		goto L168
	} else {
		goto L169
	}
L161:
	;
	v540 = v532 - v533
	goto L163
L162:
	;
	v540 = int32(0)
	goto L163
L163:
	;
	if v537 != int32(2147483647) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v544 = v540
	goto L166
L165:
	;
	v544 = int32(0)
	goto L166
L166:
	;
	v546 = base.AtomicRmwCmpxchg32(m, v521, int32(0), v532, v544)
	if v546 != v532 {
		goto L159
	} else {
		goto L167
	}
L167:
	;
	goto L160
L168:
	;
	goto L158
L169:
	;
	v548 = int32(0)
	if base.B2i32(v531 == v548)&base.B2i32(v548 <= v532) != 0 {
		goto L168
	} else {
		goto L170
	}
L170:
	;
	F___wasilibc_futex_wake_wasix(m, v521, v537)
	mBase = m.M
	goto L168
L171:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 28, 4)))
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 32, 4)))
	if v587 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 640, 4))) = v586
	goto L174
L173:
	;
	goto L174
L174:
	;
	v589 = F__ZL25row_purge_reposition_pcur14btr_latch_modeP12purge_node_tP5mtr_t(m, l1, l0, v37)
	mBase = m.M
	v590 = m.ExcPending
	if v590 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L175
	}
L175:
	;
	v591 = int32(0)
	if v589 == v591 {
		v741 = v591
		goto L5
	} else {
		goto L176
	}
L176:
	;
	v596 = v591
	goto L6
L177:
	;
	v614 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
	v619 = int32(base.Ui32(v615)>>(uint(int32(14))%32)) & int32(4095)
	if v619 != 0 {
		v636 = v619
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v638 = v597 + v636
	v639 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 6, 2))))
	v640 = int32(8)
	v652 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638+v640)), 0, 1))))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 9, 4)))
	if v614 != base.I64_extend_i32_u(v639<<(uint(v640)%32)|int32(base.Ui32(v639)>>(uint(v640)%32)))&int64(65535)<<(uint(int64(40))%64)|v652<<(uint(int64(32))%64)|base.I64_extend_i32_u(int32(base.Ui32((v656^base.I32_rotr(v656, int32(16)))&int32(-16711936))>>(uint(v640)%32))^base.I32_rotr(v656, v640)) {
		v690 = int32(1)
		goto L183
	} else {
		goto L184
	}
L179:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(28))), 0, 4)))
	v626 = int32(base.Ui32(v622)>>(uint(int32(10))%32)) & int32(1023)
	if v626 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v636 = int32(0)
	goto L178
L181:
	;
	goto L182
L182:
	;
	v633 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612+v626<<(uint(int32(1))%32))), 4, 2))))
	v636 = v633 & int32(16383)
	goto L178
L183:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if v691 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L184:
	;
	v671 = l0 + int32(104)
	if l1 == int32(2) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v675 = F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m, v671, int32(0), v37)
	mBase = m.M
	v676 = m.ExcPending
	if v676 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v681 = int32(0)
	v684 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v17+int32(8), v681, v671, v681, v681, v37)
	mBase = m.M
	v685 = m.ExcPending
	if v685 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L189
	}
L188:
	;
	v690 = base.B2i32(v675 != int32(1000))
	goto L183
L189:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v690 = base.B2i32(v686 == int32(0))
	goto L183
L190:
	;
	v728 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 66, 1))))
	if v728 == int32(1) {
		goto L197
	} else {
		goto L198
	}
L191:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 8, 4)))
	if v694 == int32(0) {
		goto L190
	} else {
		goto L192
	}
L192:
	;
	v699 = v694
	goto L193
L193:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v691, v699)
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L195
	}
L194:
	;
	goto L190
L195:
	;
	if v711 != 0 {
		v699 = v711
		goto L193
	} else {
		goto L196
	}
L196:
	;
	goto L194
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(8)
	F__ZN5mtr_t6commitEv(m, v37)
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L200
	}
L198:
	;
	goto L199
L199:
	;
	F__ZN5mtr_t6commitEv(m, v37)
	mBase = m.M
	v738 = m.ExcPending
	if v738 != 0 {
		v748 = v37
		goto L4
	} else {
		goto L201
	}
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(1)
	v774 = v596
	v778 = v690
	goto L1
L201:
	;
	v774 = v596
	v778 = v690
	goto L1
L202:
	;
	goto L3
L203:
	;
	return int32(0)
L204:
	;
	{
		m.ExcTag = uint32(v759)
		m.ExcVals[0] = uint64(v760)
		m.ExcPending = 1
	}
	goto L203
L205:
	;
	goto L208
L206:
	;
	goto L207
L207:
	;
	F__ZN5mtr_tD2Ev(m, v37)
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L203
	} else {
		goto L224
	}
L208:
	;
	v782 = int32(18741824)
	goto L212
L209:
	;
	goto L207
L211:
	;
	goto L209
L212:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v794 = int32(1)
	v798 = v793 & int32(2147483647)
	if v798 != v794 {
		goto L214
	} else {
		goto L215
	}
L213:
	;
	if v805 != 0 {
		goto L221
	} else {
		goto L222
	}
L214:
	;
	v801 = v793 - v794
	goto L216
L215:
	;
	v801 = int32(0)
	goto L216
L216:
	;
	if v798 != int32(2147483647) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v805 = v801
	goto L219
L218:
	;
	v805 = int32(0)
	goto L219
L219:
	;
	v807 = base.AtomicRmwCmpxchg32(m, v782, int32(0), v793, v805)
	if v807 != v793 {
		goto L212
	} else {
		goto L220
	}
L220:
	;
	goto L213
L221:
	;
	goto L211
L222:
	;
	v809 = int32(0)
	if base.B2i32(v792 == v809)&base.B2i32(v809 <= v793) != 0 {
		goto L221
	} else {
		goto L223
	}
L223:
	;
	F___wasilibc_futex_wake_wasix(m, v782, v798)
	mBase = m.M
	goto L221
L224:
	;
	m.G0 = v17 + int32(1344)
	return v778
}
func F__ZL35find_index_intersect_best_extensionP3THDP31st_partial_index_intersect_info(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 float64
	_ = v36
	var v37 float64
	_ = v37
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 float64
	_ = v165
	var v166 int32
	_ = v166
	var v167 int64
	_ = v167
	var v168 int64
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v187 float64
	_ = v187
	var v188 float64
	_ = v188
	var v189 float64
	_ = v189
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 float64
	_ = v200
	var v201 float64
	_ = v201
	var v202 float64
	_ = v202
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 float64
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 float64
	_ = v238
	var v240 int64
	_ = v240
	var v242 int64
	_ = v242
	var v246 float64
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int64
	_ = v249
	var v250 int64
	_ = v250
	var v253 float64
	_ = v253
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int64
	_ = v266
	var v268 int64
	_ = v268
	var v271 int64
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int64
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 float64
	_ = v280
	var v282 float64
	_ = v282
	var v285 int64
	_ = v285
	var v290 float64
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v298 float64
	_ = v298
	var v304 float64
	_ = v304
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int64
	_ = v314
	var v315 float64
	_ = v315
	var v320 int32
	_ = v320
	var v323 int64
	_ = v323
	var v324 float64
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v335 int64
	_ = v335
	var v336 float64
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 float64
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int64
	_ = v384
	var v386 int64
	_ = v386
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466, v466__h uint64
	_, _ = v466, v466__h
	var v468, v468__h uint64
	_, _ = v468, v468__h
	var v469, v469__h uint64
	_, _ = v469, v469__h
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v501 int64
	_ = v501
	var v502 int64
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v520 int64
	_ = v520
	var v521 int64
	_ = v521
	var v524 int32
	_ = v524
	var v527 int64
	_ = v527
	var v532 int64
	_ = v532
	var v537 int64
	_ = v537
	var v538 int64
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v560 int64
	_ = v560
	var v561 int64
	_ = v561
	var v564 int64
	_ = v564
	var v566 int64
	_ = v566
	var v568 float64
	_ = v568
	var v569 float64
	_ = v569
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 float64
	_ = v593
	var v594 int64
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v599 float64
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int64
	_ = v602
	var v603 int32
	_ = v603
	var v608 float64
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int64
	_ = v611
	var v612 int32
	_ = v612
	var v613 float64
	_ = v613
	var v615 float64
	_ = v615
	var v616 int32
	_ = v616
	var v617 float64
	_ = v617
	var v620 int32
	_ = v620
	var v621 float64
	_ = v621
	var v622 float64
	_ = v622
	var v625 float64
	_ = v625
	var v627 float64
	_ = v627
	var v629 float64
	_ = v629
	var v630 float64
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v639 float64
	_ = v639
	var v641 int32
	_ = v641
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v671 int32
	_ = v671
	var v672 int64
	_ = v672
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v716 int32
	_ = v716
	var v732 int32
	_ = v732
	var v733 int64
	_ = v733
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v757 int32
	_ = v757
	var v758 int64
	_ = v758
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v776 int32
	_ = v776
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	v26 = m.G0
	v28 = v26 - int32(144)
	m.G0 = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v35 = v31 + v32<<(uint(int32(2))%32)
	v36 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 8)))
	v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if base.F64_gt(v36, base.F64_add(v37, float64(1e-07))) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 8))) = v37
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = v42
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 8))) = v44
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 8))) = v46
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 56, 1))) = uint8(base.B2i32(v46 != int64(0)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v53 = v51 << (uint(int32(2)) % 32)
	if v53 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v59 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 84, 4)))
	base.MemoryCopy(m, v54, v31, v53)
	goto L6
L5:
	;
	goto L6
L6:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 8))) = v37
	goto L3
L7:
	;
	m.G0 = v28 + int32(144)
	return
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 4))) = v30
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v63 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v93 = v28 + int32(116)
	v95 = v28 + int32(12)
	v99 = v89
	v100 = v35
	goto L19
L10:
	;
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 1))) = uint8(v73)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(16764744)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v77
	if v77 == v73 {
		v89 = v59
		goto L9
	} else {
		goto L15
	}
L11:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 36, 4)))
	if v64 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 1))) = uint8(v67)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(16764744)
	v89 = v59
	goto L9
L14:
	;
	goto L13
L15:
	;
	v83 = F__ZN11Json_writer10add_memberEPKc(m, v77, int32(8455601))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return
L17:
	;
	F__ZN11Json_writer11start_arrayEv(m, v77)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v89 = v87
	goto L9
L19:
	;
	if v99 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
	if v123 == int32(0) {
		goto L7
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L32
L24:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 1))))
	if v126&int32(1) != 0 {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	goto L26
L26:
	;
	F__ZN11Json_writer9end_arrayEv(m, v123)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L16
	} else {
		goto L30
	}
L29:
	;
	goto L7
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v766
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v89
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	if v769 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L32:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v137 != 0 {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	goto L31
L34:
	;
	v757 = int32(m.ExcTag)
	v758 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	v763 = F__ZN17Json_writer_arrayD2Ev(m, v28+int32(24))
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L16
	} else {
		goto L177
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v89
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v165 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 32, 8)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 40, 8)))
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 16, 8)))
	goto L43
L36:
	;
	v147 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 1))) = uint8(v147)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = int32(16259480)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v151
	if v151 == v147 {
		v159 = v99
		goto L35
	} else {
		goto L41
	}
L37:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 36, 4)))
	if v138 == int32(0) {
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v141 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 1))) = uint8(v141)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = int32(16259480)
	v159 = v99
	goto L35
L40:
	;
	goto L39
L41:
	;
	F__ZN11Json_writer12start_objectEv(m, v151)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L34
	} else {
		goto L42
	}
L42:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v159 = v158
	goto L35
L43:
	;
	goto L47
L44:
	;
	goto L33
L45:
	;
	v732 = int32(m.ExcTag)
	v733 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	v738 = F__ZN18Json_writer_objectD2Ev(m, v28+int32(8))
	mBase = m.M
	v739 = m.ExcPending
	if v739 != 0 {
		goto L34
	} else {
		goto L176
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 4))) = int32(16259480)
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 4)))
	if v697 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L47:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v169 != 0 {
		goto L54
	} else {
		goto L55
	}
L48:
	;
	v680 = v631
	goto L46
L49:
	;
	v671 = int32(m.ExcTag)
	v672 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	v677 = F__ZN18Json_writer_objectD2Ev(m, v28+int32(112))
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L45
	} else {
		goto L165
	}
L50:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 41, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 81, 1))) = uint8(v229)
	if v229 == int32(1) {
		goto L76
	} else {
		goto L77
	}
L51:
	;
	goto L60
L52:
	;
	v187 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	v188 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 104, 8)))
	v189 = base.F64_add(v187, v188)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 8))) = v189
	if base.F64_gt(v189, v165) == int32(0) {
		goto L50
	} else {
		goto L59
	}
L53:
	;
	v179 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 124, 1))) = uint8(v179)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 4))) = int32(16259480)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 120, 4))) = v183
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 4))) = v183
	if v183 != 0 {
		goto L51
	} else {
		goto L58
	}
L54:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 36, 4)))
	if v170 == int32(0) {
		goto L53
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v173 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 1))) = uint8(v173)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 4))) = int32(16259480)
	goto L52
L57:
	;
	goto L56
L58:
	;
	goto L52
L59:
	;
	v680 = int32(0)
	goto L46
L60:
	;
	v196 = F__ZN11Json_writer10add_memberEPKc(m, v183, int32(8560850))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L64
L62:
	;
	goto L45
L63:
	;
	goto L61
L64:
	;
	F__ZN11Json_writer12start_objectEv(m, v183)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v200 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	v201 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 104, 8)))
	v202 = base.F64_add(v200, v201)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 8))) = v202
	if base.F64_gt(v202, v165) == int32(0) {
		goto L50
	} else {
		goto L68
	}
L66:
	;
	goto L45
L67:
	;
	goto L65
L68:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 28, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 56, 4)))
	v212 = F__ZN18Json_writer_object3addEPKcS1_(m, v28+int32(112), int32(8421124), v211)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L49
	} else {
		goto L69
	}
L69:
	;
	v215 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 8)))
	v216 = F__ZN18Json_writer_object3addEPKcd(m, v212, int32(8436255), v215)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L49
	} else {
		goto L70
	}
L70:
	;
	v220 = F__ZN18Json_writer_object3addEPKcb(m, v216, int32(8567998), int32(0))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L49
	} else {
		goto L71
	}
L71:
	;
	v224 = F__ZN18Json_writer_object3addEPKcS1_(m, v220, int32(8624848), int32(8436255))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L49
	} else {
		goto L72
	}
L72:
	;
	v680 = int32(0)
	goto L46
L73:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 4)))
	if v346 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L74:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 88, 8))) = v324
	v335 = v323
	v336 = v324
	v337 = v325
	v342 = v330
	goto L73
L75:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 96, 4)))
	v276 = v271 + v168
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4)))
	v280 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 8)))
	v282 = F__ZN6Unique12get_use_costEP3THDPjmjmdbPb(m, v275, base.I32_wrap_i64(v276), v278, v279, v280, int32(1), v28+int32(81))
	mBase = m.M
	if v167 == int64(0) {
		v314 = v276
		v315 = v282
		goto L83
	} else {
		goto L84
	}
L76:
	;
	v233 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 1))) = uint8(v233)
	v236 = v166 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 104, 4))) = v236
	v238 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 88, 8))) = v238
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 96, 8))) = v240
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if v163 == v233 {
		v271 = v242
		v273 = v236
		v274 = int32(1)
		goto L75
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v261 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 1))) = uint8(v261)
	v264 = v166 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 104, 4))) = v264
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 96, 8))) = v266
	v268 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v271 = v268
	v273 = v264
	v274 = base.B2i32(v163 == v261)
	goto L75
L79:
	;
	goto L80
L80:
	;
	v246 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 8)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 48, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 16, 8)))
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 40, 8)))
	v253 = F_log(m, base.F64_convert_i64_u(v249-v250))
	mBase = m.M
	goto L81
L81:
	;
	v323 = v242
	v324 = base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(v246, v253), float64(0.6931471805599453)), base.F64_convert_i64_u(v168)), v238)
	v325 = int32(0)
	v330 = v236
	goto L74
L83:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 81, 1))))
	if v320 != int32(1) {
		v335 = v314
		v336 = v315
		v337 = v274
		v342 = v273
		goto L73
	} else {
		goto L89
	}
L84:
	;
	v285 = v276 - v167
	v290 = F__ZN6Unique12get_use_costEP3THDPjmjmdbPb(m, v275, base.I32_wrap_i64(v285), v278, v279, v280, int32(1), v28+int32(128))
	mBase = m.M
	goto L85
L85:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 40, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(8))), 0, 4)))
	v298 = F_log(m, base.F64_convert_i32_u(v294+int32(1)))
	mBase = m.M
	goto L86
L86:
	;
	v304 = base.F64_add(v290, base.F64_mul(base.F64_div(base.F64_mul(v280, v298), float64(0.6931471805599453)), base.F64_convert_i64_u(v168)))
	if base.F64_gt(v282, base.F64_add(v304, float64(1e-07))) == int32(0) {
		v314 = v276
		v315 = v282
		goto L83
	} else {
		goto L88
	}
L88:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 81, 1))) = uint8(v310)
	v312 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 1))) = uint8(v312)
	v314 = v285
	v315 = v304
	goto L83
L89:
	;
	v323 = v314
	v324 = v315
	v325 = v274
	v330 = v273
	goto L74
L90:
	;
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 1))))
	if v381 == int32(1) {
		goto L100
	} else {
		goto L101
	}
L91:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 28, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 56, 4)))
	v354 = F__ZN18Json_writer_object3addEPKcS1_(m, v28+int32(112), int32(8421124), v353)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L49
	} else {
		goto L92
	}
L92:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 81, 1))))
	v358 = F__ZN18Json_writer_object3addEPKcb(m, v354, int32(8409878), v357)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L49
	} else {
		goto L93
	}
L93:
	;
	v361 = F__ZN18Json_writer_object3addEPKcy(m, v358, int32(8458411), v168)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L49
	} else {
		goto L94
	}
L94:
	;
	v364 = F__ZN18Json_writer_object3addEPKcy(m, v361, int32(8616480), v335)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L49
	} else {
		goto L95
	}
L95:
	;
	v367 = F__ZN18Json_writer_object3addEPKcd(m, v364, int32(8435942), v336)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L49
	} else {
		goto L96
	}
L96:
	;
	v370 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 8)))
	v371 = F__ZN18Json_writer_object3addEPKcd(m, v367, int32(8436162), v370)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L49
	} else {
		goto L97
	}
L97:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 1))))
	if v373 != int32(1) {
		goto L90
	} else {
		goto L98
	}
L98:
	;
	v379 = F__ZN18Json_writer_object3addEPKcy(m, v28+int32(112), int32(8579663), v167)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L49
	} else {
		goto L99
	}
L99:
	;
	goto L90
L100:
	;
	v384 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 96, 8)))
	v386 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 96, 8))) = v384 | int64(1)<<(uint(v386)%64)
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 40, 4)))
	v392 = v390 + int32(48)
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 16, 4)))
	v404 = int32(63)
	v406 = int32(6)
	v407 = int32(base.Ui32(v403+v404) >> (uint(v406) % 32))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 16, 4)))
	v412 = int32(base.Ui32(v408+v404) >> (uint(v406) % 32))
	if base.Ui32(v407) < base.Ui32(v412) {
		goto L105
	} else {
		goto L106
	}
L101:
	;
	goto L102
L102:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 8))) = v335
	v537 = F__ZL36records_in_index_intersect_extensionP31st_partial_index_intersect_infoP18st_index_scan_info(m, l1, v166)
	mBase = m.M
	if v337 != 0 {
		goto L134
	} else {
		goto L135
	}
L103:
	;
	goto L102
L104:
	;
	v520 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 8)))
	v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 8)))
	if base.Ui32(v403) < base.Ui32(v408) {
		goto L128
	} else {
		goto L129
	}
L105:
	;
	v414 = v407
	goto L107
L106:
	;
	v414 = v412
	goto L107
L107:
	;
	if base.Ui32(v414) < base.Ui32(int32(2)) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v510 = v402
	v511 = v401
	goto L104
L109:
	;
	goto L110
L110:
	;
	v418 = v401 ^ int32(-1)
	v421 = v401 + v414<<(uint(int32(3))%32)
	v422 = int32(8)
	v423 = v421 - v422
	v425 = v401 + v422
	if base.Ui32(v425) < base.Ui32(v423) {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	v491 = v481
	v492 = v482
	goto L125
L112:
	;
	v481 = v402
	v482 = v401
	goto L111
L113:
	;
	v427 = v423
	goto L115
L114:
	;
	v427 = v425
	goto L115
L115:
	;
	v428 = v418 + v427
	if base.Ui32(v428) < base.Ui32(int32(152)) {
		goto L112
	} else {
		goto L116
	}
L116:
	;
	v432 = v421 - int32(8)
	if base.Ui32(v425) < base.Ui32(v432) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v434 = v432
	goto L119
L118:
	;
	v434 = v425
	goto L119
L119:
	;
	v439 = (v434+v418)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v401) < base.Ui32(v402+v439))&base.B2i32(base.Ui32(v402) < base.Ui32(v439+v401)) != 0 {
		goto L112
	} else {
		goto L120
	}
L120:
	;
	v445 = int32(3)
	v448 = int32(base.Ui32(v428)>>(uint(v445)%32)) + int32(1)
	v450 = v448 & int32(1073741822)
	v452 = v450 << (uint(v445) % 32)
	v453 = v402 + v452
	v454 = v452 + v401
	v457 = v401
	v458 = v402
	v459 = v450
	goto L121
L121:
	;
	v465 = int32(0)
	base.Simd_p_fx108(m, v457, v458)
	v472 = int32(16)
	v477 = v459 - int32(2)
	if v477 != 0 {
		v457 = v457 + v472
		v458 = v458 + v472
		v459 = v477
		goto L121
	} else {
		goto L123
	}
L122:
	;
	if v450 == v448 {
		v510 = v453
		v511 = v454
		goto L104
	} else {
		goto L124
	}
L123:
	;
	goto L122
L124:
	;
	v481 = v453
	v482 = v454
	goto L111
L125:
	;
	v501 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 8)))
	v502 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 8))) = v501 | v502
	v505 = int32(8)
	v506 = v491 + v505
	v508 = v492 + v505
	if base.Ui32(v508) < base.Ui32(v423) {
		v491 = v506
		v492 = v508
		goto L125
	} else {
		goto L127
	}
L126:
	;
	v510 = v506
	v511 = v508
	goto L104
L127:
	;
	goto L126
L128:
	;
	v524 = v403
	goto L130
L129:
	;
	v524 = v408
	goto L130
L130:
	;
	v527 = int64(-1)
	if v524&int32(63) != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v532 = int64(-1)<<(uint(base.I64_extend_i32_u(v524))%64) ^ v527
	goto L133
L132:
	;
	v532 = v527
	goto L133
L133:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 8))) = v520 | v521&v532
	goto L103
L134:
	;
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 1))))
	if v557 == int32(1) {
		goto L141
	} else {
		goto L142
	}
L135:
	;
	v538 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	if base.Ui64(v537) <= base.Ui64(v538) {
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v540 = int32(0)
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 4)))
	if v541 == v540 {
		v680 = v540
		goto L46
	} else {
		goto L137
	}
L137:
	;
	v547 = F__ZN18Json_writer_object3addEPKcy(m, v28+int32(112), int32(8458825), v537)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L49
	} else {
		goto L138
	}
L138:
	;
	v551 = F__ZN18Json_writer_object3addEPKcb(m, v547, int32(8567998), int32(0))
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L49
	} else {
		goto L139
	}
L139:
	;
	v555 = F__ZN18Json_writer_object3addEPKcS1_(m, v551, int32(8624848), int32(8458504))
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L49
	} else {
		goto L140
	}
L140:
	;
	v680 = v540
	goto L46
L141:
	;
	v560 = int64(0)
	v561 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
	if v561 == v560 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	v566 = v537
	goto L143
L143:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 8))) = v566
	v568 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 8)))
	v569 = base.F64_add(v336, v568)
	if base.F64_le(v165, v569) != 0 {
		goto L147
	} else {
		goto L148
	}
L144:
	;
	v564 = v167
	goto L146
L145:
	;
	v564 = v560
	goto L146
L146:
	;
	v566 = v537 - v564
	goto L143
L147:
	;
	v571 = int32(0)
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 4)))
	if v572 == v571 {
		v680 = v571
		goto L46
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 4, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 4, 4)))
	v593 = base.F64_convert_i64_u(v566)
	v594 = base.I64_trunc_sat_f64_u(v593)
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 80, 4)))
	m.T0[v596].(func(*base.Module, int32, int32, int64))(m, v28+int32(128), v592, v594)
	mBase = m.M
	v598 = m.ExcPending
	if v598 != 0 {
		goto L49
	} else {
		goto L154
	}
L150:
	;
	v578 = F__ZN18Json_writer_object3addEPKcd(m, v28+int32(112), int32(8436255), v569)
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L49
	} else {
		goto L151
	}
L151:
	;
	v582 = F__ZN18Json_writer_object3addEPKcb(m, v578, int32(8567998), int32(0))
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L49
	} else {
		goto L152
	}
L152:
	;
	v586 = F__ZN18Json_writer_object3addEPKcS1_(m, v582, int32(8624848), int32(8436255))
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L49
	} else {
		goto L153
	}
L153:
	;
	v680 = v571
	goto L46
L154:
	;
	v599 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 8)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4)))
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 60, 4)))
	v602 = m.T0[v601].(func(*base.Module, int32) int64)(m, v592)
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L49
	} else {
		goto L156
	}
L155:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	v617 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 2040, 8)))
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 120, 4)))
	v621 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 64, 8)))
	v622 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 56, 8)))
	v625 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 136, 8)))
	v627 = base.F64_add(base.F64_mul(v593, v617), base.F64_add(base.F64_mul(base.F64_convert_i64_u(v594), base.F64_add(v621, v622)), v625))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 136, 8))) = v627
	v629 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 48, 8)))
	v630 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 0, 8)))
	v631 = int32(1)
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 44, 4))) = v632 + v631
	v639 = base.F64_add(v569, base.F64_add(v627, base.F64_mul(v629, base.F64_mul(v615, v630))))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 56, 8))) = v639
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 4)))
	if v641 == int32(0) {
		v680 = v631
		goto L46
	} else {
		goto L161
	}
L156:
	;
	if base.F64_gt(v599, base.F64_convert_i64_u(v602)) == int32(0) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v608 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 8)))
	v615 = v608
	goto L155
L158:
	;
	goto L159
L159:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 60, 4)))
	v611 = m.T0[v610].(func(*base.Module, int32) int64)(m, v592)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L49
	} else {
		goto L160
	}
L160:
	;
	v613 = base.F64_convert_i64_u(v611)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 8))) = v613
	v615 = v613
	goto L155
L161:
	;
	v647 = F__ZN18Json_writer_object3addEPKcy(m, v28+int32(112), int32(8458825), v566)
	mBase = m.M
	v648 = m.ExcPending
	if v648 != 0 {
		goto L49
	} else {
		goto L162
	}
L162:
	;
	v650 = F__ZN18Json_writer_object3addEPKcd(m, v647, int32(8436255), v639)
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L49
	} else {
		goto L163
	}
L163:
	;
	v654 = F__ZN18Json_writer_object3addEPKcb(m, v650, int32(8567998), int32(1))
	mBase = m.M
	v655 = m.ExcPending
	if v655 != 0 {
		goto L49
	} else {
		goto L164
	}
L164:
	;
	goto L48
L165:
	;
	{
		m.ExcTag = uint32(v671)
		m.ExcVals[0] = uint64(v672)
		m.ExcPending = 1
	}
	goto L45
L166:
	;
	if v680 == int32(0) {
		goto L31
	} else {
		goto L174
	}
L167:
	;
	v700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 124, 1))))
	if v700&int32(1) != 0 {
		goto L166
	} else {
		goto L168
	}
L168:
	;
	goto L169
L169:
	;
	F__ZN11Json_writer10end_objectEv(m, v697)
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	goto L166
L171:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v710 = m.ExcPending
	if v710 != 0 {
		goto L45
	} else {
		goto L173
	}
L172:
	;
	goto L170
L173:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L174:
	;
	F__ZL35find_index_intersect_best_extensionP3THDP31st_partial_index_intersect_info(m, l0, v28+int32(40))
	mBase = m.M
	v716 = m.ExcPending
	if v716 != 0 {
		goto L45
	} else {
		goto L175
	}
L175:
	;
	goto L44
L176:
	;
	{
		m.ExcTag = uint32(v732)
		m.ExcVals[0] = uint64(v733)
		m.ExcPending = 1
	}
	goto L34
L177:
	;
	{
		m.ExcTag = uint32(v757)
		m.ExcVals[0] = uint64(v758)
		m.ExcPending = 1
	}
	goto L16
L178:
	;
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v99 = v783
	v100 = v100 + int32(4)
	goto L19
L179:
	;
	v772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 1))))
	if v772&int32(1) != 0 {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	goto L181
L181:
	;
	F__ZN11Json_writer10end_objectEv(m, v769)
	mBase = m.M
	v776 = m.ExcPending
	if v776 != 0 {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	goto L178
L183:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v782 = m.ExcPending
	if v782 != 0 {
		goto L16
	} else {
		goto L185
	}
L184:
	;
	goto L182
L185:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL35my_xpath_parse_RelativeLocationPathP11my_xpath_st(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int64
	_ = v58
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v85 int64
	_ = v85
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v114 int64
	_ = v114
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v176 int32
	_ = v176
	v11 = m.G0
	v12 = F__ZL56my_xpath_parse_AxisSpecifier_NodeTest_opt_Predicate_listP11my_xpath_st(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v176
L2:
	;
	v176 = int32(0)
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v12 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v18 = F__ZL30my_xpath_parse_AbbreviatedStepP11my_xpath_st(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v22 != int32(47) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	if v18 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	return int32(1)
L11:
	;
	goto L12
L12:
	;
	v28 = l0 + int32(20)
	v30 = l0 + int32(32)
	v31 = int32(1)
	goto L13
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v43 != 0 {
		v176 = v31
		goto L1
	} else {
		goto L15
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
	goto L2
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v44
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v28, v48, v49)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v52 != int32(47) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v146 = F__ZL56my_xpath_parse_AxisSpecifier_NodeTest_opt_Predicate_listP11my_xpath_st(m, l0)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L3
	} else {
		goto L30
	}
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v55 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v56
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v28, v60, v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	goto L21
L21:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4)))
	v67 = F_alloc_root(m, v65, int32(800))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v67 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L3
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v78 = F__ZN4ItemC2EP3THD(m, v67, v77)
	mBase = m.M
	v79 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 96, 4))) = v79
	v81 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 80, 4))) = v81
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 112, 1))) = uint8(v79)
	v85 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 104, 8))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 88, 4))) = v76
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 120, 8))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 84, 4))) = v78 + int32(88)
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 68, 2))))
	v96 = v94 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 68, 2))) = uint16(v96)
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 70, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 140, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 128, 4))) = v78 + int32(146)
	v104 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 2))) = uint16(v104)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 70, 2))) = uint16(v98)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 144, 2))) = uint16(v81)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 352, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 340, 4))) = v78 + int32(358)
	v114 = int64(824633720832)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 132, 8))) = v114
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 356, 2))) = uint16(v81)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 584, 8))) = int64(192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 576, 4))) = v78 + int32(594)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 572, 4))) = v75
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 344, 8))) = v114
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 592, 2))) = uint16(v81)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 792, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 788, 4))) = int32(8865624)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 580, 4))) = v81
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 796, 1))) = uint8(v79)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = int32(16698320)
	goto L28
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v67
	goto L17
L29:
	;
	goto L14
L30:
	;
	if v146 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v150 = F__ZL30my_xpath_parse_AbbreviatedStepP11my_xpath_st(m, l0)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L3
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v154 == int32(47) {
		goto L13
	} else {
		goto L36
	}
L34:
	;
	if v150 == int32(0) {
		goto L29
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v176 = v31
	goto L1
}
func F__ZL37btr_cur_set_ownership_of_extern_fieldP11buf_block_tPhP12dict_index_tPKtmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v69 int64
	_ = v69
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v111 int32
	_ = v111
	var v115 int64
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v143 int32
	_ = v143
	var v146 int64
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	if l4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+l4<<(uint(int32(1))%32))), 4, 2))))
	v18 = v14 & int32(16383)
	goto L3
L2:
	;
	v18 = int32(0)
	goto L3
L3:
	;
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+l4<<(uint(int32(1))%32)+int32(6))), 0, 2))))
	v26 = v24 & int32(49152)
	if v26 == int32(32768) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8771125), int32(8703158), int32(5522))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L19
	} else {
		goto L43
	}
L5:
	;
	v42 = l1 + v18 + v38 - int32(8)
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if l5 != 0 {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	v38 = int32(-1)
	goto L5
L7:
	;
	goto L8
L8:
	;
	if v26 == int32(49152) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v38 = int32(-2)
	goto L5
L10:
	;
	goto L11
L11:
	;
	v35 = v24&int32(16383) - v18
	if base.Ui32(v35) <= base.Ui32(int32(19)) {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v38 = v35
	goto L5
L13:
	;
	v48 = int32(0)
	goto L15
L14:
	;
	v48 = int32(-128)
	goto L15
L15:
	;
	v49 = v43&int32(127) | v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v50 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v49)
	F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t(m, l0, l1, l2, l3, l4, l6)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	if base.B2i32(v54&int32(1) == int32(0))&base.B2i32(v43 == v49&int32(255)) != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	return
L20:
	;
	return
L21:
	;
	return
L22:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v49)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v69) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	if v143&int32(1) != 0 {
		goto L21
	} else {
		goto L41
	}
L24:
	;
	v72 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v72))
	goto L23
L25:
	;
	goto L26
L26:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	v77 = v75 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))) = uint8(v77)
	if v75&int32(3) == int32(1) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	goto L23
L28:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	if v83 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
	v91 = v88
	v92 = v83 << (uint(int32(3)) % 32)
	goto L30
L30:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	if v95 != l0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L27
L32:
	;
	v127 = int32(8)
	v130 = v92 - v127
	if v130 != 0 {
		v91 = v91 + v127
		v92 = v130
		goto L30
	} else {
		goto L40
	}
L33:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(4))), 0, 4)))
	if v99&int32(6) == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	if v99&int32(16) != 0 {
		goto L27
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(4))), 0, 4))) = v99 | int32(16)
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	if v111&int32(8) != 0 {
		goto L27
	} else {
		goto L36
	}
L36:
	;
	v115 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	if base.Ui64(v115) < base.Ui64(int64(2)) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v123 = int32(8)
	goto L39
L38:
	;
	v123 = int32(0)
	goto L39
L39:
	;
	v124 = v116&int32(247) | v123
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))) = uint8(v124)
	goto L23
L40:
	;
	goto L31
L41:
	;
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v147 = int32(1)
	v149 = v42 - v64
	v152 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l6, v146, l0, v147, v147, v149&int32(65535))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L19
	} else {
		goto L42
	}
L42:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))) = uint8(v154)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 516, 4))) = v152 - v156 - int32(7)
	v162 = v149 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 2))) = uint16(v162)
	goto L21
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
