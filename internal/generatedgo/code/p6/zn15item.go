package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Item_bool_func226add_key_fields_optimize_opEP4JOINPP9KEY_FIELDPjyPP14SARGABLE_PARAMb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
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
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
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
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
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
	var v99 int64
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 396, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
		v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v19)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			if v23 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(-1)
				v70 = F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi(m, l0, v13+int32(12), v13+int32(8))
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return
				} else {
					if v70 == int32(0) {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 396, 4)))
						v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v88)
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 112, 4)))
							v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return
							} else {
								if v95 != 0 {
									m.G0 = v13 + int32(16)
									return
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 236, 4)))
									v99 = m.T0[v98].(func(*base.Module, int32) int64)(m, v88)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return
									} else {
										if v99&int64(4611686018427387904) != int64(0) {
											m.G0 = v13 + int32(16)
											return
										} else {
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 396, 4)))
											v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v88)
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												return
											} else {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 140, 4)))
												if v110 == int32(0) {
													v119 = int32(0)
												} else {
													v114 = v110
													for {
														v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 164, 4)))
														if v116 != 0 {
															v114 = v116
															continue
														} else {
															break
														}
														break
													}
													v119 = v114
												}
												if v119 != 0 {
													m.G0 = v13 + int32(16)
													return
												} else {
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 396, 4)))
													v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v122)
													mBase = m.M
													v126 = m.ExcPending
													if v126 != 0 {
														return
													} else {
														v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
														F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v120, l0, v125, l6, v127, int32(1), l4, l5, int32(0))
														mBase = m.M
														v131 = m.ExcPending
														if v131 != 0 {
															return
														} else {
															m.G0 = v13 + int32(16)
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
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
						v76 = int32(0)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
						F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v74, l0, v75, v76, v77+v78<<(uint(int32(2))%32), int32(1), l4, l5, v76)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return
						} else {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 396, 4)))
							v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v88)
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return
							} else {
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 112, 4)))
								v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return
								} else {
									if v95 != 0 {
										m.G0 = v13 + int32(16)
										return
									} else {
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 236, 4)))
										v99 = m.T0[v98].(func(*base.Module, int32) int64)(m, v88)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return
										} else {
											if v99&int64(4611686018427387904) != int64(0) {
												m.G0 = v13 + int32(16)
												return
											} else {
												v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 396, 4)))
												v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v88)
												mBase = m.M
												v108 = m.ExcPending
												if v108 != 0 {
													return
												} else {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 140, 4)))
													if v110 == int32(0) {
														v119 = int32(0)
													} else {
														v114 = v110
														for {
															v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 164, 4)))
															if v116 != 0 {
																v114 = v116
																continue
															} else {
																break
															}
															break
														}
														v119 = v114
													}
													if v119 != 0 {
														m.G0 = v13 + int32(16)
														return
													} else {
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
														v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 396, 4)))
														v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v122)
														mBase = m.M
														v126 = m.ExcPending
														if v126 != 0 {
															return
														} else {
															v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
															F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v120, l0, v125, l6, v127, int32(1), l4, l5, int32(0))
															mBase = m.M
															v131 = m.ExcPending
															if v131 != 0 {
																return
															} else {
																m.G0 = v13 + int32(16)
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
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32) int64)(m, v16)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					if v27&int64(4611686018427387904) != int64(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(-1)
						v70 = F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi(m, l0, v13+int32(12), v13+int32(8))
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							return
						} else {
							if v70 == int32(0) {
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 396, 4)))
								v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v88)
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									return
								} else {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 112, 4)))
									v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return
									} else {
										if v95 != 0 {
											m.G0 = v13 + int32(16)
											return
										} else {
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 236, 4)))
											v99 = m.T0[v98].(func(*base.Module, int32) int64)(m, v88)
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
												return
											} else {
												if v99&int64(4611686018427387904) != int64(0) {
													m.G0 = v13 + int32(16)
													return
												} else {
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 396, 4)))
													v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v88)
													mBase = m.M
													v108 = m.ExcPending
													if v108 != 0 {
														return
													} else {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 140, 4)))
														if v110 == int32(0) {
															v119 = int32(0)
														} else {
															v114 = v110
															for {
																v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 164, 4)))
																if v116 != 0 {
																	v114 = v116
																	continue
																} else {
																	break
																}
																break
															}
															v119 = v114
														}
														if v119 != 0 {
															m.G0 = v13 + int32(16)
															return
														} else {
															v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
															v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
															v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
															v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 396, 4)))
															v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v122)
															mBase = m.M
															v126 = m.ExcPending
															if v126 != 0 {
																return
															} else {
																v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v120, l0, v125, l6, v127, int32(1), l4, l5, int32(0))
																mBase = m.M
																v131 = m.ExcPending
																if v131 != 0 {
																	return
																} else {
																	m.G0 = v13 + int32(16)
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
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
								v76 = int32(0)
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v74, l0, v75, v76, v77+v78<<(uint(int32(2))%32), int32(1), l4, l5, v76)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return
								} else {
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 396, 4)))
									v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v88)
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return
									} else {
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 112, 4)))
										v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return
										} else {
											if v95 != 0 {
												m.G0 = v13 + int32(16)
												return
											} else {
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 236, 4)))
												v99 = m.T0[v98].(func(*base.Module, int32) int64)(m, v88)
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
													return
												} else {
													if v99&int64(4611686018427387904) != int64(0) {
														m.G0 = v13 + int32(16)
														return
													} else {
														v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
														v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 396, 4)))
														v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v88)
														mBase = m.M
														v108 = m.ExcPending
														if v108 != 0 {
															return
														} else {
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 140, 4)))
															if v110 == int32(0) {
																v119 = int32(0)
															} else {
																v114 = v110
																for {
																	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 164, 4)))
																	if v116 != 0 {
																		v114 = v116
																		continue
																	} else {
																		break
																	}
																	break
																}
																v119 = v114
															}
															if v119 != 0 {
																m.G0 = v13 + int32(16)
																return
															} else {
																v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
																v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
																v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 396, 4)))
																v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v122)
																mBase = m.M
																v126 = m.ExcPending
																if v126 != 0 {
																	return
																} else {
																	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																	F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v120, l0, v125, l6, v127, int32(1), l4, l5, int32(0))
																	mBase = m.M
																	v131 = m.ExcPending
																	if v131 != 0 {
																		return
																	} else {
																		m.G0 = v13 + int32(16)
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
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 396, 4)))
						v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v16)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 140, 4)))
							if v38 == int32(0) {
								v47 = int32(0)
							} else {
								v42 = v38
								for {
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 164, 4)))
									if v44 != 0 {
										v42 = v44
										continue
									} else {
										break
									}
									break
								}
								v47 = v42
							}
							if v47 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(-1)
								v70 = F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi(m, l0, v13+int32(12), v13+int32(8))
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									return
								} else {
									if v70 == int32(0) {
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 396, 4)))
										v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v88)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return
										} else {
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 112, 4)))
											v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												return
											} else {
												if v95 != 0 {
													m.G0 = v13 + int32(16)
													return
												} else {
													v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
													v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 236, 4)))
													v99 = m.T0[v98].(func(*base.Module, int32) int64)(m, v88)
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
														return
													} else {
														if v99&int64(4611686018427387904) != int64(0) {
															m.G0 = v13 + int32(16)
															return
														} else {
															v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
															v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 396, 4)))
															v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v88)
															mBase = m.M
															v108 = m.ExcPending
															if v108 != 0 {
																return
															} else {
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 140, 4)))
																if v110 == int32(0) {
																	v119 = int32(0)
																} else {
																	v114 = v110
																	for {
																		v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 164, 4)))
																		if v116 != 0 {
																			v114 = v116
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v119 = v114
																}
																if v119 != 0 {
																	m.G0 = v13 + int32(16)
																	return
																} else {
																	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
																	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
																	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 396, 4)))
																	v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v122)
																	mBase = m.M
																	v126 = m.ExcPending
																	if v126 != 0 {
																		return
																	} else {
																		v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																		F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v120, l0, v125, l6, v127, int32(1), l4, l5, int32(0))
																		mBase = m.M
																		v131 = m.ExcPending
																		if v131 != 0 {
																			return
																		} else {
																			m.G0 = v13 + int32(16)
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
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
										v76 = int32(0)
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
										F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v74, l0, v75, v76, v77+v78<<(uint(int32(2))%32), int32(1), l4, l5, v76)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											return
										} else {
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 396, 4)))
											v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v88)
											mBase = m.M
											v92 = m.ExcPending
											if v92 != 0 {
												return
											} else {
												v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
												v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 112, 4)))
												v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
												mBase = m.M
												v96 = m.ExcPending
												if v96 != 0 {
													return
												} else {
													if v95 != 0 {
														m.G0 = v13 + int32(16)
														return
													} else {
														v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
														v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 236, 4)))
														v99 = m.T0[v98].(func(*base.Module, int32) int64)(m, v88)
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
															return
														} else {
															if v99&int64(4611686018427387904) != int64(0) {
																m.G0 = v13 + int32(16)
																return
															} else {
																v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
																v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 396, 4)))
																v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v88)
																mBase = m.M
																v108 = m.ExcPending
																if v108 != 0 {
																	return
																} else {
																	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 140, 4)))
																	if v110 == int32(0) {
																		v119 = int32(0)
																	} else {
																		v114 = v110
																		for {
																			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 164, 4)))
																			if v116 != 0 {
																				v114 = v116
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v119 = v114
																	}
																	if v119 != 0 {
																		m.G0 = v13 + int32(16)
																		return
																	} else {
																		v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																		v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
																		v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
																		v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 396, 4)))
																		v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v122)
																		mBase = m.M
																		v126 = m.ExcPending
																		if v126 != 0 {
																			return
																		} else {
																			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																			F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v120, l0, v125, l6, v127, int32(1), l4, l5, int32(0))
																			mBase = m.M
																			v131 = m.ExcPending
																			if v131 != 0 {
																				return
																			} else {
																				m.G0 = v13 + int32(16)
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
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 396, 4)))
								v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v50)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v48, l0, v53, l6, v55+int32(4), int32(1), l4, l5, int32(0))
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return
									} else {
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 396, 4)))
										v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v88)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return
										} else {
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 112, 4)))
											v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v91)
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												return
											} else {
												if v95 != 0 {
													m.G0 = v13 + int32(16)
													return
												} else {
													v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
													v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 236, 4)))
													v99 = m.T0[v98].(func(*base.Module, int32) int64)(m, v88)
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
														return
													} else {
														if v99&int64(4611686018427387904) != int64(0) {
															m.G0 = v13 + int32(16)
															return
														} else {
															v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
															v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 396, 4)))
															v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v88)
															mBase = m.M
															v108 = m.ExcPending
															if v108 != 0 {
																return
															} else {
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 140, 4)))
																if v110 == int32(0) {
																	v119 = int32(0)
																} else {
																	v114 = v110
																	for {
																		v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 164, 4)))
																		if v116 != 0 {
																			v114 = v116
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v119 = v114
																}
																if v119 != 0 {
																	m.G0 = v13 + int32(16)
																	return
																} else {
																	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
																	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
																	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 396, 4)))
																	v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v122)
																	mBase = m.M
																	v126 = m.ExcPending
																	if v126 != 0 {
																		return
																	} else {
																		v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																		F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v120, l0, v125, l6, v127, int32(1), l4, l5, int32(0))
																		mBase = m.M
																		v131 = m.ExcPending
																		if v131 != 0 {
																			return
																		} else {
																			m.G0 = v13 + int32(16)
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
				}
			}
		}
	}
}
func F__ZN15Item_bool_func27is_nullEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 348, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			v20 = int32(1)
			return v20
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 348, 4)))
			v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v14)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				v20 = v17
				return v20
			}
		}
	}
}
func F__ZN15Item_cache_date12make_literalEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458984, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458944, 0, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v6+int32(12), l1, l0, v11|v13)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4)))
		if v19 == int32(1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4))) = int32(0)
			v24, v24__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v6, int32(24), v24, v24__h)
		} else {
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v29 = F_alloc_root(m, v27, int32(120))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v29 != 0 {
				F__ZN17Item_date_literalC2EP3THDPK4Date(m, v29, l1, v6+int32(12))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					m.G0 = v6 + int32(48)
					return v29
				}
			} else {
				m.G0 = v6 + int32(48)
				return v29
			}
		}
	}
}
func F__ZN15Item_dyncol_get11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int64
	_ = v89
	var v94 int32
	_ = v94
	var v98 int64
	_ = v98
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v139 int64
	_ = v139
	var v140 int32
	_ = v140
	var v144 int64
	_ = v144
	var v146 int64
	_ = v146
	var v147 int64
	_ = v147
	var v149 int64
	_ = v149
	var v155 int64
	_ = v155
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int64
	_ = v194
	var v195 int32
	_ = v195
	var v204 int64
	_ = v204
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v243 int32
	_ = v243
	var v246 int64
	_ = v246
	var v247 int32
	_ = v247
	var v252 int64
	_ = v252
	var v253 int64
	_ = v253
	var v256 int64
	_ = v256
	var v257 int64
	_ = v257
	var v263 int64
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v275 int64
	_ = v275
	var v281 int32
	_ = v281
	var v282 int64
	_ = v282
	var v289 int64
	_ = v289
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v298 int64
	_ = v298
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v322 int64
	_ = v322
	var v329 int32
	_ = v329
	var v333 int64
	_ = v333
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v356 int64
	_ = v356
	var v359 int64
	_ = v359
	var v363 int32
	_ = v363
	var v364 int64
	_ = v364
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v375 int64
	_ = v375
	var v376 int32
	_ = v376
	var v381 int64
	_ = v381
	var v383 int64
	_ = v383
	var v384 int64
	_ = v384
	var v386 int64
	_ = v386
	var v392 int64
	_ = v392
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v407 int64
	_ = v407
	var v414 int64
	_ = v414
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v423 int64
	_ = v423
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v445 int32
	_ = v445
	var v447 int64
	_ = v447
	var v454 int32
	_ = v454
	var v458 int64
	_ = v458
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v483 int64
	_ = v483
	var v486 int64
	_ = v486
	var v490 int32
	_ = v490
	var v491 int64
	_ = v491
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	var v501 int64
	_ = v501
	var v503 int32
	_ = v503
	var v508 int64
	_ = v508
	var v510 int64
	_ = v510
	var v511 int64
	_ = v511
	var v513 int64
	_ = v513
	var v519 int64
	_ = v519
	var v524 int32
	_ = v524
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v545 int32
	_ = v545
	var v548 int64
	_ = v548
	var v556 int64
	_ = v556
	var v559 int64
	_ = v559
	var v571 int32
	_ = v571
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 float64
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v608 int32
	_ = v608
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v657, v657__h uint64
	_, _ = v657, v657__h
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v686 int32
	_ = v686
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v830 int32
	_ = v830
	var v831 int64
	_ = v831
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v889 int32
	_ = v889
	var v895 int64
	_ = v895
	var v897 int64
	_ = v897
	var v898 int32
	_ = v898
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v910 int32
	_ = v910
	var v927 int32
	_ = v927
	var v928 int64
	_ = v928
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v952 int32
	_ = v952
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v970 int32
	_ = v970
	v9 = m.G0
	v11 = v9 - int32(720)
	m.G0 = v11
	v13 = m.G1
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
	v17 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4))) = v11 + int32(574)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 2))) = uint16(v17)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 8))) = int64(343597383680)
	v32 = F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String(m, l0, v16, v11+int32(656), v11+int32(552))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		v927 = int32(m.ExcTag)
		v928 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
		if v931 == int32(1) {
			v934 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v934)
			v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
			F_my_free(m, v936)
			mBase = m.M
			v938 = m.ExcPending
			if v938 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v946 = m.ExcPending
				if v946 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v927)
					m.ExcVals[0] = uint64(v928)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v927)
				m.ExcVals[0] = uint64(v928)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v32 != 0 {
			v952 = int32(0)
			v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
			if v957 == int32(1) {
				v960 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
				v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
				F_my_free(m, v962)
				mBase = m.M
				v964 = m.ExcPending
				if v964 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v970 = m.ExcPending
					if v970 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v11 + int32(720)
					return v952
				}
			} else {
				m.G0 = v11 + int32(720)
				return v952
			}
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 656, 4)))
			switch v34 {
			case 0, 9:
				v948 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v948)
				v952 = int32(0)
				v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
				if v957 == int32(1) {
					v960 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
					v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
					F_my_free(m, v962)
					mBase = m.M
					v964 = m.ExcPending
					if v964 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v970 = m.ExcPending
						if v970 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v11 + int32(720)
						return v952
					}
				} else {
					m.G0 = v11 + int32(720)
					return v952
				}
			case 1:
				v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 664, 8)))
				v195 = int32(0)
				v204 = int64(base.Ui64(v194) >> (uint(int64(63)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v204)
				if v194 < int64(0) {
					if v194 == int64(-9223372036854775807-1) {
						v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v211 <= int32(2) {
							v215 = v211
							v216 = int32(2)
						} else {
							v215 = int32(3)
							v216 = v195
						}
						v217 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v217
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v215*int32(9) - int32(8)
						if v215 == v217 {
							v532 = v216
							v571 = v532
						} else {
							v227 = v215 << (uint(int32(2)) % 32)
							v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							if v215 == int32(1) {
								v545 = v228 + v227
								v548 = int64(-9223372036854775807 - 1)
								v556 = base.I64_div_u_s(v548, int64(1000000000))
								v559 = v556*int64(3294967296) + v548
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545-int32(4))), 0, 4))) = uint32(v559)
								v571 = v216
							} else {
								v243 = v228 + v227 - int32(8)
								v246 = int64(-9223372036854775807 - 1)
								v247 = v215 & int32(-2)
								for {
									v252 = base.I64_div_u_s(v246, int64(1000000000000000000))
									v253 = int64(3294967296)
									v256 = base.I64_div_u_s(v246, int64(1000000000))
									v257 = v252*v253 + v256
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = uint32(v257)
									v263 = v246 + v256*v253
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(4))), 0, 4))) = uint32(v263)
									v266 = v243 - int32(8)
									v268 = v247 - int32(2)
									if v268 != 0 {
										v243 = v266
										v246 = v252
										v247 = v268
										continue
									} else {
										break
									}
									break
								}
								if v215&int32(1) == int32(0) {
									v532 = v216
									v571 = v532
								} else {
									v545 = v266 + int32(8)
									v548 = v252
									v556 = base.I64_div_u_s(v548, int64(1000000000))
									v559 = v556*int64(3294967296) + v548
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545-int32(4))), 0, 4))) = uint32(v559)
									v571 = v216
								}
							}
						}
					} else {
						v273 = int32(1)
						v275 = int64(0) - v194
						if base.Ui64(int64(1000000000)) <= base.Ui64(v275) {
							v281 = v273
							v282 = v275
							for {
								v289 = base.I64_div_u_s(v282, int64(1000000000))
								v291 = v281 + int32(1)
								if base.Ui64(int64(999999999999999999)) < base.Ui64(v282) {
									v281 = v291
									v282 = v289
									continue
								} else {
									break
								}
								break
							}
							v297 = v291
							v298 = v289
						} else {
							v297 = v273
							v298 = v275
						}
						v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v304 < v297 {
							v307 = v304
							v308 = int32(2)
						} else {
							v307 = v297
							v308 = v195
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
						v311 = int32(9)
						v314 = v307*v311 - v311
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v314
						if v298 != int64(0) {
							v320 = v314
							v322 = v298
							for {
								v329 = v320 + int32(1)
								v333 = base.I64_div_u_s(v322, int64(10))
								if base.Ui64(int64(9)) < base.Ui64(v322) {
									v320 = v329
									v322 = v333
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v329
						} else {
						}
						if v307 == int32(0) {
							v532 = v308
						} else {
							v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v350 = v347 + v307<<(uint(int32(2))%32)
							if v307&int32(1) != 0 {
								v354 = v350 - int32(4)
								v356 = base.I64_div_u_s(v275, int64(1000000000))
								v359 = v356*int64(3294967296) - v194
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4))) = uint32(v359)
								v363 = v354
								v364 = v356
								v365 = v307 - int32(1)
							} else {
								v363 = v350
								v364 = v275
								v365 = v307
							}
							if v307 == int32(1) {
								v532 = v308
							} else {
								v372 = v363 - int32(8)
								v375 = v364
								v376 = v365
								for {
									v381 = base.I64_div_u_s(v375, int64(1000000000))
									v383 = base.I64_div_u_s(v375, int64(1000000000000000000))
									v384 = int64(3294967296)
									v386 = v381 + v383*v384
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4))) = uint32(v386)
									v392 = v381*v384 + v375
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+int32(4))), 0, 4))) = uint32(v392)
									v397 = v376 - int32(2)
									if v397 != 0 {
										v372 = v372 - int32(8)
										v375 = v383
										v376 = v397
										continue
									} else {
										break
									}
									break
								}
								v532 = v308
							}
						}
						v571 = v532
					}
				} else {
					if v194 == int64(0) {
						v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v536 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 4))) = v536
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v536)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
						v571 = v536
					} else {
						v400 = int32(1)
						if base.Ui64(int64(1000000000)) <= base.Ui64(v194) {
							v406 = v400
							v407 = v194
							for {
								v414 = base.I64_div_u_s(v407, int64(1000000000))
								v416 = v406 + int32(1)
								if base.Ui64(int64(999999999999999999)) < base.Ui64(v407) {
									v406 = v416
									v407 = v414
									continue
								} else {
									break
								}
								break
							}
							v422 = v416
							v423 = v414
						} else {
							v422 = v400
							v423 = v194
						}
						v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v429 < v422 {
							v432 = v429
							v433 = int32(2)
						} else {
							v432 = v422
							v433 = v195
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
						v436 = int32(9)
						v439 = v432*v436 - v436
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v439
						if v423 != int64(0) {
							v445 = v439
							v447 = v423
							for {
								v454 = v445 + int32(1)
								v458 = base.I64_div_u_s(v447, int64(10))
								if base.Ui64(int64(9)) < base.Ui64(v447) {
									v445 = v454
									v447 = v458
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v454
						} else {
						}
						if v432 == int32(0) {
							v532 = v433
						} else {
							v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v475 = v472 + v432<<(uint(int32(2))%32)
							if v432&int32(1) == int32(0) {
								v490 = v475
								v491 = v194
								v492 = v432
							} else {
								v481 = v475 - int32(4)
								v483 = base.I64_div_u_s(v194, int64(1000000000))
								v486 = v483*int64(3294967296) + v194
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4))) = uint32(v486)
								v490 = v481
								v491 = v483
								v492 = v432 - int32(1)
							}
							if v432 == int32(1) {
								v532 = v433
							} else {
								v499 = v490 - int32(8)
								v501 = v491
								v503 = v492
								for {
									v508 = base.I64_div_u_s(v501, int64(1000000000))
									v510 = base.I64_div_u_s(v501, int64(1000000000000000000))
									v511 = int64(3294967296)
									v513 = v508 + v510*v511
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4))) = uint32(v513)
									v519 = v508*v511 + v501
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499+int32(4))), 0, 4))) = uint32(v519)
									v524 = v503 - int32(2)
									if v524 != 0 {
										v499 = v499 - int32(8)
										v501 = v510
										v503 = v524
										continue
									} else {
										break
									}
									break
								}
								v532 = v433
							}
						}
						v571 = v532
					}
				}
				if v571&int32(30) == int32(0) {
					v952 = l1
					v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
					if v957 == int32(1) {
						v960 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
						v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
						F_my_free(m, v962)
						mBase = m.M
						v964 = m.ExcPending
						if v964 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v970 = m.ExcPending
							if v970 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v11 + int32(720)
							return v952
						}
					} else {
						m.G0 = v11 + int32(720)
						return v952
					}
				} else {
					v578 = F__Z25decimal_operation_resultsiPKcS0_(m, v571, int32(8951523), int32(8762854))
					mBase = m.M
					v579 = m.ExcPending
					if v579 != 0 {
						v927 = int32(m.ExcTag)
						v928 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
						if v931 == int32(1) {
							v934 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v934)
							v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
							F_my_free(m, v936)
							mBase = m.M
							v938 = m.ExcPending
							if v938 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v946 = m.ExcPending
								if v946 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v927)
									m.ExcVals[0] = uint64(v928)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v927)
								m.ExcVals[0] = uint64(v928)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v952 = l1
						v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
						if v957 == int32(1) {
							v960 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
							v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
							F_my_free(m, v962)
							mBase = m.M
							v964 = m.ExcPending
							if v964 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v970 = m.ExcPending
								if v970 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v11 + int32(720)
								return v952
							}
						} else {
							m.G0 = v11 + int32(720)
							return v952
						}
					}
				}
			case 2:
				v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 664, 8)))
				v36 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v36)
				if v35 != int64(0) {
					v46 = int32(1)
					if base.Ui64(int64(1000000000)) <= base.Ui64(v35) {
						v52 = v46
						v53 = v35
						for {
							v58 = base.I64_div_u_s(v53, int64(1000000000))
							v60 = v52 + int32(1)
							if base.Ui64(int64(999999999999999999)) < base.Ui64(v53) {
								v52 = v60
								v53 = v58
								continue
							} else {
								break
							}
							break
						}
						v66 = v60
						v67 = v58
					} else {
						v66 = v46
						v67 = v35
					}
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v71 < v66 {
						v74 = v71
						v75 = int32(2)
					} else {
						v74 = v66
						v75 = v36
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
					v78 = int32(9)
					v81 = v74*v78 - v78
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v81
					if v67 != int64(0) {
						v87 = v81
						v89 = v67
						for {
							v94 = v87 + int32(1)
							v98 = base.I64_div_u_s(v89, int64(10))
							if base.Ui64(int64(9)) < base.Ui64(v89) {
								v87 = v94
								v89 = v98
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v94
					} else {
					}
					if v74 == int32(0) {
					} else {
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v113 = v110 + v74<<(uint(int32(2))%32)
						if v74&int32(1) == int32(0) {
							v128 = v113
							v129 = v35
							v130 = v74
						} else {
							v119 = v113 - int32(4)
							v121 = base.I64_div_u_s(v35, int64(1000000000))
							v124 = v121*int64(3294967296) + v35
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = uint32(v124)
							v128 = v119
							v129 = v121
							v130 = v74 - int32(1)
						}
						if v74 == int32(1) {
						} else {
							v137 = v128 - int32(8)
							v139 = v129
							v140 = v130
							for {
								v144 = base.I64_div_u_s(v139, int64(1000000000))
								v146 = base.I64_div_u_s(v139, int64(1000000000000000000))
								v147 = int64(3294967296)
								v149 = v144 + v146*v147
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = uint32(v149)
								v155 = v144*v147 + v139
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(4))), 0, 4))) = uint32(v155)
								v160 = v140 - int32(2)
								if v160 != 0 {
									v137 = v137 - int32(8)
									v139 = v146
									v140 = v160
									continue
								} else {
									break
								}
								break
							}
						}
					}
					v185 = v75
				} else {
					v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v170 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v170
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v170)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
					v185 = v170
				}
				if v185&int32(30) == int32(0) {
					v952 = l1
					v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
					if v957 == int32(1) {
						v960 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
						v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
						F_my_free(m, v962)
						mBase = m.M
						v964 = m.ExcPending
						if v964 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v970 = m.ExcPending
							if v970 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v11 + int32(720)
							return v952
						}
					} else {
						m.G0 = v11 + int32(720)
						return v952
					}
				} else {
					v192 = F__Z25decimal_operation_resultsiPKcS0_(m, v185, int32(8951523), int32(8762854))
					mBase = m.M
					v193 = m.ExcPending
					if v193 != 0 {
						v927 = int32(m.ExcTag)
						v928 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
						if v931 == int32(1) {
							v934 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v934)
							v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
							F_my_free(m, v936)
							mBase = m.M
							v938 = m.ExcPending
							if v938 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v946 = m.ExcPending
								if v946 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v927)
									m.ExcVals[0] = uint64(v928)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v927)
								m.ExcVals[0] = uint64(v928)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v952 = l1
						v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
						if v957 == int32(1) {
							v960 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
							v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
							F_my_free(m, v962)
							mBase = m.M
							v964 = m.ExcPending
							if v964 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v970 = m.ExcPending
								if v970 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v11 + int32(720)
								return v952
							}
						} else {
							m.G0 = v11 + int32(720)
							return v952
						}
					}
				}
			case 3:
				v580 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 664, 8)))
				v581 = F_double2decimal(m, v580, l1)
				mBase = m.M
				v582 = m.ExcPending
				if v582 != 0 {
					v927 = int32(m.ExcTag)
					v928 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
					if v931 == int32(1) {
						v934 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v934)
						v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
						F_my_free(m, v936)
						mBase = m.M
						v938 = m.ExcPending
						if v938 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v946 = m.ExcPending
							if v946 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v927)
								m.ExcVals[0] = uint64(v928)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v927)
							m.ExcVals[0] = uint64(v928)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v581&int32(30) != 0 {
						v587 = F__Z25decimal_operation_resultsiPKcS0_(m, v581, int32(8951523), int32(8762854))
						mBase = m.M
						v588 = m.ExcPending
						if v588 != 0 {
							v927 = int32(m.ExcTag)
							v928 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
							if v931 == int32(1) {
								v934 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v934)
								v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
								F_my_free(m, v936)
								mBase = m.M
								v938 = m.ExcPending
								if v938 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v946 = m.ExcPending
									if v946 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v927)
										m.ExcVals[0] = uint64(v928)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v927)
									m.ExcVals[0] = uint64(v928)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							if v581&int32(2) == int32(0) {
								v952 = l1
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
								v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
								v597 = int32(65)
								v598 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v598)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v597
								v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v613 = int32(9)
								v614 = base.I32_div_u_s(v597, v613)
								v617 = v597 - v614*v613
								if v617&int32(65535) != 0 {
									v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4))) = v624 - int32(1)
									v630 = v608 + int32(4)
								} else {
									v630 = v608
								}
								v636 = v614 - int32(1)
								if base.Ui32(v636) < base.Ui32(int32(3)) {
									v665 = v630
									v669 = v614
									v673 = v665
									v677 = v669
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4))) = int32(999999999)
										v686 = v677 - int32(1)
										if v686&int32(65535) != 0 {
											v673 = v673 + int32(4)
											v677 = v686
											continue
										} else {
											break
										}
										break
									}
								} else {
									v642 = v636&int32(65535) + int32(1)
									v644 = v642 & int32(131068)
									v652 = v630
									v654 = v644
									for {
										v657, v657__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v652, int32(0), v657, v657__h)
										v663 = v654 - int32(4)
										if v663 != 0 {
											v652 = v652 + int32(16)
											v654 = v663
											continue
										} else {
											break
										}
										break
									}
									if v644 == v642 {
									} else {
										v665 = v630 + v644<<(uint(int32(2))%32)
										v669 = v614 - v644
										v673 = v665
										v677 = v669
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4))) = int32(999999999)
											v686 = v677 - int32(1)
											if v686&int32(65535) != 0 {
												v673 = v673 + int32(4)
												v677 = v686
												continue
											} else {
												break
											}
											break
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v598
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v596&int32(255) != int32(0)))
								v952 = l1
							}
							v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
							if v957 == int32(1) {
								v960 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
								v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
								F_my_free(m, v962)
								mBase = m.M
								v964 = m.ExcPending
								if v964 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v970 = m.ExcPending
									if v970 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v11 + int32(720)
									return v952
								}
							} else {
								m.G0 = v11 + int32(720)
								return v952
							}
						}
					} else {
						if v581&int32(2) == int32(0) {
							v952 = l1
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
							v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
							v597 = int32(65)
							v598 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v598)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v597
							v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v613 = int32(9)
							v614 = base.I32_div_u_s(v597, v613)
							v617 = v597 - v614*v613
							if v617&int32(65535) != 0 {
								v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4))) = v624 - int32(1)
								v630 = v608 + int32(4)
							} else {
								v630 = v608
							}
							v636 = v614 - int32(1)
							if base.Ui32(v636) < base.Ui32(int32(3)) {
								v665 = v630
								v669 = v614
								v673 = v665
								v677 = v669
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4))) = int32(999999999)
									v686 = v677 - int32(1)
									if v686&int32(65535) != 0 {
										v673 = v673 + int32(4)
										v677 = v686
										continue
									} else {
										break
									}
									break
								}
							} else {
								v642 = v636&int32(65535) + int32(1)
								v644 = v642 & int32(131068)
								v652 = v630
								v654 = v644
								for {
									v657, v657__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v652, int32(0), v657, v657__h)
									v663 = v654 - int32(4)
									if v663 != 0 {
										v652 = v652 + int32(16)
										v654 = v663
										continue
									} else {
										break
									}
									break
								}
								if v644 == v642 {
								} else {
									v665 = v630 + v644<<(uint(int32(2))%32)
									v669 = v614 - v644
									v673 = v665
									v677 = v669
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4))) = int32(999999999)
										v686 = v677 - int32(1)
										if v686&int32(65535) != 0 {
											v673 = v673 + int32(4)
											v677 = v686
											continue
										} else {
											break
										}
										break
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v598
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v596&int32(255) != int32(0)))
							v952 = l1
						}
						v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
						if v957 == int32(1) {
							v960 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
							v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
							F_my_free(m, v962)
							mBase = m.M
							v964 = m.ExcPending
							if v964 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v970 = m.ExcPending
								if v970 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v11 + int32(720)
								return v952
							}
						} else {
							m.G0 = v11 + int32(720)
							return v952
						}
					}
				}
			case 4:
				v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 664, 4)))
				v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 668, 4)))
				v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 672, 4)))
				v798 = F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m, int32(0), v793, v794, v795, l1, v11+int32(548))
				mBase = m.M
				v799 = m.ExcPending
				if v799 != 0 {
					v927 = int32(m.ExcTag)
					v928 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
					if v931 == int32(1) {
						v934 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v934)
						v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
						F_my_free(m, v936)
						mBase = m.M
						v938 = m.ExcPending
						if v938 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v946 = m.ExcPending
							if v946 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v927)
								m.ExcVals[0] = uint64(v928)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v927)
							m.ExcVals[0] = uint64(v928)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 668, 4)))
					v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 664, 4)))
					if v798 == int32(0) {
						v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 4)))
						if v804 == v800+v801 {
							v952 = l1
							v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
							if v957 == int32(1) {
								v960 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
								v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
								F_my_free(m, v962)
								mBase = m.M
								v964 = m.ExcPending
								if v964 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v970 = m.ExcPending
									if v970 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v11 + int32(720)
									return v952
								}
							} else {
								m.G0 = v11 + int32(720)
								return v952
							}
						} else {
							v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
							v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 4)))
							v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 3672, 4)))
							v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 672, 4)))
							v812 = v11 + int32(24)
							v814 = int32(512)
							base.MemoryFill(m, v812, int32(0), v814)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 4))) = v810
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v800
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v801
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(16058220)
							v822 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v812, v814, v801, v800, v810)
							mBase = m.M
							v823 = m.ExcPending
							if v823 != 0 {
								v927 = int32(m.ExcTag)
								v928 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
								if v931 == int32(1) {
									v934 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v934)
									v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
									F_my_free(m, v936)
									mBase = m.M
									v938 = m.ExcPending
									if v938 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v946 = m.ExcPending
										if v946 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v927)
											m.ExcVals[0] = uint64(v928)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v927)
										m.ExcVals[0] = uint64(v928)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(8762854)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v812
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, int32(1), int32(1918), v809, v11)
								mBase = m.M
								v830 = m.ExcPending
								if v830 != 0 {
									v927 = int32(m.ExcTag)
									v928 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
									if v931 == int32(1) {
										v934 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v934)
										v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
										F_my_free(m, v936)
										mBase = m.M
										v938 = m.ExcPending
										if v938 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v946 = m.ExcPending
											if v946 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v927)
												m.ExcVals[0] = uint64(v928)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v927)
											m.ExcVals[0] = uint64(v928)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v952 = l1
									v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
									if v957 == int32(1) {
										v960 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
										v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
										F_my_free(m, v962)
										mBase = m.M
										v964 = m.ExcPending
										if v964 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v970 = m.ExcPending
											if v970 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v11 + int32(720)
											return v952
										}
									} else {
										m.G0 = v11 + int32(720)
										return v952
									}
								}
							}
						}
					} else {
						v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
						v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 4)))
						v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 3672, 4)))
						v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 672, 4)))
						v812 = v11 + int32(24)
						v814 = int32(512)
						base.MemoryFill(m, v812, int32(0), v814)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 4))) = v810
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v800
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v801
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(16058220)
						v822 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v812, v814, v801, v800, v810)
						mBase = m.M
						v823 = m.ExcPending
						if v823 != 0 {
							v927 = int32(m.ExcTag)
							v928 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
							if v931 == int32(1) {
								v934 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v934)
								v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
								F_my_free(m, v936)
								mBase = m.M
								v938 = m.ExcPending
								if v938 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v946 = m.ExcPending
									if v946 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v927)
										m.ExcVals[0] = uint64(v928)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v927)
									m.ExcVals[0] = uint64(v928)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(8762854)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v812
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, int32(1), int32(1918), v809, v11)
							mBase = m.M
							v830 = m.ExcPending
							if v830 != 0 {
								v927 = int32(m.ExcTag)
								v928 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
								if v931 == int32(1) {
									v934 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v934)
									v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
									F_my_free(m, v936)
									mBase = m.M
									v938 = m.ExcPending
									if v938 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v946 = m.ExcPending
										if v946 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v927)
											m.ExcVals[0] = uint64(v928)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v927)
										m.ExcVals[0] = uint64(v928)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v952 = l1
								v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
								if v957 == int32(1) {
									v960 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
									v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
									F_my_free(m, v962)
									mBase = m.M
									v964 = m.ExcPending
									if v964 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v970 = m.ExcPending
										if v970 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v11 + int32(720)
										return v952
									}
								} else {
									m.G0 = v11 + int32(720)
									return v952
								}
							}
						}
					}
				}
			case 5:
				v831 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 700, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v831
				v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 712, 1))))
				v834 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v833 != v834))
				v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v839 = v837 << (uint(int32(2)) % 32)
				if v839 == v834 {
					v952 = l1
				} else {
					v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 716, 4)))
					base.MemoryCopy(m, v842, v843, v839)
					v952 = l1
				}
				v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
				if v957 == int32(1) {
					v960 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
					v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
					F_my_free(m, v962)
					mBase = m.M
					v964 = m.ExcPending
					if v964 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v970 = m.ExcPending
						if v970 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v11 + int32(720)
						return v952
					}
				} else {
					m.G0 = v11 + int32(720)
					return v952
				}
			case 6, 7, 8:
				v845 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 692, 1))))
				v849 = v11 + int32(664)
				v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 32, 4)))
				switch v851 {
				case 0:
					v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 8, 4)))
					v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 4, 4)))
					v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 4)))
					v897 = base.I64_extend_i32_u(v875 + (v876*int32(100) + v879*int32(10000)))
				case 1:
					v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 20, 4)))
					v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 16, 4)))
					v854 = int32(100)
					v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 12, 4)))
					v857 = int32(10000)
					v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 8, 4)))
					v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 4, 4)))
					v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 4)))
					v897 = base.I64_extend_i32_u(v852+(v853*v854+v856*v857)) + base.I64_extend_i32_u(v862+(v863*v854+v866*v857))*int64(1000000)
				case 2:
					v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 20, 4)))
					v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 16, 4)))
					v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 12, 4)))
					v895 = base.I64_extend_i32_u(v885 + (v886*int32(100) + v889*int32(10000)))
					v897 = v895
				default:
					v895 = int64(0)
					v897 = v895
				}
				v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 688, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
				v904 = F_longlong2decimal(m, v897, l1)
				mBase = m.M
				if v898 != 0 {
					v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v910 = base.I32_div_s(v906-int32(1), int32(9))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905+v910<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v898 * int32(1000)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v845 != int32(0)))
				v952 = l1
				v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
				if v957 == int32(1) {
					v960 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
					v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
					F_my_free(m, v962)
					mBase = m.M
					v964 = m.ExcPending
					if v964 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v970 = m.ExcPending
						if v970 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v11 + int32(720)
						return v952
					}
				} else {
					m.G0 = v11 + int32(720)
					return v952
				}
			default:
				v952 = l1
				v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
				if v957 == int32(1) {
					v960 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v960)
					v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
					F_my_free(m, v962)
					mBase = m.M
					v964 = m.ExcPending
					if v964 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v970 = m.ExcPending
						if v970 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v11 + int32(720)
						return v952
					}
				} else {
					m.G0 = v11 + int32(720)
					return v952
				}
			}
		}
	}
}
func F__ZN15Item_func_field7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v47 int32
	_ = v47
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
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
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int64
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v136 int64
	_ = v136
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int64
	_ = v178
	var v179 int64
	_ = v179
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 float64
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int64
	_ = v211
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 float64
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int64
	_ = v242
	v4 = int64(0)
	v11 = m.G0
	v13 = v11 - int32(128)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	switch v15 {
	case 0:
		goto L5
	default:
		goto L2
	case 2:
		goto L4
	case 4:
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(128)
	return v242
L2:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 128, 4)))
	v196 = m.T0[v195].(func(*base.Module, int32) float64)(m, v193)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L6
	} else {
		goto L50
	}
