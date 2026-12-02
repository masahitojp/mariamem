package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL16buf_LRU_old_initv(m *base.Module) {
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
	var v18 int32
	_ = v18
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	v5 = int32(512)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if v7 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740684, 0, 4)))
	if v11 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756322), int32(8701654), int32(514))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L25
	} else {
		goto L28
	}
L4:
	;
	v12 = v11
	goto L7
L5:
	;
	v23 = v5
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4))) = v23
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740680, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4))) = v30
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v18 = base.AtomicRmwOr32_16u(m, v12, int32(178), int32(32))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4)))
	if v19 != 0 {
		v12 = v19
		goto L7
	} else {
		goto L9
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v23 = v21
	goto L6
L9:
	;
	goto L8
L10:
	;
	v33 = v23 - int32(25)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739964, 0, 4)))
	v38 = int32(base.Ui32(v35*v23) >> (uint(int32(10)) % 32))
	if base.Ui32(v33) < base.Ui32(v38) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8664667), int32(8701654), int32(451))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L25
	} else {
		goto L27
	}
L13:
	;
	v40 = v33
	goto L15
L14:
	;
	v40 = v38
	goto L15
L15:
	;
	v43 = v30
	v44 = v23
	goto L17
L16:
	;
	return
L17:
	;
	if base.Ui32(v44+int32(20)) < base.Ui32(v40) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8664676), int32(8701654), int32(480))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L25
	} else {
		goto L26
	}
L19:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4)))
	if v78 != 0 {
		v43 = v78
		v44 = v76
		goto L17
	} else {
		goto L24
	}
L20:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4))) = v51
	v53 = int32(18740696)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4)))
	v57 = v55 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4))) = v57
	v61 = base.AtomicRmwOr32_16u(m, v51, int32(178), int32(32))
	v76 = v57
	goto L19
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(v44) <= base.Ui32(v40+int32(20)) {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4))) = v64
	v66 = int32(18740696)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4)))
	v70 = v68 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4))) = v70
	v74 = base.AtomicRmwAnd32_16u(m, v43, int32(178), int32(-33))
	v76 = v70
	goto L19
L24:
	;
	goto L18
