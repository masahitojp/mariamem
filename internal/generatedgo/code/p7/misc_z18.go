package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	v8 = m.G0
	v10 = v8 - int32(544)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v14 = F_strlen(m, v12)
		mBase = m.M
		if base.Ui32(v13+v14) <= base.Ui32(int32(510)) {
			v18 = int32(0)
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893928, 0, 4)))
			if v23 != 0 {
				if v21 != int32(126) {
					v44 = v21
					v48 = base.B2i32(v44 == int32(47))
				} else {
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
					if v27 != int32(47) {
						v44 = int32(126)
						v48 = base.B2i32(v44 == int32(47))
					} else {
						if v12 == v23 {
							v48 = v18
						} else {
							v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
							if v31 != int32(126) {
								v44 = v31
								v48 = base.B2i32(v44 == int32(47))
							} else {
								v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
								if v35 != int32(47) {
									v44 = int32(126)
									v48 = base.B2i32(v44 == int32(47))
								} else {
									v48 = v18
								}
							}
						}
					}
				}
			} else {
				if v21 != int32(126) {
					v44 = v21
					v48 = base.B2i32(v44 == int32(47))
				} else {
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
					if v41 == int32(47) {
						v48 = v18
					} else {
						v44 = int32(126)
						v48 = base.B2i32(v44 == int32(47))
					}
				}
			}
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v48 != 0 {
				v61 = v10 + int32(32)
				v62 = F___stpcpy(m, v61, v49)
				mBase = m.M
				v66 = F_strmake(m, v61, v49, v49+int32(510)-v49)
				mBase = m.M
				if v66 == v61 {
					v80 = v66
				} else {
					v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66-int32(1))), 0, 1))))
					if v70 == int32(0) {
						v80 = v66
					} else {
						if v70 == int32(47) {
							v80 = v66
						} else {
							v75 = int32(47)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))) = uint16(v75)
							v80 = v66 + int32(1)
						}
					}
				}
				v81 = int32(1)
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v88 = F_alloc_root(m, v82, v83+(v80-v61)+v81)
				mBase = m.M
				v89 = m.ExcPending
				if v89 != 0 {
					return int32(0)
				} else {
					if v88 == int32(0) {
						v134 = v81
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v88
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v93
						v97 = int32(16)
						v101 = m.G0
						v103 = v101 - v97
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4))) = v10 + v97
						if v61 != 0 {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
							v106 = v88
							v107 = v61
							v108 = v105
							for {
								v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v111)
								if v111 != 0 {
									v113 = int32(1)
									v106 = v106 + v113
									v107 = v107 + v113
									continue
								} else {
								}
								v118 = v108 + int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4))) = v118
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
								if v120 != 0 {
									v107 = v120
									v108 = v118
									continue
								} else {
									break
								}
								break
							}
							v121 = v106
						} else {
							v121 = v88
						}
						v126 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v126)
						v134 = int32(0)
					}
					m.G0 = v10 + int32(544)
					return v134
				}
			} else {
				v50 = v49
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v50
				F_my_error(m, int32(1103), int32(0), v10)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v134 = int32(1)
					m.G0 = v10 + int32(544)
					return v134
				}
			}
		} else {
			v50 = v12
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v50
			F_my_error(m, int32(1103), int32(0), v10)
			mBase = m.M
			v58 = m.ExcPending
			if v58 != 0 {
				return int32(0)
			} else {
				v134 = int32(1)
				m.G0 = v10 + int32(544)
				return v134
			}
		}
	} else {
		v134 = int32(0)
		m.G0 = v10 + int32(544)
		return v134
	}
}
func F__Z18calc_time_from_secP13st_mysql_timemm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
	v11 = int32(3600)
	v12 = base.I32_div_u_s(l1, v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v12
	v16 = l1 - v12*v11
	v17 = int32(65535)
	v19 = int32(60)
	v20 = base.I32_div_u_s(v16&v17, v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = (v16 - v20*v19) & v17
	return
}
func F__Z18check_ident_lengthPK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v10 == v2 {
		v40 = v2
		m.G0 = v8 + int32(16)
		return v40
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485416, 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v14, v14+v10, int32(64), v8+int32(4))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			if v26 == int32(0) {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				if v29 == v30-v14 {
					v40 = v2
					m.G0 = v8 + int32(16)
					return v40
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v33
					F_my_error(m, int32(1059), int32(0), v8)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						v40 = int32(1)
						m.G0 = v8 + int32(16)
						return v40
					}
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v33
				F_my_error(m, int32(1059), int32(0), v8)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v40 = int32(1)
					m.G0 = v8 + int32(16)
					return v40
				}
			}
		}
	}
}
func F__Z18close_mysql_tablesP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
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
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v2 == int32(0) {
		v5 = F__Z17trans_commit_stmtP3THD(m, l0)
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			v7 = F__Z12trans_commitP3THD(m, l0)
			mBase = m.M
			v8 = m.ExcPending
			if v8 != 0 {
				return
			} else {
				v9 = F__Z19close_thread_tablesP3THD(m, l0)
				mBase = m.M
				v10 = m.ExcPending
				if v10 != 0 {
					return
				} else {
					v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
					if v11&int32(1) == int32(0) {
						F__ZN11MDL_context27release_transactional_locksEP3THD(m, l0+int32(296))
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return
						} else {
							return
						}
					} else {
						return
					}
				}
			}
		}
	} else {
		v9 = F__Z19close_thread_tablesP3THD(m, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
			if v11&int32(1) == int32(0) {
				F__ZN11MDL_context27release_transactional_locksEP3THD(m, l0+int32(296))
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return
				} else {
					return
				}
			} else {
				return
			}
		}
	}
}
func F__Z18my_decimal2secondsPK10my_decimalPyPmS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v30 int64
	_ = v30
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v98 int32
	_ = v98
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v9 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v42 = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v44 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v37
	v39 = v34
	goto L1
