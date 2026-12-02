package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13st_join_table12preread_initEv(m *base.Module, l0 int32) int32 {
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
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
	var v42 int32
	_ = v42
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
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
	var v96 int32
	_ = v96
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4)))
	if v5 != 0 {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 481, 1))))
		if v6&int32(8) != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 244, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 180, 4)))
			if v12 != 0 {
				v16 = v12 + int32(120)
			} else {
				v16 = v15
			}
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1472, 1))))
			if v17&int32(8) == int32(0) {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 368, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
				v42 = F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj(m, v40, v5, int32(96))
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					if v42 != 0 {
						v96 = int32(1)
						return v96
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 244, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 180, 4)))
						if v48 != 0 {
							v52 = v48 + int32(120)
						} else {
							v52 = v51
						}
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 40, 1))))
						if v53&int32(65) == int32(0) {
							v62 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
						} else {
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 212, 1))))
							if v58 != 0 {
								v62 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
							} else {
								v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 797, 1))))
								if v59 != int32(1) {
								} else {
									v62 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
								}
							}
						}
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v64 == int32(0) {
							v77 = int32(1)
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
							if v79 != v77 {
								v96 = int32(0)
								return v96
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
								v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
								mBase = m.M
								v89 = m.ExcPending
								if v89 != 0 {
									return int32(0)
								} else {
									if v88 != 0 {
										v96 = v77
									} else {
										v96 = int32(0)
									}
									return v96
								}
							}
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
							if v67 == int32(0) {
								v77 = int32(1)
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
								if v79 != v77 {
									v96 = int32(0)
									return v96
								} else {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
									v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										if v88 != 0 {
											v96 = v77
										} else {
											v96 = int32(0)
										}
										return v96
									}
								}
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4)))
								m.T0[v73].(func(*base.Module, int32, int32))(m, v67, v71)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									v77 = int32(1)
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
									if v79 != v77 {
										v96 = int32(0)
										return v96
									} else {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
										v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											return int32(0)
										} else {
											if v88 != 0 {
												v96 = v77
											} else {
												v96 = int32(0)
											}
											return v96
										}
									}
								}
							}
						}
					}
				}
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 184, 4)))
				if v22 != 0 {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 1))))
					v25 = v23
				} else {
					v25 = int32(0)
				}
				if v25&int32(1) != 0 {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 368, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
					v42 = F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj(m, v40, v5, int32(96))
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						if v42 != 0 {
							v96 = int32(1)
							return v96
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 244, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 180, 4)))
							if v48 != 0 {
								v52 = v48 + int32(120)
							} else {
								v52 = v51
							}
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 40, 1))))
							if v53&int32(65) == int32(0) {
								v62 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
							} else {
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 212, 1))))
								if v58 != 0 {
									v62 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
								} else {
									v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 797, 1))))
									if v59 != int32(1) {
									} else {
										v62 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
									}
								}
							}
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v64 == int32(0) {
								v77 = int32(1)
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
								if v79 != v77 {
									v96 = int32(0)
									return v96
								} else {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
									v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										if v88 != 0 {
											v96 = v77
										} else {
											v96 = int32(0)
										}
										return v96
									}
								}
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
								if v67 == int32(0) {
									v77 = int32(1)
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
									if v79 != v77 {
										v96 = int32(0)
										return v96
									} else {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
										v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											return int32(0)
										} else {
											if v88 != 0 {
												v96 = v77
											} else {
												v96 = int32(0)
											}
											return v96
										}
									}
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4)))
									m.T0[v73].(func(*base.Module, int32, int32))(m, v67, v71)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										v77 = int32(1)
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
										if v79 != v77 {
											v96 = int32(0)
											return v96
										} else {
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
											v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
											mBase = m.M
											v89 = m.ExcPending
											if v89 != 0 {
												return int32(0)
											} else {
												if v88 != 0 {
													v96 = v77
												} else {
													v96 = int32(0)
												}
												return v96
											}
										}
									}
								}
							}
						}
					}
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 244, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 180, 4)))
					if v29 != 0 {
						v33 = v29 + int32(120)
					} else {
						v33 = v32
					}
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 40, 1))))
					if v34 == int32(0) {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 244, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 180, 4)))
						if v48 != 0 {
							v52 = v48 + int32(120)
						} else {
							v52 = v51
						}
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 40, 1))))
						if v53&int32(65) == int32(0) {
							v62 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
						} else {
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 212, 1))))
							if v58 != 0 {
								v62 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
							} else {
								v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 797, 1))))
								if v59 != int32(1) {
								} else {
									v62 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
								}
							}
						}
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v64 == int32(0) {
							v77 = int32(1)
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
							if v79 != v77 {
								v96 = int32(0)
								return v96
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
								v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
								mBase = m.M
								v89 = m.ExcPending
								if v89 != 0 {
									return int32(0)
								} else {
									if v88 != 0 {
										v96 = v77
									} else {
										v96 = int32(0)
									}
									return v96
								}
							}
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
							if v67 == int32(0) {
								v77 = int32(1)
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
								if v79 != v77 {
									v96 = int32(0)
									return v96
								} else {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
									v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										if v88 != 0 {
											v96 = v77
										} else {
											v96 = int32(0)
										}
										return v96
									}
								}
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4)))
								m.T0[v73].(func(*base.Module, int32, int32))(m, v67, v71)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									v77 = int32(1)
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
									if v79 != v77 {
										v96 = int32(0)
										return v96
									} else {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
										v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											return int32(0)
										} else {
											if v88 != 0 {
												v96 = v77
											} else {
												v96 = int32(0)
											}
											return v96
										}
									}
								}
							}
						}
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 368, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
						v42 = F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj(m, v40, v5, int32(96))
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							if v42 != 0 {
								v96 = int32(1)
								return v96
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 244, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 180, 4)))
								if v48 != 0 {
									v52 = v48 + int32(120)
								} else {
									v52 = v51
								}
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 40, 1))))
								if v53&int32(65) == int32(0) {
									v62 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
								} else {
									v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 212, 1))))
									if v58 != 0 {
										v62 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
									} else {
										v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 797, 1))))
										if v59 != int32(1) {
										} else {
											v62 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v62)
										}
									}
								}
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								if v64 == int32(0) {
									v77 = int32(1)
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
									if v79 != v77 {
										v96 = int32(0)
										return v96
									} else {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
										v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											return int32(0)
										} else {
											if v88 != 0 {
												v96 = v77
											} else {
												v96 = int32(0)
											}
											return v96
										}
									}
								} else {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
									if v67 == int32(0) {
										v77 = int32(1)
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
										if v79 != v77 {
											v96 = int32(0)
											return v96
										} else {
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
											v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
											mBase = m.M
											v89 = m.ExcPending
											if v89 != 0 {
												return int32(0)
											} else {
												if v88 != 0 {
													v96 = v77
												} else {
													v96 = int32(0)
												}
												return v96
											}
										}
									} else {
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 4)))
										m.T0[v73].(func(*base.Module, int32, int32))(m, v67, v71)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											v77 = int32(1)
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 521, 1))))
											if v79 != v77 {
												v96 = int32(0)
												return v96
											} else {
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
												v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 368, 4)))
												v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 568, 4)))
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 760, 4)))
												v88 = F__Z12init_ftfuncsP3THDP13st_select_lexb(m, v83, v84, base.B2i32(v85 != int32(0)))
												mBase = m.M
												v89 = m.ExcPending
												if v89 != 0 {
													return int32(0)
												} else {
													if v88 != 0 {
														v96 = v77
													} else {
														v96 = int32(0)
													}
													return v96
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
			v9 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v9)
			v96 = int32(0)
			return v96
		}
	} else {
		v9 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v9)
		v96 = int32(0)
		return v96
	}
}
func F__ZN13st_join_table22calc_used_field_lengthEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v38 int64
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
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
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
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
	var v86 int32
	_ = v86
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
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	v3 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v14 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v90|v92 != 0 {
		goto L14
	} else {
		goto L15
	}
