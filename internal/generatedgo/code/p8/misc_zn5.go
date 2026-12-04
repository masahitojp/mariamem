package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5Field15get_mm_leaf_intEP15RANGE_OPT_PARAMP8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int64
	_ = v153
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	v11 = F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m, l0, l1, l2, l3, l4, l5)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			return int32(0)
		} else {
			v17 = F__ZN4Item25save_in_field_no_warningsEP5Fieldb(m, l5, l0)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if l4 != int32(1) {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v21 != 0 {
						v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
						v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
						v27 = base.B2i32(v22&v23 != int32(0))
					} else {
						v27 = int32(0)
					}
					v28 = int32(18561072)
					if v17 < int32(0) {
						v186 = v28
						return v186
					} else {
						if v27 != 0 {
							v186 = v28
							return v186
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 4)))
							v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l5)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 52, 4)))
								v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v39)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return int32(0)
								} else {
									if v17 != 0 {
										if v43 != int32(2) {
											v47 = F__ZN5Field35stored_field_make_mm_leaf_truncatedEP15RANGE_OPT_PARAM20scalar_comparison_opP4Item(m, l0, l1, l4, l5)
											mBase = m.M
											v48 = m.ExcPending
											if v48 != 0 {
												return int32(0)
											} else {
												return v47
											}
										} else {
											v50 = m.G0
											if base.Ui32(l4) <= base.Ui32(int32(1)) {
												v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
												v55 = F_alloc_root(m, v53, int32(64))
												mBase = m.M
												v56 = m.ExcPending
												if v56 != 0 {
													m.ExcPending = 0
													m.G0 = v50
													F__ZSt9terminatev(m)
													mBase = m.M
													v62 = m.ExcPending
													if v62 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v145 = int32(0)
													if v55 == v145 {
														v176 = v145
													} else {
														v148 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 1))) = uint8(v148)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))) = uint16(v148)
														v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														v153 = int64(0)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 48, 8))) = v153
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 8))) = v153
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 8))) = v153
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4))) = l0
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 8))) = int64(4294967297)
														v162 = int32(18561072)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4))) = v162
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 4))) = v162
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 56, 8))) = int64(4294967296)
														v168 = int32(1)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 6, 2))) = uint16(v168)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 1))) = uint8(base.B2i32(v152 != v148))
														v176 = v55
													}
													return v176
												}
											} else {
												v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 132, 4)))
												v65 = m.T0[v64].(func(*base.Module, int32) int64)(m, l5)
												mBase = m.M
												v66 = m.ExcPending
												if v66 != 0 {
													return int32(0)
												} else {
													if l4 == int32(2) {
														if int64(0) < v65 {
															v90 = int32(3)
														} else {
															v72 = int32(2)
															v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 10, 1))))
															if v75 != 0 {
																v76 = int32(3)
															} else {
																v76 = v72
															}
															if v65 == int64(0) {
																v79 = v72
															} else {
																v79 = v76
															}
															v90 = v79
														}
													} else {
														if l4 != int32(5) {
															v90 = l4
														} else {
															if l6 != 0 {
																v90 = l4
															} else {
																v82 = int32(5)
																v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 10, 1))))
																if v85 != 0 {
																	v86 = v82
																} else {
																	v86 = int32(4)
																}
																if int64(0) <= v65 {
																	v89 = v82
																} else {
																	v89 = v86
																}
																v90 = v89
															}
														}
													}
													if l6 == int32(0) {
														v141 = F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, v90)
														mBase = m.M
														v142 = m.ExcPending
														if v142 != 0 {
															return int32(0)
														} else {
															v144 = v141
															v176 = v144
															return v176
														}
													} else {
														if int64(0) <= v65 {
															v141 = F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, v90)
															mBase = m.M
															v142 = m.ExcPending
															if v142 != 0 {
																return int32(0)
															} else {
																v144 = v141
																v176 = v144
																return v176
															}
														} else {
															v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 10, 1))))
															if v95&int32(1) != 0 {
																v141 = F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, v90)
																mBase = m.M
																v142 = m.ExcPending
																if v142 != 0 {
																	return int32(0)
																} else {
																	v144 = v141
																	v176 = v144
																	return v176
																}
															} else {
																v98 = int32(0)
																switch v90&int32(-2) - int32(2) {
																case 0:
																	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
																	v105 = F_alloc_root(m, v103, int32(64))
																	mBase = m.M
																	v106 = m.ExcPending
																	if v106 != 0 {
																		m.ExcPending = 0
																		m.G0 = v50
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v112 = m.ExcPending
																		if v112 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		if v105 == int32(0) {
																			v144 = v98
																			v176 = v144
																		} else {
																			v115 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v115)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))) = uint16(v115)
																			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																			v120 = int64(0)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 48, 8))) = v120
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 36, 8))) = v120
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 8))) = v120
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4))) = l0
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 8))) = int64(4294967297)
																			v129 = int32(18561072)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 32, 4))) = v129
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 28, 4))) = v129
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 8))) = int64(4294967296)
																			v135 = int32(1)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 6, 2))) = uint16(v135)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 1))) = uint8(base.B2i32(v119 != v115))
																			v176 = v105
																		}
																		return v176
																	}
																default:
																	v141 = F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, v90)
																	mBase = m.M
																	v142 = m.ExcPending
																	if v142 != 0 {
																		return int32(0)
																	} else {
																		v144 = v141
																		v176 = v144
																		return v176
																	}
																case 2:
																	v144 = v98
																	v176 = v144
																	return v176
																}
															}
														}
													}
												}
											}
										}
									} else {
										if v43 != int32(2) {
											v180 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
											mBase = m.M
											v181 = m.ExcPending
											if v181 != 0 {
												return int32(0)
											} else {
												return v180
											}
										} else {
											v183 = F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4)
											mBase = m.M
											v184 = m.ExcPending
											if v184 != 0 {
												return int32(0)
											} else {
												v186 = v183
												return v186
											}
										}
									}
								}
							}
						}
					}
				} else {
					if int32(0) <= v17 {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 4)))
						v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l5)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 52, 4)))
							v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v39)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								if v17 != 0 {
									if v43 != int32(2) {
										v47 = F__ZN5Field35stored_field_make_mm_leaf_truncatedEP15RANGE_OPT_PARAM20scalar_comparison_opP4Item(m, l0, l1, l4, l5)
										mBase = m.M
										v48 = m.ExcPending
										if v48 != 0 {
											return int32(0)
										} else {
											return v47
										}
									} else {
										v50 = m.G0
										if base.Ui32(l4) <= base.Ui32(int32(1)) {
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
											v55 = F_alloc_root(m, v53, int32(64))
											mBase = m.M
											v56 = m.ExcPending
											if v56 != 0 {
												m.ExcPending = 0
												m.G0 = v50
												F__ZSt9terminatev(m)
												mBase = m.M
												v62 = m.ExcPending
												if v62 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v145 = int32(0)
												if v55 == v145 {
													v176 = v145
												} else {
													v148 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 1))) = uint8(v148)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))) = uint16(v148)
													v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													v153 = int64(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 48, 8))) = v153
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 8))) = v153
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 8))) = v153
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4))) = l0
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 8))) = int64(4294967297)
													v162 = int32(18561072)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4))) = v162
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 4))) = v162
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 56, 8))) = int64(4294967296)
													v168 = int32(1)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 6, 2))) = uint16(v168)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 1))) = uint8(base.B2i32(v152 != v148))
													v176 = v55
												}
												return v176
											}
										} else {
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 132, 4)))
											v65 = m.T0[v64].(func(*base.Module, int32) int64)(m, l5)
											mBase = m.M
											v66 = m.ExcPending
											if v66 != 0 {
												return int32(0)
											} else {
												if l4 == int32(2) {
													if int64(0) < v65 {
														v90 = int32(3)
													} else {
														v72 = int32(2)
														v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 10, 1))))
														if v75 != 0 {
															v76 = int32(3)
														} else {
															v76 = v72
														}
														if v65 == int64(0) {
															v79 = v72
														} else {
															v79 = v76
														}
														v90 = v79
													}
												} else {
													if l4 != int32(5) {
														v90 = l4
													} else {
														if l6 != 0 {
															v90 = l4
														} else {
															v82 = int32(5)
															v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 10, 1))))
															if v85 != 0 {
																v86 = v82
															} else {
																v86 = int32(4)
															}
															if int64(0) <= v65 {
																v89 = v82
															} else {
																v89 = v86
															}
															v90 = v89
														}
													}
												}
												if l6 == int32(0) {
													v141 = F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, v90)
													mBase = m.M
													v142 = m.ExcPending
													if v142 != 0 {
														return int32(0)
													} else {
														v144 = v141
														v176 = v144
														return v176
													}
												} else {
													if int64(0) <= v65 {
														v141 = F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, v90)
														mBase = m.M
														v142 = m.ExcPending
														if v142 != 0 {
															return int32(0)
														} else {
															v144 = v141
															v176 = v144
															return v176
														}
													} else {
														v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 10, 1))))
														if v95&int32(1) != 0 {
															v141 = F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, v90)
															mBase = m.M
															v142 = m.ExcPending
															if v142 != 0 {
																return int32(0)
															} else {
																v144 = v141
																v176 = v144
																return v176
															}
														} else {
															v98 = int32(0)
															switch v90&int32(-2) - int32(2) {
															case 0:
																v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
																v105 = F_alloc_root(m, v103, int32(64))
																mBase = m.M
																v106 = m.ExcPending
																if v106 != 0 {
																	m.ExcPending = 0
																	m.G0 = v50
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v112 = m.ExcPending
																	if v112 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v105 == int32(0) {
																		v144 = v98
																		v176 = v144
																	} else {
																		v115 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v115)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))) = uint16(v115)
																		v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																		v120 = int64(0)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 48, 8))) = v120
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 36, 8))) = v120
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 8))) = v120
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4))) = l0
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 8))) = int64(4294967297)
																		v129 = int32(18561072)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 32, 4))) = v129
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 28, 4))) = v129
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 8))) = int64(4294967296)
																		v135 = int32(1)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 6, 2))) = uint16(v135)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 1))) = uint8(base.B2i32(v119 != v115))
																		v176 = v105
																	}
																	return v176
																}
															default:
																v141 = F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, v90)
																mBase = m.M
																v142 = m.ExcPending
																if v142 != 0 {
																	return int32(0)
																} else {
																	v144 = v141
																	v176 = v144
																	return v176
																}
															case 2:
																v144 = v98
																v176 = v144
																return v176
															}
														}
													}
												}
											}
										}
									}
								} else {
									if v43 != int32(2) {
										v180 = F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4, l5)
										mBase = m.M
										v181 = m.ExcPending
										if v181 != 0 {
											return int32(0)
										} else {
											return v180
										}
									} else {
										v183 = F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m, l0, l1, l2, l4)
										mBase = m.M
										v184 = m.ExcPending
										if v184 != 0 {
											return int32(0)
										} else {
											v186 = v183
											return v186
										}
									}
								}
							}
						}
					} else {
						return int32(18561072)
					}
				}
			}
		}
	}
}
func F__ZN5Field17save_in_field_strEPS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	v5 = m.G0
	v7 = v5 - int32(800)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 444, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v7 + int32(34)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v11
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 2))) = uint16(v15)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 8))) = int64(3289944948736)
		v26 = v7 + int32(12)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
		v31 = m.T0[v30].(func(*base.Module, int32, int32, int32) int32)(m, l0, v26, v26)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			v43 = int32(m.ExcTag)
			v44 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))))
			if v47 == int32(1) {
				v50 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))) = uint8(v50)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
				F_my_free(m, v52)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v43)
						m.ExcVals[0] = uint64(v44)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v43)
					m.ExcVals[0] = uint64(v44)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 444, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				v43 = int32(m.ExcTag)
				v44 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))))
				if v47 == int32(1) {
					v50 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))) = uint8(v50)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
					F_my_free(m, v52)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v43)
							m.ExcVals[0] = uint64(v44)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v43)
						m.ExcVals[0] = uint64(v44)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v33, v34, v37)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					v43 = int32(m.ExcTag)
					v44 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))))
					if v47 == int32(1) {
						v50 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))) = uint8(v50)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
						F_my_free(m, v52)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v43)
								m.ExcVals[0] = uint64(v44)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v43)
							m.ExcVals[0] = uint64(v44)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))))
					if v62 == int32(1) {
						v65 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))) = uint8(v65)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
						F_my_free(m, v67)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v7 + int32(800)
							return v41
						}
					} else {
						m.G0 = v7 + int32(800)
						return v41
					}
				}
			}
		}
	}
}
func F__ZN5Field20print_key_part_valueEP6StringPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v5
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(549755813888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(30)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v23 != 0 {
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		if v24 != 0 {
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786552, 0, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786556, 0, 4)))
			v71 = F__ZN6String6appendEPKcm(m, l1, v68, v70)
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				v74 = int32(m.ExcTag)
				v75 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
				if v78 == int32(1) {
					v81 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					F_my_free(m, v83)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v74)
							m.ExcVals[0] = uint64(v75)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v74)
						m.ExcVals[0] = uint64(v75)
						m.ExcPending = 1
					}
					return
				}
			} else {
				v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
				if v94 == int32(1) {
					v97 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v97)
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					F_my_free(m, v99)
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v9 + int32(160)
						return
					}
				} else {
					m.G0 = v9 + int32(160)
					return
				}
			}
		} else {
			v26 = int32(1)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 400, 4)))
			m.T0[v29].(func(*base.Module, int32, int32, int32))(m, l0, v26+l2, l3)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				v74 = int32(m.ExcTag)
				v75 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
				if v78 == int32(1) {
					v81 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					F_my_free(m, v83)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v74)
							m.ExcVals[0] = uint64(v75)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v74)
						m.ExcVals[0] = uint64(v75)
						m.ExcPending = 1
					}
					return
				}
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 472, 4)))
				m.T0[v35].(func(*base.Module, int32, int32, int32))(m, l0, v9+int32(8), l3)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					v74 = int32(m.ExcTag)
					v75 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v78 == int32(1) {
						v81 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v83)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v74)
								m.ExcVals[0] = uint64(v75)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v74)
							m.ExcVals[0] = uint64(v75)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 444, 4)))
					v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						v74 = int32(m.ExcTag)
						v75 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v78 == int32(1) {
							v81 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v83)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v74)
									m.ExcVals[0] = uint64(v75)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v74)
								m.ExcVals[0] = uint64(v75)
								m.ExcPending = 1
							}
							return
						}
					} else {
						if v40 == int32(18521900) {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							v47 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v44, v45, v46)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								v74 = int32(m.ExcTag)
								v75 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v78 == int32(1) {
									v81 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v83)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v74)
											m.ExcVals[0] = uint64(v75)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v74)
										m.ExcVals[0] = uint64(v75)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v94 == int32(1) {
									v97 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v97)
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v99)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v107 = m.ExcPending
										if v107 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(160)
										return
									}
								} else {
									m.G0 = v9 + int32(160)
									return
								}
							}
						} else {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							v50 = int32(16)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v50)), 0, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v50)), 0, 4)))
							if v52 == v57 {
								F__ZNK6String5printEPS_(m, v9+int32(8), l1)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									v74 = int32(m.ExcTag)
									v75 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
									if v78 == int32(1) {
										v81 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										F_my_free(m, v83)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v91 = m.ExcPending
											if v91 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v74)
												m.ExcVals[0] = uint64(v75)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v74)
											m.ExcVals[0] = uint64(v75)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
									if v94 == int32(1) {
										v97 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v97)
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										F_my_free(m, v99)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v107 = m.ExcPending
											if v107 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v9 + int32(160)
											return
										}
									} else {
										m.G0 = v9 + int32(160)
										return
									}
								}
							} else {
								F__ZNK6String21print_with_conversionEPS_PK15charset_info_st(m, v9+int32(8), l1, v54)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									v74 = int32(m.ExcTag)
									v75 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
									if v78 == int32(1) {
										v81 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										F_my_free(m, v83)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v91 = m.ExcPending
											if v91 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v74)
												m.ExcVals[0] = uint64(v75)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v74)
											m.ExcVals[0] = uint64(v75)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
									if v94 == int32(1) {
										v97 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v97)
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										F_my_free(m, v99)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v107 = m.ExcPending
											if v107 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v9 + int32(160)
											return
										}
									} else {
										m.G0 = v9 + int32(160)
										return
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v26 = v5
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 400, 4)))
		m.T0[v29].(func(*base.Module, int32, int32, int32))(m, l0, v26+l2, l3)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			v74 = int32(m.ExcTag)
			v75 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
			if v78 == int32(1) {
				v81 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				F_my_free(m, v83)
				mBase = m.M
				v85 = m.ExcPending
				if v85 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v74)
						m.ExcVals[0] = uint64(v75)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v74)
					m.ExcVals[0] = uint64(v75)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 472, 4)))
			m.T0[v35].(func(*base.Module, int32, int32, int32))(m, l0, v9+int32(8), l3)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				v74 = int32(m.ExcTag)
				v75 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
				if v78 == int32(1) {
					v81 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					F_my_free(m, v83)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v74)
							m.ExcVals[0] = uint64(v75)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v74)
						m.ExcVals[0] = uint64(v75)
						m.ExcPending = 1
					}
					return
				}
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 444, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					v74 = int32(m.ExcTag)
					v75 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v78 == int32(1) {
						v81 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v83)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v74)
								m.ExcVals[0] = uint64(v75)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v74)
							m.ExcVals[0] = uint64(v75)
							m.ExcPending = 1
						}
						return
					}
				} else {
					if v40 == int32(18521900) {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						v47 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v44, v45, v46)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							v74 = int32(m.ExcTag)
							v75 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v78 == int32(1) {
								v81 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v83)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v74)
										m.ExcVals[0] = uint64(v75)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v74)
									m.ExcVals[0] = uint64(v75)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v94 == int32(1) {
								v97 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v97)
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v99)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(160)
									return
								}
							} else {
								m.G0 = v9 + int32(160)
								return
							}
						}
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						v50 = int32(16)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v50)), 0, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v50)), 0, 4)))
						if v52 == v57 {
							F__ZNK6String5printEPS_(m, v9+int32(8), l1)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								v74 = int32(m.ExcTag)
								v75 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v78 == int32(1) {
									v81 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v83)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v74)
											m.ExcVals[0] = uint64(v75)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v74)
										m.ExcVals[0] = uint64(v75)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v94 == int32(1) {
									v97 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v97)
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v99)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v107 = m.ExcPending
										if v107 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(160)
										return
									}
								} else {
									m.G0 = v9 + int32(160)
									return
								}
							}
						} else {
							F__ZNK6String21print_with_conversionEPS_PK15charset_info_st(m, v9+int32(8), l1, v54)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								v74 = int32(m.ExcTag)
								v75 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v78 == int32(1) {
									v81 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v81)
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v83)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v74)
											m.ExcVals[0] = uint64(v75)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v74)
										m.ExcVals[0] = uint64(v75)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v94 == int32(1) {
									v97 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v97)
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v99)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v107 = m.ExcPending
										if v107 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(160)
										return
									}
								} else {
									m.G0 = v9 + int32(160)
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
func F__ZN5Field28do_field_versioned_timestampEPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		base.MemoryCopy(m, v4, v5, v3)
	} else {
	}
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(3))), 0, 4)))
	if v8^int32(-129)|(v13^int32(1061294079)) == int32(0) {
		v19 = int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))) = uint8(v19)
	} else {
	}
	return
}
func F__ZN5MyCTXD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(15920500)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F_wolfSSL_EVP_CIPHER_CTX_free(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if l0 == int32(0) {
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v18 == int32(0) {
			} else {
				v22 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v25 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v22))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZN5MyCTXD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(15920500)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F_wolfSSL_EVP_CIPHER_CTX_free(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v3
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
		return l0
	}
}
func F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	if l1 != l2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = l0 + int32(4)
	v12 = v9
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 384, 4)))
	m.T0[v15].(func(*base.Module, int32, int32))(m, v12, l1-l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v18 != 0 {
		v11 = v11 + int32(4)
		v12 = v18
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
func F__ZN5TABLE12hlindex_openEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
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
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v13 != 0 {
		v151 = int32(0)
		m.G0 = v11 + int32(16)
		return v151
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 552, 4)))
		if v15 == int32(0) {
			v20 = F___pthread_mutex_lock(m, v14+int32(176))
			mBase = m.M
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = v21
		} else {
			v22 = v14
		}
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 280, 4)))
		if v23 == int32(0) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 372, 4)))
			v30 = F_alloc_root(m, v22+int32(68), int32(848))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = v26 + int32(16)
				v39 = F_alloc_root(m, v34+int32(68), v38)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 552, 4)))
					if v42 == int32(0) {
						v47 = F___pthread_mutex_unlock(m, v41+int32(176))
						mBase = m.M
					} else {
					}
					v48 = int32(1)
					if v30 == int32(0) {
						v151 = v48
						m.G0 = v11 + int32(16)
						return v151
					} else {
						if v39 == int32(0) {
							v151 = v48
							m.G0 = v11 + int32(16)
							return v151
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 368, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v54
							v58 = F_my_snprintf(m, v39, v38, int32(8428827), v11)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 344, 4)))
								v63 = int32(0)
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 352, 4)))
								F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m, v60, v30, v62, v63, v64, v39, v63)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 432, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 432, 4))) = v69
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 396, 4)))
									F__Z23mhnsw_hlindex_table_defP3THDj(m, v11+int32(8), v73, v75)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
										v81 = F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm(m, v30, v78, v79, v80)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											return int32(0)
										} else {
											if v81 != 0 {
												v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 432, 4)))
												v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 432, 4)))
												if v83 == v85 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 432, 4))) = int32(0)
												} else {
												}
												F__ZN11TABLE_SHARE7destroyEv(m, v30)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													return int32(0)
												} else {
													v151 = v48
													m.G0 = v11 + int32(16)
													return v151
												}
											} else {
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 552, 4)))
												if v92 == int32(0) {
													v97 = F___pthread_mutex_lock(m, v91+int32(176))
													mBase = m.M
													v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v99 = v98
												} else {
													v99 = v91
												}
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 280, 4)))
												if v100 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 280, 4))) = v30
													v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 552, 4)))
													if v105 != 0 {
													} else {
														v108 = F___pthread_mutex_unlock(m, v104+int32(176))
														mBase = m.M
													}
													v127 = int32(1)
													v131 = F_alloc_root(m, l0+int32(560), int32(712))
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														if v131 == int32(0) {
															v151 = v127
															m.G0 = v11 + int32(16)
															return v151
														} else {
															v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
															v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 280, 4)))
															v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
															v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 10344, 4)))
															v142 = int32(0)
															v144 = F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m, v135, v137, int32(16786528), v139, int32(8), v141, v131, v142, v142)
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																return int32(0)
															} else {
																if v144 != 0 {
																	v151 = v127
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v131
																	v147 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 32, 4))) = v147
																	v151 = v147
																}
																m.G0 = v11 + int32(16)
																return v151
															}
														}
													}
												} else {
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 552, 4)))
													if v109 == int32(0) {
														v114 = F___pthread_mutex_unlock(m, v99+int32(176))
														mBase = m.M
													} else {
													}
													F__ZN11TABLE_SHARE7destroyEv(m, v30)
													mBase = m.M
													v116 = m.ExcPending
													if v116 != 0 {
														return int32(0)
													} else {
														v127 = int32(1)
														v131 = F_alloc_root(m, l0+int32(560), int32(712))
														mBase = m.M
														v132 = m.ExcPending
														if v132 != 0 {
															return int32(0)
														} else {
															if v131 == int32(0) {
																v151 = v127
																m.G0 = v11 + int32(16)
																return v151
															} else {
																v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
																v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 280, 4)))
																v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
																v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 10344, 4)))
																v142 = int32(0)
																v144 = F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m, v135, v137, int32(16786528), v139, int32(8), v141, v131, v142, v142)
																mBase = m.M
																v145 = m.ExcPending
																if v145 != 0 {
																	return int32(0)
																} else {
																	if v144 != 0 {
																		v151 = v127
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v131
																		v147 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 32, 4))) = v147
																		v151 = v147
																	}
																	m.G0 = v11 + int32(16)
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
							}
						}
					}
				}
			}
		} else {
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 552, 4)))
			if v117 != 0 {
			} else {
				v120 = F___pthread_mutex_unlock(m, v22+int32(176))
				mBase = m.M
			}
			v127 = int32(1)
			v131 = F_alloc_root(m, l0+int32(560), int32(712))
			mBase = m.M
			v132 = m.ExcPending
			if v132 != 0 {
				return int32(0)
			} else {
				if v131 == int32(0) {
					v151 = v127
					m.G0 = v11 + int32(16)
					return v151
				} else {
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 280, 4)))
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 10344, 4)))
					v142 = int32(0)
					v144 = F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m, v135, v137, int32(16786528), v139, int32(8), v141, v131, v142, v142)
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						return int32(0)
					} else {
						if v144 != 0 {
							v151 = v127
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v131
							v147 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 32, 4))) = v147
							v151 = v147
						}
						m.G0 = v11 + int32(16)
						return v151
					}
				}
			}
		}
	}
}
func F__ZN5TABLE4initEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v134 int32
	_ = v134
	var v151 int64
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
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
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	switch v11 - int32(12) {
	case 0, 12:
		v17 = v9
		goto L1
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L2
	default:
		goto L3
	}
