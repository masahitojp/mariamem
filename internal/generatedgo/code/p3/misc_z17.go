package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z17dict_table_lookup25st_mysql_const_lex_stringS_PP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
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
	var v78 int32
	_ = v78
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
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v145 int32
	_ = v145
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		m.ExcPending = 0
		m.G0 = v16
		F__ZSt9terminatev(m)
		mBase = m.M
		v145 = m.ExcPending
		if v145 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v29 = (v20 + v21) * v27
		v31 = v29 + int32(2)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(24))), 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4)))
		v42 = (v29 + int32(9)) & int32(-8)
		v43 = v38 + v42
		if base.Ui32(v35) < base.Ui32(v43) {
			v46 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l3, v31)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				m.ExcPending = 0
				m.G0 = v16
				F__ZSt9terminatev(m)
				mBase = m.M
				v145 = m.ExcPending
				if v145 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v46 == int32(0) {
					v64 = int32(0)
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(36))), 0, 4)))
					v54 = v46
					v55 = v52
					v56 = v52 + v42
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(36))), 0, 4))) = v56
					v64 = v54 + v55
				}
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
				if v66 != 0 {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4)))
					v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), v19, v21, v64, v29)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						m.ExcPending = 0
						m.G0 = v16
						F__ZSt9terminatev(m)
						mBase = m.M
						v145 = m.ExcPending
						if v145 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v73 = v71 + v64
						v74 = int32(47)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v74)
						v78 = v73 + int32(1)
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4)))
						v83 = m.T0[v82].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), v18, v20, v78, v29-v71)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v86 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v78)), 0, 1))) = uint8(v86)
							v107 = v83 + v71 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v107
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = v64
							v113 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v14+int32(-8), int32(0))
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								m.ExcPending = 0
								m.G0 = v16
								F__ZSt9terminatev(m)
								mBase = m.M
								v145 = m.ExcPending
								if v145 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v113
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
								if v117 != int32(2) {
									m.G0 = v16 - int32(-64)
									return v64
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-48))), 0, 4))) = v18
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v20
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(47)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v19
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v21
									v129 = F_my_snprintf(m, v64, v31, int32(8505069), v16)
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										m.ExcPending = 0
										m.G0 = v16
										F__ZSt9terminatev(m)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v16 - int32(-64)
										return v64
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-16))), 0, 4))) = v18
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v20
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = int32(47)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v21
					v102 = F_my_snprintf(m, v64, v31, int32(8505069), v14+int32(-32))
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						m.ExcPending = 0
						m.G0 = v16
						F__ZSt9terminatev(m)
						mBase = m.M
						v145 = m.ExcPending
						if v145 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v107 = v102
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v107
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = v64
						v113 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v14+int32(-8), int32(0))
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v113
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
							if v117 != int32(2) {
								m.G0 = v16 - int32(-64)
								return v64
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-48))), 0, 4))) = v18
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v20
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(47)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v19
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v21
								v129 = F_my_snprintf(m, v64, v31, int32(8505069), v16)
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									m.ExcPending = 0
									m.G0 = v16
									F__ZSt9terminatev(m)
									mBase = m.M
									v145 = m.ExcPending
									if v145 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v16 - int32(-64)
									return v64
								}
							}
						}
					}
				}
			}
		} else {
			v54 = v32
			v55 = v38
			v56 = v43
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(36))), 0, 4))) = v56
			v64 = v54 + v55
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
			if v66 != 0 {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4)))
				v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), v19, v21, v64, v29)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					m.ExcPending = 0
					m.G0 = v16
					F__ZSt9terminatev(m)
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v73 = v71 + v64
					v74 = int32(47)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v74)
					v78 = v73 + int32(1)
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4)))
					v83 = m.T0[v82].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), v18, v20, v78, v29-v71)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						m.ExcPending = 0
						m.G0 = v16
						F__ZSt9terminatev(m)
						mBase = m.M
						v145 = m.ExcPending
						if v145 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v86 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v78)), 0, 1))) = uint8(v86)
						v107 = v83 + v71 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v107
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = v64
						v113 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v14+int32(-8), int32(0))
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v113
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
							if v117 != int32(2) {
								m.G0 = v16 - int32(-64)
								return v64
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-48))), 0, 4))) = v18
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v20
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(47)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v19
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v21
								v129 = F_my_snprintf(m, v64, v31, int32(8505069), v16)
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									m.ExcPending = 0
									m.G0 = v16
									F__ZSt9terminatev(m)
									mBase = m.M
									v145 = m.ExcPending
									if v145 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v16 - int32(-64)
									return v64
								}
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-16))), 0, 4))) = v18
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = int32(47)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v21
				v102 = F_my_snprintf(m, v64, v31, int32(8505069), v14+int32(-32))
				mBase = m.M
				v103 = m.ExcPending
				if v103 != 0 {
					m.ExcPending = 0
					m.G0 = v16
					F__ZSt9terminatev(m)
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v107 = v102
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v107
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = v64
					v113 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v14+int32(-8), int32(0))
					mBase = m.M
					v114 = m.ExcPending
					if v114 != 0 {
						m.ExcPending = 0
						m.G0 = v16
						F__ZSt9terminatev(m)
						mBase = m.M
						v145 = m.ExcPending
						if v145 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v113
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
						if v117 != int32(2) {
							m.G0 = v16 - int32(-64)
							return v64
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-48))), 0, 4))) = v18
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v20
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(47)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v19
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v21
							v129 = F_my_snprintf(m, v64, v31, int32(8505069), v16)
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
								m.ExcPending = 0
								m.G0 = v16
								F__ZSt9terminatev(m)
								mBase = m.M
								v145 = m.ExcPending
								if v145 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v16 - int32(-64)
								return v64
							}
						}
					}
				}
			}
		}
	}
}
func F__Z17fts_update_doc_idP12dict_table_tP11upd_field_tPy(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v143 int64
	_ = v143
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if v9 != int64(0) {
		v35 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(8)
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v43
	v46 = int32(20)
	v48 = v38 + v40*v46
	v49 = int32(1023)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4)))
	v55 = int32(base.Ui32(v51)>>(uint(v46)%32)) & v49
	if v55 != 0 {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 8)))
	if v14 == int64(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	F__Z15fts_init_doc_idPK12dict_table_t(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if v22&int32(128) == int32(0) {
		v35 = int64(0)
		goto L1
	} else {
		goto L8
	}
L6:
	;
	return int64(0)
L7:
	;
	goto L5
L8:
	;
	v28 = v13 + int32(84)
	v29 = F___pthread_mutex_lock(m, v28)
	mBase = m.M
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 8))) = v30 + int64(1)
	v34 = F___pthread_mutex_unlock(m, v28)
	mBase = m.M
	v35 = v30
	goto L1
