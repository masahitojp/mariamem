package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL29btr_index_rec_validate_reportPKhS0_PK12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v64 int64
	_ = v64
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	v10 = m.G0
	v12 = v10 - int32(160)
	m.G0 = v12
	v15 = v12 + int32(16)
	base.MemoryFill(m, v15, int32(0), int32(140))
	v21 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v15)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(8917510)
		v27 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v21, v12+int32(8))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			v112 = int32(m.ExcTag)
			v113 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			F__ZN2ib4infoD2Ev(m, v21)
			mBase = m.M
			v117 = m.ExcPending
			if v117 != 0 {
			} else {
				{
					m.ExcTag = uint32(v112)
					m.ExcVals[0] = uint64(v113)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v31 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v27, l2+int32(12))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				v112 = int32(m.ExcTag)
				v113 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				F__ZN2ib4infoD2Ev(m, v21)
				mBase = m.M
				v117 = m.ExcPending
				if v117 != 0 {
				} else {
					{
						m.ExcTag = uint32(v112)
						m.ExcVals[0] = uint64(v113)
						m.ExcPending = 1
					}
				}
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(8924826)
				v37 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v31, v12+int32(8))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					v112 = int32(m.ExcTag)
					v113 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F__ZN2ib4infoD2Ev(m, v21)
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
					} else {
						{
							m.ExcTag = uint32(v112)
							m.ExcVals[0] = uint64(v113)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					v42 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v37, v39+int32(12))
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						v112 = int32(m.ExcTag)
						v113 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						F__ZN2ib4infoD2Ev(m, v21)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
						} else {
							{
								m.ExcTag = uint32(v112)
								m.ExcVals[0] = uint64(v113)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(8925752)
						v48 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v42, v12+int32(8))
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							v112 = int32(m.ExcTag)
							v113 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZN2ib4infoD2Ev(m, v21)
							mBase = m.M
							v117 = m.ExcPending
							if v117 != 0 {
							} else {
								{
									m.ExcTag = uint32(v112)
									m.ExcVals[0] = uint64(v113)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 4))))
							v51 = int64(56)
							v53 = int64(65280)
							v58 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
							v60 = v58 << (uint(int64(32)) % 64)
							v61 = v60 | v50
							v62 = int64(16711680)
							v64 = int64(24)
							v66 = int64(4278190080)
							v68 = int64(8)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v50<<(uint(v51)%64) | v50&v53<<(uint(int64(40))%64) | (v61&v62<<(uint(v64)%64) | v61&v66<<(uint(v68)%64)) | (v58<<(uint(v64)%64)&v66 | v58<<(uint(v68)%64)&v62 | (int64(base.Ui64(v58)>>(uint(v68)%64))&v53 | int64(base.Ui64(v60)>>(uint(v51)%64))))
							v93 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v48, v12+int32(8))
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								v112 = int32(m.ExcTag)
								v113 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZN2ib4infoD2Ev(m, v21)
								mBase = m.M
								v117 = m.ExcPending
								if v117 != 0 {
								} else {
									{
										m.ExcTag = uint32(v112)
										m.ExcVals[0] = uint64(v113)
										m.ExcPending = 1
									}
								}
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4))) = int32(8918160)
								v99 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v93, v12+int32(156))
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									v112 = int32(m.ExcTag)
									v113 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZN2ib4infoD2Ev(m, v21)
									mBase = m.M
									v117 = m.ExcPending
									if v117 != 0 {
									} else {
										{
											m.ExcTag = uint32(v112)
											m.ExcVals[0] = uint64(v113)
											m.ExcPending = 1
										}
									}
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4))) = l1 - l0
									v105 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v99, v12+int32(156))
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										v112 = int32(m.ExcTag)
										v113 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZN2ib4infoD2Ev(m, v21)
										mBase = m.M
										v117 = m.ExcPending
										if v117 != 0 {
										} else {
											{
												m.ExcTag = uint32(v112)
												m.ExcVals[0] = uint64(v113)
												m.ExcPending = 1
											}
										}
										return
									} else {
										F__ZN2ib4infoD2Ev(m, v21)
										mBase = m.M
										v120 = m.ExcPending
										if v120 != 0 {
											return
										} else {
											m.G0 = v12 + int32(160)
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
func F__ZL29build_bitmap_for_nested_joinsP4ListI10TABLE_LISTEj(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v6 != 0 {
		v7 = v6
		v8 = l1
		v10 = v5
		for {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 600, 4)))
			if v11 == int32(0) {
				v55 = v8
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
				if v14 == int32(1) {
					v55 = v8
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 4)))
					if v17 != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = int64(1) << (uint(base.I64_extend_i32_u(v8)) % 64)
						v24 = v8 + int32(1)
					} else {
						v24 = v8
					}
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
					if v28 != 0 {
						v29 = v28
						v30 = v24
						v32 = v27
						for {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 600, 4)))
							if v33 == int32(0) {
								v48 = v30
							} else {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 40, 4)))
								if v36 == int32(1) {
									v48 = v30
								} else {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 4)))
									if v39 != 0 {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 48, 8))) = int64(1) << (uint(base.I64_extend_i32_u(v30)) % 64)
										v46 = v30 + int32(1)
									} else {
										v46 = v30
									}
									v47 = F__ZL29build_bitmap_for_nested_joinsP4ListI10TABLE_LISTEj(m, v33, v46)
									mBase = m.M
									v48 = v47
								}
							}
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
							if v50 != 0 {
								v29 = v50
								v30 = v48
								v32 = v49
								continue
							} else {
								break
							}
							break
						}
						v52 = v48
					} else {
						v52 = v24
					}
					v55 = v52
				}
			}
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
			if v57 != 0 {
				v7 = v57
				v8 = v55
				v10 = v56
				continue
			} else {
				break
			}
			break
		}
		v59 = v55
	} else {
		v59 = l1
	}
	return v59
}
func F__ZL29json_find_overlap_with_scalarP16st_json_engine_tS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 float64
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 float64
	_ = v40
	var v41 int32
	_ = v41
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
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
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
	var v89 int32
	_ = v89
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if int32(3) <= v10 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v89
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v10 != v13 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if v10 != int32(2) {
		v89 = v3
		goto L1
	} else {
		goto L14
	}
