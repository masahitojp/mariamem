package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21Item_allany_subselect17no_rows_in_resultEv(m *base.Module, l0 int32) {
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
	var v15 int32
	_ = v15
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v2 != int32(2) {
		return
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 284, 4)))
		v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			if v7 != 0 {
			} else {
				v9 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))) = uint8(v9)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v9)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))) = uint8(v9)
				v15 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v15)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v9)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(0)
			}
			return
		}
	}
}
func F__ZN21Item_datetime_literal7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	v3 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	if v3&int32(1) == int32(0) {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		if v27 != int32(1) {
			return int64(0)
		} else {
			v33 = l0 + int32(84)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
			v36 = int32(100)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
			v39 = int32(10000)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			return base.I64_extend_i32_u(v34+(v35*v36+v38*v39)) + base.I64_extend_i32_u(v44+(v45*v36+v48*v39))*int64(1000000)
		}
	} else {
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1880, 4)))
		v17 = F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m, v11, l0+int32(84), v14&int32(58720256))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int64(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v17)
			if v17 == int32(0) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
				if v27 != int32(1) {
					return int64(0)
				} else {
					v33 = l0 + int32(84)
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
					v36 = int32(100)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
					v39 = int32(10000)
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					return base.I64_extend_i32_u(v34+(v35*v36+v38*v39)) + base.I64_extend_i32_u(v44+(v45*v36+v48*v39))*int64(1000000)
				}
			} else {
				return int64(0)
			}
		}
	}
}
func F__ZN21Item_exists_subselect17no_rows_in_resultEv(m *base.Module, l0 int32) {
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
	var v11 int32
	_ = v11
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v2 != int32(2) {
		return
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 284, 4)))
		v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			if v7 != 0 {
			} else {
				v9 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v9)
				v11 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v11)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v11)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))) = uint8(v11)
			}
			return
		}
	}
}
func F__ZN21Item_exists_subselect18fix_length_and_decEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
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
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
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
	var v117 int32
	_ = v117
	v2 = int32(0)
	v6 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v2)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v14
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1432, 4)))
		if v20 == int32(0) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1436, 4)))
			if v23 == int32(0) {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 436, 4)))
				if v27 == int32(0) {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
					v62 = F_alloc_root(m, v60, int32(96))
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v62 == int32(0) {
							return int32(1)
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
							v75 = F__ZN4ItemC2EP3THD(m, v62, v74)
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4))) = int32(18519836)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 88, 8))) = int64(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 80, 4))) = int32(16265600)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(16264724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = int32(11)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1432, 4)))
							if v90 != 0 {
								v93 = v90
							} else {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1436, 4)))
								if v91 != 0 {
									v93 = v91
								} else {
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
									v93 = v92
								}
							}
							v95 = v93 + int32(436)
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 9964, 4)))
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
							if v97 != int32(3) {
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
								F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v88+int32(184), v95, v102, v103)
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
									if v108 != 0 {
										v111 = v108
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
										if v109 != 0 {
											v111 = v109
										} else {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
											v111 = v110
										}
									}
									v112 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
									v117 = int32(0)
									return v117
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
								if v108 != 0 {
									v111 = v108
								} else {
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
									if v109 != 0 {
										v111 = v109
									} else {
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
										v111 = v110
									}
								}
								v112 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
								v117 = int32(0)
								return v117
							}
						}
					}
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
					v35 = v30
					v36 = int32(0)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 436, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 248, 4)))
					v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v37)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						if v40 == int32(0) {
							v117 = v36
							return v117
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1432, 4)))
							if v45 != 0 {
								v48 = v45
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1436, 4)))
								if v46 != 0 {
									v48 = v46
								} else {
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
									v48 = v47
								}
							}
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 436, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4)))
							v52 = m.T0[v51].(func(*base.Module, int32) int64)(m, v49)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								if v52 < int64(2) {
									v117 = v36
									return v117
								} else {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
									v62 = F_alloc_root(m, v60, int32(96))
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										m.ExcPending = 0
										m.G0 = v6
										F__ZSt9terminatev(m)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v62 == int32(0) {
											return int32(1)
										} else {
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
											v75 = F__ZN4ItemC2EP3THD(m, v62, v74)
											mBase = m.M
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4))) = int32(18519836)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 88, 8))) = int64(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 80, 4))) = int32(16265600)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(16264724)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = int32(11)
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1432, 4)))
											if v90 != 0 {
												v93 = v90
											} else {
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1436, 4)))
												if v91 != 0 {
													v93 = v91
												} else {
													v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
													v93 = v92
												}
											}
											v95 = v93 + int32(436)
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 9964, 4)))
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
											if v97 != int32(3) {
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
												F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v88+int32(184), v95, v102, v103)
												mBase = m.M
												v105 = m.ExcPending
												if v105 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
													v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
													if v108 != 0 {
														v111 = v108
													} else {
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
														if v109 != 0 {
															v111 = v109
														} else {
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
															v111 = v110
														}
													}
													v112 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
													v117 = int32(0)
													return v117
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
												if v108 != 0 {
													v111 = v108
												} else {
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
													if v109 != 0 {
														v111 = v109
													} else {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
														v111 = v110
													}
												}
												v112 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
												v117 = int32(0)
												return v117
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 436, 4)))
				if v31 != 0 {
					v35 = v23
					v36 = int32(0)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 436, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 248, 4)))
					v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v37)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						if v40 == int32(0) {
							v117 = v36
							return v117
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1432, 4)))
							if v45 != 0 {
								v48 = v45
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1436, 4)))
								if v46 != 0 {
									v48 = v46
								} else {
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
									v48 = v47
								}
							}
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 436, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4)))
							v52 = m.T0[v51].(func(*base.Module, int32) int64)(m, v49)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								if v52 < int64(2) {
									v117 = v36
									return v117
								} else {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
									v62 = F_alloc_root(m, v60, int32(96))
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										m.ExcPending = 0
										m.G0 = v6
										F__ZSt9terminatev(m)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v62 == int32(0) {
											return int32(1)
										} else {
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
											v75 = F__ZN4ItemC2EP3THD(m, v62, v74)
											mBase = m.M
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4))) = int32(18519836)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 88, 8))) = int64(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 80, 4))) = int32(16265600)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(16264724)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = int32(11)
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1432, 4)))
											if v90 != 0 {
												v93 = v90
											} else {
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1436, 4)))
												if v91 != 0 {
													v93 = v91
												} else {
													v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
													v93 = v92
												}
											}
											v95 = v93 + int32(436)
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 9964, 4)))
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
											if v97 != int32(3) {
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
												F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v88+int32(184), v95, v102, v103)
												mBase = m.M
												v105 = m.ExcPending
												if v105 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
													v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
													if v108 != 0 {
														v111 = v108
													} else {
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
														if v109 != 0 {
															v111 = v109
														} else {
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
															v111 = v110
														}
													}
													v112 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
													v117 = int32(0)
													return v117
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
												if v108 != 0 {
													v111 = v108
												} else {
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
													if v109 != 0 {
														v111 = v109
													} else {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
														v111 = v110
													}
												}
												v112 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
												v117 = int32(0)
												return v117
											}
										}
									}
								}
							}
						}
					}
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
					v62 = F_alloc_root(m, v60, int32(96))
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v62 == int32(0) {
							return int32(1)
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
							v75 = F__ZN4ItemC2EP3THD(m, v62, v74)
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4))) = int32(18519836)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 88, 8))) = int64(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 80, 4))) = int32(16265600)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(16264724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = int32(11)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1432, 4)))
							if v90 != 0 {
								v93 = v90
							} else {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1436, 4)))
								if v91 != 0 {
									v93 = v91
								} else {
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
									v93 = v92
								}
							}
							v95 = v93 + int32(436)
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 9964, 4)))
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
							if v97 != int32(3) {
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
								F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v88+int32(184), v95, v102, v103)
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
									if v108 != 0 {
										v111 = v108
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
										if v109 != 0 {
											v111 = v109
										} else {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
											v111 = v110
										}
									}
									v112 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
									v117 = int32(0)
									return v117
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
								if v108 != 0 {
									v111 = v108
								} else {
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
									if v109 != 0 {
										v111 = v109
									} else {
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
										v111 = v110
									}
								}
								v112 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
								v117 = int32(0)
								return v117
							}
						}
					}
				}
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 436, 4)))
			if v32 == int32(0) {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
				v62 = F_alloc_root(m, v60, int32(96))
				mBase = m.M
				v63 = m.ExcPending
				if v63 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v62 == int32(0) {
						return int32(1)
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
						v75 = F__ZN4ItemC2EP3THD(m, v62, v74)
						mBase = m.M
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4))) = int32(18519836)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 88, 8))) = int64(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 80, 4))) = int32(16265600)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(16264724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = int32(11)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1432, 4)))
						if v90 != 0 {
							v93 = v90
						} else {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1436, 4)))
							if v91 != 0 {
								v93 = v91
							} else {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
								v93 = v92
							}
						}
						v95 = v93 + int32(436)
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 9964, 4)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
						if v97 != int32(3) {
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
							F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v88+int32(184), v95, v102, v103)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
								if v108 != 0 {
									v111 = v108
								} else {
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
									if v109 != 0 {
										v111 = v109
									} else {
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
										v111 = v110
									}
								}
								v112 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
								v117 = int32(0)
								return v117
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
							if v108 != 0 {
								v111 = v108
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
								if v109 != 0 {
									v111 = v109
								} else {
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
									v111 = v110
								}
							}
							v112 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
							v117 = int32(0)
							return v117
						}
					}
				}
			} else {
				v35 = v20
				v36 = int32(0)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 436, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 248, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v37)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v40 == int32(0) {
						v117 = v36
						return v117
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1432, 4)))
						if v45 != 0 {
							v48 = v45
						} else {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1436, 4)))
							if v46 != 0 {
								v48 = v46
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
								v48 = v47
							}
						}
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 436, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4)))
						v52 = m.T0[v51].(func(*base.Module, int32) int64)(m, v49)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							if v52 < int64(2) {
								v117 = v36
								return v117
							} else {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
								v62 = F_alloc_root(m, v60, int32(96))
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									m.ExcPending = 0
									m.G0 = v6
									F__ZSt9terminatev(m)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v62 == int32(0) {
										return int32(1)
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
										v75 = F__ZN4ItemC2EP3THD(m, v62, v74)
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4))) = int32(18519836)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 88, 8))) = int64(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 80, 4))) = int32(16265600)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(16264724)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = int32(11)
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1432, 4)))
										if v90 != 0 {
											v93 = v90
										} else {
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1436, 4)))
											if v91 != 0 {
												v93 = v91
											} else {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
												v93 = v92
											}
										}
										v95 = v93 + int32(436)
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 9964, 4)))
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
										if v97 != int32(3) {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
											F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, v88+int32(184), v95, v102, v103)
											mBase = m.M
											v105 = m.ExcPending
											if v105 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
												if v108 != 0 {
													v111 = v108
												} else {
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
													if v109 != 0 {
														v111 = v109
													} else {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
														v111 = v110
													}
												}
												v112 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
												v117 = int32(0)
												return v117
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v75
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1432, 4)))
											if v108 != 0 {
												v111 = v108
											} else {
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1436, 4)))
												if v109 != 0 {
													v111 = v109
												} else {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
													v111 = v110
												}
											}
											v112 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 432, 1))) = uint8(v112)
											v117 = int32(0)
											return v117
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
func F__ZN21Item_exists_subselect19exists2in_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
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
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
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
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int64
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int64
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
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
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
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
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int64
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int64
	_ = v298
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int64
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int64
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v350 int32
	_ = v350
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int64
	_ = v392
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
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
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v677 int32
	_ = v677
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v692 int32
	_ = v692
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int64
	_ = v720
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v794 int32
	_ = v794
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int64
	_ = v821
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v829 int64
	_ = v829
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v883 int32
	_ = v883
	var v889 int32
	_ = v889
	var v898 int32
	_ = v898
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v977 int64
	_ = v977
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1010 int64
	_ = v1010
	var v1015 int64
	_ = v1015
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1032 int64
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1036 int32
	_ = v1036
	var v1044 int32
	_ = v1044
	var v1046 int32
	_ = v1046
	var v1050 int32
	_ = v1050
	var v1059 int64
	_ = v1059
	var v1064 int64
	_ = v1064
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1091 int32
	_ = v1091
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1126 int64
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1159 int64
	_ = v1159
	var v1164 int64
	_ = v1164
	var v1169 int32
	_ = v1169
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1193 int32
	_ = v1193
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1254 int64
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1272 int32
	_ = v1272
	var v1274 int32
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1287 int64
	_ = v1287
	var v1292 int64
	_ = v1292
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1311 int32
	_ = v1311
	var v1327 int32
	_ = v1327
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1335 int32
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	var v1341 int32
	_ = v1341
	var v1343 int32
	_ = v1343
	var v1345 int32
	_ = v1345
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1383 int32
	_ = v1383
	var v1386 int32
	_ = v1386
	var v1407 int32
	_ = v1407
	var v1408 int64
	_ = v1408
	var v1414 int32
	_ = v1414
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1429 int32
	_ = v1429
	var v1451 int32
	_ = v1451
	var v1470 int32
	_ = v1470
	var v1476 int32
	_ = v1476
	v3 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(128)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 124, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 4))) = int32(16780264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 100, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4))) = v23 + int32(92)
	v44 = int32(5)
	v47 = F_init_dynamic_array2(m, v3, v23-int32(-64), int32(12), v3, v44, v44, v3)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	if v51 == int32(0) {
		v1451 = v3
		goto L3
	} else {
		goto L4
	}