L9:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4)))
	v57 = v56
	v61 = v43
	goto L13
L10:
	;
	v92 = v49
	goto L11
L11:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v92)
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 1))))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v98 = v94 | v95&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v98
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v100
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 5, 2))))
	v107 = v98&int32(-16776961) | v104<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v107
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	v114 = v107&int32(-117440513) | v111&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v114
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v114&int32(-939524097) | v118&int32(939524096)
	if v35 == int64(0) {
		goto L20
	} else {
		goto L21
	}
L12:
	;
	v92 = v81 & int32(1023)
	goto L11
L13:
	;
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(8))), 0, 2))))
	if v67&int32(4095) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v81 = int32(-1)
	goto L12
L15:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v72 == v48 {
		v81 = v61
		goto L12
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v77 = v61 + int32(1)
	if v55 != v77 {
		v57 = v57 + int32(12)
		v61 = v77
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	goto L14
L20:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8787893), int32(8702712), int32(4902))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L6
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v130 = int64(56)
	v132 = int64(65280)
	v134 = int64(40)
	v137 = int64(16711680)
	v139 = int64(24)
	v141 = int64(4278190080)
	v143 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v35<<(uint(v130)%64) | v35&v132<<(uint(v134)%64) | (v35&v137<<(uint(v139)%64) | v35&v141<<(uint(v143)%64)) | (int64(base.Ui64(v35)>>(uint(v143)%64))&v141 | int64(base.Ui64(v35)>>(uint(v139)%64))&v137 | (int64(base.Ui64(v35)>>(uint(v134)%64))&v132 | int64(base.Ui64(v35)>>(uint(v130)%64))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = l2
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v169 = v167 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v169)
	return v35
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z17mysql_open_cursorP3THDP13select_resultPP18Server_side_cursor(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v62 int32
	_ = v62
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v87 int32
	_ = v87
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v112 int32
	_ = v112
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
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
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
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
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
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int64
	_ = v301
	var v302 int64
	_ = v302
	var v310 int64
	_ = v310
	var v312 int64
	_ = v312
	var v313 int64
	_ = v313
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v353, v353__h uint64
	_, _ = v353, v353__h
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384, v384__h uint64
	_, _ = v384, v384__h
	var v388, v388__h uint64
	_, _ = v388, v388__h
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int64
	_ = v414
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v18
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v20
	goto L1
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v24 = F_alloc_root(m, v22, int32(192))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v24 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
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
	m.G0 = v15 - int32(-64)
	return v423
L8:
	;
	v423 = int32(1)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 1))) = uint8(v37)
	v39 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 156, 4))) = v37
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 148, 1))) = uint8(v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 140, 4))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 8))) = v39
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 60, 8))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 159, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16843020)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4))) = v24 + int32(52)
	v62 = v24 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 72, 4))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 64, 8))) = v39
	v67, v67__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v62, int32(80), v67, v67__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 104, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 113, 2))) = uint16(v37)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 109, 2))) = uint16(v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4))) = int32(8642672)
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 8))) = int64(0)
	v84, v84__h = 0x0, 0x1ffffffff
	base.Simd_p_v128_store(m, v24, int32(28), v84, v84__h)
	goto L12
