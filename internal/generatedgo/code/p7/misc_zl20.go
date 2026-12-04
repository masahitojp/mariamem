package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL20btr_validate_report2PK12dict_index_tmPK11buf_block_tS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = l1
	v14 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v9+int32(12))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8919105)
		v20 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v14, v9+int32(156))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			v66 = int32(m.ExcTag)
			v67 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			F__ZN2ib5errorD2Ev(m, v14)
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
			} else {
				{
					m.ExcTag = uint32(v66)
					m.ExcVals[0] = uint64(v67)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v22 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v20, l2)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				v66 = int32(m.ExcTag)
				v67 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F__ZN2ib5errorD2Ev(m, v14)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
				} else {
					{
						m.ExcTag = uint32(v66)
						m.ExcVals[0] = uint64(v67)
						m.ExcPending = 1
					}
				}
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8926190)
				v28 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v22, v9+int32(156))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					v66 = int32(m.ExcTag)
					v67 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZN2ib5errorD2Ev(m, v14)
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
					} else {
						{
							m.ExcTag = uint32(v66)
							m.ExcVals[0] = uint64(v67)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v30 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v28, l3)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						v66 = int32(m.ExcTag)
						v67 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN2ib5errorD2Ev(m, v14)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
						} else {
							{
								m.ExcTag = uint32(v66)
								m.ExcVals[0] = uint64(v67)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8917587)
						v36 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v30, v9+int32(156))
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							v66 = int32(m.ExcTag)
							v67 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZN2ib5errorD2Ev(m, v14)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
							} else {
								{
									m.ExcTag = uint32(v66)
									m.ExcVals[0] = uint64(v67)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v40 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v36, l0+int32(12))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								v66 = int32(m.ExcTag)
								v67 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZN2ib5errorD2Ev(m, v14)
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
								} else {
									{
										m.ExcTag = uint32(v66)
										m.ExcVals[0] = uint64(v67)
										m.ExcPending = 1
									}
								}
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8924826)
								v46 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v40, v9+int32(156))
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									v66 = int32(m.ExcTag)
									v67 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZN2ib5errorD2Ev(m, v14)
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
									} else {
										{
											m.ExcTag = uint32(v66)
											m.ExcVals[0] = uint64(v67)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v51 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v46, v48+int32(12))
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										v66 = int32(m.ExcTag)
										v67 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZN2ib5errorD2Ev(m, v14)
										mBase = m.M
										v71 = m.ExcPending
										if v71 != 0 {
										} else {
											{
												m.ExcTag = uint32(v66)
												m.ExcVals[0] = uint64(v67)
												m.ExcPending = 1
											}
										}
										return
									} else {
										if l1 == int32(0) {
											F__ZN2ib5errorD2Ev(m, v14)
											mBase = m.M
											v74 = m.ExcPending
											if v74 != 0 {
												return
											} else {
												m.G0 = v9 + int32(160)
												return
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8922098)
											v59 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v14, v9+int32(156))
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												v66 = int32(m.ExcTag)
												v67 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												F__ZN2ib5errorD2Ev(m, v14)
												mBase = m.M
												v71 = m.ExcPending
												if v71 != 0 {
												} else {
													{
														m.ExcTag = uint32(v66)
														m.ExcVals[0] = uint64(v67)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v63 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v59, v9+int32(152))
												mBase = m.M
												v64 = m.ExcPending
												if v64 != 0 {
													v66 = int32(m.ExcTag)
													v67 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													F__ZN2ib5errorD2Ev(m, v14)
													mBase = m.M
													v71 = m.ExcPending
													if v71 != 0 {
													} else {
														{
															m.ExcTag = uint32(v66)
															m.ExcVals[0] = uint64(v67)
															m.ExcPending = 1
														}
													}
													return
												} else {
													F__ZN2ib5errorD2Ev(m, v14)
													mBase = m.M
													v74 = m.ExcPending
													if v74 != 0 {
														return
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
				}
			}
		}
	}
}
func F__ZL20convert_const_to_intP3THDP10Item_fieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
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
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v85 int32
	_ = v85
	var v87 int64
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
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
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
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
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	v15 = m.G0
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v198
L2:
	;
	return int32(0)
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if v26 == int32(2) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 92, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v43 = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 284, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v44)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L2
	} else {
		goto L11
	}
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	if v37 != int32(13) {
		v198 = int32(1)
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	if v47 == int32(0) {
		v198 = v43
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 800, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v44)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	if v53 != 0 {
		v198 = v43
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 70, 1))))
	if v56&int32(8) != 0 {
		v198 = v43
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4)))
	v60 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v60
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v60)
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v65&int64(-58720257) | int64(33554432)
	goto L17
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v59
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v62)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v65
	v198 = base.B2i32(v190 != int32(0))
	goto L1
L17:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L19
	} else {
		goto L22
	}
L18:
	;
	v190 = v173
	goto L16
L19:
	;
	v182 = int32(m.ExcTag)
	v183 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v59
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v62)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v65
	{
		m.ExcTag = uint32(v182)
		m.ExcVals[0] = uint64(v183)
		m.ExcPending = 1
	}
	goto L2
L20:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 64, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32, int32, int32) int32)(m, v89, v16, int32(1))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L19
	} else {
		goto L26
	}
L21:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 116, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32) int64)(m, v16)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L19
	} else {
		goto L25
	}
L22:
	;
	if v73 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 472, 1))))
	if v76&int32(3) == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v87 = int64(0)
	v88 = int32(0)
	goto L20
L25:
	;
	v87 = v84
	v88 = int32(1)
	goto L20
L26:
	;
	v95 = int32(0)
	if v93 != 0 {
		v163 = v95
		goto L27
	} else {
		goto L28
	}
L27:
	;
	if v88 == int32(0) {
		v190 = v163
		goto L16
	} else {
		goto L53
	}
L28:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v96 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v102&int32(255) != 0 {
		v163 = v95
		goto L27
	} else {
		goto L33
	}
L30:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	v102 = v97 & v98
	goto L29
L31:
	;
	goto L32
L32:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 506, 1))))
	v102 = v101
	goto L29
L33:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 240, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L19
	} else {
		goto L34
	}
L34:
	;
	if v107 == int32(8) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v112 = F__Z24stored_field_cmp_to_itemP3THDP5FieldP4Item(m, l0, v16, v111)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L19
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	goto L40
L38:
	;
	if v112 != 0 {
		v163 = v95
		goto L27
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v116 = F_alloc_root(m, v114, int32(104))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v116 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L19
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v163 = int32(1)
	goto L27
L46:
	;
	goto L47
L47:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 116, 4)))
	v129 = m.T0[v128].(func(*base.Module, int32) int64)(m, v16)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L19
	} else {
		goto L48
	}