L3:
	;
	goto L351
L4:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1867, 1))))
	if v54&int32(16) == int32(0) {
		v1451 = v3
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v59&int32(64) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v64 == int32(0) {
		v1451 = v3
		goto L3
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v75 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 68, 1))))
	if v67&int32(64) == int32(0) {
		v1451 = v3
		goto L3
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 332, 4)))
	if v82 != 0 {
		v1451 = v3
		goto L3
	} else {
		goto L17
	}
L12:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v76-int32(1)) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 152, 4)))
	if v81 != 0 {
		v1451 = v3
		goto L3
	} else {
		goto L16
	}
L15:
	;
	v1451 = v3
	goto L3
L16:
	;
	goto L11
L17:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 392, 4)))
	if v83 != 0 {
		v1451 = v3
		goto L3
	} else {
		goto L18
	}
L18:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 496, 1))))
	if v84&int32(8) != 0 {
		v1451 = v3
		goto L3
	} else {
		goto L19
	}
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 288, 4)))
	if v87 == int32(0) {
		v1451 = v3
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 772, 4)))
	if v90 == int32(0) {
		v1451 = v3
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 211, 1))))
	if v93 != 0 {
		v1451 = v3
		goto L3
	} else {
		goto L22
	}
L22:
	;
	goto L25
L23:
	;
	v1451 = base.B2i32(v1429 != int32(0))
	goto L3
L24:
	;
	v1422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 2320, 4))) = v366
	v1429 = int32(0)
	goto L23
L25:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 436, 4)))
	if v94 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v1407 = int32(m.ExcTag)
	v1408 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	goto L346
L28:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 248, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 440, 4)))
	if v109 != 0 {
		v1451 = v3
		goto L3
	} else {
		goto L35
	}
L31:
	;
	if v97 == int32(0) {
		v1451 = v3
		goto L3
	} else {
		goto L32
	}
L32:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 436, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32) int64)(m, v101)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L27
	} else {
		goto L33
	}
L33:
	;
	if v104 == int64(0) {
		v1451 = v3
		goto L3
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	v111 = v23 - int32(-64)
	v112 = m.G0
	v114 = v112 - int32(16)
	m.G0 = v114
	v117 = v27 + int32(772)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 32, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32) int32)(m, v118)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L27
	} else {
		goto L38
	}
L36:
	;
	m.G0 = v114 + int32(16)
	if v350&int32(1) != 0 {
		v1451 = v3
		goto L3
	} else {
		goto L95
	}
L37:
	;
	v267 = int32(1)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 112, 4)))
	v271 = m.T0[v270].(func(*base.Module, int32) int32)(m, v268)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L27
	} else {
		goto L76
	}
L38:
	;
	if v121 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 872, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, v121)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L27
	} else {
		goto L40
	}
L40:
	;
	if v127 != int32(12) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 132, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	if v133 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v350 = int32(1)
	goto L36
L43:
	;
	goto L44
L44:
	;
	v147 = v132 + int32(4)
	v150 = v132
	v151 = v133
	v154 = v3
	v156 = int32(1)
	goto L45
L45:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 112, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v151)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L27
	} else {
		goto L48
	}
L46:
	;
	v350 = v256 ^ int32(1)
	goto L36
L47:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4)))
	if v264 != 0 {
		v147 = v261 + int32(4)
		v150 = v261
		v151 = v264
		v154 = v256
		v156 = v257
		goto L45
	} else {
		goto L75
	}
L48:
	;
	if v166 != int32(1) {
		v256 = v154
		v257 = v156
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v171 = v156 & int32(1)
	v172 = int32(0)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 872, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v151)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L27
	} else {
		goto L51
	}
L50:
	;
	if v243 == int32(0) {
		v256 = v154
		v257 = v156
		goto L47
	} else {
		goto L72
	}
L51:
	;
	if v175 != int32(1) {
		v243 = v172
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 84, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 116, 4)))
	v183 = m.T0[v182].(func(*base.Module, int32) int32)(m, v180)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L27
	} else {
		goto L56
	}
L53:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(8))), 0, 4))) = v236
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(12))), 0, 4))) = v238
	v243 = int32(1)
	goto L50
L54:
	;
	v233 = v200
	v235 = v179
	goto L53
L55:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 116, 4)))
	v211 = m.T0[v210].(func(*base.Module, int32) int32)(m, v208)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L27
	} else {
		goto L64
	}
L56:
	;
	if v183 != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 240, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32) int64)(m, v185)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L27
	} else {
		goto L58
	}
L58:
	;
	if v188 == int64(4611686018427387904) {
		goto L55
	} else {
		goto L59
	}
