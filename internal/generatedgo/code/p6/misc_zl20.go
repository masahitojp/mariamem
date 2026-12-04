package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32) {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 396, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4)))
	F__ZL13add_key_fieldP4JOINPP9KEY_FIELDjP14Item_bool_funcP5FieldbPP4ItemjyPP14SARGABLE_PARAMj(m, l0, l1, l2, l3, v18, l5, l6, l7, l8, l9, l10)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 808, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	if v23 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v28 = v23 + int32(132)
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 144, 1))))
	if v29 == int32(1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v33 = v32
	goto L9
L8:
	;
	v33 = v28
	goto L9
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v39 = v34
	goto L10
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v48 == int32(0) {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 396, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v48)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 152, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 144, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, v18, v55)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	if v58 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	F__ZL13add_key_fieldP4JOINPP9KEY_FIELDjP14Item_bool_funcP5FieldbPP4ItemjyPP14SARGABLE_PARAMj(m, l0, l1, l2, l3, v55, l5, l6, l7, l8, l9, l10)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L1
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v39 = v64
	goto L10
L18:
	;
	goto L17
}
func F__ZL20binlog_discover_inityy(m *base.Module, l0 int64, l1 int64) {
	mBase := m.M
	_ = mBase
	var v1 int64
	_ = v1
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	v1 = l0
	v4 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8))), uint64(v1))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589728), int32(0), 8))), uint64(v1))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589344, 0, 8))) = l1
	v11 = int32(27589428)
	v12 = F___pthread_mutex_lock(m, v11)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v1
	v16 = F___pthread_mutex_unlock(m, v11)
	mBase = m.M
	return
}
func F__ZL20buffer_pool_dump_nowP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v5 == int32(0) {
		return
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
		if v9 != 0 {
			return
		} else {
			v11 = F___pthread_mutex_unlock(m, int32(27406416))
			mBase = m.M
			F__Z14buf_dump_startv(m)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				v15 = F___pthread_mutex_lock(m, int32(27406416))
				mBase = m.M
				return
			}
		}
	}
}
func F__ZL20drop_server_internalP3THDP21st_lex_server_options(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v23 int64
	_ = v23
	var v27 int64
	_ = v27
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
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
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	v9 = m.G0
	v11 = v9 - int32(1312)
	m.G0 = v11
	base.MemoryFill(m, v11+int32(8), int32(0), int32(1304))
	v18 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 586, 1))) = uint8(v18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 564, 4))) = int32(13)
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16836552, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 8))) = v23
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 8))) = v23
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 8))) = v27
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v11+int32(764), int32(2), base.I32_wrap_i64(v27), base.I32_wrap_i64(v23), int32(4), v18, int32(8595252), int32(2687))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		return int32(0)
	} else {
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
		v49 = F_my_hash_search(m, int32(27479272), v45, v48)
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return int32(0)
		} else {
			if v49 == int32(0) {
				v151 = int32(1477)
				m.G0 = v11 + int32(1312)
				return v151
			} else {
				v55 = F_my_hash_delete(m, int32(27479272), v49)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					v61 = F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej(m, l0, v11+int32(8), int32(13), int32(2048))
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						if v61 != 0 {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 588, 4)))
							if base.Ui32(int32(9)) <= base.Ui32(v64) {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 684, 4)))
								if v67 != int32(64) {
									v94 = v63 + int32(312)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 340, 4))) = v94
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 336, 4))) = v94
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
									if v97 != 0 {
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 120, 4)))
										m.T0[v100].(func(*base.Module, int32, int32))(m, v97, int32(0))
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											return int32(0)
										} else {
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 116, 4)))
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 48, 4)))
											v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, v104, v107, v110, v112)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												v117 = int32(1477)
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 116, 4)))
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
												v126 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v119, v120, int32(0), v124, int32(-1))
												mBase = m.M
												v127 = m.ExcPending
												if v127 != 0 {
													return int32(0)
												} else {
													switch v126 - int32(120) {
													case 0, 17:
														v146 = v117
														F__Z18close_mysql_tablesP3THD(m, l0)
														mBase = m.M
														v150 = m.ExcPending
														if v150 != 0 {
															return int32(0)
														} else {
															v151 = v146
															m.G0 = v11 + int32(1312)
															return v151
														}
													case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
														v138 = v126
														v139 = v117
														v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
														v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
														v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 40, 4)))
														m.T0[v143].(func(*base.Module, int32, int32, int32))(m, v140, v138, int32(0))
														mBase = m.M
														v145 = m.ExcPending
														if v145 != 0 {
															return int32(0)
														} else {
															v146 = v139
															F__Z18close_mysql_tablesP3THD(m, l0)
															mBase = m.M
															v150 = m.ExcPending
															if v150 != 0 {
																return int32(0)
															} else {
																v151 = v146
																m.G0 = v11 + int32(1312)
																return v151
															}
														}
													default:
														if v126 != 0 {
															v138 = v126
															v139 = v117
															v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
															v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
															v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 40, 4)))
															m.T0[v143].(func(*base.Module, int32, int32, int32))(m, v140, v138, int32(0))
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																return int32(0)
															} else {
																v146 = v139
																F__Z18close_mysql_tablesP3THD(m, l0)
																mBase = m.M
																v150 = m.ExcPending
																if v150 != 0 {
																	return int32(0)
																} else {
																	v151 = v146
																	m.G0 = v11 + int32(1312)
																	return v151
																}
															}
														} else {
															v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
															v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
															v133 = F__ZN7handler13ha_delete_rowEPKh(m, v131, v132)
															mBase = m.M
															v134 = m.ExcPending
															if v134 != 0 {
																return int32(0)
															} else {
																if v133 == int32(0) {
																	v146 = int32(0)
																	F__Z18close_mysql_tablesP3THD(m, l0)
																	mBase = m.M
																	v150 = m.ExcPending
																	if v150 != 0 {
																		return int32(0)
																	} else {
																		v151 = v146
																		m.G0 = v11 + int32(1312)
																		return v151
																	}
																} else {
																	v138 = v133
																	v139 = v133
																	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
																	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
																	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 40, 4)))
																	m.T0[v143].(func(*base.Module, int32, int32, int32))(m, v140, v138, int32(0))
																	mBase = m.M
																	v145 = m.ExcPending
																	if v145 != 0 {
																		return int32(0)
																	} else {
																		v146 = v139
																		F__Z18close_mysql_tablesP3THD(m, l0)
																		mBase = m.M
																		v150 = m.ExcPending
																		if v150 != 0 {
																			return int32(0)
																		} else {
																			v151 = v146
																			m.G0 = v11 + int32(1312)
																			return v151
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
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 116, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 48, 4)))
										v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, v104, v107, v110, v112)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											return int32(0)
										} else {
											v117 = int32(1477)
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 116, 4)))
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
											v126 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v119, v120, int32(0), v124, int32(-1))
											mBase = m.M
											v127 = m.ExcPending
											if v127 != 0 {
												return int32(0)
											} else {
												switch v126 - int32(120) {
												case 0, 17:
													v146 = v117
													F__Z18close_mysql_tablesP3THD(m, l0)
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														v151 = v146
														m.G0 = v11 + int32(1312)
														return v151
													}
												case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
													v138 = v126
													v139 = v117
													v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
													v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
													v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 40, 4)))
													m.T0[v143].(func(*base.Module, int32, int32, int32))(m, v140, v138, int32(0))
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														return int32(0)
													} else {
														v146 = v139
														F__Z18close_mysql_tablesP3THD(m, l0)
														mBase = m.M
														v150 = m.ExcPending
														if v150 != 0 {
															return int32(0)
														} else {
															v151 = v146
															m.G0 = v11 + int32(1312)
															return v151
														}
													}
												default:
													if v126 != 0 {
														v138 = v126
														v139 = v117
														v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
														v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
														v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 40, 4)))
														m.T0[v143].(func(*base.Module, int32, int32, int32))(m, v140, v138, int32(0))
														mBase = m.M
														v145 = m.ExcPending
														if v145 != 0 {
															return int32(0)
														} else {
															v146 = v139
															F__Z18close_mysql_tablesP3THD(m, l0)
															mBase = m.M
															v150 = m.ExcPending
															if v150 != 0 {
																return int32(0)
															} else {
																v151 = v146
																m.G0 = v11 + int32(1312)
																return v151
															}
														}
													} else {
														v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
														v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
														v133 = F__ZN7handler13ha_delete_rowEPKh(m, v131, v132)
														mBase = m.M
														v134 = m.ExcPending
														if v134 != 0 {
															return int32(0)
														} else {
															if v133 == int32(0) {
																v146 = int32(0)
																F__Z18close_mysql_tablesP3THD(m, l0)
																mBase = m.M
																v150 = m.ExcPending
																if v150 != 0 {
																	return int32(0)
																} else {
																	v151 = v146
																	m.G0 = v11 + int32(1312)
																	return v151
																}
															} else {
																v138 = v133
																v139 = v133
																v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
																v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
																v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 40, 4)))
																m.T0[v143].(func(*base.Module, int32, int32, int32))(m, v140, v138, int32(0))
																mBase = m.M
																v145 = m.ExcPending
																if v145 != 0 {
																	return int32(0)
																} else {
																	v146 = v139
																	F__Z18close_mysql_tablesP3THD(m, l0)
																	mBase = m.M
																	v150 = m.ExcPending
																	if v150 != 0 {
																		return int32(0)
																	} else {
																		v151 = v146
																		m.G0 = v11 + int32(1312)
																		return v151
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
									v70 = m.G1
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(1)
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 344, 4)))
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 352, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v78
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v77
									F_my_error(m, int32(1728), int32(0), v11)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										v88 = m.G1
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(368))), 0, 4)))
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v151 = v92
										m.G0 = v11 + int32(1312)
										return v151
									}
								}
							} else {
								v70 = m.G1
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(1)
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 344, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 352, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v78
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v77
								F_my_error(m, int32(1728), int32(0), v11)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									v88 = m.G1
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(368))), 0, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
									v151 = v92
									m.G0 = v11 + int32(1312)
									return v151
								}
							}
						} else {
							v88 = m.G1
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(368))), 0, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
							v151 = v92
							m.G0 = v11 + int32(1312)
							return v151
						}
					}
				}
			}
		}
	}
}
func F__ZL20emb_flush_use_resultP8st_mysqlc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 552, 4)))
	if v4 != 0 {
		F_free_rows(m, v4)
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 552, 4))) = int32(0)
			return
		}
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 556, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 556, 4))) = v11
			F_free_rows(m, v9)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZL20execute_rename_tableP3THDP16st_ddl_log_entryP7handlerPK25st_mysql_const_lex_stringS7_S7_S7_jPcS8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int64
	_ = v344
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	v15 = m.G0
	v17 = v15 - int32(1088)
	m.G0 = v17
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v20 != int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v53 = F__Z24get_hlindex_keys_by_openP3THDPK25st_mysql_const_lex_stringS3_PKcPjS6_(m, l0, l2, l3, l7, v17+int32(1084), v17+int32(1080))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L11
	}