L5:
	;
	v89 = v3
	goto L1
L6:
	;
	goto L7
L7:
	;
	switch v10 - int32(3) {
	case 0:
		goto L8
	case 1:
		goto L9
	default:
		v89 = int32(1)
		goto L1
	}
L8:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v53 = F_json_string_compare(m, v46, v47, v48, v49, v50, v51, v52)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L10
	} else {
		goto L13
	}
L9:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 72, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v18, v19, v20, v8+int32(12), v8+int32(8))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v31, v32, v33, v8+int32(12), v8+int32(8))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v89 = base.F64_lt(base.F64_abs(base.F64_sub(v27, v40)), float64(1e-12))
	goto L1
L13:
	;
	v89 = base.B2i32(v53 == int32(0))
	goto L1
L14:
	;
	v59 = F_json_scan_next(m, l1)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	if v59 != 0 {
		v89 = v3
		goto L1
	} else {
		goto L16
	}
L16:
	;
	goto L17
L17:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v66 != 0 {
		v89 = v3
		goto L1
	} else {
		goto L19
	}
L18:
	;
	v89 = v3
	goto L1
L19:
	;
	v67 = F_json_read_value(m, l1)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	if v67 != 0 {
		v89 = v3
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v69 == v70 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v72 = F__ZL29json_find_overlap_with_scalarP16st_json_engine_tS0_(m, l0, l1)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L10
	} else {
		goto L25
	}
L23:
	;
	v76 = v69
	goto L24