L25:
	;
	return
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func F__ZL16create_func_trueP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459048, 0, 4)))
	return v5
}
func F__ZL16do_copy_not_nullPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	if v2&v4 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v6, int32(1265), int32(0))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4)))
			v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		m.T0[v16].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZL16flush_handlertonP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4)))
	if v7 == int32(0) {
		return int32(0)
	} else {
		v12 = m.T0[v7].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
func F__ZL16get_part_id_hashjP4ItemPjPx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v14)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			switch v20 - int32(2) {
			case 0:
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 132, 4)))
				v49 = m.T0[v48].(func(*base.Module, int32) int64)(m, l1)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v49
					v53 = int32(0)
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
					if v54 == v53 {
						v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
						v70 = v57
						v72 = base.I64_rem_s(v70, base.I64_extend_i32_u(l0))
						v73 = base.I32_wrap_i64(v72)
						if v72 < int64(0) {
							v77 = v53 - v73
						} else {
							v77 = v73
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
						v83 = int32(0)
					} else {
						v59 = m.G1
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(372))), 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16248, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 556, 4)))
						if v64 == int32(5) {
							v83 = int32(160)
						} else {
							v67 = int64(-9223372036854775807 - 1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v67
							v70 = v67
							v72 = base.I64_rem_s(v70, base.I64_extend_i32_u(l0))
							v73 = base.I32_wrap_i64(v72)
							if v72 < int64(0) {
								v77 = v53 - v73
							} else {
								v77 = v73
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
							v83 = int32(0)
						}
					}
					m.G0 = v10 - int32(-64)
					return v83
				}
			default:
				v53 = int32(0)
				v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
				if v54 == v53 {
					v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					v70 = v57
					v72 = base.I64_rem_s(v70, base.I64_extend_i32_u(l0))
					v73 = base.I32_wrap_i64(v72)
					if v72 < int64(0) {
						v77 = v53 - v73
					} else {
						v77 = v73
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
					v83 = int32(0)
				} else {
					v59 = m.G1
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(372))), 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16248, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 556, 4)))
					if v64 == int32(5) {
						v83 = int32(160)
					} else {
						v67 = int64(-9223372036854775807 - 1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v67
						v70 = v67
						v72 = base.I64_rem_s(v70, base.I64_extend_i32_u(l0))
						v73 = base.I32_wrap_i64(v72)
						if v72 < int64(0) {
							v77 = v53 - v73
						} else {
							v77 = v73
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
						v83 = int32(0)
					}
				}
				m.G0 = v10 - int32(-64)
				return v83
			case 2:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v8 + int32(-36)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 168, 4)))
				v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, l1, v8+int32(-56))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					if v33 == int32(0) {
						v53 = int32(0)
						v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
						if v54 == v53 {
							v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
							v70 = v57
							v72 = base.I64_rem_s(v70, base.I64_extend_i32_u(l0))
							v73 = base.I32_wrap_i64(v72)
							if v72 < int64(0) {
								v77 = v53 - v73
							} else {
								v77 = v73
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
							v83 = int32(0)
						} else {
							v59 = m.G1
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(372))), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16248, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 556, 4)))
							if v64 == int32(5) {
								v83 = int32(160)
							} else {
								v67 = int64(-9223372036854775807 - 1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v67
								v70 = v67
								v72 = base.I64_rem_s(v70, base.I64_extend_i32_u(l0))
								v73 = base.I32_wrap_i64(v72)
								if v72 < int64(0) {
									v77 = v53 - v73
								} else {
									v77 = v73
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
								v83 = int32(0)
							}
						}
						m.G0 = v10 - int32(-64)
						return v83
					} else {
						v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
						v40 = F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode(m, int32(30), v33, v38, l3, int32(4))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							if v40&int32(30) == int32(0) {
								v53 = int32(0)
								v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
								if v54 == v53 {
									v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
									v70 = v57
									v72 = base.I64_rem_s(v70, base.I64_extend_i32_u(l0))
									v73 = base.I32_wrap_i64(v72)
									if v72 < int64(0) {
										v77 = v53 - v73
									} else {
										v77 = v73
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
									v83 = int32(0)
								} else {
									v59 = m.G1
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(372))), 0, 4)))
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16248, 4)))
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 556, 4)))
									if v64 == int32(5) {
										v83 = int32(160)
									} else {
										v67 = int64(-9223372036854775807 - 1)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v67
										v70 = v67
										v72 = base.I64_rem_s(v70, base.I64_extend_i32_u(l0))
										v73 = base.I32_wrap_i64(v72)
										if v72 < int64(0) {
											v77 = v53 - v73
										} else {
											v77 = v73
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
										v83 = int32(0)
									}
								}
							} else {
								v83 = int32(160)
							}
							m.G0 = v10 - int32(-64)
							return v83
						}
					}
				}
			}
		}
	}
}
func F__ZL16i_s_cmp_fill_lowP3THDP10TABLE_LISTP4Itemm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v56 int64
	_ = v56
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
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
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
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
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
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v17 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v123
L2:
	;
	v22 = int32(0)
	v28 = v4
	goto L5
L3:
	;
	goto L4
L4:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v113
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682754), v13)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L7
	} else {
		goto L22
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 68, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, float64) int32)(m, v32, base.F64_convert_i32_u(int32(1024)<<(uint(v28)%32)))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v123 = int32(0)
	goto L1