L2:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v38 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, l7, int32(512), v35, v36, int32(8953159), l6)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L5
	} else {
		goto L8
	}
L3:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if v23&int64(67108864) != int64(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	F__Z31build_lower_case_table_filenamePcmPK25st_mysql_const_lex_stringS2_j(m, l7, l2, l3, l6)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return
L6:
	;
	F__Z31build_lower_case_table_filenamePcmPK25st_mysql_const_lex_stringS2_j(m, l8, l4, l5, int32(0))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v47 = int32(0)
	v48 = int32(0)
	goto L1
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v45 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, l8, int32(512), v41, v42, int32(8953159), int32(0))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v47 = v38
	v48 = v45
	goto L1
L10:
	;
	v338 = F__ZN7handler15ha_rename_tableEPKcS1_(m, l1, l7, l8)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L5
	} else {
		goto L86
	}
L11:
	;
	if v53 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v56 = v17 + int32(560)
	if (v56^l7)&int32(3) != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v171 = v17 + int32(32)
	if (v171^l8)&int32(3) != 0 {
		goto L49
	} else {
		goto L50
	}
L14:
	;
	v169 = v164
	goto L13
L15:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))) = uint8(v142)
	if v142&int32(255) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L16:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 1))))
	v140 = v56
	v141 = l7
	v142 = v62
	goto L15