L2:
	;
	v86 = v12
	v88 = v3
	v89 = v3
	v90 = v3
	v91 = v3
	v92 = v3
	goto L1
L3:
	;
	goto L4
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
	v22 = v14
	v24 = v13 + int32(4)
	v25 = v3
	v26 = v3
	v27 = v3
	v28 = v3
	v29 = v3
	goto L5
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 100, 2))))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(base.Ui32(v32)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if int64(base.Ui64(v38)>>(uint(base.I64_extend_i32_u(v32))%64))&int64(1) == int64(0) {
		v74 = v25
		v75 = v26
		v76 = v27
		v77 = v28
		v78 = v29
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v86 = v82
	v88 = v74
	v89 = v75
	v90 = v76
	v91 = v77
	v92 = v78
	goto L1
L7:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v81 != 0 {
		v22 = v81
		v24 = v24 + int32(4)
		v25 = v74
		v26 = v75
		v27 = v76
		v28 = v77
		v29 = v78
		goto L5
	} else {
		goto L13
	}
L8:
	;
	v45 = int32(1)
	v46 = v25 + v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4)))
	v52 = (v47^int32(-1))&v45 + v29
	v57 = int32(base.Ui32(v47)>>(uint(int32(4))%32))&v45 + v28
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 152, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v22)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return
L10:
	;
	v62 = v60 + v26
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 240, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, v22)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if v65 != int32(16) {
		v74 = v46
		v75 = v62
		v76 = v27
		v77 = v57
		v78 = v52
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 144, 4)))
	v74 = v46
	v75 = v62
	v76 = v27 + base.B2i32(v69 != int32(0))
	v77 = v57
	v78 = v52
	goto L7
L13:
	;
	goto L6
L14:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 604, 4)))
	v103 = int32(base.Ui32(v97+int32(7))>>(uint(int32(3))%32)) + v89
	goto L16
L15:
	;
	v103 = v89
	goto L16
L16:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 484, 4)))
	v107 = v103 + base.B2i32(v104 != int32(0))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4)))
	if v108 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 396, 4)))
	v114 = v112 + v107
	v115 = v112
	v116 = v88 + int32(1)
	goto L19
L18:
	;
	v114 = v107
	v115 = int32(0)
	v116 = v88
	goto L19
L19:
	;
	if l1 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = v116
	return
L21:
	;
	if v91 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 208, 4)))
	if v127 == int32(0) {
		v133 = v114
		goto L20
	} else {
		goto L30
	}
L24:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 208, 4)))
	v120 = v114 + v119
	if base.Ui32(v120) < base.Ui32(v114) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v123 = v114
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = v123
	v133 = v123
	goto L20
L27:
	;
	v122 = int32(-1)
	goto L29
L28:
	;
	v122 = v120
	goto L29
L29:
	;
	v123 = v122
	goto L26
L30:
	;
	v130 = v127 + v115
	if base.Ui32(v114) < base.Ui32(v130) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v132 = v114
	goto L33
L32:
	;
	v132 = v130
	goto L33
L33:
	;
	v133 = v132
	goto L20
}
func F__ZN13st_join_table41keyuse_is_valid_for_access_in_chosen_planEP4JOINP8keyuse_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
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
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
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
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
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
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	v4 = int32(0)
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	v11 = v9 & v10
	if v11 != int64(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v133
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 668, 4)))
	if v14 == int32(0) {
		v133 = v4
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v24 = int32(1)
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 440, 8)))
	if v25&v27 != int64(0) {
		v133 = v24
		goto L1
	} else {
		goto L7
	}
L5:
	;
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 8)))
	if v11&(v17^int64(-1)) != int64(0) {
		v133 = v4
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	v31 = v25 & v9
	if v31 == int64(0) {
		v133 = v24
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v36 = int32(-4)
	v39 = int32(0)
	goto L9
L9:
	;
	v45 = v36 + int32(4)
	if int64(base.Ui64(v31)>>(uint(base.I64_extend_i32_u(v39))%64))&int64(1) == int64(0) {
		v36 = v45
		v39 = v39 + int32(1)
		goto L9
	} else {
		goto L11
	}
L10:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v45)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 668, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 108, 4)))
	if v58 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L10