L7:
	;
	return int32(0)
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v45 = v22 + int32(27616928)
	v46 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 72, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32, int64, int32) int32)(m, v43, v46, int32(1))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	v56 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(27616932))), 0, 4))))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 72, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32, int64, int32) int32)(m, v53, v56, int32(1))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
	v65 = v22 + int32(27616944)
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8)))
	v68 = base.I64_div_u_s(v66, int64(1000000))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 72, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int64, int32) int32)(m, v63, v68, int32(1))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
	v77 = v22 + int32(27616936)
	v78 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 72, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32, int64, int32) int32)(m, v75, v78, int32(1))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 20, 4)))
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(27616952))), 0, 8)))
	v90 = base.I64_div_u_s(v88, int64(1000000))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 72, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int64, int32) int32)(m, v85, v90, int32(1))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	if l2 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v96, v96__h = 0x0, 0x0
	v97 = int32(0)
	base.Simd_p_v128_store(m, v65, v97, v96, v96__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v97
	goto L16
L15:
	;
	goto L16
L16:
	;
	v103 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v15)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	if v103 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v123 = int32(1)
	goto L1
L19:
	;
	goto L20
L20:
	;
	v109 = v22 + int32(32)
	if v109 != int32(160) {
		v22 = v109
		v28 = v28 + int32(1)
		goto L5
	} else {
		goto L21
	}
L21:
	;
	goto L6
L22:
	;
	v123 = v4
	goto L1
}
func F__ZL16scan_for_binlogsPKcP13found_binlogsb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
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
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v165 int64
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int64
	_ = v181
	var v184 int32
	_ = v184
	var v187 int64
	_ = v187
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v221 int32
	_ = v221
	var v234 int32
	_ = v234
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	goto L2
L1:
	;
	m.G0 = v13 + int32(16)
	return v253
L2:
	;
	v16 = F_my_dir(m, l0, int32(16384))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v253 = int32(1)
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L72
	} else {
		goto L73
	}
L5:
	;
	if v16 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v20 = m.G1
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(368))), 0, 4)))
	goto L9
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = int32(0)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v51 != 0 {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	if l2 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v41 = m.G1
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
	goto L17
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v26 == int32(44) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v29 = m.G1
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(368))), 0, 4)))
	goto L15
L14:
	;
	goto L13
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l0
	F__Z15sql_print_errorPKcz(m, int32(8697049), v13)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	goto L10
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v45 != int32(44) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v48 = int32(-1)
	goto L20
L19:
	;
	v48 = int32(0)
	goto L20
L20:
	;
	v253 = v48
	goto L1
L21:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v53 = v52
	v55 = v51
	goto L24
L22:
	;
	goto L23
L23:
	;
	F_my_dirend(m, v16)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L4
	} else {
		goto L71
	}
L24:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v64 = int32(8861944)
	goto L29
L25:
	;
	goto L23
L26:
	;
	v221 = v55 - int32(1)
	if v221 != 0 {
		v53 = v53 + int32(8)
		v55 = v221
		goto L24
	} else {
		goto L70
	}
L27:
	;
	if v105-v107 != 0 {
		goto L26
	} else {
		goto L42
	}
L29:
	;
	goto L30
L30:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v71 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	goto L27
L32:
	;
	v103 = v64
	v105 = int32(0)
	goto L31
L33:
	;
	goto L34
L34:
	;
	v79 = v63 + int32(1)
	v80 = v64
	v81 = int32(6)
	v82 = v71
	goto L36
L35:
	;
	v103 = v99
	v105 = v101
	goto L31
L36:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v82 != v84 {
		v99 = v80
		v101 = v82
		goto L35
	} else {
		goto L38
	}
L37:
	;
	v99 = v93
	v101 = int32(0)
	goto L35
L38:
	;
	if v84 == int32(0) {
		v99 = v80
		v101 = v82
		goto L35
	} else {
		goto L39
	}