L24:
	;
	if v76 <= int32(2) {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	if v72 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v89 = int32(1)
	goto L1
L27:
	;
	goto L28
L28:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v76 = v75
	goto L24
L29:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v80 = F_json_skip_to_level(m, l1, v79)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L10
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v82 = F_json_scan_next(m, l1)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L10
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	if v82 == int32(0) {
		goto L17
	} else {
		goto L34
	}
L34:
	;
	goto L18
}
func F__ZL29set_global_from_ddl_log_entryPK16st_ddl_log_entry(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500948, 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v11)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))) = uint8(v13)
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))) = uint8(v15)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v17
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 2))) = uint16(v19)
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 8))) = v21
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 18, 8))) = v23
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 26, 8))) = v25
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 34, 8))) = v27
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500968, 0, 4)))
	v32 = v30 - int32(42)
	if v32 != 0 {
		base.MemoryFill(m, v10+int32(42), int32(0), v32)
	} else {
	}
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v39 = v10 + v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v42 = v40 + int32(1)
	if base.Ui32(v30+v42+int32(2)) <= base.Ui32(v38) {
		v47 = v10 + v30
		v49 = v47 + int32(2)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v40)
		if v40 == int32(0) {
		} else {
			if v40 == int32(0) {
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				base.MemoryCopy(m, v49, v55, v40)
			}
		}
		v60 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v40+int32(2))), 0, 1))) = uint8(v60)
		v64 = v49 + v42
	} else {
		v64 = v39
	}
	v66 = v64 + int32(2)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v70 = v66 + v67 + int32(1)
	if base.Ui32(v70) <= base.Ui32(v39) {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v67)
		if v67 == int32(0) {
		} else {
			if v67 == int32(0) {
			} else {
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				base.MemoryCopy(m, v66, v77, v67)
			}
		}
		v82 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v64+int32(2))), 0, 1))) = uint8(v82)
		v84 = v70
	} else {
		v84 = v39
	}
	v86 = v84 + int32(2)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v90 = v86 + v87 + int32(1)
	if base.Ui32(v90) <= base.Ui32(v39) {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))) = uint16(v87)
		if v87 == int32(0) {
		} else {
			if v87 == int32(0) {
			} else {
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				base.MemoryCopy(m, v86, v97, v87)
			}
		}
		v102 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v84+int32(2))), 0, 1))) = uint8(v102)
		v104 = v90
	} else {
		v104 = v39
	}
	v106 = v104 + int32(2)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v110 = v106 + v107 + int32(1)
	if base.Ui32(v110) <= base.Ui32(v39) {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 2))) = uint16(v107)
		if v107 == int32(0) {
		} else {
			if v107 == int32(0) {
			} else {
				v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				base.MemoryCopy(m, v106, v117, v107)
			}
		}
		v122 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v104+int32(2))), 0, 1))) = uint8(v122)
		v124 = v110
	} else {
		v124 = v39
	}
	v126 = v124 + int32(2)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v130 = v126 + v127 + int32(1)
	if base.Ui32(v130) <= base.Ui32(v39) {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 2))) = uint16(v127)
		if v127 == int32(0) {
		} else {
			if v127 == int32(0) {
			} else {
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				base.MemoryCopy(m, v126, v137, v127)
			}
		}
		v142 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v124+int32(2))), 0, 1))) = uint8(v142)
		v144 = v130
	} else {
		v144 = v39
	}
	v146 = v144 + int32(2)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v150 = v146 + v147 + int32(1)
	if base.Ui32(v150) <= base.Ui32(v39) {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 2))) = uint16(v147)
		if v147 == int32(0) {
		} else {
			if v147 == int32(0) {
			} else {
				v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				base.MemoryCopy(m, v146, v157, v147)
			}
		}
		v162 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v144+int32(2))), 0, 1))) = uint8(v162)
		v164 = v150
	} else {
		v164 = v39
	}
	v166 = v164 + int32(2)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v170 = v166 + v167 + int32(1)
	if base.Ui32(v170) <= base.Ui32(v39) {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))) = uint16(v167)
		if v167 == int32(0) {
		} else {
			if v167 == int32(0) {
			} else {
				v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				base.MemoryCopy(m, v166, v177, v167)
			}
		}
		v182 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v164+int32(2))), 0, 1))) = uint8(v182)
		v184 = v170
	} else {
		v184 = v39
	}
	v186 = v184 + int32(2)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v190 = v186 + v187 + int32(1)
	if base.Ui32(v190) <= base.Ui32(v39) {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 2))) = uint16(v187)
		if v187 == int32(0) {
		} else {
			if v187 == int32(0) {
			} else {
				v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				base.MemoryCopy(m, v186, v197, v187)
			}
		}
		v202 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v184+int32(2))), 0, 1))) = uint8(v202)
		v204 = v190
	} else {
		v204 = v39
	}
	v205 = v39 - v204
	if v205 != 0 {
		base.MemoryFill(m, v204, int32(0), v205)
	} else {
	}
	return
}
