package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Item_cache_decimal7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v2 != 0 {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			return int64(0)
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
			v17 = F__ZNK10my_decimal11to_longlongEb(m, l0+int32(108), v16)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int64(0)
			} else {
				return v17
			}
		}
	} else {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 876, 4)))
		v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int64(0)
		} else {
			if v5 != 0 {
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v11 != 0 {
					return int64(0)
				} else {
					v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
					v17 = F__ZNK10my_decimal11to_longlongEb(m, l0+int32(108), v16)
					mBase = m.M
					v18 = m.ExcPending
					if v18 != 0 {
						return int64(0)
					} else {
						return v17
					}
				}
			} else {
				return int64(0)
			}
		}
	}
}
func F__ZN18Item_cache_wrapper17save_org_in_fieldEP5FieldPFiS1_S1_E(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 184, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, l0, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZN18Item_cache_wrapper21field_for_view_updateEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 712, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN18Item_cache_wrapper25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v3 | int32(32)
	if base.Ui32(v3) <= base.Ui32(int32(31)) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(8651299)
	} else {
	}
	return int32(0)
}
func F__ZN18Item_cache_wrapper8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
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
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v11 == int32(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 332, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, v14, l1, l2, l3)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v80 = v17
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v80)
			m.G0 = v9 + int32(16)
			return v80
		}
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
		v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v23 == int32(0) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 824, 4)))
				m.T0[v31].(func(*base.Module, int32, int32))(m, v27, l0+int32(96))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
					m.T0[v36].(func(*base.Module, int32))(m, v34)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
						v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, v40, v9+int32(12))
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							if v45 != int32(1) {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 868, 4)))
								m.T0[v60].(func(*base.Module, int32, int32))(m, v57, v58)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 876, 4)))
									v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v63)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										return int32(0)
									} else {
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
										v72 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, v68, v69)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return int32(0)
										} else {
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 332, 4)))
											v77 = m.T0[v76].(func(*base.Module, int32, int32, int32, int32) int32)(m, v74, l1, l2, l3)
											mBase = m.M
											v78 = m.ExcPending
											if v78 != 0 {
												return int32(0)
											} else {
												v80 = v77
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v80)
												m.G0 = v9 + int32(16)
												return v80
											}
										}
									}
								}
							} else {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								if v49 == int32(0) {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 868, 4)))
									m.T0[v60].(func(*base.Module, int32, int32))(m, v57, v58)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 876, 4)))
										v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v63)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											return int32(0)
										} else {
											v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
											v72 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, v68, v69)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												return int32(0)
											} else {
												v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 332, 4)))
												v77 = m.T0[v76].(func(*base.Module, int32, int32, int32, int32) int32)(m, v74, l1, l2, l3)
												mBase = m.M
												v78 = m.ExcPending
												if v78 != 0 {
													return int32(0)
												} else {
													v80 = v77
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v80)
													m.G0 = v9 + int32(16)
													return v80
												}
											}
										}
									}
								} else {
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 332, 4)))
									v54 = m.T0[v53].(func(*base.Module, int32, int32, int32, int32) int32)(m, v49, l1, l2, l3)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										v80 = v54
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v80)
										m.G0 = v9 + int32(16)
										return v80
									}
								}
							}
						}
					}
				}
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
				v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, v40, v9+int32(12))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					if v45 != int32(1) {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 868, 4)))
						m.T0[v60].(func(*base.Module, int32, int32))(m, v57, v58)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 876, 4)))
							v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v63)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
								v72 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, v68, v69)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 332, 4)))
									v77 = m.T0[v76].(func(*base.Module, int32, int32, int32, int32) int32)(m, v74, l1, l2, l3)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v80 = v77
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v80)
										m.G0 = v9 + int32(16)
										return v80
									}
								}
							}
						}
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						if v49 == int32(0) {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 868, 4)))
							m.T0[v60].(func(*base.Module, int32, int32))(m, v57, v58)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 876, 4)))
								v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v63)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
									v72 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, v68, v69)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 332, 4)))
										v77 = m.T0[v76].(func(*base.Module, int32, int32, int32, int32) int32)(m, v74, l1, l2, l3)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											v80 = v77
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v80)
											m.G0 = v9 + int32(16)
											return v80
										}
									}
								}
							}
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 332, 4)))
							v54 = m.T0[v53].(func(*base.Module, int32, int32, int32, int32) int32)(m, v49, l1, l2, l3)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								v80 = v54
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v80)
								m.G0 = v9 + int32(16)
								return v80
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN18Item_char_typecast26fix_length_and_dec_genericEv(m *base.Module, l0 int32) {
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
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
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
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 232, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		if v9 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v40 = v13
			v42 = int32(1)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v17
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			if v17 == int32(0) {
				v40 = v19
				v42 = int32(1)
			} else {
				v23 = int32(1)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4)))
				if base.Ui32(v23) < base.Ui32(v24) {
					v40 = v19
					v42 = v23
				} else {
					v27 = int32(18521900)
					v29 = int32(16)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v29)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v29)), 0, 4)))
					v40 = v19
					v42 = base.B2i32(v17 != v27) & base.B2i32(v31 != v34) & base.B2i32(v19 != v27)
				}
			}
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))) = uint8(v42)
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
		v48 = base.B2i32(v40 == int32(18521900))
		if v40 == int32(18521900) {
			v49 = int32(2)
		} else {
			v49 = int32(4)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v49
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v40
		if v44&int32(4096) != 0 {
			v56 = int32(223)
		} else {
			v56 = int32(255)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v56
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		if v58 == int32(-1) {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
			if v40 == int32(18521900) {
				v67 = int32(1)
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 4)))
				v67 = v66
			}
			v68 = base.I32_div_u_s(v63, v67)
			v70 = v68
		} else {
			v70 = v58
		}
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v70 * v71
		v74 = m.G1
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(372))), 0, 4)))
		v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1882, 1))))
		if v78&int32(96) != 0 {
			v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v83 = v81 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v83)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18557348)
		return
	}
}
func F__ZN18Item_char_typecast5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int64
	_ = v70
	var v75 int32
	_ = v75
	var v81 int64
	_ = v81
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v12 = F__ZN6String6appendEPKcm(m, l1, int32(8897171), int32(5))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 296, 4)))
		m.T0[v17].(func(*base.Module, int32, int32, int32))(m, v15, l1, l2)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			v22 = F__ZN6String6appendEPKcm(m, l1, int32(8536261), int32(8))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				if v24 != int32(-1) {
					v27 = base.I64_extend_i32_u(v24)
					v33 = m.G0
					v35 = v33 - int32(80)
					if int64(0) <= v27 {
					} else {
					}
					if v27 != int64(0) {
						v54 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 1))) = uint8(v54)
						v57 = v35 - int32(-64)
						if base.Ui64(int64(2147483648)) <= base.Ui64(v27) {
							v60 = v27
							v63 = v57
							for {
								v68 = v63 - int32(1)
								v70 = base.I64_div_u_s(v60, int64(10))
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v60+v70*int64(4294967286)))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v75)
								if base.Ui64(int64(21474836479)) < base.Ui64(v60) {
									v60 = v70
									v63 = v68
									continue
								} else {
									break
								}
								break
							}
							if base.Ui64(v60) < base.Ui64(int64(10)) {
								v112 = v68
							} else {
								v81 = v70
								v84 = v68
								v91 = base.I32_wrap_i64(v81)
								v92 = v84
								for {
									v97 = v92 - int32(1)
									v99 = base.I32_div_u_s(v91, int32(10))
									v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v99*int32(246)+v91)&int32(255))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v105)
									if base.Ui32(int32(9)) < base.Ui32(v91) {
										v91 = v99
										v92 = v97
										continue
									} else {
										break
									}
									break
								}
								v112 = v97
							}
						} else {
							v81 = v27
							v84 = v57
							v91 = base.I32_wrap_i64(v81)
							v92 = v84
							for {
								v97 = v92 - int32(1)
								v99 = base.I32_div_u_s(v91, int32(10))
								v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v99*int32(246)+v91)&int32(255))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v105)
								if base.Ui32(int32(9)) < base.Ui32(v91) {
									v91 = v99
									v92 = v97
									continue
								} else {
									break
								}
								break
							}
							v112 = v97
						}
						v120 = v8 - int32(1)
						v121 = v112
						for {
							v125 = int32(1)
							v126 = v120 + v125
							v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v127)
							if v127 != 0 {
								v120 = v126
								v121 = v121 + v125
								continue
							} else {
								break
							}
							break
						}
						v133 = v126
					} else {
						v48 = int32(48)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v48)
						v133 = v8 + int32(1)
					}
					v138 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 31, 1))) = uint8(v138)
					v143 = F__ZN6String6appendEPKcm(m, l1, v8+int32(31), int32(1))
					mBase = m.M
					v144 = m.ExcPending
					if v144 != 0 {
						return
					} else {
						v146 = F__ZN6String6appendEPKcm(m, l1, v8, v133-v8)
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							return
						} else {
							v148 = int32(41)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 31, 1))) = uint8(v148)
							v153 = F__ZN6String6appendEPKcm(m, l1, v8+int32(31), int32(1))
							mBase = m.M
							v154 = m.ExcPending
							if v154 != 0 {
								return
							} else {
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								if v156 == int32(0) {
									v182 = int32(41)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v182)
									v185 = F__ZN6String6appendEPKcm(m, l1, v8, int32(1))
									mBase = m.M
									v186 = m.ExcPending
									if v186 != 0 {
										return
									} else {
										m.G0 = v8 + int32(32)
										return
									}
								} else {
									v161 = F__ZN6String6appendEPKcm(m, l1, int32(8918111), int32(9))
									mBase = m.M
									v162 = m.ExcPending
									if v162 != 0 {
										return
									} else {
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
										v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 16, 4)))
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 20, 4)))
										v166 = F__ZN6String6appendEPKcm(m, l1, v164, v165)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return
										} else {
											v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
											if v168 == int32(18521900) {
												v182 = int32(41)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v182)
												v185 = F__ZN6String6appendEPKcm(m, l1, v8, int32(1))
												mBase = m.M
												v186 = m.ExcPending
												if v186 != 0 {
													return
												} else {
													m.G0 = v8 + int32(32)
													return
												}
											} else {
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4)))
												if v171&int32(16) == int32(0) {
													v182 = int32(41)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v182)
													v185 = F__ZN6String6appendEPKcm(m, l1, v8, int32(1))
													mBase = m.M
													v186 = m.ExcPending
													if v186 != 0 {
														return
													} else {
														m.G0 = v8 + int32(32)
														return
													}
												} else {
													v178 = F__ZN6String6appendEPKcm(m, l1, int32(8412759), int32(7))
													mBase = m.M
													v179 = m.ExcPending
													if v179 != 0 {
														return
													} else {
														v182 = int32(41)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v182)
														v185 = F__ZN6String6appendEPKcm(m, l1, v8, int32(1))
														mBase = m.M
														v186 = m.ExcPending
														if v186 != 0 {
															return
														} else {
															m.G0 = v8 + int32(32)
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
				} else {
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
					if v156 == int32(0) {
						v182 = int32(41)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v182)
						v185 = F__ZN6String6appendEPKcm(m, l1, v8, int32(1))
						mBase = m.M
						v186 = m.ExcPending
						if v186 != 0 {
							return
						} else {
							m.G0 = v8 + int32(32)
							return
						}
					} else {
						v161 = F__ZN6String6appendEPKcm(m, l1, int32(8918111), int32(9))
						mBase = m.M
						v162 = m.ExcPending
						if v162 != 0 {
							return
						} else {
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 16, 4)))
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 20, 4)))
							v166 = F__ZN6String6appendEPKcm(m, l1, v164, v165)
							mBase = m.M
							v167 = m.ExcPending
							if v167 != 0 {
								return
							} else {
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								if v168 == int32(18521900) {
									v182 = int32(41)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v182)
									v185 = F__ZN6String6appendEPKcm(m, l1, v8, int32(1))
									mBase = m.M
									v186 = m.ExcPending
									if v186 != 0 {
										return
									} else {
										m.G0 = v8 + int32(32)
										return
									}
								} else {
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4)))
									if v171&int32(16) == int32(0) {
										v182 = int32(41)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v182)
										v185 = F__ZN6String6appendEPKcm(m, l1, v8, int32(1))
										mBase = m.M
										v186 = m.ExcPending
										if v186 != 0 {
											return
										} else {
											m.G0 = v8 + int32(32)
											return
										}
									} else {
										v178 = F__ZN6String6appendEPKcm(m, l1, int32(8412759), int32(7))
										mBase = m.M
										v179 = m.ExcPending
										if v179 != 0 {
											return
										} else {
											v182 = int32(41)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v182)
											v185 = F__ZN6String6appendEPKcm(m, l1, v8, int32(1))
											mBase = m.M
											v186 = m.ExcPending
											if v186 != 0 {
												return
											} else {
												m.G0 = v8 + int32(32)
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
func F__ZN18Item_char_typecastC2EP3THDP4ItemjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int64
	_ = v12
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v37, v37__h uint64
	_, _ = v37, v37__h
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v6 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = v6
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = v8
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v6)
	v12 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v24 = v22 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v24)
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4))) = v8
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v26)
	v30 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 148, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 136, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16672836)
	v37, v37__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v5, int32(152), v37, v37__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 168, 2))) = uint16(v8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 172, 1))) = uint8(v8)
	return v5
}
func F__ZN18Item_default_value11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4)))
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 200, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			v15 = v14
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
			if v16 != 0 {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 102, 1))))
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
				v22 = v17 & v18
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 506, 1))))
				v22 = v21
			}
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v22 != v23))
			if v22 != 0 {
				v31 = v23
				return v31
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
				v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, v15, l1)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = v29
					return v31
				}
			}
		}
	} else {
		v15 = v6
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
		if v16 != 0 {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 102, 1))))
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v22 = v17 & v18
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 506, 1))))
			v22 = v21
		}
		v23 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v22 != v23))
		if v22 != 0 {
			v31 = v23
			return v31
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, v15, l1)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = v29
				return v31
			}
		}
	}
}
func F__ZN18Item_default_value15val_bool_resultEv(m *base.Module, l0 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 200, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v5)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			if v14 != 0 {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 102, 1))))
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
				v20 = v15 & v16
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 506, 1))))
				v20 = v19
			}
			v21 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v20 != v21))
			if v20 != 0 {
				v29 = v21
				return v29
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 124, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v13)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v29 = v27
					return v29
				}
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
		if v14 != 0 {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 102, 1))))
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v20 = v15 & v16
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 506, 1))))
			v20 = v19
		}
		v21 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v20 != v21))
		if v20 != 0 {
			v29 = v21
			return v29
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 124, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v13)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = v27
				return v29
			}
		}
	}
}
func F__ZN18Item_default_value26register_field_in_read_mapEPv(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v51 int32
	_ = v51
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if l1 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
		if l1 != v11 {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			if v30 == int32(0) {
				v51 = v3
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
				if l1 != v33 {
					v51 = v3
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100, 2))))
					v42 = v36 + int32(base.Ui32(v37)>>(uint(int32(3))%32))&int32(8184)
					v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8))) = v43 | int64(1)<<(uint(base.I64_extend_i32_u(v37))%64)
					v51 = v3
				}
			}
			m.G0 = v8 + int32(16)
			return v51
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4)))
			if v13 == int32(0) {
				v51 = v3
				m.G0 = v8 + int32(16)
				return v51
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
				if v16 == int32(0) {
					v51 = v3
					m.G0 = v8 + int32(16)
					return v51
				} else {
					v19 = int64(4294967784)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v19
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 408, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v19
					v26 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, v16, v8, l1, int32(1))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v51 = v26
						m.G0 = v8 + int32(16)
						return v51
					}
				}
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4)))
		if v13 == int32(0) {
			v51 = v3
			m.G0 = v8 + int32(16)
			return v51
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			if v16 == int32(0) {
				v51 = v3
				m.G0 = v8 + int32(16)
				return v51
			} else {
				v19 = int64(4294967784)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v19
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 408, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v19
				v26 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, v16, v8, l1, int32(1))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					v51 = v26
					m.G0 = v8 + int32(16)
					return v51
				}
			}
		}
	}
}
func F__ZN18Item_default_value32check_field_expression_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 396, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4))) = v12
		return int32(0)
	}
}
func F__ZN18Item_default_value4walkEM4ItemFbPvES1_h(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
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
	var v42 int32
	_ = v42
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v16 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v15
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 408, 4)))
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v21
		v24 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32) int32)(m, v16, v12, l2, l3)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v24 != 0 {
				v42 = int32(1)
				m.G0 = v12 + int32(16)
				return v42
			} else {
				v30 = int32(1)
				v32 = l0 + v14>>(uint(v30)%32)
				if v14&v30 != 0 {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v15)), 0, 4)))
					v38 = v37
				} else {
					v38 = v15
				}
				v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, v32, l2)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					v42 = v39
					m.G0 = v12 + int32(16)
					return v42
				}
			}
		}
	} else {
		v30 = int32(1)
		v32 = l0 + v14>>(uint(v30)%32)
		if v14&v30 != 0 {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v15)), 0, 4)))
			v38 = v37
		} else {
			v38 = v15
		}
		v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, v32, l2)
		mBase = m.M
		v40 = m.ExcPending
		if v40 != 0 {
			return int32(0)
		} else {
			v42 = v39
			m.G0 = v12 + int32(16)
			return v42
		}
	}
}
func F__ZN18Item_func_boundary11Transporter10start_lineEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8))) = int64(4294967296)
	return int32(0)
}
func F__ZN18Item_func_envelope7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14, v14__h uint64
	_, _ = v14, v14__h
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
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v74 int32
	_ = v74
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
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 float64
	_ = v88
	var v89 float64
	_ = v89
	var v91 float64
	_ = v91
	var v92 float64
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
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
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 float64
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 float64
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 float64
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 float64
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 float64
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 float64
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 float64
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 float64
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 float64
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 float64
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(18521900)
	v14, v14__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(28), v14, v14__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 2))) = uint16(v3)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 148, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, v20, v10+int32(24))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		v263 = int32(m.ExcTag)
		v264 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
		if v267 == int32(1) {
			v270 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v270)
			v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
			F_my_free(m, v272)
			mBase = m.M
			v274 = m.ExcPending
			if v274 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v282 = m.ExcPending
				if v282 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v263)
					m.ExcVals[0] = uint64(v264)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v263)
				m.ExcVals[0] = uint64(v264)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))))
		if v29 == int32(0) {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
			v36 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v10+int32(12), v34, v35)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				v263 = int32(m.ExcTag)
				v264 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
				if v267 == int32(1) {
					v270 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v270)
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
					F_my_free(m, v272)
					mBase = m.M
					v274 = m.ExcPending
					if v274 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v282 = m.ExcPending
						if v282 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v263)
							m.ExcVals[0] = uint64(v264)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v263)
						m.ExcVals[0] = uint64(v264)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v36 == int32(0)))
				if v36 != 0 {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v47 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
					v52 = int32(4)
					v56 = F__ZN13Binary_string7reserveEmm(m, l1+v52, v52, int32(512))
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						v263 = int32(m.ExcTag)
						v264 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
						if v267 == int32(1) {
							v270 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v270)
							v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
							F_my_free(m, v272)
							mBase = m.M
							v274 = m.ExcPending
							if v274 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v282 = m.ExcPending
								if v282 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v263)
									m.ExcVals[0] = uint64(v264)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v263)
								m.ExcVals[0] = uint64(v264)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v56 != 0 {
							v287 = v47
							v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
							if v291 == int32(1) {
								v294 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v294)
								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
								F_my_free(m, v296)
								mBase = m.M
								v298 = m.ExcPending
								if v298 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v304 = m.ExcPending
									if v304 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v10 + int32(48)
									return v287
								}
							} else {
								m.G0 = v10 + int32(48)
								return v287
							}
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v59)), 0, 4))) = v46
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v62 + int32(4)
							v66 = m.G0
							v68 = v66 - int32(48)
							m.G0 = v68
							v70, v70__h = 0xffefffffffffffff, 0xffefffffffffffff
							base.Simd_p_v128_store(m, v68, int32(32), v70, v70__h)
							v73, v73__h = 0x7fefffffffffffff, 0x7fefffffffffffff
							v74 = int32(16)
							base.Simd_p_v128_store(m, v68, v74, v73, v73__h)
							v76 = int32(1)
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 4)))
							v83 = m.T0[v82].(func(*base.Module, int32, int32, int32) int32)(m, v36, v68+v74, v68+int32(12))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								v263 = int32(m.ExcTag)
								v264 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
								if v267 == int32(1) {
									v270 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v270)
									v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
									F_my_free(m, v272)
									mBase = m.M
									v274 = m.ExcPending
									if v274 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v282 = m.ExcPending
										if v282 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v263)
											m.ExcVals[0] = uint64(v264)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v263)
										m.ExcVals[0] = uint64(v264)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v83 != 0 {
									v253 = v76
									m.G0 = v68 + int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v253)
									if v253 != 0 {
										v286 = int32(0)
									} else {
										v286 = l1
									}
									v287 = v286
									v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
									if v291 == int32(1) {
										v294 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v294)
										v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
										F_my_free(m, v296)
										mBase = m.M
										v298 = m.ExcPending
										if v298 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v304 = m.ExcPending
											if v304 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v10 + int32(48)
											return v287
										}
									} else {
										m.G0 = v10 + int32(48)
										return v287
									}
								} else {
									v86 = l1 + int32(4)
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v88 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
									v89 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 8)))
									if base.F64_le(v88, v89) != 0 {
										v91 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 8)))
										v92 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 8)))
										if base.F64_le(v91, v92) != 0 {
											v128 = F__ZN13Binary_string11realloc_rawEm(m, v86, v87+int32(94))
											mBase = m.M
											v129 = m.ExcPending
											if v129 != 0 {
												v263 = int32(m.ExcTag)
												v264 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
												if v267 == int32(1) {
													v270 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v270)
													v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
													F_my_free(m, v272)
													mBase = m.M
													v274 = m.ExcPending
													if v274 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v282 = m.ExcPending
														if v282 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v263)
															m.ExcVals[0] = uint64(v264)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													{
														m.ExcTag = uint32(v263)
														m.ExcVals[0] = uint64(v264)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												if v128 != 0 {
													v253 = v76
												} else {
													v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v134 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+v87+int32(93))), 0, 1))) = uint8(v134)
													v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v137 = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v136 + v137
													v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v140)), 0, 1))) = uint8(v137)
													v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v145)), 0, 4))) = int32(3)
													v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v150 = int32(4)
													v151 = v149 + v150
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v151
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v151)), 0, 4))) = v137
													v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v159 = v157 + v150
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v159
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v159)), 0, 4))) = int32(5)
													v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v167 = v165 + v150
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v167
													v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v171 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v167)), 0, 8))) = v171
													v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v174 = int32(8)
													v175 = v173 + v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v175
													v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v179 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+v175)), 0, 8))) = v179
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v183 = v181 + v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v187 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v183)), 0, 8))) = v187
													v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v191 = v189 + v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v191
													v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v195 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+v191)), 0, 8))) = v195
													v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v199 = v197 + v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v199
													v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v203 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v199)), 0, 8))) = v203
													v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v207 = v205 + v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v207
													v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v211 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+v207)), 0, 8))) = v211
													v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v215 = v213 + v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v215
													v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v219 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v215)), 0, 8))) = v219
													v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v223 = v221 + v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v223
													v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v227 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+v223)), 0, 8))) = v227
													v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v231 = v229 + v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v231
													v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v235 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v231)), 0, 8))) = v235
													v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v239 = v237 + v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v239
													v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v243 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 8)))
													*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v239)), 0, 8))) = v243
													v248 = v174
													v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v248 + v249
													v253 = int32(0)
												}
												m.G0 = v68 + int32(48)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v253)
												if v253 != 0 {
													v286 = int32(0)
												} else {
													v286 = l1
												}
												v287 = v286
												v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
												if v291 == int32(1) {
													v294 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v294)
													v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
													F_my_free(m, v296)
													mBase = m.M
													v298 = m.ExcPending
													if v298 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v304 = m.ExcPending
														if v304 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v10 + int32(48)
														return v287
													}
												} else {
													m.G0 = v10 + int32(48)
													return v287
												}
											}
										} else {
											v96 = F__ZN13Binary_string11realloc_rawEm(m, v86, v87+int32(10))
											mBase = m.M
											v97 = m.ExcPending
											if v97 != 0 {
												v263 = int32(m.ExcTag)
												v264 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
												if v267 == int32(1) {
													v270 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v270)
													v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
													F_my_free(m, v272)
													mBase = m.M
													v274 = m.ExcPending
													if v274 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v282 = m.ExcPending
														if v282 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v263)
															m.ExcVals[0] = uint64(v264)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													{
														m.ExcTag = uint32(v263)
														m.ExcVals[0] = uint64(v264)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												if v96 != 0 {
													v253 = v76
												} else {
													v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v102 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v87+int32(9))), 0, 1))) = uint8(v102)
													v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v105 = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v104 + v105
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v108)), 0, 1))) = uint8(v105)
													v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v113)), 0, 4))) = int32(7)
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													v118 = int32(4)
													v119 = v117 + v118
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v119
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v119)), 0, 4))) = v102
													v248 = v118
													v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v248 + v249
													v253 = int32(0)
												}
												m.G0 = v68 + int32(48)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v253)
												if v253 != 0 {
													v286 = int32(0)
												} else {
													v286 = l1
												}
												v287 = v286
												v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
												if v291 == int32(1) {
													v294 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v294)
													v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
													F_my_free(m, v296)
													mBase = m.M
													v298 = m.ExcPending
													if v298 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v304 = m.ExcPending
														if v304 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v10 + int32(48)
														return v287
													}
												} else {
													m.G0 = v10 + int32(48)
													return v287
												}
											}
										}
									} else {
										v96 = F__ZN13Binary_string11realloc_rawEm(m, v86, v87+int32(10))
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											v263 = int32(m.ExcTag)
											v264 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
											if v267 == int32(1) {
												v270 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v270)
												v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
												F_my_free(m, v272)
												mBase = m.M
												v274 = m.ExcPending
												if v274 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v282 = m.ExcPending
													if v282 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v263)
														m.ExcVals[0] = uint64(v264)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v263)
													m.ExcVals[0] = uint64(v264)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											if v96 != 0 {
												v253 = v76
											} else {
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v102 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v87+int32(9))), 0, 1))) = uint8(v102)
												v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												v105 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v104 + v105
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v108)), 0, 1))) = uint8(v105)
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v113)), 0, 4))) = int32(7)
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												v118 = int32(4)
												v119 = v117 + v118
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v119
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v119)), 0, 4))) = v102
												v248 = v118
												v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v248 + v249
												v253 = int32(0)
											}
											m.G0 = v68 + int32(48)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v253)
											if v253 != 0 {
												v286 = int32(0)
											} else {
												v286 = l1
											}
											v287 = v286
											v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
											if v291 == int32(1) {
												v294 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v294)
												v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
												F_my_free(m, v296)
												mBase = m.M
												v298 = m.ExcPending
												if v298 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v304 = m.ExcPending
													if v304 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v10 + int32(48)
													return v287
												}
											} else {
												m.G0 = v10 + int32(48)
												return v287
											}
										}
									}
								}
							}
						}
					}
				} else {
					v287 = int32(0)
					v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
					if v291 == int32(1) {
						v294 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v294)
						v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
						F_my_free(m, v296)
						mBase = m.M
						v298 = m.ExcPending
						if v298 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v304 = m.ExcPending
							if v304 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(48)
							return v287
						}
					} else {
						m.G0 = v10 + int32(48)
						return v287
					}
				}
			}
		} else {
			v42 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v42)
			v287 = int32(0)
			v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))))
			if v291 == int32(1) {
				v294 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 1))) = uint8(v294)
				v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
				F_my_free(m, v296)
				mBase = m.M
				v298 = m.ExcPending
				if v298 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v304 = m.ExcPending
					if v304 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 + int32(48)
					return v287
				}
			} else {
				m.G0 = v10 + int32(48)
				return v287
			}
		}
	}
}
func F__ZN18Item_func_interval5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v21 int32
	_ = v21
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 860, 4)))
	m.T0[v12].(func(*base.Module, int32, int32))(m, v7+int32(8), l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		v17 = F__ZN6String6appendEPKcm(m, l1, v15, v16)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m, l0, l1, int32(0), l2)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				m.G0 = v7 + int32(16)
				return
			}
		}
	}
}
func F__ZN18Item_func_issimple18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(2)
	v5 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v5)
	return v5
}
func F__ZN18Item_func_simplifyD0Ev(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F__ZN18Item_func_simplifyD2Ev(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZN18Item_func_unsigned5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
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
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v6 = F__ZN6String6appendEPKcm(m, l1, int32(8897171), int32(5))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 296, 4)))
		m.T0[v11].(func(*base.Module, int32, int32, int32))(m, v9, l1, l2)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			v16 = F__ZN6String6appendEPKcm(m, l1, int32(8882238), int32(13))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZN18Item_func_yearweek7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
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
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v175 int64
	_ = v175
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1884, 1))))
	if v19&int32(4) != 0 {
		v22 = int32(64)
	} else {
		v22 = int32(32)
	}
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(8), v14, v16, v22|int32(25165824))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int64(0)
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4)))
		if v29 == int32(0) {
			v32 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = int32(1)
			v42 = v7 + int32(8)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 132, 4)))
			v47 = m.T0[v46].(func(*base.Module, int32) int64)(m, v44)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int64(0)
			} else {
				v49 = base.I32_wrap_i64(v47)
				v52 = int32(2)
				v54 = int32(4)
				v57 = int32(6)
				v58 = v49&int32(5) ^ v49<<(uint(v52)%32)&v54 ^ v57
				v60 = v7 + int32(44)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
				v70 = F_calc_daynr(m, v67, v68, v69)
				mBase = m.M
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				v72 = int32(1)
				v74 = F_calc_daynr(m, v71, v72, v72)
				mBase = m.M
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v75
				v83 = base.I32_rem_s(v74-v58&v72+v57, int32(7))
				v85 = v58 & v54
				v87 = v58 & v52
				v89 = int32(base.Ui32(v87) >> (uint(v72) % 32))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
				if v90 != v72 {
					v119 = v89
					v120 = v83
					v121 = v74
					v122 = v120 - v121
					if v85 != 0 {
						v129 = base.B2i32(v120 == int32(0))
					} else {
						v129 = base.B2i32(base.Ui32(v120) < base.Ui32(int32(4)))
					}
					if v129 != 0 {
						v130 = v122
					} else {
						v130 = v122 - int32(7)
					}
					v131 = v130 + v70
					if v119 == int32(0) {
						v155 = base.I32_div_u_s(v131, int32(7))
						v162 = v155 + int32(1)
						v167 = v162
					} else {
						if base.Ui32(v131) < base.Ui32(int32(364)) {
							v155 = base.I32_div_u_s(v131, int32(7))
							v162 = v155 + int32(1)
							v167 = v162
						} else {
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
							v137 = F_calc_days_in_year(m, v136)
							mBase = m.M
							v140 = base.I32_rem_u_s(v137+v120, int32(7))
							if v85 != 0 {
								v145 = base.B2i32(v140 == int32(0))
							} else {
								v145 = base.B2i32(base.Ui32(v140) < base.Ui32(int32(4)))
							}
							if v145 != int32(1) {
								v155 = base.I32_div_u_s(v131, int32(7))
								v162 = v155 + int32(1)
								v167 = v162
							} else {
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								v149 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v148 + v149
								v167 = v149
							}
						}
					}
				} else {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
					if base.Ui32(int32(7)-v83) < base.Ui32(v93) {
						v119 = v89
						v120 = v83
						v121 = v74
						v122 = v120 - v121
						if v85 != 0 {
							v129 = base.B2i32(v120 == int32(0))
						} else {
							v129 = base.B2i32(base.Ui32(v120) < base.Ui32(int32(4)))
						}
						if v129 != 0 {
							v130 = v122
						} else {
							v130 = v122 - int32(7)
						}
						v131 = v130 + v70
						if v119 == int32(0) {
							v155 = base.I32_div_u_s(v131, int32(7))
							v162 = v155 + int32(1)
							v167 = v162
						} else {
							if base.Ui32(v131) < base.Ui32(int32(364)) {
								v155 = base.I32_div_u_s(v131, int32(7))
								v162 = v155 + int32(1)
								v167 = v162
							} else {
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								v137 = F_calc_days_in_year(m, v136)
								mBase = m.M
								v140 = base.I32_rem_u_s(v137+v120, int32(7))
								if v85 != 0 {
									v145 = base.B2i32(v140 == int32(0))
								} else {
									v145 = base.B2i32(base.Ui32(v140) < base.Ui32(int32(4)))
								}
								if v145 != int32(1) {
									v155 = base.I32_div_u_s(v131, int32(7))
									v162 = v155 + int32(1)
									v167 = v162
								} else {
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
									v149 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v148 + v149
									v167 = v149
								}
							}
						}
					} else {
						if v87 == int32(0) {
							v99 = int32(0)
							if v85 != 0 {
								v104 = base.B2i32(v83 == v99)
							} else {
								v104 = base.B2i32(base.Ui32(v83) < base.Ui32(int32(4)))
							}
							if v104 != int32(1) {
								v162 = v99
								v167 = v162
							} else {
								v107 = int32(1)
								v108 = v75 - v107
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v108
								v110 = F_calc_days_in_year(m, v108)
								mBase = m.M
								v116 = base.I32_rem_u_s(v83-v110+int32(371), int32(7))
								v119 = v107
								v120 = v116
								v121 = v74 - v110
								v122 = v120 - v121
								if v85 != 0 {
									v129 = base.B2i32(v120 == int32(0))
								} else {
									v129 = base.B2i32(base.Ui32(v120) < base.Ui32(int32(4)))
								}
								if v129 != 0 {
									v130 = v122
								} else {
									v130 = v122 - int32(7)
								}
								v131 = v130 + v70
								if v119 == int32(0) {
									v155 = base.I32_div_u_s(v131, int32(7))
									v162 = v155 + int32(1)
									v167 = v162
								} else {
									if base.Ui32(v131) < base.Ui32(int32(364)) {
										v155 = base.I32_div_u_s(v131, int32(7))
										v162 = v155 + int32(1)
										v167 = v162
									} else {
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										v137 = F_calc_days_in_year(m, v136)
										mBase = m.M
										v140 = base.I32_rem_u_s(v137+v120, int32(7))
										if v85 != 0 {
											v145 = base.B2i32(v140 == int32(0))
										} else {
											v145 = base.B2i32(base.Ui32(v140) < base.Ui32(int32(4)))
										}
										if v145 != int32(1) {
											v155 = base.I32_div_u_s(v131, int32(7))
											v162 = v155 + int32(1)
											v167 = v162
										} else {
											v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
											v149 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v148 + v149
											v167 = v149
										}
									}
								}
							}
						} else {
							v107 = int32(1)
							v108 = v75 - v107
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v108
							v110 = F_calc_days_in_year(m, v108)
							mBase = m.M
							v116 = base.I32_rem_u_s(v83-v110+int32(371), int32(7))
							v119 = v107
							v120 = v116
							v121 = v74 - v110
							v122 = v120 - v121
							if v85 != 0 {
								v129 = base.B2i32(v120 == int32(0))
							} else {
								v129 = base.B2i32(base.Ui32(v120) < base.Ui32(int32(4)))
							}
							if v129 != 0 {
								v130 = v122
							} else {
								v130 = v122 - int32(7)
							}
							v131 = v130 + v70
							if v119 == int32(0) {
								v155 = base.I32_div_u_s(v131, int32(7))
								v162 = v155 + int32(1)
								v167 = v162
							} else {
								if base.Ui32(v131) < base.Ui32(int32(364)) {
									v155 = base.I32_div_u_s(v131, int32(7))
									v162 = v155 + int32(1)
									v167 = v162
								} else {
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
									v137 = F_calc_days_in_year(m, v136)
									mBase = m.M
									v140 = base.I32_rem_u_s(v137+v120, int32(7))
									if v85 != 0 {
										v145 = base.B2i32(v140 == int32(0))
									} else {
										v145 = base.B2i32(base.Ui32(v140) < base.Ui32(int32(4)))
									}
									if v145 != int32(1) {
										v155 = base.I32_div_u_s(v131, int32(7))
										v162 = v155 + int32(1)
										v167 = v162
									} else {
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										v149 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v148 + v149
										v167 = v149
									}
								}
							}
						}
					}
				}
				v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
				v175 = base.I64_extend_i32_u(v167 + v168*int32(100))
				m.G0 = v7 + int32(48)
				return v175
			}
		} else {
			v37 = base.B2i32(v29 != int32(1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v37)
			if v29 != int32(1) {
				v175 = int64(0)
				m.G0 = v7 + int32(48)
				return v175
			} else {
				v42 = v7 + int32(8)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 132, 4)))
				v47 = m.T0[v46].(func(*base.Module, int32) int64)(m, v44)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int64(0)
				} else {
					v49 = base.I32_wrap_i64(v47)
					v52 = int32(2)
					v54 = int32(4)
					v57 = int32(6)
					v58 = v49&int32(5) ^ v49<<(uint(v52)%32)&v54 ^ v57
					v60 = v7 + int32(44)
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
					v70 = F_calc_daynr(m, v67, v68, v69)
					mBase = m.M
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
					v72 = int32(1)
					v74 = F_calc_daynr(m, v71, v72, v72)
					mBase = m.M
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v75
					v83 = base.I32_rem_s(v74-v58&v72+v57, int32(7))
					v85 = v58 & v54
					v87 = v58 & v52
					v89 = int32(base.Ui32(v87) >> (uint(v72) % 32))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
					if v90 != v72 {
						v119 = v89
						v120 = v83
						v121 = v74
						v122 = v120 - v121
						if v85 != 0 {
							v129 = base.B2i32(v120 == int32(0))
						} else {
							v129 = base.B2i32(base.Ui32(v120) < base.Ui32(int32(4)))
						}
						if v129 != 0 {
							v130 = v122
						} else {
							v130 = v122 - int32(7)
						}
						v131 = v130 + v70
						if v119 == int32(0) {
							v155 = base.I32_div_u_s(v131, int32(7))
							v162 = v155 + int32(1)
							v167 = v162
						} else {
							if base.Ui32(v131) < base.Ui32(int32(364)) {
								v155 = base.I32_div_u_s(v131, int32(7))
								v162 = v155 + int32(1)
								v167 = v162
							} else {
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								v137 = F_calc_days_in_year(m, v136)
								mBase = m.M
								v140 = base.I32_rem_u_s(v137+v120, int32(7))
								if v85 != 0 {
									v145 = base.B2i32(v140 == int32(0))
								} else {
									v145 = base.B2i32(base.Ui32(v140) < base.Ui32(int32(4)))
								}
								if v145 != int32(1) {
									v155 = base.I32_div_u_s(v131, int32(7))
									v162 = v155 + int32(1)
									v167 = v162
								} else {
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
									v149 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v148 + v149
									v167 = v149
								}
							}
						}
					} else {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
						if base.Ui32(int32(7)-v83) < base.Ui32(v93) {
							v119 = v89
							v120 = v83
							v121 = v74
							v122 = v120 - v121
							if v85 != 0 {
								v129 = base.B2i32(v120 == int32(0))
							} else {
								v129 = base.B2i32(base.Ui32(v120) < base.Ui32(int32(4)))
							}
							if v129 != 0 {
								v130 = v122
							} else {
								v130 = v122 - int32(7)
							}
							v131 = v130 + v70
							if v119 == int32(0) {
								v155 = base.I32_div_u_s(v131, int32(7))
								v162 = v155 + int32(1)
								v167 = v162
							} else {
								if base.Ui32(v131) < base.Ui32(int32(364)) {
									v155 = base.I32_div_u_s(v131, int32(7))
									v162 = v155 + int32(1)
									v167 = v162
								} else {
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
									v137 = F_calc_days_in_year(m, v136)
									mBase = m.M
									v140 = base.I32_rem_u_s(v137+v120, int32(7))
									if v85 != 0 {
										v145 = base.B2i32(v140 == int32(0))
									} else {
										v145 = base.B2i32(base.Ui32(v140) < base.Ui32(int32(4)))
									}
									if v145 != int32(1) {
										v155 = base.I32_div_u_s(v131, int32(7))
										v162 = v155 + int32(1)
										v167 = v162
									} else {
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										v149 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v148 + v149
										v167 = v149
									}
								}
							}
						} else {
							if v87 == int32(0) {
								v99 = int32(0)
								if v85 != 0 {
									v104 = base.B2i32(v83 == v99)
								} else {
									v104 = base.B2i32(base.Ui32(v83) < base.Ui32(int32(4)))
								}
								if v104 != int32(1) {
									v162 = v99
									v167 = v162
								} else {
									v107 = int32(1)
									v108 = v75 - v107
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v108
									v110 = F_calc_days_in_year(m, v108)
									mBase = m.M
									v116 = base.I32_rem_u_s(v83-v110+int32(371), int32(7))
									v119 = v107
									v120 = v116
									v121 = v74 - v110
									v122 = v120 - v121
									if v85 != 0 {
										v129 = base.B2i32(v120 == int32(0))
									} else {
										v129 = base.B2i32(base.Ui32(v120) < base.Ui32(int32(4)))
									}
									if v129 != 0 {
										v130 = v122
									} else {
										v130 = v122 - int32(7)
									}
									v131 = v130 + v70
									if v119 == int32(0) {
										v155 = base.I32_div_u_s(v131, int32(7))
										v162 = v155 + int32(1)
										v167 = v162
									} else {
										if base.Ui32(v131) < base.Ui32(int32(364)) {
											v155 = base.I32_div_u_s(v131, int32(7))
											v162 = v155 + int32(1)
											v167 = v162
										} else {
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
											v137 = F_calc_days_in_year(m, v136)
											mBase = m.M
											v140 = base.I32_rem_u_s(v137+v120, int32(7))
											if v85 != 0 {
												v145 = base.B2i32(v140 == int32(0))
											} else {
												v145 = base.B2i32(base.Ui32(v140) < base.Ui32(int32(4)))
											}
											if v145 != int32(1) {
												v155 = base.I32_div_u_s(v131, int32(7))
												v162 = v155 + int32(1)
												v167 = v162
											} else {
												v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
												v149 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v148 + v149
												v167 = v149
											}
										}
									}
								}
							} else {
								v107 = int32(1)
								v108 = v75 - v107
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v108
								v110 = F_calc_days_in_year(m, v108)
								mBase = m.M
								v116 = base.I32_rem_u_s(v83-v110+int32(371), int32(7))
								v119 = v107
								v120 = v116
								v121 = v74 - v110
								v122 = v120 - v121
								if v85 != 0 {
									v129 = base.B2i32(v120 == int32(0))
								} else {
									v129 = base.B2i32(base.Ui32(v120) < base.Ui32(int32(4)))
								}
								if v129 != 0 {
									v130 = v122
								} else {
									v130 = v122 - int32(7)
								}
								v131 = v130 + v70
								if v119 == int32(0) {
									v155 = base.I32_div_u_s(v131, int32(7))
									v162 = v155 + int32(1)
									v167 = v162
								} else {
									if base.Ui32(v131) < base.Ui32(int32(364)) {
										v155 = base.I32_div_u_s(v131, int32(7))
										v162 = v155 + int32(1)
										v167 = v162
									} else {
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										v137 = F_calc_days_in_year(m, v136)
										mBase = m.M
										v140 = base.I32_rem_u_s(v137+v120, int32(7))
										if v85 != 0 {
											v145 = base.B2i32(v140 == int32(0))
										} else {
											v145 = base.B2i32(base.Ui32(v140) < base.Ui32(int32(4)))
										}
										if v145 != int32(1) {
											v155 = base.I32_div_u_s(v131, int32(7))
											v162 = v155 + int32(1)
											v167 = v162
										} else {
											v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
											v149 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v148 + v149
											v167 = v149
										}
									}
								}
							}
						}
					}
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
					v175 = base.I64_extend_i32_u(v167 + v168*int32(100))
					m.G0 = v7 + int32(48)
					return v175
				}
			}
		}
	}
}
func F__ZN18Item_trigger_field22set_required_privilegeEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	if l1 != 0 {
		v5 = int64(5)
	} else {
		v5 = int64(4)
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v5
	return
}
func F__ZN18Item_trigger_field30get_settable_routine_parameterEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = int32(0)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))))
	if v4 != 0 {
		v5 = v2
	} else {
		v5 = l0
	}
	if v4 != 0 {
		v8 = v2
	} else {
		v8 = v5 + int32(176)
	}
	return v8
}
func F__ZN18Item_trigger_field7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v6 != 0 {
		v34 = int32(0)
		return v34
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		if v8 != 0 {
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 102, 1))))
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
			v14 = v9 & v10
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 506, 1))))
			v14 = v13
		}
		v16 = v14 & int32(255)
		v17 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v16 != v17))
		if v16 != 0 {
			v34 = v17
			return v34
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v21
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
			v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, v23, l1, l0+int32(28))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v34 = v28
				return v34
			}
		}
	}
}
func F__ZN18Item_trigger_field8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 float64
	_ = v20
	var v23 int32
	_ = v23
	var v26 float64
	_ = v26
	v3 = float64(0)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v4 != 0 {
		v26 = v3
		return v26
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
		if v6 != 0 {
			v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 102, 1))))
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
			v12 = v7 & v8
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 506, 1))))
			v12 = v11
		}
		v14 = v12 & int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v14 != int32(0)))
		if v14 != 0 {
			v26 = v3
			return v26
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32) float64)(m, v5)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return float64(0)
			} else {
				v26 = v20
				return v26
			}
		}
	}
}