L59:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 240, 4)))
	v195 = m.T0[v194].(func(*base.Module, int32) int64)(m, v192)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L27
	} else {
		goto L60
	}
L60:
	;
	if v195 != int64(4611686018427387904) {
		goto L55
	} else {
		goto L61
	}
L61:
	;
	v200 = v179 + int32(4)
	if v171 != 0 {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 70, 1))))
	if v202&int32(16) == int32(0) {
		goto L54
	} else {
		goto L63
	}
L63:
	;
	goto L55
L64:
	;
	if v211 != 0 {
		v243 = v172
		goto L50
	} else {
		goto L65
	}
L65:
	;
	v214 = v179 + int32(4)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 240, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32) int64)(m, v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L27
	} else {
		goto L66
	}
L66:
	;
	if v218 == int64(4611686018427387904) {
		v243 = v172
		goto L50
	} else {
		goto L67
	}
L67:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 240, 4)))
	v225 = m.T0[v224].(func(*base.Module, int32) int64)(m, v222)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L27
	} else {
		goto L68
	}
L68:
	;
	if v225 != int64(4611686018427387904) {
		v243 = v172
		goto L50
	} else {
		goto L69
	}
L69:
	;
	if v171 != 0 {
		v233 = v179
		v235 = v214
		goto L53
	} else {
		goto L70
	}
L70:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 70, 1))))
	if v230&int32(16) != 0 {
		v243 = v172
		goto L50
	} else {
		goto L71
	}
L71:
	;
	v233 = v179
	v235 = v214
	goto L53
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = v147
	v249 = int32(1)
	v252 = F_insert_dynamic(m, v111, v114+int32(4))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L27
	} else {
		goto L73
	}
L73:
	;
	if v252 != 0 {
		v350 = v249
		goto L36
	} else {
		goto L74
	}
L74:
	;
	v256 = v249
	v257 = int32(0)
	goto L47
L75:
	;
	goto L46
L76:
	;
	if v271 != int32(1) {
		v350 = v267
		goto L36
	} else {
		goto L77
	}
L77:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 872, 4)))
	v278 = m.T0[v277].(func(*base.Module, int32) int32)(m, v275)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L27
	} else {
		goto L78
	}
L78:
	;
	if v278 != int32(1) {
		v350 = v267
		goto L36
	} else {
		goto L79
	}
L79:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 84, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 116, 4)))
	v286 = m.T0[v285].(func(*base.Module, int32) int32)(m, v283)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L27
	} else {
		goto L82
	}
L80:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4))) = v329
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4))) = v331
	v336 = F_insert_dynamic(m, v111, v114+int32(4))
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L27
	} else {
		goto L94
	}
L81:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 116, 4)))
	v308 = m.T0[v307].(func(*base.Module, int32) int32)(m, v305)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L27
	} else {
		goto L88
	}
L82:
	;
	if v286 != 0 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 240, 4)))
	v291 = m.T0[v290].(func(*base.Module, int32) int64)(m, v288)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L27
	} else {
		goto L84
	}
L84:
	;
	if v291 == int64(4611686018427387904) {
		goto L81
	} else {
		goto L85
	}
L85:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 240, 4)))
	v298 = m.T0[v297].(func(*base.Module, int32) int64)(m, v295)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L27
	} else {
		goto L86
	}
L86:
	;
	if v298 != int64(4611686018427387904) {
		goto L81
	} else {
		goto L87
	}
L87:
	;
	v327 = v282 + int32(4)
	v328 = v282
	goto L80
L88:
	;
	if v308 != 0 {
		v350 = v267
		goto L36
	} else {
		goto L89
	}
L89:
	;
	v311 = v282 + int32(4)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 240, 4)))
	v315 = m.T0[v314].(func(*base.Module, int32) int64)(m, v312)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L27
	} else {
		goto L90
	}
L90:
	;
	if v315 == int64(4611686018427387904) {
		v350 = v267
		goto L36
	} else {
		goto L91
	}
L91:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 240, 4)))
	v322 = m.T0[v321].(func(*base.Module, int32) int64)(m, v319)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L27
	} else {
		goto L92
	}
L92:
	;
	if v322 != int64(4611686018427387904) {
		v350 = v267
		goto L36
	} else {
		goto L93
	}
L93:
	;
	v327 = v282
	v328 = v311
	goto L80
L94:
	;
	v350 = base.B2i32(v336 != int32(0))
	goto L36
L95:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 2320, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = int32(18584248)
	v370 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v370
	v373 = v23 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v373
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))) = v370
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 1))) = uint8(v370)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 608, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4))) = v381
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = v383
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4))) = v373
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 8))) = int64(4294967752)
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 408, 4)))
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8))) = v392
	v399 = m.T0[v391].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v23+int32(8), v23+int32(44), int32(1))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L27
	} else {
		goto L96
	}
L96:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4)))
	v405 = base.B2i32(base.Ui32(v403) < base.Ui32(v404))
	if base.Ui32(v403) < base.Ui32(v404) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v406 = v401
	goto L99
L98:
	;
	v406 = int32(0)
	goto L99
L99:
	;
	if v406 != 0 {
		goto L24
	} else {
		goto L100
	}
L100:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 536, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 4)))
	if base.Ui32(v407+v408) < base.Ui32(v403) {
		goto L24
	} else {
		goto L101
	}
L101:
	;
	v413 = int32(0)
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v415 == int32(5) {
		v427 = v413
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v430 = v26 + int32(360)
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4)))
	if base.Ui32(v432) < base.Ui32(v431) {
		goto L107
	} else {
		goto L108
	}
L103:
	;
	goto L102
L104:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 12, 4)))
	if v419 == int32(3) {
		v427 = v413
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 8, 4)))
	if v422 == v423 {
		v427 = v413
		goto L103
	} else {
		goto L106
	}
L106:
	;
	F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_(m, l1, v418, v23+int32(104))
	mBase = m.M
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v427 = v426
	goto L103
L107:
	;
	v438 = v431
	goto L110
L108:
	;
	goto L109
L109:
	;
	v498 = v432
	v499 = int32(0)
	v501 = v430
	goto L116
L110:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4)))
	if v454 == int32(18584248) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	goto L109
L112:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 664, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 664, 4))) = v466 - int32(1)
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 4)))
	if base.Ui32(v432) < base.Ui32(v470) {
		v438 = v470
		goto L110
	} else {
		goto L115
	}
L113:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	v459 = v438 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 4))) = v459
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 4))) = v457
	if v459 != 0 {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 364, 4))) = v430
	goto L112
L115:
	;
	goto L111
L116:
	;
	if base.Ui32(v499) < base.Ui32(v498) {
		goto L122
	} else {
		goto L123
	}
L118:
	;
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 124, 4)))
	v1364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 8, 4)))
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4)))
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 52, 4)))
	m.T0[v1370].(func(*base.Module, int32, int32, int32, int32))(m, v1363, v1365, v23+int32(124), int32(0))
	mBase = m.M
	v1372 = m.ExcPending
	if v1372 != 0 {
		goto L27
	} else {
		goto L343
	}
L119:
	;
	if v547 != 0 {
		goto L340
	} else {
		goto L341
	}
L120:
	;
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1327)), 2320, 4))) = v366
	if v427 == int32(0) {
		v1429 = v1311
		goto L23
	} else {
		goto L338
	}
L121:
	;
	goto L316
L122:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 4)))
	v519 = v516 + v499*int32(12)
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 4, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 4)))
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 124, 4))) = v523
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 4, 4)))
	if v525 != 0 {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	goto L124
L124:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 300, 4)))
	m.T0[v557].(func(*base.Module, int32))(m, v555)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L27
	} else {
		goto L139
	}
L125:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 500, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+v499<<(uint(int32(2))%32))), 0, 4))) = v520
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v541 != 0 {
		goto L130
	} else {
		goto L131
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 4, 4))) = v520
	goto L125
L127:
	;
	goto L128
L128:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v528 = F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m, v430, v520, v527)
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L27
	} else {
		goto L129
	}
L129:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 664, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 664, 4))) = v531 + int32(1)
	goto L125
L130:
	;
	v542 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 68, 2))))
	if v542&int32(1) != 0 {
		goto L121
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	goto L134
L133:
	;
	goto L132
L134:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v547 = F_alloc_root(m, v545, int32(96))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L27
	} else {
		goto L138
	}
L137:
	;
	goto L119
L138:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L139:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4)))
	if v560 == int32(1) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v583 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 1))) = uint8(v583)
	v586 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 432, 1))) = uint8(v586)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 436, 4))) = v586
	goto L153
L141:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 124, 4)))
	v582 = v563
	goto L140
L142:
	;
	goto L143
L143:
	;
	goto L144
L144:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v566 = F_alloc_root(m, v564, int32(136))
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	if v566 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L146:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L27
	} else {
		goto L148
	}
L147:
	;
	goto L145
L148:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L149:
	;
	v1311 = int32(1)
	goto L120
L150:
	;
	goto L151
L151:
	;
	v579 = F__ZN8Item_rowC2EP3THDR4ListI4ItemE(m, v566, l1, v23+int32(92))
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L27
	} else {
		goto L152
	}
