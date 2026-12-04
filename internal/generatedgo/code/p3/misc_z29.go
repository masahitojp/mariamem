package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z29is_materialization_applicableP3THDP17Item_in_subselectP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 644, 4)))
	if v8 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4)))
		if v9 != 0 {
			v21 = v9
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1864, 4)))
			v12 = int32(8)
			v21 = int32(base.Ui32(v11)>>(uint(v12)%32))&v12 | int32(base.Ui32(v11)>>(uint(int32(10))%32))&int32(4)
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1864, 4)))
		v12 = int32(8)
		v21 = int32(base.Ui32(v11)>>(uint(v12)%32))&v12 | int32(base.Ui32(v11)>>(uint(int32(10))%32))&int32(4)
	}
	if v21&int32(8) == int32(0) {
		v74 = int32(0)
		return v74
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		if v28 != 0 {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4)))
			if base.Ui32(int32(3)) <= base.Ui32(v29-int32(1)) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 288, 4)))
				if v36 == int32(0) {
					v74 = int32(0)
					return v74
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
					if v40 == int32(0) {
						v74 = int32(0)
						return v74
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 324, 4)))
						if v45 == int32(0) {
							v74 = int32(0)
							return v74
						} else {
							v48 = F__ZL36subquery_types_allow_materializationP3THDP17Item_in_subselect(m, l0, l1)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								if v48 == int32(0) {
									v74 = int32(0)
								} else {
									v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 1))))
									if v54&int32(64) == int32(0) {
										v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1865, 1))))
										if v59&int32(192) == int32(0) {
											v74 = int32(0)
										} else {
											v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 210, 1))))
											if v64 != 0 {
												v74 = int32(0)
											} else {
												v65 = int32(1)
												v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 211, 1))))
												if v66 != v65 {
													v74 = v65
												} else {
													v74 = int32(0)
												}
											}
										}
									} else {
										v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 210, 1))))
										if v64 != 0 {
											v74 = int32(0)
										} else {
											v65 = int32(1)
											v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 211, 1))))
											if v66 != v65 {
												v74 = v65
											} else {
												v74 = int32(0)
											}
										}
									}
								}
								return v74
							}
						}
					}
				}
			} else {
				v74 = int32(0)
				return v74
			}
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 152, 4)))
			if v34 != 0 {
				v74 = int32(0)
				return v74
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 288, 4)))
				if v36 == int32(0) {
					v74 = int32(0)
					return v74
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
					if v40 == int32(0) {
						v74 = int32(0)
						return v74
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 324, 4)))
						if v45 == int32(0) {
							v74 = int32(0)
							return v74
						} else {
							v48 = F__ZL36subquery_types_allow_materializationP3THDP17Item_in_subselect(m, l0, l1)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								if v48 == int32(0) {
									v74 = int32(0)
								} else {
									v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 1))))
									if v54&int32(64) == int32(0) {
										v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1865, 1))))
										if v59&int32(192) == int32(0) {
											v74 = int32(0)
										} else {
											v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 210, 1))))
											if v64 != 0 {
												v74 = int32(0)
											} else {
												v65 = int32(1)
												v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 211, 1))))
												if v66 != v65 {
													v74 = v65
												} else {
													v74 = int32(0)
												}
											}
										}
									} else {
										v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 210, 1))))
										if v64 != 0 {
											v74 = int32(0)
										} else {
											v65 = int32(1)
											v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 211, 1))))
											if v66 != v65 {
												v74 = v65
											} else {
												v74 = int32(0)
											}
										}
									}
								}
								return v74
							}
						}
					}
				}
			}
		}
	}
}
func F__Z29trans_reset_one_shot_chisticsP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10356, 4))) = v2
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2444, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))) = uint8(base.B2i32(v4 != int32(0)))
	return
}
func F__Z29trx_rseg_update_binlog_offsetP11buf_block_tPKcyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	v7 = F_strlen(m, l1)
	mBase = m.M
	v9 = v7 + int32(1)
	if base.Ui32(int32(512)) < base.Ui32(v9) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, l3, l0, v12+int32(base.Ui32(v14)>>(uint(int32(2))%32))&int32(1073741820)+int32(80), l2)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v33 = v24 + int32(base.Ui32(v26)>>(uint(int32(2))%32))&int32(1073741820) + int32(88)
	v34 = int32(0)
	if v9 == v34 {
		v58 = v34
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v58 == int32(0) {
		goto L1
	} else {
		goto L14
	}
L6:
	;
	goto L5
L7:
	;
	v39 = l1
	v40 = v33
	v41 = v9
	goto L8
L8:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v45 == v46 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v58 = v45 - v46
	goto L6
L10:
	;
	v48 = int32(1)
	v53 = v41 - v48
	if v53 != 0 {
		v39 = v39 + v48
		v40 = v40 + v48
		v41 = v53
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v58 = v34
	goto L6
L14:
	;
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, l3, l0, v33, l1, v9)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	goto L1
}
func F__Z29update_non_unique_table_errorP10TABLE_LISTPKcS0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v47 int64
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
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
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = v12
	goto L3
