package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z20ddl_log_rename_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(128)
	m.G0 = v12
	base.MemoryFill(m, v12+int32(48), v7, int32(80))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 4))) = int32(5)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v21 != 0 {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v23 = v22
	} else {
		v23 = v7
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4))) = v23
	switch l1 {
	case 0:
		v32 = int32(8749734)
	case 1:
		v32 = int32(8722237)
	default:
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(int32(2))%32))), 27460256, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
		v32 = v30
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v32
	v34 = F_strlen(m, v32)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v34
	v36 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 1))) = uint8(v36)
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = v38
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v40
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = v42
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v44
	v48 = F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m, l0, v12+int32(8))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		return int32(0)
	} else {
		m.G0 = v12 + int32(128)
		return v48
	}
}
func F__Z20dict_tf_to_fsp_flagsj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v111 int32
	_ = v111
	v10 = int32(base.Ui32(l0)>>(uint(int32(8))%32)) & int32(15)
	if l0&int32(30) != 0 {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
		if v47 != int32(16384) {
			v50 = v40<<(uint(int32(6))%32) - int32(576)
		} else {
			v50 = int32(0)
		}
		v51 = int32(base.Ui32(l0)>>(uint(int32(5))%32))&int32(1) | l0&int32(62) | v50
		if v10 != 0 {
			v54 = v51 | int32(65536)
		} else {
			v54 = v51
		}
		v56 = v54
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621300, 0, 4)))
		if v14&int32(-2) != int32(2) {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			if v47 != int32(16384) {
				v50 = v40<<(uint(int32(6))%32) - int32(576)
			} else {
				v50 = int32(0)
			}
			v51 = int32(base.Ui32(l0)>>(uint(int32(5))%32))&int32(1) | l0&int32(62) | v50
			if v10 != 0 {
				v54 = v51 | int32(65536)
			} else {
				v54 = v51
			}
			v56 = v54
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
			v24 = v20 - int32(9) | int32(16)
			if v10 == int32(0) {
				v56 = v24
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621252, 0, 4)))
				v56 = v28<<(uint(int32(5))%32) | v24
			}
		}
	}
	if v56&int32(16) == int32(0) {
		if v56 == int32(0) {
			return v56 | (l0<<(uint(int32(21))%32)&int32(134217728) | v10<<(uint(int32(28))%32))
		} else {
			if v56&int32(-67584) != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878525), int32(8574644), int32(610))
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
				v66 = v56 & int32(33)
				if v66 == int32(32) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878525), int32(8574644), int32(610))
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
					v72 = int32(base.Ui32(v56)>>(uint(int32(6))%32)) & int32(15)
					if int32(1)<<(uint(v72)%32)&int32(38) != 0 {
						v80 = base.B2i32(base.Ui32(v72) <= base.Ui32(int32(5)))
					} else {
						v80 = int32(0)
					}
					if v80 != 0 {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878525), int32(8574644), int32(610))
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
						if v56&int32(512) != 0 {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878525), int32(8574644), int32(610))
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
							v86 = int32(base.Ui32(v56)>>(uint(int32(1))%32)) & int32(7)
							if v86 == int32(0) {
								return v56 | (l0<<(uint(int32(21))%32)&int32(134217728) | v10<<(uint(int32(28))%32))
							} else {
								if v66 != int32(33) {
									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878525), int32(8574644), int32(610))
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
									if v72 != 0 {
										v92 = v72
									} else {
										v92 = int32(5)
									}
									if base.Ui32(v92) < base.Ui32(v86) {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878525), int32(8574644), int32(610))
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
										return v56 | (l0<<(uint(int32(21))%32)&int32(134217728) | v10<<(uint(int32(28))%32))
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		if base.Ui32(int32(223)) < base.Ui32(v56) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878525), int32(8574644), int32(610))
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
			if base.Ui32(v56&int32(15)-int32(3)) < base.Ui32(int32(5)) {
				return v56 | (l0<<(uint(int32(21))%32)&int32(134217728) | v10<<(uint(int32(28))%32))
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878525), int32(8574644), int32(610))
				mBase = m.M
				v111 = m.ExcPending
				if v111 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = l1
	v13 = v9 + int32(12)
	base.MemoryFill(m, v13, int32(0), int32(140))
	v19 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v13)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8925677)
		v25 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v19, v9+int32(156))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			v65 = int32(m.ExcTag)
			v66 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			F__ZN2ib4infoD2Ev(m, v19)
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
			} else {
				{
					m.ExcTag = uint32(v65)
					m.ExcVals[0] = uint64(v66)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v27 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v25, l0)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				v65 = int32(m.ExcTag)
				v66 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F__ZN2ib4infoD2Ev(m, v19)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
				} else {
					{
						m.ExcTag = uint32(v65)
						m.ExcVals[0] = uint64(v66)
						m.ExcPending = 1
					}
				}
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8923353)
				v33 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v27, v9+int32(156))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					v65 = int32(m.ExcTag)
					v66 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZN2ib4infoD2Ev(m, v19)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
					} else {
						{
							m.ExcTag = uint32(v65)
							m.ExcVals[0] = uint64(v66)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 2))))
					v37 = int32(8)
					v41 = v36<<(uint(v37)%32) | int32(base.Ui32(v36)>>(uint(v37)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10, 2))) = uint16(v41)
					v45 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v33, v9+int32(10))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						v65 = int32(m.ExcTag)
						v66 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN2ib4infoD2Ev(m, v19)
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
						} else {
							{
								m.ExcTag = uint32(v65)
								m.ExcVals[0] = uint64(v66)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8920984)
						v51 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v45, v9+int32(156))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							v65 = int32(m.ExcTag)
							v66 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZN2ib4infoD2Ev(m, v19)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
							} else {
								{
									m.ExcTag = uint32(v65)
									m.ExcVals[0] = uint64(v66)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v55 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v51, v9+int32(152))
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								v65 = int32(m.ExcTag)
								v66 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZN2ib4infoD2Ev(m, v19)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
								} else {
									{
										m.ExcTag = uint32(v65)
										m.ExcVals[0] = uint64(v66)
										m.ExcPending = 1
									}
								}
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8863664)
								v61 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v55, v9+int32(156))
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									v65 = int32(m.ExcTag)
									v66 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZN2ib4infoD2Ev(m, v19)
									mBase = m.M
									v70 = m.ExcPending
									if v70 != 0 {
									} else {
										{
											m.ExcTag = uint32(v65)
											m.ExcVals[0] = uint64(v66)
											m.ExcPending = 1
										}
									}
									return
								} else {
									F__ZN2ib4infoD2Ev(m, v19)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4)))
										v78 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l2, l0, v74+int32(24), v77)
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											return
										} else {
											m.G0 = v9 + int32(160)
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
func F__Z20fts_config_get_ulintP5trx_tP11fts_table_tPKcPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	v6 = m.G0
	v8 = v6 - int32(160)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 144, 4))) = int32(1024)
	v14 = F___wrap_malloc(m, int32(1025))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4))) = v14
		v21 = F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t(m, l0, l1, l2, v8+int32(140))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				base.MemoryFill(m, v8, int32(0), int32(140))
				v26 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v8)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8897850)
					v32 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v26, v8+int32(156))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						v53 = int32(m.ExcTag)
						v54 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZN2ib5errorD2Ev(m, v26)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v34 = F__ZN2ib6loggerlsE7dberr_t(m, v32, v21)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							v53 = int32(m.ExcTag)
							v54 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZN2ib5errorD2Ev(m, v26)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
							} else {
								{
									m.ExcTag = uint32(v53)
									m.ExcVals[0] = uint64(v54)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8714299)
							v40 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v34, v8+int32(156))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								v53 = int32(m.ExcTag)
								v54 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN2ib5errorD2Ev(m, v26)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
								} else {
									{
										m.ExcTag = uint32(v53)
										m.ExcVals[0] = uint64(v54)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v44 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v40, v8+int32(152))
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
									v53 = int32(m.ExcTag)
									v54 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F__ZN2ib5errorD2Ev(m, v26)
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
									} else {
										{
											m.ExcTag = uint32(v53)
											m.ExcVals[0] = uint64(v54)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8912782)
									v50 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v44, v8+int32(156))
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										v53 = int32(m.ExcTag)
										v54 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										F__ZN2ib5errorD2Ev(m, v26)
										mBase = m.M
										v58 = m.ExcPending
										if v58 != 0 {
										} else {
											{
												m.ExcTag = uint32(v53)
												m.ExcVals[0] = uint64(v54)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										F__ZN2ib5errorD2Ev(m, v26)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											return int32(0)
										} else {
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4)))
											if v70 == int32(0) {
											} else {
												v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v74 == int32(0) {
												} else {
													v78 = F_malloc_usable_size(m, v70)
													mBase = m.M
													v81 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v78))
												}
											}
											F_dlfree(m, v70)
											mBase = m.M
											m.G0 = v8 + int32(160)
											return v21
										}
									}
								}
							}
						}
					}
				}
			} else {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4)))
				v63 = F_strtoul(m, v60, int32(0), int32(10))
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v63
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4)))
					if v70 == int32(0) {
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v74 == int32(0) {
						} else {
							v78 = F_malloc_usable_size(m, v70)
							mBase = m.M
							v81 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v78))
						}
					}
					F_dlfree(m, v70)
					mBase = m.M
					m.G0 = v8 + int32(160)
					return v21
				}
			}
		}
	}
}
func F__Z20mysql_handle_derivedP3LEXj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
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
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v287 int32
	_ = v287
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	v3 = int32(0)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4161, 1))))
	if v10 == v3 {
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
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v16 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10462, 1))) = uint8(v16)
	if l1 != int32(16) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v309 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 10462, 1))) = uint8(v309)
	return v302