L3:
	;
	v34 = int32(-1)
	v37 = int64(0)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v17 = base.I32_div_s(v9-int32(1), int32(9))
	v19 = v17 << (uint(int32(2)) % 32)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v22 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v20)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v22
	if v9 < int32(10) {
		v39 = v17
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v30 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v19-int32(4))), 0, 4))))
	v34 = v17
	v37 = v30*int64(1000000000) + v22
	goto L2
L7:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v39<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v53 = base.I32_div_s(v51, int32(1000))
	v54 = v53
	goto L9
L8:
	;
	v54 = v42
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v56 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v39<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v65 = base.I32_rem_s(v63, int32(1000))
	v66 = v65
	goto L12
L11:
	;
	v66 = v42
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v66
	if v39 < int32(2) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	return base.B2i32(v98 != int32(0))
L14:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v77 = v72
	v78 = v39 - int32(1)
	goto L15
L15:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v81 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(9223372036854775807)
	goto L13
L17:
	;
	v87 = v78 - int32(1)
	if v87 != 0 {
		v77 = v77 + int32(4)
		v78 = v87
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
}
func F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v5 = F__ZL19mysql_ha_find_matchP3THDP10TABLE_LIST(m, l0, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if v5 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v10 = v5
	goto L6
L4:
	;
	goto L5
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7216, 4)))
	if v23 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 524, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v14 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	F__ZL20mysql_ha_close_tableP11SQL_HANDLER(m, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v17 = F_my_hash_delete(m, l0+int32(7204), v10)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L12
	}
L11:
	;
	goto L10
L12:
	;
	if v13 != 0 {
		v10 = v13
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L7
L14:
	;
	v26 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 1))) = uint8(v26)
	goto L16
L15:
	;
	goto L16