L48:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v133 = F__ZN4ItemC2EP3THD(m, v116, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 88, 8))) = v129
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 96, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 80, 4))) = int32(16295456)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16294580)
	v146 = int32(1)
	v150 = int32(base.Ui32(v131)>>(uint(int32(5))%32)) & v146
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 10, 1))) = uint8(v150)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4)))
	if v153 != int32(3) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l0+int32(184), l2, v158, v159)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L19
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v133
	v163 = v146
	goto L27
L52:
	;
	goto L51
L53:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 4)))
	v173 = m.T0[v172].(func(*base.Module, int32, int64, int32) int32)(m, v16, v87, int32(1))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L19
	} else {
		goto L54
	}
L54:
	;
	goto L18
}
func F__ZL20dict_load_column_lowP12dict_table_tjP16mem_block_info_tP10dict_col_tPyPPKcPKhP5mtr_tPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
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
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v89 int64
	_ = v89
	var v91 int64
	_ = v91
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v148 int32
	_ = v148
	var v160 int64
	_ = v160
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v280 int32
	_ = v280
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int64
	_ = v369
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v441 int32
	_ = v441
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = l2
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6-int32(4))), 0, 2))))
	if v21&int32(65031) != int32(4608) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v441
L2:
	;
	v441 = int32(8661385)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v30 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(0), v16+int32(8))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	v34 = int32(8734875)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v35 != int32(8) {
		v441 = v34
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v38 = l6 + v30
	if l4 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v119 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(1), v16+int32(8))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L5
	} else {
		goto L13
	}
L9:
	;
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8)))
	v40 = int64(56)
	v42 = int64(65280)
	v44 = int64(40)
	v47 = int64(16711680)
	v49 = int64(24)
	v51 = int64(4278190080)
	v53 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v39<<(uint(v40)%64) | v39&v42<<(uint(v44)%64) | (v39&v47<<(uint(v49)%64) | v39&v51<<(uint(v53)%64)) | (int64(base.Ui64(v39)>>(uint(v53)%64))&v51 | int64(base.Ui64(v39)>>(uint(v49)%64))&v47 | (int64(base.Ui64(v39)>>(uint(v44)%64))&v42 | int64(base.Ui64(v39)>>(uint(v40)%64))))
	goto L8
L10:
	;
	goto L11
L11:
	;
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8)))
	v78 = int64(56)
	v80 = int64(65280)
	v82 = int64(40)
	v85 = int64(16711680)
	v87 = int64(24)
	v89 = int64(4278190080)
	v91 = int64(8)
	if v76 == v77<<(uint(v78)%64)|v77&v80<<(uint(v82)%64)|(v77&v85<<(uint(v87)%64)|v77&v89<<(uint(v91)%64))|(int64(base.Ui64(v77)>>(uint(v91)%64))&v89|int64(base.Ui64(v77)>>(uint(v87)%64))&v85|(int64(base.Ui64(v77)>>(uint(v82)%64))&v80|int64(base.Ui64(v77)>>(uint(v78)%64)))) {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v441 = int32(8662662)
	goto L1
L13:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v121 != int32(4) {
		v441 = v34
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+l6)), 0, 4)))
	v129 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l6, int32(2), v16+int32(8))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	switch v131 + int32(1) {
	case 0, 7:
		goto L16
	default:
		v441 = v34
		goto L1
	}
L16:
	;
	v134 = v129 + l6
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 2))))
	v136 = int32(8)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(2))), 0, 4)))
	v160 = base.I64_extend_i32_u(v135<<(uint(v136)%32)|int32(base.Ui32(v135)>>(uint(v136)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v148^base.I32_rotr(v148, int32(16)))&int32(-16711936))>>(uint(v136)%32))^base.I32_rotr(v148, v136))
	if l7 == int32(0) {
		v202 = l6
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202-int32(6))), 0, 1))))
	if v205&int32(32) != 0 {
		goto L30
	} else {
		goto L31
	}
L18:
	;
	if v160 == int64(0) {
		v202 = l6
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if base.Ui32(int32(1)) < base.Ui32(l1) {
		v202 = l6
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v168 = int32(0)
	v170 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18672960), v168, v160, v168)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	if v170 == int32(0) {
		v202 = l6
		goto L17
	} else {
		goto L22
	}
L22:
	;
	if l1 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v441 = int32(8747601)
	goto L1
L24:
	;
	goto L25
L25:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 24, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741876, 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 92, 4)))
	v184 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l6, v178, int32(0), int32(1), int32(-1), v16+int32(12))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L5
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v184
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t(m, l6, l7, v178, v16+int32(4), v16+int32(12), v191, v16, int32(0))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l7, v175, v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L5
	} else {
		goto L28
	}
L28:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v198 != 0 {
		v202 = v198
		goto L17
	} else {
		goto L29
	}
L29:
	;
	v441 = int32(8662662)
	goto L1
L30:
	;
	v441 = int32(8734914)
	goto L1
L31:
	;
	goto L32
L32:
	;
	v212 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v202, int32(3), v16+int32(8))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L5
	} else {
		goto L33
	}
L33:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	switch v214 + int32(1) {
	case 0, 8:
		goto L34
	default:
		v441 = v34
		goto L1
	}
L34:
	;
	v220 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v202, int32(4), v16+int32(8))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if base.Ui32(v222+int32(1)) < base.Ui32(int32(2)) {
		v441 = v34
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v229 = F__Z16mem_heap_strduplP16mem_block_info_tPKcm(m, v227, v220+v202, v222)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L5
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v229
	v235 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v202, int32(5), v16+int32(8))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L5
	} else {
		goto L38
	}
L38:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v237 != int32(4) {
		v441 = v34
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+v202)), 0, 4)))
	v245 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v202, int32(6), v16+int32(8))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L5
	} else {
		goto L40
	}
L40:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v247 != int32(4) {
		v441 = v34
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v250 = int32(16)
	v253 = int32(-16711936)
	v255 = int32(8)
	v268 = int32(base.Ui32((v241^base.I32_rotr(v241, v250))&v253)>>(uint(v255)%32)) ^ base.I32_rotr(v241, v255)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v202)), 0, 4)))
	v280 = int32(base.Ui32((v270^base.I32_rotr(v270, v250))&v253)>>(uint(v255)%32)) ^ base.I32_rotr(v270, v255)
	if v280&int32(2147418112) != 0 {
		v308 = v280
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v309 = int32(base.Ui32((v125^base.I32_rotr(v125, v250))&v253)>>(uint(v255)%32)) ^ base.I32_rotr(v125, v255)
	if l0 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L43:
	;
	if base.B2i32(base.Ui32(int32(1)) < base.Ui32(v268-int32(12)))&base.B2i32(base.Ui32(int32(6)) <= base.Ui32(v268)) != 0 {
		v308 = v280
		goto L42
	} else {
		goto L44
	}
L44:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v268-int32(3)) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521860, 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v308 = v304<<(uint(int32(16))%32) | v280
	goto L42
