package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z22create_func_dyncol_addP3THDP4ItemR4ListI21st_dyncall_create_defE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = F__ZL26create_func_dyncol_prepareP3THDPP21st_dyncall_create_defR4ListIS1_E(m, l0, v9+int32(12), l2)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 == int32(0) {
			v64 = v4
			m.G0 = v9 + int32(16)
			return v64
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v21 = F_alloc_root(m, v19, int32(8))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v21 == int32(0) {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(18586424)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v21
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v40
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v42 + int32(1)
				}
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v48 = F_alloc_root(m, v46, int32(152))
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v48 == int32(0) {
						v64 = v4
						m.G0 = v9 + int32(16)
						return v64
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						v59 = F__ZN23Item_func_dyncol_createC2EP3THDR4ListI4ItemEP21st_dyncall_create_def(m, v48, l0, v13, v58)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(16593740)
							v64 = v59
							m.G0 = v9 + int32(16)
							return v64
						}
					}
				}
			}
		}
	}
}
func F__Z22create_func_dyncol_getP3THDP4ItemS2_PK12Type_handlerRK21Lex_length_and_dec_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v127 int32
	_ = v127
	v9 = m.G0
	v11 = v9 - int32(688)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v15 = F_alloc_root(m, v13, int32(128))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		m.ExcPending = 0
		m.G0 = v11
		F__ZSt9terminatev(m)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v15 != 0 {
			v25 = F__ZN4ItemC2EP3THD(m, v15, l0)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 4))) = int32(0)
			v30 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 1))) = uint8(v30)
			v32 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 104, 8))) = v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 4))) = l1
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 120, 8))) = v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 4))) = v25 + int32(88)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 2))))
			v45 = v43 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 2))) = uint16(v45)
			v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 70, 2))))
			v49 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 2))) = uint16(v49)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(16595596)
			v53 = v48 | v47
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 70, 2))) = uint16(v53)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = l5
			v56 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = v56
			v59 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))))
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 5, 1))))
			if v60&int32(32) != 0 {
				v63 = int64(4294967296)
			} else {
				v63 = v59
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8))) = v63
			v67 = int32(1)
			v68 = int32(base.Ui32(v60)>>(uint(int32(4))%32)) & v67
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 57, 1))) = uint8(v68)
			v73 = int32(base.Ui32(v60)>>(uint(int32(3))%32)) & v67
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 1))) = uint8(v73)
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 528, 4)))
			v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, l0, v25, v11+int32(32))
			mBase = m.M
			v80 = m.ExcPending
			if v80 != 0 {
				return int32(0)
			} else {
				if v79 != 0 {
					v127 = v79
					m.G0 = v11 + int32(688)
					return v127
				} else {
					v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = base.I64_rotl(v81, int64(32))
					v91 = F_my_snprintf(m, v11+int32(560), int32(128), int32(8874301), v11+int32(16))
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
						v96 = v11 + int32(36)
						v98 = int32(512)
						base.MemoryFill(m, v96, int32(0), v98)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4))) = v94
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 4))) = v91
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(16060348)
						v105 = v11 + int32(560)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 4))) = v105
						v110 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v96, v98, v105, v91, v94)
						mBase = m.M
						v111 = m.ExcPending
						if v111 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v96
							F_my_error(m, int32(4162), int32(0), v11)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
								return int32(0)
							} else {
								v127 = int32(0)
								m.G0 = v11 + int32(688)
								return v127
							}
						}
					}
				}
			}
		} else {
			v127 = int32(0)
			m.G0 = v11 + int32(688)
			return v127
		}
	}
}
func F__Z22fill_show_analyze_jsonP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = int32(1)
	v6 = F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb(m, l0, l1, v4, v4)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__Z22ha_finalize_handlertonPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v4 == int32(0) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 84, 4)))
		v11 = v9 << (uint(int32(2)) % 32)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27460560, 4)))
		if v4 == v12 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(27460560))), 0, 4))) = int32(0)
		} else {
		}
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 120, 4)))
		if v18 != 0 {
			v20 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, v4, int32(0))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
				if v25 != 0 {
					v27 = m.T0[v25].(func(*base.Module, int32) int32)(m, int32(0))
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						v30 = v27
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 88, 4)))
						F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v31)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 92, 4)))
							F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v34)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4)))
								F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v37)
								mBase = m.M
								v39 = m.ExcPending
								if v39 != 0 {
									return int32(0)
								} else {
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 284, 4)))
									if v40 == int32(3286) {
										v46 = base.AtomicRmwAdd32(m, int32(0), int32(27461076), int32(-1))
									} else {
									}
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 280, 4)))
									if v47 == int32(0) {
									} else {
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 100, 4)))
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
										if v51 == int32(0) {
										} else {
											v57 = base.AtomicRmwAdd32(m, int32(0), int32(27461080), int32(-1))
										}
									}
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 276, 4)))
									if v58 != 0 {
										v62 = base.AtomicRmwAdd32(m, int32(0), int32(27461084), int32(-1))
									} else {
									}
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
									if v63 != int32(-1) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63<<(uint(int32(2))%32))), 27460256, 4))) = int32(0)
									} else {
									}
									F_my_free(m, v4)
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										return int32(0)
									} else {
										return v30
									}
								}
							}
						}
					}
				} else {
					v30 = int32(0)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 88, 4)))
					F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v31)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 92, 4)))
						F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v34)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4)))
							F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v37)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 284, 4)))
								if v40 == int32(3286) {
									v46 = base.AtomicRmwAdd32(m, int32(0), int32(27461076), int32(-1))
								} else {
								}
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 280, 4)))
								if v47 == int32(0) {
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 100, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
									if v51 == int32(0) {
									} else {
										v57 = base.AtomicRmwAdd32(m, int32(0), int32(27461080), int32(-1))
									}
								}
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 276, 4)))
								if v58 != 0 {
									v62 = base.AtomicRmwAdd32(m, int32(0), int32(27461084), int32(-1))
								} else {
								}
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
								if v63 != int32(-1) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63<<(uint(int32(2))%32))), 27460256, 4))) = int32(0)
								} else {
								}
								F_my_free(m, v4)
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									return int32(0)
								} else {
									return v30
								}
							}
						}
					}
				}
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
			if v25 != 0 {
				v27 = m.T0[v25].(func(*base.Module, int32) int32)(m, int32(0))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v30 = v27
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 88, 4)))
					F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v31)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 92, 4)))
						F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v34)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4)))
							F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v37)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 284, 4)))
								if v40 == int32(3286) {
									v46 = base.AtomicRmwAdd32(m, int32(0), int32(27461076), int32(-1))
								} else {
								}
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 280, 4)))
								if v47 == int32(0) {
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 100, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
									if v51 == int32(0) {
									} else {
										v57 = base.AtomicRmwAdd32(m, int32(0), int32(27461080), int32(-1))
									}
								}
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 276, 4)))
								if v58 != 0 {
									v62 = base.AtomicRmwAdd32(m, int32(0), int32(27461084), int32(-1))
								} else {
								}
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
								if v63 != int32(-1) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63<<(uint(int32(2))%32))), 27460256, 4))) = int32(0)
								} else {
								}
								F_my_free(m, v4)
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									return int32(0)
								} else {
									return v30
								}
							}
						}
					}
				}
			} else {
				v30 = int32(0)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 88, 4)))
				F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 92, 4)))
					F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v34)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4)))
						F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m, v37)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 284, 4)))
							if v40 == int32(3286) {
								v46 = base.AtomicRmwAdd32(m, int32(0), int32(27461076), int32(-1))
							} else {
							}
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 280, 4)))
							if v47 == int32(0) {
							} else {
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 100, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
								if v51 == int32(0) {
								} else {
									v57 = base.AtomicRmwAdd32(m, int32(0), int32(27461080), int32(-1))
								}
							}
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 276, 4)))
							if v58 != 0 {
								v62 = base.AtomicRmwAdd32(m, int32(0), int32(27461084), int32(-1))
							} else {
							}
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
							if v63 != int32(-1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63<<(uint(int32(2))%32))), 27460256, 4))) = int32(0)
							} else {
							}
							F_my_free(m, v4)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								return v30
							}
						}
					}
				}
			}
		}
	}
}
func F__Z22ibb_savepoint_rollbackP3THDPPvS2_S2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v5 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8568292), int32(8704550), int32(3215))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L26
	} else {
		goto L29
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8568340), int32(8704550), int32(3238))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L26
	} else {
		goto L28
	}