L5:
	;
	v24 = v3
	goto L8
L6:
	;
	goto L7
L7:
	;
	v162 = v3
	goto L49
L8:
	;
	v30 = int32(1) << (uint(v24) % 32)
	if base.Ui32(l1) < base.Ui32(v30) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v302 = v146
	goto L4
L10:
	;
	v302 = int32(0)
	goto L4
L11:
	;
	goto L12
L12:
	;
	v33 = int32(0)
	if l1&v30 == v33 {
		v146 = v33
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if base.Ui32(int32(7)) < base.Ui32(v24) {
		v302 = v146
		goto L4
	} else {
		goto L47
	}
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
	if v37 == int32(0) {
		v146 = v33
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v43 = v24<<(uint(int32(2))%32) + int32(18562032)
	v53 = v37
	goto L16
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 324, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 630, 1))))
	v58 = v56 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 630, 1))) = uint8(v58)
	if v55 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v146 = v120
	goto L13
L18:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4160, 1))))
	if v126 != 0 {
		goto L43
	} else {
		goto L44
	}
L19:
	;
	v120 = int32(0)
	goto L18
L20:
	;
	goto L21
L21:
	;
	if v24 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v67 = v55
	goto L25
L23:
	;
	goto L24
L24:
	;
	v87 = v55
	goto L31