L12:
	;
	v87 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 72, 4))) = v87
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 64, 8))) = int64(0)
	v91, v91__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v62, int32(80), v91, v91__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 104, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 113, 2))) = uint16(v87)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 109, 2))) = uint16(v87)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4))) = int32(8642672)
	goto L15
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 180, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16785288)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2392, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2392, 4))) = v24
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L5
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	if v116 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4828, 4)))
	v119 = int32(8742425)
	goto L24
L18:
	;
	goto L19
L19:
	;
	v282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))) = uint8(v282)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10180, 4))) = v282
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10132, 4))) = v282
	v290 = F__Z21mysql_execute_commandP3THDb(m, l0)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L5
	} else {
		goto L63
	}
L20:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v272 = l0 + int32(5216)
	v273 = F___pthread_mutex_lock(m, v272)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v268
	v277 = F___pthread_mutex_unlock(m, v272)
	mBase = m.M
	goto L19
L21:
	;
	v193 = int32(8735884)
	goto L45
L22:
	;
	if v163-v165 != 0 {
		v192 = v118
		goto L21
	} else {
		goto L39
	}
L24:
	;
	goto L25
L25:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v126 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v163 = F_tolower(m, v161)
	mBase = m.M
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v165 = F_tolower(m, v164)
	mBase = m.M
	goto L22
L27:
	;
	v131 = v118 + int32(1)
	v132 = v119
	v133 = int32(2)
	v134 = v126
	goto L30
L28:
	;
	v153 = v119
	goto L29
L29:
	;
	v159 = v153
	v161 = int32(0)
	goto L26
L30:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	if v136 == int32(0) {
		v159 = v132
		v161 = v134
		goto L26
	} else {
		goto L32
	}
L31:
	;
	v153 = v148
	goto L29