L1:
	;
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v17 = int32(0)
	goto L1
L3:
	;
	if v11 == int32(99) {
		v17 = v9
		goto L1
	} else {
		goto L4
	}
L4:
	;
	goto L2
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 352, 8)))
	v23 = int64(32)
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 8)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 108, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v19, base.I32_wrap_i64(v21), base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(v23)%64))), base.I32_wrap_i64(v26), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(v23)%64))), int32(0))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v42 = l0 + int32(168)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v43 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	return
L9:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 525, 1))) = uint8(base.B2i32(v34 != int32(0)))
	goto L7
L10:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4)))
	v112 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4))) = v111 + v112
	v115 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 514, 1))) = uint8(v115)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4))) = v111
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))) = uint8(v115)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 2))) = uint16(v115)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))) = uint8(v115)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 521, 1))) = uint8(v115)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v115
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 400, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = v115
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 558, 1))) = uint8(v115)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 2))) = uint16(v115)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 1))) = uint8(v112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 4))) = v115
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 8))) = int64(4607182418800017408)
	v151 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = v151
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 776, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 522, 1))) = uint8(v115)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8))) = v151
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 533, 1))) = uint8(base.B2i32(v154 != v115))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 76, 4)))
	m.T0[v164].(func(*base.Module, int32, int32))(m, v162, l1)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L8
	} else {
		goto L39
	}