L46:
	;
	if v241 != int32(83886080) {
		goto L45
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v308 = v280 | int32(4128768)
	goto L42
L49:
	;
	if v280&int32(1024) == int32(0) {
		goto L45
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v322 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v202, int32(7), v16+int32(8))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L5
	} else {
		goto L55
	}
L52:
	;
	if v308&int32(8192) != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v314&int32(1023) == v309 {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	v441 = int32(8593295)
	goto L1
L55:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v324 != int32(4) {
		v441 = v34
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v322)), 0, 4)))
	v329 = int32(8)
	v332 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v202, v329, v16+v329)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L5
	} else {
		goto L57
	}
L57:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v334 != int32(4) {
		v441 = v34
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v342 = int32(8)
	v346 = int32(base.Ui32((v328^base.I32_rotr(v328, int32(16)))&int32(-16711936))>>(uint(v342)%32)) ^ base.I32_rotr(v328, v342)
	if l0 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v429 = int32(0)
	if l8 == v429 {
		v441 = v429
		goto L1
	} else {
		goto L71
	}
L60:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v349 = v308 & int32(8192)
	if v349 != 0 {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	goto L62
L62:
	;
	v372 = m.G0
	v374 = v372 - int32(16)
	m.G0 = v374
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v308
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v377&int32(-8388608) | v309&int32(1023)
	v384 = int32(8)
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 7, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v346<<(uint(v384)%32)&int32(16776960) | (v268&int32(255) | v390<<(uint(int32(24))%32))
	F__Z15dtype_get_mblenmmPjS_(m, v268, v308, v374+int32(12), v374+v384)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L5
	} else {
		goto L70
	}
L63:
	;
	v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
	if base.Ui64(v160) <= base.Ui64(v369) {
		v426 = v349
		goto L59
	} else {
		goto L69
	}
L64:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v332)), 0, 4)))
	v359 = int32(8)
	F__Z24dict_mem_table_add_v_colP12dict_table_tP16mem_block_info_tPKcmmmmm(m, l0, v347, v229, v268, v308, v346, v309&int32(65535), int32(base.Ui32((v353^base.I32_rotr(v353, int32(16)))&int32(-16711936))>>(uint(v359)%32))^base.I32_rotr(v353, v359))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L5
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, l0, v347, v229, v268, v308, v346)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L5
	} else {
		goto L68
	}
L67:
	;
	goto L63
L68:
	;
	goto L63
L69:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v160
	v426 = v349
	goto L59
L70:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 8))) = int64(-8589934592)
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v404<<(uint(int32(27))%32)&int32(939524096) | (v409&int32(-1056964609) | v412<<(uint(int32(24))%32)&int32(117440512))
	m.G0 = v374 + int32(16)
	v426 = v308 & int32(8192)
	goto L59
L71:
	;
	if v426 == int32(0) {
		v441 = v429
		goto L1
	} else {
		goto L72
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(base.Ui32(v309)>>(uint(int32(16))%32)) - int32(1)
	v441 = v429
	goto L1
}
func F__ZL20emb_advanced_commandP8st_mysql19enum_server_commandPKhmS3_mcP13st_mysql_stmt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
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
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v190 int64
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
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
	var v248 int32
	_ = v248
	var v250 int64
	_ = v250
	var v252 int32
	_ = v252
	var v253 int64
	_ = v253
	var v256 int64
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v287 int32
	_ = v287
	v13 = m.G1
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	if l7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 180, 4)))
	v21 = base.B2i32(v17 != int32(1))
	goto L3
L2:
	;
	v21 = int32(0)
	goto L3
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return base.I32_extend8_s(v287)
L5:
	;
	v52 = v48 + int32(556)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 556, 4)))
	if v53 != 0 {
		goto L20
	} else {
		goto L21
	}
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10404, 4)))
	if v23 == int32(0) {
		v48 = v16
		v50 = v22
		goto L5
	} else {
		goto L9
	}
L7:
	;
	v38 = v22
	goto L8
L8:
	;
	v40 = F_mysql_reconnect(m, l0)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L13
	} else {
		goto L18
	}
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10404, 4)))
	if base.Ui32(v26) <= base.Ui32(int32(11)) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10404, 4))) = int32(0)
	v48 = v16
	v50 = v22
	goto L5
L11:
	;
	goto L12
L12:
	;
	F__ZL17free_embedded_thdP8st_mysql(m, l0)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	if v16 != v22 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v37 = v22
	goto L17
L16:
	;
	v37 = int32(0)
	goto L17
L17:
	;
	v38 = v37
	goto L8
L18:
	;
	if (base.B2i32(v40 != int32(0))|v21)&int32(1) != 0 {
		v287 = int32(1)
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v48 = v47
	v50 = v38
	goto L5
L20:
	;
	v63 = v53
	goto L23
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 560, 4))) = v52
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 552, 4)))
	F_free_rows(m, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L13
	} else {
		goto L27
	}
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v67
	F_free_rows(m, v63)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L13
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v71 != 0 {
		v63 = v71
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 552, 4))) = int32(0)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
	if v90 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v232 = int32(0)
	v234 = v48 + int32(5244)
	v235 = F___pthread_mutex_lock(m, v234)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 7396, 4))) = v232
	v238 = F___pthread_mutex_unlock(m, v234)
	mBase = m.M
	F__Z15set_current_thdP3THD(m, v232)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 660, 4))) = v232
	goto L75
L29:
	;
	v91 = int32(2014)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	if l0 != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16248, 4)))
	v129 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 544, 8))) = v129
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 8))) = v129
	v133 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 17, 2))) = uint16(v133)
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 564, 1))))
	if v135 == v133 {
		goto L43
	} else {
		goto L44
	}
L32:
	;
	v231 = int32(1)
	goto L28
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v91
	goto L37
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = v91
	goto L40
L37:
	;
	goto L38
L38:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550616, 0, 4)))
	v108 = F_strcpy(m, l0+int32(95), v107)
	mBase = m.M
	v111 = F_strcpy(m, l0+int32(607), v93)
	mBase = m.M
	goto L32
L40:
	;
	goto L41
L41:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550616, 0, 4)))
	v126 = F_strcpy(m, int32(27459136), v125)
	mBase = m.M
	goto L32
L42:
	;
	v152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10464, 1))) = uint8(v152)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10404, 4)))
	if v154 == int32(2) {
		goto L49
	} else {
		goto L50
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 536, 8))) = int64(0)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 688, 4)))
	v143 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 80, 4))) = v143
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 1))) = uint8(v143)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 560, 4)))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 564, 1))))
	if v149 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v150 = v147
	goto L48
L47:
	;
	v150 = v143
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 556, 4))) = v150
	goto L42
L49:
	;
	F__ZN3THD12reset_killedEv(m, v48)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L13
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v159 = m.G1
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(368))), 0, 4)))
	goto L53
L52:
	;
	goto L51