L12:
	;
	return int32(1)
L13:
	;
	goto L14
L14:
	;
	v63 = int32(1)
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 48, 1))))
	if v64 != v63 {
		v133 = v63
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 50, 1))))
	if v67 != int32(1) {
		v133 = v63
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 84, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 136, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 368, 4)))
	if v73 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	goto L19
L19:
	;
	v78 = int32(0)
	v80 = v78
	v81 = v78
	goto L20
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 396, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v88)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v133 = int32(0)
	goto L1
L22:
	;
	v127 = v81 + int32(1)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 368, 4)))
	if base.Ui32(v127) < base.Ui32(v128) {
		v80 = v80 + int32(4)
		v81 = v127
		goto L20
	} else {
		goto L31
	}
L23:
	;
	return int32(0)
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 112, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v91)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	if v97 != 0 {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 500, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v80)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 396, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32) int32)(m, v101)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 152, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 396, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v107)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 152, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 144, 4)))
	v115 = m.T0[v114].(func(*base.Module, int32, int32) int32)(m, v106, v112)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	if v115 == int32(0) {
		goto L22
	} else {
		goto L30
	}
L30:
	;
	return int32(1)
L31:
	;
	goto L21
}
func F__ZN13st_select_lex10init_queryEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v3 int32
	_ = v3
	var v6 int64
	_ = v6
	var v14 int32
	_ = v14
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v82 int32
	_ = v82
	v2, v2__h = 0x0, 0x0
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v3
	v6 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v3
	v14 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = l0 + int32(324)
	v30 = l0 + int32(232)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = l0 + int32(304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = l0 + int32(280)
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))))
	v41 = v39 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))) = uint8(v41)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = l0 + int32(360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = l0 + int32(384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = l0 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 8))) = v6
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v6
	base.Simd_p_v128_store(m, l0, int32(104), v2, v2__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = l0 + int32(184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4))) = v3
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v82&int32(-33554432) | int32(57344)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(4229)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 630, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 8))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 621, 8))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8))) = v6
	base.Simd_p_v128_store(m, l0, int32(528), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(512), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(560), v2, v2__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4))) = l0 + int32(680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 700, 4))) = l0 + int32(696)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4))) = v14
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 1))) = uint8(v3)
	base.Simd_p_v128_store(m, l0, int32(592), v2, v2__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v3
	base.Simd_p_v128_store(m, l0, int32(144), v2, v2__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = v3
	return
}
func F__ZN13st_select_lex11print_orderEP6StringP8st_order15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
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
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	if l1 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(48)
	return
L2:
	;
	v13 = l1
	goto L3
L3:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 29, 1))))
	if v17 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L1
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	if v49 == int32(2) {
		goto L18
	} else {
		goto L19
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v20
	v23 = v8 + int32(16)
	v28 = F_my_snprintf(m, v23, int32(20), int32(8697972), v8)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 256, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L9
	} else {
		goto L12
	}
L9:
	;
	return
L10:
	;
	v30 = F__ZN6String6appendEPKcm(m, l0, v23, v28)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	goto L5
L12:
	;
	if v36 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v40 = F__ZN6String6appendEPKcm(m, l0, int32(8909918), int32(2))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 296, 4)))
	m.T0[v45].(func(*base.Module, int32, int32, int32))(m, v43, l0, l2)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L9
	} else {
		goto L17
	}
L16:
	;
	goto L5
L17:
	;
	goto L5
L18:
	;
	v54 = F__ZN6String6appendEPKcm(m, l0, int32(8698309), int32(5))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L9
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v56 == int32(0) {
		goto L1
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	v59 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v59)
	v64 = F__ZN6String6appendEPKcm(m, l0, v8+int32(16), int32(1))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L9
	} else {
		goto L23
	}
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v66 != 0 {
		v13 = v66
		goto L3
	} else {
		goto L24
	}
L24:
	;
	goto L4
}
func F__ZN13st_select_lex14add_window_defEP3THDP25st_mysql_const_lex_stringS3_10SQL_I_ListI8st_orderES6_P12Window_frame(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	v12 = m.G0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v15 = F_alloc_root(m, v13, int32(12))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		m.ExcPending = 0
		m.G0 = v12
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
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v25
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
			if v25 != 0 {
				v32 = v29
			} else {
				v32 = v15 + int32(4)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v32
		} else {
		}
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v37 = F_alloc_root(m, v35, int32(12))
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			m.ExcPending = 0
			m.G0 = v12
			F__ZSt9terminatev(m)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v45 = int32(1)
			if v37 == int32(0) {
				v149 = v45
				return v149
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v48
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = v50
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
				if v48 != 0 {
					v55 = v52
				} else {
					v55 = v37 + int32(4)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = v55
				if v15 == int32(0) {
					v149 = v45
					return v149
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v61 = F_alloc_root(m, v59, int32(44))
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v61 != 0 {
							v69 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4))) = v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4))) = l6
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4))) = v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4))) = v37
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4))) = v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))) = v15
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4))) = l3
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))) = uint8(v69)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16825544)
						} else {
						}
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v84
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v86
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v88
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4))) = v90
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
						if v84 != 0 {
							v95 = v92
						} else {
							v95 = l0 + int32(336)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = v95
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
						if v88 != 0 {
							v100 = v97
						} else {
							v100 = l0 + int32(400)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v100
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
						if v102 != int32(2) {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v105 + (v106 + v107)
						} else {
						}
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4))) = v111
						v113 = m.G1
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(372))), 0, 4)))
						v118 = F_thd_alloc(m, v116, int32(8))
						mBase = m.M
						v119 = m.ExcPending
						if v119 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v125 = m.ExcPending
							if v125 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v118 == int32(0) {
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = int32(0)
								return int32(1)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v61
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(18584248)
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = v118
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4)))
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4))) = v139
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v141 + int32(1)
								v149 = int32(0)
								return v149
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN13st_select_lex15print_item_listEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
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
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	goto L1
L1:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v19 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	m.G0 = v11 + int32(16)
	return
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.B2i32(v13 == v14+int32(120)) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if v22 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	goto L6
L6:
	;
	if v22 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L7:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	if v58 == int32(0) {
		goto L2
	} else {
		goto L24
	}
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 296, 4)))
	m.T0[v54].(func(*base.Module, int32, int32, int32))(m, v19, l2, l3)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L18
	} else {
		goto L23
	}
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4)))
	if v35 == int32(0) {
		goto L8
	} else {
		goto L13
	}