L3:
	;
	if l2 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8519403), int32(8704550), int32(3250))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L26
	} else {
		goto L27
	}
L6:
	;
	if l3 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 44, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 60, 4)))
	if base.Ui32(v10) < base.Ui32(v9) {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 56, 4))) = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v15 = v13 << (uint(int32(5)) % 32)
	if v15 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	base.MemoryCopy(m, v5+int32(72), v8+int32(16), v15)
	goto L6
L10:
	;
	return
L11:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 60, 4)))
	if base.Ui32(v29) < base.Ui32(v28) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 56, 4))) = v28
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v34 = v32 << (uint(int32(5)) % 32)
	if v34 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	base.MemoryCopy(m, v5+int32(72), v27+int32(16), v34)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 48, 4)))
	if v40 == int32(0) {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	if v27 == v40 {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v47 = v40
	goto L18
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 48, 4))) = v48
	if v47 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L10
L20:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 48, 4)))
	if v62 == int32(0) {
		goto L10
	} else {
		goto L24
	}
L21:
	;
	F_dlfree(m, v47)
	mBase = m.M
	goto L20
L22:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v53 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v57 = F_malloc_usable_size(m, v47)
	mBase = m.M
	v60 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v57))
	goto L21
L24:
	;
	if v27 != v62 {
		v47 = v62
		goto L18
	} else {
		goto L25
	}
L25:
	;
	goto L19
L26:
	;
	return
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z22lock_update_root_raiseRK11buf_block_t9page_id_t(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int64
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v14 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v8+int32(8), int32(27587688), v13, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v23 = int32(0)
		v24 = int32(m.ExcTag)
		v25 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		F__ZN14LockMultiGuardD2Ev(m, v23)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
		} else {
			{
				m.ExcTag = uint32(v24)
				m.ExcVals[0] = uint64(v25)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = int32(1)
		F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm(m, v16, l0, v13, v18, l1, v19, v19)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			v23 = v14
			v24 = int32(m.ExcTag)
			v25 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			F__ZN14LockMultiGuardD2Ev(m, v23)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
			} else {
				{
					m.ExcTag = uint32(v24)
					m.ExcVals[0] = uint64(v25)
					m.ExcPending = 1
				}
			}
			return
		} else {
			F__ZN14LockMultiGuardD2Ev(m, v14)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return
			} else {
				m.G0 = v8 + int32(16)
				return
			}
		}
	}
}
func F__Z22page_rec_get_nth_constPKhm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v17 = l0 + v14 - int32(10)
	v18 = int32(0)
	v19 = v18 - v14
	v20 = v17 & v19
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	v22 = int32(8)
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 42, 1))))
	if v32 < v18 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v216 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
	if int32(0) <= v216 {
		goto L32
	} else {
		goto L33
	}
L4:
	;
	return v204
L5:
	;
	v35 = int32(-5)
	goto L7
L6:
	;
	v35 = int32(-6)
	goto L7
L7:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+(v21<<(uint(v22)%32)|int32(base.Ui32(v21)>>(uint(v22)%32)))&int32(65535)+v35)), 0, 1))))
	v39 = v37 & int32(15)
	if base.Ui32(l1) < base.Ui32(v39) {
		v204 = int32(0)
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v43 = l1
	v44 = l0
	v45 = l0
	v47 = int32(0)
	v48 = v39
	goto L9
L9:
	;
	v56 = int32(2)
	v57 = v45 - v56
	v59 = v44 - v56
	v61 = v47 - int32(1)
	v62 = v43 - v48
	v63 = int32(12)
	v65 = (v45 + v14 - v63) & v19
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v14-v63)), 0, 2))))
	v69 = int32(8)
	v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 42, 1))))
	if v79 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v61 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v82 = int32(-5)
	goto L13
L12:
	;
	v82 = int32(-6)
	goto L13
L13:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+(v68<<(uint(v69)%32)|int32(base.Ui32(v68)>>(uint(v69)%32)))&int32(65535)+v82)), 0, 1))))
	v86 = v84 & int32(15)
	if base.Ui32(v86) <= base.Ui32(v62) {
		v43 = v62
		v44 = v59
		v45 = v57
		v47 = v61
		v48 = v86
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	return int32(0)
L16:
	;
	goto L17
L17:
	;
	v93 = int32(8)
	v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v14-v93)), 0, 2))))
	v107 = (v57+v14-v93)&v19 + (v99<<(uint(v93)%32)|int32(base.Ui32(v99)>>(uint(v93)%32)))&int32(65535)
	v108 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
	if int32(0) <= v108 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v119 = v107
	v120 = v43 ^ int32(-1) + v48
	goto L21
L19:
	;
	goto L20
L20:
	;
	v161 = v43 ^ int32(-1) + v48
	v162 = v107
	goto L26
L21:
	;
	v130 = int32(0)
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119-int32(2))), 0, 2))))
	v132 = int32(8)
	v138 = (v131<<(uint(v132)%32) | int32(base.Ui32(v131)>>(uint(v132)%32))) & int32(65535)
	if base.Ui32(v138) < base.Ui32(int32(116)) {
		v204 = v130
		goto L4
	} else {
		goto L23
	}
L22:
	;
	v204 = v150
	goto L4
L23:
	;
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 2))))
	v142 = int32(8)
	if base.Ui32((v141<<(uint(v142)%32)|int32(base.Ui32(v141)>>(uint(v142)%32)))&int32(65535)) < base.Ui32(v138) {
		v204 = v130
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v150 = l0 + v138
	v152 = v120 + int32(1)
	if v152 != 0 {
		v119 = v150
		v120 = v152
		goto L21
	} else {
		goto L25
	}
L25:
	;
	goto L22
L26:
	;
	v172 = int32(0)
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162-int32(2))), 0, 2))))
	if v175 == v172 {
		v204 = v172
		goto L4
	} else {
		goto L28
	}
L27:
	;
	v204 = v198
	goto L4
L28:
	;
	v178 = int32(8)
	v186 = (v14 - int32(1)) & (v162 + (v175<<(uint(v178)%32)|int32(base.Ui32(v175)>>(uint(v178)%32)))&int32(65535))
	if base.Ui32(v186) < base.Ui32(int32(112)) {
		v204 = v172
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 2))))
	v190 = int32(8)
	if base.Ui32((v189<<(uint(v190)%32)|int32(base.Ui32(v189)>>(uint(v190)%32)))&int32(65535)) < base.Ui32(v186) {
		v204 = v172
		goto L4
	} else {
		goto L30
	}
L30:
	;
	v198 = l0 + v186
	v200 = v161 + int32(1)
	if v200 != 0 {
		v161 = v200
		v162 = v198
		goto L26
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	v219 = int32(101)
	goto L34
L33:
	;
	v219 = int32(99)
	goto L34
L34:
	;
	return l0 + v219
}
func F__Z22que_fork_start_commandP10que_fork_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v6 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4))) = int32(1)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 52, 4))) = v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4))) = v6
	} else {
	}
	return v6
}
func F__Z22reinit_stmt_before_useP3THDP3LEX(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int64
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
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
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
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
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v248 int64
	_ = v248
	var v249 int64
	_ = v249
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v256 int64
	_ = v256
	var v260 int32
	_ = v260
	var v261 int64
	_ = v261
	var v262 int64
	_ = v262
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2420, 4))) = l0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2324, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4058, 4)))
	if v10&int32(32768) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2664, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2656, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4058, 4))) = v10 & int32(-32769)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2660, 4))) = l1 + int32(2656)
	goto L3
L2:
	;
	goto L3
L3:
	;
	if v9 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v291 != 0 {
		goto L73
	} else {
		goto L74
	}
L5:
	;
	v26 = l0 + int32(184)
	v31 = v9
	goto L6
L6:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 630, 1))))
	if v34&int32(1) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 336, 4)))
	if v131 != 0 {
		goto L36
	} else {
		goto L37
	}
L9:
	;
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 8))) = v39 & int64(-5)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 496, 4))) = v43 & int32(-262145)
	v48 = v31 + int32(104)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4)))
	if v49 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v71 = v31 + int32(108)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 116, 4)))
	if v72 != 0 {
		goto L22
	} else {
		goto L23
	}
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 392, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32) int32)(m, v49, l0)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(0)
	goto L10