L25:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v74, l0, v67)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	return int32(0)
L28:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v80 == int32(0) {
		v120 = v76
		goto L18
	} else {
		goto L29
	}
L29:
	;
	if v76 == int32(0) {
		v67 = v80
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v120 = v76
	goto L18
L31:
	;
	v94 = int32(0)
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 481, 1))))
	if v97&int32(4) != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v120 = v111
	goto L18
L33:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	if v112 == int32(0) {
		v120 = v111
		goto L18
	} else {
		goto L41
	}
L34:
	;
	v100 = int32(415)
	goto L36
L35:
	;
	v100 = int32(503)
	goto L36
L36:
	;
	if v100&v30 == int32(0) {
		v111 = v94
		goto L33
	} else {
		goto L37
	}
L37:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 664, 1))))
	if v104 != int32(1) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32) int32)(m, v107, l0, v87)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L27
	} else {
		goto L40
	}
L39:
	;
	switch v24 - int32(1) {
	case 0, 6:
		goto L38
	default:
		v111 = v94
		goto L33
	}
L40:
	;
	v111 = v109
	goto L33
L41:
	;
	if v111 == int32(0) {
		v87 = v112
		goto L31
	} else {
		goto L42
	}
L42:
	;
	goto L32
L43:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 1))))
	v128 = int32(8)
	v129 = v127 | v128
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 1))) = uint8(v129)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 1))))
	v134 = v132 | v128
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 1))) = uint8(v134)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	if (v120^int32(1))&base.B2i32(v139 != int32(0)) != 0 {
		v53 = v139
		goto L16
	} else {
		goto L46
	}
L46:
	;
	goto L17
L47:
	;
	if v146 == int32(0) {
		v24 = v24 + int32(1)
		goto L8
	} else {
		goto L48
	}
L48:
	;
	goto L9
L49:
	;
	v167 = int32(0)
	if v162 != int32(4) {
		v287 = v167
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v302 = v287
	goto L4
L51:
	;
	if v287 != 0 {
		v302 = v287
		goto L4
	} else {
		goto L83
	}
L52:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
	if v170 == int32(0) {
		v287 = v167
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v185 = v170
	goto L54
L54:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 324, 4)))
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 630, 1))))
	v191 = v189 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 630, 1))) = uint8(v191)
	if v188 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	v287 = v273
	goto L51
L56:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
	if v279 == int32(0) {
		v287 = v273
		goto L51
	} else {
		goto L81
	}
L57:
	;
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4160, 1))))
	if v258 == int32(0) {
		v273 = v252
		goto L56
	} else {
		goto L80
	}
L58:
	;
	v252 = int32(0)
	goto L57
L59:
	;
	goto L60
L60:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 268, 4)))
	if v197 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v198 = v197
	goto L63
L62:
	;
	v198 = v188
	goto L63
L63:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 240, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v199 != v200 {
		v273 = int32(0)
		goto L56
	} else {
		goto L64
	}
L64:
	;
	v207 = v188
	goto L65