L17:
	;
	goto L18
L18:
	;
	if l7&int32(3) == int32(0) {
		v111 = v56
		v112 = l7
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v119 = int32(-2139062144)
	if (int32(16843008)-v116|v116)&v119 != v119 {
		v140 = v111
		v141 = v112
		v142 = v116
		goto L15
	} else {
		goto L36
	}
L20:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))) = uint8(v67)
	if v67 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v169 = v56
	goto L13
L22:
	;
	goto L23
L23:
	;
	v72 = v17 + int32(561)
	v74 = l7 + int32(1)
	if v74&int32(3) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v111 = v72
	v112 = v74
	goto L19
L25:
	;
	goto L26
L26:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v79)
	if v79 == int32(0) {
		v164 = v72
		goto L14
	} else {
		goto L27
	}
L27:
	;
	v84 = v17 + int32(562)
	v86 = l7 + int32(2)
	if v86&int32(3) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v111 = v84
	v112 = v86
	goto L19
L29:
	;
	goto L30
L30:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v91)
	if v91 == int32(0) {
		v164 = v84
		goto L14
	} else {
		goto L31
	}
L31:
	;
	v95 = int32(3)
	v96 = v17 + int32(563)
	v98 = l7 + v95
	if v98&v95 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v111 = v96
	v112 = v98
	goto L19