L32:
	;
	if v133 == int32(0) {
		v159 = v132
		v161 = v134
		goto L26
	} else {
		goto L33
	}
L33:
	;
	if v134 != v136 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v142 = F_tolower(m, v134)
	mBase = m.M
	v143 = F_tolower(m, v136)
	mBase = m.M
	if v142 != v143 {
		v159 = v132
		v161 = v134
		goto L26
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v145 = int32(1)
	v148 = v132 + v145
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	if v149 != 0 {
		v131 = v131 + v145
		v132 = v148
		v133 = v133 - v145
		v134 = v149
		goto L30
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	goto L31
L39:
	;
	v173 = m.G1
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+int32(372))), 0, 4)))
	goto L40
L40:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 2484, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 40, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4828, 4)))
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 3, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+v180)), 1, 1))))
	if v182&int32(8) == int32(0) {
		v192 = v179
		goto L21
	} else {
		goto L41
	}
L41:
	;
	v187 = int32(4)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4832, 4)))
	v268 = v179 + v187
	v269 = v189 - v187
	goto L20
L42:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4832, 4)))
	v268 = v266
	v269 = v267
	goto L20
L43:
	;
	if v237-v239 != 0 {
		v266 = v192
		goto L42
	} else {
		goto L60
	}
L45:
	;
	goto L46
L46:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	if v200 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v237 = F_tolower(m, v235)
	mBase = m.M
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	v239 = F_tolower(m, v238)
	mBase = m.M
	goto L43
L48:
	;
	v201 = int32(1)
	v205 = v192 + v201
	v206 = v193
	v207 = v201
	v208 = v200
	goto L51
L49:
	;
	v227 = v193
	goto L50
L50:
	;
	v233 = v227
	v235 = int32(0)
	goto L47
L51:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	if v210 == int32(0) {
		v233 = v206
		v235 = v208
		goto L47
	} else {
		goto L53
	}
L52:
	;
	v227 = v222
	goto L50
L53:
	;
	if v207 == int32(0) {
		v233 = v206
		v235 = v208
		goto L47
	} else {
		goto L54
	}
L54:
	;
	if v208 != v210 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v216 = F_tolower(m, v208)
	mBase = m.M
	v217 = F_tolower(m, v210)
	mBase = m.M
	if v216 != v217 {
		v233 = v206
		v235 = v208
		goto L47
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v219 = int32(1)
	v222 = v206 + v219
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if v223 != 0 {
		v205 = v205 + v219
		v206 = v222
		v207 = v207 - v219
		v208 = v223
		goto L51
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	goto L52
L60:
	;
	v247 = m.G1
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+int32(372))), 0, 4)))
	goto L61
L61:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 2484, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 40, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4828, 4)))
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 2, 1))))
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+v254)), 1, 1))))
	if v256&int32(8) == int32(0) {
		v266 = v253
		goto L42
	} else {
		goto L62
	}
L62:
	;
	v261 = int32(3)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4832, 4)))
	v268 = v253 + v261
	v269 = v263 - v261
	goto L20
L63:
	;
	v295 = m.G0
	v296 = int32(16)
	v297 = v295 - v296
	m.G0 = v297
	v300 = F___clock_gettime(m, int32(1), v297)
	mBase = m.M
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8)))
	v302 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4))))
	m.G0 = v297 + v296
	goto L64
L64:
	;
	v310 = base.I64_div_u_s(v302+v301*int64(1000000000), int64(1000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7464, 8))) = v310
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1840, 8)))
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7456, 8)))
	if base.Ui64(v312+v313) <= base.Ui64(v310) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v316 | int32(2048)
	goto L67
L66:
	;
	goto L67