L65:
	;
	v211 = int32(0)
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 481, 1))))
	if v212 == v211 {
		v238 = v211
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v252 = v238
	goto L57
L67:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	if v244 == int32(0) {
		v252 = v238
		goto L57
	} else {
		goto L78
	}
L68:
	;
	v217 = v207
	goto L69
L69:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 604, 4)))
	if v224 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 664, 1))))
	if v228 != int32(1) {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 84, 4)))
	if v225 == int32(0) {
		v217 = v224
		goto L69
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	goto L70
L74:
	;
	v238 = v211
	goto L67
L75:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162<<(uint(int32(2))%32)+int32(18562032))), 0, 4)))
	v233 = m.T0[v232].(func(*base.Module, int32, int32, int32) int32)(m, v231, l0, v207)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L27
	} else {
		goto L77
	}
L76:
	;
	switch v162 - int32(1) {
	case 0, 6:
		goto L75
	default:
		v238 = v211
		goto L67
	}
L77:
	;
	v238 = v233
	goto L67
L78:
	;
	if v238 == int32(0) {
		v207 = v244
		goto L65
	} else {
		goto L79
	}
L79:
	;
	goto L66
L80:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 40, 1))))
	v262 = int32(8)
	v263 = v261 | v262
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 40, 1))) = uint8(v263)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 40, 1))))
	v268 = v266 | v262
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 40, 1))) = uint8(v268)
	v273 = v252
	goto L56
L81:
	;
	if v273 == int32(0) {
		v185 = v279
		goto L54
	} else {
		goto L82
	}
L82:
	;
	goto L55
L83:
	;
	if base.B2i32(base.Ui32(int32(3)) < base.Ui32(v162)) == int32(0) {
		v162 = v162 + int32(1)
		goto L49
	} else {
		goto L84
	}
L84:
	;
	goto L50
}
func F__Z20row_merge_buf_createP12dict_index_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	v2 = int32(0)
	v9 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v2, int32(28), v2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 == int32(0) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
			v25 = v16
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v9
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9
			v25 = v9
		}
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(36))), 0, 4)))
		v30 = v28 + int32(32)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(24))), 0, 4)))
		if base.Ui32(v33) < base.Ui32(v30) {
			v36 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v9, int32(28))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(36))), 0, 4)))
				v43 = v36
				v44 = v40 + int32(32)
				v45 = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(36))), 0, 4))) = v44
				v49 = v43 + v45
				v50 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))) = v50
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 8))) = int64(0)
				v54, v54__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v49, v50, v54, v54__h)
				v57 = F__ZL24row_merge_buf_create_lowP15row_merge_buf_tP16mem_block_info_tP12dict_index_t(m, v49, v9, l0)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					return v57
				}
			}
		} else {
			v43 = v25
			v44 = v30
			v45 = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(36))), 0, 4))) = v44
			v49 = v43 + v45
			v50 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))) = v50
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 8))) = int64(0)
			v54, v54__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v49, v50, v54, v54__h)
			v57 = F__ZL24row_merge_buf_create_lowP15row_merge_buf_tP16mem_block_info_tP12dict_index_t(m, v49, v9, l0)
			mBase = m.M
			v58 = m.ExcPending
			if v58 != 0 {
				return int32(0)
			} else {
				return v57
			}
		}
	}
}
func F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int64
	_ = v102
	var v107 int32
	_ = v107
	var v122 int32
	_ = v122
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int64
	_ = v422
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v561 int32
	_ = v561
	var v564 int64
	_ = v564
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v580 int32
	_ = v580
	var v593 int32
	_ = v593
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v676 int32
	_ = v676
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v707 int32
	_ = v707
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v748 int32
	_ = v748
	var v754 int32
	_ = v754
	var v760 int32
	_ = v760
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v811 int32
	_ = v811
	var v817 int32
	_ = v817
	var v823 int32
	_ = v823
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v842 int32
	_ = v842
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v887 int32
	_ = v887
	var v890 int32
	_ = v890
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v948 int32
	_ = v948
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v33 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	v137 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 31, 1))) = uint8(v137)
	if l4 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v37 = v34 + v33<<(uint(int32(5))%32)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 9, 1))))
	if v38&int32(4) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v122 = v33 + int32(1)
	if v122 != v18 {
		v33 = v122
		goto L4
	} else {
		goto L15
	}
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(12))), 0, 4)))
	if v43 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v49 = v46 + v33*int32(20)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v56 = v43
	v58 = v50
	goto L9
L9:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(21))), 0, 1))))
	if v66&int32(32) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L6
L11:
	;
	v107 = v56 - int32(1)
	if v107 != 0 {
		v56 = v107
		v58 = v58 + int32(32)
		goto L9
	} else {
		goto L14
	}