L11:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	v107 = F__ZN13Binary_string4copyEPKcm(m, v42, v104, v106)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L8
	} else {
		goto L38
	}
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v104 = v46
	goto L11
L13:
	;
	goto L14
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v47 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	if v76 == int32(0) {
		v99 = v75
		v100 = v76
		goto L30
	} else {
		goto L31
	}
L16:
	;
	v71 = int32(8953159)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))))
	if v52 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v47)), 0, 1))))
	if v56 == int32(0) {
		v71 = v47
		goto L15
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(v43) <= base.Ui32(v51) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L21
L23:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v71 = v69
	goto L15
L24:
	;
	v62 = F__ZN13Binary_string11realloc_rawEm(m, v42, v51+int32(1))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L8
	} else {
		goto L27
	}
L25:
	;
	v65 = v47
	goto L26
L26:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v51)), 0, 1))) = uint8(v67)
	goto L23
L27:
	;
	if v62 != 0 {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v65 = v64
	goto L26
L29:
	;
	if v100-v99 == int32(0) {
		goto L10
	} else {
		goto L37
	}
L30:
	;
	goto L29
L31:
	;
	if v75 != v76 {
		v99 = v75
		v100 = v76
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v80 = int32(1)
	v84 = v71 + v80
	v85 = v72 + v80
	goto L33
L33:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v89 == int32(0) {
		v99 = v88
		v100 = v89
		goto L30
	} else {
		goto L35
	}
L34:
	;
	v99 = v88
	v100 = v89
	goto L30
L35:
	;
	v92 = int32(1)
	if v88 == v89 {
		v84 = v84 + v92
		v85 = v85 + v92
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v104 = v72
	goto L11
L38:
	;
	goto L10
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = l2
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 1))) = uint8(v168)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 596, 4)))
	if v173 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v174 = int32(3)
	goto L42