L53:
	;
	v163 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v163
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 95, 1))) = uint8(v163)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v163
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550824, 0, 4)))
	v177 = F_strcpy(m, l0+int32(607), v176)
	mBase = m.M
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 564, 4))) = l7
	F__Z15set_current_thdP3THD(m, v48)
	mBase = m.M
	v182 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 7396, 4))) = v182
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 120, 8))) = v184
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 7396, 4)))
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10320, 8)))
	if v187 == int64(0) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	F_free_old_query(m, l0)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L13
	} else {
		goto L63
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10328, 4))) = int32(0)
	v197 = F___pthread_self_internal(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10308, 4))) = v197
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521872, 0, 4)))
	F_my_get_stack_bounds(m, v48+int32(5428), v194+int32(108), v204)
	mBase = m.M
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 576, 4)))
	if v206 != 0 {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10320, 8))) = v190
	v194 = v186
	goto L56
L58:
	;
	goto L59
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 128, 8))) = v187
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 7396, 4)))
	v194 = v193
	goto L56
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 660, 4))) = v48
	goto L62
L61:
	;
	goto L62
L62:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 7396, 4)))
	F_thr_lock_info_init(m, v48+int32(5192), v210)
	mBase = m.M
	goto L55
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 544, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 548, 4))) = l5
	if l2 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v216 = l2
	goto L66
L65:
	;
	v216 = l4
	goto L66
L66:
	;
	if l2 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v217 = l3
	goto L69
L68:
	;
	v217 = l5
	goto L69
L69:
	;
	v218 = F__Z16dispatch_command19enum_server_commandP3THDPcjb(m, l1, v48, v216, v217)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L13
	} else {
		goto L70
	}
L70:
	;
	v220 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 7396, 4))) = v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 552, 4))) = v220
	if l6 != 0 {
		v231 = v218
		goto L28
	} else {
		goto L71
	}
L71:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16248, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 556, 4)))
	if v227 == int32(5) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v230 = int32(-1)
	goto L74
L73:
	;
	v230 = int32(0)
	goto L74
L74:
	;
	v231 = v230
	goto L28
L75:
	;
	if v50 == int32(0) {
		v287 = v231
		goto L4
	} else {
		goto L76
	}
L76:
	;
	F__Z15set_current_thdP3THD(m, v50)
	mBase = m.M
	v248 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 7396, 4))) = v248
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 120, 8))) = v250
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 7396, 4)))
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10320, 8)))
	if v253 == int64(0) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v287 = v231
	goto L4
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10328, 4))) = int32(0)
	v263 = F___pthread_self_internal(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10308, 4))) = v263
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521872, 0, 4)))
	F_my_get_stack_bounds(m, v50+int32(5428), v260+int32(108), v270)
	mBase = m.M
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 576, 4)))
	if v272 != 0 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10320, 8))) = v256
	v260 = v252
	goto L78
L80:
	;
	goto L81
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 128, 8))) = v253
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 7396, 4)))
	v260 = v259
	goto L78
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 660, 4))) = v50
	goto L84
L83:
	;
	goto L84