L12:
	;
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 2))))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	if v71 != int32(base.Ui32(v72)>>(uint(int32(10))%32))&int32(1023) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(28))), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v81
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v83
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 1))))
	v91 = v85&int32(-2) | v88&int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 1))) = uint8(v91)
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 1))))
	v98 = v91&int32(249) | v95&int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 1))) = uint8(v98)
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(20))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 8))) = v102
	goto L6
L14:
	;
	goto L10
L15:
	;
	goto L5
L16:
	;
	m.G0 = v16 + int32(32)
	return
L17:
	;
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if v141 == int32(512) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v144 = int32(8)
	v157 = int32(1)
	v164 = l4 + int32(2)
	goto L19
L19:
	;
	v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	if int32(0) <= v170 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L16
L21:
	;
	v628 = v16 + int32(24)
	v630 = v16 + int32(16)
	v632 = v16 + int32(12)
	v635 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 1))))
	if int32(0) <= v635 {
		goto L111
	} else {
		goto L112
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v170 & int32(255)
	v176 = int32(1)
	v623 = v157
	v624 = v176
	v626 = v164 + v176
	goto L21
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v170) <= base.Ui32(int32(-65)) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v234 = v233 + v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v232
	if base.Ui32(v232) < base.Ui32(int32(1023)) {
		v623 = v157
		v624 = int32(1)
		v626 = v234
		goto L21
	} else {
		goto L35
	}
L26:
	;
	v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))))
	v182 = int32(8)
	v232 = (v181<<(uint(v182)%32) | int32(base.Ui32(v181)>>(uint(v182)%32))) & int32(16383)
	v233 = int32(2)
	goto L25
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(v170) <= base.Ui32(int32(-33)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(2))), 0, 1))))
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))))
	v232 = v194 | (v195<<(uint(int32(16))%32)|v195)&int32(2096896)
	v233 = int32(3)
	goto L25
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(v170) <= base.Ui32(int32(-17)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v207 = v205 & int32(-241)
	v213 = int32(8)
	v232 = int32(base.Ui32((v205^base.I32_rotr(v207, int32(16)))&int32(-16711936))>>(uint(v213)%32)) ^ base.I32_rotr(v207, v213)
	v233 = int32(4)
	goto L25
L33:
	;
	goto L34
L34:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 1, 4)))
	v225 = int32(8)
	v232 = int32(base.Ui32((v219^base.I32_rotr(v219, int32(16)))&int32(-16711936))>>(uint(v225)%32)) ^ base.I32_rotr(v219, v225)
	v233 = int32(5)
	goto L25
L35:
	;
	v239 = int32(0)
	v243 = v16 + int32(31)
	v245 = v16 + int32(20)
	if v157&int32(1) == v239 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v623 = int32(0)
	v624 = v239
	v626 = v621
	goto L21
L37:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = v606 - int32(1023)
	v621 = v603
	goto L36
L38:
	;
	v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(-1)
	v269 = v262 + int32(2)
	v270 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 2, 1))))
	if int32(0) <= v270 {
		goto L45
	} else {
		goto L46
	}
L39:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	if v254 != 0 {
		v262 = v234
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
	v256 = int32(241)
	v257 = base.B2i32(v255 == v256)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v257)
	v259 = v234 + v257
	if v255 != v256 {
		v603 = v259
		goto L37
	} else {
		goto L43
	}
L42:
	;
	v603 = v234
	goto L37
L43:
	;
	v262 = v259
	goto L38
L44:
	;
	if v329 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L45:
	;
	v329 = v270 & int32(255)
	v330 = int32(1)
	goto L44
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v270) <= base.Ui32(int32(-65)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 2))))
	v279 = int32(8)
	v329 = (v278<<(uint(v279)%32) | int32(base.Ui32(v278)>>(uint(v279)%32))) & int32(16383)
	v330 = int32(2)
	goto L44
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v270) <= base.Ui32(int32(-33)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(4))), 0, 1))))
	v292 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 2, 2))))
	v329 = v291 | (v292<<(uint(int32(16))%32)|v292)&int32(2096896)
	v330 = int32(3)
	goto L44
L52:
	;
	goto L53
L53:
	;
	if base.Ui32(v270) <= base.Ui32(int32(-17)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	v304 = v302 & int32(-241)
	v310 = int32(8)
	v329 = int32(base.Ui32((v302^base.I32_rotr(v304, int32(16)))&int32(-16711936))>>(uint(v310)%32)) ^ base.I32_rotr(v304, v310)
	v330 = int32(4)
	goto L44
L55:
	;
	goto L56
L56:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 3, 4)))
	v322 = int32(8)
	v329 = int32(base.Ui32((v316^base.I32_rotr(v316, int32(16)))&int32(-16711936))>>(uint(v322)%32)) ^ base.I32_rotr(v316, v322)
	v330 = int32(5)
	goto L44