L152:
	;
	v582 = v579
	goto L140
L153:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v592 = F_alloc_root(m, v590, int32(320))
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	if v592 == int32(0) {
		v1311 = v583
		goto L120
	} else {
		goto L158
	}
L155:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L27
	} else {
		goto L157
	}
L156:
	;
	goto L154
L157:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L158:
	;
	v602 = F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex(m, v592, l1, v582, v26)
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L27
	} else {
		goto L159
	}
L159:
	;
	v604 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 232, 1))) = uint8(v604)
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 4))) = v582
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 4, 4))) = v602
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 228, 4))) = v612
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 108, 4)))
	m.T0[v615].(func(*base.Module, int32))(m, v602)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L27
	} else {
		goto L160
	}
L160:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 2320, 4)))
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 132, 4))) = int32(0)
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 2320, 4))) = v625
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v628 = F__ZN17Item_in_optimizer8fix_leftEP3THD(m, v627, l1)
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L27
	} else {
		goto L161
	}
L161:
	;
	if v628 != 0 {
		v1311 = v583
		goto L120
	} else {
		goto L162
	}
L162:
	;
	goto L163
L163:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v632 = F_alloc_root(m, v630, int32(160))
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	if v632 != 0 {
		goto L168
	} else {
		goto L169
	}
L165:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L27
	} else {
		goto L167
	}
L166:
	;
	goto L164
L167:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L168:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v648 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v632, l1, v26+int32(44), v642+int32(132), int32(18559808), int32(16007640), int32(0))
	mBase = m.M
	v649 = m.ExcPending
	if v649 != 0 {
		goto L27
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 244, 4))) = v632
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 84, 4)))
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 4)))
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 44, 4)))
	v659 = m.T0[v658].(func(*base.Module, int32, int32, int32) int32)(m, v602, l1, v654+int32(4))
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L27
	} else {
		goto L172
	}
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 4))) = int32(16288844)
	goto L170
L172:
	;
	if v659 != 0 {
		v1311 = v583
		goto L120
	} else {
		goto L173
	}
L173:
	;
	v661 = int32(192)
	v662 = v602 + v661
	v664 = l0 + v661
	v677 = v664
	goto L174
L174:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 0, 4)))
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 4, 4)))
	if v686 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 4)))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 300, 4)))
	m.T0[v742].(func(*base.Module, int32))(m, v602)
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L27
	} else {
		goto L190
	}
L176:
	;
	v692 = int32(0)
	goto L179
L177:
	;
	goto L178
L178:
	;
	goto L175
L179:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4)))
	if base.Ui32(v692) < base.Ui32(v708) {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	v692 = v692 + int32(1)
	goto L179
L182:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 4)))
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710+v692*int32(12))), 8, 4)))
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 8))) = int64(4294967764)
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 0, 4)))
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 408, 4)))
	v720 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v720
	v723 = m.T0[v719].(func(*base.Module, int32, int32, int32, int32) int32)(m, v714, v23, v715, int32(1))
	mBase = m.M
	v724 = m.ExcPending
	if v724 != 0 {
		goto L27
	} else {
		goto L185
	}
L183:
	;
	v731 = v708
	goto L184
L184:
	;
	if v731 != v692 {
		v677 = v685
		goto L174
	} else {
		goto L187
	}
L185:
	;
	if v723 == int32(0) {
		goto L181
	} else {
		goto L186
	}
L186:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4)))
	v731 = v727
	goto L184
L187:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v734 = F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m, v662, v686, v733)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L27
	} else {
		goto L188
	}
L188:
	;
	if v734 == int32(0) {
		v677 = v685
		goto L174
	} else {
		goto L189
	}
L189:
	;
	v1311 = int32(0)
	goto L120
L190:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 200, 4))) = v745
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 192, 4))) = v747
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v745 != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v750 = v749
	goto L193
L192:
	;
	v750 = v662
	goto L193
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 196, 4))) = v750
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v664
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(18584248)
	v755 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v755
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 2320, 4))) = v619
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 210, 1))) = uint8(v405)
	if v405 == v755 {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v762 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 1))))
	v763 = int32(254)
	v764 = v762 & v763
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 1))) = uint8(v764)
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v767 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 40, 1))))
	v769 = v767 & v763
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 40, 1))) = uint8(v769)
	goto L196
L195:
	;
	goto L196
L196:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 224, 4))) = v772
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v774 != 0 {
		goto L199
	} else {
		goto L200
	}
L197:
	;
	goto L205
L198:
	;
	v784 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 1))) = uint8(v784)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4))) = int32(16257352)
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))) = v788
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = v788
	if v788 == v784 {
		goto L197
	} else {
		goto L203
	}
L199:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 36, 4)))
	if v775 == int32(0) {
		goto L198
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	v778 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 1))) = uint8(v778)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4))) = int32(16257352)
	goto L197
L202:
	;
	goto L201
L203:
	;
	F__ZN11Json_writer12start_objectEv(m, v788)
	mBase = m.M
	v794 = m.ExcPending
	if v794 != 0 {
		goto L27
	} else {
		goto L204
	}
L204:
	;
	goto L197
L205:
	;
	v799 = F__ZN18Json_writer_objectC2EP3THDPKc(m, v23+int32(20), l1, int32(8556188))
	mBase = m.M
	v800 = m.ExcPending
	if v800 != 0 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	v837 = F__ZN18Json_writer_objectD2Ev(m, v799)
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		goto L27
	} else {
		goto L218
	}
L207:
	;
	v828 = int32(m.ExcTag)
	v829 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v834 = F__ZN18Json_writer_objectD2Ev(m, v23+int32(44))
	mBase = m.M
	v835 = m.ExcPending
	if v835 != 0 {
		goto L27
	} else {
		goto L217
	}
L208:
	;
	goto L209
L209:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 136, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 12, 4)))
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 588, 4)))
	v804 = F__ZN18Json_writer_object17add_select_numberEj(m, v799, v803)
	mBase = m.M
	v805 = m.ExcPending
	if v805 != 0 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	goto L206
L211:
	;
	v820 = int32(m.ExcTag)
	v821 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v824 = F__ZN18Json_writer_objectD2Ev(m, v799)
	mBase = m.M
	v825 = m.ExcPending
	if v825 != 0 {
		goto L207
	} else {
		goto L216
	}
L212:
	;
	v808 = F__ZN18Json_writer_object3addEPKcS1_(m, v804, int32(8571347), int32(8883982))
	mBase = m.M
	v809 = m.ExcPending
	if v809 != 0 {
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v812 = F__ZN18Json_writer_object3addEPKcS1_(m, v808, int32(8542029), int32(8883998))
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L211
	} else {
		goto L214
	}
L214:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	v818 = F__ZN18Json_writer_object3addEPKcb(m, v799, int32(8443946), base.B2i32(v815 != int32(0)))
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L211
	} else {
		goto L215
	}
L215:
	;
	goto L210
L216:
	;
	{
		m.ExcTag = uint32(v820)
		m.ExcVals[0] = uint64(v821)
		m.ExcPending = 1
	}
	goto L207
L217:
	;
	{
		m.ExcTag = uint32(v828)
		m.ExcVals[0] = uint64(v829)
		m.ExcPending = 1
	}
	goto L27
L218:
	;
	v841 = F__ZN18Json_writer_objectD2Ev(m, v23+int32(44))
	mBase = m.M
	v842 = m.ExcPending
	if v842 != 0 {
		goto L27
	} else {
		goto L219
	}
L219:
	;
	v843 = F__Z33check_and_do_in_subquery_rewritesP4JOIN(m, v27)
	mBase = m.M
	v844 = m.ExcPending
	if v844 != 0 {
		goto L27
	} else {
		goto L220
	}
L220:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4)))
	v846 = F__ZN4JOIN14prepare_stage2Ev(m, v845)
	mBase = m.M
	v847 = m.ExcPending
	if v847 != 0 {
		goto L27
	} else {
		goto L221
	}
L221:
	;
	F__ZN13st_select_lex23fix_prepare_informationEP3THDPP4ItemS4_(m, v26, l1, v117, v27+int32(392))
	mBase = m.M
	v849 = m.ExcPending
	if v849 != 0 {
		goto L27
	} else {
		goto L222
	}
L222:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v850 == int32(0) {
		v1311 = v843
		goto L120
	} else {
		goto L223
	}
L223:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4)))
	if v853 == int32(1) {
		goto L226
	} else {
		goto L227
	}
L224:
	;
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 0, 4))) = v1193
	v1211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1193)), 68, 1))))
	if v1211&int32(4) != 0 {
		v1311 = v843
		goto L120
	} else {
		goto L311
	}
L225:
	;
	goto L289
