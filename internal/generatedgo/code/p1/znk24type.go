package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK24Type_collection_geometry24aggregate_for_comparisonEPK12Type_handlerS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	if l1 != l2 {
		if l1 == int32(0) {
			if l2 == int32(18767492) {
				v30 = l1
			} else {
				v30 = int32(0)
			}
			if l1 == int32(18767492) {
				v33 = l2
			} else {
				v33 = v30
			}
			if v33 != 0 {
				v44 = v33
				return v44
			} else {
				v34 = int32(18767948)
				if l2 == v34 {
					v39 = v34
				} else {
					v39 = int32(0)
				}
				if l1 == int32(18767948) {
					v42 = v34
				} else {
					v42 = v39
				}
				return v42
			}
		} else {
			v10 = F___dynamic_cast(m, l1, int32(16950100), int32(17000192), int32(0))
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if l2 == int32(0) {
					if l2 == int32(18767492) {
						v30 = l1
					} else {
						v30 = int32(0)
					}
					if l1 == int32(18767492) {
						v33 = l2
					} else {
						v33 = v30
					}
					if v33 != 0 {
						v44 = v33
						return v44
					} else {
						v34 = int32(18767948)
						if l2 == v34 {
							v39 = v34
						} else {
							v39 = int32(0)
						}
						if l1 == int32(18767948) {
							v42 = v34
						} else {
							v42 = v39
						}
						return v42
					}
				} else {
					if v10 == int32(0) {
						if l2 == int32(18767492) {
							v30 = l1
						} else {
							v30 = int32(0)
						}
						if l1 == int32(18767492) {
							v33 = l2
						} else {
							v33 = v30
						}
						if v33 != 0 {
							v44 = v33
							return v44
						} else {
							v34 = int32(18767948)
							if l2 == v34 {
								v39 = v34
							} else {
								v39 = int32(0)
							}
							if l1 == int32(18767948) {
								v42 = v34
							} else {
								v42 = v39
							}
							return v42
						}
					} else {
						v22 = F___dynamic_cast(m, l2, int32(16950100), int32(17000192), int32(0))
						v23 = m.ExcPending
						if v23 != 0 {
							return int32(0)
						} else {
							if v22 != 0 {
								v44 = int32(18768272)
								return v44
							} else {
								if l2 == int32(18767492) {
									v30 = l1
								} else {
									v30 = int32(0)
								}
								if l1 == int32(18767492) {
									v33 = l2
								} else {
									v33 = v30
								}
								if v33 != 0 {
									v44 = v33
									return v44
								} else {
									v34 = int32(18767948)
									if l2 == v34 {
										v39 = v34
									} else {
										v39 = int32(0)
									}
									if l1 == int32(18767948) {
										v42 = v34
									} else {
										v42 = v39
									}
									return v42
								}
							}
						}
					}
				}
			}
		}
	} else {
		if l1 == int32(0) {
			if l2 == int32(18767492) {
				v30 = l1
			} else {
				v30 = int32(0)
			}
			if l1 == int32(18767492) {
				v33 = l2
			} else {
				v33 = v30
			}
			if v33 != 0 {
				v44 = v33
				return v44
			} else {
				v34 = int32(18767948)
				if l2 == v34 {
					v39 = v34
				} else {
					v39 = int32(0)
				}
				if l1 == int32(18767948) {
					v42 = v34
				} else {
					v42 = v39
				}
				return v42
			}
		} else {
			v44 = l1
			return v44
		}
	}
}
func F__ZNK24Type_handler_assoc_array25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v52 int64
	_ = v52
	var v91 int32
	_ = v91
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = F_alloc_root(m, l2, int32(504))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v11
		F__ZSt9terminatev(m)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v14 != 0 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(2)
			v27 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v27
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18519724, 13, 1))))
			if v32&int32(16) != 0 {
				v35 = int32(223)
			} else {
				v35 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v35
			v37 = int32(0)
			v39 = int32(1)
			v42 = v11 + int32(4)
			v43, v43__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v37
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(18549028)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16038456)
			v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = v52
			base.Simd_p_v128_store(m, v14, int32(40), v43, v43__h)
			base.Simd_p_v128_store(m, v14, int32(56), v43, v43__h)
			base.Simd_p_v128_store(m, v14, int32(72), v43, v43__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 103, 1))) = uint8(v37)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 102, 1))) = uint8(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = v37
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 89, 1))) = uint8(v37)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 1))) = uint8(v37)
			base.Simd_p_v128_store(m, v14, int32(116), v43, v43__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 132, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 4))) = v37
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100, 2))) = uint16(v37)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(8951523)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 8))) = int64(1095216660481)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16039048)
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 144, 4))) = v91
			v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 8))) = v93
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
			v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 1))))
			if v96&int32(16) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4))) = int32(128)
			} else {
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 488, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16883924)
			v108 = int32(0)
			F_init_tree(m, v14+int32(148), v108, v108, int32(44), int32(13069), int32(13070), v108, int32(327680))
			mBase = m.M
			v116 = m.ExcPending
			if v116 != 0 {
				return int32(0)
			} else {
				v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 484, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 484, 4))) = v117 | int32(1)
				m.G0 = v11 + int32(16)
				return v14
			}
		} else {
			m.G0 = v11 + int32(16)
			return v14
		}
	}
}
func F__ZNK24Type_handler_assoc_array32Column_definition_set_attributesEP3THDP17Column_definitionRK17Lex_field_type_st24column_definition_type_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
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
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v160 int32
	_ = v160
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v13 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(48)
	return v160
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v16
	F_my_error(m, int32(4172), int32(0), v11)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if l0 == v26 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v160 = int32(1)
	goto L1
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(8800664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v28
	F_my_error(m, int32(4079), int32(0), v11+int32(16))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v40 == int32(18767888) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v160 = int32(1)
	goto L1
L11:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))))
	v69 = v67 & int32(7)
	if v69 != int32(1) {
		v134 = v66
		goto L20
	} else {
		goto L21
	}