L16:
	;
	return
}
func F__Z18print_keydup_errorP5TABLEP6st_keyPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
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
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(3216)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = int64(13606456396896)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 2))) = uint16(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v9 + int32(48)
	if l1 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8865221)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8953159)
		F_my_printf_error(m, int32(1062), l2, l3, v9)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			v136 = int32(m.ExcTag)
			v137 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
			if v140 == int32(1) {
				v143 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				F_my_free(m, v145)
				mBase = m.M
				v147 = m.ExcPending
				if v147 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v153 = m.ExcPending
					if v153 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v136)
						m.ExcVals[0] = uint64(v137)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v136)
					m.ExcVals[0] = uint64(v137)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
			if v157 == int32(1) {
				v160 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v160)
				v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				F_my_free(m, v162)
				mBase = m.M
				v164 = m.ExcPending
				if v164 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v170 = m.ExcPending
					if v170 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v9 + int32(3216)
					return
				}
			} else {
				m.G0 = v9 + int32(3216)
				return
			}
		}
	} else {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
		if v32 == int32(5) {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 124, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v41
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v41
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v41
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v45 | int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v37 + v41*int32(-28)
		} else {
		}
		F__Z10key_unpackP6StringP5TABLEP6st_key(m, v9+int32(24), l0, l1)
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			v136 = int32(m.ExcTag)
			v137 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
			if v140 == int32(1) {
				v143 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				F_my_free(m, v145)
				mBase = m.M
				v147 = m.ExcPending
				if v147 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v153 = m.ExcPending
					if v153 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v136)
						m.ExcVals[0] = uint64(v137)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v136)
					m.ExcVals[0] = uint64(v137)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
			v59 = F_strlen(m, l2)
			mBase = m.M
			if base.Ui32(int32(512)-v59) <= base.Ui32(v57) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(508) - v59
				v69 = F__ZN6String6appendEPKcm(m, v9+int32(24), int32(8861548), int32(3))
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					v136 = int32(m.ExcTag)
					v137 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
					if v140 == int32(1) {
						v143 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
						F_my_free(m, v145)
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v153 = m.ExcPending
							if v153 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v136)
								m.ExcVals[0] = uint64(v137)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v136)
							m.ExcVals[0] = uint64(v137)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
					v72 = v71
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
					if v73 != 0 {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
						if base.Ui32(v72) < base.Ui32(v74) {
							v83 = v73
							v85 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v83)), 0, 1))) = uint8(v85)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v89
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v88
							F_my_printf_error(m, int32(1062), l2, l3, v9+int32(16))
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								v136 = int32(m.ExcTag)
								v137 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
								if v140 == int32(1) {
									v143 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
									F_my_free(m, v145)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v136)
											m.ExcVals[0] = uint64(v137)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
								if v97 != int32(5) {
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 99, 1))))
									if v104&int32(64) == int32(0) {
										v112 = v102 + int32(28)
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v112
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 99, 1))))
											if v118&int32(64) == int32(0) {
												v112 = v112 + int32(28)
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(4294967297)
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 & int32(-2)
								}
								v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
								if v157 == int32(1) {
									v160 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v160)
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
									F_my_free(m, v162)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v170 = m.ExcPending
										if v170 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(3216)
										return
									}
								} else {
									m.G0 = v9 + int32(3216)
									return
								}
							}
						} else {
							v80 = F__ZN13Binary_string11realloc_rawEm(m, v9+int32(28), v72+int32(1))
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								v136 = int32(m.ExcTag)
								v137 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
								if v140 == int32(1) {
									v143 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
									F_my_free(m, v145)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v136)
											m.ExcVals[0] = uint64(v137)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
									return
								}
							} else {
								if v80 != 0 {
								} else {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
									v83 = v82
									v85 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v83)), 0, 1))) = uint8(v85)
								}
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v89
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v88
								F_my_printf_error(m, int32(1062), l2, l3, v9+int32(16))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									v136 = int32(m.ExcTag)
									v137 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
									if v140 == int32(1) {
										v143 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
										F_my_free(m, v145)
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v136)
												m.ExcVals[0] = uint64(v137)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v136)
											m.ExcVals[0] = uint64(v137)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
									if v97 != int32(5) {
									} else {
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
										v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 99, 1))))
										if v104&int32(64) == int32(0) {
											v112 = v102 + int32(28)
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v112
												v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
												v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 99, 1))))
												if v118&int32(64) == int32(0) {
													v112 = v112 + int32(28)
													continue
												} else {
													break
												}
												break
											}
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(4294967297)
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 & int32(-2)
									}
									v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
									if v157 == int32(1) {
										v160 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v160)
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
										F_my_free(m, v162)
										mBase = m.M
										v164 = m.ExcPending
										if v164 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v170 = m.ExcPending
											if v170 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v9 + int32(3216)
											return
										}
									} else {
										m.G0 = v9 + int32(3216)
										return
									}
								}
							}
						}
					} else {
						v80 = F__ZN13Binary_string11realloc_rawEm(m, v9+int32(28), v72+int32(1))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
							if v140 == int32(1) {
								v143 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
								F_my_free(m, v145)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
								return
							}
						} else {
							if v80 != 0 {
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
								v83 = v82
								v85 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v83)), 0, 1))) = uint8(v85)
							}
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v89
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v88
							F_my_printf_error(m, int32(1062), l2, l3, v9+int32(16))
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								v136 = int32(m.ExcTag)
								v137 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
								if v140 == int32(1) {
									v143 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
									F_my_free(m, v145)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v136)
											m.ExcVals[0] = uint64(v137)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
								if v97 != int32(5) {
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 99, 1))))
									if v104&int32(64) == int32(0) {
										v112 = v102 + int32(28)
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v112
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 99, 1))))
											if v118&int32(64) == int32(0) {
												v112 = v112 + int32(28)
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(4294967297)
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 & int32(-2)
								}
								v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
								if v157 == int32(1) {
									v160 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v160)
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
									F_my_free(m, v162)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v170 = m.ExcPending
										if v170 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(3216)
										return
									}
								} else {
									m.G0 = v9 + int32(3216)
									return
								}
							}
						}
					}
				}
			} else {
				v72 = v57
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				if v73 != 0 {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
					if base.Ui32(v72) < base.Ui32(v74) {
						v83 = v73
						v85 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v83)), 0, 1))) = uint8(v85)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v89
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v88
						F_my_printf_error(m, int32(1062), l2, l3, v9+int32(16))
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
							if v140 == int32(1) {
								v143 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
								F_my_free(m, v145)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
							if v97 != int32(5) {
							} else {
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 99, 1))))
								if v104&int32(64) == int32(0) {
									v112 = v102 + int32(28)
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v112
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
										v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 99, 1))))
										if v118&int32(64) == int32(0) {
											v112 = v112 + int32(28)
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(4294967297)
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 & int32(-2)
							}
							v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
							if v157 == int32(1) {
								v160 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v160)
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
								F_my_free(m, v162)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v170 = m.ExcPending
									if v170 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(3216)
									return
								}
							} else {
								m.G0 = v9 + int32(3216)
								return
							}
						}
					} else {
						v80 = F__ZN13Binary_string11realloc_rawEm(m, v9+int32(28), v72+int32(1))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
							if v140 == int32(1) {
								v143 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
								F_my_free(m, v145)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
								return
							}
						} else {
							if v80 != 0 {
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
								v83 = v82
								v85 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v83)), 0, 1))) = uint8(v85)
							}
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v89
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v88
							F_my_printf_error(m, int32(1062), l2, l3, v9+int32(16))
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								v136 = int32(m.ExcTag)
								v137 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
								if v140 == int32(1) {
									v143 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
									F_my_free(m, v145)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v136)
											m.ExcVals[0] = uint64(v137)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
								if v97 != int32(5) {
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 99, 1))))
									if v104&int32(64) == int32(0) {
										v112 = v102 + int32(28)
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v112
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 99, 1))))
											if v118&int32(64) == int32(0) {
												v112 = v112 + int32(28)
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(4294967297)
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 & int32(-2)
								}
								v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
								if v157 == int32(1) {
									v160 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v160)
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
									F_my_free(m, v162)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v170 = m.ExcPending
										if v170 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(3216)
										return
									}
								} else {
									m.G0 = v9 + int32(3216)
									return
								}
							}
						}
					}
				} else {
					v80 = F__ZN13Binary_string11realloc_rawEm(m, v9+int32(28), v72+int32(1))
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						v136 = int32(m.ExcTag)
						v137 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
						if v140 == int32(1) {
							v143 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
							F_my_free(m, v145)
							mBase = m.M
							v147 = m.ExcPending
							if v147 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v153 = m.ExcPending
								if v153 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v136)
								m.ExcVals[0] = uint64(v137)
								m.ExcPending = 1
							}
							return
						}
					} else {
						if v80 != 0 {
						} else {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
							v83 = v82
							v85 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v83)), 0, 1))) = uint8(v85)
						}
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v89
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v88
						F_my_printf_error(m, int32(1062), l2, l3, v9+int32(16))
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
							if v140 == int32(1) {
								v143 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v143)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
								F_my_free(m, v145)
								mBase = m.M
								v147 = m.ExcPending
								if v147 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
							if v97 != int32(5) {
							} else {
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 99, 1))))
								if v104&int32(64) == int32(0) {
									v112 = v102 + int32(28)
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v112
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
										v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 99, 1))))
										if v118&int32(64) == int32(0) {
											v112 = v112 + int32(28)
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(4294967297)
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v130 & int32(-2)
							}
							v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
							if v157 == int32(1) {
								v160 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v160)
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
								F_my_free(m, v162)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v170 = m.ExcPending
									if v170 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(3216)
									return
								}
							} else {
								m.G0 = v9 + int32(3216)
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v14 == int32(0) {
		v17 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v17
		return v17
	} else {
		v22 = l2 + int32(1)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
		if base.I32_extend8_s(v14) < int32(0) {
			if base.Ui32(v22) < base.Ui32(l0+v24) {
				v42 = v24
				v43 = v22
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
				v52 = v43 + int32(1)
				v53 = v42
				v55 = v46 | v14<<(uint(int32(8))%32)&int32(32512)
				v57 = v55 - int32(1)
				v58 = v57 + v52
				v59 = l0 + v53
				if base.Ui32(v59) <= base.Ui32(v58) {
					v61 = v59 - v52
					if v61 != 0 {
						base.MemoryCopy(m, l1, v52, v61)
					} else {
					}
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
					v65 = v63 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v65
					v67 = F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m(m, l4, v65, l0, l8)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						if v67 == int32(0) {
							v136 = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136
							return int32(0)
						} else {
							v71 = v57 - v61
							if v71 != 0 {
								base.MemoryCopy(m, l1+v61, l0, v71)
							} else {
							}
							v74 = l1 + v57
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v74
							F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m, v74, l3, l7)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 2, 2))))
								v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+v78<<(uint(int32(1))%32))), 4, 2))))
								v84 = v82 & int32(16383)
								if base.Ui32(int32(65536)) <= base.Ui32(v57+v84) {
									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8609027), int32(8705381), int32(1450))
									mBase = m.M
									v149 = m.ExcPending
									if v149 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
									if base.Ui32(v89) <= base.Ui32(v84+v71) {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8715753), int32(8705381), int32(1451))
										mBase = m.M
										v154 = m.ExcPending
										if v154 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v92 = l0 + v71
										if v84 != 0 {
											base.MemoryCopy(m, v74, v92, v84)
										} else {
										}
										return v84 + v92
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v58
					F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m, v58, l3, l7)
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						return int32(0)
					} else {
						v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 2, 2))))
						v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+v99<<(uint(int32(1))%32))), 4, 2))))
						v106 = v57 + v103&int32(16383)
						v107 = v52 + v106
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
						v110 = l0 + v109
						if base.Ui32(v110) <= base.Ui32(v107) {
							v112 = v110 - v52
							if v112 != 0 {
								base.MemoryCopy(m, l1, v52, v112)
							} else {
							}
							v114 = l1 + v57
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v114
							F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m, v114, l3, l7)
							mBase = m.M
							v117 = m.ExcPending
							if v117 != 0 {
								return int32(0)
							} else {
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
								v120 = v118 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v120
								v122 = F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m(m, l4, v120, l0, l8)
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return int32(0)
								} else {
									if v122 == int32(0) {
										v136 = v52
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136
										return int32(0)
									} else {
										v126 = v106 - v112
										if v126 != 0 {
											base.MemoryCopy(m, l1+v112, l0, v126)
										} else {
										}
										v134 = l0 + v126
										return v134
									}
								}
							}
						} else {
							v134 = v107
							return v134
						}
					}
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
				v32 = v30 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v32
				v34 = F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m(m, l4, v32, l0, l8)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					if v34 == int32(0) {
						v136 = v22
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136
						return int32(0)
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
						v42 = v41
						v43 = l0
						v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
						v52 = v43 + int32(1)
						v53 = v42
						v55 = v46 | v14<<(uint(int32(8))%32)&int32(32512)
						v57 = v55 - int32(1)
						v58 = v57 + v52
						v59 = l0 + v53
						if base.Ui32(v59) <= base.Ui32(v58) {
							v61 = v59 - v52
							if v61 != 0 {
								base.MemoryCopy(m, l1, v52, v61)
							} else {
							}
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							v65 = v63 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v65
							v67 = F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m(m, l4, v65, l0, l8)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return int32(0)
							} else {
								if v67 == int32(0) {
									v136 = v52
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136
									return int32(0)
								} else {
									v71 = v57 - v61
									if v71 != 0 {
										base.MemoryCopy(m, l1+v61, l0, v71)
									} else {
									}
									v74 = l1 + v57
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v74
									F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m, v74, l3, l7)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 2, 2))))
										v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+v78<<(uint(int32(1))%32))), 4, 2))))
										v84 = v82 & int32(16383)
										if base.Ui32(int32(65536)) <= base.Ui32(v57+v84) {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8609027), int32(8705381), int32(1450))
											mBase = m.M
											v149 = m.ExcPending
											if v149 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
											if base.Ui32(v89) <= base.Ui32(v84+v71) {
												F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8715753), int32(8705381), int32(1451))
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v92 = l0 + v71
												if v84 != 0 {
													base.MemoryCopy(m, v74, v92, v84)
												} else {
												}
												return v84 + v92
											}
										}
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v58
							F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m, v58, l3, l7)
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								return int32(0)
							} else {
								v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 2, 2))))
								v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+v99<<(uint(int32(1))%32))), 4, 2))))
								v106 = v57 + v103&int32(16383)
								v107 = v52 + v106
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
								v110 = l0 + v109
								if base.Ui32(v110) <= base.Ui32(v107) {
									v112 = v110 - v52
									if v112 != 0 {
										base.MemoryCopy(m, l1, v52, v112)
									} else {
									}
									v114 = l1 + v57
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v114
									F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m, v114, l3, l7)
									mBase = m.M
									v117 = m.ExcPending
									if v117 != 0 {
										return int32(0)
									} else {
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										v120 = v118 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v120
										v122 = F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m(m, l4, v120, l0, l8)
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											if v122 == int32(0) {
												v136 = v52
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136
												return int32(0)
											} else {
												v126 = v106 - v112
												if v126 != 0 {
													base.MemoryCopy(m, l1+v112, l0, v126)
												} else {
												}
												v134 = l0 + v126
												return v134
											}
										}
									}
								} else {
									v134 = v107
									return v134
								}
							}
						}
					}
				}
			}
		} else {
			v52 = v22
			v53 = v24
			v55 = v14
			v57 = v55 - int32(1)
			v58 = v57 + v52
			v59 = l0 + v53
			if base.Ui32(v59) <= base.Ui32(v58) {
				v61 = v59 - v52
				if v61 != 0 {
					base.MemoryCopy(m, l1, v52, v61)
				} else {
				}
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
				v65 = v63 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v65
				v67 = F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m(m, l4, v65, l0, l8)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return int32(0)
				} else {
					if v67 == int32(0) {
						v136 = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136
						return int32(0)
					} else {
						v71 = v57 - v61
						if v71 != 0 {
							base.MemoryCopy(m, l1+v61, l0, v71)
						} else {
						}
						v74 = l1 + v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v74
						F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m, v74, l3, l7)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 2, 2))))
							v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+v78<<(uint(int32(1))%32))), 4, 2))))
							v84 = v82 & int32(16383)
							if base.Ui32(int32(65536)) <= base.Ui32(v57+v84) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8609027), int32(8705381), int32(1450))
								mBase = m.M
								v149 = m.ExcPending
								if v149 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
								if base.Ui32(v89) <= base.Ui32(v84+v71) {
									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8715753), int32(8705381), int32(1451))
									mBase = m.M
									v154 = m.ExcPending
									if v154 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v92 = l0 + v71
									if v84 != 0 {
										base.MemoryCopy(m, v74, v92, v84)
									} else {
									}
									return v84 + v92
								}
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v58
				F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m, v58, l3, l7)
				mBase = m.M
				v98 = m.ExcPending
				if v98 != 0 {
					return int32(0)
				} else {
					v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 2, 2))))
					v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+v99<<(uint(int32(1))%32))), 4, 2))))
					v106 = v57 + v103&int32(16383)
					v107 = v52 + v106
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
					v110 = l0 + v109
					if base.Ui32(v110) <= base.Ui32(v107) {
						v112 = v110 - v52
						if v112 != 0 {
							base.MemoryCopy(m, l1, v52, v112)
						} else {
						}
						v114 = l1 + v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v114
						F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m, v114, l3, l7)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							return int32(0)
						} else {
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							v120 = v118 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v120
							v122 = F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m(m, l4, v120, l0, l8)
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return int32(0)
							} else {
								if v122 == int32(0) {
									v136 = v52
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136
									return int32(0)
								} else {
									v126 = v106 - v112
									if v126 != 0 {
										base.MemoryCopy(m, l1+v112, l0, v126)
									} else {
									}
									v134 = l0 + v126
									return v134
								}
							}
						}
					} else {
						v134 = v107
						return v134
					}
				}
			}
		}
	}
}
func F__Z18rtr_clean_rtr_infoP8rtr_infob(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int64
	_ = v118
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int64
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v257 int64
	_ = v257
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v305 int64
	_ = v305
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v317 int64
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v341 int64
	_ = v341
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v366 int64
	_ = v366
	v3 = int32(0)
	if l0 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4)))
	v16 = F___pthread_mutex_lock(m, v13+int32(4))
	mBase = m.M
	goto L5