L3:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v118 = F__ZN4VDecC2EP4Item(m, v13+int32(68), v117)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L6
	} else {
		goto L28
	}
L4:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 132, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32) int64)(m, v68)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L6
	} else {
		goto L18
	}
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v17, l0+int32(128))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int64(0)
L7:
	;
	if v22 == int32(0) {
		v242 = v4
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v28) < base.Ui32(int32(2)) {
		v242 = v4
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v31 = int32(4)
	v38 = v31
	v41 = int64(1)
	goto L10
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v38)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 148, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32) int32)(m, v49, l0+int32(152))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L6
	} else {
		goto L13
	}
L11:
	;
	v242 = v4
	goto L1
L12:
	;
	v64 = v41 + int64(1)
	v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))))
	if base.Ui64(v64) < base.Ui64(v65) {
		v38 = v38 + int32(4)
		v41 = v64
		goto L10
	} else {
		goto L17
	}
L13:
	;
	if v52 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v59 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v22+v31, v52+int32(4), v58)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	if v59 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v242 = v41
	goto L1
L17:
	;
	goto L11
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 74, 1))))
	if v75 != 0 {
		v242 = v4
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v76) < base.Ui32(int32(2)) {
		v242 = v4
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v83 = int32(4)
	v84 = int32(1)
	v86 = int64(1)
	goto L21
L21:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v83)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 132, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int64)(m, v94)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L6
	} else {
		goto L24
	}