L10:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1408, 4)))
	if v27 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 1))))
	if v30&int32(8) == int32(0) {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 1))))
	if v38&int32(8) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 296, 4)))
	m.T0[v50].(func(*base.Module, int32, int32, int32))(m, v19, l2, l3)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L18
	} else {
		goto L22
	}
L15:
	;
	v45 = F__Z17check_column_nameRK11Lex_cstring(m, v19+int32(52))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	F__ZN4Item17print_item_w_nameEP6String15enum_query_type(m, v19, l2, l3)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L18
	} else {
		goto L21
	}
L18:
	;
	return
L19:
	;
	if v45 != 0 {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	goto L7
L22:
	;
	goto L7
L23:
	;
	goto L7
L24:
	;
	v62 = v58
	v65 = v57
	goto L25
L25:
	;
	v69 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))) = uint8(v69)
	v74 = F__ZN6String6appendEPKcm(m, l2, v11+int32(15), int32(1))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L18
	} else {
		goto L27
	}
L26:
	;
	goto L2
L27:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v76 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if v108 != 0 {
		v62 = v108
		v65 = v107
		goto L25
	} else {
		goto L45
	}
L29:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 68, 1))))
	if v92&int32(8) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L30:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 296, 4)))
	m.T0[v89].(func(*base.Module, int32, int32, int32))(m, v62, l2, l3)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L18
	} else {
		goto L36
	}
L31:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 52, 4)))
	if v87 != 0 {
		goto L29
	} else {
		goto L35
	}
L32:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1408, 4)))
	if v79 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 68, 1))))
	if v82&int32(8) == int32(0) {
		goto L30
	} else {
		goto L34
	}
L34:
	;
	goto L31
L35:
	;
	goto L30
L36:
	;
	goto L28
L37:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 296, 4)))
	m.T0[v104].(func(*base.Module, int32, int32, int32))(m, v62, l2, l3)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L18
	} else {
		goto L44
	}
L38:
	;
	v99 = F__Z17check_column_nameRK11Lex_cstring(m, v62+int32(52))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L18
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	F__ZN4Item17print_item_w_nameEP6String15enum_query_type(m, v62, l2, l3)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L18
	} else {
		goto L43
	}
L41:
	;
	if v99 != 0 {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	goto L28
L44:
	;
	goto L28
L45:
	;
	goto L26
L46:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	if v129 == int32(0) {
		goto L2
	} else {
		goto L55
	}
L47:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 296, 4)))
	m.T0[v125].(func(*base.Module, int32, int32, int32))(m, v19, l2, l3)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L18
	} else {
		goto L54
	}
L48:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4)))
	if v119 == int32(0) {
		goto L47
	} else {
		goto L52
	}
L49:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1408, 4)))
	if v111 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 1))))
	if v114&int32(8) == int32(0) {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	goto L48
L52:
	;
	F__ZN4Item17print_item_w_nameEP6String15enum_query_type(m, v19, l2, l3)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L18
	} else {
		goto L53
	}
L53:
	;
	goto L46
L54:
	;
	goto L46
L55:
	;
	v133 = v129
	v136 = v128
	goto L56
L56:
	;
	v140 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))) = uint8(v140)
	v145 = F__ZN6String6appendEPKcm(m, l2, v11+int32(15), int32(1))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L18
	} else {
		goto L58
	}
L57:
	;
	goto L2
L58:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v147 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	if v168 != 0 {
		v133 = v168
		v136 = v167
		goto L56
	} else {
		goto L68
	}
L60:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 296, 4)))
	m.T0[v164].(func(*base.Module, int32, int32, int32))(m, v133, l2, l3)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L18
	} else {
		goto L67
	}
L61:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 52, 4)))
	if v158 == int32(0) {
		goto L60
	} else {
		goto L65
	}
L62:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1408, 4)))
	if v150 == int32(0) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 1))))
	if v153&int32(8) == int32(0) {
		goto L60
	} else {
		goto L64
	}
L64:
	;
	goto L61
L65:
	;
	F__ZN4Item17print_item_w_nameEP6String15enum_query_type(m, v133, l2, l3)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L18
	} else {
		goto L66
	}
L66:
	;
	goto L59
L67:
	;
	goto L59
L68:
	;
	goto L57
}
func F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(8))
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
		if v8 == int32(0) {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v21
			return base.B2i32(v8 == v21)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(18584248)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v8
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v34 + int32(1)
			return base.B2i32(v8 == int32(0))
		}
	}
}
func F__ZN13st_select_lex16init_nested_joinEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(1400))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = int32(0)
			base.MemoryFill(m, v7, v11, int32(1400))
			v15 = v7 + int32(1304)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 600, 4))) = v15
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 604, 4))) = v17
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4))) = int32(13)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4))) = int32(8874914)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 608, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v15
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v7
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1308, 4))) = v15
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1304, 4))) = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1312, 4))) = v11
		} else {
		}
		return base.B2i32(v7 == int32(0))
	}
}
func F__ZN13st_select_lex16save_leaf_tablesEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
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
	var v141 int32
	_ = v141
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(16780264)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v16 == int32(5) {
		v42 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v44 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v20 == int32(3) {
		v42 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v23 == v24 {
		v42 = v3
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = v12 + int32(12)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v36
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v38
	goto L5
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v42 = v40
	goto L1
L6:
	;
	m.G0 = v12 + int32(32)
	return v141
L7:
	;
	v47 = v44
	v53 = v43
	goto L10
L8:
	;
	goto L9
L9:
	;
	v122 = int32(0)
	if v42 == v122 {
		v141 = v122
		goto L6
	} else {
		goto L37
	}
L10:
	;
	goto L12
L11:
	;
	goto L9
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v56 = F_alloc_root(m, v54, int32(8))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v56 == int32(0) {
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
	v65 = m.ExcPending
	if v65 != 0 {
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
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(0)
	v141 = int32(1)
	goto L6
L19:
	;
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(18584248)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v56
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4))) = v78
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v80 + int32(1)
	v85 = v47 + int32(100)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 96, 4)))
	if v89 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v90 = v85
	goto L23