L33:
	;
	goto L34
L34:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v103)
	if v103 == int32(0) {
		v164 = v96
		goto L14
	} else {
		goto L35
	}
L35:
	;
	v111 = v17 + int32(564)
	v112 = l7 + int32(4)
	goto L19
L36:
	;
	v123 = v111
	v124 = v112
	v125 = v116
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v125
	v128 = int32(4)
	v129 = v123 + v128
	v132 = v124 + v128
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v136 = int32(-2139062144)
	if (int32(16843008)-v133|v133)&v136 == v136 {
		v123 = v129
		v124 = v132
		v125 = v133
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v140 = v129
	v141 = v132
	v142 = v133
	goto L15
L39:
	;
	goto L38
L40:
	;
	v169 = v140
	goto L13
L41:
	;
	goto L42
L42:
	;
	v153 = v141 + int32(1)
	v154 = v140
	goto L43
L43:
	;
	v155 = int32(1)
	v156 = v154 + v155
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v157)
	if v157 != 0 {
		v153 = v153 + v155
		v154 = v156
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v164 = v156
	goto L14
L45:
	;
	goto L44
L46:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1084, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1080, 4)))
	if base.Ui32(v286) <= base.Ui32(v285) {
		goto L10
	} else {
		goto L79
	}
L47:
	;
	v284 = v279
	goto L46
L48:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v257)
	if v257&int32(255) == int32(0) {
		goto L73
	} else {
		goto L74
	}
L49:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 1))))
	v255 = v171
	v256 = l8
	v257 = v177
	goto L48
L50:
	;
	goto L51
L51:
	;
	if l8&int32(3) == int32(0) {
		v226 = v171
		v227 = l8
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v234 = int32(-2139062144)
	if (int32(16843008)-v231|v231)&v234 != v234 {
		v255 = v226
		v256 = v227
		v257 = v231
		goto L48
	} else {
		goto L69
	}
L53:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))) = uint8(v182)
	if v182 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v284 = v171
	goto L46
L55:
	;
	goto L56
L56:
	;
	v187 = v17 + int32(33)
	v189 = l8 + int32(1)
	if v189&int32(3) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v226 = v187
	v227 = v189
	goto L52
L58:
	;
	goto L59
L59:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v194)
	if v194 == int32(0) {
		v279 = v187
		goto L47
	} else {
		goto L60
	}
L60:
	;
	v199 = v17 + int32(34)
	v201 = l8 + int32(2)
	if v201&int32(3) == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v226 = v199
	v227 = v201
	goto L52
L62:
	;
	goto L63
L63:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v206)
	if v206 == int32(0) {
		v279 = v199
		goto L47
	} else {
		goto L64
	}
L64:
	;
	v210 = int32(3)
	v211 = v17 + int32(35)
	v213 = l8 + v210
	if v213&v210 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v226 = v211
	v227 = v213
	goto L52