L22:
	;
	v242 = v4
	goto L1
L23:
	;
	v111 = v84 + int32(1)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v111) < base.Ui32(v112) {
		v83 = v83 + int32(4)
		v84 = v111
		v86 = v86 + int64(1)
		goto L21
	} else {
		goto L27
	}
L24:
	;
	if v97 != v71 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v83)), 0, 4)))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 74, 1))))
	if v103 == int32(1) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v242 = v86
	goto L1
L27:
	;
	goto L22
L28:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v120 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v242 = v4
	goto L1
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v13 + int32(32)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v128) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v134 = int32(4)
	v136 = int64(1)
	goto L35
L33:
	;
	goto L34
L34:
	;
	v242 = int64(0)
	goto L1
L35:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v134)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 168, 4)))
	v150 = m.T0[v149].(func(*base.Module, int32, int32) int32)(m, v145, v13+int32(12))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L6
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v134)), 0, 4)))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 74, 1))))
	if v155 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 1))))
	if v161 == v162 {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	goto L40
L40:
	;
	v178 = v136 + int64(1)
	v179 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))))
	if base.Ui64(v178) < base.Ui64(v179) {
		v134 = v134 + int32(4)
		v136 = v178
		goto L35
	} else {
		goto L49
	}
L41:
	;
	if v172 == int32(0) {
		v242 = v136
		goto L1
	} else {
		goto L48
	}