L67:
	;
	v321 = l0 - int32(-64)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v323 = F__ZN3LEX25restore_set_statement_varEv(m, v322)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L5
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10180, 4))) = v284
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10132, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2392, 4))) = v112
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4)))
	if v290 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v410 = l0 + int32(5216)
	v411 = F___pthread_mutex_lock(m, v410)
	mBase = m.M
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 8, 4))) = v412
	v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 8))) = v414
	v416 = F___pthread_mutex_unlock(m, v410)
	mBase = m.M
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 8, 4)))
	m.T0[v418].(func(*base.Module, int32))(m, v24)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L5
	} else {
		goto L98
	}
L70:
	;
	if v328 == int32(0) {
		v408 = v290
		goto L69
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	if v328 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L73:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 44, 4)))
	m.T0[v332].(func(*base.Module, int32))(m, v24)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L5
	} else {
		goto L74
	}
L74:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 4)))
	if v335 == int32(0) {
		v408 = v290
		goto L69
	} else {
		goto L75
	}
L75:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 16, 4)))
	v340 = m.T0[v339].(func(*base.Module, int32) int32)(m, v335)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L5
	} else {
		goto L76
	}
L76:
	;
	if v340 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 28, 4)))
	m.T0[v343].(func(*base.Module, int32))(m, v335)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L5
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v346
	base.Simd_p_fx577(m, v335, v15)
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 8, 4)))
	m.T0[v357].(func(*base.Module, int32))(m, v335)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L5
	} else {
		goto L81
	}
L80:
	;
	goto L79
L81:
	;
	F_free_root(m, v13+int32(-40), int32(0))
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L5
	} else {
		goto L82
	}
L82:
	;
	v408 = v290
	goto L69
L83:
	;
	v408 = int32(0)
	goto L69
L84:
	;
	goto L85
L85:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 20, 4)))
	v371 = m.T0[v370].(func(*base.Module, int32, int32, int32) int32)(m, v328, l1, int32(0))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L5
	} else {
		goto L86
	}
L86:
	;
	if v371 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 16, 4)))
	v375 = m.T0[v374].(func(*base.Module, int32) int32)(m, v328)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L5
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v328
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
	v405 = m.T0[v404].(func(*base.Module, int32, int32) int32)(m, v401, int32(1))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L5
	} else {
		goto L97
	}
L90:
	;
	if v375 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 28, 4)))
	m.T0[v378].(func(*base.Module, int32))(m, v328)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L5
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v381
	base.Simd_p_fx577(m, v328, v15)
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 8, 4)))
	m.T0[v392].(func(*base.Module, int32))(m, v328)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L5
	} else {
		goto L95
	}
L94:
	;
	goto L93
L95:
	;
	F_free_root(m, v13+int32(-40), int32(0))
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L5
	} else {
		goto L96
	}
L96:
	;
	v408 = v371
	goto L69
L97:
	;
	v408 = v405
	goto L69
L98:
	;
	v423 = v408
	goto L7
}
func F__Z17page_rec_next_getILb0EEPKhS1_S1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(2))), 0, 2))))
	v6 = int32(8)
	v12 = (v5<<(uint(v6)%32) | int32(base.Ui32(v5)>>(uint(v6)%32))) & int32(65535)
	if base.Ui32(v12) < base.Ui32(int32(116)) {
		return int32(0)
	} else {
		v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 2))))
		v22 = int32(8)
		if base.Ui32(v12) <= base.Ui32((v21<<(uint(v22)%32)|int32(base.Ui32(v21)>>(uint(v22)%32)))&int32(65535)) {
			v30 = l0 + v12
		} else {
			v30 = int32(0)
		}
		return v30
	}
}
func F__Z17rec_print_mbr_recP8_IO_FILEPKhPKt(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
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
	var v78 int32
	_ = v78
	var v79 float64
	_ = v79
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 float64
	_ = v93
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 float64
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v118 float64
	_ = v118
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v263 int32
	_ = v263
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 float64
	_ = v356
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 float64
	_ = v370
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 float64
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v395 float64
	_ = v395
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v448 int32
	_ = v448
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	v4 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(192)
	m.G0 = v17
	v19 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	if v19 < v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(192)
	return
L2:
	;
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v223 = l1 - int32(4)
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 2))))
	v226 = l1 - int32(6)
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 4))) = v227 & int32(240)
	if v224&int32(256) != 0 {
		goto L57
	} else {
		goto L58
	}