L39:
	;
	if v81 == int32(0) {
		v99 = v80
		v101 = v82
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v90 = int32(1)
	v93 = v80 + v90
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v94 != 0 {
		v79 = v79 + v90
		v80 = v93
		v81 = v81 - v90
		v82 = v94
		goto L36
	} else {
		goto L41
	}
L41:
	;
	goto L37
L42:
	;
	v115 = F_strlen(m, v63)
	mBase = m.M
	if base.Ui32(v115) < base.Ui32(int32(12)) {
		goto L26
	} else {
		goto L43
	}
L43:
	;
	v120 = v63 + v115 - int32(4)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8708586, 0, 1))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	if v125 == int32(0) {
		v148 = v124
		v149 = v125
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v149-v148 != 0 {
		goto L26
	} else {
		goto L52
	}
L45:
	;
	goto L44
L46:
	;
	if v124 != v125 {
		v148 = v124
		v149 = v125
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v133 = v120 + int32(1)
	v134 = int32(8708587)
	goto L48
L48:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	if v138 == int32(0) {
		v148 = v137
		v149 = v138
		goto L45
	} else {
		goto L50
	}
L49:
	;
	v148 = v137
	v149 = v138
	goto L45
L50:
	;
	v141 = int32(1)
	if v137 == v138 {
		v133 = v133 + v141
		v134 = v134 + v141
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 7, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v151-int32(48))&int32(255)) {
		goto L26
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
	v165 = F_strtoull(m, v63+int32(7), v13+int32(12), int32(10))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	if v165 == int64(-1) {
		goto L26
	} else {
		goto L55
	}
L55:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v169 != v120 {
		goto L26
	} else {
		goto L56
	}
L56:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(4))), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 48, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v175 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	if v175 != int32(1) {
		goto L26
	} else {
		goto L68
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v174
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v199
	goto L26
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v174
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v165
	v199 = int32(1)
	goto L58
L60:
	;
	goto L61
L61:
	;
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if base.Ui64(v165) < base.Ui64(v181) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v165
	goto L64
L63:
	;
	goto L64
L64:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v184 + v174
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(v165) <= base.Ui64(v187) {
		goto L57
	} else {
		goto L65
	}
L65:
	;
	v189 = int32(1)
	if v175 <= int32(0) {
		v199 = v189
		goto L58
	} else {
		goto L66
	}
L66:
	;
	if v165 != v187+int64(1) {
		v199 = v189
		goto L58
	} else {
		goto L67
	}
L67:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v187
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v196
	v199 = int32(2)
	goto L58
L68:
	;
	if v165+int64(1) != v187 {
		goto L26
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v174
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = int32(2)
	goto L26
L70:
	;
	goto L25
L71:
	;
	goto L3
L72:
	;
	return int32(0)
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL16show_stack_usageP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int64
	_ = v25
	v6 = int64(0)
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(4)
	v13 = m.G1
	if l4 == int32(2) {
		v25 = v6
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
		if l0 != v18 {
			v25 = v6
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5428, 4)))
			v25 = base.I64_extend_i32_s(v20 - (v7 - int32(16) + int32(12)))
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v25
	return int32(0)
}
func F__ZL16table_stats_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v67 int32
	_ = v67
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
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
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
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
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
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
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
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
	var v180 int64
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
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
	var v196 int64
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int64
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int64
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v279 int32
	_ = v279
	v18 = m.G0
	v20 = v18 - int32(1312)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v24 = F___pthread_mutex_lock(m, int32(27404408))
	mBase = m.M
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27499292, 0, 4)))
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v20 + int32(1312)
	return v279
L2:
	;
	v260 = F___pthread_mutex_unlock(m, int32(27404408))
	mBase = m.M
	v279 = int32(1)
	goto L1
L3:
	;
	v32 = v20 + int32(512)
	v36 = v20 + int32(28)
	v45 = int32(0)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v257 = F___pthread_mutex_unlock(m, int32(27404408))
	mBase = m.M
	v279 = int32(0)
	goto L1
L6:
	;
	v54 = int32(27499280)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27499280, 12, 4)))
	if base.Ui32(v45) < base.Ui32(v56) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L5
L8:
	;
	v64 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 8))) = v64
	v66, v66__h = 0x0, 0x0
	v67 = int32(0)
	base.Simd_p_v128_store(m, v32, v67, v66, v66__h)
	base.Simd_p_v128_store(m, v36, v67, v66, v66__h)
	base.Simd_p_v128_store(m, v36, int32(16), v66, v66__h)
	base.Simd_p_v128_store(m, v20+int32(388), v67, v66, v66__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 696, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 708, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 692, 4))) = v20 + int32(688)
	v83 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 688, 4))) = v83
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1276, 8))) = v64
	v87 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1268, 8))) = v87
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1260, 8))) = v87
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1228, 8))) = v64
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1220, 8))) = v87
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1212, 8))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 780, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 764, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 704, 4))) = v20 + int32(700)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 700, 4))) = v83
	v104 = F_strlen(m, v63)
	mBase = m.M
	v105 = v104 + v63
	goto L12