L14:
	;
	return
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	if v55 != int32(3) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v26, v48, v58, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v52
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 36, 4)))
	m.T0[v64].(func(*base.Module, int32))(m, v52)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L14
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	goto L10
L21:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 356, 4)))
	if v93 == int32(0) {
		goto L8
	} else {
		goto L31
	}
L22:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 392, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v72, l0)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L14
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(0)
	goto L21
L25:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
	if v78 != int32(3) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v26, v71, v81, v82)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L14
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v75
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 36, 4)))
	m.T0[v87].(func(*base.Module, int32))(m, v75)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L14
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	goto L21
L31:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	if base.Ui32(v96) < base.Ui32(int32(2)) {
		goto L8
	} else {
		goto L32
	}
L32:
	;
	v103 = int32(4)
	v104 = v93
	v106 = int32(0)
	goto L33
L33:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	v109 = v108 + v103
	v110 = int32(4)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109-v110)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v113
	v117 = int32(1)
	v118 = v106 + v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 356, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	if base.Ui32(v118) < base.Ui32(v120-v117) {
		v103 = v103 + v110
		v104 = v119
		v106 = v118
		goto L33
	} else {
		goto L35
	}
L34:
	;
	goto L8
L35:
	;
	goto L34
L36:
	;
	v134 = v131
	goto L39
L37:
	;
	goto L38
L38:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 400, 4)))
	if v150 != 0 {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4))) = v134 + int32(8)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v142 != 0 {
		v134 = v142
		goto L39
	} else {
		goto L41
	}
L40:
	;
	goto L38
L41:
	;
	goto L40
L42:
	;
	v153 = v150
	goto L45
L43:
	;
	goto L44
L44:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 680, 4)))
	v173 = v169
	goto L48
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4))) = v153 + int32(8)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	if v161 != 0 {
		v153 = v161
		goto L45
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	goto L46
L48:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
	if v177 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v173 = v283
	goto L48
L51:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	if v179 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 120, 8))) = int64(0)
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 630, 1))))
	if v215&int32(2) != 0 {
		goto L64
	} else {
		goto L65
	}
L54:
	;
	v182 = v179
	goto L57
L55:
	;
	goto L56
L56:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 20, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4)))
	if v199 == int32(0) {
		goto L50
	} else {
		goto L60
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4))) = v182 + int32(8)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v190 != 0 {
		v182 = v190
		goto L57
	} else {
		goto L59
	}
L58:
	;
	goto L56
L59:
	;
	goto L58
L60:
	;
	v204 = v199
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4))) = v204 + int32(8)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	if v212 != 0 {
		v204 = v212
		goto L61
	} else {
		goto L63
	}
L62:
	;
	goto L50
L63:
	;
	goto L62
L64:
	;
	v219 = F__ZN13st_select_lex14handle_derivedEP3LEXj(m, v31, l1, int32(128))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L14
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	v222 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1468, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1460, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1464, 4))) = v221 + int32(1460)
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1472, 1))))
	v231 = v229 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1472, 1))) = uint8(v231)
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1472, 1))))
	v236 = v234 & int32(176)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1472, 1))) = uint8(v236)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1420, 4)))
	if v238 == v222 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L66
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1428, 4))) = l0
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4)))
	if v275 != 0 {
		v31 = v275
		goto L6
	} else {
		goto L72
	}
L69:
	;
	goto L68
L70:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 128, 1))))
	if v241 != int32(1) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 144, 4))) = int32(0)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 40, 8)))
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 56, 8)))
	v249 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 40, 8))) = v247 & (v248 ^ v249)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 48, 8)))
	v256 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 48, 8))) = v254 & base.I64_rotl(int64(-2), v256)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 56, 8)))
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 56, 8))) = v261 & (v262 ^ v249)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 124, 4)))
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 1480, 1))))
	v270 = v268 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 1480, 1))) = uint8(v270)
	goto L69
L72:
	;
	goto L4
L73:
	;
	v294 = v291
	goto L76
L74:
	;
	goto L75
L75:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 88, 4)))
	if v310 != 0 {
		goto L80
	} else {
		goto L81
	}
L76:
	;
	F__ZN10TABLE_LIST17reinit_before_useEP3THD(m, v294, l0)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L14
	} else {
		goto L78
	}
L77:
	;
	goto L75
L78:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
	if v301 != 0 {
		v294 = v301
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L77
L80:
	;
	v313 = v310
	goto L83
L81:
	;
	goto L82
L82:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3084, 4)))
	if v328 != 0 {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 16, 4))) = int32(0)
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 424, 4)))
	if v320 != 0 {
		v313 = v320
		goto L83
	} else {
		goto L85
	}
L84:
	;
	goto L82
L85:
	;
	goto L84
L86:
	;
	v331 = v328
	goto L89
L87:
	;
	goto L88
L88:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))) = v346
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2392, 4)))
	if v348 != 0 {
		goto L93
	} else {
		goto L94
	}
L89:
	;
	F__ZN10TABLE_LIST17reinit_before_useEP3THD(m, v331, l0)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L14
	} else {
		goto L91
	}
L90:
	;
	goto L88
L91:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4)))
	if v338 != 0 {
		v331 = v338
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 48, 4)))
	m.T0[v350].(func(*base.Module, int32))(m, v348)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L14
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3112, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4064, 8))) = int64(0)
	return