L4:
	;
	goto L5
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v17 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v105 != 0 {
		goto L41
	} else {
		goto L42
	}
L7:
	;
	v22 = v17
	goto L8
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v29 != v30 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v29 != 0 {
		goto L30
	} else {
		goto L31
	}
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(16))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v30 - int32(32)
	if v34 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
	if v38 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	goto L15
L15:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v68 != 0 {
		v22 = v68
		goto L8
	} else {
		goto L29
	}
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 40, 4)))
	if v51 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	F_dlfree(m, v38)
	mBase = m.M
	goto L16
L18:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v42 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v46 = F_malloc_usable_size(m, v38)
	mBase = m.M
	v49 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v46))
	goto L17
L20:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v51, int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	if v34 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	return
L24:
	;
	goto L22
L25:
	;
	goto L15
L26:
	;
	F_dlfree(m, v34)
	mBase = m.M
	goto L25
L27:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v58 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v62 = F_malloc_usable_size(m, v34)
	mBase = m.M
	v65 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v62))
	goto L26
L29:
	;
	goto L6
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v29
	if v29 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	if v22 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L33:
	;
	goto L32
L34:
	;
	F_dlfree(m, v29)
	mBase = m.M
	goto L33
L35:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v73 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v77 = F_malloc_usable_size(m, v29)
	mBase = m.M
	v80 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v77))
	goto L34