L22:
	;
	v90 = v86 + int32(460)
	goto L23
L23:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 296, 4))) = v91
	if v89 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 288, 8))) = v97
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v99 != 0 {
		goto L30
	} else {
		goto L31
	}
L25:
	;
	v94 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))))
	v97 = int64(1) << (uint(v94) % 64)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 440, 8)))
	v97 = v96
	goto L24
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 300, 4))) = v109
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	if v112 != 0 {
		v47 = v112
		v53 = v111
		goto L10
	} else {
		goto L36
	}
L29:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 484, 4)))
	v109 = v108
	goto L28
L30:
	;
	v100 = int32(0)
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 416, 1))))
	if v101&int32(4) != 0 {
		v109 = v100
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	if v86 != 0 {
		goto L29
	} else {
		goto L35
	}
L33:
	;
	if v86 == int32(0) {
		v109 = v100
		goto L28
	} else {
		goto L34
	}
L34:
	;
	goto L29
L35:
	;
	v109 = int32(0)
	goto L28
L36:
	;
	goto L11
L37:
	;
	v126 = v12 + int32(12)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v131
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v133
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v135
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v137
	goto L38
L38:
	;
	v141 = v122
	goto L6
}
func F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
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
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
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
	var v194 int32
	_ = v194
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307, v307__h uint64
	_, _ = v307, v307__h
	var v310 int32
	_ = v310
	var v311, v311__h uint64
	_, _ = v311, v311__h
	var v314 int32
	_ = v314
	var v315, v315__h uint64
	_, _ = v315, v315__h
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v381, v381__h uint64
	_, _ = v381, v381__h
	var v383, v383__h uint64
	_, _ = v383, v383__h
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v469 int32
	_ = v469
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v501 int32
	_ = v501
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v698 int32
	_ = v698
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v790 int32
	_ = v790
	var v813 int32
	_ = v813
	var v824 int32
	_ = v824
	var v825 int64
	_ = v825
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v878 int32
	_ = v878
	v4 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(80)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	if v26 != int32(3) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4)))
	if v39 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	if int32(1) < v26 {
		v38 = int32(0)
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4162, 1))))
	v38 = base.B2i32(v33&int32(2) == int32(0))
	goto L1
L5:
	;
	goto L4
L6:
	;
	m.G0 = v23 + int32(80)
	return v878
L7:
	;
	v115 = v23 + int32(52)
	v116 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4))) = int32(16780264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = l1
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v122 == int32(5) {
		v145 = v116
		goto L28
	} else {
		goto L29
	}
L8:
	;
	if l2 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v878 = int32(0)
	goto L6
L10:
	;
	goto L11
L11:
	;
	v46 = l2
	v47 = v4
	goto L12
L12:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 148, 4)))
	if v63 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if v91 != 0 {
		goto L7
	} else {
		goto L26
	}
L14:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v92 != 0 {
		v46 = v92
		v47 = v91
		goto L12
	} else {
		goto L25
	}
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1192, 4)))
	if v73 == int32(0) {
		v91 = v47
		goto L14
	} else {
		goto L18
	}
L16:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 776, 4)))
	if v67 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v71 = v47 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 4))) = v71
	v91 = v71
	goto L14
L18:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 481, 1))))
	if v76 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1200, 1))))
	if v77&int32(1) != 0 {
		v91 = v47
		goto L14
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = v80
	F_my_error(m, int32(4124), int32(0), v23+int32(48))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L21
L23:
	;
	return int32(0)
L24:
	;
	v878 = int32(-1)
	goto L6
L25:
	;
	goto L13
L26:
	;
	v878 = int32(0)
	goto L6
L27:
	;
	goto L33
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4))) = v145
	goto L27
L29:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
	if v126 == int32(3) {
		v145 = v116
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4)))
	if v129 == v130 {
		v145 = v116
		goto L28
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4))) = v129
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v133
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4))) = v135
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v137
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v141
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v145 = v143
	goto L28
L32:
	;
	if v229 != 0 {
		goto L231
	} else {
		goto L232
	}
L33:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4)))
	goto L36
L35:
	;
	v824 = int32(m.ExcTag)
	v825 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	if v830 != 0 {
		goto L228
	} else {
		goto L229
	}
L36:
	;
	v150 = int32(0)
	if v149 == v150 {
		v194 = v150
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	switch v207 {
	case 0:
		goto L48
	case 1, 6:
		goto L47
	case 2, 3, 4, 5:
		v221 = v150
		v222 = v4
		goto L46
	default:
		goto L49
	}
L38:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1412, 4)))
	v159 = v149
	v164 = v155
	goto L39
L39:
	;
	if v164 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v194 = int32(0)
	goto L37
L41:
	;
	goto L40
L42:
	;
	if v159 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 1192, 4)))
	if v180 != 0 {
		v194 = v164
		goto L37
	} else {
		goto L44
	}
L44:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 1412, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 8, 4)))
	goto L45
L45:
	;
	v159 = v184
	v164 = v182
	goto L39
L46:
	;
	v224 = v194 + int32(1192)
	v229 = l2
	goto L52
L47:
	;
	v221 = v150
	v222 = int32(1)
	goto L46