L84:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 7396, 4)))
	F_thr_lock_info_init(m, v50+int32(5192), v276)
	mBase = m.M
	goto L77
}
func F__ZL20i_s_fts_deleted_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZL28i_s_fts_deleted_generic_fillP3THDP10TABLE_LISTm(m, l0, l1, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZL20lock_prdt_consistentP9lock_prdtS0_m(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 float64
	_ = v27
	var v28 float64
	_ = v28
	var v32 float64
	_ = v32
	var v33 float64
	_ = v33
	var v37 float64
	_ = v37
	var v38 float64
	_ = v38
	var v42 float64
	_ = v42
	var v43 float64
	_ = v43
	var v45 float64
	_ = v45
	var v46 float64
	_ = v46
	var v48 float64
	_ = v48
	var v49 float64
	_ = v49
	var v52 float64
	_ = v52
	var v53 float64
	_ = v53
	var v58 int32
	_ = v58
	var v59 float64
	_ = v59
	var v60 float64
	_ = v60
	var v62 float64
	_ = v62
	var v63 float64
	_ = v63
	var v65 float64
	_ = v65
	var v66 float64
	_ = v66
	var v68 float64
	_ = v68
	var v69 float64
	_ = v69
	var v71 float64
	_ = v71
	var v72 float64
	_ = v72
	var v74 float64
	_ = v74
	var v75 float64
	_ = v75
	var v78 float64
	_ = v78
	var v79 float64
	_ = v79
	var v82 float64
	_ = v82
	var v83 float64
	_ = v83
	var v85 int32
	_ = v85
	var v86 float64
	_ = v86
	var v87 float64
	_ = v87
	var v91 float64
	_ = v91
	var v92 float64
	_ = v92
	var v96 float64
	_ = v96
	var v97 float64
	_ = v97
	var v101 float64
	_ = v101
	var v102 float64
	_ = v102
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v130 int32
	_ = v130
	var v132 float64
	_ = v132
	var v133 float64
	_ = v133
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	v6 = m.G0
	v8 = v6 - int32(160)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	if v13 == int32(0) {
		v20 = v12
		v22 = v20 & int32(65535)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v22
		switch v22 - int32(7) {
		case 0:
			v26 = int32(0)
			v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
			v28 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
			if base.F64_ge(v27, v28) == v26 {
				v137 = v26
			} else {
				v32 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
				v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
				if base.F64_le(v32, v33) == int32(0) {
					v137 = v26
				} else {
					v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
					v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
					if base.F64_ge(v37, v38) == int32(0) {
						v137 = v26
					} else {
						v42 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
						v43 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
						v137 = base.F64_le(v42, v43)
					}
				}
			}
			m.G0 = v8 + int32(160)
			return v137
		case 1:
			v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
			v72 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
			if base.F64_le(v71, v72) != 0 {
				v78 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
				v79 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
				if base.F64_le(v78, v79) != 0 {
					v137 = int32(1)
				} else {
					v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
					v83 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
					v137 = base.F64_ge(v82, v83)
				}
			} else {
				v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
				v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
				if base.F64_ge(v74, v75) != 0 {
					v78 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
					v79 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
					if base.F64_le(v78, v79) != 0 {
						v137 = int32(1)
					} else {
						v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
						v83 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
						v137 = base.F64_ge(v82, v83)
					}
				} else {
					v137 = int32(0)
				}
			}
			m.G0 = v8 + int32(160)
			return v137
		case 2:
			v85 = int32(0)
			v86 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
			v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
			if base.F64_le(v86, v87) == v85 {
				v137 = v85
			} else {
				v91 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
				v92 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
				if base.F64_ge(v91, v92) == int32(0) {
					v137 = v85
				} else {
					v96 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
					v97 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
					if base.F64_le(v96, v97) == int32(0) {
						v137 = v85
					} else {
						v101 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
						v102 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
						v137 = base.F64_ge(v101, v102)
					}
				}
			}
			m.G0 = v8 + int32(160)
			return v137
		case 3:
			v45 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
			v46 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
			if base.F64_le(v45, v46) != 0 {
				v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
				v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
				if base.F64_le(v52, v53) == int32(0) {
					v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
					v133 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
					v137 = base.B2i32(base.F64_ge(v132, v133) == int32(0))
				} else {
					v137 = int32(0)
				}
			} else {
				v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
				v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
				if base.F64_ge(v48, v49) != 0 {
					v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
					v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
					if base.F64_le(v52, v53) == int32(0) {
						v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
						v133 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
						v137 = base.B2i32(base.F64_ge(v132, v133) == int32(0))
					} else {
						v137 = int32(0)
					}
				} else {
					v137 = int32(1)
				}
			}
			m.G0 = v8 + int32(160)
			return v137
		case 4:
			v58 = int32(0)
			v59 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
			v60 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
			if base.F64_ne(v59, v60) != 0 {
				v137 = v58
			} else {
				v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
				v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
				if base.F64_ne(v62, v63) != 0 {
					v137 = v58
				} else {
					v65 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
					v66 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
					if base.F64_ne(v65, v66) != 0 {
						v137 = v58
					} else {
						v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
						v69 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
						v137 = base.F64_eq(v68, v69)
					}
				}
			}
			m.G0 = v8 + int32(160)
			return v137
		default:
			v105 = v8 + int32(12)
			base.MemoryFill(m, v105, int32(0), int32(140))
			v111 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v105)
			mBase = m.M
			v114 = m.ExcPending
			if v114 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8919335)
				v119 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v111, v8+int32(156))
				mBase = m.M
				v120 = m.ExcPending
				if v120 != 0 {
					v125 = int32(m.ExcTag)
					v126 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F__ZN2ib5errorD2Ev(m, v111)
					mBase = m.M
					v130 = m.ExcPending
					if v130 != 0 {
					} else {
						{
							m.ExcTag = uint32(v125)
							m.ExcVals[0] = uint64(v126)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v123 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v119, v8+int32(152))
					mBase = m.M
					v124 = m.ExcPending
					if v124 != 0 {
						v125 = int32(m.ExcTag)
						v126 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZN2ib5errorD2Ev(m, v111)
						mBase = m.M
						v130 = m.ExcPending
						if v130 != 0 {
						} else {
							{
								m.ExcTag = uint32(v125)
								m.ExcVals[0] = uint64(v126)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						F__ZN2ib5errorD2Ev(m, v111)
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
							return int32(0)
						} else {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702497), int32(142))
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			}
		}
	} else {
		if v12&int32(65535) == v13 {
			v20 = v13
			v22 = v20 & int32(65535)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v22
			switch v22 - int32(7) {
			case 0:
				v26 = int32(0)
				v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
				v28 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
				if base.F64_ge(v27, v28) == v26 {
					v137 = v26
				} else {
					v32 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
					v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
					if base.F64_le(v32, v33) == int32(0) {
						v137 = v26
					} else {
						v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
						v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
						if base.F64_ge(v37, v38) == int32(0) {
							v137 = v26
						} else {
							v42 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
							v43 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
							v137 = base.F64_le(v42, v43)
						}
					}
				}
				m.G0 = v8 + int32(160)
				return v137
			case 1:
				v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
				v72 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
				if base.F64_le(v71, v72) != 0 {
					v78 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
					v79 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
					if base.F64_le(v78, v79) != 0 {
						v137 = int32(1)
					} else {
						v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
						v83 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
						v137 = base.F64_ge(v82, v83)
					}
				} else {
					v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
					v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
					if base.F64_ge(v74, v75) != 0 {
						v78 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
						v79 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
						if base.F64_le(v78, v79) != 0 {
							v137 = int32(1)
						} else {
							v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
							v83 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
							v137 = base.F64_ge(v82, v83)
						}
					} else {
						v137 = int32(0)
					}
				}
				m.G0 = v8 + int32(160)
				return v137
			case 2:
				v85 = int32(0)
				v86 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
				v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
				if base.F64_le(v86, v87) == v85 {
					v137 = v85
				} else {
					v91 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
					v92 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
					if base.F64_ge(v91, v92) == int32(0) {
						v137 = v85
					} else {
						v96 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
						v97 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
						if base.F64_le(v96, v97) == int32(0) {
							v137 = v85
						} else {
							v101 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
							v102 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
							v137 = base.F64_ge(v101, v102)
						}
					}
				}
				m.G0 = v8 + int32(160)
				return v137
			case 3:
				v45 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
				v46 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
				if base.F64_le(v45, v46) != 0 {
					v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
					v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
					if base.F64_le(v52, v53) == int32(0) {
						v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
						v133 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
						v137 = base.B2i32(base.F64_ge(v132, v133) == int32(0))
					} else {
						v137 = int32(0)
					}
				} else {
					v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
					v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
					if base.F64_ge(v48, v49) != 0 {
						v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
						v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
						if base.F64_le(v52, v53) == int32(0) {
							v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
							v133 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
							v137 = base.B2i32(base.F64_ge(v132, v133) == int32(0))
						} else {
							v137 = int32(0)
						}
					} else {
						v137 = int32(1)
					}
				}
				m.G0 = v8 + int32(160)
				return v137
			case 4:
				v58 = int32(0)
				v59 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
				v60 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
				if base.F64_ne(v59, v60) != 0 {
					v137 = v58
				} else {
					v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
					v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
					if base.F64_ne(v62, v63) != 0 {
						v137 = v58
					} else {
						v65 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
						v66 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
						if base.F64_ne(v65, v66) != 0 {
							v137 = v58
						} else {
							v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
							v69 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
							v137 = base.F64_eq(v68, v69)
						}
					}
				}
				m.G0 = v8 + int32(160)
				return v137
			default:
				v105 = v8 + int32(12)
				base.MemoryFill(m, v105, int32(0), int32(140))
				v111 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v105)
				mBase = m.M
				v114 = m.ExcPending
				if v114 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8919335)
					v119 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v111, v8+int32(156))
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						v125 = int32(m.ExcTag)
						v126 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZN2ib5errorD2Ev(m, v111)
						mBase = m.M
						v130 = m.ExcPending
						if v130 != 0 {
						} else {
							{
								m.ExcTag = uint32(v125)
								m.ExcVals[0] = uint64(v126)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v123 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v119, v8+int32(152))
						mBase = m.M
						v124 = m.ExcPending
						if v124 != 0 {
							v125 = int32(m.ExcTag)
							v126 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZN2ib5errorD2Ev(m, v111)
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
							} else {
								{
									m.ExcTag = uint32(v125)
									m.ExcVals[0] = uint64(v126)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							F__ZN2ib5errorD2Ev(m, v111)
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
								return int32(0)
							} else {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702497), int32(142))
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					}
				}
			}
		} else {
			v137 = int32(0)
			m.G0 = v8 + int32(160)
			return v137
		}
	}
}
func F__ZL20maria_create_handlerP10handlertonP11TABLE_SHAREP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v101 int32
	_ = v101
	v5 = m.G0
	v7 = F_alloc_root(m, l2, int32(1624))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v5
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
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 136, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = v18
			v22 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4))) = v7
			base.MemoryFill(m, v7+int32(144), v18, int32(68))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 232, 8))) = v22
			base.Simd_p_v128_store(m, v7, int32(216), v17, v17__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 368, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 352, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 332, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 252, 8))) = v22
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 248, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 240, 8))) = int64(8192)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 372, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1064, 8))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 392, 8))) = int64(34359738432)
			v61, v61__h = 0xffffffffffffffff, 0x4000000040
			base.Simd_p_v128_store(m, v7, int32(376), v61, v61__h)
			base.Simd_p_v128_store(m, v7, int32(400), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(416), v17, v17__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1080, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1084, 4))) = v18
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1088, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1072, 8))) = int64(64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1120, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1112, 8))) = v22
			base.Simd_p_v128_store(m, v7, int32(1096), v17, v17__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1136, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1144, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1152, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1128, 8))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1212, 8))) = int64(2)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1208, 2))) = uint16(v18)
			base.MemoryFill(m, v7+int32(432), v18, int32(632))
			base.Simd_p_v128_store(m, v7, int32(1224), v17, v17__h)
			v101 = int32(16002992)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1568, 4))) = v101
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1528, 4))) = int32(16003112)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1488, 4))) = v101
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1456, 4))) = int32(16945356)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1340, 4))) = int32(16945500)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1308, 4))) = int32(16945588)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1292, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1280, 4))) = v18
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1276, 2))) = uint16(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1248, 8))) = int64(176665231764881)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1240, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16006048)
		} else {
		}
		return v7
	}
}
func F__ZL20mysql_derived_createP3THDP3LEXP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	if v11 != 0 {
		v15 = v11 + int32(120)
	} else {
		v15 = v14
	}
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 528, 1))))
	if v16 == int32(0) {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 727, 1))))
		if v21 != 0 {
			v30 = int32(1)
		} else {
			v22 = int32(0)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 432, 4)))
			if v23 == v22 {
				v30 = v22
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(36))), 0, 4)))
				v30 = v28
			}
		}
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
		if v30 != v32 {
			v58 = F__Z14open_tmp_tableP5TABLE(m, v9)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				if v58 != 0 {
					return int32(1)
				} else {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 340, 4)))
					v66 = m.T0[v65].(func(*base.Module, int32, int32) int32)(m, v62, int32(14))
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 340, 4)))
						v72 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, v68, int32(25))
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					}
				}
			}
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 8)))
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
			v46 = F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m, v9, v35, v37, v34+int32(84))
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return int32(0)
			} else {
				if v46 == int32(0) {
					v58 = F__Z14open_tmp_tableP5TABLE(m, v9)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						if v58 != 0 {
							return int32(1)
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 340, 4)))
							v66 = m.T0[v65].(func(*base.Module, int32, int32) int32)(m, v62, int32(14))
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 340, 4)))
								v72 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, v68, int32(25))
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							}
						}
					}
				} else {
					return int32(1)
				}
			}
		}
	} else {
		return int32(0)
	}
}
func F__ZL20plugin_find_internalPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	v3 = int32(0)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27478244, 0, 1))))
	if v5 == v3 {
		v80 = v3
		return v80
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if l1 == int32(-1) {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v13 = F_my_hash_search(m, int32(27478448), v8, v12)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 != 0 {
					v80 = v13
					return v80
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v20 = F_my_hash_search(m, int32(27478512), v18, v19)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						if v20 != 0 {
							v80 = v20
							return v80
						} else {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v25 = F_my_hash_search(m, int32(27478576), v23, v24)
							mBase = m.M
							v26 = m.ExcPending
							if v26 != 0 {
								return int32(0)
							} else {
								if v25 != 0 {
									v80 = v25
									return v80
								} else {
									v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v30 = F_my_hash_search(m, int32(27478640), v28, v29)
									mBase = m.M
									v31 = m.ExcPending
									if v31 != 0 {
										return int32(0)
									} else {
										if v30 != 0 {
											v80 = v30
											return v80
										} else {
											v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v35 = F_my_hash_search(m, int32(27478704), v33, v34)
											mBase = m.M
											v36 = m.ExcPending
											if v36 != 0 {
												return int32(0)
											} else {
												if v35 != 0 {
													v80 = v35
													return v80
												} else {
													v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v40 = F_my_hash_search(m, int32(27478768), v38, v39)
													mBase = m.M
													v41 = m.ExcPending
													if v41 != 0 {
														return int32(0)
													} else {
														if v40 != 0 {
															v80 = v40
															return v80
														} else {
															v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v45 = F_my_hash_search(m, int32(27478832), v43, v44)
															mBase = m.M
															v46 = m.ExcPending
															if v46 != 0 {
																return int32(0)
															} else {
																if v45 != 0 {
																	v80 = v45
																	return v80
																} else {
																	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v50 = F_my_hash_search(m, int32(27478896), v48, v49)
																	mBase = m.M
																	v51 = m.ExcPending
																	if v51 != 0 {
																		return int32(0)
																	} else {
																		if v50 != 0 {
																			v80 = v50
																			return v80
																		} else {
																			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																			v55 = F_my_hash_search(m, int32(27478960), v53, v54)
																			mBase = m.M
																			v56 = m.ExcPending
																			if v56 != 0 {
																				return int32(0)
																			} else {
																				if v55 != 0 {
																					v80 = v55
																					return v80
																				} else {
																					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																					v60 = F_my_hash_search(m, int32(27479024), v58, v59)
																					mBase = m.M
																					v61 = m.ExcPending
																					if v61 != 0 {
																						return int32(0)
																					} else {
																						if v60 != 0 {
																							v80 = v60
																							return v80
																						} else {
																							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																							v65 = F_my_hash_search(m, int32(27479088), v63, v64)
																							mBase = m.M
																							v66 = m.ExcPending
																							if v66 != 0 {
																								return int32(0)
																							} else {
																								if v65 != 0 {
																									v80 = v65
																									return v80
																								} else {
																									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																									v70 = F_my_hash_search(m, int32(27479152), v68, v69)
																									mBase = m.M
																									v71 = m.ExcPending
																									if v71 != 0 {
																										return int32(0)
																									} else {
																										return v70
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
						}
					}
				}
			}
		} else {
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v78 = F_my_hash_search(m, l1<<(uint(int32(6))%32)+int32(27478448), v8, v77)
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				return int32(0)
			} else {
				v80 = v78
				return v80
			}
		}
	}
}
func F__ZL20trx_purge_table_openyP11MDL_context(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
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
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v340 int64
	_ = v340
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v381 int64
	_ = v381
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v438 int32
	_ = v438
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(848)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
	goto L1
L1:
	;
	goto L3
L2:
	;
	m.G0 = v14 + int32(848)
	return
L3:
	;
	v29 = int32(18741824)
	v32 = F___pthread_rwlock_tryrdlock(m, v29)
	mBase = m.M
	if v32 != int32(10) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	goto L32
L6:
	;
	goto L4
L7:
	;
	goto L6
L8:
	;
	v37 = int32(-100)
	goto L9
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v39 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v52 = F___pthread_rwlock_tryrdlock(m, v29)
	mBase = m.M
	if v52 != int32(10) {
		goto L7
	} else {
		goto L17
	}
L11:
	;
	goto L10
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v42 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v43 = base.AtomicFence(m)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v44 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v47 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v48 = base.AtomicFence(m)
	v50 = v37 + int32(2)
	if v50 != 0 {
		v37 = v50
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	goto L18
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v59 = int32(2147483647)
	if v58&v59 != v59 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L7
L20:
	;
	v94 = F___pthread_rwlock_tryrdlock(m, v29)
	mBase = m.M
	if v94 == int32(10) {
		goto L18
	} else {
		goto L30
	}
L21:
	;
	goto L22
L22:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v70 = base.AtomicRmwCmpxchg32(m, v29, int32(4), v66, v66+int32(1))
	if v66 != v70 {
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v72 = int32(-1)
	v74 = base.AtomicRmwCmpxchg32(m, v29, int32(0), v58, v72)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v77 = F___timedwait(m, v29, v72)
	mBase = m.M
	goto L25
L24:
	;
	goto L23
L25:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v85 = base.AtomicRmwCmpxchg32(m, v29, int32(4), v81, v81-int32(1))
	if v81 != v85 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v77 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if v77 != int32(27) {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	goto L20
L30:
	;
	goto L19
L31:
	;
	goto L2
L32:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741864, 0, 4)))
	v115 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(int64(32))%64)))+base.I32_wrap_i64(l1)*int32(31), v114)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v115<<(uint(int32(2))%32))), 0, 4)))
	if v119 != 0 {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v514
	goto L183
L34:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L181
	} else {
		goto L182
	}
L35:
	;
	goto L169
L36:
	;
	if v130 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L37:
	;
	v121 = v119
	goto L40
L38:
	;
	goto L39
L39:
	;
	v130 = int32(0)
	goto L36
L40:
	;
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8)))
	if l1 == v122 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	v130 = v121
	goto L36
L43:
	;
	goto L44
L44:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
	if v124 != 0 {
		v121 = v124
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L41
L46:
	;
	goto L49
L47:
	;
	goto L48
L48:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 38, 1))))
	if v170&int32(128) != 0 {
		v244 = v4
		v246 = int32(0)
		goto L65
	} else {
		goto L66
	}
L49:
	;
	v133 = int32(18741824)
	goto L53
L52:
	;
	goto L35
L53:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v145 = int32(1)
	v149 = v144 & int32(2147483647)
	if v149 != v145 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v156 != 0 {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	v152 = v144 - v145
	goto L57
L56:
	;
	v152 = int32(0)
	goto L57
L57:
	;
	if v149 != int32(2147483647) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v156 = v152
	goto L60
L59:
	;
	v156 = int32(0)
	goto L60
L60:
	;
	v158 = base.AtomicRmwCmpxchg32(m, v133, int32(0), v144, v156)
	if v158 != v144 {
		goto L53
	} else {
		goto L61
	}
L61:
	;
	goto L54
L62:
	;
	goto L52
L63:
	;
	v160 = int32(0)
	if base.B2i32(v143 == v160)&base.B2i32(v160 <= v144) != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	F___wasilibc_futex_wake_wasix(m, v133, v149)
	mBase = m.M
	goto L62
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v246
	goto L90
L66:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 49, 1))))
	if v174&int32(8) != 0 {
		v244 = v4
		v246 = int32(0)
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4)))
	v178 = int32(47)
	v179 = F___strchrnul(m, v177, v178)
	mBase = m.M
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	if v181 == v178 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v185 != 0 {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	v185 = v179
	goto L71
L70:
	;
	v185 = int32(0)
	goto L71
L71:
	;
	goto L68
L72:
	;
	v188 = v185 - v177
	goto L74
L73:
	;
	v188 = int32(0)
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 844, 4))) = v188
	if v188 == int32(0) {
		v239 = v4
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v242 = base.AtomicRmwAdd32(m, v130, int32(352), int32(1))
	v244 = v239
	v246 = v130
	goto L65
L76:
	;
	v195 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587088), int32(0), 4)))))
	if v195&int32(-65537) != 0 {
		v244 = v4
		v246 = int32(-1)
		goto L65
	} else {
		goto L77
	}