L41:
	;
	v174 = int32(2)
	goto L42
L42:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 708, 4)))
	v176 = v174 * v175
	if v176 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	base.MemoryFill(m, v177, int32(0), v176)
	goto L45
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = l0 + int32(216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = l0 + int32(192)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v186 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 120, 4)))
	m.T0[v189].(func(*base.Module, int32, int32))(m, v186, int32(0))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L8
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = int32(0)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	if v195 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L48
L50:
	;
	v198 = v194
	v199 = v195
	goto L53
L51:
	;
	goto L52
L52:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1928, 1))))
	if v220&int32(41) == int32(0) {
		goto L61
	} else {
		goto L62
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 112, 4))) = int32(0)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 104, 8))) = int64(4607182418800017408)
	v210 = v198 + int32(4)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	if v211 != 0 {
		v198 = v210
		v199 = v211
		goto L53
	} else {
		goto L55
	}
L54:
	;
	goto L52
L55:
	;
	goto L54
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4))) = int32(0)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 424, 4)))
	if v270 != 0 {
		goto L68
	} else {
		goto L69
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 104, 4))) = v259
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 624, 4)))
	m.T0[v262].(func(*base.Module, int32))(m, v257)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L8
	} else {
		goto L67
	}
L58:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 256, 4)))
	if v251 == int32(0) {
		goto L56
	} else {
		goto L66
	}