L48:
	;
	v216 = int32(1)
	v221 = v216
	v222 = v216
	goto L46
L49:
	;
	v209 = v207 - int32(41)
	if base.Ui32(int32(31)) < base.Ui32(v209) {
		v221 = v150
		v222 = v4
		goto L46
	} else {
		goto L50
	}
L50:
	;
	if int32(1)<<(uint(v209)%32)&int32(-1073741823) != 0 {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v221 = v150
	v222 = v4
	goto L46
L52:
	;
	if v229 == int32(0) {
		goto L32
	} else {
		goto L54
	}
L54:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 148, 4)))
	if v249 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v229 = v813
	goto L52
L56:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 481, 1))))
	if v252&int32(1) != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 776, 4)))
	if v256 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v260 = v229 + int32(1192)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1180, 4)))
	if v261 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 148, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 660, 4)))
	if v515 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L60:
	;
	if v194 != 0 {
		goto L72
	} else {
		goto L73
	}
L61:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	if v298 != 0 {
		v305 = v298
		goto L60
	} else {
		goto L71
	}
L62:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	v305 = v297
	goto L60
L63:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 660, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 224, 4)))
	if v265 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1196, 4)))
	if v268 == int32(0) {
		goto L61
	} else {
		goto L65
	}
L65:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v271
	F_my_error(m, int32(4142), int32(0), v23+int32(32))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L35
	} else {
		goto L66
	}
L66:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	if v282 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v878 = int32(-1)
	goto L6
L68:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4))) = v284
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4))) = v286
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 12, 4))) = v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4))) = v290
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4))) = v292
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 24, 4))) = v294
	goto L70
L69:
	;
	goto L70
L70:
	;
	goto L67
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1224, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1220, 4))) = int32(8777238)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1192, 4))) = int32(6)
	goto L59
L72:
	;
	if v305 != 0 {
		goto L59
	} else {
		goto L75
	}
L73:
	;
	v323 = v305
	goto L74
L74:
	;
	if v323|(v221^int32(1)) != 0 {
		goto L59
	} else {
		goto L76
	}
L75:
	;
	v306 = int32(32)
	v310 = int32(16)
	v314 = int32(0)
	base.Simd_p_fx38(m, v224, v260)
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 1200, 1))))
	v320 = v318 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 1200, 1))) = uint8(v320)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	v323 = v322
	goto L74
L76:
	;
	v325 = m.G0
	v327 = v325 - int32(48)
	m.G0 = v327
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 12, 4))) = int32(1)
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 1))))
	if v329 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v338 = int32(8)
	goto L79
L78:
	;
	v338 = int32(0)
	goto L79
L79:
	;
	v339 = v333&int32(245) | v338
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 1))) = uint8(v339)
	switch v329 {
	case 0, 6:
		goto L83
	default:
		goto L84
	}
L80:
	;
	m.G0 = v327 + int32(48)
	if v501 != 0 {
		goto L32
	} else {
		goto L126
	}
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 20, 8))) = int64(1)
	v501 = int32(0)
	goto L80
L82:
	;
	v476 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 68, 2))))
	v481 = v476&int32(65534) | base.B2i32(v469 != int32(0))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 68, 2))) = uint16(v481)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 4))) = v368
	goto L81
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 4))) = int32(0)
	goto L81
L84:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2564, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2568, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2524, 4)))
	v345 = v327 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 32, 4))) = int32(-2)
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 4, 4)))
	m.T0[v349].(func(*base.Module, int32, int32, int32))(m, v343, v345, v341)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L35
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 24, 4))) = v342
	goto L86
L86:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v355 = F_alloc_root(m, v353, int32(120))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v355 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	m.ExcPending = 0
	m.G0 = v327
	F__ZSt9terminatev(m)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L35
	} else {
		goto L90
	}
L89:
	;
	goto L87
L90:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 4))) = int32(0)
	v501 = int32(1)
	goto L80
L92:
	;
	goto L93
L93:
	;
	v368 = F__ZN4ItemC2EP3THD(m, v355, l1)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 12, 4))) = int32(18519836)
	v373 = int32(6)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 8, 2))) = uint16(v373)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4))) = int32(16287744)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 80, 4))) = int32(16288620)
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 32, 4)))
	v381, v381__h = base.Simd_p_v128_load_rng(m, v345, int32(16), int32(0), int32(32))
	v383, v383__h = base.Simd_p_v128_load_nc(m, v345, int32(0))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4, 4))) = int32(26)
	base.Simd_p_v128_store(m, v368, int32(84), v383, v383__h)
	base.Simd_p_v128_store(m, v368, int32(100), v381, v381__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 116, 4))) = v379
	goto L94
L94:
	;
	v392 = v368 + int32(84)
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 84, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 88, 4)))
	if v393|v394 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v400 = int32(1)
	goto L99
L98:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 92, 4)))
	v400 = base.B2i32(v397 != int32(0))
	goto L99
L99:
	;
	v403 = v327 + int32(44)
	v404 = int32(0)
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 32, 4)))
	if v407 == int32(2) {
		v469 = v404
		goto L101
	} else {
		goto L102
	}
L100:
	;
	goto L82
L101:
	;
	goto L100
L102:
	;
	if v400 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v461
	v469 = int32(1)
	goto L101
L104:
	;
	goto L107
L105:
	;
	goto L106
L106:
	;
	goto L125
L107:
	;
	v414 = int32(2)
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 4, 4)))
	if v415 == int32(0) {
		v461 = v414
		goto L103
	} else {
		goto L110
	}
L109:
	;
	v422 = int32(2)
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 28, 1))))
	if v423 != 0 {
		v461 = v422
		goto L103
	} else {
		goto L112
	}
L110:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 8, 4)))
	if v418 == int32(0) {
		v461 = v414
		goto L103
	} else {
		goto L111
	}
L111:
	;
	goto L109
L112:
	;
	goto L113
L113:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 4, 4)))
	if v428 == int32(0) {
		v469 = v404
		goto L101
	} else {
		goto L114
	}