L57:
	;
	v593 = int32(8)
	v621 = v262 + (v265<<(uint(v593)%32)|int32(base.Ui32(v265&int32(65280))>>(uint(v593)%32)))&int32(65535)
	goto L36
L58:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v337 = v269 + v330
	v344 = v239
	goto L59
L59:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	if v347 == int32(255) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L57
L61:
	;
	v487 = v484 + v419
	v488 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))))
	if int32(0) <= v488 {
		goto L91
	} else {
		goto L92
	}
L62:
	;
	v351 = v337 + int32(1)
	v352 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 1, 1))))
	if int32(0) <= v352 {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v419 = v337
	v420 = v347
	v422 = int64(0)
	goto L64
L64:
	;
	if int32(0) <= base.I32_extend8_s(v420) {
		goto L78
	} else {
		goto L79
	}
L65:
	;
	v416 = v351 + v411
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))))
	v419 = v416
	v420 = v417
	v422 = base.I64_extend_i32_u(v412) << (uint(int64(32)) % 64)
	goto L64
L66:
	;
	v411 = int32(1)
	v412 = v352 & int32(255)
	goto L65
L67:
	;
	goto L68
L68:
	;
	if base.Ui32(v352) <= base.Ui32(int32(-65)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v361 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 2))))
	v362 = int32(8)
	v411 = int32(2)
	v412 = (v361<<(uint(v362)%32) | int32(base.Ui32(v361)>>(uint(v362)%32))) & int32(16383)
	goto L65
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(v352) <= base.Ui32(int32(-33)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v371 = int32(3)
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+v371)), 0, 1))))
	v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 1, 2))))
	v411 = v371
	v412 = v374 | (v375<<(uint(int32(16))%32)|v375)&int32(2096896)
	goto L65
L73:
	;
	goto L74
L74:
	;
	if base.Ui32(v352) <= base.Ui32(int32(-17)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	v387 = v385 & int32(-241)
	v393 = int32(8)
	v411 = int32(4)
	v412 = int32(base.Ui32((v385^base.I32_rotr(v387, int32(16)))&int32(-16711936))>>(uint(v393)%32)) ^ base.I32_rotr(v387, v393)
	goto L65
L76:
	;
	goto L77
L77:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 2, 4)))
	v405 = int32(8)
	v411 = int32(5)
	v412 = int32(base.Ui32((v399^base.I32_rotr(v399, int32(16)))&int32(-16711936))>>(uint(v405)%32)) ^ base.I32_rotr(v399, v405)
	goto L65
L78:
	;
	v483 = v420 & int32(255)
	v484 = int32(1)
	goto L61
L79:
	;
	goto L80
L80:
	;
	v430 = v420 & int32(255)
	if base.Ui32(v430) <= base.Ui32(int32(191)) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v433 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 2))))
	v434 = int32(8)
	v483 = (v433<<(uint(v434)%32) | int32(base.Ui32(v433)>>(uint(v434)%32))) & int32(16383)
	v484 = int32(2)
	goto L61
L82:
	;
	goto L83
L83:
	;
	if base.Ui32(v430) <= base.Ui32(int32(223)) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419+int32(2))), 0, 1))))
	v447 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 2))))
	v483 = v446 | (v447<<(uint(int32(16))%32)|v447)&int32(2096896)
	v484 = int32(3)
	goto L61
L85:
	;
	goto L86
L86:
	;
	if base.Ui32(v430) <= base.Ui32(int32(239)) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4)))
	v459 = v457 & int32(-241)
	v465 = int32(8)
	v483 = int32(base.Ui32((v457^base.I32_rotr(v459, int32(16)))&int32(-16711936))>>(uint(v465)%32)) ^ base.I32_rotr(v459, v465)
	v484 = int32(4)
	goto L61
L88:
	;
	goto L89
L89:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 1, 4)))
	v477 = int32(8)
	v483 = int32(base.Ui32((v471^base.I32_rotr(v471, int32(16)))&int32(-16711936))>>(uint(v477)%32)) ^ base.I32_rotr(v471, v477)
	v484 = int32(5)
	goto L61
L90:
	;
	v553 = v333
	goto L104
L91:
	;
	v546 = v488 & int32(255)
	v548 = int32(1)
	goto L90
L92:
	;
	goto L93
L93:
	;
	if base.Ui32(v488) <= base.Ui32(int32(-65)) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v496 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 2))))
	v497 = int32(8)
	v546 = (v496<<(uint(v497)%32) | int32(base.Ui32(v496)>>(uint(v497)%32))) & int32(16383)
	v548 = int32(2)
	goto L90
L95:
	;
	goto L96
L96:
	;
	if base.Ui32(v488) <= base.Ui32(int32(-33)) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487+int32(2))), 0, 1))))
	v510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 2))))
	v546 = v509 | (v510<<(uint(int32(16))%32)|v510)&int32(2096896)
	v548 = int32(3)
	goto L90