L5:
	;
	v33 = v4
	goto L8
L6:
	;
	goto L7
L7:
	;
	v202 = l1 - int32(5)
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	if v203&int32(32) != 0 {
		goto L48
	} else {
		goto L49
	}
L8:
	;
	if v33 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4)+v33<<(uint(int32(1))%32))), 0, 2))))
	v48 = v45 & int32(16383)
	goto L12
L11:
	;
	v48 = int32(0)
	goto L12
L12:
	;
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6)+v33<<(uint(int32(1))%32))), 0, 2))))
	v54 = v52 & int32(49152)
	if v54 == int32(32768) {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	F_fputc(m, int32(59), l0)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L25
	} else {
		goto L46
	}
L14:
	;
	v164 = F_fwrite(m, int32(8759963), int32(9), int32(1), l0)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L25
	} else {
		goto L45
	}
L15:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, v151, int32(30))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L25
	} else {
		goto L43
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 4))) = v33
	v147 = F_fprintf(m, l0, int32(8808281), v17+int32(176))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L25
	} else {
		goto L42
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 160, 4))) = v33
	v135 = F_fprintf(m, l0, int32(8808281), v17+int32(160))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L25
	} else {
		goto L38
	}
L18:
	;
	v79 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8)))
	if v77 != int32(8) {
		goto L30
	} else {
		goto L31
	}
L19:
	;
	v70 = l1 + v48
	if v33 != 0 {
		goto L16
	} else {
		goto L28
	}
L20:
	;
	v63 = int32(-1)
	goto L22
L21:
	;
	if v54 == int32(49152) {
		goto L19
	} else {
		goto L23
	}
L22:
	;
	v64 = l1 + v48
	if v33 != 0 {
		goto L17
	} else {
		goto L24
	}
L23:
	;
	v63 = v52&int32(16383) - v48
	goto L22
L24:
	;
	v68 = F_fwrite(m, int32(8809014), int32(5), int32(1), l0)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return
L26:
	;
	if v63 != 0 {
		v77 = v63
		v78 = v64
		goto L18
	} else {
		goto L27
	}
L27:
	;
	goto L13
L28:
	;
	v74 = F_fwrite(m, int32(8809014), int32(5), int32(1), l0)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v77 = int32(-2)
	v78 = v70
	goto L18
L30:
	;
	v82 = int32(8)
	v89 = v77 - v82
	v90 = v78 + v82
	v93 = v79
	goto L33
L31:
	;
	v118 = v79
	goto L32
L32:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 8))) = v118
	v129 = F_fprintf(m, l0, int32(8609295), v17+int32(112))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L25
	} else {
		goto L37
	}
L33:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 8))) = v93
	v104 = F_fprintf(m, l0, int32(8864462), v17+int32(128))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L25
	} else {
		goto L35
	}
L34:
	;
	v118 = v106
	goto L32
L35:
	;
	v106 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
	v107 = int32(8)
	v110 = v89 - v107
	if v110 != 0 {
		v89 = v110
		v90 = v90 + v107
		v93 = v106
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	goto L13
L38:
	;
	if v63 == int32(-1) {
		goto L14
	} else {
		goto L39
	}
L39:
	;
	if base.Ui32(int32(30)) < base.Ui32(v63) {
		v150 = v63
		v151 = v64
		goto L15
	} else {
		goto L40
	}
L40:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, v64, v63)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L25
	} else {
		goto L41
	}
L41:
	;
	goto L13
L42:
	;
	v150 = int32(-2)
	v151 = v70
	goto L15
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 4))) = v150
	v159 = F_fprintf(m, l0, int32(8872387), v17+int32(144))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L25
	} else {
		goto L44
	}
L44:
	;
	goto L13
L45:
	;
	goto L13
