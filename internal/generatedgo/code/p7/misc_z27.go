package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z27get_next_partition_id_rangeP17st_partition_iter(m *base.Module, l0 int32) int32 {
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
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v4) <= base.Ui32(v3) {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		if v6 == int32(1) {
			v9 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v9)
			return v9
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v13
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v15)
			return int32(-1)
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v3 + int32(1)
		return v3
	}
}
func F__Z27lock_report_trx_id_insanityyPKhP12dict_index_tPKty(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	v9 = m.G0
	v11 = v9 - int32(176)
	m.G0 = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 8))) = l4
	v15 = v11 + int32(20)
	base.MemoryFill(m, v15, int32(0), int32(140))
	v21 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v15)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(8926396)
		v27 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v21, v11+int32(8))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			v81 = int32(m.ExcTag)
			v82 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v11
			F__ZN2ib5errorD2Ev(m, v21)
			mBase = m.M
			v86 = m.ExcPending
			if v86 != 0 {
			} else {
				{
					m.ExcTag = uint32(v81)
					m.ExcVals[0] = uint64(v82)
					m.ExcPending = 1
				}
			}
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = l0
			v32 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v27, v11+int32(8))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v81 = int32(m.ExcTag)
				v82 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				F__ZN2ib5errorD2Ev(m, v21)
				mBase = m.M
				v86 = m.ExcPending
				if v86 != 0 {
				} else {
					{
						m.ExcTag = uint32(v81)
						m.ExcVals[0] = uint64(v82)
						m.ExcPending = 1
					}
				}
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8660971)
				v36 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v32, v11)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					v81 = int32(m.ExcTag)
					v82 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					F__ZN2ib5errorD2Ev(m, v21)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
					} else {
						{
							m.ExcTag = uint32(v81)
							m.ExcVals[0] = uint64(v82)
							m.ExcPending = 1
						}
					}
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
					v40 = F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_(m, v36, v11)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						v81 = int32(m.ExcTag)
						v82 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						F__ZN2ib5errorD2Ev(m, v21)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
						} else {
							{
								m.ExcTag = uint32(v81)
								m.ExcVals[0] = uint64(v82)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8917539)
						v46 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v40, v11+int32(172))
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							v81 = int32(m.ExcTag)
							v82 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							F__ZN2ib5errorD2Ev(m, v21)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
							} else {
								{
									m.ExcTag = uint32(v81)
									m.ExcVals[0] = uint64(v82)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v50 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v46, l2+int32(12))
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								v81 = int32(m.ExcTag)
								v82 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								F__ZN2ib5errorD2Ev(m, v21)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
								} else {
									{
										m.ExcTag = uint32(v81)
										m.ExcVals[0] = uint64(v82)
										m.ExcPending = 1
									}
								}
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8924826)
								v56 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v50, v11+int32(172))
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									v81 = int32(m.ExcTag)
									v82 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									F__ZN2ib5errorD2Ev(m, v21)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
									} else {
										{
											m.ExcTag = uint32(v81)
											m.ExcVals[0] = uint64(v82)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
									v61 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v56, v58+int32(12))
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										v81 = int32(m.ExcTag)
										v82 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										F__ZN2ib5errorD2Ev(m, v21)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
										} else {
											{
												m.ExcTag = uint32(v81)
												m.ExcVals[0] = uint64(v82)
												m.ExcPending = 1
											}
										}
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8920469)
										v67 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v61, v11+int32(172))
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											v81 = int32(m.ExcTag)
											v82 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											F__ZN2ib5errorD2Ev(m, v21)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
											} else {
												{
													m.ExcTag = uint32(v81)
													m.ExcVals[0] = uint64(v82)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v71 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v67, v11+int32(160))
											mBase = m.M
											v72 = m.ExcPending
											if v72 != 0 {
												v81 = int32(m.ExcTag)
												v82 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												F__ZN2ib5errorD2Ev(m, v21)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
												} else {
													{
														m.ExcTag = uint32(v81)
														m.ExcVals[0] = uint64(v82)
														m.ExcPending = 1
													}
												}
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = int32(8854508)
												v77 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v71, v11+int32(172))
												mBase = m.M
												v78 = m.ExcPending
												if v78 != 0 {
													v81 = int32(m.ExcTag)
													v82 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v11
													F__ZN2ib5errorD2Ev(m, v21)
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
													} else {
														{
															m.ExcTag = uint32(v81)
															m.ExcVals[0] = uint64(v82)
															m.ExcPending = 1
														}
													}
													return
												} else {
													F__ZN2ib5errorD2Ev(m, v21)
													mBase = m.M
													v89 = m.ExcPending
													if v89 != 0 {
														return
													} else {
														m.G0 = v11 + int32(176)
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
		}
	}
}
func F__Z27pars_update_statement_startmP10sym_node_tP17col_assign_node_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 52, 4)))
	v8 = F__Z15upd_node_createP16mem_block_info_t(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 144, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = base.B2i32(l0 != int32(0))
		return v8
	}
}
func F__Z27rec_get_converted_size_tempILb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZL38rec_get_converted_size_comp_prefix_lowILb0ELb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_tb(m, l0, l1, l2, l3, int32(0), int32(1))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__Z27set_statement_var_if_existsP3THDPKcmy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v54 int32
	_ = v54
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
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v13 == int32(99) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8729039)
		F_my_error(m, int32(1350), int32(0), v10)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v124 = int32(1)
			m.G0 = v10 + int32(32)
			return v124
		}
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4396, 4)))
		if v24 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8729039)
			F_my_error(m, int32(1314), int32(0), v10+int32(16))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v124 = int32(1)
				m.G0 = v10 + int32(32)
				return v124
			}
		} else {
			v34 = F__Z12find_sys_varP3THDPKcmbb(m, l0, l1, l2, int32(1))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				if v34 == int32(0) {
					v124 = v5
					m.G0 = v10 + int32(32)
					return v124
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v40 = F_alloc_root(m, v38, int32(96))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v40 != 0 {
							v48 = F__ZN4ItemC2EP3THD(m, v40, l0)
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 88, 8))) = l3
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = int32(18522012)
							v54 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10, 1))) = uint8(v54)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = int32(10)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 80, 4))) = int32(16268648)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(16267772)
						} else {
						}
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v65 = F_alloc_root(m, v63, int32(32))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v65 == int32(0) {
								v99 = int32(0)
								F_my_error(m, int32(1041), v99, v99)
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return int32(0)
								} else {
									v124 = int32(1)
									m.G0 = v10 + int32(32)
									return v124
								}
							} else {
								v77 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v65, l0, int32(1), v34, int32(16786520), v40)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									if v40 == int32(0) {
										v99 = int32(0)
										F_my_error(m, int32(1041), v99, v99)
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											return int32(0)
										} else {
											v124 = int32(1)
											m.G0 = v10 + int32(32)
											return v124
										}
									} else {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v84 = F_alloc_root(m, v82, int32(8))
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v91 = m.ExcPending
											if v91 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v84 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = v77
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(18586424)
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2720, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v84
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2720, 4)))
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2720, 4))) = v114
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2724, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2724, 4))) = v116 + int32(1)
												v124 = v5
												m.G0 = v10 + int32(32)
												return v124
											} else {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2720, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(0)
												v99 = int32(0)
												F_my_error(m, int32(1041), v99, v99)
												mBase = m.M
												v102 = m.ExcPending
												if v102 != 0 {
													return int32(0)
												} else {
													v124 = int32(1)
													m.G0 = v10 + int32(32)
													return v124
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
	}
}
func F__Z27truncate_partition_filenamePc(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v8 = F_strlen(m, l0)
	mBase = m.M
	v15 = v8 + int32(1)
	goto L5
L3:
	;
	if v27 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L4:
	;
	goto L3
L5:
	;
	v17 = int32(0)
	if v15 == v17 {
		v27 = v17
		goto L4
	} else {
		goto L7
	}
L6:
	;
	v27 = v22
	goto L4
L7:
	;
	v21 = v15 - int32(1)
	v22 = v21 + l0
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v23 != int32(47) {
		v15 = v21
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v30 = int32(35)
	v31 = F___strchrnul(m, v27, v30)
	mBase = m.M
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v33 == v30 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v37 == int32(0) {
		goto L1
	} else {
		goto L14
	}
L11:
	;
	v37 = v31
	goto L13
L12:
	;
	v37 = int32(0)
	goto L13
L13:
	;
	goto L10
L14:
	;
	v40 = v37
	goto L15
L15:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	if v42|int32(32) != int32(112) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L1
L17:
	;
	v54 = int32(35)
	v55 = F___strchrnul(m, v40+int32(1), v54)
	mBase = m.M
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v57 == v54 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 1))))
	if v47 != int32(35) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v50)
	return