L77:
	;
	goto L78
L78:
	;
	v206 = F__ZNK12dict_table_t10parse_nameILb1EEEbRA193_cS2_PmS3_(m, v130, v14+int32(640), v14+int32(432), v14+int32(844), v14+int32(428))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	if v225 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L80:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L34
	} else {
		goto L85
	}
L81:
	;
	if v206 == int32(0) {
		v239 = v4
		goto L75
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(-1)
	v214 = int32(2)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v14, v214, v14+int32(640), v14+int32(432), int32(1), v214, int32(8705287), int32(1175))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L80
	} else {
		goto L83
	}
L83:
	;
	v225 = F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m, l2, v14)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L80
	} else {
		goto L84
	}
L84:
	;
	goto L79
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v235 != 0 {
		v239 = v235
		goto L75
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v244 = int32(0)
	v246 = int32(-1)
	goto L65
L89:
	;
	goto L88
L90:
	;
	v248 = int32(18741824)
	goto L94
L91:
	;
	if v244 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L93:
	;
	goto L91
L94:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v260 = int32(1)
	v264 = v259 & int32(2147483647)
	if v264 != v260 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v271 != 0 {
		goto L103
	} else {
		goto L104
	}
L96:
	;
	v267 = v259 - v260
	goto L98
L97:
	;
	v267 = int32(0)
	goto L98
L98:
	;
	if v264 != int32(2147483647) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v271 = v267
	goto L101
L100:
	;
	v271 = int32(0)
	goto L101
L101:
	;
	v273 = base.AtomicRmwCmpxchg32(m, v248, int32(0), v259, v271)
	if v273 != v259 {
		goto L94
	} else {
		goto L102
	}
L102:
	;
	goto L95
L103:
	;
	goto L93
L104:
	;
	v275 = int32(0)
	if base.B2i32(v258 == v275)&base.B2i32(v275 <= v259) != 0 {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	F___wasilibc_futex_wake_wasix(m, v248, v264)
	mBase = m.M
	goto L103
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v416 | int32(1)
	goto L31
L107:
	;
	if v431 != 0 {
		goto L149
	} else {
		goto L150
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v244
	goto L31
L109:
	;
	v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 46, 2))))
	if v286&int32(16368) == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 92, 4)))
	if v291 == int32(0) {
		goto L108
	} else {
		goto L111
	}