L42:
	;
	v165 = F_do_sub(m, v158, v150, int32(0))
	mBase = m.M
	v172 = v165
	goto L41
L43:
	;
	goto L44
L44:
	;
	if base.I32_extend8_s(v162) < base.I32_extend8_s(v161) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v171 = int32(-1)
	goto L47
L46:
	;
	v171 = int32(1)
	goto L47
L47:
	;
	v172 = v171
	goto L41
L48:
	;
	goto L40
L49:
	;
	goto L36
L50:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 74, 1))))
	if v200 != 0 {
		v242 = v4
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v201) < base.Ui32(int32(2)) {
		v242 = v4
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v208 = int32(4)
	v209 = int32(1)
	v211 = int64(1)
	goto L53
L53:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v208)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 128, 4)))
	v222 = m.T0[v221].(func(*base.Module, int32) float64)(m, v219)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L6
	} else {
		goto L56
	}
L54:
	;
	v242 = v4
	goto L1
L55:
	;
	v236 = v209 + int32(1)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v236) < base.Ui32(v237) {
		v208 = v208 + int32(4)
		v209 = v236
		v211 = v211 + int64(1)
		goto L53
	} else {
		goto L59
	}
L56:
	;
	if base.F64_ne(v222, v196) != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+v208)), 0, 4)))
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 74, 1))))
	if v228 == int32(1) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v242 = v211
	goto L1
L59:
	;
	goto L54
}
func F__ZN15Item_func_floor10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v235 int32
	_ = v235
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v444 int32
	_ = v444
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v491 int32
	_ = v491
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v573 int32
	_ = v573
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v615 int32
	_ = v615
	var v631 int32
	_ = v631
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	v5 = m.G0
	v7 = v5 + int32(-64)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = F__ZN4VDecC2EP4Item(m, v5+int32(-60), v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v7 - int32(-64)
	return v662
L2:
	;
	v662 = int32(0)
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v18 = int32(0)
	goto L10
L6:
	;
	goto L7
L7:
	;
	v658 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v658)
	goto L2
L8:
	;
	if v648&int32(30) != 0 {
		goto L148
	} else {
		goto L149
	}
L10:
	;
	v37 = int32(0)
	v41 = base.I32_div_u_s(v37, int32(9))
	v42 = v37 - v41
	goto L11
L11:
	;
	v45 = int32(0)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v45 < v46 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v49 = int32(8)
	goto L14
L13:
	;
	v49 = v45
	goto L14
L14:
	;
	v52 = base.I32_div_s(v49+v46, int32(9))
	v54 = int32(0)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v54 < v55 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v58 = int32(8)
	goto L17
L16:
	;
	v58 = v54
	goto L17
L17:
	;
	v61 = base.I32_div_s(v58+v55, int32(9))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	switch int32(4) {
	case 0:
		goto L19
	default:
		v73 = int32(5)
		goto L18
	case 3:
		goto L21
	case 4:
		goto L20
	}
L18:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v75 = v42 + v52
	if v62 < v75 {
		goto L28
	} else {
		goto L29
	}
L19:
	;
	v73 = int32(10)
	goto L18
L20:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
	if v70 != 0 {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
	if v66 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v67 = int32(10)
	goto L24
L23:
	;
	v67 = int32(0)
	goto L24
L24:
	;
	v73 = v67
	goto L18
L25:
	;
	v71 = int32(0)
	goto L27
L26:
	;
	v71 = int32(10)
	goto L27
L27:
	;
	v73 = v71
	goto L18
L28:
	;
	v78 = v62 - v52
	v81 = v78 * int32(9)
	v82 = v78
	v83 = int32(1)
	goto L30
L29:
	;
	v81 = v18
	v82 = v42
	v83 = v18
	goto L30
L30:
	;
	if v81+v46 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v87 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v87
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v87)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v648 = v87
	goto L8
L32:
	;
	goto L33
L33:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	if v17 != l1 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if v82 < v61 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v162 = v74
	v163 = v94
	goto L36
L36:
	;
	if v61 < v82 {
		goto L52
	} else {
		goto L53
	}
L37:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v150)
	if v52 < v62 {
		goto L47
	} else {
		goto L48
	}
L38:
	;
	v97 = v61
	goto L40
L39:
	;
	v97 = v82
	goto L40
L40:
	;
	v100 = (v52 + v97) << (uint(int32(2)) % 32)
	if v100 <= int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v140 = v74
	v141 = v74
	goto L37
L42:
	;
	goto L43
L43:
	;
	v103 = int32(2)
	v116 = v52<<(uint(v103)%32) + v97<<(uint(v103)%32) + v74 - int32(4)
	v117 = v94 + v100
	goto L44
L44:
	;
	v127 = int32(4)
	v128 = v117 - v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v129
	if base.Ui32(v94) < base.Ui32(v128) {
		v116 = v116 - v127
		v117 = v128
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v140 = v134
	v141 = v134
	goto L37
L46:
	;
	goto L45
L47:
	;
	v153 = v52
	goto L49
L48:
	;
	v153 = v62
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v153 * int32(9)
	v162 = v140
	v163 = v141
	goto L36
L50:
	;
	v648 = v631
	goto L8
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v604
	v631 = v615
	goto L50
L52:
	;
	if v62 < v75 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v189 <= v81 {
		v604 = v81
		v615 = v83
		goto L51
	} else {
		goto L59
	}
L55:
	;
	v174 = v62
	goto L57
L56:
	;
	v174 = v75
	goto L57
L57:
	;
	v178 = (v174 - (v52 + v61)) << (uint(int32(2)) % 32)
	if v178 == int32(0) {
		v604 = v81
		v615 = v83
		goto L51
	} else {
		goto L58
	}
L58:
	;
	v181 = int32(2)
	base.MemoryFill(m, v162+v52<<(uint(v181)%32)+v61<<(uint(v181)%32), int32(0), v178)
	v604 = v81
	v615 = v83
	goto L51
L59:
	;
	v191 = v82 + v52
	v195 = v191<<(uint(int32(2))%32) - int32(4)
	v196 = v162 + v195
	v198 = v82 * int32(9)
	if v198 == v81 {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	if v361 <= int32(999999999) {
		goto L91
	} else {
		goto L92
	}
L61:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v351 + int32(1)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v360 = v196
	v361 = v355
	goto L60
L62:
	;
	if int32(0) < v191 {
		goto L61
	} else {
		goto L89
	}
L63:
	;
	v200 = v195 + v163
	switch v73 {
	case 0:
		goto L70
	default:
		goto L68
	case 5:
		goto L69
	}
L64:
	;
	goto L65
L65:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v281 = int32(2)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198<<(uint(v281)%32)+(v81^int32(-1))<<(uint(v281)%32)+int32(16035024))), 0, 4)))
	v291 = base.I32_div_s(v280, v290)
	v292 = int32(10)
	v293 = base.I32_div_s(v291, v292)
	v296 = v291 - v293*v292
	if v73 < v296 {
		goto L83
	} else {
		goto L84
	}
L66:
	;
	v273 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v273
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v273)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v648 = v273
	goto L8
L67:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v360 = v196
	v361 = v272
	goto L60
L68:
	;
	if v191 == int32(0) {
		goto L66
	} else {
		goto L81
	}
L69:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
	if int32(599999999) < v226 {
		goto L62
	} else {
		goto L76
	}