L114:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 8, 4)))
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428+int32(18548351))), 0, 1))))
	if base.Ui32(v431) <= base.Ui32(v434) {
		v469 = v404
		goto L101
	} else {
		goto L115
	}
L115:
	;
	if v428 != int32(2) {
		v461 = v422
		goto L103
	} else {
		goto L116
	}
L116:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	if v438&int32(3) != 0 {
		v461 = v422
		goto L103
	} else {
		goto L117
	}
L117:
	;
	v442 = base.I32_rem_u_s(v438, int32(100))
	if v442 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v446 = base.I32_rem_u_s(v438, int32(400))
	if v431 != int32(29) {
		v461 = v422
		goto L103
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	if v431 != int32(29) {
		v461 = v422
		goto L103
	} else {
		goto L124
	}
L121:
	;
	if v438 == int32(0) {
		v461 = v422
		goto L103
	} else {
		goto L122
	}
L122:
	;
	if v446 != 0 {
		v461 = v422
		goto L103
	} else {
		goto L123
	}
L123:
	;
	v469 = v404
	goto L101
L124:
	;
	v469 = v404
	goto L101
L125:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
	v461 = v457 | int32(8)
	goto L103
L126:
	;
	goto L59
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1224, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1220, 4))) = int32(8777238)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1192, 4))) = int32(6)
	goto L55
L128:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	if v528 != 0 {
		goto L136
	} else {
		goto L137
	}
L129:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 224, 4)))
	if v518 == int32(0) {
		goto L128
	} else {
		goto L130
	}
L130:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1180, 4)))
	if v521 != 0 {
		goto L128
	} else {
		goto L131
	}
L131:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1196, 4)))
	if v522 != 0 {
		goto L128
	} else {
		goto L132
	}
L132:
	;
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1200, 1))))
	if v523&int32(8) == int32(0) {
		goto L127
	} else {
		goto L133
	}
L133:
	;
	goto L128
L134:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 148, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1236, 4))) = v634 + int32(780)
	v638 = F__ZL20period_get_conditionP3THDP10TABLE_LISTP13st_select_lexP19vers_select_conds_tb(m, l1, v229, l0, v260, v631)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L35
	} else {
		goto L170
	}
L135:
	;
	if v38 == int32(0) {
		goto L55
	} else {
		goto L169
	}
L136:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1196, 4)))
	if v529 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	goto L138
L138:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 776, 4)))
	v627 = base.B2i32(v624 == int32(1))
	goto L135
L139:
	;
	if v528 == int32(6) {
		goto L55
	} else {
		goto L148
	}
L140:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 556, 4)))
	if v532 < int32(7) {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1200, 1))))
	if v535&int32(2) != 0 {
		goto L139
	} else {
		goto L142
	}
L142:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v538
	F_my_error(m, int32(1099), int32(0), v23+int32(16))
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L35
	} else {
		goto L143
	}
L143:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	if v549 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	v878 = int32(-1)
	goto L6
L145:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 8, 4))) = v551
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 4, 4))) = v553
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 12, 4))) = v555
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 20, 4))) = v557
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 16, 4))) = v559
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 24, 4))) = v561
	goto L147
L146:
	;
	goto L147
L147:
	;
	goto L144
L148:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 776, 4)))
	v569 = base.B2i32(v567 == int32(1))
	if v528 == int32(5) {
		v627 = v569
		goto L135
	} else {
		goto L149
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4))) = int32(15)
	v576 = F__ZN18Vers_history_point10check_unitEP3THDP19vers_select_conds_t(m, v229+int32(1204), l1, v260)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L35
	} else {
		goto L150
	}
L150:
	;
	if v576 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v583 = int32(1)
	goto L153
L152:
	;
	v581 = F__ZN18Vers_history_point10check_unitEP3THDP19vers_select_conds_t(m, v229+int32(1212), l1, v260)
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L35
	} else {
		goto L154
	}
L153:
	;
	if v583 != 0 {
		goto L32
	} else {
		goto L155
	}
L154:
	;
	v583 = v581
	goto L153
L155:
	;
	if v567 != int32(1) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1200, 1))))
	if v616&int32(4) == int32(0) {
		v627 = v569
		goto L135
	} else {
		goto L167
	}
L157:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1204, 4)))
	if v586 != int32(2) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1212, 4)))
	if v589 != int32(2) {
		goto L156
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v592
	F_my_error(m, int32(4111), int32(0), v23)
	mBase = m.M
	v597 = m.ExcPending
	if v597 != 0 {
		goto L35
	} else {
		goto L162
	}
L161:
	;
	goto L160
L162:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	if v601 != 0 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	v878 = int32(-1)
	goto L6
L164:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 8, 4))) = v603
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 4, 4))) = v605
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 12, 4))) = v607
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 20, 4))) = v609
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 16, 4))) = v611
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 24, 4))) = v613
	goto L166
L165:
	;
	goto L166
L166:
	;
	goto L163
L167:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 12, 4)))
	if v622 != 0 {
		v631 = v569
		goto L134
	} else {
		goto L168
	}
L168:
	;
	goto L55
L169:
	;
	v631 = v627
	goto L134
L170:
	;
	if v222 != 0 {
		goto L173
	} else {
		goto L174
	}
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 56, 4))) = v790
	goto L127
L172:
	;
	if v645 == int32(0) {
		goto L223
	} else {
		goto L224
	}
L173:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 56, 4)))
	if v640 == int32(0) {
		v790 = v638
		goto L171
	} else {
		goto L176
	}
L174:
	;
	goto L175
L175:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v653 != 0 {
		goto L185
	} else {
		goto L186
	}
L176:
	;
	goto L177
L177:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v645 = F_alloc_root(m, v643, int32(176))
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L35
	} else {
		goto L181
	}
L180:
	;
	goto L172
L181:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L182:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 348, 4)))
	if v724 == int32(0) {
		v755 = v638
		goto L209
	} else {
		goto L210
	}
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v718
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 772, 4))) = v718
	goto L182