L9:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27499280, 20, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v45*int32(12))), 8, 4)))
	v63 = v62
	goto L11
L10:
	;
	v63 = int32(0)
	goto L11
L11:
	;
	goto L8
L12:
	;
	v107 = v105 + int32(1)
	v108 = F_strlen(m, v107)
	mBase = m.M
	base.MemoryFill(m, v20+int32(8), int32(0), int32(1304))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v107
	v116 = v105 - v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v63
	if v32 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L17
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8))) = int64(1099511627775)
	goto L16
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 440, 8)))
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 424, 8)))
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 432, 8)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 48, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32, int32, int32, int32) int32)(m, v128, v63, v116, v130)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v235 = v45 + int32(1)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27499292, 0, 4)))
	if base.Ui32(v235) < base.Ui32(v237) {
		v45 = v235
		goto L6
	} else {
		goto L35
	}
L20:
	;
	return int32(0)
L21:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 48, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32, int32, int32) int32)(m, v138, v107, v108, v140)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4)))
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 408, 8)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 72, 4)))
	v151 = m.T0[v150].(func(*base.Module, int32, int64, int32) int32)(m, v146, v147, int32(1))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 12, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 72, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32, int64, int32) int32)(m, v154, v124+(v125+v126), int32(1))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 4)))
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 464, 8)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 72, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int64, int32) int32)(m, v163, v164, int32(1))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 20, 4)))
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 432, 8)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 72, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int64, int32) int32)(m, v171, v172, int32(1))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 24, 4)))
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 424, 8)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 72, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, int64, int32) int32)(m, v179, v180, int32(1))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L20
	} else {
		goto L27
	}
L27:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 28, 4)))
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 440, 8)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 72, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32, int64, int32) int32)(m, v187, v188, int32(1))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 32, 4)))
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 392, 8)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 72, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int64, int32) int32)(m, v195, v196, int32(1))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L20
	} else {
		goto L29
	}
L29:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 36, 4)))
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 400, 8)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 72, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32, int64, int32) int32)(m, v203, v204, int32(1))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L20
	} else {
		goto L30
	}
L30:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 40, 4)))
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 448, 8)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 72, 4)))
	v216 = m.T0[v215].(func(*base.Module, int32, int64, int32) int32)(m, v211, v212, int32(1))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L20
	} else {
		goto L31
	}
L31:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 44, 4)))
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 456, 8)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 72, 4)))
	v224 = m.T0[v223].(func(*base.Module, int32, int64, int32) int32)(m, v219, v220, int32(1))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L20
	} else {
		goto L32
	}
L32:
	;
	v226 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v22)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L20
	} else {
		goto L33
	}
L33:
	;
	if v226 != 0 {
		goto L2
	} else {
		goto L34
	}
L34:
	;
	goto L19
L35:
	;
	goto L7
}
func F__ZL16table_stats_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(14936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18765200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(14937)
	return int32(0)
}
func F__ZL16xid_cache_deleteP3THDRP17XID_cache_element(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = int32(1073741824)
	v10 = base.AtomicRmwCmpxchg32(m, v6, v3, v7, v3)
	if v10 != v7 {
		v16 = v10
		for {
			v21 = int32(-200)
			for {
				v25 = v21 + int32(10)
				if v25 != 0 {
					v21 = v25
					continue
				} else {
					break
				}
				break
			}
			v27 = v16 & int32(1610612736)
			v28 = int32(0)
			v30 = base.AtomicRmwCmpxchg32(m, v6, v28, v27, v28)
			if v27 != v30 {
				v16 = v30
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16380, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v47 = F_lf_hash_delete(m, int32(27749988), v38, v39+int32(16), v42+v43+int32(8))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		return
	} else {
		return
	}
}