L98:
	;
	goto L99
L99:
	;
	if base.Ui32(v488) <= base.Ui32(int32(-17)) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
	v522 = v520 & int32(-241)
	v528 = int32(8)
	v546 = int32(base.Ui32((v520^base.I32_rotr(v522, int32(16)))&int32(-16711936))>>(uint(v528)%32)) ^ base.I32_rotr(v522, v528)
	v548 = int32(4)
	goto L90
L101:
	;
	goto L102
L102:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 1, 4)))
	v540 = int32(8)
	v546 = int32(base.Ui32((v534^base.I32_rotr(v534, int32(16)))&int32(-16711936))>>(uint(v540)%32)) ^ base.I32_rotr(v534, v540)
	v548 = int32(5)
	goto L90
L103:
	;
	v580 = v344 + int32(1)
	if v580 != v329 {
		v337 = v548 + v487
		v344 = v580
		goto L59
	} else {
		goto L108
	}
L104:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 60, 4)))
	if v561 == int32(0) {
		goto L103
	} else {
		goto L106
	}
L105:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561+int32(40))), 0, 4)))
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568+v546*int32(12))), 0, 4)))
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(base.Ui32(v573)>>(uint(int32(10))%32)) & int32(1023)
	goto L57
L106:
	;
	v564 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 8)))
	if v564 != base.I64_extend_i32_u(v483)|v422 {
		v553 = v561
		goto L104
	} else {
		goto L107
	}
L107:
	;
	goto L105
L108:
	;
	goto L60
L109:
	;
	if v624 != 0 {
		goto L157
	} else {
		goto L158
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4))) = v695
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4))) = int32(0)
	v699 = v626 + v694
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4)))
	if v700 != int32(-16385) {
		goto L124
	} else {
		goto L125
	}
L111:
	;
	v694 = int32(1)
	v695 = v635 & int32(255)
	goto L110
L112:
	;
	goto L113
L113:
	;
	if base.Ui32(v635) <= base.Ui32(int32(-65)) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v644 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 2))))
	v645 = int32(8)
	v694 = int32(2)
	v695 = (v644<<(uint(v645)%32) | int32(base.Ui32(v644)>>(uint(v645)%32))) & int32(16383)
	goto L110
L115:
	;
	goto L116
L116:
	;
	if base.Ui32(v635) <= base.Ui32(int32(-33)) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v657 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626+int32(2))), 0, 1))))
	v658 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 2))))
	v694 = int32(3)
	v695 = v657 | (v658<<(uint(int32(16))%32)|v658)&int32(2096896)
	goto L110
L118:
	;
	goto L119
L119:
	;
	if base.Ui32(v635) <= base.Ui32(int32(-17)) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 4)))
	v670 = v668 & int32(-241)
	v676 = int32(8)
	v694 = int32(4)
	v695 = int32(base.Ui32((v668^base.I32_rotr(v670, int32(16)))&int32(-16711936))>>(uint(v676)%32)) ^ base.I32_rotr(v670, v676)
	goto L110
L121:
	;
	goto L122
L122:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 1, 4)))
	v688 = int32(8)
	v694 = int32(5)
	v695 = int32(base.Ui32((v682^base.I32_rotr(v682, int32(16)))&int32(-16711936))>>(uint(v688)%32)) ^ base.I32_rotr(v682, v688)
	goto L110
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4))) = v699
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4)))
	if base.Ui32(int32(-16385)) <= base.Ui32(v842) {
		goto L154
	} else {
		goto L155
	}
L124:
	;
	if v700 != int32(-1) {
		goto L123
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v707 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))))
	if int32(0) <= v707 {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4))) = int32(0)
	v856 = v699
	goto L109
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4))) = v767
	v769 = v699 + v766
	v770 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 1))))
	if int32(0) <= v770 {
		goto L142
	} else {
		goto L143
	}
L129:
	;
	v766 = int32(1)
	v767 = v707 & int32(255)
	goto L128
L130:
	;
	goto L131
L131:
	;
	if base.Ui32(v707) <= base.Ui32(int32(-65)) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v716 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 2))))
	v717 = int32(8)
	v766 = int32(2)
	v767 = (v716<<(uint(v717)%32) | int32(base.Ui32(v716)>>(uint(v717)%32))) & int32(16383)
	goto L128
L133:
	;
	goto L134
L134:
	;
	if base.Ui32(v707) <= base.Ui32(int32(-33)) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699+int32(2))), 0, 1))))
	v730 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 2))))
	v766 = int32(3)
	v767 = v729 | (v730<<(uint(int32(16))%32)|v730)&int32(2096896)
	goto L128
L136:
	;
	goto L137