L46:
	;
	v184 = v33 + int32(1)
	v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v184) < base.Ui32(v185) {
		v33 = v184
		goto L8
	} else {
		goto L47
	}
L47:
	;
	goto L9
L48:
	;
	v209 = F_fwrite(m, int32(8673776), int32(8), int32(1), l0)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L25
	} else {
		goto L51
	}
L49:
	;
	v212 = v203
	goto L50
L50:
	;
	if v212&int32(16) != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	v212 = v211
	goto L50
L52:
	;
	v218 = F_fwrite(m, int32(8700078), int32(10), int32(1), l0)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L25
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v220 = F__Z12rec_validatePKhPKt(m, l1, l2)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L25
	} else {
		goto L56
	}
L55:
	;
	goto L54
L56:
	;
	goto L1
L57:
	;
	v235 = int32(1)
	goto L59
L58:
	;
	v235 = int32(2)
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4))) = v235
	v237 = int32(8)
	v245 = int32(base.Ui32((v224<<(uint(v237)%32)|int32(base.Ui32(v224)>>(uint(v237)%32)))&int32(2046)) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v245
	v250 = F_fprintf(m, l0, int32(8932410), v17+int32(96))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L25
	} else {
		goto L60
	}
L60:
	;
	if v224&int32(65031) != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v263 = int32(0)
	goto L64
L62:
	;
	goto L63
L63:
	;
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	if v533&int32(32) != 0 {
		goto L124
	} else {
		goto L125
	}
L64:
	;
	v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 2))))
	v274 = int32(8)
	if base.Ui32(v263) < base.Ui32(int32(base.Ui32((v273<<(uint(v274)%32)|int32(base.Ui32(v273)>>(uint(v274)%32)))&int32(2046))>>(uint(int32(1))%32))) {
		goto L69
	} else {
		goto L70
	}
L65:
	;
	goto L63
L66:
	;
	F_fputc(m, int32(59), l0)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L25
	} else {
		goto L121
	}
L67:
	;
	v438 = int32(1)
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(3))), 0, 1))))
	v441 = v439 & v438
	if v263 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v263
	v433 = F_fprintf(m, l0, int32(8808281), v17+int32(80))
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L25
	} else {
		goto L107
	}
L69:
	;
	if v273&int32(256) != 0 {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	goto L71
L71:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8884836), int32(8706121), int32(1070))
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L25
	} else {
		goto L106
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 4))) = v263
	v341 = F_fprintf(m, l0, int32(8808281), v17-int32(-64))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L25
	} else {
		goto L85
	}
L73:
	;
	if v263 != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	if v263 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L76:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v263-int32(6))), 0, 1))))
	v293 = v289 & int32(127)
	goto L78
L77:
	;
	v293 = int32(0)
	goto L78
L78:
	;
	v297 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v263-int32(7))), 0, 1))))
	if int32(0) <= v297 {
		v334 = v297
		v336 = v293
		goto L72
	} else {
		goto L79
	}
L79:
	;
	goto L68
L80:
	;
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+l1)), 0, 2))))
	v324 = int32(8)
	v329 = base.I32_extend16_s(v323<<(uint(v324)%32) | int32(base.Ui32(v323)>>(uint(v324)%32)))
	if v329 < int32(0) {
		goto L68
	} else {
		goto L84
	}
L81:
	;
	v320 = int32(0)
	v321 = int32(-8)
	goto L80
L82:
	;
	goto L83
L83:
	;
	v305 = v263 << (uint(int32(1)) % 32)
	v309 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v305-int32(6))), 0, 2))))
	v310 = int32(8)
	v320 = (v309<<(uint(v310)%32) | int32(base.Ui32(v309)>>(uint(v310)%32))) & int32(16383)
	v321 = int32(-8) - v305
	goto L80
L84:
	;
	v334 = v329 & int32(16383)
	v336 = v320
	goto L72