L226:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 84, 4)))
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	v859 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 68, 2))))
	if v859&int32(1) == int32(0) {
		v1193 = v856
		goto L224
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	goto L235
L229:
	;
	goto L230
L230:
	;
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v866 = F_alloc_root(m, v864, int32(176))
	mBase = m.M
	v867 = m.ExcPending
	if v867 != 0 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v873 = m.ExcPending
	if v873 != 0 {
		goto L27
	} else {
		goto L234
	}
L233:
	;
	goto L225
L234:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L235:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v876 = F_alloc_root(m, v874, int32(12))
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	if v876 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L237:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v883 = m.ExcPending
	if v883 != 0 {
		goto L27
	} else {
		goto L239
	}
L238:
	;
	goto L236
L239:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L240:
	;
	v1311 = int32(1)
	goto L120
L241:
	;
	goto L242
L242:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 4))) = int32(18584248)
	v889 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 8, 4))) = v889
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 4, 4))) = v876
	v898 = v889
	goto L243
L243:
	;
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4)))
	if base.Ui32(v913) <= base.Ui32(v898) {
		goto L246
	} else {
		goto L247
	}
L244:
	;
	v1032 = int64(0)
	v1033 = F__ZN4ItemC2EP3THD(m, v924, l1)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 80, 8))) = v1032
	v1036 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 70, 2))) = uint16(v1036)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4))) = int32(16361128)
	v1044 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 68, 2))))
	v1046 = v1044 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 68, 2))) = uint16(v1046)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 120, 8))) = v1032
	v1050 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 112, 1))) = uint8(v1050)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 104, 8))) = v1032
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 96, 4))) = v1036
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 128, 4))) = int32(16214972)
	v1059 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4))) = int32(16214072)
	v1064 = v1059 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1064)>>(uint(int64(32))%64))) != 0 {
		goto L283
	} else {
		goto L284
	}
L245:
	;
	goto L244
L246:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 8, 4)))
	if v916 == int32(0) {
		v1193 = v915
		goto L224
	} else {
		goto L249
	}
L247:
	;
	goto L248
L248:
	;
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 84, 4)))
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v933)), 0, 4)))
	v935 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 68, 2))))
	if v935&int32(1) != 0 {
		goto L256
	} else {
		goto L257
	}
L249:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v920 = F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root(m, v876, v915, v919)
	mBase = m.M
	v921 = m.ExcPending
	if v921 != 0 {
		goto L27
	} else {
		goto L250
	}
L250:
	;
	goto L251
L251:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v924 = F_alloc_root(m, v922, int32(176))
	mBase = m.M
	v925 = m.ExcPending
	if v925 != 0 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v931 = m.ExcPending
	if v931 != 0 {
		goto L27
	} else {
		goto L255
	}
L254:
	;
	goto L245
L255:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L256:
	;
	goto L259
L257:
	;
	goto L258
L258:
	;
	v898 = v898 + int32(1)
	goto L243
L259:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v940 = F_alloc_root(m, v938, int32(136))
	mBase = m.M
	v941 = m.ExcPending
	if v941 != 0 {
		goto L261
	} else {
		goto L262
	}
L260:
	;
	if v940 != 0 {
		goto L264
	} else {
		goto L265
	}
L261:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L27
	} else {
		goto L263
	}
L262:
	;
	goto L260
L263:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L264:
	;
	goto L267
L265:
	;
	goto L266
L266:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1025 = F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root(m, v876, v940, v1024)
	mBase = m.M
	v1026 = m.ExcPending
	if v1026 != 0 {
		goto L27
	} else {
		goto L281
	}
L267:
	;
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v950 = F_alloc_root(m, v948, int32(160))
	mBase = m.M
	v951 = m.ExcPending
	if v951 != 0 {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	if v950 != 0 {
		goto L272
	} else {
		goto L273
	}
L269:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v957 = m.ExcPending
	if v957 != 0 {
		goto L27
	} else {
		goto L271
	}
L270:
	;
	goto L268
L271:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L272:
	;
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 8, 4)))
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 84, 4)))
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 0, 4)))
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 0, 4)))
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 692, 4)))
	v967 = m.T0[v966].(func(*base.Module, int32, int32) int32)(m, v964, v898)
	mBase = m.M
	v968 = m.ExcPending
	if v968 != 0 {
		goto L27
	} else {
		goto L275
	}
L273:
	;
	goto L274
L274:
	;
	v977 = int64(0)
	v978 = F__ZN4ItemC2EP3THD(m, v940, l1)
	mBase = m.M
	v979 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 96, 4))) = v979
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 112, 1))) = uint8(v979)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 104, 8))) = v977
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 88, 4))) = v950
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 120, 8))) = v977
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 84, 4))) = v978 + int32(88)
	v995 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 68, 2))))
	v997 = v995 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 68, 2))) = uint16(v997)
	v999 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 70, 2))) = uint16(v999)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 128, 4))) = int32(16247520)
	v1010 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 4))) = int32(16246620)
	v1015 = v1010 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1015)>>(uint(int64(32))%64))) != 0 {
		goto L278
	} else {
		goto L279
	}
L275:
	;
	v972 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v950, l1, v959+int32(44), v967, int32(18559808), int32(18559800), int32(0))
	mBase = m.M
	v973 = m.ExcPending
	if v973 != 0 {
		goto L27
	} else {
		goto L276
	}
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 0, 4))) = int32(16288844)
	goto L274
L277:
	;
	goto L266
L278:
	;
	v1020 = int32(-1)
	goto L280
L279:
	;
	v1020 = base.I32_wrap_i64(v1015)
	goto L280
L280:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 4, 4))) = v1020
	goto L277
L281:
	;
	goto L258
L282:
	;
	v1193 = v1033
	goto L224
L283:
	;
	v1069 = int32(-1)
	goto L285
L284:
	;
	v1069 = base.I32_wrap_i64(v1064)
	goto L285
L285:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 4, 4))) = v1069
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 140, 4))) = v1071
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 132, 4))) = v1073
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 4, 4)))
	v1076 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 168, 4))) = v1076
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 164, 4))) = v1033 + int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 156, 4))) = v1076
	if v1071 != 0 {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v1091 = v1075
	goto L288
L287:
	;
	v1091 = v1033 + int32(132)
	goto L288
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 136, 4))) = v1091
	goto L282
L289:
	;
	v1093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1095 = F_alloc_root(m, v1093, int32(136))
	mBase = m.M
	v1096 = m.ExcPending
	if v1096 != 0 {
		goto L291
	} else {
		goto L292
	}
L290:
	;
	if v1095 != 0 {
		goto L294
	} else {
		goto L295
	}
L291:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v1102 = m.ExcPending
	if v1102 != 0 {
		goto L27
	} else {
		goto L293
	}
L292:
	;
	goto L290
L293:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L294:
	;
	goto L297
L295:
	;
	goto L296
L296:
	;
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v1173 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v866, l1, v1095, v1172)
	mBase = m.M
	v1174 = m.ExcPending
	if v1174 != 0 {
		goto L27
	} else {
		goto L310
	}
L297:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1105 = F_alloc_root(m, v1103, int32(160))
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L299
	} else {
		goto L300
	}
L298:
	;
	if v1105 != 0 {
		goto L302
	} else {
		goto L303
	}
L299:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v1112 = m.ExcPending
	if v1112 != 0 {
		goto L27
	} else {
		goto L301
	}
L300:
	;
	goto L298
L301:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L302:
	;
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 8, 4)))
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1117)), 84, 4)))
	v1122 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v1105, l1, v1114+int32(44), v1118, int32(18559808), int32(18559800), int32(0))
	mBase = m.M
	v1123 = m.ExcPending
	if v1123 != 0 {
		goto L27
	} else {
		goto L305
	}
L303:
	;
	goto L304
L304:
	;
	v1126 = int64(0)
	v1127 = F__ZN4ItemC2EP3THD(m, v1095, l1)
	mBase = m.M
	v1128 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 96, 4))) = v1128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 112, 1))) = uint8(v1128)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 104, 8))) = v1126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 88, 4))) = v1105
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 120, 8))) = v1126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 84, 4))) = v1127 + int32(88)
	v1144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 68, 2))))
	v1146 = v1144 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 68, 2))) = uint16(v1146)
	v1148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 70, 2))) = uint16(v1148)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 128, 4))) = int32(16247520)
	v1159 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 0, 4))) = int32(16246620)
	v1164 = v1159 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1164)>>(uint(int64(32))%64))) != 0 {
		goto L307
	} else {
		goto L308
	}
L305:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 0, 4))) = int32(16288844)
	goto L304
L306:
	;
	goto L296
L307:
	;
	v1169 = int32(-1)
	goto L309
L308:
	;
	v1169 = base.I32_wrap_i64(v1164)
	goto L309
L309:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1127)), 4, 4))) = v1169
	goto L306
L310:
	;
	v1175 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 168, 4))) = v1175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 156, 4))) = v1175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 164, 4))) = v1173 + int32(160)
	v1193 = v1173
	goto L224
L311:
	;
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 84, 4)))
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1193)), 0, 4)))
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 44, 4)))
	v1219 = m.T0[v1218].(func(*base.Module, int32, int32, int32) int32)(m, v1193, l1, v1216)
	mBase = m.M
	v1220 = m.ExcPending
	if v1220 != 0 {
		goto L27
	} else {
		goto L312
	}