L37:
	;
	goto L6
L38:
	;
	F_dlfree(m, v22)
	mBase = m.M
	goto L37
L39:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v85 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v89 = F_malloc_usable_size(m, v22)
	mBase = m.M
	v92 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v89))
	goto L38
L41:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v106 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v135 != 0 {
		goto L55
	} else {
		goto L56
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v106
	if v106 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	goto L46
L46:
	;
	if v105 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	goto L46
L48:
	;
	F_dlfree(m, v106)
	mBase = m.M
	goto L47
L49:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v111 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v115 = F_malloc_usable_size(m, v106)
	mBase = m.M
	v118 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v115))
	goto L48
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L43
L52:
	;
	F_dlfree(m, v105)
	mBase = m.M
	goto L51
L53:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v123 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v127 = F_malloc_usable_size(m, v105)
	mBase = m.M
	v130 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v127))
	goto L52
L55:
	;
	v136 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v136
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 41, 1))) = uint8(v136)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 40, 1))) = uint8(v136)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4))) = v146
	goto L57
L56:
	;
	goto L57
L57:
	;
	if v12 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	if v150 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L94
	}
L61:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4)))
	v271 = F___pthread_mutex_unlock(m, v268+int32(4))
	mBase = m.M
	goto L60
L62:
	;
	v155 = v150
	v157 = v149
	v159 = v3
	goto L63
