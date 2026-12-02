package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Sp_handler15sp_find_routineEP3THDPK23Database_qualified_nameb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m, v13, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 != 0 {
				v19 = F__ZNK10Sp_handler25sp_clone_and_link_routineEP3THDPK23Database_qualified_nameP7sp_head(m, l0, l1, l2, v17)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v34 = v19
					m.G0 = v9 + int32(16)
					return v34
				}
			} else {
				if l3 != 0 {
					v34 = int32(0)
					m.G0 = v9 + int32(16)
					return v34
				} else {
					v24 = F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head(m, l0, l1, l2, v9+int32(12))
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						if v24 != 0 {
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v34 = v26
							m.G0 = v9 + int32(16)
							return v34
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4)))
							v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, l0, l1)
							mBase = m.M
							v30 = m.ExcPending
							if v30 != 0 {
								return int32(0)
							} else {
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F__Z15sp_cache_insertPP8sp_cacheP7sp_head(m, v29, v31)
								mBase = m.M
								v33 = m.ExcPending
								if v33 != 0 {
									return int32(0)
								} else {
									v34 = v31
									m.G0 = v9 + int32(16)
									return v34
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK10Sp_handler16sp_cache_routineEP3THDPK23Database_qualified_namePP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v16 int32
	_ = v16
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	v10 = m.G0
	v12 = v10 - int32(560)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m, v16, l2)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v20
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
			if v25 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4))) = v24
			} else {
			}
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v29 != 0 {
				v32 = v29
				for {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 4)))
					if v34 != 0 {
						v32 = v34
						continue
					} else {
						break
					}
					break
				}
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 452, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
				if base.Ui32(v36) <= base.Ui32(v35) {
					v138 = int32(0)
					m.G0 = v12 + int32(560)
					return v138
				} else {
					F__Z15sp_cache_removePP8sp_cachePP7sp_head(m, v16, l3)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						v41 = int32(0)
						v42 = F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head(m, l0, l1, l2, l3)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							switch v42 + int32(1) {
							case 0:
								v138 = v41
								m.G0 = v12 + int32(560)
								return v138
							case 1:
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 52, 4)))
								v48 = m.T0[v47].(func(*base.Module, int32, int32) int32)(m, l0, l1)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									F__Z15sp_cache_insertPP8sp_cacheP7sp_head(m, v48, v50)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										v138 = v41
										m.G0 = v12 + int32(560)
										return v138
									}
								}
							default:
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
								if v53 != 0 {
									v138 = v42
									m.G0 = v12 + int32(560)
									return v138
								} else {
									if v42 == int32(-6) {
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 556, 4)))
										if v57 == int32(5) {
											v60 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 544, 8))) = v60
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8))) = v60
											v64 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 17, 2))) = uint16(v64)
											v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 564, 1))))
											if v66 == v64 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 552, 4))) = int32(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 536, 8))) = int64(0)
											} else {
											}
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 688, 4)))
											v74 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 80, 4))) = v74
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 1))) = uint8(v74)
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 560, 4)))
											v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 564, 1))))
											if v80 != 0 {
												v81 = v78
											} else {
												v81 = v74
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 556, 4))) = v81
										} else {
										}
										v83 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10464, 1))) = uint8(v83)
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
										if v85 == int32(2) {
											F__ZN3THD12reset_killedEv(m, l1)
											mBase = m.M
											v89 = m.ExcPending
											if v89 != 0 {
												return int32(0)
											} else {
												v90 = m.G1
												v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(368))), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(0)
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 556, 4)))
												if v98 == int32(5) {
													v138 = v42
													m.G0 = v12 + int32(560)
													return v138
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = int32(16435020)
													v103 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))) = uint8(v103)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = l2
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													if v106 != 0 {
														v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
														v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v108
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(46)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v106
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 8))) = base.I64_rotl(v107, int64(32))
														v117 = v12 + int32(44)
														v122 = F_my_snprintf(m, v117, int32(512), int32(8505050), v12+int32(16))
														mBase = m.M
														v123 = m.ExcPending
														if v123 != 0 {
															return int32(0)
														} else {
															v125 = v117
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
															F_my_error(m, int32(1457), int32(0), v12)
															mBase = m.M
															v132 = m.ExcPending
															if v132 != 0 {
																return int32(0)
															} else {
																v138 = v42
																m.G0 = v12 + int32(560)
																return v138
															}
														}
													} else {
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
														v125 = v124
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
														F_my_error(m, int32(1457), int32(0), v12)
														mBase = m.M
														v132 = m.ExcPending
														if v132 != 0 {
															return int32(0)
														} else {
															v138 = v42
															m.G0 = v12 + int32(560)
															return v138
														}
													}
												}
											}
										} else {
											v90 = m.G1
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(368))), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(0)
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 556, 4)))
											if v98 == int32(5) {
												v138 = v42
												m.G0 = v12 + int32(560)
												return v138
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = int32(16435020)
												v103 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))) = uint8(v103)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = l2
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												if v106 != 0 {
													v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v108
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(46)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v106
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 8))) = base.I64_rotl(v107, int64(32))
													v117 = v12 + int32(44)
													v122 = F_my_snprintf(m, v117, int32(512), int32(8505050), v12+int32(16))
													mBase = m.M
													v123 = m.ExcPending
													if v123 != 0 {
														return int32(0)
													} else {
														v125 = v117
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
														F_my_error(m, int32(1457), int32(0), v12)
														mBase = m.M
														v132 = m.ExcPending
														if v132 != 0 {
															return int32(0)
														} else {
															v138 = v42
															m.G0 = v12 + int32(560)
															return v138
														}
													}
												} else {
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
													v125 = v124
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
													F_my_error(m, int32(1457), int32(0), v12)
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														v138 = v42
														m.G0 = v12 + int32(560)
														return v138
													}
												}
											}
										}
									} else {
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 556, 4)))
										if v98 == int32(5) {
											v138 = v42
											m.G0 = v12 + int32(560)
											return v138
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = int32(16435020)
											v103 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))) = uint8(v103)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = l2
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											if v106 != 0 {
												v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v108
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(46)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v106
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 8))) = base.I64_rotl(v107, int64(32))
												v117 = v12 + int32(44)
												v122 = F_my_snprintf(m, v117, int32(512), int32(8505050), v12+int32(16))
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													v125 = v117
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
													F_my_error(m, int32(1457), int32(0), v12)
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														v138 = v42
														m.G0 = v12 + int32(560)
														return v138
													}
												}
											} else {
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
												v125 = v124
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
												F_my_error(m, int32(1457), int32(0), v12)
												mBase = m.M
												v132 = m.ExcPending
												if v132 != 0 {
													return int32(0)
												} else {
													v138 = v42
													m.G0 = v12 + int32(560)
													return v138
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
				v41 = int32(0)
				v42 = F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head(m, l0, l1, l2, l3)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					switch v42 + int32(1) {
					case 0:
						v138 = v41
						m.G0 = v12 + int32(560)
						return v138
					case 1:
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 52, 4)))
						v48 = m.T0[v47].(func(*base.Module, int32, int32) int32)(m, l0, l1)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							F__Z15sp_cache_insertPP8sp_cacheP7sp_head(m, v48, v50)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v138 = v41
								m.G0 = v12 + int32(560)
								return v138
							}
						}
					default:
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
						if v53 != 0 {
							v138 = v42
							m.G0 = v12 + int32(560)
							return v138
						} else {
							if v42 == int32(-6) {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 556, 4)))
								if v57 == int32(5) {
									v60 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 544, 8))) = v60
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8))) = v60
									v64 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 17, 2))) = uint16(v64)
									v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 564, 1))))
									if v66 == v64 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 552, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 536, 8))) = int64(0)
									} else {
									}
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 688, 4)))
									v74 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 80, 4))) = v74
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 1))) = uint8(v74)
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 560, 4)))
									v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 564, 1))))
									if v80 != 0 {
										v81 = v78
									} else {
										v81 = v74
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 556, 4))) = v81
								} else {
								}
								v83 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10464, 1))) = uint8(v83)
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
								if v85 == int32(2) {
									F__ZN3THD12reset_killedEv(m, l1)
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										v90 = m.G1
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(368))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(0)
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 556, 4)))
										if v98 == int32(5) {
											v138 = v42
											m.G0 = v12 + int32(560)
											return v138
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = int32(16435020)
											v103 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))) = uint8(v103)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = l2
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											if v106 != 0 {
												v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v108
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(46)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v106
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 8))) = base.I64_rotl(v107, int64(32))
												v117 = v12 + int32(44)
												v122 = F_my_snprintf(m, v117, int32(512), int32(8505050), v12+int32(16))
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													v125 = v117
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
													F_my_error(m, int32(1457), int32(0), v12)
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														v138 = v42
														m.G0 = v12 + int32(560)
														return v138
													}
												}
											} else {
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
												v125 = v124
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
												F_my_error(m, int32(1457), int32(0), v12)
												mBase = m.M
												v132 = m.ExcPending
												if v132 != 0 {
													return int32(0)
												} else {
													v138 = v42
													m.G0 = v12 + int32(560)
													return v138
												}
											}
										}
									}
								} else {
									v90 = m.G1
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(0)
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 556, 4)))
									if v98 == int32(5) {
										v138 = v42
										m.G0 = v12 + int32(560)
										return v138
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = int32(16435020)
										v103 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))) = uint8(v103)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = l2
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										if v106 != 0 {
											v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v108
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(46)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v106
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 8))) = base.I64_rotl(v107, int64(32))
											v117 = v12 + int32(44)
											v122 = F_my_snprintf(m, v117, int32(512), int32(8505050), v12+int32(16))
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												v125 = v117
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
												F_my_error(m, int32(1457), int32(0), v12)
												mBase = m.M
												v132 = m.ExcPending
												if v132 != 0 {
													return int32(0)
												} else {
													v138 = v42
													m.G0 = v12 + int32(560)
													return v138
												}
											}
										} else {
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
											v125 = v124
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
											F_my_error(m, int32(1457), int32(0), v12)
											mBase = m.M
											v132 = m.ExcPending
											if v132 != 0 {
												return int32(0)
											} else {
												v138 = v42
												m.G0 = v12 + int32(560)
												return v138
											}
										}
									}
								}
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 556, 4)))
								if v98 == int32(5) {
									v138 = v42
									m.G0 = v12 + int32(560)
									return v138
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = int32(16435020)
									v103 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 1))) = uint8(v103)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = l2
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									if v106 != 0 {
										v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v108
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(46)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v106
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 8))) = base.I64_rotl(v107, int64(32))
										v117 = v12 + int32(44)
										v122 = F_my_snprintf(m, v117, int32(512), int32(8505050), v12+int32(16))
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											v125 = v117
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
											F_my_error(m, int32(1457), int32(0), v12)
											mBase = m.M
											v132 = m.ExcPending
											if v132 != 0 {
												return int32(0)
											} else {
												v138 = v42
												m.G0 = v12 + int32(560)
												return v138
											}
										}
									} else {
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
										v125 = v124
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v42
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v125
										F_my_error(m, int32(1457), int32(0), v12)
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											v138 = v42
											m.G0 = v12 + int32(560)
											return v138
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
func F__ZNK10sp_package10is_invokedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2552, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	return base.B2i32(v2|v3&int32(32) != int32(0))
}