L96:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2392, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 4, 4))) = l0
	goto L95
}
func F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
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
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v343 int32
	_ = v343
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v440 int32
	_ = v440
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v460 int32
	_ = v460
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v480 int32
	_ = v480
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(24))), 0, 4)))
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	v23 = l2 + int32(4)
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v24<<(uint(int32(1))%32))), 0, 2))))
	v31 = v19&int32(8191) + v28&int32(16383)
	v35 = (v31 + int32(7)) & int32(65528)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(36))), 0, 4)))
	v39 = v35 + v38
	if base.Ui32(v18) < base.Ui32(v39) {
		v41 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l3, v31)
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(36))), 0, 4)))
			v49 = v47
			v50 = v41
			v51 = v47 + v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v51
			v55 = v49 + v50
			v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
			v58 = v56 & int32(8191)
			v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
			v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v59<<(uint(int32(1))%32))), 0, 2))))
			v66 = v58 + v63&int32(16383)
			if v66 != 0 {
				base.MemoryCopy(m, v55, l0-v58, v66)
			} else {
			}
			v69 = v58 + v55
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 36, 4)))
			v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v71&int32(1)-int32(6))), 0, 1))))
			v78 = int32(48)
			if v77&v78 == v78 {
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(24))), 0, 4)))
				v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
				v87 = int32(20)
				v88 = v86 * v87
				v92 = (v88 + v87) & int32(4194296)
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(36))), 0, 4)))
				v96 = v92 + v95
				if base.Ui32(v85) < base.Ui32(v96) {
					v100 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l3, v88+int32(16))
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						return int32(0)
					} else {
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(36))), 0, 4)))
						v106 = v104
						v107 = v100
						v108 = v104 + v92
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4))) = v108
						v112 = v106 + v107
						v113 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 6, 2))) = uint16(v113)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2, 2))) = uint16(v86)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v113)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 12, 4))) = v113
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4))) = v112 + int32(16)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 2))) = uint16(v86)
						v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
						if v124&int32(64) != 0 {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
							v135 = int32(base.Ui32(v129) >> (uint(int32(10)) % 32))
						} else {
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
							v135 = v134
						}
						v137 = v135 & int32(1023)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 2))) = uint16(v137)
						v140 = l1 + int32(40)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
						v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 1))))
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4)))
						v147 = v143 | v144&int32(-256)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v147
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 28, 4))) = v149
						v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 5, 2))))
						v156 = v147&int32(-16776961) | v153<<(uint(int32(8))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v156
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
						v163 = v156&int32(-117440513) | v160&int32(117440512)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v163
						v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v163&int32(-939524097) | v167&int32(939524096)
						v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
						if base.Ui32(int32(49152)) <= base.Ui32(v174) {
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
							v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
							v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 12, 4)))
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 16, 4)))
							v188 = v180
							v189 = v179
						} else {
							if base.I32_extend16_s(v174) < int32(-16384) {
								v187 = int32(-1)
							} else {
								v187 = v174 & int32(16383)
							}
							v188 = v187
							v189 = v69
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4))) = v189
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 24, 4))) = v188
						v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))))
						v194 = v192 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))) = uint8(v194)
						v198 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
						if v198&int32(49152) == int32(16384) {
							v204 = v192 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))) = uint8(v204)
						} else {
						}
						v209 = l1 + int32(40)
						v214 = v112
						v215 = int32(12)
						v217 = l2 + int32(10)
						v221 = int32(2)
						for {
							v227 = v214 + int32(52)
							v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
							v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v215)), 0, 4)))
							v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
							v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
							v235 = v231 | v232&int32(-256)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v235
							v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(48))), 0, 4))) = v239
							v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 2))))
							v246 = v235&int32(-16776961) | v243<<(uint(int32(8))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v246
							v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
							v253 = v246&int32(-117440513) | v250&int32(117440512)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v253
							v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v253&int32(-939524097) | v257&int32(939524096)
							v263 = v217 - int32(2)
							v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 2))))
							if base.Ui32(v264) <= base.Ui32(int32(49151)) {
								v268 = int32(16383)
								v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217-int32(4))), 0, 2))))
								v274 = v272 & v268
								if base.I32_extend16_s(v264) < int32(-16384) {
									v279 = int32(-1)
								} else {
									v279 = v264&v268 - v274
								}
								v286 = v279
								v287 = v274 + v69
							} else {
								v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
								v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281+v215)), 0, 4)))
								v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4)))
								v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
								v286 = v285
								v287 = v284
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(36))), 0, 4))) = v287
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(44))), 0, 4))) = v286
							v295 = v214 + int32(40)
							v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))))
							v298 = v296 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v298)
							v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 2))))
							if v300&int32(49152) == int32(16384) {
								v306 = v296 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v306)
							} else {
							}
							v308 = int32(2)
							v309 = v217 + v308
							v311 = v214 + int32(20)
							v313 = v215 + int32(12)
							v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
							v323 = v221 + int32(1)
							if base.Ui32(v221) < base.Ui32(int32(base.Ui32(v314)>>(uint(int32(10))%32))&int32(1023)+v308) {
								v214 = v311
								v215 = v313
								v217 = v309
								v221 = v323
								continue
							} else {
								break
							}
							break
						}
						v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309-int32(4))), 0, 2))))
						v328 = v326 & int32(16383)
						v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309-int32(2))), 0, 2))))
						v334 = v332 & int32(49152)
						if v334 == int32(32768) {
							v343 = int32(-1)
						} else {
							if v334 == int32(49152) {
								v343 = int32(-2)
							} else {
								v343 = v332&int32(16383) - v328
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(68))), 0, 4))) = int32(256)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(56))), 0, 4))) = v328 + v69
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(64))), 0, 4))) = v343
						v356 = v214 + int32(60)
						v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
						v359 = v357 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))) = uint8(v359)
						v362 = v214 + int32(72)
						v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = v363&int32(-1073741824) | int32(5)
						if base.Ui32(v86) <= base.Ui32(v323) {
							v480 = v112
						} else {
							v375 = v311
							v376 = v313
							v378 = v309
							v382 = v86 - v323
							for {
								v388 = v375 + int32(72)
								v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
								v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v376)), 0, 4)))
								v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 1))))
								v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
								v396 = v392 | v393&int32(-256)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v396
								v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+int32(68))), 0, 4))) = v400
								v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 5, 2))))
								v407 = v396&int32(-16776961) | v404<<(uint(int32(8))%32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v407
								v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 4)))
								v414 = v407&int32(-117440513) | v411&int32(117440512)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v414
								v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v414&int32(-939524097) | v418&int32(939524096)
								v425 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378-int32(2))), 0, 2))))
								v427 = v425 & int32(16383)
								v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
								v431 = v429 & int32(49152)
								if v431 == int32(32768) {
									v440 = int32(-1)
								} else {
									if v431 == int32(49152) {
										v440 = int32(-2)
									} else {
										v440 = v429&int32(16383) - v427
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+int32(56))), 0, 4))) = v427 + v69
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375-int32(-64))), 0, 4))) = v440
								v449 = v375 + int32(60)
								v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))))
								v452 = v450 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v452)
								v454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
								if v454&int32(49152) == int32(16384) {
									v460 = v450 | int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v460)
								} else {
								}
								v469 = v382 - int32(1)
								if v469 != 0 {
									v375 = v375 + int32(20)
									v376 = v376 + int32(12)
									v378 = v378 + int32(2)
									v382 = v469
									continue
								} else {
									break
								}
								break
							}
							v480 = v112
						}
						v488 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
						if int32(0) <= v488 {
							v491 = int32(-6)
						} else {
							v491 = int32(-5)
						}
						v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v491)), 0, 1))))
						v495 = v493 & int32(240)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 1))) = uint8(v495)
						return v480
					}
				} else {
					v106 = v95
					v107 = v82
					v108 = v96
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4))) = v108
					v112 = v106 + v107
					v113 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 6, 2))) = uint16(v113)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2, 2))) = uint16(v86)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v113)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 12, 4))) = v113
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4))) = v112 + int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 2))) = uint16(v86)
					v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
					if v124&int32(64) != 0 {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
						v135 = int32(base.Ui32(v129) >> (uint(int32(10)) % 32))
					} else {
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
						v135 = v134
					}
					v137 = v135 & int32(1023)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 2))) = uint16(v137)
					v140 = l1 + int32(40)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
					v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 1))))
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4)))
					v147 = v143 | v144&int32(-256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v147
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 28, 4))) = v149
					v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 5, 2))))
					v156 = v147&int32(-16776961) | v153<<(uint(int32(8))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v156
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
					v163 = v156&int32(-117440513) | v160&int32(117440512)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v163
					v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v163&int32(-939524097) | v167&int32(939524096)
					v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
					if base.Ui32(int32(49152)) <= base.Ui32(v174) {
						v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
						v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
						v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 12, 4)))
						v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 16, 4)))
						v188 = v180
						v189 = v179
					} else {
						if base.I32_extend16_s(v174) < int32(-16384) {
							v187 = int32(-1)
						} else {
							v187 = v174 & int32(16383)
						}
						v188 = v187
						v189 = v69
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4))) = v189
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 24, 4))) = v188
					v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))))
					v194 = v192 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))) = uint8(v194)
					v198 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
					if v198&int32(49152) == int32(16384) {
						v204 = v192 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))) = uint8(v204)
					} else {
					}
					v209 = l1 + int32(40)
					v214 = v112
					v215 = int32(12)
					v217 = l2 + int32(10)
					v221 = int32(2)
					for {
						v227 = v214 + int32(52)
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
						v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v215)), 0, 4)))
						v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
						v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
						v235 = v231 | v232&int32(-256)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v235
						v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(48))), 0, 4))) = v239
						v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 2))))
						v246 = v235&int32(-16776961) | v243<<(uint(int32(8))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v246
						v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
						v253 = v246&int32(-117440513) | v250&int32(117440512)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v253
						v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v253&int32(-939524097) | v257&int32(939524096)
						v263 = v217 - int32(2)
						v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 2))))
						if base.Ui32(v264) <= base.Ui32(int32(49151)) {
							v268 = int32(16383)
							v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217-int32(4))), 0, 2))))
							v274 = v272 & v268
							if base.I32_extend16_s(v264) < int32(-16384) {
								v279 = int32(-1)
							} else {
								v279 = v264&v268 - v274
							}
							v286 = v279
							v287 = v274 + v69
						} else {
							v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
							v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281+v215)), 0, 4)))
							v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4)))
							v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
							v286 = v285
							v287 = v284
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(36))), 0, 4))) = v287
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(44))), 0, 4))) = v286
						v295 = v214 + int32(40)
						v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))))
						v298 = v296 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v298)
						v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 2))))
						if v300&int32(49152) == int32(16384) {
							v306 = v296 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v306)
						} else {
						}
						v308 = int32(2)
						v309 = v217 + v308
						v311 = v214 + int32(20)
						v313 = v215 + int32(12)
						v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
						v323 = v221 + int32(1)
						if base.Ui32(v221) < base.Ui32(int32(base.Ui32(v314)>>(uint(int32(10))%32))&int32(1023)+v308) {
							v214 = v311
							v215 = v313
							v217 = v309
							v221 = v323
							continue
						} else {
							break
						}
						break
					}
					v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309-int32(4))), 0, 2))))
					v328 = v326 & int32(16383)
					v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309-int32(2))), 0, 2))))
					v334 = v332 & int32(49152)
					if v334 == int32(32768) {
						v343 = int32(-1)
					} else {
						if v334 == int32(49152) {
							v343 = int32(-2)
						} else {
							v343 = v332&int32(16383) - v328
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(68))), 0, 4))) = int32(256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(56))), 0, 4))) = v328 + v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(64))), 0, 4))) = v343
					v356 = v214 + int32(60)
					v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
					v359 = v357 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))) = uint8(v359)
					v362 = v214 + int32(72)
					v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = v363&int32(-1073741824) | int32(5)
					if base.Ui32(v86) <= base.Ui32(v323) {
						v480 = v112
					} else {
						v375 = v311
						v376 = v313
						v378 = v309
						v382 = v86 - v323
						for {
							v388 = v375 + int32(72)
							v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
							v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v376)), 0, 4)))
							v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 1))))
							v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
							v396 = v392 | v393&int32(-256)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v396
							v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+int32(68))), 0, 4))) = v400
							v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 5, 2))))
							v407 = v396&int32(-16776961) | v404<<(uint(int32(8))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v407
							v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 4)))
							v414 = v407&int32(-117440513) | v411&int32(117440512)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v414
							v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v414&int32(-939524097) | v418&int32(939524096)
							v425 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378-int32(2))), 0, 2))))
							v427 = v425 & int32(16383)
							v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
							v431 = v429 & int32(49152)
							if v431 == int32(32768) {
								v440 = int32(-1)
							} else {
								if v431 == int32(49152) {
									v440 = int32(-2)
								} else {
									v440 = v429&int32(16383) - v427
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+int32(56))), 0, 4))) = v427 + v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375-int32(-64))), 0, 4))) = v440
							v449 = v375 + int32(60)
							v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))))
							v452 = v450 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v452)
							v454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
							if v454&int32(49152) == int32(16384) {
								v460 = v450 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v460)
							} else {
							}
							v469 = v382 - int32(1)
							if v469 != 0 {
								v375 = v375 + int32(20)
								v376 = v376 + int32(12)
								v378 = v378 + int32(2)
								v382 = v469
								continue
							} else {
								break
							}
							break
						}
						v480 = v112
					}
					v488 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
					if int32(0) <= v488 {
						v491 = int32(-6)
					} else {
						v491 = int32(-5)
					}
					v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v491)), 0, 1))))
					v495 = v493 & int32(240)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 1))) = uint8(v495)
					return v480
				}
			} else {
				v470 = F__ZL27row_rec_to_index_entry_implILb1ELi0EEP8dtuple_tPKhPK12dict_index_tPKtP16mem_block_info_tmb(m, v69, l1, l2, l3)
				mBase = m.M
				v471 = m.ExcPending
				if v471 != 0 {
					return int32(0)
				} else {
					v480 = v470
					v488 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
					if int32(0) <= v488 {
						v491 = int32(-6)
					} else {
						v491 = int32(-5)
					}
					v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v491)), 0, 1))))
					v495 = v493 & int32(240)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 1))) = uint8(v495)
					return v480
				}
			}
		}
	} else {
		v49 = v38
		v50 = v15
		v51 = v39
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v51
		v55 = v49 + v50
		v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
		v58 = v56 & int32(8191)
		v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
		v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v59<<(uint(int32(1))%32))), 0, 2))))
		v66 = v58 + v63&int32(16383)
		if v66 != 0 {
			base.MemoryCopy(m, v55, l0-v58, v66)
		} else {
		}
		v69 = v58 + v55
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 36, 4)))
		v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v71&int32(1)-int32(6))), 0, 1))))
		v78 = int32(48)
		if v77&v78 == v78 {
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(24))), 0, 4)))
			v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
			v87 = int32(20)
			v88 = v86 * v87
			v92 = (v88 + v87) & int32(4194296)
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(36))), 0, 4)))
			v96 = v92 + v95
			if base.Ui32(v85) < base.Ui32(v96) {
				v100 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l3, v88+int32(16))
				mBase = m.M
				v101 = m.ExcPending
				if v101 != 0 {
					return int32(0)
				} else {
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(36))), 0, 4)))
					v106 = v104
					v107 = v100
					v108 = v104 + v92
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4))) = v108
					v112 = v106 + v107
					v113 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 6, 2))) = uint16(v113)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2, 2))) = uint16(v86)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v113)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 12, 4))) = v113
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4))) = v112 + int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 2))) = uint16(v86)
					v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
					if v124&int32(64) != 0 {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
						v135 = int32(base.Ui32(v129) >> (uint(int32(10)) % 32))
					} else {
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
						v135 = v134
					}
					v137 = v135 & int32(1023)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 2))) = uint16(v137)
					v140 = l1 + int32(40)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
					v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 1))))
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4)))
					v147 = v143 | v144&int32(-256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v147
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 28, 4))) = v149
					v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 5, 2))))
					v156 = v147&int32(-16776961) | v153<<(uint(int32(8))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v156
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
					v163 = v156&int32(-117440513) | v160&int32(117440512)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v163
					v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v163&int32(-939524097) | v167&int32(939524096)
					v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
					if base.Ui32(int32(49152)) <= base.Ui32(v174) {
						v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
						v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
						v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 12, 4)))
						v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 16, 4)))
						v188 = v180
						v189 = v179
					} else {
						if base.I32_extend16_s(v174) < int32(-16384) {
							v187 = int32(-1)
						} else {
							v187 = v174 & int32(16383)
						}
						v188 = v187
						v189 = v69
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4))) = v189
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 24, 4))) = v188
					v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))))
					v194 = v192 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))) = uint8(v194)
					v198 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
					if v198&int32(49152) == int32(16384) {
						v204 = v192 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))) = uint8(v204)
					} else {
					}
					v209 = l1 + int32(40)
					v214 = v112
					v215 = int32(12)
					v217 = l2 + int32(10)
					v221 = int32(2)
					for {
						v227 = v214 + int32(52)
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
						v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v215)), 0, 4)))
						v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
						v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
						v235 = v231 | v232&int32(-256)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v235
						v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(48))), 0, 4))) = v239
						v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 2))))
						v246 = v235&int32(-16776961) | v243<<(uint(int32(8))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v246
						v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
						v253 = v246&int32(-117440513) | v250&int32(117440512)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v253
						v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v253&int32(-939524097) | v257&int32(939524096)
						v263 = v217 - int32(2)
						v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 2))))
						if base.Ui32(v264) <= base.Ui32(int32(49151)) {
							v268 = int32(16383)
							v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217-int32(4))), 0, 2))))
							v274 = v272 & v268
							if base.I32_extend16_s(v264) < int32(-16384) {
								v279 = int32(-1)
							} else {
								v279 = v264&v268 - v274
							}
							v286 = v279
							v287 = v274 + v69
						} else {
							v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
							v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281+v215)), 0, 4)))
							v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4)))
							v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
							v286 = v285
							v287 = v284
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(36))), 0, 4))) = v287
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(44))), 0, 4))) = v286
						v295 = v214 + int32(40)
						v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))))
						v298 = v296 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v298)
						v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 2))))
						if v300&int32(49152) == int32(16384) {
							v306 = v296 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v306)
						} else {
						}
						v308 = int32(2)
						v309 = v217 + v308
						v311 = v214 + int32(20)
						v313 = v215 + int32(12)
						v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
						v323 = v221 + int32(1)
						if base.Ui32(v221) < base.Ui32(int32(base.Ui32(v314)>>(uint(int32(10))%32))&int32(1023)+v308) {
							v214 = v311
							v215 = v313
							v217 = v309
							v221 = v323
							continue
						} else {
							break
						}
						break
					}
					v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309-int32(4))), 0, 2))))
					v328 = v326 & int32(16383)
					v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309-int32(2))), 0, 2))))
					v334 = v332 & int32(49152)
					if v334 == int32(32768) {
						v343 = int32(-1)
					} else {
						if v334 == int32(49152) {
							v343 = int32(-2)
						} else {
							v343 = v332&int32(16383) - v328
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(68))), 0, 4))) = int32(256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(56))), 0, 4))) = v328 + v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(64))), 0, 4))) = v343
					v356 = v214 + int32(60)
					v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
					v359 = v357 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))) = uint8(v359)
					v362 = v214 + int32(72)
					v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = v363&int32(-1073741824) | int32(5)
					if base.Ui32(v86) <= base.Ui32(v323) {
						v480 = v112
					} else {
						v375 = v311
						v376 = v313
						v378 = v309
						v382 = v86 - v323
						for {
							v388 = v375 + int32(72)
							v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
							v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v376)), 0, 4)))
							v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 1))))
							v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
							v396 = v392 | v393&int32(-256)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v396
							v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+int32(68))), 0, 4))) = v400
							v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 5, 2))))
							v407 = v396&int32(-16776961) | v404<<(uint(int32(8))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v407
							v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 4)))
							v414 = v407&int32(-117440513) | v411&int32(117440512)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v414
							v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v414&int32(-939524097) | v418&int32(939524096)
							v425 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378-int32(2))), 0, 2))))
							v427 = v425 & int32(16383)
							v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
							v431 = v429 & int32(49152)
							if v431 == int32(32768) {
								v440 = int32(-1)
							} else {
								if v431 == int32(49152) {
									v440 = int32(-2)
								} else {
									v440 = v429&int32(16383) - v427
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+int32(56))), 0, 4))) = v427 + v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375-int32(-64))), 0, 4))) = v440
							v449 = v375 + int32(60)
							v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))))
							v452 = v450 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v452)
							v454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
							if v454&int32(49152) == int32(16384) {
								v460 = v450 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v460)
							} else {
							}
							v469 = v382 - int32(1)
							if v469 != 0 {
								v375 = v375 + int32(20)
								v376 = v376 + int32(12)
								v378 = v378 + int32(2)
								v382 = v469
								continue
							} else {
								break
							}
							break
						}
						v480 = v112
					}
					v488 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
					if int32(0) <= v488 {
						v491 = int32(-6)
					} else {
						v491 = int32(-5)
					}
					v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v491)), 0, 1))))
					v495 = v493 & int32(240)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 1))) = uint8(v495)
					return v480
				}
			} else {
				v106 = v95
				v107 = v82
				v108 = v96
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(36))), 0, 4))) = v108
				v112 = v106 + v107
				v113 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 6, 2))) = uint16(v113)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2, 2))) = uint16(v86)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v113)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 12, 4))) = v113
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4))) = v112 + int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 2))) = uint16(v86)
				v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
				if v124&int32(64) != 0 {
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
					v135 = int32(base.Ui32(v129) >> (uint(int32(10)) % 32))
				} else {
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
					v135 = v134
				}
				v137 = v135 & int32(1023)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 2))) = uint16(v137)
				v140 = l1 + int32(40)
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
				v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 1))))
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4)))
				v147 = v143 | v144&int32(-256)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v147
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 28, 4))) = v149
				v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 5, 2))))
				v156 = v147&int32(-16776961) | v153<<(uint(int32(8))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v156
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
				v163 = v156&int32(-117440513) | v160&int32(117440512)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v163
				v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v163&int32(-939524097) | v167&int32(939524096)
				v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
				if base.Ui32(int32(49152)) <= base.Ui32(v174) {
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
					v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 12, 4)))
					v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 16, 4)))
					v188 = v180
					v189 = v179
				} else {
					if base.I32_extend16_s(v174) < int32(-16384) {
						v187 = int32(-1)
					} else {
						v187 = v174 & int32(16383)
					}
					v188 = v187
					v189 = v69
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4))) = v189
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 24, 4))) = v188
				v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))))
				v194 = v192 & int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))) = uint8(v194)
				v198 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
				if v198&int32(49152) == int32(16384) {
					v204 = v192 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 1))) = uint8(v204)
				} else {
				}
				v209 = l1 + int32(40)
				v214 = v112
				v215 = int32(12)
				v217 = l2 + int32(10)
				v221 = int32(2)
				for {
					v227 = v214 + int32(52)
					v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
					v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v215)), 0, 4)))
					v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
					v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
					v235 = v231 | v232&int32(-256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v235
					v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(48))), 0, 4))) = v239
					v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 2))))
					v246 = v235&int32(-16776961) | v243<<(uint(int32(8))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v246
					v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
					v253 = v246&int32(-117440513) | v250&int32(117440512)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v253
					v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v253&int32(-939524097) | v257&int32(939524096)
					v263 = v217 - int32(2)
					v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 2))))
					if base.Ui32(v264) <= base.Ui32(int32(49151)) {
						v268 = int32(16383)
						v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217-int32(4))), 0, 2))))
						v274 = v272 & v268
						if base.I32_extend16_s(v264) < int32(-16384) {
							v279 = int32(-1)
						} else {
							v279 = v264&v268 - v274
						}
						v286 = v279
						v287 = v274 + v69
					} else {
						v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
						v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281+v215)), 0, 4)))
						v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4)))
						v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
						v286 = v285
						v287 = v284
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(36))), 0, 4))) = v287
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(44))), 0, 4))) = v286
					v295 = v214 + int32(40)
					v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))))
					v298 = v296 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v298)
					v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 2))))
					if v300&int32(49152) == int32(16384) {
						v306 = v296 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v306)
					} else {
					}
					v308 = int32(2)
					v309 = v217 + v308
					v311 = v214 + int32(20)
					v313 = v215 + int32(12)
					v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
					v323 = v221 + int32(1)
					if base.Ui32(v221) < base.Ui32(int32(base.Ui32(v314)>>(uint(int32(10))%32))&int32(1023)+v308) {
						v214 = v311
						v215 = v313
						v217 = v309
						v221 = v323
						continue
					} else {
						break
					}
					break
				}
				v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309-int32(4))), 0, 2))))
				v328 = v326 & int32(16383)
				v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309-int32(2))), 0, 2))))
				v334 = v332 & int32(49152)
				if v334 == int32(32768) {
					v343 = int32(-1)
				} else {
					if v334 == int32(49152) {
						v343 = int32(-2)
					} else {
						v343 = v332&int32(16383) - v328
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(68))), 0, 4))) = int32(256)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(56))), 0, 4))) = v328 + v69
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(64))), 0, 4))) = v343
				v356 = v214 + int32(60)
				v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
				v359 = v357 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))) = uint8(v359)
				v362 = v214 + int32(72)
				v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4))) = v363&int32(-1073741824) | int32(5)
				if base.Ui32(v86) <= base.Ui32(v323) {
					v480 = v112
				} else {
					v375 = v311
					v376 = v313
					v378 = v309
					v382 = v86 - v323
					for {
						v388 = v375 + int32(72)
						v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
						v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v376)), 0, 4)))
						v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 1))))
						v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
						v396 = v392 | v393&int32(-256)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v396
						v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+int32(68))), 0, 4))) = v400
						v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 5, 2))))
						v407 = v396&int32(-16776961) | v404<<(uint(int32(8))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v407
						v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 4)))
						v414 = v407&int32(-117440513) | v411&int32(117440512)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v414
						v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v414&int32(-939524097) | v418&int32(939524096)
						v425 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378-int32(2))), 0, 2))))
						v427 = v425 & int32(16383)
						v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
						v431 = v429 & int32(49152)
						if v431 == int32(32768) {
							v440 = int32(-1)
						} else {
							if v431 == int32(49152) {
								v440 = int32(-2)
							} else {
								v440 = v429&int32(16383) - v427
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+int32(56))), 0, 4))) = v427 + v69
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375-int32(-64))), 0, 4))) = v440
						v449 = v375 + int32(60)
						v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))))
						v452 = v450 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v452)
						v454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 2))))
						if v454&int32(49152) == int32(16384) {
							v460 = v450 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v460)
						} else {
						}
						v469 = v382 - int32(1)
						if v469 != 0 {
							v375 = v375 + int32(20)
							v376 = v376 + int32(12)
							v378 = v378 + int32(2)
							v382 = v469
							continue
						} else {
							break
						}
						break
					}
					v480 = v112
				}
				v488 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
				if int32(0) <= v488 {
					v491 = int32(-6)
				} else {
					v491 = int32(-5)
				}
				v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v491)), 0, 1))))
				v495 = v493 & int32(240)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 1))) = uint8(v495)
				return v480
			}
		} else {
			v470 = F__ZL27row_rec_to_index_entry_implILb1ELi0EEP8dtuple_tPKhPK12dict_index_tPKtP16mem_block_info_tmb(m, v69, l1, l2, l3)
			mBase = m.M
			v471 = m.ExcPending
			if v471 != 0 {
				return int32(0)
			} else {
				v480 = v470
				v488 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
				if int32(0) <= v488 {
					v491 = int32(-6)
				} else {
					v491 = int32(-5)
				}
				v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v491)), 0, 1))))
				v495 = v493 & int32(240)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 1))) = uint8(v495)
				return v480
			}
		}
	}
}
func F__Z22rtr_check_discard_pageP12dict_index_tP9btr_cur_tP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v24 int32
	_ = v24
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
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v114 int64
	_ = v114
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int64
	_ = v127
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v161, v161__h uint64
	_, _ = v161, v161__h
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v194 int32
	_ = v194
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v198 int32
	_ = v198
	var v199, v199__h uint64
	_, _ = v199, v199__h
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int64
	_ = v240
	var v246 int32
	_ = v246
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v314 int64
	_ = v314
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v326 int64
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v346 int32
	_ = v346
	var v359 int64
	_ = v359
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v379 int64
	_ = v379
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v395 int64
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int64
	_ = v400
	var v401 int32
	_ = v401
	var v406 int64
	_ = v406
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v421, v421__h uint64
	_, _ = v421, v421__h
	var v424, v424__h uint64
	_, _ = v424, v424__h
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int64
	_ = v439
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v477 int32
	_ = v477
	var v478, v478__h uint64
	_, _ = v478, v478__h
	var v481 int32
	_ = v481
	var v482, v482__h uint64
	_, _ = v482, v482__h
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v523 int64
	_ = v523
	var v531 int32
	_ = v531
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v579 int64
	_ = v579
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v591 int64
	_ = v591
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v629 int64
	_ = v629
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v656 int32
	_ = v656
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v686 int32
	_ = v686
	var v691 int64
	_ = v691
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	v19 = m.G0
	v21 = v19 - int32(32)
	m.G0 = v21
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v27 = F___pthread_mutex_lock(m, v24+int32(4))
	mBase = m.M
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = l0
	v32 = l1
	v39 = v21
	v41 = v29
	v44 = v23
	v45 = base.I32_wrap_i64(v23)
	goto L5