L59:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v244 = v242 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 256, 4))) = v244
	base.MemoryFill(m, v244, int32(0), int32(80))
	v257 = v242
	v259 = int32(1)
	goto L57
L60:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4058, 4)))
	v235 = v233 & int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5184, 4))) = int32(base.Ui32(v235) >> (uint(int32(3)) % 32))
	if v235 == int32(0) {
		goto L58
	} else {
		goto L65
	}
L61:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7540, 1))))
	if v225&int32(1) == int32(0) {
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5184, 4))) = int32(1)
	goto L59
L64:
	;
	goto L63
L65:
	;
	goto L59
L66:
	;
	v254 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 256, 4))) = v254
	v257 = v250
	v259 = v254
	goto L57
L67:
	;
	goto L56
L68:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 288, 4)))
	base.MemoryCopy(m, v271, v272, v270)
	goto L70
L69:
	;
	goto L70
L70:
	;
	return
}
func F__ZN5TABLE9use_indexEiP6BitmapILj64EE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v72 int64
	_ = v72
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v97 int32
	_ = v97
	var v102 int64
	_ = v102
	var v103 int64
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	v12 = m.G0
	if l1 == int32(-1) {
		v40 = int32(0)
		v41 = int64(0)
		v42 = int32(0)
	} else {
		v19 = v12 - int32(128) + int32(8)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v21 = int32(120)
		base.MemoryCopy(m, v19, v20, v21)
		v24 = l1 * v21
		base.MemoryCopy(m, v20, v20+v24, v21)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		base.MemoryCopy(m, v28+v24, v19, v21)
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
		v40 = v35
		v41 = int64(1)
		v42 = int32(1)
	}
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 644, 4)))
	if base.Ui32(v42) < base.Ui32(v44) {
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v51 = v42 * int32(120)
		v53 = v42
		v54 = v48
		v55 = v40
		v56 = v41
		v57 = base.I64_extend_i32_u(v42)
		v58 = v43
		for {
			v61 = v51 + v54
			v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
			if v62&int32(1) != 0 {
				v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				v68 = int64(1)
				v72 = base.I64_extend_i32_u(v53)
				if v57 != v72 {
					v77 = int32(120)
					base.MemoryCopy(m, v54+v53*v77, v61, v77)
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v84 = v83
					v85 = v82
				} else {
					v84 = v54
					v85 = v58
				}
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v53*int32(120))), 16, 4)))
				v93 = v53 + int32(1)
				v94 = v84
				v95 = v89 + v55
				v96 = (int64(0)-int64(base.Ui64(v66)>>(uint(v57)%64))&v68)&(v68<<(uint(v72)%64)) | v56
				v97 = v85
			} else {
				v93 = v53
				v94 = v54
				v95 = v55
				v96 = v56
				v97 = v58
			}
			v102 = v57 + int64(1)
			v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 644, 4))))
			if base.Ui64(v102) < base.Ui64(v103) {
				v51 = v51 + int32(120)
				v53 = v93
				v54 = v94
				v55 = v95
				v56 = v96
				v57 = v102
				v58 = v97
				continue
			} else {
				break
			}
			break
		}
		v108 = v93
		v110 = v95
		v111 = v96
	} else {
		v108 = v42
		v110 = v40
		v111 = v41
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v111
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 644, 4))) = v108
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 648, 4))) = v108
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 656, 4))) = v110
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 652, 4))) = v110
	return
}
func F__ZN5tpool13waitable_task4waitEv(m *base.Module, l0 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	v9 = l0 + v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v9
	v11 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))) = uint8(v11)
	F__ZNSt3__25mutex4lockEv(m, v9)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v15 + int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v19 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v6 + int32(16)
	return
L4:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L1
	} else {
		goto L13
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v15
	goto L4
L6:
	;
	goto L7
L7:
	;
	goto L8
L8:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, l0+int32(40), v6+int32(8))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v34 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v33 - v34
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))))
	if v37 != v34 {
		goto L3
	} else {
		goto L12
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v32 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	goto L4
L13:
	;
	goto L3
}