L12:
	;
	if v40 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v46 = F___dynamic_cast(m, v40, int32(16950100), int32(16950316), int32(0))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = int32(8800640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v48
	F_my_error(m, int32(4079), int32(0), v11+int32(32))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L5
	} else {
		goto L18
	}
L16:
	;
	if v46 != 0 {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v160 = int32(1)
	goto L1
L19:
	;
	v160 = int32(0)
	goto L1
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v134
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	if v69 == int32(4) {
		goto L36
	} else {
		goto L37
	}
L21:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2640, 4)))
	if int32(0) < v72 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v125 | int32(16)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v134 = v129
	goto L20
L23:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v80 = v72 - int32(1)
	v85 = int32(0)
	goto L26
L24:
	;
	goto L25
L25:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v121 | int32(16)
	v134 = v66
	goto L20
L26:
	;
	v94 = int32(base.Ui32(v80+v85) >> (uint(int32(1)) % 32))
	v97 = l1 + int32(2576) + v94<<(uint(int32(3))%32)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v99 == v77 {
		goto L22
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	v103 = base.B2i32(base.Ui32(v99) < base.Ui32(v77))
	if base.Ui32(v99) < base.Ui32(v77) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v104 = v94 + int32(1)
	goto L31
L30:
	;
	v104 = v85
	goto L31
L31:
	;
	if base.Ui32(v99) < base.Ui32(v77) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v107 = v80
	goto L34
L33:
	;
	v107 = v94 - int32(1)
	goto L34
L34:
	;
	if v104 <= v107 {
		v80 = v107
		v85 = v104
		goto L26
	} else {
		goto L35
	}
L35:
	;
	goto L27
L36:
	;
	v150 = int32(131072)
	goto L38
L37:
	;
	v150 = int32(0)
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v143&int32(-131073) | v150
	F__ZN28Column_definition_attributes18set_length_and_decERK21Lex_length_and_dec_st(m, l2+int32(8), l3)
	mBase = m.M
	goto L19
}
func F__ZNK24Type_handler_blob_common32Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F__ZN17Column_definition19prepare_stage2_blobEP7handleryj(m, l1, l2, l3, int32(1024))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZNK24Type_handler_date_common25Item_param_set_param_funcEP10Item_paramPPhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125, v125__h uint64
	_, _ = v125, v125__h
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = m.G1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 572, 1))))
	if v18 == int32(0) {
		if base.Ui32(int32(36)) <= base.Ui32(l3) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			base.Simd_p_fx205(m, v23, v12)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v32
		} else {
			v35 = v12 + int32(8)
			v36 = int32(0)
			v37, v37__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v35, int32(16), v37, v37__h)
			base.Simd_p_v128_store(m, v35, v36, v37, v37__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4))) = v36
		}
		F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej(m, l1, v12+int32(8), int32(0), int32(10))
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return
		} else {
			m.G0 = v12 + int32(48)
			return
		}
	} else {
		v51 = m.G1
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(372))), 0, 4)))
		v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 572, 1))))
		if v55 != int32(1) {
			v99 = l3
			if base.Ui32(int32(4)) <= base.Ui32(v99) {
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v119 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v119
				v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v121
				v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v123
				v125, v125__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v12, int32(20), v125, v125__h)
				v128 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v128)
				v131 = v99
			} else {
				v105 = v99
				v109 = v12 + int32(8)
				v110 = int32(0)
				v111, v111__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
				base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
				v131 = v105
			}
		} else {
			if l3 == int32(0) {
				v105 = v5
				v109 = v12 + int32(8)
				v110 = int32(0)
				v111, v111__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
				base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
				v131 = v105
			} else {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
				if base.Ui32(v61) <= base.Ui32(int32(250)) {
					v65 = v60 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v65
					v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
					v94 = v65
					v95 = v67
					if base.Ui32(l3+v60) < base.Ui32(v95+v94) {
						v105 = v5
						v109 = v12 + int32(8)
						v110 = int32(0)
						v111, v111__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
						base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
						v131 = v105
					} else {
						v99 = v95
						if base.Ui32(int32(4)) <= base.Ui32(v99) {
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v119 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v119
							v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v121
							v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v123
							v125, v125__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v12, int32(20), v125, v125__h)
							v128 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v128)
							v131 = v99
						} else {
							v105 = v99
							v109 = v12 + int32(8)
							v110 = int32(0)
							v111, v111__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
							base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
							v131 = v105
						}
					}
				} else {
					switch v61 - int32(252) {
					case 0:
						if base.Ui32(l3) < base.Ui32(int32(3)) {
							v105 = v5
							v109 = v12 + int32(8)
							v110 = int32(0)
							v111, v111__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
							base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
							v131 = v105
						} else {
							v73 = v60 + int32(3)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v73
							v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1, 2))))
							v94 = v73
							v95 = v75
							if base.Ui32(l3+v60) < base.Ui32(v95+v94) {
								v105 = v5
								v109 = v12 + int32(8)
								v110 = int32(0)
								v111, v111__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
								base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
								v131 = v105
							} else {
								v99 = v95
								if base.Ui32(int32(4)) <= base.Ui32(v99) {
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v119 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v119
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v121
									v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v123
									v125, v125__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v12, int32(20), v125, v125__h)
									v128 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v128)
									v131 = v99
								} else {
									v105 = v99
									v109 = v12 + int32(8)
									v110 = int32(0)
									v111, v111__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
									base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
									v131 = v105
								}
							}
						}
					case 1:
						if base.Ui32(l3) < base.Ui32(int32(4)) {
							v105 = v5
							v109 = v12 + int32(8)
							v110 = int32(0)
							v111, v111__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
							base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
							v131 = v105
						} else {
							v79 = v60 + int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v79
							v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1, 2))))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(3))), 0, 1))))
							v94 = v79
							v95 = v81 | v84<<(uint(int32(16))%32)
							if base.Ui32(l3+v60) < base.Ui32(v95+v94) {
								v105 = v5
								v109 = v12 + int32(8)
								v110 = int32(0)
								v111, v111__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
								base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
								v131 = v105
							} else {
								v99 = v95
								if base.Ui32(int32(4)) <= base.Ui32(v99) {
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v119 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v119
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v121
									v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v123
									v125, v125__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v12, int32(20), v125, v125__h)
									v128 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v128)
									v131 = v99
								} else {
									v105 = v99
									v109 = v12 + int32(8)
									v110 = int32(0)
									v111, v111__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
									base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
									v131 = v105
								}
							}
						}
					default:
						if base.Ui32(l3) < base.Ui32(int32(9)) {
							v105 = v5
							v109 = v12 + int32(8)
							v110 = int32(0)
							v111, v111__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
							base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
							v131 = v105
						} else {
							v91 = v60 + int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v91
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1, 4)))
							v94 = v91
							v95 = v93
							if base.Ui32(l3+v60) < base.Ui32(v95+v94) {
								v105 = v5
								v109 = v12 + int32(8)
								v110 = int32(0)
								v111, v111__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
								base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
								v131 = v105
							} else {
								v99 = v95
								if base.Ui32(int32(4)) <= base.Ui32(v99) {
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v119 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v119
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v121
									v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v123
									v125, v125__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v12, int32(20), v125, v125__h)
									v128 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v128)
									v131 = v99
								} else {
									v105 = v99
									v109 = v12 + int32(8)
									v110 = int32(0)
									v111, v111__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v109, int32(16), v111, v111__h)
									base.Simd_p_v128_store(m, v109, v110, v111, v111__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v110
									v131 = v105
								}
							}
						}
					}
				}
			}
		}
		F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej(m, l1, v12+int32(8), int32(0), int32(10))
		mBase = m.M
		v140 = m.ExcPending
		if v140 != 0 {
			return
		} else {
			v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141 + v131
			m.G0 = v12 + int32(48)
			return
		}
	}
}
func F__ZNK24Type_handler_date_common31validate_implicit_default_valueEP3THDRK17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1883, 1))))
	return v4 & int32(1)
}
func F__ZNK24Type_handler_medium_blob16calc_pack_lengthEj(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(11)
}
func F__ZNK24Type_handler_real_result13Item_const_eqEPK10Item_constS2_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 float64
	_ = v15
	var v16 float64
	_ = v16
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l2)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
			v16 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
			return base.F64_eq(v15, v16)
		}
	}
}
func F__ZNK24Type_handler_real_result14make_in_vectorEP3THDPK12Item_func_inj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(40))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16256252)
			v22 = F_thd_calloc(m, l1, l3<<(uint(int32(3))%32))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(3372)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16213720)
				return v8
			}
		} else {
			return v8
		}
	}
}
func F__ZNK24Type_handler_real_result34Item_func_minus_fix_length_and_decEP15Item_func_minus(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	v3 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v3
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
		v19 = v16
		v20 = v3
		v21 = v3
		v22 = v15
		for {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v27 = v20 & int32(65535)
			if base.Ui32(int32(30)) < base.Ui32(v27) {
				v34 = v25
				v35 = v20
			} else {
				v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 2))))
				if base.Ui32(v30) <= base.Ui32(v27) {
					v34 = v25
					v35 = v20
				} else {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v30)
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					v34 = v33
					v35 = v30
				}
			}
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
			if base.Ui32(v21) < base.Ui32(v37) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v37
				v40 = v37
			} else {
				v40 = v21
			}
			v44 = v22 - int32(1)
			if v44 != 0 {
				v19 = v19 + int32(4)
				v20 = v35
				v21 = v40
				v22 = v44
				continue
			} else {
				break
			}
			break
		}
		v47 = v35 & int32(65535)
		if base.Ui32(int32(31)) <= base.Ui32(v47) {
			v52 = int32(23)
		} else {
			v52 = v47 + int32(17)
		}
		v62 = v52
	} else {
		v62 = int32(17)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v62
	F__ZN15Item_func_minus17fix_unsigned_flagEv(m, l1)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F__ZNK24Type_handler_real_result34Item_func_round_fix_length_and_decEP15Item_func_round(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v64 int32
	_ = v64
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 284, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
		if v10 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
			v18 = m.T0[v17].(func(*base.Module, int32) int64)(m, v15)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 74, 1))))
				if v23 == int32(0) {
					v26 = int64(39)
					if base.Ui64(v26) <= base.Ui64(v18) {
						v29 = v26
					} else {
						v29 = v18
					}
					v30 = base.I32_wrap_i64(v29)
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10, 1))))
					if v32 != 0 {
						v33 = v30
					} else {
						v33 = int32(0)
					}
					if int64(0) <= v18 {
						v36 = v30
					} else {
						v36 = v33
					}
					v37 = v36
				} else {
					v37 = int32(39)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18767672)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 10, 1))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v37)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v41)
				if base.Ui32(int32(31)) <= base.Ui32(v37) {
					v49 = int32(23)
				} else {
					v49 = v37 + int32(17)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v49
				return int32(0)
			}
		} else {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18767672)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 10, 1))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v52)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v56)
			if base.Ui32(int32(31)) <= base.Ui32(v52) {
				v64 = int32(23)
			} else {
				v64 = v52 + int32(17)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v64
			return int32(0)
		}
	}
}
func F__ZNK24Type_handler_real_result34Item_sum_hybrid_fix_length_and_decEP15Item_sum_hybrid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	v4 = F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler(m, l1, int32(18767672))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
		if base.Ui32(int32(31)) <= base.Ui32(v9) {
			v14 = int32(23)
		} else {
			v14 = v9 + int32(17)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v14
		return int32(0)
	}
}
func F__ZNK24Type_handler_time_common13Item_eq_valueEP3THDPK19Type_cmp_attributesP4ItemS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 340, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32) int64)(m, l3, l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 340, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32) int64)(m, l4, l1)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 74, 1))))
			if v19 != 0 {
				v25 = int32(0)
			} else {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 74, 1))))
				v25 = (v20 ^ int32(1)) & base.B2i32(v10 == v16)
			}
			return v25
		}
	}
}
func F__ZNK24Type_handler_time_common13make_cmp_itemEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(24))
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
			base.Simd_p_v128_store(m, v7, int32(8), v17, v17__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16240620)
		} else {
		}
		return v7
	}
}
func F__ZNK24Type_handler_time_common38Item_val_native_with_conversion_resultEP3THDP4ItemP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h
	mBase := m.M
	_ = mBase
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int64
	_ = v33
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
	var v56 int32
	_ = v56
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v114 int64
	_ = v114
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v134 int64
	_ = v134
	var v137 int64
	_ = v137
	var v143 int32
	_ = v143
	var v146 int64
	_ = v146
	var v149 int64
	_ = v149
	var v152 int64
	_ = v152
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v164 int64
	_ = v164
	var v167 int64
	_ = v167
	var v170 int64
	_ = v170
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v14)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v20 == int32(18767804) {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 156, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, l3)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v218 = v26
					m.G0 = v10 + int32(80)
					return v218
				}
			} else {
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
				if v33&int64(17179869184) == int64(0) {
					v38 = int32(33554468)
				} else {
					v38 = int32(33554500)
				}
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 344, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, v10+int32(44), v38)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 != 0 {
						v218 = int32(1)
						m.G0 = v10 + int32(80)
						return v218
					} else {
						v50 = F__ZN4TimeC2EPiPK13st_mysql_timel(m, v10+int32(4), v10+int32(40), v10+int32(44), int32(0))
						mBase = m.M
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 284, 4)))
						v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, l2)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							if v53 != 0 {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 92, 4)))
								v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, l2)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 256, 4)))
									v61 = m.T0[v60].(func(*base.Module, int32, int32, int32) int32)(m, v57, l1, l2)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										v70 = v61
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4)))
										if v71 != int32(2) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(0)
											v218 = int32(1)
											m.G0 = v10 + int32(80)
											return v218
										} else {
											v77 = int32(1)
											v83 = int32(base.Ui32(v70+v77)>>(uint(v77)%32)) + int32(3)
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
											v85 = v83 + v84
											v88 = F__ZN13Binary_string11realloc_rawEm(m, l3, v85+int32(1))
											mBase = m.M
											v89 = m.ExcPending
											if v89 != 0 {
												return int32(0)
											} else {
												if v88 != 0 {
													v218 = v77
												} else {
													v90 = int32(0)
													v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v85)), 0, 1))) = uint8(v90)
													v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))))
													v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
													v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
													v114 = v97 + base.I64_extend_i32_s(v98|((v99+v100*int32(24))<<(uint(int32(12))%32)|v106<<(uint(int32(6))%32)))<<(uint(int64(24))%64)
													v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 1))))
													if v116 != 0 {
														v117 = int64(0) - v114
													} else {
														v117 = v114
													}
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													if base.Ui32(v70) <= base.Ui32(int32(6)) {
														v123 = int32(1) << (uint(v70) % 32)
														if v123&int32(6) != 0 {
															v146 = int64(base.Ui64(v117) >> (uint(int64(32)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v146)
															v149 = int64(base.Ui64(v117) >> (uint(int64(24)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))) = uint8(v149)
															v152 = base.I64_rem_s(v117, int64(16777216))
															v155 = base.I32_div_s(base.I32_wrap_i64(v152), int32(10000))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3, 1))) = uint8(v155)
															v161 = base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(40))%64))) ^ int32(128)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v161)
														} else {
															if v123&int32(24) != 0 {
																v164 = int64(base.Ui64(v117) >> (uint(int64(32)) % 64))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v164)
																v167 = int64(base.Ui64(v117) >> (uint(int64(24)) % 64))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))) = uint8(v167)
																v170 = base.I64_rem_s(v117, int64(16777216))
																v173 = base.I32_div_s(base.I32_wrap_i64(v170), int32(100))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 1))) = uint8(v173)
																v179 = base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(40))%64))) ^ int32(128)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v179)
																v182 = int32(base.Ui32(v173) >> (uint(int32(8)) % 32))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3, 1))) = uint8(v182)
															} else {
																if int32(1)<<(uint(v70)%32)&int32(96) != 0 {
																	v184 = base.I32_wrap_i64(v117)
																	v185 = int32(8)
																	v191 = v184<<(uint(v185)%32) | int32(base.Ui32(v184&int32(65280))>>(uint(v185)%32))
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 2))) = uint16(v191)
																	v212 = int32(0)
																	__sv5, __sv5__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v117) >> (uint(int64(40)) % 64))))
																	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(32))%64))))
																	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v184)>>(uint(int32(24))%32)))
																	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), int32(base.Ui32(v184)>>(uint(int32(16))%32)))
																	__sv1, __sv1__h = base.Simd_p_v128_xor(__sv2, __sv2__h, 0x80, 0x0)
																	base.Simd_p_v128_store32_lane(m, v118, v212, v212, __sv1, __sv1__h)
																} else {
																	v134 = int64(base.Ui64(v117) >> (uint(int64(32)) % 64))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v134)
																	v137 = int64(base.Ui64(v117) >> (uint(int64(24)) % 64))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))) = uint8(v137)
																	v143 = base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(40))%64))) ^ int32(128)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v143)
																}
															}
														}
													} else {
														v134 = int64(base.Ui64(v117) >> (uint(int64(32)) % 64))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v134)
														v137 = int64(base.Ui64(v117) >> (uint(int64(24)) % 64))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))) = uint8(v137)
														v143 = base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(40))%64))) ^ int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v143)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v83
													v218 = v90
												}
												m.G0 = v10 + int32(80)
												return v218
											}
										}
									}
								}
							} else {
								v63 = int32(6)
								v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
								if base.Ui32(v63) <= base.Ui32(v64) {
									v67 = v63
								} else {
									v67 = v64
								}
								v70 = v67
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4)))
								if v71 != int32(2) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(0)
									v218 = int32(1)
									m.G0 = v10 + int32(80)
									return v218
								} else {
									v77 = int32(1)
									v83 = int32(base.Ui32(v70+v77)>>(uint(v77)%32)) + int32(3)
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
									v85 = v83 + v84
									v88 = F__ZN13Binary_string11realloc_rawEm(m, l3, v85+int32(1))
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										if v88 != 0 {
											v218 = v77
										} else {
											v90 = int32(0)
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v85)), 0, 1))) = uint8(v90)
											v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
											v114 = v97 + base.I64_extend_i32_s(v98|((v99+v100*int32(24))<<(uint(int32(12))%32)|v106<<(uint(int32(6))%32)))<<(uint(int64(24))%64)
											v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 1))))
											if v116 != 0 {
												v117 = int64(0) - v114
											} else {
												v117 = v114
											}
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											if base.Ui32(v70) <= base.Ui32(int32(6)) {
												v123 = int32(1) << (uint(v70) % 32)
												if v123&int32(6) != 0 {
													v146 = int64(base.Ui64(v117) >> (uint(int64(32)) % 64))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v146)
													v149 = int64(base.Ui64(v117) >> (uint(int64(24)) % 64))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))) = uint8(v149)
													v152 = base.I64_rem_s(v117, int64(16777216))
													v155 = base.I32_div_s(base.I32_wrap_i64(v152), int32(10000))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3, 1))) = uint8(v155)
													v161 = base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(40))%64))) ^ int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v161)
												} else {
													if v123&int32(24) != 0 {
														v164 = int64(base.Ui64(v117) >> (uint(int64(32)) % 64))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v164)
														v167 = int64(base.Ui64(v117) >> (uint(int64(24)) % 64))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))) = uint8(v167)
														v170 = base.I64_rem_s(v117, int64(16777216))
														v173 = base.I32_div_s(base.I32_wrap_i64(v170), int32(100))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 1))) = uint8(v173)
														v179 = base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(40))%64))) ^ int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v179)
														v182 = int32(base.Ui32(v173) >> (uint(int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3, 1))) = uint8(v182)
													} else {
														if int32(1)<<(uint(v70)%32)&int32(96) != 0 {
															v184 = base.I32_wrap_i64(v117)
															v185 = int32(8)
															v191 = v184<<(uint(v185)%32) | int32(base.Ui32(v184&int32(65280))>>(uint(v185)%32))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 2))) = uint16(v191)
															v212 = int32(0)
															__sv10, __sv10__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v117) >> (uint(int64(40)) % 64))))
															__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(32))%64))))
															__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(2), int32(base.Ui32(v184)>>(uint(int32(24))%32)))
															__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(3), int32(base.Ui32(v184)>>(uint(int32(16))%32)))
															__sv6, __sv6__h = base.Simd_p_v128_xor(__sv7, __sv7__h, 0x80, 0x0)
															base.Simd_p_v128_store32_lane(m, v118, v212, v212, __sv6, __sv6__h)
														} else {
															v134 = int64(base.Ui64(v117) >> (uint(int64(32)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v134)
															v137 = int64(base.Ui64(v117) >> (uint(int64(24)) % 64))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))) = uint8(v137)
															v143 = base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(40))%64))) ^ int32(128)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v143)
														}
													}
												}
											} else {
												v134 = int64(base.Ui64(v117) >> (uint(int64(32)) % 64))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))) = uint8(v134)
												v137 = int64(base.Ui64(v117) >> (uint(int64(24)) % 64))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 2, 1))) = uint8(v137)
												v143 = base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(40))%64))) ^ int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v143)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v83
											v218 = v90
										}
										m.G0 = v10 + int32(80)
										return v218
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