L184:
	;
	if v659 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L185:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 772, 4)))
	if v654 == int32(0) {
		v718 = v638
		goto L183
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v667 == int32(0) {
		v698 = v638
		goto L194
	} else {
		goto L195
	}
L188:
	;
	goto L189
L189:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v659 = F_alloc_root(m, v657, int32(176))
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L35
	} else {
		goto L193
	}
L192:
	;
	goto L184
L193:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v698
	goto L182
L195:
	;
	goto L196
L196:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v672 = F_alloc_root(m, v670, int32(176))
	mBase = m.M
	v673 = m.ExcPending
	if v673 != 0 {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	if v672 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L198:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L35
	} else {
		goto L200
	}
L199:
	;
	goto L197
L200:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L201:
	;
	v698 = int32(0)
	goto L194
L202:
	;
	goto L203
L203:
	;
	v683 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v672, l1, v667, v638)
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L35
	} else {
		goto L204
	}
L204:
	;
	v685 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 168, 4))) = v685
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 156, 4))) = v685
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 164, 4))) = v683 + int32(160)
	v698 = v683
	goto L194
L205:
	;
	v718 = int32(0)
	goto L183
L206:
	;
	goto L207
L207:
	;
	v703 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v659, l1, v654, v638)
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L35
	} else {
		goto L208
	}
L208:
	;
	v705 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 168, 4))) = v705
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 156, 4))) = v705
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 164, 4))) = v703 + int32(160)
	v718 = v703
	goto L183
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 348, 4))) = v755
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v758 == int32(0) {
		goto L127
	} else {
		goto L220
	}
L210:
	;
	goto L211
L211:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v729 = F_alloc_root(m, v727, int32(176))
	mBase = m.M
	v730 = m.ExcPending
	if v730 != 0 {
		goto L213
	} else {
		goto L214
	}
L212:
	;
	if v729 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L213:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v736 = m.ExcPending
	if v736 != 0 {
		goto L35
	} else {
		goto L215
	}
L214:
	;
	goto L212
L215:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L216:
	;
	v755 = int32(0)
	goto L209
L217:
	;
	goto L218
L218:
	;
	v740 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v729, l1, v724, v638)
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L35
	} else {
		goto L219
	}
L219:
	;
	v742 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 168, 4))) = v742
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 156, 4))) = v742
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 164, 4))) = v740 + int32(160)
	v755 = v740
	goto L209
L220:
	;
	v761 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1200, 1))))
	v762 = int32(6)
	if v761&v762 != v762 {
		goto L127
	} else {
		goto L221
	}
L221:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 0, 4)))
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 392, 4)))
	v768 = m.T0[v767].(func(*base.Module, int32, int32) int32)(m, v758, l1)
	mBase = m.M
	v769 = m.ExcPending
	if v769 != 0 {
		goto L35
	} else {
		goto L222
	}
L222:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v768
	goto L127
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 56, 4))) = int32(0)
	goto L127
L224:
	;
	goto L225
L225:
	;
	v775 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v645, l1, v640, v638)
	mBase = m.M
	v776 = m.ExcPending
	if v776 != 0 {
		goto L35
	} else {
		goto L226
	}
L226:
	;
	v777 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 168, 4))) = v777
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 156, 4))) = v777
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 164, 4))) = v775 + int32(160)
	v790 = v775
	goto L171
L227:
	;
	{
		m.ExcTag = uint32(v824)
		m.ExcVals[0] = uint64(v825)
		m.ExcPending = 1
	}
	goto L23
L228:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 8, 4))) = v832
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 4, 4))) = v834
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 12, 4))) = v836
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 20, 4))) = v838
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 16, 4))) = v840
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 24, 4))) = v842
	goto L230
L229:
	;
	goto L230
L230:
	;
	goto L227
L231:
	;
	v858 = int32(-1)
	goto L233
L232:
	;
	v858 = int32(0)
	goto L233
L233:
	;
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	if v861 != 0 {
		goto L235
	} else {
		goto L236
	}
L234:
	;
	v878 = v858
	goto L6
L235:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 8, 4))) = v863
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 4, 4))) = v865
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 12, 4))) = v867
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 20, 4))) = v869
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 16, 4))) = v871
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 24, 4))) = v873
	goto L237
L236:
	;
	goto L237
L237:
	;
	goto L234
}
func F__ZN13st_select_lex18mark_const_derivedEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v53 int64
	_ = v53
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1412, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 368, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4160, 1))))
	if v13 != 0 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	if v9 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L5:
	;
	goto L4
L6:
	;
	if l1 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v70 != 0 {
		goto L26
	} else {
		goto L27
	}
L8:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1420, 4)))
	if v16 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1372, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	switch v45 - int32(2) {
	case 0:
		goto L20
	case 1:
		goto L7
	default:
		goto L19
	}
L10:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 1))))
	if v19 != int32(1) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 140, 4)))
	v27 = v8 + int32(12)
	goto L12
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v33 = base.B2i32(v32 == v24)
	if v33 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v32 == v24 {
		goto L7
	} else {
		goto L18
	}
L14:
	;
	if l0 != v32 {
		v27 = v32
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	goto L16
L18:
	;
	goto L9
L19:
	;
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8)))
	if base.Ui64(v53) <= base.Ui64(int64(-3)) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8)))
	if base.Ui64(v48) < base.Ui64(int64(2)) {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8))) = int64(1)
	goto L7
L22:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8))) = v53 + int64(1)
	goto L7
L23:
	;
	goto L24
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8))) = int64(-1)
	goto L7
L25:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 481, 1))))
	if v77&int32(4) != 0 {
		goto L1
	} else {
		goto L31
	}
L26:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v71-int32(1)) {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 152, 4)))
	if v76 != 0 {
		goto L1
	} else {
		goto L30
	}
L29:
	;
	goto L1
L30:
	;
	goto L25
L31:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v80 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 934, 1))))
	if v81 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v82 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 662, 1))) = uint8(v82)
	goto L1
L35:
	;
	goto L34
}