L2:
	;
	v686 = v21
	v691 = v23
	v696 = v28
	goto L3
L3:
	;
	v699 = F___pthread_mutex_unlock(m, v696+int32(4))
	mBase = m.M
	F__ZN10lock_sys_t27prdt_page_free_from_discardE9page_id_tb(m, v691, int32(1))
	mBase = m.M
	v702 = m.ExcPending
	if v702 != 0 {
		goto L21
	} else {
		goto L134
	}
L4:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 108, 4)))
	v686 = v39
	v691 = v44
	v696 = v677
	goto L3
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v32 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v676 = m.ExcPending
	if v676 != 0 {
		goto L21
	} else {
		goto L133
	}
L7:
	;
	goto L6
L8:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v656 != 0 {
		v41 = v656
		goto L5
	} else {
		goto L132
	}
L9:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4)))
	if v49 == v50 {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v54 = F___pthread_mutex_lock(m, v49+int32(12))
	mBase = m.M
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	if v57 == v58 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L11
L13:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v615 = F___pthread_mutex_unlock(m, v612+int32(12))
	mBase = m.M
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 8, 4)))
	if v617 == int32(0) {
		goto L8
	} else {
		goto L128
	}
L14:
	;
	v62 = v57
	goto L15
L15:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v45 != v78 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v85 = F__ZnwmRKSt9nothrow_t(m, int32(12), int32(16489012))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v81 = v62 + int32(32)
	if v58 != v81 {
		v62 = v81
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	goto L13
L21:
	;
	return
L22:
	;
	if v85 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8))) = int64(0)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if v92 != v93 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v98 = v91
	v100 = int32(0)
	v101 = v92
	goto L29