L66:
	;
	goto L67
L67:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))) = uint8(v218)
	if v218 == int32(0) {
		v279 = v211
		goto L47
	} else {
		goto L68
	}
L68:
	;
	v226 = v17 + int32(36)
	v227 = l8 + int32(4)
	goto L52
L69:
	;
	v238 = v226
	v239 = v227
	v240 = v231
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v240
	v243 = int32(4)
	v244 = v238 + v243
	v247 = v239 + v243
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v251 = int32(-2139062144)
	if (int32(16843008)-v248|v248)&v251 == v251 {
		v238 = v244
		v239 = v247
		v240 = v248
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v255 = v244
	v256 = v247
	v257 = v248
	goto L48
L72:
	;
	goto L71
L73:
	;
	v284 = v255
	goto L46
L74:
	;
	goto L75
L75:
	;
	v268 = v256 + int32(1)
	v269 = v255
	goto L76
L76:
	;
	v270 = int32(1)
	v271 = v269 + v270
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))) = uint8(v272)
	if v272 != 0 {
		v268 = v268 + v270
		v269 = v271
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v279 = v271
	goto L47
L78:
	;
	goto L77
L79:
	;
	v288 = v285
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v288
	v303 = int32(16)
	v307 = F_my_snprintf(m, v169, v303, int32(8428829), v17+v303)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L5
	} else {
		goto L82
	}
L81:
	;
	goto L10
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v288
	v312 = F_my_snprintf(m, v284, int32(16), int32(8428829), v17)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L5
	} else {
		goto L83
	}
L83:
	;
	v318 = F__ZN7handler15ha_rename_tableEPKcS1_(m, l1, v17+int32(560), v17+int32(32))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L5
	} else {
		goto L84
	}
L84:
	;
	v321 = v288 + int32(1)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1080, 4)))
	if base.Ui32(v321) < base.Ui32(v322) {
		v288 = v321
		goto L80
	} else {
		goto L85
	}
L85:
	;
	goto L81
L86:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v341 != int32(2) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v369 = F_access(m, l7, int32(0))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L5
	} else {
		goto L95
	}
L88:
	;
	v364 = F___stpcpy(m, l7+v47, int32(27401568))
	mBase = m.M
	goto L93
L89:
	;
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if v344&int64(67108864) != int64(0) {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v353 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, l7, int32(512), v350, v351, int32(27401568), l6)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L5
	} else {
		goto L91
	}
L91:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v360 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, l8, int32(512), v356, v357, int32(27401568), int32(0))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L5
	} else {
		goto L92
	}
L92:
	;
	goto L87
L93:
	;
	v367 = F___stpcpy(m, l8+v48, int32(27401568))
	mBase = m.M
	goto L94
L94:
	;
	goto L87
L95:
	;
	if v369 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v374 = F_my_rename(m, l7, l8, int32(16))
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L5
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	m.G0 = v17 + int32(1088)
	return