L70:
	;
	v201 = v61 - v82
	if v201 <= int32(0) {
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v213 = v200 + v201<<(uint(int32(2))%32)
	goto L72
L72:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	if v222 != 0 {
		goto L62
	} else {
		goto L74
	}
L73:
	;
	goto L68
L74:
	;
	v224 = v213 - int32(4)
	if base.Ui32(v200) < base.Ui32(v224) {
		v213 = v224
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L73
L76:
	;
	if v226 < int32(500000000) {
		goto L68
	} else {
		goto L77
	}
L77:
	;
	goto L78
L78:
	;
	if v191 <= int32(0) {
		goto L68
	} else {
		goto L79
	}
L79:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	if v235&int32(1) == int32(0) {
		goto L67
	} else {
		goto L80
	}
L80:
	;
	goto L61
L81:
	;
	goto L67
L82:
	;
	v312 = (v310 - v296) * v290
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v312
	v360 = v196
	v361 = v312
	goto L60
L83:
	;
	v310 = v291 + int32(10)
	goto L82
L84:
	;
	if v73 != int32(5) {
		v310 = v291
		goto L82
	} else {
		goto L85
	}
L85:
	;
	if v296 != int32(5) {
		v310 = v291
		goto L82
	} else {
		goto L86
	}
L86:
	;
	goto L87
L87:
	;
	if v293&int32(1) == int32(0) {
		v310 = v291
		goto L82
	} else {
		goto L88
	}
L88:
	;
	goto L83
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = int32(1000000000)
	v334 = v196 + int32(4)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v360 = v334
	v361 = v335
	goto L60
L90:
	;
	if v61 <= v541 {
		goto L132
	} else {
		goto L133
	}
L91:
	;
	v373 = int32(2)
	v379 = int32(8)
	v385 = int32(-5) - v360
	v389 = v360
	v390 = v360 + v191<<(uint(v373)%32) - v52<<(uint(v373)%32) + v379
	v391 = v360 + v379
	goto L94
L92:
	;
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4))) = v361 - int32(1000000000)
	v444 = v360 - int32(4)
	goto L107
L94:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
	if v400 != 0 {
		v536 = v81
		v538 = v389
		v541 = v82
		v542 = v52
		v547 = v83
		goto L90
	} else {
		goto L96
	}
L95:
	;
	v411 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v411)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	if v411 < v81 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v401 = int32(4)
	v402 = v385 + v401
	v404 = v391 - v401
	v406 = v390 - v401
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v389 != v407 {
		v385 = v402
		v389 = v389 - v401
		v390 = v406
		v391 = v404
		goto L94
	} else {
		goto L97
	}
L97:
	;
	goto L95
L98:
	;
	v419 = v81
	goto L100
L99:
	;
	v419 = v411
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v419
	if v82 < int32(0) {
		v631 = v411
		goto L50
	} else {
		goto L101
	}
L101:
	;
	if base.Ui32(v404) < base.Ui32(v406) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v424 = v406
	goto L104
L103:
	;
	v424 = v404
	goto L104
L104:
	;
	v429 = (v424+v402)&int32(-4) + int32(4)
	if v429 == int32(0) {
		v631 = v411
		goto L50
	} else {
		goto L105
	}
L105:
	;
	v432 = int32(0)
	base.MemoryFill(m, v407, v432, v429)
	v648 = v432
	goto L8
L106:
	;
	v472 = v82 - int32(1)
	v473 = base.B2i32(v191 < v62)
	if v191 < v62 {
		goto L114
	} else {
		goto L115
	}
L107:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v444) < base.Ui32(v455) {
		goto L106
	} else {
		goto L109
	}
L108:
	;
	v536 = v81
	v538 = v466 + int32(4)
	v541 = v82
	v542 = v52
	v547 = v83
	goto L90
L109:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	v461 = base.B2i32(v459 < int32(999999999))
	if v459 < int32(999999999) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v462 = int32(1)
	goto L112
L111:
	;
	v462 = int32(-999999999)
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v462 + v459
	v466 = v444 - int32(4)
	if v461 == int32(0) {
		v444 = v466
		goto L107
	} else {
		goto L113
	}
L113:
	;
	goto L108
L114:
	;
	v474 = v82
	goto L116
L115:
	;
	v474 = v472
	goto L116
L116:
	;
	v475 = int32(0)
	if v475 < v474 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v478 = v474
	goto L119
L118:
	;
	v478 = v475
	goto L119
L119:
	;
	v479 = v52 + v478
	v482 = v455 + v479<<(uint(int32(2))%32)
	if int32(0) < v479 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v491 = v482
	goto L123
L121:
	;
	v512 = v482
	goto L122
L122:
	;
	if v191 < v62 {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	v503 = v491 - int32(4)
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4))) = v504
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v506) < base.Ui32(v503) {
		v491 = v503
		goto L123
	} else {
		goto L125
	}
L124:
	;
	v512 = v503
	goto L122
L125:
	;
	goto L124
L126:
	;
	v523 = v81
	goto L128
L127:
	;
	v523 = v472 * int32(9)
	goto L128
L128:
	;
	if v191 < v62 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v525 = v83
	goto L131
L130:
	;
	v525 = int32(1)
	goto L131
L131:
	;
	v526 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = v526
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v528 + v526
	v536 = v523
	v538 = v512
	v541 = v474
	v542 = v52 + v526
	v547 = v525
	goto L90
L132:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v585 = base.I32_rem_s(v583, int32(9))
	if v585 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L133:
	;
	if v536|v542 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v553 = v541 + v542
	goto L136
L135:
	;
	v553 = int32(1)
	goto L136
L136:
	;
	if v62 <= v553 {
		goto L132
	} else {
		goto L137
	}
L137:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v556 = int32(2)
	v557 = v553 << (uint(v556) % 32)
	v558 = v555 + v557
	v560 = v558 + int32(4)
	v563 = v62<<(uint(v556)%32) + v555
	if base.Ui32(v563) < base.Ui32(v560) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v565 = v560
	goto L140
L139:
	;
	v565 = v563
	goto L140
L140:
	;
	v573 = (v565+(v555^int32(-1))-v557)&int32(-4) + int32(4)
	if v573 == int32(0) {
		goto L132
	} else {
		goto L141
	}
L141:
	;
	base.MemoryFill(m, v558, int32(0), v573)
	goto L132
L142:
	;
	v598 = int32(0)
	if v598 < v536 {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585<<(uint(int32(2))%32)+int32(16035024))), 0, 4)))
	if v588 < v593 {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v583 + int32(1)
	goto L142
L145:
	;
	v601 = v536
	goto L147
L146:
	;
	v601 = v598
	goto L147
L147:
	;
	v604 = v601
	v615 = v547
	goto L51
L148:
	;
	v653 = F__Z25decimal_operation_resultsiPKcS0_(m, v648, int32(8951523), int32(8762854))
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L3
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v656 = base.B2i32(int32(1) < v648)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v656)
	if int32(1) < v648 {
		goto L2
	} else {
		goto L152
	}
L151:
	;
	goto L150
L152:
	;
	v662 = l1
	goto L1
}
func F__ZN15Item_func_match11init_searchEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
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
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v160, v160__h uint64
	_, _ = v160, v160__h
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int64
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v284 int32
	_ = v284
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 124, 4)))
	if v16 == v4 {
		v284 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v284
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
	if v20 != int32(1) {
		v284 = v4
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v24 == int32(-1) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 400, 4))) = v19
	v284 = v4
	goto L1
L7:
	;
	if l2 != 0 {
		goto L80
	} else {
		goto L81
	}
L8:
	;
	v284 = int32(1)
	goto L1
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v12 + int32(4)
	goto L12
L10:
	;
	goto L11
L11:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v181 != 0 {
		goto L58
	} else {
		goto L59
	}
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v36 = F_alloc_root(m, v34, int32(84))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v36 != 0 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	return int32(0)
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v49 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v36, l1, int32(8929410), int32(1), v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	goto L22
L21:
	;
	goto L20
L22:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v53 = F_alloc_root(m, v51, int32(8))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v53 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L16
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v78) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(18584248)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v53
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v74 + int32(1)
	goto L27
L31:
	;
	v87 = int32(4)
	v89 = int32(1)
	goto L34
L32:
	;
	goto L33
L33:
	;
	goto L47
L34:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v87)), 0, 4)))
	goto L36
L35:
	;
	goto L33
L36:
	;
	v95 = m.G1
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(372))), 0, 4)))
	goto L39
L37:
	;
	if v100 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L16
	} else {
		goto L41
	}
L39:
	;
	v100 = F_thd_alloc(m, v98, int32(8))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	goto L37
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	v128 = v89 + int32(1)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v128) < base.Ui32(v129) {
		v87 = v87 + int32(4)
		v89 = v128
		goto L34
	} else {
		goto L46
	}
L43:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(0)
	goto L42
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(18584248)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v100
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v119
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v121 + int32(1)
	goto L42
L46:
	;
	goto L35
L47:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v142 = F_alloc_root(m, v140, int32(152))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v142 != 0 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L16
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	v152 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v142, l1, v12+int32(4))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L16
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v142
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
	if v167 != 0 {
		goto L8
	} else {
		goto L56
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 128, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(16538636)
	v158 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 2))) = uint16(v158)
	v160, v160__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v152, int32(132), v160, v160__h)
	v163 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 148, 2))) = uint16(v163)
	goto L54
L56:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 60, 4)))
	m.T0[v169].(func(*base.Module, int32))(m, v142)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L16
	} else {
		goto L57
	}
L57:
	;
	goto L11
L58:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 136, 1))))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
	v184 = v182 | v183
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 136, 1))) = uint8(v184)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))) = uint8(v184)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v188 = F__ZN15Item_func_match11init_searchEP3THDb(m, v187, l1, l2)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L16
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 876, 4)))
	v198 = m.T0[v197].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L16
	} else {
		goto L66
	}
L61:
	;
	if v188 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v284 = int32(1)
	goto L1
L63:
	;
	goto L64
L64:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v192
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 136, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))) = uint8(v194)
	v284 = v4
	goto L1
L65:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v223 == v222 {
		goto L75
	} else {
		goto L76
	}
L66:
	;
	v201 = l0 + int32(168)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 148, 4)))
	v204 = m.T0[v203].(func(*base.Module, int32, int32) int32)(m, v198, v201)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L16
	} else {
		goto L67
	}
L67:
	;
	if v204 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v221 = v204
	v222 = v206
	goto L65
L69:
	;
	goto L70
L70:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))))
	if v208 == int32(1) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v211 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))) = uint8(v211)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	F_my_free(m, v213)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L16
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v207
	v221 = v201
	v222 = v207
	goto L65
L74:
	;
	goto L73
L75:
	;
	v237 = v221
	goto L7
L76:
	;
	goto L77
L77:
	;
	v226 = l0 + int32(192)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 4)))
	v231 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v226, v227, v228, v222, v223, v12+int32(4))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L16
	} else {
		goto L78
	}
L78:
	;
	if v231 == int32(0) {
		v237 = v226
		goto L7
	} else {
		goto L79
	}
L79:
	;
	v284 = int32(1)
	goto L1
L80:
	;
	v247 = int32(-1)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v248 != v247 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
	if v238&int32(1) == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v243 | int32(2)
	goto L80
L83:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 32, 4)))
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547452, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 7164, 8))) = base.I64_rotl(v254, int64(32))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v259 = v258
	goto L85
L84:
	;
	v259 = v247
	goto L85
L85:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 280, 4)))
	v265 = m.T0[v264].(func(*base.Module, int32, int32, int32, int32) int32)(m, v261, v262, v259, v237)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L16
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v265
	if v265 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v284 = int32(1)
	goto L1
L88:
	;
	goto L89
L89:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
	if v271 != int32(1) {
		v284 = v4
		goto L1
	} else {
		goto L90
	}