L27:
	;
	v287 = v91
	v290 = v92
	goto L28
L28:
	;
	if v290 != 0 {
		goto L58
	} else {
		goto L59
	}
L29:
	;
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v114
	base.Simd_p_fx772(m, v101, v39)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4))) = v120
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if v45 != v122 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	v287 = v264
	v290 = v284
	goto L28
L31:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
	if base.Ui32(v100) < base.Ui32(v124) {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v264 = v98
	v266 = v100
	goto L33
L33:
	;
	v281 = v101 + int32(32)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 4, 4)))
	if v281 != v282 {
		v98 = v264
		v100 = v266
		v101 = v281
		goto L29
	} else {
		goto L57
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = v246
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v264 = v261
	v266 = v246
	goto L33
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v122
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 8))) = v127
	base.Simd_p_fx773(m, v39, v100)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 28, 4))) = v133
	v246 = v100 + int32(32)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v138 = v100 - v137
	v142 = v138>>(uint(int32(5))%32) + int32(1)
	if base.Ui32(int32(134217728)) <= base.Ui32(v142) {
		goto L7
	} else {
		goto L38
	}
L38:
	;
	v146 = v124 - v137
	v148 = v146 >> (uint(int32(4)) % 32)
	if base.Ui32(v142) < base.Ui32(v148) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v150 = v148
	goto L41