L99:
	;
	goto L98
}
func F__ZL20mem_heap_create_funcmm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	if l0 != 0 {
		v4 = l0
	} else {
		v4 = int32(64)
	}
	v6 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v4, int32(0))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 8))) = int64(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v6
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v6
		} else {
		}
		return v6
	}
}
func F__ZL20pagecache_stats_funcP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v25 int32
	_ = v25
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v59 int32
	_ = v59
	v6, v6__h = 0x0, 0x0
	v9 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396112, 0, 4)))
	if v12 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396096, 0, 4)))
		v17 = v14 + int32(208)
		v19 = v9
		v20 = v9
		v21 = v12
		v22, v22__h = v6, v6__h
		v23, v23__h = v6, v6__h
		v24, v24__h = v6, v6__h
		for {
			v25 = int32(0)
			v27, v27__h, v32, v32__h = base.Simd_p_fx315(m, v17, v17-int32(16), v24, v24__h, v23, v23__h)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(20))), 0, 4)))
			v36 = v35 + v20
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(156))), 0, 4)))
			v40 = v39 + v19
			v44, v44__h = base.Simd_p_v128_load64_zero(m, v17-int32(164), v25)
			v45, v45__h = base.Simd_p_i32x4_add(v44, v44__h, v22, v22__h)
			v49 = v21 - int32(1)
			if v49 != 0 {
				v17 = v17 + int32(312)
				v19 = v40
				v20 = v36
				v21 = v49
				v22, v22__h = v45, v45__h
				v23, v23__h = v32, v32__h
				v24, v24__h = v27, v27__h
				continue
			} else {
				break
			}
			break
		}
		v52 = v40
		v53 = v36
		v55, v55__h = v45, v45__h
		v56, v56__h = v32, v32__h
		v57, v57__h = v27, v27__h
	} else {
		v52 = v9
		v53 = v9
		v55, v55__h = v6, v6__h
		v56, v56__h = v6, v6__h
		v57, v57__h = v6, v6__h
	}
	v59 = int32(0)
	base.Simd_p_v128_store(m, int32(27396344), v59, v57, v57__h)
	base.Simd_p_v128_store(m, int32(27396328), v59, v56, v56__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396324, 0, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396320, 0, 4))) = v52
	base.Simd_p_v128_store64_lane(m, v59, int32(27396312), v59, v55, v55__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(18546112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(7)
	return v59
}
func F__ZL20plugin_do_initializeP13st_plugin_intRj(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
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
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	F_mariamem_init_plugin_mark(m, v11, int32(8563898))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18<<(uint(int32(2))%32)+int32(18622160))), 0, 4)))
	if v23 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.G0 = v8 + int32(48)
	return v138
L4:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
	F_mariamem_init_plugin_mark(m, v132, int32(8685886))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L1
	} else {
		goto L41
	}
L5:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v119
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118<<(uint(int32(3))%32)+int32(16828272))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v125
	F__Z15sql_print_errorPKcz(m, int32(8855284), v8)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L40
	}
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	F_mariamem_init_plugin_mark(m, v37, int32(8663732))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L14
	}
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	if v26 == int32(0) {
		v36 = v17
		goto L6
	} else {
		goto L10
	}
L8:
	;
	v29 = v23
	goto L9
L9:
	;
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L11
	}
L10:
	;
	v29 = v26
	goto L9