L137:
	;
	if base.Ui32(v707) <= base.Ui32(int32(-17)) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 4)))
	v742 = v740 & int32(-241)
	v748 = int32(8)
	v766 = int32(4)
	v767 = int32(base.Ui32((v740^base.I32_rotr(v742, int32(16)))&int32(-16711936))>>(uint(v748)%32)) ^ base.I32_rotr(v742, v748)
	goto L128
L139:
	;
	goto L140
L140:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 1, 4)))
	v760 = int32(8)
	v766 = int32(5)
	v767 = int32(base.Ui32((v754^base.I32_rotr(v754, int32(16)))&int32(-16711936))>>(uint(v760)%32)) ^ base.I32_rotr(v754, v760)
	goto L128
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4))) = v830
	v832 = v769 + v829
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4))) = v832
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4))) = v834 - int32(16385)
	v856 = v832 + v834&int32(-12289)
	goto L109
L142:
	;
	v829 = int32(1)
	v830 = v770 & int32(255)
	goto L141
L143:
	;
	goto L144
L144:
	;
	if base.Ui32(v770) <= base.Ui32(int32(-65)) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v779 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 2))))
	v780 = int32(8)
	v829 = int32(2)
	v830 = (v779<<(uint(v780)%32) | int32(base.Ui32(v779)>>(uint(v780)%32))) & int32(16383)
	goto L141
L146:
	;
	goto L147
L147:
	;
	if base.Ui32(v770) <= base.Ui32(int32(-33)) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769+int32(2))), 0, 1))))
	v793 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 2))))
	v829 = int32(3)
	v830 = v792 | (v793<<(uint(int32(16))%32)|v793)&int32(2096896)
	goto L141
L149:
	;
	goto L150
L150:
	;
	if base.Ui32(v770) <= base.Ui32(int32(-17)) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 4)))
	v805 = v803 & int32(-241)
	v811 = int32(8)
	v829 = int32(4)
	v830 = int32(base.Ui32((v803^base.I32_rotr(v805, int32(16)))&int32(-16711936))>>(uint(v811)%32)) ^ base.I32_rotr(v805, v811)
	goto L141
L152:
	;
	goto L153
L153:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 1, 4)))
	v823 = int32(8)
	v829 = int32(5)
	v830 = int32(base.Ui32((v817^base.I32_rotr(v817, int32(16)))&int32(-16711936))>>(uint(v823)%32)) ^ base.I32_rotr(v817, v823)
	goto L141
L154:
	;
	v856 = v699 + (v842+int32(16385))&int32(-12289)
	goto L109
L155:
	;
	goto L156
L156:
	;
	v856 = v699 + v842
	goto L109
L157:
	;
	if v856 != l4+(v141<<(uint(v144)%32)|int32(base.Ui32(v141)>>(uint(v144)%32)))&int32(65535) {
		v157 = v623
		v164 = v856
		goto L19
	} else {
		goto L165
	}
L158:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v857 == int32(-1) {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(12))), 0, 4)))
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v864 = v861 + v857<<(uint(int32(5))%32)
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 24, 4)))
	v872 = v860 + int32(base.Ui32(v865)>>(uint(int32(10))%32))&int32(1023)*int32(20)
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 16, 4)))
	if v873&int32(255) == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	v880 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 4, 1))))
	v881 = v880 | v873
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 16, 4))) = v881
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 12, 4))) = v883
	v887 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 5, 2))))
	v890 = v881&int32(-16776961) | v887<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 16, 4))) = v890
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 4, 4)))
	v897 = v890&int32(-117440513) | v894&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 16, 4))) = v897
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 0, 4))) = v879
	v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 4, 1))))
	v903 = v901 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 4, 1))) = uint8(v903)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 8, 4))) = v878
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 16, 4))) = v897&int32(-939524097) | v899&int32(939524096)
	goto L162
L161:
	;
	goto L162
L162:
	;
	if l3 == int32(0) {
		goto L157
	} else {
		goto L163
	}
L163:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(12))), 0, 4)))
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 24, 4)))
	v928 = v920 + int32(base.Ui32(v921)>>(uint(int32(10))%32))&int32(1023)*int32(20)
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4)))
	if v929&int32(255) != 0 {
		goto L157
	} else {
		goto L164
	}
L164:
	;
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	v934 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 4, 1))))
	v935 = v934 | v929
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4))) = v935
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 12, 4))) = v937
	v941 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 5, 2))))
	v944 = v935&int32(-16776961) | v941<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4))) = v944
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 4, 4)))
	v951 = v944&int32(-117440513) | v948&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4))) = v951
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 0, 4))) = v933
	v955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 4, 1))))
	v957 = v955 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 4, 1))) = uint8(v957)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 8, 4))) = v932
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4))) = v951&int32(-939524097) | v953&int32(939524096)
	goto L157
L165:
	;
	goto L20
}