L40:
	;
	v150 = v142
	goto L41
L41:
	;
	if base.Ui32(int32(2147483616)) <= base.Ui32(v146) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v153 = int32(134217727)
	goto L44
L43:
	;
	v153 = v150
	goto L44
L44:
	;
	v154 = F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb(m, v153)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L21
	} else {
		goto L45
	}
L45:
	;
	v156 = v154 + v138
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 8))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = v122
	base.Simd_p_fx773(m, v39, v156)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 28, 4))) = v164
	v170 = v156 + int32(32)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	v174 = v156 + (v171 - v172)
	if v171 != v172 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v178 = v171
	v179 = v174
	goto L49
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = v154 + v153<<(uint(int32(5))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v174
	if v171 == int32(0) {
		v246 = v170
		goto L34
	} else {
		goto L52
	}
L49:
	;
	v194 = int32(16)
	v198 = int32(0)
	base.Simd_p_fx42(m, v178, v179)
	v202 = int32(32)
	v205 = v178 + v202
	if v205 != v172 {
		v178 = v205
		v179 = v179 + v202
		goto L49
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	goto L50
L52:
	;
	if v171 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v246 = v170
	goto L34
L54:
	;
	F_dlfree(m, v171)
	mBase = m.M
	goto L53
L55:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v233 == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v237 = F_malloc_usable_size(m, v171)
	mBase = m.M
	v240 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v237))
	goto L54
L57:
	;
	goto L30
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4))) = v290
	if v290 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L60
L60:
	;
	if v287 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L61:
	;
	goto L60
L62:
	;
	F_dlfree(m, v290)
	mBase = m.M
	goto L61
L63:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v307 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v311 = F_malloc_usable_size(m, v290)
	mBase = m.M
	v314 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v311))
	goto L62
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v85
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
	if v330 == v331 {
		goto L13
	} else {
		goto L69
	}
L66:
	;
	F_dlfree(m, v287)
	mBase = m.M
	goto L65
L67:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v319 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v323 = F_malloc_usable_size(m, v287)
	mBase = m.M
	v326 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v323))
	goto L66
L69:
	;
	v335 = F__ZnwmRKSt9nothrow_t(m, int32(12), int32(16489012))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L21
	} else {
		goto L70
	}
L70:
	;
	if v335 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 8))) = int64(0)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v346 = v330
	goto L74
L74:
	;
	v359 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v359
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4))) = v361
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 16, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 12, 4)))
	if v45 == v364 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4)))
	if v567 != 0 {
		goto L117
	} else {
		goto L118
	}
L76:
	;
	v563 = v346 + int32(32)
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 4, 4)))
	if v563 != v565 {
		v346 = v563
		goto L74
	} else {
		goto L116
	}
L77:
	;
	if v363 == int32(0) {
		goto L76
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 4)))
	if base.Ui32(v397) < base.Ui32(v398) {
		goto L94
	} else {
		goto L95
	}