L11:
	;
	if v30 == int32(129) {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	if v30 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v36 = v34
	goto L6
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(8)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
	if v44 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = int64(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v45
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v44
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v52 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v138 = int32(0)
	goto L3
L18:
	;
	if v109 != 0 {
		goto L35
	} else {
		goto L36
	}
L19:
	;
	v109 = int32(0)
	goto L18
L20:
	;
	goto L21
L21:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v63 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v100 = F_tolower(m, v98)
	mBase = m.M
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	v102 = F_tolower(m, v101)
	mBase = m.M
	v109 = v100 - v102
	goto L18
L23:
	;
	v64 = int32(1)
	v68 = v57 + v64
	v69 = v51
	v70 = v52 - v64
	v71 = v63
	goto L26
L24:
	;
	v90 = v51
	goto L25
L25:
	;
	v96 = v90
	v98 = int32(0)
	goto L22
L26:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v73 == int32(0) {
		v96 = v69
		v98 = v71
		goto L22
	} else {
		goto L28
	}
L27:
	;
	v90 = v85
	goto L25
L28:
	;
	if v70 == int32(0) {
		v96 = v69
		v98 = v71
		goto L22
	} else {
		goto L29
	}
L29:
	;
	if v71 != v73 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v79 = F_tolower(m, v71)
	mBase = m.M
	v80 = F_tolower(m, v73)
	mBase = m.M
	if v79 != v80 {
		v96 = v69
		v98 = v71
		goto L22
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v82 = int32(1)
	v85 = v69 + v82
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if v86 != 0 {
		v68 = v68 + v82
		v69 = v85
		v70 = v70 - v82
		v71 = v86
		goto L26
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	goto L27
L35:
	;
	v110 = v8 + int32(16)
	goto L37
L36:
	;
	v110 = v44
	goto L37
L37:
	;
	v111 = F__Z15add_status_varsP17st_mysql_show_var(m, v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	if v111 != 0 {
		v138 = int32(1)
		goto L3
	} else {
		goto L39
	}
L39:
	;
	goto L17
L40:
	;
	goto L4
L41:
	;
	v138 = v30
	goto L3
}
func F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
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
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	v17 = l7 - int32(1)
	if l6 == v17 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if l7-int32(2) == l6 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
	v25 = int32(2)
	v26 = l6 << (uint(v25) % 32)
	v27 = l4 + v26
	v30 = l4 + v17<<(uint(v25)%32)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = F__ZL19row_merge_tuple_cmpPK12dict_index_tmmRK8mtuple_tS4_P15row_merge_dup_t(m, v24, l1, l2, v27, v31, l3)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v45 = int32(base.Ui32(l6+l7) >> (uint(int32(1)) % 32))
	F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm(m, l0, l1, l2, l3, l4, l5, l6, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L6
	} else {
		goto L9
	}
L6:
	;
	return
L7:
	;
	if v32 <= int32(0) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v36 = l5 + v26
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v41
	return
L9:
	;
	F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm(m, l0, l1, l2, l3, l4, l5, v45, l7)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	if base.Ui32(l6) < base.Ui32(l7) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v56 = v45
	v64 = l5 + l6<<(uint(int32(2))%32)
	v65 = l6
	v68 = l6
	goto L14
L12:
	;
	goto L13
L13:
	;
	v129 = (l7 - l6) << (uint(int32(2)) % 32)
	if v129 == int32(0) {
		goto L1
	} else {
		goto L29
	}
L14:
	;
	if base.Ui32(v45) <= base.Ui32(v65) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L13
L16:
	;
	v110 = v68 + int32(1)
	if l7 != v110 {
		v56 = v103
		v64 = v64 + int32(4)
		v65 = v104
		v68 = v110
		goto L14
	} else {
		goto L28
	}
L17:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v56<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v75
	v103 = v56 + int32(1)
	v104 = v65
	goto L16
L18:
	;
	goto L19
L19:
	;
	v81 = l4 + v65<<(uint(int32(2))%32)
	if base.Ui32(l7) <= base.Ui32(v56) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v103 = v56
	v104 = v65 + int32(1)
	goto L16
L21:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v83
	goto L20
L22:
	;
	goto L23
L23:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
	v88 = l4 + v56<<(uint(int32(2))%32)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v90 = F__ZL19row_merge_tuple_cmpPK12dict_index_tmmRK8mtuple_tS4_P15row_merge_dup_t(m, v85, l1, l2, v81, v89, l3)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	if int32(0) < v90 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v94
	v103 = v56 + int32(1)
	v104 = v65
	goto L16
L26:
	;
	goto L27
L27:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v98
	goto L20
L28:
	;
	goto L15
L29:
	;
	v133 = l6 << (uint(int32(2)) % 32)
	base.MemoryCopy(m, l4+v133, v133+l5, v129)
	goto L1
}
func F__ZL20show_net_compressionP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(17)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l0 + int32(656)
	return int32(0)
}
func F__ZL20subst_vcols_in_orderP18Vcol_subst_contextP8st_orderP4JOINb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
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
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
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
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v210 int32
	_ = v210
	var v211 int64
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int64
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v279 int32
	_ = v279
	v15 = m.G0
	v17 = v15 - int32(32)
	m.G0 = v17
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = int32(8719777)
	goto L3
L2:
	;
	v21 = int32(8719717)
	goto L3
L3:
	;
	v25 = l2 + int32(656)
	v27 = l1
	goto L4
L4:
	;
	if v27 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v27 = v279
	goto L4
L7:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 72, 8)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 392, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 56, 8))) = v209 & v211
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 10300, 4)))
	if v215 == int32(0) {
		goto L6
	} else {
		goto L55
	}
L8:
	;
	if v159 != 0 {
		goto L49
	} else {
		goto L50
	}
L9:
	;
	m.G0 = v17 + int32(32)
	return
L10:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 568, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 504, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 4)))
	if base.Ui32(v43-int32(1)) <= base.Ui32(v46*int32(5)) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 236, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int64)(m, v52)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v120) <= base.Ui32(v50) {
		goto L6
	} else {
		goto L32
	}
L13:
	;
	return