L2:
	;
	v13 = l2
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	if v14 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	m.G0 = v10 - int32(-64)
	return
L5:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v160
	F_my_error(m, int32(1093), int32(0), v10)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L14
	} else {
		goto L48
	}
L6:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 244, 4)))
	if v143 == int32(0) {
		goto L5
	} else {
		goto L46
	}
L7:
	;
	v15 = v14
	goto L9
L8:
	;
	v15 = l0
	goto L9
L9:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 244, 4)))
	if v16 == int32(0) {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 244, 4)))
	if v19 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 244, 4)))
	if v61 == int32(0) {
		goto L6
	} else {
		goto L19
	}
L12:
	;
	if v16 == v19 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 388, 8)))
	v27 = int64(32)
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 388, 8)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 108, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v24, base.I32_wrap_i64(v25), base.I32_wrap_i64(int64(base.Ui64(v25)>>(uint(v27)%64))), base.I32_wrap_i64(v30), base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(v27)%64))), int32(0))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return
L15:
	;
	if v38 != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 380, 8)))
	v44 = int64(32)
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 380, 8)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 108, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v41, base.I32_wrap_i64(v42), base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(v44)%64))), base.I32_wrap_i64(v47), base.I32_wrap_i64(int64(base.Ui64(v47)>>(uint(v44)%64))), int32(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	if v55 == int32(0) {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	goto L11
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 244, 4)))
	if v64 == v61 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v66 = int32(8724927)
	goto L25
L21:
	;
	goto L22
L22:
	;
	if v64 != 0 {
		goto L42
	} else {
		goto L43
	}
L23:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v117
	if v107-v109 != 0 {
		goto L38
	} else {
		goto L39
	}
L25:
	;
	goto L26
L26:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v73 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	goto L23
L28:
	;
	v105 = v66
	v107 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v81 = l1 + int32(1)
	v82 = v66
	v83 = int32(5)
	v84 = v73
	goto L32
L31:
	;
	v105 = v101
	v107 = v103
	goto L27
L32:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v84 != v86 {
		v101 = v82
		v103 = v84
		goto L31
	} else {
		goto L34
	}
L33:
	;
	v101 = v95
	v103 = int32(0)
	goto L31
L34:
	;
	if v86 == int32(0) {
		v101 = v82
		v103 = v84
		goto L31
	} else {
		goto L35
	}
L35:
	;
	if v83 == int32(0) {
		v101 = v82
		v103 = v84
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v92 = int32(1)
	v95 = v82 + v92
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v96 != 0 {
		v81 = v81 + v92
		v82 = v95
		v83 = v83 - v92
		v84 = v96
		goto L32
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	v122 = int32(1288)
	goto L40
L39:
	;
	v122 = int32(1471)
	goto L40
L40:
	;
	F_my_error(m, v122, int32(0), v8+int32(-32))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L14
	} else {
		goto L41
	}
L41:
	;
	goto L4
L42:
	;
	v128 = v13
	goto L44
L43:
	;
	v128 = v15
	goto L44
L44:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 44, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v129
	F_my_error(m, int32(1443), int32(0), v8+int32(-16))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L14
	} else {
		goto L45
	}
L45:
	;
	goto L4
L46:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v146
	F_my_error(m, int32(1443), int32(0), v8+int32(-48))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L14
	} else {
		goto L47
	}
L47:
	;
	goto L4
L48:
	;
	goto L4
}