L80:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 92, 4)))
	if v368 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 40, 4)))
	if v381 != 0 {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	F_dlfree(m, v368)
	mBase = m.M
	goto L81
L83:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v372 == int32(0) {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v376 = F_malloc_usable_size(m, v368)
	mBase = m.M
	v379 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v376))
	goto L82
L85:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v381, int32(1))
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L21
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	if v363 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	goto L87
L89:
	;
	goto L76
L90:
	;
	F_dlfree(m, v363)
	mBase = m.M
	goto L89
L91:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v388 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v392 = F_malloc_usable_size(m, v363)
	mBase = m.M
	v395 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v392))
	goto L90
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4))) = v531
	goto L76
L94:
	;
	v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 8)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 8, 4))) = v401
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 8))) = v400
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 16, 4))) = v363
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 12, 4))) = v364
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 20, 8))) = v406
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 28, 4))) = v408
	v531 = v397 + int32(32)
	goto L93
L95:
	;
	goto L96
L96:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v413 = v397 - v412
	v417 = v413>>(uint(int32(5))%32) + int32(1)
	if base.Ui32(int32(134217728)) <= base.Ui32(v417) {
		goto L7
	} else {
		goto L97
	}
L97:
	;
	v421, v421__h = base.Simd_p_v128_load64_zero(m, v346, int32(0))
	v424, v424__h = base.Simd_p_v128_load32_lane(m, v346, int32(8), int32(2), v421, v421__h)
	v426 = v398 - v412
	v428 = v426 >> (uint(int32(4)) % 32)
	if base.Ui32(v417) < base.Ui32(v428) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v430 = v428
	goto L100
L99:
	;
	v430 = v417
	goto L100
L100:
	;
	if base.Ui32(int32(2147483616)) <= base.Ui32(v426) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v433 = int32(134217727)
	goto L103
L102:
	;
	v433 = v430
	goto L103
L103:
	;
	v434 = F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb(m, v433)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L21
	} else {
		goto L104
	}
L104:
	;
	v436 = v434 + v413
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 28, 4))) = v437
	v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 20, 8))) = v439
	v442 = int32(2)
	base.Simd_p_v128_store32_lane(m, v436, int32(8), v442, v424, v424__h)
	v444 = int32(0)
	base.Simd_p_v128_store64_lane(m, v436, v444, v444, v424, v424__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4))) = v363
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4))) = v364
	v453 = v436 + int32(32)
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4)))
	v457 = v436 + (v454 - v455)
	if v454 != v455 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v461 = v454
	v462 = v457
	goto L108
L106:
	;
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 4))) = v434 + v433<<(uint(int32(5))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4))) = v453
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v457
	if v454 == int32(0) {
		v531 = v453
		goto L93
	} else {
		goto L111
	}
L108:
	;
	v477 = int32(16)
	v481 = int32(0)
	base.Simd_p_fx42(m, v461, v462)
	v485 = int32(32)
	v488 = v461 + v485
	if v488 != v455 {
		v461 = v488
		v462 = v462 + v485
		goto L108
	} else {
		goto L110
	}
L109:
	;
	goto L107
L110:
	;
	goto L109
L111:
	;
	if v454 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v531 = v453
	goto L93
L113:
	;
	F_dlfree(m, v454)
	mBase = m.M
	goto L112
L114:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v516 == int32(0) {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v520 = F_malloc_usable_size(m, v454)
	mBase = m.M
	v523 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v520))
	goto L113
L116:
	;
	goto L75
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 4, 4))) = v567
	if v567 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	goto L119
L119:
	;
	if v564 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L120:
	;
	goto L119
L121:
	;
	F_dlfree(m, v567)
	mBase = m.M
	goto L120
L122:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v572 == int32(0) {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v576 = F_malloc_usable_size(m, v567)
	mBase = m.M
	v579 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v576))
	goto L121
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v335
	goto L13
L125:
	;
	F_dlfree(m, v564)
	mBase = m.M
	goto L124
L126:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v584 == int32(0) {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v588 = F_malloc_usable_size(m, v564)
	mBase = m.M
	v591 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v588))
	goto L125
L128:
	;
	v621 = v617 + int32(12)
	v622 = F___pthread_mutex_lock(m, v621)
	mBase = m.M
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 8, 4)))
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 4)))
	if v625 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v637 = F___pthread_mutex_unlock(m, v621)
	mBase = m.M
	goto L8
L130:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	v629 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 8)))
	if v629 != v44 {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 8, 4)))
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 4, 4))) = v632
	v634 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 40, 1))) = uint8(v634)
	goto L129
L132:
	;
	goto L4
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	m.G0 = v686 + int32(32)
	return
}
func F__Z22trx_rollback_for_mysqlP5trx_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	v5 = m.G0
	v7 = v5 - int32(720)
	m.G0 = v7
	v10 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	switch v10 {
	case 0:
		v14 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1594, 1))) = uint8(v14)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
		if v17 == v14 {
			v109 = v14
			m.G0 = v7 + int32(720)
			return v109
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825390), int32(8704175), int32(217))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	case 1:
		v11 = int32(0)
		atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4))), uint32(v11))
		v14 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1594, 1))) = uint8(v14)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
		if v17 == v14 {
			v109 = v14
			m.G0 = v7 + int32(720)
			return v109
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825390), int32(8704175), int32(217))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	case 2:
		v93 = F__ZN5trx_t12rollback_lowEPKy(m, l0, int32(0))
		mBase = m.M
		v94 = m.ExcPending
		if v94 != 0 {
			return int32(0)
		} else {
			v109 = v93
			m.G0 = v7 + int32(720)
			return v109
		}
	case 3, 4:
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1532, 4)))
		if v27 == int32(0) {
			v105 = F__ZN5trx_t12rollback_lowEPKy(m, l0, int32(0))
			mBase = m.M
			v106 = m.ExcPending
			if v106 != 0 {
				return int32(0)
			} else {
				v109 = v105
				m.G0 = v7 + int32(720)
				return v109
			}
		} else {
			v30 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 688, 4))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 160, 4))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 8))) = int64(68719476736)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l0
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 704, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v7 + int32(32)
			v44 = v7 + int32(164)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 176, 4))) = v44
			v47 = v7 + int32(172)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 168, 4))) = v47
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 164, 4))) = v47
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 172, 4))) = v44
			v51 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 688, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 160, 4))) = v51
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 2))) = uint16(v51)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v51
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 696, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 712, 4))) = v51
			v68 = v7 + int32(164)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 176, 4))) = v68
			v71 = v7 + int32(172)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 168, 4))) = v71
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 164, 4))) = v71
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 172, 4))) = v68
			v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 6, 1))))
			v77 = v75 & int32(192)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 6, 1))) = uint8(v77)
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1532, 4)))
			if v79 != 0 {
				F__Z29trx_undo_set_state_at_prepareP10trx_undo_tbP5mtr_t(m, v79, int32(1), v7)
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					v85 = int32(m.ExcTag)
					v86 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN5mtr_tD2Ev(m, v7)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
					} else {
						{
							m.ExcTag = uint32(v85)
							m.ExcVals[0] = uint64(v86)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					F__ZN5mtr_t6commitEv(m, v7)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						v85 = int32(m.ExcTag)
						v86 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZN5mtr_tD2Ev(m, v7)
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
						} else {
							{
								m.ExcTag = uint32(v85)
								m.ExcVals[0] = uint64(v86)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						F__ZN5mtr_tD2Ev(m, v7)
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							return int32(0)
						} else {
							v105 = F__ZN5trx_t12rollback_lowEPKy(m, l0, int32(0))
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								v109 = v105
								m.G0 = v7 + int32(720)
								return v109
							}
						}
					}
				}
			} else {
				F__ZN5mtr_t6commitEv(m, v7)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					v85 = int32(m.ExcTag)
					v86 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN5mtr_tD2Ev(m, v7)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
					} else {
						{
							m.ExcTag = uint32(v85)
							m.ExcVals[0] = uint64(v86)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					F__ZN5mtr_tD2Ev(m, v7)
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						return int32(0)
					} else {
						v105 = F__ZN5trx_t12rollback_lowEPKy(m, l0, int32(0))
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							v109 = v105
							m.G0 = v7 + int32(720)
							return v109
						}
					}
				}
			}
		}
	default:
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704175), int32(268))
		mBase = m.M
		v99 = m.ExcPending
		if v99 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