L85:
	;
	v343 = v334 - v336
	if v343 == int32(-1) {
		goto L67
	} else {
		goto L86
	}
L86:
	;
	v346 = l1 + v336
	if v263 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v352 = F_fwrite(m, int32(8809014), int32(5), int32(1), l0)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L25
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	if base.Ui32(v343) <= base.Ui32(int32(30)) {
		goto L100
	} else {
		goto L101
	}
L90:
	;
	if v343 == int32(0) {
		goto L66
	} else {
		goto L91
	}
L91:
	;
	v356 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 8)))
	if v343 != int32(8) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v366 = v336 + (l1 + int32(8))
	v369 = v336 - v334 + int32(8)
	v370 = v356
	goto L95
L93:
	;
	v395 = v356
	goto L94
L94:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = v395
	v406 = F_fprintf(m, l0, int32(8609295), v17+int32(16))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L25
	} else {
		goto L99
	}
L95:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 8))) = v370
	v381 = F_fprintf(m, l0, int32(8864462), v17+int32(32))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L25
	} else {
		goto L97
	}
L96:
	;
	v395 = v383
	goto L94
L97:
	;
	v383 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 8)))
	v384 = int32(8)
	v387 = v369 + v384
	if v387 != 0 {
		v366 = v366 + v384
		v369 = v387
		v370 = v383
		goto L95
	} else {
		goto L98
	}
L98:
	;
	goto L96
L99:
	;
	goto L66
L100:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, v346, v343)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L25
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, v346, int32(30))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L25
	} else {
		goto L104
	}
L103:
	;
	goto L66
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4))) = v343
	v419 = F_fprintf(m, l0, int32(8872387), v17+int32(48))
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L25
	} else {
		goto L105
	}
L105:
	;
	goto L66
L106:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L107:
	;
	goto L67
L108:
	;
	if v441 != 0 {
		goto L117
	} else {
		goto L118
	}
L109:
	;
	v468 = int32(0)
	v469 = v438
	goto L108
L110:
	;
	goto L111
L111:
	;
	if v441 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v468 = v465
	v469 = v263 + int32(1)
	goto L108
L113:
	;
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v263-int32(6))), 0, 1))))
	v465 = v448 & int32(127)
	goto L112
L114:
	;
	goto L115
L115:
	;
	v456 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v263<<(uint(int32(1))%32)-int32(6))), 0, 2))))
	v457 = int32(8)
	v465 = (v456<<(uint(v457)%32) | int32(base.Ui32(v456)>>(uint(v457)%32))) & int32(16383)
	goto L112
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v490 - v468
	v494 = F_fprintf(m, l0, int32(8917764), v17)
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L25
	} else {
		goto L120
	}
L117:
	;
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v469-int32(6))), 0, 1))))
	v490 = v473 & int32(127)
	goto L116
L118:
	;
	goto L119
L119:
	;
	v481 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v469<<(uint(int32(1))%32)-int32(6))), 0, 2))))
	v482 = int32(8)
	v490 = (v481<<(uint(v482)%32) | int32(base.Ui32(v481)>>(uint(v482)%32))) & int32(16383)
	goto L116
L120:
	;
	goto L66
L121:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L25
	} else {
		goto L122
	}
L122:
	;
	v517 = v263 + int32(1)
	if v517 != v245 {
		v263 = v517
		goto L64
	} else {
		goto L123
	}
L123:
	;
	goto L65
L124:
	;
	v539 = F_fwrite(m, int32(8673776), int32(8), int32(1), l0)
	mBase = m.M
	v540 = m.ExcPending
	if v540 != 0 {
		goto L25
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(5))), 0, 1))))
	if v543&int32(16) != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	goto L126
L128:
	;
	v549 = F_fwrite(m, int32(8700078), int32(10), int32(1), l0)
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L25
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v551 = F__ZL16rec_validate_oldPKh(m, l1)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L25
	} else {
		goto L132
	}
L131:
	;
	goto L130
L132:
	;
	goto L1
}