L20:
	;
	if v61 != 0 {
		v40 = v61
		goto L15
	} else {
		goto L24
	}
L21:
	;
	v61 = v55
	goto L23
L22:
	;
	v61 = int32(0)
	goto L23
L23:
	;
	goto L20
L24:
	;
	goto L16
}
func F__Z27trx_undo_page_get_first_recPK11buf_block_tjt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v4 != l1 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v24 = v6
		v25 = int32(56)
		v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 42, 2))))
		v28 = int32(8)
		v33 = v24
		v34 = v25
		v36 = v27<<(uint(v28)%32) | int32(base.Ui32(v27)>>(uint(v28)%32))
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v9 = v8 + l2
		v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 18, 2))))
		v11 = int32(8)
		v15 = v10<<(uint(v11)%32) | int32(base.Ui32(v10)>>(uint(v11)%32))
		v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 30, 2))))
		if v16 == int32(0) {
			v24 = v8
			v25 = v15
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 42, 2))))
			v28 = int32(8)
			v33 = v24
			v34 = v25
			v36 = v27<<(uint(v28)%32) | int32(base.Ui32(v27)>>(uint(v28)%32))
		} else {
			v19 = int32(8)
			v33 = v8
			v34 = v15
			v36 = v16<<(uint(v19)%32) | int32(base.Ui32(v16)>>(uint(v19)%32))
		}
	}
	v37 = int32(65535)
	v38 = v34 & v37
	if base.Ui32(v38) < base.Ui32(v36&v37) {
		v44 = v33 + v38
	} else {
		v44 = int32(0)
	}
	return v44
}