L63:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	if l0 != v162 {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	if v232 == int32(0) {
		goto L61
	} else {
		goto L86
	}
L65:
	;
	goto L64
L66:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	if v225 != 0 {
		v155 = v225
		v157 = v219
		v159 = v222
		goto L63
	} else {
		goto L85
	}
L67:
	;
	v219 = v155
	v222 = v159
	goto L66
L68:
	;
	goto L69
L69:
	;
	v164 = int32(0)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	if v165 == v164 {
		v183 = v164
		goto L70
	} else {
		goto L71
	}
L70:
	;
	if v183 == v157 {
		v211 = v159
		goto L78
	} else {
		goto L79
	}
L71:
	;
	v170 = v165
	goto L72
L72:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	if l0 != v177 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v183 = v164
	goto L70
L74:
	;
	v183 = v170
	goto L70
L75:
	;
	goto L76
L76:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	if v179 != 0 {
		v170 = v179
		goto L72
	} else {
		goto L77
	}
L77:
	;
	goto L73
L78:
	;
	if v183 == int32(0) {
		v232 = v211
		goto L65
	} else {
		goto L84
	}
L79:
	;
	v192 = v157
	goto L80
L80:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	if v199 != v183 {
		v192 = v199
		goto L80
	} else {
		goto L82
	}
L81:
	;
	if v157 == v192 {
		v211 = v159
		goto L78
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = v159
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v183
	v211 = v203
	goto L78
L84:
	;
	v219 = v183
	v222 = v211
	goto L66
L85:
	;
	v232 = v222
	goto L65
L86:
	;
	v243 = v232
	goto L87
L87:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	if v243 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	goto L61
L89:
	;
	if v246 != 0 {
		v243 = v246
		goto L87
	} else {
		goto L93
	}
L90:
	;
	F_dlfree(m, v243)
	mBase = m.M
	goto L89
L91:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v250 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v254 = F_malloc_usable_size(m, v243)
	mBase = m.M
	v257 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v254))
	goto L90