L111:
	;
	v298 = v291
	goto L112
L112:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 25, 1))))
	if v305&int32(32) == int32(0) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v317 = F__ZNK12dict_table_t10parse_nameILb0EEEbRA193_cS2_PmS3_(m, v246, v14, v14+int32(640), v14+int32(432), v14+int32(844))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L34
	} else {
		goto L118
	}
L114:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 60, 4)))
	if v310 != 0 {
		v298 = v310
		goto L112
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	goto L113
L117:
	;
	goto L108
L118:
	;
	if v317 == int32(0) {
		goto L108
	} else {
		goto L119
	}
L119:
	;
	v321 = m.G1
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(372))), 0, 4)))
	goto L120
L120:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 432, 4)))
	v327 = v14 + int32(640)
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 844, 4)))
	v329 = m.G0
	v331 = v329 - int32(48)
	m.G0 = v331
	goto L121
L121:
	;
	v334 = v331 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = v324
	v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 8, 8))) = v340
	goto L125
L122:
	;
	v412 = int32(0)
	if v403 == v412 {
		goto L135
	} else {
		goto L136
	}
L123:
	;
	m.ExcPending = 0
	m.G0 = v331
	F__ZSt9terminatev(m)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L34
	} else {
		goto L134
	}
L124:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 20, 4)))
	v370 = F_alloc_root(m, v368, int32(1304))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L123
	} else {
		goto L131
	}