L312:
	;
	if v1219 != 0 {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	v1221 = int32(1)
	goto L315
L314:
	;
	v1221 = v843
	goto L315
L315:
	;
	v1311 = v1221
	goto L120
L316:
	;
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1224 = F_alloc_root(m, v1222, int32(136))
	mBase = m.M
	v1225 = m.ExcPending
	if v1225 != 0 {
		goto L318
	} else {
		goto L319
	}
L317:
	;
	goto L321
L318:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v1231 = m.ExcPending
	if v1231 != 0 {
		goto L27
	} else {
		goto L320
	}
L319:
	;
	goto L317
L320:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L321:
	;
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1234 = F_alloc_root(m, v1232, int32(176))
	mBase = m.M
	v1235 = m.ExcPending
	if v1235 != 0 {
		goto L323
	} else {
		goto L324
	}
L322:
	;
	if v1234 != 0 {
		goto L326
	} else {
		goto L327
	}
L323:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v1241 = m.ExcPending
	if v1241 != 0 {
		goto L27
	} else {
		goto L325
	}
L324:
	;
	goto L322
L325:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L326:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 396, 4)))
	v1244 = m.T0[v1243].(func(*base.Module, int32) int32)(m, v520)
	mBase = m.M
	v1245 = m.ExcPending
	if v1245 != 0 {
		goto L27
	} else {
		goto L329
	}
L327:
	;
	goto L328
L328:
	;
	v1254 = int64(0)
	v1255 = F__ZN4ItemC2EP3THD(m, v1224, l1)
	mBase = m.M
	v1256 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 96, 4))) = v1256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 112, 1))) = uint8(v1256)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 104, 8))) = v1254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 88, 4))) = v1234
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 120, 8))) = v1254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 84, 4))) = v1255 + int32(88)
	v1272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 68, 2))))
	v1274 = v1272 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 68, 2))) = uint16(v1274)
	v1276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 70, 2))) = uint16(v1276)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 128, 4))) = int32(16247520)
	v1287 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 4))) = int32(16246620)
	v1292 = v1287 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v1292)>>(uint(int64(32))%64))) != 0 {
		goto L333
	} else {
		goto L334
	}
L329:
	;
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 108, 4)))
	v1247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1247)), 396, 4)))
	v1249 = m.T0[v1248].(func(*base.Module, int32) int32)(m, v520)
	mBase = m.M
	v1250 = m.ExcPending
	if v1250 != 0 {
		goto L27
	} else {
		goto L330
	}
L330:
	;
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 152, 4)))
	v1252 = F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m, v1234, l1, v1246, v1251)
	mBase = m.M
	v1253 = m.ExcPending
	if v1253 != 0 {
		goto L27
	} else {
		goto L331
	}
L331:
	;
	goto L328
L332:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4))) = v1255
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 4)))
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300)), 44, 4)))
	v1302 = m.T0[v1301].(func(*base.Module, int32, int32, int32) int32)(m, v1255, l1, v521)
	mBase = m.M
	v1303 = m.ExcPending
	if v1303 != 0 {
		goto L27
	} else {
		goto L336
	}
L333:
	;
	v1297 = int32(-1)
	goto L335
L334:
	;
	v1297 = base.I32_wrap_i64(v1292)
	goto L335
L335:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 4, 4))) = v1297
	goto L332
L336:
	;
	if v1302 == int32(0) {
		goto L118
	} else {
		goto L337
	}
L337:
	;
	v1311 = int32(1)
	goto L120
L338:
	;
	v1332 = v23 + int32(104)
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 8, 4))) = v1333
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 4, 4))) = v1335
	v1337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 12, 4))) = v1337
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v1339
	v1341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v1341
	v1343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1332)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v1343
	goto L339
L339:
	;
	v1429 = v1311
	goto L23
L340:
	;
	v1345 = F__ZN4ItemC2EP3THD(m, v547, l1)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 88, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 4, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 0, 4))) = int32(16264724)
	goto L342
L341:
	;
	goto L342
L342:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4))) = v547
	goto L118
L343:
	;
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 124, 4)))
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373)), 0, 4)))
	v1375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 300, 4)))
	m.T0[v1375].(func(*base.Module, int32))(m, v1373)
	mBase = m.M
	v1377 = m.ExcPending
	if v1377 != 0 {
		goto L27
	} else {
		goto L344
	}
L344:
	;
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 124, 4)))
	v1381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v1382 = F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m, v23+int32(92), v1380, v1381)
	mBase = m.M
	v1383 = m.ExcPending
	if v1383 != 0 {
		goto L27
	} else {
		goto L345
	}
L345:
	;
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4)))
	v498 = v1386
	v499 = v499 + int32(1)
	v501 = v522
	goto L116
L346:
	;
	F_delete_dynamic(m, v23-int32(-64))
	mBase = m.M
	v1414 = m.ExcPending
	if v1414 != 0 {
		goto L348
	} else {
		goto L349
	}
L347:
	;
	{
		m.ExcTag = uint32(v1407)
		m.ExcVals[0] = uint64(v1408)
		m.ExcPending = 1
	}
	goto L1
L348:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v1420 = m.ExcPending
	if v1420 != 0 {
		goto L1
	} else {
		goto L350
	}
L349:
	;
	goto L347
L350:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L351:
	;
	F_delete_dynamic(m, v23-int32(-64))
	mBase = m.M
	v1470 = m.ExcPending
	if v1470 != 0 {
		goto L353
	} else {
		goto L354
	}
L352:
	;
	m.G0 = v23 + int32(128)
	return v1451
L353:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v1476 = m.ExcPending
	if v1476 != 0 {
		goto L1
	} else {
		goto L355
	}
L354:
	;
	goto L352