L14:
	;
	if v55 == int64(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v111 = int32(0)
	goto L12
L16:
	;
	goto L17
L17:
	;
	if v55&int64(4611686018427387904) != int64(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v111 = int32(0)
	goto L12
L19:
	;
	goto L20
L20:
	;
	if base.Ui64(int64(1)) < base.Ui64(base.I64_popcnt(v55)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v111 = int32(0)
	goto L12
L22:
	;
	goto L23
L23:
	;
	v75 = l0 + int32(4)
	goto L24
L24:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	if v84 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field(m, l0, int32(0), v103, v84)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L13
	} else {
		goto L31
	}
L26:
	;
	v111 = int32(0)
	goto L12
L27:
	;
	goto L28
L28:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 124, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4)))
	v90 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 18, 1))) = uint8(v90)
	v92 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 2))) = uint16(v92)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 88, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32, int32, int32) int32)(m, v89, v52, v17+int32(16))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L13
	} else {
		goto L29
	}
L29:
	;
	if v98 == int32(0) {
		v75 = v83
		goto L24
	} else {
		goto L30
	}
L30:
	;
	goto L25
L31:
	;
	v111 = v84
	goto L12
L32:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 1))))
	if v124 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	if v128 == int32(0) {
		goto L7
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 4)))
	goto L43
L36:
	;
	v136 = v127
	v139 = v128
	v140 = v127 + int32(4)
	goto L37
L37:
	;
	if v139 == v52 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L7
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = v123
	goto L41
L40:
	;
	goto L41
L41:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
	if v152 != 0 {
		v136 = v149
		v139 = v152
		v140 = v149 + int32(4)
		goto L37
	} else {
		goto L42
	}
L42:
	;
	goto L38
L43:
	;
	v154 = m.G1
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(372))), 0, 4)))
	goto L46
L45:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L13
	} else {
		goto L48
	}
L46:
	;
	v159 = F_thd_alloc(m, v157, int32(8))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	goto L8
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 656, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v170
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 660, 4)))
	if v25 == v173 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	v183 = v153 << (uint(int32(2)) % 32)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 568, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 500, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v185)), 0, 4))) = v123
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 568, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 500, 4)))
	v190 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 1))) = uint8(v190)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v183 + v189
	goto L7
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 660, 4))) = v159
	goto L54
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 656, 4))) = v159
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 4))) = v177 + int32(1)
	goto L51
L55:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 36, 4)))
	if v218 != 0 {
		goto L6
	} else {
		goto L56
	}
L56:
	;
	v219 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v219)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(16259480)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v223
	if v223 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	F__ZN11Json_writer12start_objectEv(m, v223)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L13
	} else {
		goto L60
	}
L58:
	;
	v229 = v214
	goto L59
L59:
	;
	goto L61
L60:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v229 = v228
	goto L59
L61:
	;
	v231 = F__ZN18Json_writer_objectC2EP3THDPKc(m, v17, v229, int32(8546146))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v259 = F__ZN18Json_writer_objectD2Ev(m, v231)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L13
	} else {
		goto L73
	}
L63:
	;
	v250 = int32(m.ExcTag)
	v251 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v256 = F__ZN18Json_writer_objectD2Ev(m, v17+int32(16))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L13
	} else {
		goto L72
	}
L64:
	;
	goto L65
L65:
	;
	v234 = F__ZN18Json_writer_object3addEPKcS1_(m, v231, int32(8557970), v21)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L62
L67:
	;
	v242 = int32(m.ExcTag)
	v243 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v246 = F__ZN18Json_writer_objectD2Ev(m, v231)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L63
	} else {
		goto L71
	}
L68:
	;
	F__ZN18Json_writer_object3addEPKcP4Item(m, v231, int32(8571366), v52)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	F__ZN18Json_writer_object3addEPKcP4Item(m, v231, int32(8542048), v123)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	goto L66
L71:
	;
	{
		m.ExcTag = uint32(v242)
		m.ExcVals[0] = uint64(v243)
		m.ExcPending = 1
	}
	goto L63
L72:
	;
	{
		m.ExcTag = uint32(v250)
		m.ExcVals[0] = uint64(v251)
		m.ExcPending = 1
	}
	goto L13
L73:
	;
	v263 = F__ZN18Json_writer_objectD2Ev(m, v17+int32(16))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L13
	} else {
		goto L74
	}
L74:
	;
	goto L6
}