L125:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 2128, 4)))
	goto L127
L127:
	;
	v349 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 24, 4))) = v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 20, 4))) = int32(32800)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 16, 4))) = v347
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 380, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 384, 4)))
	if v354|v355 == v349 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 388, 4)))
	v362 = base.B2i32(v359 != int32(0))
	goto L130
L129:
	;
	v362 = int32(1)
	goto L130
L130:
	;
	v363 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 32, 4))) = v363
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 30, 2))) = uint16(v363)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 28, 1))) = uint8(v362)
	goto L124
L131:
	;
	base.MemoryFill(m, v370, int32(0), int32(1304))
	v375 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 556, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 48, 4))) = v328
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 44, 4))) = v327
	v381 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 28, 8))) = base.I64_extend_i32_u(v327) | base.I64_extend_i32_u(v328)<<(uint(v381)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 20, 8))) = base.I64_extend_i32_u(v14) | base.I64_extend_i32_u(v325)<<(uint(v381)%64)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v370+int32(756), int32(2), v14, v327, v375, int32(1), int32(8595252), int32(2687))
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L123
	} else {
		goto L132
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 772, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 736, 4))) = int32(65536)
	v403 = F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m, v324, v370, v334)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L123
	} else {
		goto L133
	}
L133:
	;
	goto L122
L134:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L135:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 148, 4)))
	v416 = v415
	goto L137
L136:
	;
	v416 = v412
	goto L137
L137:
	;
	m.G0 = v331 + int32(48)
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v416 != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 392, 4)))
	if v421 == int32(0) {
		goto L106
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	v438 = base.AtomicRmwSub32(m, v420, int32(352), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(-1)
	goto L108
L141:
	;
	goto L142
L142:
	;
	v425 = v420 + int32(280)
	v427 = int32(0)
	v431 = base.AtomicRmwCmpxchg32(m, v425, v427, v427, int32(2147483647))
	goto L146
L145:
	;
	goto L107
L146:
	;
	goto L148
L148:
	;
	goto L145
L149:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v425)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L34
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 392, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 44, 4))) = v416
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 392, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 48, 8))) = int64(0)
	goto L153
L152:
	;
	goto L151
L153:
	;
	goto L157
L154:
	;
	goto L106
L156:
	;
	goto L154
L157:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 4, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	v471 = int32(1)
	v475 = v470 & int32(2147483647)
	if v475 != v471 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	if v482 != 0 {
		goto L166
	} else {
		goto L167
	}
L159:
	;
	v478 = v470 - v471
	goto L161
L160:
	;
	v478 = int32(0)
	goto L161
L161:
	;
	if v475 != int32(2147483647) {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v482 = v478
	goto L164
L163:
	;
	v482 = int32(0)
	goto L164
L164:
	;
	v484 = base.AtomicRmwCmpxchg32(m, v425, int32(0), v470, v482)
	if v484 != v470 {
		goto L157
	} else {
		goto L165
	}
L165:
	;
	goto L158
L166:
	;
	goto L156
L167:
	;
	v486 = int32(0)
	if base.B2i32(v469 == v486)&base.B2i32(v486 <= v470) != 0 {
		goto L166
	} else {
		goto L168
	}
L168:
	;
	F___wasilibc_futex_wake_wasix(m, v425, v475)
	mBase = m.M
	goto L166
L169:
	;
	v502 = int32(0)
	v506 = base.AtomicRmwCmpxchg32(m, int32(18741824), v502, v502, int32(2147483647))
	goto L173
L170:
	;
	if v506 != 0 {
		goto L176
	} else {
		goto L177
	}
L172:
	;
	goto L170
L173:
	;
	goto L175
L175:
	;
	goto L172
L176:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L34
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v514 = F__Z21dict_load_table_on_idy17dict_err_ignore_t(m, l1, int32(1))
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L34
	} else {
		goto L180
	}
L179:
	;
	goto L178
L180:
	;
	goto L33
L181:
	;
	return
L182:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L183:
	;
	v534 = int32(18741824)
	goto L187
L184:
	;
	if v514 != 0 {
		goto L1
	} else {
		goto L199
	}
L186:
	;
	goto L184
L187:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v546 = int32(1)
	v550 = v545 & int32(2147483647)
	if v550 != v546 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	if v557 != 0 {
		goto L196
	} else {
		goto L197
	}
L189:
	;
	v553 = v545 - v546
	goto L191
L190:
	;
	v553 = int32(0)
	goto L191
L191:
	;
	if v550 != int32(2147483647) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v557 = v553
	goto L194
L193:
	;
	v557 = int32(0)
	goto L194
L194:
	;
	v559 = base.AtomicRmwCmpxchg32(m, v534, int32(0), v545, v557)
	if v559 != v545 {
		goto L187
	} else {
		goto L195
	}
L195:
	;
	goto L188
L196:
	;
	goto L186
L197:
	;
	v561 = int32(0)
	if base.B2i32(v544 == v561)&base.B2i32(v561 <= v545) != 0 {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	F___wasilibc_futex_wake_wasix(m, v534, v550)
	mBase = m.M
	goto L196
L199:
	;
	goto L31
}