L355:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN21Item_exists_subselectC2EP3THDP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v25 int32
	_ = v25
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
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
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	v4 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v8 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v9 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 144, 8))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 8))) = v9
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 124, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 120, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 118, 1))) = uint8(v4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 100, 8))) = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 98, 1))) = uint8(v4)
	v25 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 2))) = uint16(v25)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v4
	base.Simd_p_v128_store(m, v8, int32(152), v6, v6__h)
	base.Simd_p_v128_store(m, v8, int32(168), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 200, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 196, 4))) = v8 + int32(192)
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 2))))
	v45 = v43 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 2))) = uint16(v45)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 208, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 184, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 74, 1))) = uint8(v25)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16775540)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 224, 8))) = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 232, 1))) = uint8(v4)
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 70, 2))))
	v63 = v61 | int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 70, 2))) = uint16(v63)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v67 = F_alloc_root(m, v65, int32(32))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v76 = m.ExcPending
		if v76 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v67 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 28, 4))) = v8
			v78 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 1))) = uint8(v78)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = int32(16781016)
		} else {
		}
		v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 860, 4)))
		m.T0[v86].(func(*base.Module, int32, int32, int32))(m, v8, l2, v67)
		mBase = m.M
		v88 = m.ExcPending
		if v88 != 0 {
			v89 = int32(m.ExcTag)
			v90 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v93 = F__ZN14Item_subselectD2Ev(m, v8)
			mBase = m.M
			v94 = m.ExcPending
			if v94 != 0 {
			} else {
				{
					m.ExcTag = uint32(v89)
					m.ExcVals[0] = uint64(v90)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 41, 1))))
			v97 = int32(1)
			v98 = v96 | v97
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 41, 1))) = uint8(v98)
			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 41, 1))))
			v103 = v101 | v97
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 41, 1))) = uint8(v103)
			v105 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 74, 1))) = uint8(v105)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4))) = int32(-1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 220, 1))) = uint8(v105)
			v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 2))))
			v113 = v111 & int32(65534)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 2))) = uint16(v113)
			return v8
		}
	}
}
func F__ZN21Item_func_char_length7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, v5, l0+int32(128))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int64(0)
	} else {
		if v10 == int32(0) {
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v16)
			return int64(0)
		} else {
			v20 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v20)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 104, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, v22, v23, v23+v24)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int64(0)
			} else {
				return base.I64_extend_i32_u(v28)
			}
		}
	}
}
func F__ZN21Item_func_date_format25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v9) <= base.Ui32(int32(2)) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 860, 4)))
		m.T0[v15].(func(*base.Module, int32, int32))(m, v7+int32(8), l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
			v23 = F__Z25mark_unsupported_functionPKcS0_Pvj(m, v20, int32(8894286), l1, int32(4))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = v23
				m.G0 = v7 + int32(16)
				return v25
			}
		}
	} else {
		v25 = int32(0)
		m.G0 = v7 + int32(16)
		return v25
	}
}
func F__ZN21Item_func_dyncol_json7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, v12, l1)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 74, 1))))
		if v21 == int32(0) {
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v24
			v27 = v9 + int32(32)
			v30 = v9 + int32(16)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
			v35 = F_init_dynamic_string(m, v27, int32(0), v31<<(uint(int32(1))%32), int32(100))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				if v35 != 0 {
					v41 = int32(-3)
					if v41 == int32(0) {
						v56 = v9 + int32(32)
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v63
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v65
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(4))), 0, 4))) = v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(0)
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
						if v74 == int32(1) {
							v77 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v77)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							F_my_free(m, v79)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v71
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v72
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v73
								v85 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(base.B2i32(v73 != v85))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v85)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18484480)
								v92 = l1
								m.G0 = v9 + int32(48)
								return v92
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v72
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v73
							v85 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(base.B2i32(v73 != v85))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v85)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18484480)
							v92 = l1
							m.G0 = v9 + int32(48)
							return v92
						}
					} else {
						F__Z28dynamic_column_error_message23enum_dyncol_func_result(m, v41)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							F_dynstr_free(m, v9+int32(32))
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								v52 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v52)
								v92 = int32(0)
								m.G0 = v9 + int32(48)
								return v92
							}
						}
					}
				} else {
					v39 = F_mariadb_dyncol_json_internal(m, v30, v27, int32(1))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v41 = v39
						if v41 == int32(0) {
							v56 = v9 + int32(32)
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v63
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v65
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(4))), 0, 4))) = v67
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(0)
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
							if v74 == int32(1) {
								v77 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v77)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								F_my_free(m, v79)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v71
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v72
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v73
									v85 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(base.B2i32(v73 != v85))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v85)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18484480)
									v92 = l1
									m.G0 = v9 + int32(48)
									return v92
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v71
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v72
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v73
								v85 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(base.B2i32(v73 != v85))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v85)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18484480)
								v92 = l1
								m.G0 = v9 + int32(48)
								return v92
							}
						} else {
							F__Z28dynamic_column_error_message23enum_dyncol_func_result(m, v41)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								F_dynstr_free(m, v9+int32(32))
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									v52 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v52)
									v92 = int32(0)
									m.G0 = v9 + int32(48)
									return v92
								}
							}
						}
					}
				}
			}
		} else {
			v52 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v52)
			v92 = int32(0)
			m.G0 = v9 + int32(48)
			return v92
		}
	}
}
func F__ZN21Item_func_from_base64D2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16530228)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN21Item_func_json_format7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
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
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 164, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32) int32)(m, v15, l0+int32(132))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v26)
		if v26 != 0 {
			v113 = int32(0)
			m.G0 = v12 + int32(16)
			return v113
		} else {
			v29 = m.G1
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(372))), 0, 4)))
			v33 = int32(4)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			if v34 != int32(3) {
				v64 = v33
				v67 = l0 + int32(156)
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
				v72 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4))) = v72
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4))) = v68
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 104, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v69 + v70
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v69
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4))) = v76
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 68, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = int32(6)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = int32(15988984)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4))) = v72
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4))) = v72
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v32 + int32(10404)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
				v94 = F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m, v67, l1, v93, v64)
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
					return int32(0)
				} else {
					if v94 == int32(0) {
						v113 = l1
						m.G0 = v12 + int32(16)
						return v113
					} else {
						v98 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v98)
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 860, 4)))
						m.T0[v104].(func(*base.Module, int32, int32))(m, v12+int32(8), l0)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							v107 = int32(0)
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
							F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v100, v67, v108, v107, int32(1))
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								v113 = v107
								m.G0 = v12 + int32(16)
								return v113
							}
						}
					}
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
				if base.Ui32(v37) < base.Ui32(int32(2)) {
					v64 = v33
					v67 = l0 + int32(156)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
					v72 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4))) = v72
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4))) = v68
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 104, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v69 + v70
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4))) = v76
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 68, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = int32(15988984)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4))) = v72
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4))) = v72
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v32 + int32(10404)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					v94 = F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m, v67, l1, v93, v64)
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						return int32(0)
					} else {
						if v94 == int32(0) {
							v113 = l1
							m.G0 = v12 + int32(16)
							return v113
						} else {
							v98 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v98)
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 860, 4)))
							m.T0[v104].(func(*base.Module, int32, int32))(m, v12+int32(8), l0)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								v107 = int32(0)
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
								F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v100, v67, v108, v107, int32(1))
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									return int32(0)
								} else {
									v113 = v107
									m.G0 = v12 + int32(16)
									return v113
								}
							}
						}
					}
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 132, 4)))
					v44 = m.T0[v43].(func(*base.Module, int32) int64)(m, v41)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
						v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 74, 1))))
						if v48 == int32(1) {
							v51 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v51)
							v113 = int32(0)
							m.G0 = v12 + int32(16)
							return v113
						} else {
							v55 = base.I32_wrap_i64(v44)
							v56 = int32(0)
							if v56 < v55 {
								v59 = v55
							} else {
								v59 = v56
							}
							if int32(8) <= v59 {
								v62 = int32(8)
							} else {
								v62 = v59
							}
							v64 = v62
							v67 = l0 + int32(156)
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
							v72 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4))) = v72
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4))) = v68
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 104, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v69 + v70
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4))) = v76
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 68, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = int32(6)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = int32(15988984)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4))) = v72
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4))) = v72
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v32 + int32(10404)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
							v94 = F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m, v67, l1, v93, v64)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								return int32(0)
							} else {
								if v94 == int32(0) {
									v113 = l1
									m.G0 = v12 + int32(16)
									return v113
								} else {
									v98 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v98)
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 860, 4)))
									m.T0[v104].(func(*base.Module, int32, int32))(m, v12+int32(8), l0)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										v107 = int32(0)
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
										F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v100, v67, v108, v107, int32(1))
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return int32(0)
										} else {
											v113 = v107
											m.G0 = v12 + int32(16)
											return v113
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
func F__ZN21Item_func_json_search7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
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
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v177 int32
	_ = v177
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v498 int32
	_ = v498
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v685 int32
	_ = v685
	v3 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(16)
	m.G0 = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 164, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, v30, l0+int32(140))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 148, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, v40, l0+int32(164))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v47 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v47
	v49 = int32(1)
	if v35 == v47 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v685)
	m.G0 = v27 + int32(16)
	return v669
L5:
	;
	v669 = int32(0)
	v685 = v49
	goto L4
L6:
	;
	goto L7
L7:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	if v53 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v669 = int32(0)
	v685 = v49
	goto L4
L9:
	;
	goto L10
L10:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 74, 1))))
	if v59 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v669 = int32(0)
	v685 = v49
	goto L4
L12:
	;
	goto L13
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 74, 1))))
	if v62 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v669 = int32(0)
	v685 = v49
	goto L4
L15:
	;
	goto L16
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))))
	v69 = l0 + int32(236)
	v70 = F__ZL16parse_one_or_allPK9Item_funcP4ItemPbbS4_(m, l0, v64, l0+int32(238), v67, v69)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	if v70 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v669 = int32(0)
	v685 = v49
	goto L4
L19:
	;
	goto L20
L20:
	;
	v73 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v73
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v75
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(5)) <= base.Ui32(v79) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 860, 4)))
	m.T0[v659].(func(*base.Module, int32, int32))(m, v27+int32(8), l0)
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L1
	} else {
		goto L126
	}
L22:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 860, 4)))
	m.T0[v623].(func(*base.Module, int32, int32))(m, v27+int32(8), l0)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L1
	} else {
		goto L124
	}
L23:
	;
	v86 = int32(16)
	v87 = v3
	v88 = v3
	v94 = int32(4)
	v99 = v3
	goto L26
L24:
	;
	v177 = v3
	goto L25
L25:
	;
	v187 = l0 + int32(212)
	v189 = l0 + int32(392)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v195 = l0 + int32(248)
	v196 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 16, 4))) = v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 20, 4))) = v190
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 104, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4))) = v191 + v192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 24, 4))) = v200
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 100, 4))) = int32(15988984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 32, 4))) = v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 96, 4))) = v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 60, 4))) = int32(-1)
	goto L38
L26:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v109 = v108 + v87
	v111 = v109 + int32(68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(0)
	v115 = v109 + int32(73)
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	if v116 != 0 {
		v144 = v99
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v177 = base.B2i32(v144 != int32(0))
	goto L25
L28:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v86)), 0, 4)))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 74, 1))))
	if v148 != 0 {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v86)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 148, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32, int32) int32)(m, v119, v120+v88)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	if v124 == int32(0) {
		v144 = v99
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	v132 = F_json_path_setup(m, v109, v128, v129, v129+v130)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	if v132 != 0 {
		goto L22
	} else {
		goto L33
	}
L33:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(72))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v136)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v144 = v138&int32(16) | v99
	goto L28
L34:
	;
	v669 = int32(0)
	v685 = v49
	goto L4
L35:
	;
	goto L36
L36:
	;
	v157 = v94 + int32(1)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v157) < base.Ui32(v158) {
		v86 = v86 + int32(4)
		v87 = v87 + int32(80)
		v88 = v88 + int32(24)
		v94 = v157
		v99 = v144
		goto L26
	} else {
		goto L37
	}
L37:
	;
	goto L27
L38:
	;
	v215 = F_json_get_path_next(m, v189, v195)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L1
	} else {
		goto L40
	}
L39:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	if v596 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L40:
	;
	if v215 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v222 = l0 + int32(496)
	v246 = v3
	goto L44
L42:
	;
	v570 = v3
	goto L43
L43:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 4)))
	if v571 != 0 {
		goto L21
	} else {
		goto L112
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = int32(0)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4)))
	if base.B2i32(v249 == int32(2))&v177 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v570 = v542
	goto L43