L90:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 400, 4))) = v265
	v284 = v4
	goto L1
}
func F__ZN15Item_func_minus10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127, v127__h uint64
	_, _ = v127, v127__h
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(128)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = F__ZN4VDecC2EP4Item(m, v9+int32(8), v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20, v20__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v16, int32(76), v20, v20__h)
		base.Simd_p_v128_store(m, v16, int32(60), v6, v6__h)
		v25 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4))) = v25
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 8))) = int64(0)
		base.Simd_p_v128_store(m, v16, int32(92), v6, v6__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = v16 + int32(84)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4))) = int32(9)
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		if v36 == v25 {
			v273 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v273)
			v278 = int32(0)
			m.G0 = v9 + int32(128)
			return v278
		} else {
			F__ZN4VDec3setEP4Item(m, v16+int32(60), v12)
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				if v43 == int32(0) {
					v273 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v273)
					v278 = int32(0)
					m.G0 = v9 + int32(128)
					return v278
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
					if v46 == int32(0) {
						v273 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v273)
						v278 = int32(0)
						m.G0 = v9 + int32(128)
						return v278
					} else {
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))))
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 1))))
						if v49 == v50 {
							v52 = F_do_sub(m, v43, v46, l1)
							mBase = m.M
							v54 = v52
						} else {
							v53 = F_do_add(m, v43, v46, l1)
							mBase = m.M
							v54 = v53
						}
						if v54&int32(28) != 0 {
							v59 = F__Z25decimal_operation_resultsiPKcS0_(m, v54, int32(8951523), int32(8762854))
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								if v54&int32(2) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
									v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
									v67 = int32(65)
									v68 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v68)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v83 = int32(9)
									v84 = base.I32_div_u_s(v67, v83)
									v87 = v67 - v84*v83
									if v87&int32(65535) != 0 {
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v94 - int32(1)
										v100 = v78 + int32(4)
									} else {
										v100 = v78
									}
									v106 = v84 - int32(1)
									if base.Ui32(v106) < base.Ui32(int32(3)) {
										v135 = v100
										v139 = v84
										v143 = v135
										v147 = v139
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(999999999)
											v156 = v147 - int32(1)
											if v156&int32(65535) != 0 {
												v143 = v143 + int32(4)
												v147 = v156
												continue
											} else {
												break
											}
											break
										}
									} else {
										v112 = v106&int32(65535) + int32(1)
										v114 = v112 & int32(131068)
										v122 = v100
										v124 = v114
										for {
											v127, v127__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
											base.Simd_p_v128_store(m, v122, int32(0), v127, v127__h)
											v133 = v124 - int32(4)
											if v133 != 0 {
												v122 = v122 + int32(16)
												v124 = v133
												continue
											} else {
												break
											}
											break
										}
										if v114 == v112 {
										} else {
											v135 = v100 + v114<<(uint(int32(2))%32)
											v139 = v84 - v114
											v143 = v135
											v147 = v139
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(999999999)
												v156 = v147 - int32(1)
												if v156&int32(65535) != 0 {
													v143 = v143 + int32(4)
													v147 = v156
													continue
												} else {
													break
												}
												break
											}
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v68
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v66 != int32(0)))
								} else {
								}
								if v54 == int32(2) {
									F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8762854))
									mBase = m.M
									v265 = m.ExcPending
									if v265 != 0 {
										return int32(0)
									} else {
										v266 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v266)
										v278 = l1
										m.G0 = v9 + int32(128)
										return v278
									}
								} else {
									v269 = base.B2i32(int32(3) < v54)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v269)
									if int32(3) < v54 {
										v278 = int32(0)
									} else {
										v278 = l1
									}
									m.G0 = v9 + int32(128)
									return v278
								}
							}
						} else {
							if v54&int32(2) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
								v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
								v67 = int32(65)
								v68 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v68)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v83 = int32(9)
								v84 = base.I32_div_u_s(v67, v83)
								v87 = v67 - v84*v83
								if v87&int32(65535) != 0 {
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v94 - int32(1)
									v100 = v78 + int32(4)
								} else {
									v100 = v78
								}
								v106 = v84 - int32(1)
								if base.Ui32(v106) < base.Ui32(int32(3)) {
									v135 = v100
									v139 = v84
									v143 = v135
									v147 = v139
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(999999999)
										v156 = v147 - int32(1)
										if v156&int32(65535) != 0 {
											v143 = v143 + int32(4)
											v147 = v156
											continue
										} else {
											break
										}
										break
									}
								} else {
									v112 = v106&int32(65535) + int32(1)
									v114 = v112 & int32(131068)
									v122 = v100
									v124 = v114
									for {
										v127, v127__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v122, int32(0), v127, v127__h)
										v133 = v124 - int32(4)
										if v133 != 0 {
											v122 = v122 + int32(16)
											v124 = v133
											continue
										} else {
											break
										}
										break
									}
									if v114 == v112 {
									} else {
										v135 = v100 + v114<<(uint(int32(2))%32)
										v139 = v84 - v114
										v143 = v135
										v147 = v139
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(999999999)
											v156 = v147 - int32(1)
											if v156&int32(65535) != 0 {
												v143 = v143 + int32(4)
												v147 = v156
												continue
											} else {
												break
											}
											break
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v68
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v66 != int32(0)))
							} else {
							}
							if v54 == int32(2) {
								F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8762854))
								mBase = m.M
								v265 = m.ExcPending
								if v265 != 0 {
									return int32(0)
								} else {
									v266 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v266)
									v278 = l1
									m.G0 = v9 + int32(128)
									return v278
								}
							} else {
								v269 = base.B2i32(int32(3) < v54)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v269)
								if int32(3) < v54 {
									v278 = int32(0)
								} else {
									v278 = l1
								}
								m.G0 = v9 + int32(128)
								return v278
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN15Item_func_minus6int_opEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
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
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v85 int64
	_ = v85
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int64
	_ = v108
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int64)(m, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int64(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4)))
		v19 = m.T0[v18].(func(*base.Module, int32) int64)(m, v16)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int64(0)
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 74, 1))))
			if v23 == int32(0) {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v27)
				if v27 != 0 {
					v108 = int64(0)
					return v108
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10, 1))))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10, 1))))
					if v32 == int32(1) {
						if v30&int32(1) != 0 {
							if base.Ui64(v19) <= base.Ui64(v11) {
								v69 = int32(1)
								v70 = v11 - v19
								v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								if v71 == int32(1) {
									if base.B2i32(int64(0) <= v70)|v69 != 0 {
										v108 = v70
										return v108
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											return int64(0)
										} else {
											v108 = int64(0)
											return v108
										}
									}
								} else {
									if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
										v85 = int64(0)
										if v85 < v70 {
											v88 = v70
										} else {
											v88 = v85
										}
										if v69 != 0 {
											v89 = v88
										} else {
											v89 = v70
										}
										return v89
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
										mBase = m.M
										v93 = m.ExcPending
										if v93 != 0 {
											return int64(0)
										} else {
											v108 = int64(0)
											return v108
										}
									}
								}
							} else {
								if v19-v11 < int64(0) {
									v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
									if v97 != 0 {
										v98 = int32(8792778)
									} else {
										v98 = int32(8725797)
									}
									F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v98)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int64(0)
									} else {
										v108 = int64(0)
										return v108
									}
								} else {
									v69 = int32(0)
									v70 = v11 - v19
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
									if v71 == int32(1) {
										if base.B2i32(int64(0) <= v70)|v69 != 0 {
											v108 = v70
											return v108
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
											mBase = m.M
											v79 = m.ExcPending
											if v79 != 0 {
												return int64(0)
											} else {
												v108 = int64(0)
												return v108
											}
										}
									} else {
										if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
											v85 = int64(0)
											if v85 < v70 {
												v88 = v70
											} else {
												v88 = v85
											}
											if v69 != 0 {
												v89 = v88
											} else {
												v89 = v70
											}
											return v89
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
											mBase = m.M
											v93 = m.ExcPending
											if v93 != 0 {
												return int64(0)
											} else {
												v108 = int64(0)
												return v108
											}
										}
									}
								}
							}
						} else {
							if int64(0) <= v19 {
								v69 = base.B2i32(base.Ui64(v19) < base.Ui64(v11))
								v70 = v11 - v19
								v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								if v71 == int32(1) {
									if base.B2i32(int64(0) <= v70)|v69 != 0 {
										v108 = v70
										return v108
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											return int64(0)
										} else {
											v108 = int64(0)
											return v108
										}
									}
								} else {
									if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
										v85 = int64(0)
										if v85 < v70 {
											v88 = v70
										} else {
											v88 = v85
										}
										if v69 != 0 {
											v89 = v88
										} else {
											v89 = v70
										}
										return v89
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
										mBase = m.M
										v93 = m.ExcPending
										if v93 != 0 {
											return int64(0)
										} else {
											v108 = int64(0)
											return v108
										}
									}
								}
							} else {
								if base.Ui64(v19-int64(1)) < base.Ui64(v11) {
									v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
									if v97 != 0 {
										v98 = int32(8792778)
									} else {
										v98 = int32(8725797)
									}
									F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v98)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int64(0)
									} else {
										v108 = int64(0)
										return v108
									}
								} else {
									v69 = int32(1)
									v70 = v11 - v19
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
									if v71 == int32(1) {
										if base.B2i32(int64(0) <= v70)|v69 != 0 {
											v108 = v70
											return v108
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
											mBase = m.M
											v79 = m.ExcPending
											if v79 != 0 {
												return int64(0)
											} else {
												v108 = int64(0)
												return v108
											}
										}
									} else {
										if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
											v85 = int64(0)
											if v85 < v70 {
												v88 = v70
											} else {
												v88 = v85
											}
											if v69 != 0 {
												v89 = v88
											} else {
												v89 = v70
											}
											return v89
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
											mBase = m.M
											v93 = m.ExcPending
											if v93 != 0 {
												return int64(0)
											} else {
												v108 = int64(0)
												return v108
											}
										}
									}
								}
							}
						}
					} else {
						if v30&int32(1) != 0 {
							if base.Ui64(v11^int64(-9223372036854775807-1)) < base.Ui64(v19) {
								v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								if v97 != 0 {
									v98 = int32(8792778)
								} else {
									v98 = int32(8725797)
								}
								F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v98)
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									return int64(0)
								} else {
									v108 = int64(0)
									return v108
								}
							} else {
								v69 = int32(0)
								v70 = v11 - v19
								v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								if v71 == int32(1) {
									if base.B2i32(int64(0) <= v70)|v69 != 0 {
										v108 = v70
										return v108
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											return int64(0)
										} else {
											v108 = int64(0)
											return v108
										}
									}
								} else {
									if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
										v85 = int64(0)
										if v85 < v70 {
											v88 = v70
										} else {
											v88 = v85
										}
										if v69 != 0 {
											v89 = v88
										} else {
											v89 = v70
										}
										return v89
									} else {
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
										mBase = m.M
										v93 = m.ExcPending
										if v93 != 0 {
											return int64(0)
										} else {
											v108 = int64(0)
											return v108
										}
									}
								}
							}
						} else {
							if v11 <= int64(0) {
								v61 = int32(0)
								if int64(0) <= v11 {
									v69 = v61
									v70 = v11 - v19
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
									if v71 == int32(1) {
										if base.B2i32(int64(0) <= v70)|v69 != 0 {
											v108 = v70
											return v108
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
											mBase = m.M
											v79 = m.ExcPending
											if v79 != 0 {
												return int64(0)
											} else {
												v108 = int64(0)
												return v108
											}
										}
									} else {
										if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
											v85 = int64(0)
											if v85 < v70 {
												v88 = v70
											} else {
												v88 = v85
											}
											if v69 != 0 {
												v89 = v88
											} else {
												v89 = v70
											}
											return v89
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
											mBase = m.M
											v93 = m.ExcPending
											if v93 != 0 {
												return int64(0)
											} else {
												v108 = int64(0)
												return v108
											}
										}
									}
								} else {
									if v19 <= int64(0) {
										v69 = v61
										v70 = v11 - v19
										v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
										if v71 == int32(1) {
											if base.B2i32(int64(0) <= v70)|v69 != 0 {
												v108 = v70
												return v108
											} else {
												F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
												mBase = m.M
												v79 = m.ExcPending
												if v79 != 0 {
													return int64(0)
												} else {
													v108 = int64(0)
													return v108
												}
											}
										} else {
											if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
												v85 = int64(0)
												if v85 < v70 {
													v88 = v70
												} else {
													v88 = v85
												}
												if v69 != 0 {
													v89 = v88
												} else {
													v89 = v70
												}
												return v89
											} else {
												F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
												mBase = m.M
												v93 = m.ExcPending
												if v93 != 0 {
													return int64(0)
												} else {
													v108 = int64(0)
													return v108
												}
											}
										}
									} else {
										if base.Ui64(v11) < base.Ui64(v19|int64(-9223372036854775807-1)) {
											v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
											if v97 != 0 {
												v98 = int32(8792778)
											} else {
												v98 = int32(8725797)
											}
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v98)
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
												return int64(0)
											} else {
												v108 = int64(0)
												return v108
											}
										} else {
											v69 = v61
											v70 = v11 - v19
											v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
											if v71 == int32(1) {
												if base.B2i32(int64(0) <= v70)|v69 != 0 {
													v108 = v70
													return v108
												} else {
													F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
													mBase = m.M
													v79 = m.ExcPending
													if v79 != 0 {
														return int64(0)
													} else {
														v108 = int64(0)
														return v108
													}
												}
											} else {
												if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
													v85 = int64(0)
													if v85 < v70 {
														v88 = v70
													} else {
														v88 = v85
													}
													if v69 != 0 {
														v89 = v88
													} else {
														v89 = v70
													}
													return v89
												} else {
													F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
													mBase = m.M
													v93 = m.ExcPending
													if v93 != 0 {
														return int64(0)
													} else {
														v108 = int64(0)
														return v108
													}
												}
											}
										}
									}
								}
							} else {
								if int64(0) <= v19 {
									v61 = int32(0)
									if int64(0) <= v11 {
										v69 = v61
										v70 = v11 - v19
										v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
										if v71 == int32(1) {
											if base.B2i32(int64(0) <= v70)|v69 != 0 {
												v108 = v70
												return v108
											} else {
												F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
												mBase = m.M
												v79 = m.ExcPending
												if v79 != 0 {
													return int64(0)
												} else {
													v108 = int64(0)
													return v108
												}
											}
										} else {
											if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
												v85 = int64(0)
												if v85 < v70 {
													v88 = v70
												} else {
													v88 = v85
												}
												if v69 != 0 {
													v89 = v88
												} else {
													v89 = v70
												}
												return v89
											} else {
												F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
												mBase = m.M
												v93 = m.ExcPending
												if v93 != 0 {
													return int64(0)
												} else {
													v108 = int64(0)
													return v108
												}
											}
										}
									} else {
										if v19 <= int64(0) {
											v69 = v61
											v70 = v11 - v19
											v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
											if v71 == int32(1) {
												if base.B2i32(int64(0) <= v70)|v69 != 0 {
													v108 = v70
													return v108
												} else {
													F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
													mBase = m.M
													v79 = m.ExcPending
													if v79 != 0 {
														return int64(0)
													} else {
														v108 = int64(0)
														return v108
													}
												}
											} else {
												if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
													v85 = int64(0)
													if v85 < v70 {
														v88 = v70
													} else {
														v88 = v85
													}
													if v69 != 0 {
														v89 = v88
													} else {
														v89 = v70
													}
													return v89
												} else {
													F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
													mBase = m.M
													v93 = m.ExcPending
													if v93 != 0 {
														return int64(0)
													} else {
														v108 = int64(0)
														return v108
													}
												}
											}
										} else {
											if base.Ui64(v11) < base.Ui64(v19|int64(-9223372036854775807-1)) {
												v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
												if v97 != 0 {
													v98 = int32(8792778)
												} else {
													v98 = int32(8725797)
												}
												F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v98)
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
													return int64(0)
												} else {
													v108 = int64(0)
													return v108
												}
											} else {
												v69 = v61
												v70 = v11 - v19
												v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
												if v71 == int32(1) {
													if base.B2i32(int64(0) <= v70)|v69 != 0 {
														v108 = v70
														return v108
													} else {
														F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
														mBase = m.M
														v79 = m.ExcPending
														if v79 != 0 {
															return int64(0)
														} else {
															v108 = int64(0)
															return v108
														}
													}
												} else {
													if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
														v85 = int64(0)
														if v85 < v70 {
															v88 = v70
														} else {
															v88 = v85
														}
														if v69 != 0 {
															v89 = v88
														} else {
															v89 = v70
														}
														return v89
													} else {
														F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
														mBase = m.M
														v93 = m.ExcPending
														if v93 != 0 {
															return int64(0)
														} else {
															v108 = int64(0)
															return v108
														}
													}
												}
											}
										}
									}
								} else {
									v69 = int32(1)
									v70 = v11 - v19
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
									if v71 == int32(1) {
										if base.B2i32(int64(0) <= v70)|v69 != 0 {
											v108 = v70
											return v108
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8792778))
											mBase = m.M
											v79 = m.ExcPending
											if v79 != 0 {
												return int64(0)
											} else {
												v108 = int64(0)
												return v108
											}
										}
									} else {
										if v69^int32(1)|base.B2i32(int64(0) <= v70) != 0 {
											v85 = int64(0)
											if v85 < v70 {
												v88 = v70
											} else {
												v88 = v85
											}
											if v69 != 0 {
												v89 = v88
											} else {
												v89 = v70
											}
											return v89
										} else {
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8725797))
											mBase = m.M
											v93 = m.ExcPending
											if v93 != 0 {
												return int64(0)
											} else {
												v108 = int64(0)
												return v108
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v101 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v101)
				v108 = int64(0)
				return v108
			}
		}
	}
}
func F__ZN15Item_func_regex7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v2 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v2)
	v4 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v6 != 0 {
		v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v7
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v13 = v11 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v13)
	v15 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v15)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	F_pcre2_match_data_free_8(m, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_pcre2_code_free_8(m, v22)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 8))) = int64(0)
			return
		}
	}
}
func F__ZN15Item_func_truth8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 172, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 133, 1))))
		v13 = int32(1)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 74, 1))))
		if v17 == v13 {
			v30 = v12 ^ v13
		} else {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
			if v12&int32(1) != 0 {
				v30 = base.B2i32(v20&int32(255) == v8)
			} else {
				v30 = base.B2i32(v20&int32(255) != v8)
			}
		}
		return v30 & int32(1)
	}
}
func F__ZN15Item_func_unhexD0Ev(m *base.Module, l0 int32) {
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16579424)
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
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN15Item_hex_string13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v4 != 0 {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
		v9 = v5 & (v6 ^ int32(-1))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))) = uint8(v9)
	} else {
	}
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v11, v12, v13)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return v16
	}
}
func F__ZN15Item_name_const10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = l0 + int32(80)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))))
	if v15&int32(4) == int32(0) {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32, int32) int32)(m, v14, l1, v13)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
				F_my_error(m, int32(1382), int32(0), v10)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return int32(0)
				} else {
					v144 = int32(1)
					m.G0 = v10 + int32(16)
					return v144
				}
			} else {
				v27 = l0 + int32(84)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 1))))
				if v29&int32(4) == int32(0) {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 44, 4)))
					v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, v28, l1, v27)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						if v36 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
							F_my_error(m, int32(1382), int32(0), v10)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								v144 = int32(1)
								m.G0 = v10 + int32(16)
								return v144
							}
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 284, 4)))
							v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v38)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								if v41 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
									F_my_error(m, int32(1382), int32(0), v10)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v144 = int32(1)
										m.G0 = v10 + int32(16)
										return v144
									}
								} else {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 284, 4)))
									v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v45)
									mBase = m.M
									v49 = m.ExcPending
									if v49 != 0 {
										return int32(0)
									} else {
										if v48 != 0 {
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4)))
											if v59&int32(-2) != int32(8) {
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
												if v112 == int32(7) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
													v131 = int32(223)
												} else {
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
													v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
													if v126&int32(16) != 0 {
														v129 = int32(223)
													} else {
														v129 = int32(255)
													}
													v131 = v129
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
												v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
												v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
												v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
												v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
												v141 = v139 | int32(4)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
												v144 = int32(0)
												m.G0 = v10 + int32(16)
												return v144
											} else {
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 4)))
												v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v64)
												mBase = m.M
												v68 = m.ExcPending
												if v68 != 0 {
													return int32(0)
												} else {
													if v67 != int32(4) {
														v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
														v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
														v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 112, 4)))
														v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
														mBase = m.M
														v75 = m.ExcPending
														if v75 != 0 {
															return int32(0)
														} else {
															if v74 != int32(1) {
																v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
																if v112 == int32(7) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
																	v131 = int32(223)
																} else {
																	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
																	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
																	if v126&int32(16) != 0 {
																		v129 = int32(223)
																	} else {
																		v129 = int32(255)
																	}
																	v131 = v129
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
																v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
																v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
																v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
																v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
																v141 = v139 | int32(4)
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
																v144 = int32(0)
																m.G0 = v10 + int32(16)
																return v144
															} else {
																v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
																v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4162, 1))))
																if v80&int32(11) != 0 {
																	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
																	if v112 == int32(7) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
																		v131 = int32(223)
																	} else {
																		v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
																		v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
																		if v126&int32(16) != 0 {
																			v129 = int32(223)
																		} else {
																			v129 = int32(255)
																		}
																		v131 = v129
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
																	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
																	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
																	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
																	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
																	v141 = v139 | int32(4)
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
																	v144 = int32(0)
																	m.G0 = v10 + int32(16)
																	return v144
																} else {
																	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
																	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
																	if v85 != int32(3) {
																		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																		F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l2, v90, v91)
																		mBase = m.M
																		v93 = m.ExcPending
																		if v93 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
																			v95 = int32(0)
																			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
																			if v97 == int32(7) {
																				v144 = v95
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																				if v105&int32(4096) != 0 {
																					v108 = int32(223)
																				} else {
																					v108 = int32(255)
																				}
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																				v144 = v95
																			}
																			m.G0 = v10 + int32(16)
																			return v144
																		}
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
																		v95 = int32(0)
																		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
																		if v97 == int32(7) {
																			v144 = v95
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																			if v105&int32(4096) != 0 {
																				v108 = int32(223)
																			} else {
																				v108 = int32(255)
																			}
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																			v144 = v95
																		}
																		m.G0 = v10 + int32(16)
																		return v144
																	}
																}
															}
														}
													} else {
														v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
														v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4162, 1))))
														if v80&int32(11) != 0 {
															v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
															v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
															if v112 == int32(7) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
																v131 = int32(223)
															} else {
																v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
																v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
																if v126&int32(16) != 0 {
																	v129 = int32(223)
																} else {
																	v129 = int32(255)
																}
																v131 = v129
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
															v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
															v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
															v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
															v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
															v141 = v139 | int32(4)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
															v144 = int32(0)
															m.G0 = v10 + int32(16)
															return v144
														} else {
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
															v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
															v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
															if v85 != int32(3) {
																v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l2, v90, v91)
																mBase = m.M
																v93 = m.ExcPending
																if v93 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
																	v95 = int32(0)
																	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
																	if v97 == int32(7) {
																		v144 = v95
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																		v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																		if v105&int32(4096) != 0 {
																			v108 = int32(223)
																		} else {
																			v108 = int32(255)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																		v144 = v95
																	}
																	m.G0 = v10 + int32(16)
																	return v144
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
																v95 = int32(0)
																v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
																if v97 == int32(7) {
																	v144 = v95
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																	if v105&int32(4096) != 0 {
																		v108 = int32(223)
																	} else {
																		v108 = int32(255)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																	v144 = v95
																}
																m.G0 = v10 + int32(16)
																return v144
															}
														}
													}
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
											F_my_error(m, int32(1382), int32(0), v10)
											mBase = m.M
											v57 = m.ExcPending
											if v57 != 0 {
												return int32(0)
											} else {
												v144 = int32(1)
												m.G0 = v10 + int32(16)
												return v144
											}
										}
									}
								}
							}
						}
					}
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 284, 4)))
					v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v38)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						if v41 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
							F_my_error(m, int32(1382), int32(0), v10)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								v144 = int32(1)
								m.G0 = v10 + int32(16)
								return v144
							}
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 284, 4)))
							v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v45)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								if v48 != 0 {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4)))
									if v59&int32(-2) != int32(8) {
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
										if v112 == int32(7) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
											v131 = int32(223)
										} else {
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
											v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
											if v126&int32(16) != 0 {
												v129 = int32(223)
											} else {
												v129 = int32(255)
											}
											v131 = v129
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
										v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
										v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
										v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
										v141 = v139 | int32(4)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
										v144 = int32(0)
										m.G0 = v10 + int32(16)
										return v144
									} else {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 4)))
										v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v64)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											if v67 != int32(4) {
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 112, 4)))
												v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
												mBase = m.M
												v75 = m.ExcPending
												if v75 != 0 {
													return int32(0)
												} else {
													if v74 != int32(1) {
														v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
														v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
														if v112 == int32(7) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
															v131 = int32(223)
														} else {
															v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
															v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
															if v126&int32(16) != 0 {
																v129 = int32(223)
															} else {
																v129 = int32(255)
															}
															v131 = v129
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
														v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
														v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
														v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
														v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
														v141 = v139 | int32(4)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
														v144 = int32(0)
														m.G0 = v10 + int32(16)
														return v144
													} else {
														v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
														v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4162, 1))))
														if v80&int32(11) != 0 {
															v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
															v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
															if v112 == int32(7) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
																v131 = int32(223)
															} else {
																v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
																v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
																if v126&int32(16) != 0 {
																	v129 = int32(223)
																} else {
																	v129 = int32(255)
																}
																v131 = v129
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
															v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
															v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
															v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
															v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
															v141 = v139 | int32(4)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
															v144 = int32(0)
															m.G0 = v10 + int32(16)
															return v144
														} else {
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
															v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
															v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
															if v85 != int32(3) {
																v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l2, v90, v91)
																mBase = m.M
																v93 = m.ExcPending
																if v93 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
																	v95 = int32(0)
																	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
																	if v97 == int32(7) {
																		v144 = v95
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																		v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																		if v105&int32(4096) != 0 {
																			v108 = int32(223)
																		} else {
																			v108 = int32(255)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																		v144 = v95
																	}
																	m.G0 = v10 + int32(16)
																	return v144
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
																v95 = int32(0)
																v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
																if v97 == int32(7) {
																	v144 = v95
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																	if v105&int32(4096) != 0 {
																		v108 = int32(223)
																	} else {
																		v108 = int32(255)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																	v144 = v95
																}
																m.G0 = v10 + int32(16)
																return v144
															}
														}
													}
												}
											} else {
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4162, 1))))
												if v80&int32(11) != 0 {
													v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
													v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
													if v112 == int32(7) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
														v131 = int32(223)
													} else {
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
														v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
														if v126&int32(16) != 0 {
															v129 = int32(223)
														} else {
															v129 = int32(255)
														}
														v131 = v129
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
													v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
													v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
													v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
													v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
													v141 = v139 | int32(4)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
													v144 = int32(0)
													m.G0 = v10 + int32(16)
													return v144
												} else {
													v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
													v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
													if v85 != int32(3) {
														v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
														F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l2, v90, v91)
														mBase = m.M
														v93 = m.ExcPending
														if v93 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
															v95 = int32(0)
															v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
															v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
															if v97 == int32(7) {
																v144 = v95
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																if v105&int32(4096) != 0 {
																	v108 = int32(223)
																} else {
																	v108 = int32(255)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																v144 = v95
															}
															m.G0 = v10 + int32(16)
															return v144
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
														v95 = int32(0)
														v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
														v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
														if v97 == int32(7) {
															v144 = v95
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
															v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
															v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
															if v105&int32(4096) != 0 {
																v108 = int32(223)
															} else {
																v108 = int32(255)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
															v144 = v95
														}
														m.G0 = v10 + int32(16)
														return v144
													}
												}
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
									F_my_error(m, int32(1382), int32(0), v10)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v144 = int32(1)
										m.G0 = v10 + int32(16)
										return v144
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v27 = l0 + int32(84)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 1))))
		if v29&int32(4) == int32(0) {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 44, 4)))
			v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, v28, l1, v27)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				if v36 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
					F_my_error(m, int32(1382), int32(0), v10)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						v144 = int32(1)
						m.G0 = v10 + int32(16)
						return v144
					}
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 284, 4)))
					v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v38)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						if v41 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
							F_my_error(m, int32(1382), int32(0), v10)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								v144 = int32(1)
								m.G0 = v10 + int32(16)
								return v144
							}
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 284, 4)))
							v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v45)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								if v48 != 0 {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4)))
									if v59&int32(-2) != int32(8) {
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
										if v112 == int32(7) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
											v131 = int32(223)
										} else {
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
											v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
											if v126&int32(16) != 0 {
												v129 = int32(223)
											} else {
												v129 = int32(255)
											}
											v131 = v129
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
										v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
										v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
										v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
										v141 = v139 | int32(4)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
										v144 = int32(0)
										m.G0 = v10 + int32(16)
										return v144
									} else {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 4)))
										v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v64)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											if v67 != int32(4) {
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 112, 4)))
												v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
												mBase = m.M
												v75 = m.ExcPending
												if v75 != 0 {
													return int32(0)
												} else {
													if v74 != int32(1) {
														v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
														v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
														if v112 == int32(7) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
															v131 = int32(223)
														} else {
															v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
															v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
															if v126&int32(16) != 0 {
																v129 = int32(223)
															} else {
																v129 = int32(255)
															}
															v131 = v129
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
														v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
														v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
														v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
														v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
														v141 = v139 | int32(4)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
														v144 = int32(0)
														m.G0 = v10 + int32(16)
														return v144
													} else {
														v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
														v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4162, 1))))
														if v80&int32(11) != 0 {
															v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
															v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
															if v112 == int32(7) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
																v131 = int32(223)
															} else {
																v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
																v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
																if v126&int32(16) != 0 {
																	v129 = int32(223)
																} else {
																	v129 = int32(255)
																}
																v131 = v129
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
															v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
															v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
															v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
															v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
															v141 = v139 | int32(4)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
															v144 = int32(0)
															m.G0 = v10 + int32(16)
															return v144
														} else {
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
															v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
															v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
															if v85 != int32(3) {
																v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l2, v90, v91)
																mBase = m.M
																v93 = m.ExcPending
																if v93 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
																	v95 = int32(0)
																	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
																	if v97 == int32(7) {
																		v144 = v95
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																		v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																		if v105&int32(4096) != 0 {
																			v108 = int32(223)
																		} else {
																			v108 = int32(255)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																		v144 = v95
																	}
																	m.G0 = v10 + int32(16)
																	return v144
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
																v95 = int32(0)
																v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
																if v97 == int32(7) {
																	v144 = v95
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																	if v105&int32(4096) != 0 {
																		v108 = int32(223)
																	} else {
																		v108 = int32(255)
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																	v144 = v95
																}
																m.G0 = v10 + int32(16)
																return v144
															}
														}
													}
												}
											} else {
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4162, 1))))
												if v80&int32(11) != 0 {
													v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
													v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
													if v112 == int32(7) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
														v131 = int32(223)
													} else {
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
														v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
														if v126&int32(16) != 0 {
															v129 = int32(223)
														} else {
															v129 = int32(255)
														}
														v131 = v129
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
													v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
													v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
													v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
													v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
													v141 = v139 | int32(4)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
													v144 = int32(0)
													m.G0 = v10 + int32(16)
													return v144
												} else {
													v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
													v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
													if v85 != int32(3) {
														v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
														F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l2, v90, v91)
														mBase = m.M
														v93 = m.ExcPending
														if v93 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
															v95 = int32(0)
															v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
															v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
															if v97 == int32(7) {
																v144 = v95
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																if v105&int32(4096) != 0 {
																	v108 = int32(223)
																} else {
																	v108 = int32(255)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																v144 = v95
															}
															m.G0 = v10 + int32(16)
															return v144
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
														v95 = int32(0)
														v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
														v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
														if v97 == int32(7) {
															v144 = v95
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
															v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
															v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
															if v105&int32(4096) != 0 {
																v108 = int32(223)
															} else {
																v108 = int32(255)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
															v144 = v95
														}
														m.G0 = v10 + int32(16)
														return v144
													}
												}
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
									F_my_error(m, int32(1382), int32(0), v10)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v144 = int32(1)
										m.G0 = v10 + int32(16)
										return v144
									}
								}
							}
						}
					}
				}
			}
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 284, 4)))
			v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v38)
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				if v41 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
					F_my_error(m, int32(1382), int32(0), v10)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						v144 = int32(1)
						m.G0 = v10 + int32(16)
						return v144
					}
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 284, 4)))
					v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v45)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						if v48 != 0 {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4)))
							if v59&int32(-2) != int32(8) {
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
								if v112 == int32(7) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
									v131 = int32(223)
								} else {
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
									v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
									if v126&int32(16) != 0 {
										v129 = int32(223)
									} else {
										v129 = int32(255)
									}
									v131 = v129
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
								v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
								v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
								v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
								v141 = v139 | int32(4)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
								v144 = int32(0)
								m.G0 = v10 + int32(16)
								return v144
							} else {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 112, 4)))
								v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v64)
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									return int32(0)
								} else {
									if v67 != int32(4) {
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 112, 4)))
										v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											if v74 != int32(1) {
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
												if v112 == int32(7) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
													v131 = int32(223)
												} else {
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
													v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
													if v126&int32(16) != 0 {
														v129 = int32(223)
													} else {
														v129 = int32(255)
													}
													v131 = v129
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
												v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
												v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
												v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
												v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
												v141 = v139 | int32(4)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
												v144 = int32(0)
												m.G0 = v10 + int32(16)
												return v144
											} else {
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4162, 1))))
												if v80&int32(11) != 0 {
													v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
													v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
													if v112 == int32(7) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
														v131 = int32(223)
													} else {
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
														v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
														if v126&int32(16) != 0 {
															v129 = int32(223)
														} else {
															v129 = int32(255)
														}
														v131 = v129
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
													v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
													v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
													v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
													v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
													v141 = v139 | int32(4)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
													v144 = int32(0)
													m.G0 = v10 + int32(16)
													return v144
												} else {
													v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
													v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
													if v85 != int32(3) {
														v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
														F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l2, v90, v91)
														mBase = m.M
														v93 = m.ExcPending
														if v93 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
															v95 = int32(0)
															v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
															v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
															if v97 == int32(7) {
																v144 = v95
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
																v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
																v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
																if v105&int32(4096) != 0 {
																	v108 = int32(223)
																} else {
																	v108 = int32(255)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
																v144 = v95
															}
															m.G0 = v10 + int32(16)
															return v144
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
														v95 = int32(0)
														v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
														v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
														if v97 == int32(7) {
															v144 = v95
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
															v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
															v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
															if v105&int32(4096) != 0 {
																v108 = int32(223)
															} else {
																v108 = int32(255)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
															v144 = v95
														}
														m.G0 = v10 + int32(16)
														return v144
													}
												}
											}
										}
									} else {
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4162, 1))))
										if v80&int32(11) != 0 {
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
											if v112 == int32(7) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
												v131 = int32(223)
											} else {
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v120
												v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 13, 1))))
												if v126&int32(16) != 0 {
													v129 = int32(223)
												} else {
													v129 = int32(255)
												}
												v131 = v129
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v133
											v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v135)
											v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 10, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v137)
											v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
											v141 = v139 | int32(4)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v141)
											v144 = int32(0)
											m.G0 = v10 + int32(16)
											return v144
										} else {
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
											if v85 != int32(3) {
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
												F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l2, v90, v91)
												mBase = m.M
												v93 = m.ExcPending
												if v93 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
													v95 = int32(0)
													v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
													v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
													if v97 == int32(7) {
														v144 = v95
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
														v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
														v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
														if v105&int32(4096) != 0 {
															v108 = int32(223)
														} else {
															v108 = int32(255)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
														v144 = v95
													}
													m.G0 = v10 + int32(16)
													return v144
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
												v95 = int32(0)
												v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
												if v97 == int32(7) {
													v144 = v95
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4))) = int32(2)
													v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4)))
													if v105&int32(4096) != 0 {
														v108 = int32(223)
													} else {
														v108 = int32(255)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = v108
													v144 = v95
												}
												m.G0 = v10 + int32(16)
												return v144
											}
										}
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8723334)
							F_my_error(m, int32(1382), int32(0), v10)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								v144 = int32(1)
								m.G0 = v10 + int32(16)
								return v144
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN15Item_name_const13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 64, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, v4, l1, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN15Item_name_const8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) float64)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return float64(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
		return v7
	}
}
func F__ZN15Item_name_constC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v21 int32
	_ = v21
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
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
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	v12 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v12
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v5)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v12
	v28, v28__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v28, v28__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(-72057594037927932)
	v35 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v35)
	if v21&int32(4096) != 0 {
		v41 = int32(223)
	} else {
		v41 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v41
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v44
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2320, 4)))
	if v51 == int32(0) {
	} else {
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 560, 4)))
		v55 = int32(1)
		if base.Ui32(v55) < base.Ui32(v54-v55) {
		} else {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 512, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 512, 4))) = v59 + int32(1)
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16262756)
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v71 = v67&int32(65530) | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v71)
	v73 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(30)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v73)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(549755813888)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 248, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		v105 = int32(m.ExcTag)
		v106 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
		if v109 == int32(1) {
			v112 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v112)
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			F_my_free(m, v114)
			mBase = m.M
			v116 = m.ExcPending
			if v116 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v124 = m.ExcPending
				if v124 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v125 = F__ZN16Item_basic_valueD2Ev(m, l0)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
				} else {
					{
						m.ExcTag = uint32(v105)
						m.ExcVals[0] = uint64(v106)
						m.ExcPending = 1
					}
				}
				return int32(0)
			}
		} else {
			v125 = F__ZN16Item_basic_valueD2Ev(m, l0)
			mBase = m.M
			v126 = m.ExcPending
			if v126 != 0 {
			} else {
				{
					m.ExcTag = uint32(v105)
					m.ExcVals[0] = uint64(v106)
					m.ExcPending = 1
				}
			}
			return int32(0)
		}
	} else {
		if v86 == int32(0) {
			v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v129 == int32(1) {
				v132 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v132)
				v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				F_my_free(m, v134)
				mBase = m.M
				v136 = m.ExcPending
				if v136 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v142 = m.ExcPending
					if v142 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 + int32(160)
					return l0
				}
			} else {
				m.G0 = v10 + int32(160)
				return l0
			}
		} else {
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 148, 4)))
			v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, v90, v10+int32(8))
			mBase = m.M
			v96 = m.ExcPending
			if v96 != 0 {
				v105 = int32(m.ExcTag)
				v106 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
				if v109 == int32(1) {
					v112 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v112)
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					F_my_free(m, v114)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v124 = m.ExcPending
						if v124 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v125 = F__ZN16Item_basic_valueD2Ev(m, l0)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
						} else {
							{
								m.ExcTag = uint32(v105)
								m.ExcVals[0] = uint64(v106)
								m.ExcPending = 1
							}
						}
						return int32(0)
					}
				} else {
					v125 = F__ZN16Item_basic_valueD2Ev(m, l0)
					mBase = m.M
					v126 = m.ExcPending
					if v126 != 0 {
					} else {
						{
							m.ExcTag = uint32(v105)
							m.ExcVals[0] = uint64(v106)
							m.ExcPending = 1
						}
					}
					return int32(0)
				}
			} else {
				if v95 == int32(0) {
					v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
					if v129 == int32(1) {
						v132 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v132)
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						F_my_free(m, v134)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(160)
							return l0
						}
					} else {
						m.G0 = v10 + int32(160)
						return l0
					}
				} else {
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
					F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, l0, l1, v99, v100, v101)
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						v105 = int32(m.ExcTag)
						v106 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v109 == int32(1) {
							v112 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v112)
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v114)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v124 = m.ExcPending
								if v124 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v125 = F__ZN16Item_basic_valueD2Ev(m, l0)
								mBase = m.M
								v126 = m.ExcPending
								if v126 != 0 {
								} else {
									{
										m.ExcTag = uint32(v105)
										m.ExcVals[0] = uint64(v106)
										m.ExcPending = 1
									}
								}
								return int32(0)
							}
						} else {
							v125 = F__ZN16Item_basic_valueD2Ev(m, l0)
							mBase = m.M
							v126 = m.ExcPending
							if v126 != 0 {
							} else {
								{
									m.ExcTag = uint32(v105)
									m.ExcVals[0] = uint64(v106)
									m.ExcPending = 1
								}
							}
							return int32(0)
						}
					} else {
						v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v129 == int32(1) {
							v132 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v132)
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v134)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(160)
								return l0
							}
						} else {
							m.G0 = v10 + int32(160)
							return l0
						}
					}
				}
			}
		}
	}
}
func F__ZN15Item_sum_double7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZN4Item20val_string_from_realEP6String(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v19 int32
	_ = v19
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 396, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v13
		v15 = int32(4)
		base.Simd_p_fx113(m, v6, l0)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v9)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v27 = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v27
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v9)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v27 = v25
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v27
					return int32(0)
				}
			}
		}
	}
}