L93:
	;
	goto L88
L94:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v283 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	if v284 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	if v105 != 0 {
		goto L124
	} else {
		goto L125
	}
L98:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v284)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L23
	} else {
		goto L101
	}
L99:
	;
	v291 = v283
	goto L100
L100:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4)))
	if v292 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = int32(0)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v291 = v290
	goto L100
L102:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	if v293 != 0 {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	v321 = v291
	goto L104
L104:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(12))), 0, 4)))
	goto L117
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4))) = v293
	if v293 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	goto L107
L107:
	;
	if v292 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L108:
	;
	goto L107
L109:
	;
	F_dlfree(m, v293)
	mBase = m.M
	goto L108
L110:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v298 == int32(0) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v302 = F_malloc_usable_size(m, v293)
	mBase = m.M
	v305 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v302))
	goto L109
L112:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v321 = v319
	goto L104
L113:
	;
	F_dlfree(m, v292)
	mBase = m.M
	goto L112
L114:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v310 == int32(0) {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v314 = F_malloc_usable_size(m, v292)
	mBase = m.M
	v317 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v314))
	goto L113
L116:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v330 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L117:
	;
	goto L119
L119:
	;
	goto L116
L120:
	;
	goto L97
L121:
	;
	F_dlfree(m, v330)
	mBase = m.M
	goto L120
L122:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v334 == int32(0) {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v338 = F_malloc_usable_size(m, v330)
	mBase = m.M
	v341 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v338))
	goto L121
L124:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(12))), 0, 4)))
	goto L128
L125:
	;
	goto L126
L126:
	;
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 86, 1))))
	if v353 != int32(1) {
		goto L1
	} else {
		goto L131
	}
L127:
	;
	goto L126
L128:
	;
	goto L130
L130:
	;
	goto L127
L131:
	;
	if l0 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	goto L1
L133:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L132
L134:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v359 == int32(0) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v363 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v366 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v363))
	goto L133
}