L46:
	;
	v255 = F_json_skip_array_and_count(m, v189, v27+int32(8))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L1
	} else {
		goto L49
	}
L47:
	;
	v280 = v249
	goto L48
L48:
	;
	if v280 < int32(3) {
		v542 = v246
		goto L60
	} else {
		goto L61
	}
L49:
	;
	if v255 != 0 {
		goto L21
	} else {
		goto L50
	}
L50:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 525, 1))))
	if v257&int32(2) != 0 {
		goto L21
	} else {
		goto L51
	}
L51:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if base.Ui32(v261) <= base.Ui32(v260) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v264 = F_mem_root_allocate_dynamic(m, v263, v222, v260)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L1
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v270 != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	if v264 != 0 {
		goto L21
	} else {
		goto L56
	}
L56:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 4))) = v266 + int32(1)
	goto L54
L57:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4)))
	base.MemoryCopy(m, v271+v260*v270, v27+int32(8), v270)
	goto L59
L58:
	;
	goto L59
L59:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4)))
	v280 = v277
	goto L48
L60:
	;
	v543 = F_json_get_path_next(m, v189, v195)
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L1
	} else {
		goto L110
	}
L61:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v283) < base.Ui32(int32(5)) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v371 = int32(0)
	v372 = m.G0
	v374 = v372 - int32(32)
	m.G0 = v374
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 36, 4)))
	if v376 == int32(3) {
		goto L72
	} else {
		goto L73
	}
L63:
	;
	if v283-int32(4) <= int32(0) {
		v542 = v246
		goto L60
	} else {
		goto L64
	}
L64:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v297 = v292 + int32(60)
	v300 = v283 - int32(3)
	goto L65
L65:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297-int32(28))), 0, 4)))
	v324 = int32(20)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	v337 = F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_(m, v297-int32(32), v323+v324, v323+v326*v324, l0+int32(276), v330+v324, v330+v333*v324, v280, v222)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L1
	} else {
		goto L67
	}
L66:
	;
	v542 = v246
	goto L60
L67:
	;
	if int32(0) <= v337 {
		goto L62
	} else {
		goto L68
	}
L68:
	;
	v343 = int32(1)
	v344 = v300 - v343
	if v343 < v344 {
		v297 = v297 + int32(80)
		v300 = v344
		goto L65
	} else {
		goto L69
	}
L69:
	;
	goto L66
L70:
	;
	m.G0 = v374 + int32(32)
	if v488 == int32(0) {
		v542 = v246
		goto L60
	} else {
		goto L98
	}
L71:
	;
	v399 = l0 + int32(192)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 60, 4)))
	if base.Ui32(v401) <= base.Ui32(v400) {
		v416 = v400
		v417 = v401
		goto L77
	} else {
		goto L78
	}
L72:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 48, 4)))
	if v379 != 0 {
		goto L71
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 40, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 60, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	v389 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18549393, 0, 1))))
	v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18549392, 0, 1))))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 108, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 28, 4)))
	v394 = m.T0[v393].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v380, v381, v381+v382, v384, v384+v385, v387, v389, v391)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L1
	} else {
		goto L76
	}
L75:
	;
	goto L74
L76:
	;
	v488 = base.B2i32(v394 == int32(0))
	goto L70
L77:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 20, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 40, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	v424 = F_json_unescape(m, v419, v420, v417+v420, v419, v422, v416+v422)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L1
	} else {
		goto L85
	}
L78:
	;
	v404 = int32(1024)
	v405 = base.I32_div_s(v401, v404)
	v409 = v405<<(uint(int32(10))%32) + v404
	if base.Ui32(v409) <= base.Ui32(v400) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v411 = v400
	goto L81
L80:
	;
	v411 = int32(0)
	goto L81
L81:
	;
	if v411 != 0 {
		v416 = v400
		v417 = v401
		goto L77
	} else {
		goto L82
	}
L82:
	;
	v412 = F__ZN13Binary_string10real_allocEm(m, v399, v409)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L1
	} else {
		goto L83
	}
L83:
	;
	if v412 != 0 {
		v488 = v371
		goto L70
	} else {
		goto L84
	}
L84:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 60, 4)))
	v416 = v414
	v417 = v415
	goto L77
L85:
	;
	if v424 <= int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v428 = m.G1
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428+int32(372))), 0, 4)))
	goto L89
L87:
	;
	goto L88
L88:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	v475 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18549393, 0, 1))))
	v477 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18549392, 0, 1))))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 108, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 28, 4)))
	v480 = m.T0[v479].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v467, v468, v424+v468, v470, v470+v471, v473, v475, v477)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L1
	} else {
		goto L97
	}
L89:
	;
	if v431 == int32(0) {
		v488 = v371
		goto L70
	} else {
		goto L90
	}
L90:
	;
	switch v424 + int32(2) {
	case 0:
		goto L91
	case 1:
		goto L92
	default:
		v488 = v371
		goto L70
	}
L91:
	;
	v442 = m.G1
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442+int32(372))), 0, 4)))
	goto L94
L92:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4))) = v436
	F_my_error(m, int32(1037), int32(0), v374)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L1
	} else {
		goto L93
	}
L93:
	;
	v488 = v371
	goto L70
L94:
	;
	v446 = m.G1
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+int32(372))), 0, 4)))
	goto L95
L95:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2516, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 12, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 140, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 24, 4))) = v453 - v454
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 20, 4))) = int32(8546019)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4))) = int32(0)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v445, int32(1), int32(4035), v452, v374+int32(16))
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L1
	} else {
		goto L96
	}
L96:
	;
	v488 = v371
	goto L70
L97:
	;
	v488 = base.B2i32(v480 == int32(0))
	goto L70
L98:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v498 + int32(1)
	if v498 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v516 == int32(1) {
		v595 = v515
		goto L39
	} else {
		goto L109
	}
L100:
	;
	v504 = F__ZL16append_json_pathP6StringPK14st_json_path_t(m, v187, v195)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L1
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v510 = F__ZN6String6appendEPKcm(m, v187, int32(8929302), int32(2))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L1
	} else {
		goto L105
	}
L103:
	;
	if v504 == int32(0) {
		v515 = v246
		goto L99
	} else {
		goto L104
	}
L104:
	;
	goto L21
L105:
	;
	if v510 != 0 {
		goto L21
	} else {
		goto L106
	}
L106:
	;
	v513 = F__ZL16append_json_pathP6StringPK14st_json_path_t(m, v187, v195)
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L1
	} else {
		goto L107
	}
L107:
	;
	if v513 != 0 {
		goto L21
	} else {
		goto L108
	}
L108:
	;
	v515 = int32(1)
	goto L99
L109:
	;
	v542 = v515
	goto L60
L110:
	;
	if v543 == int32(0) {
		v246 = v542
		goto L44
	} else {
		goto L111
	}
L111:
	;
	goto L45
L112:
	;
	v595 = v570
	goto L39
L113:
	;
	v669 = int32(0)
	v685 = v49
	goto L4
L114:
	;
	goto L115
L115:
	;
	if v595 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v669 = l1
	v685 = int32(0)
	goto L4
L117:
	;
	v600 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 1))) = uint8(v600)
	v605 = F__ZN6String6appendEPKcm(m, l1, v27+int32(8), int32(1))
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L1
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	F__ZN6String6appendERKS_(m, l1, v187)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L1
	} else {
		goto L123
	}
L120:
	;
	F__ZN6String6appendERKS_(m, l1, v187)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L1
	} else {
		goto L121
	}
L121:
	;
	v609 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 1))) = uint8(v609)
	v614 = F__ZN6String6appendEPKcm(m, l1, v27+int32(8), int32(1))
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L1
	} else {
		goto L122
	}
L122:
	;
	goto L116
L123:
	;
	goto L116
L124:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v619, v109, v626, v94, int32(1))
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L1
	} else {
		goto L125
	}
L125:
	;
	v669 = int32(0)
	v685 = v49
	goto L4
L126:
	;
	v662 = int32(0)
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v655, v189, v663, v662, int32(1))
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L1
	} else {
		goto L127
	}
L127:
	;
	v669 = v662
	v685 = v49
	goto L4
}
func F__ZN21Item_func_lpad_oracle18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = F__ZN13Item_func_pad18fix_length_and_decEP3THD(m, l0, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v9 = v7 | int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v9)
		return v3
	}
}
func F__ZN21Item_func_time_to_sec6int_opEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1884, 1))))
	if v18&int32(4) != 0 {
		v21 = int32(64)
	} else {
		v21 = int32(32)
	}
	v24 = base.I64_extend_i32_u(v21) | int64(8623489028)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v24
	F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), v13, v6+int32(-4), v15, v8)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		return int64(0)
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
		v37 = base.B2i32(v35 != int32(2))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v37)
		if v37 == int32(0) {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
			v52 = base.I64_extend_i32_u(v43 + (v44*int32(60) + v47*int32(3600)))
			v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
			if v54 != 0 {
				v55 = int64(0) - v52
			} else {
				v55 = v52
			}
			v56 = v55
		} else {
			v56 = int64(0)
		}
		m.G0 = v8 - int32(-64)
		return v56
	}
}
