package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7ha_heap10drop_tableEPKc(m *base.Module, l0 int32, l1 int32) {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 316, 1))) = uint8(v5)
	v7 = F__ZN7handler8ha_closeEv(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__ZN7ha_heap14index_read_mapEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v8 = F_heap_rkey(m, v6, l1, v7, l2, l3, l4)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN7ha_heap16records_in_rangeEjPK12st_key_rangeS2_P13st_page_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v50 int64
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v75 int64
	_ = v75
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v84 int64
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int64
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int64
	_ = v108
	var v110 int64
	_ = v110
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4)))
	v14 = v11 + l1*int32(120)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	if v15 == int32(1) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v19 = m.G0
		v21 = v19 - int32(16)
		m.G0 = v21
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = l1
		v28 = v24 + l1*int32(464)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(5)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v29
		v34 = v28 + int32(112)
		if l2 != 0 {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v38 = F_hp_rb_pack_key(m, v28, v35, v36, v37)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int64(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v38
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				v47 = F_tree_record_pos(m, v34, v43, v44, v21+int32(4))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int64(0)
				} else {
					v50 = v47
					if l3 != 0 {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
						v54 = F_hp_rb_pack_key(m, v28, v51, v52, v53)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int64(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v54
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
							v61 = F_tree_record_pos(m, v34, v57, v58, v21+int32(4))
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int64(0)
							} else {
								v66 = v61
								v67 = int64(-1)
								if v50 == v67 {
									v79 = v67
								} else {
									if v66 == int64(-1) {
										v79 = v67
									} else {
										if v50 == v66 {
											v75 = int64(1)
										} else {
											v75 = v66 - v50
										}
										if base.Ui64(v50) <= base.Ui64(v66) {
											v78 = v75
										} else {
											v78 = int64(0)
										}
										v79 = v78
									}
								}
								m.G0 = v21 + int32(16)
								return v79
							}
						}
					} else {
						v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 376, 4))))
						v66 = v63 + int64(1)
						v67 = int64(-1)
						if v50 == v67 {
							v79 = v67
						} else {
							if v66 == int64(-1) {
								v79 = v67
							} else {
								if v50 == v66 {
									v75 = int64(1)
								} else {
									v75 = v66 - v50
								}
								if base.Ui64(v50) <= base.Ui64(v66) {
									v78 = v75
								} else {
									v78 = int64(0)
								}
								v79 = v78
							}
						}
						m.G0 = v21 + int32(16)
						return v79
					}
				}
			}
		} else {
			v50 = int64(0)
			if l3 != 0 {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
				v54 = F_hp_rb_pack_key(m, v28, v51, v52, v53)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int64(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v54
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
					v61 = F_tree_record_pos(m, v34, v57, v58, v21+int32(4))
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int64(0)
					} else {
						v66 = v61
						v67 = int64(-1)
						if v50 == v67 {
							v79 = v67
						} else {
							if v66 == int64(-1) {
								v79 = v67
							} else {
								if v50 == v66 {
									v75 = int64(1)
								} else {
									v75 = v66 - v50
								}
								if base.Ui64(v50) <= base.Ui64(v66) {
									v78 = v75
								} else {
									v78 = int64(0)
								}
								v79 = v78
							}
						}
						m.G0 = v21 + int32(16)
						return v79
					}
				}
			} else {
				v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 376, 4))))
				v66 = v63 + int64(1)
				v67 = int64(-1)
				if v50 == v67 {
					v79 = v67
				} else {
					if v66 == int64(-1) {
						v79 = v67
					} else {
						if v50 == v66 {
							v75 = int64(1)
						} else {
							v75 = v66 - v50
						}
						if base.Ui64(v50) <= base.Ui64(v66) {
							v78 = v75
						} else {
							v78 = int64(0)
						}
						v79 = v78
					}
				}
				m.G0 = v21 + int32(16)
				return v79
			}
		}
	} else {
		v84 = int64(-1)
		if l2 == int32(0) {
			v110 = v84
		} else {
			if l3 == int32(0) {
				v110 = v84
			} else {
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				if v89 != v90 {
					v110 = v84
				} else {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					if v89 != v92 {
						v110 = v84
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
						if v94 != 0 {
							v110 = v84
						} else {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
							if v95 != int32(3) {
								v110 = v84
							} else {
								v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
								if base.Ui64(v98) < base.Ui64(int64(2)) {
									v110 = v98
								} else {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
									v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v102<<(uint(int32(2))%32)-int32(4))), 0, 4))))
									v110 = v108
								}
							}
						}
					}
				}
			}
		}
		return v110
	}
}
func F__ZN7ha_heap18index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v8 = F_heap_rkey(m, v7, l1, l2, l3, l4, l5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN7ha_heap5cloneEPKcP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v7 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v5, l2, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 184, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 476, 4)))
			v17 = int32(0)
			v19 = F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m, v7, v11, v14, v15, int32(2), v17, v17)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				if v19 == int32(0) {
					v26 = v7
				} else {
					v26 = int32(0)
				}
				return v26
			}
		} else {
			v26 = int32(0)
			return v26
		}
	}
}
func F__ZN7ha_heap5extraE17ha_extra_function(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v75 int32
	_ = v75
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	switch l1 - int32(5) {
	case 0:
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4))) = v14 & int32(-5)
		v75 = int32(0)
	case 1:
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4))) = v19 | int32(4)
		v75 = int32(0)
	default:
		v75 = int32(0)
	case 19:
		v8 = int64(-4294967296)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8))) = v8
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4))) = v14 & int32(-5)
		v75 = int32(0)
	case 25, 26:
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 164, 4)))
		if v25 == int32(0) {
		} else {
			if l1 != int32(30) {
				v32 = int32(0)
				v33 = v24
				v34 = v3
				for {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 84, 4)))
					v36 = v35 + v32
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v37 & int32(-2)
					v44 = v34 + int32(1)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 164, 4)))
					if base.Ui32(v44) < base.Ui32(v46) {
						v32 = v32 + int32(464)
						v33 = v45
						v34 = v44
						continue
					} else {
						break
					}
					break
				}
			} else {
				v50 = int32(0)
				v51 = v24
				v52 = v3
				for {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 84, 4)))
					v54 = v53 + v50
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
					v56 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v55 | v56
					v62 = v52 + v56
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 164, 4)))
					if base.Ui32(v62) < base.Ui32(v64) {
						v50 = v50 + int32(464)
						v51 = v63
						v52 = v62
						continue
					} else {
						break
					}
					break
				}
			}
		}
		v75 = int32(0)
	}
	return v75
}
func F__ZN7ha_heap6createEPKcP5TABLEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 1))))
	v14 = F__ZL27heap_prepare_hp_create_infoP5TABLEbP19st_heap_create_info(m, l2, base.B2i32(v11 != int32(0)), v9)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 == int32(0) {
			v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 8))) = v20 - base.I64_extend_i32_u(base.B2i32(v20 != int64(0)))
			v30 = F_heap_create(m, l1, v9, l0+int32(1244), v7+int32(-1))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				F_my_free(m, v32)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v35 = v30
					m.G0 = v9 - int32(-64)
					return v35
				}
			}
		} else {
			v35 = v14
			m.G0 = v9 - int32(-64)
			return v35
		}
	}
}
func F__ZN7ha_heap8positionEPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 1))))
	if v5&int32(2) != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		v10 = v8
	} else {
		v10 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = v10
	return
}
func F__ZN7ha_tina13external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	if l2 != int32(2) {
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13708, 4)))
		if v6 != int32(1) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 528, 8))) = v10
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13708, 4))) = l2
	return int32(0)
}
func F__ZN7ha_tina16find_current_rowEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v50 int64
	_ = v50
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v87 int64
	_ = v87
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
	var v99 int32
	_ = v99
	var v101 int64
	_ = v101
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int64
	_ = v131
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v163 int64
	_ = v163
	var v181 int64
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v194 int64
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int64
	_ = v247
	var v249 int64
	_ = v249
	var v252 int64
	_ = v252
	var v260 int64
	_ = v260
	var v261 int64
	_ = v261
	var v278 int64
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v289 int64
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int64
	_ = v366
	var v368 int64
	_ = v368
	var v376 int64
	_ = v376
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v403 int64
	_ = v403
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
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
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
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int64
	_ = v439
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v460 int64
	_ = v460
	var v462 int64
	_ = v462
	var v464 int64
	_ = v464
	var v467 int64
	_ = v467
	var v472 int64
	_ = v472
	var v474 int64
	_ = v474
	var v475 int64
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v502 int32
	_ = v502
	var v530 int64
	_ = v530
	var v543 int32
	_ = v543
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 8)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v32 = l0 + int32(13672)
	F_free_root(m, v32, int32(0))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v38 = int32(137)
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 8)))
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 8)))
	if base.Ui64(v40) <= base.Ui64(v39) {
		v543 = v38
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v26 + int32(16)
	return v543
L4:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v43 = int64(1)
	v50 = v39
	goto L5
L5:
	;
	v69 = F__ZN16Transparent_file9get_valueEy(m, v42, v50)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v543 = v38
	goto L3
L7:
	;
	v530 = v50 + int64(1)
	if v40 != v530 {
		v50 = v530
		goto L5
	} else {
		goto L144
	}
L8:
	;
	if v50 == int64(0) {
		v543 = v38
		goto L3
	} else {
		goto L18
	}
L9:
	;
	if v69 == int32(10) {
		v87 = v43
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v73 = F__ZN16Transparent_file9get_valueEy(m, v42, v50)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if v73 != int32(13) {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	if v50 == v40-v43 {
		v87 = v43
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v79 = int64(1)
	v82 = F__ZN16Transparent_file9get_valueEy(m, v42, v50+v79)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	if v82 == int32(10) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v86 = int64(2)
	goto L17
L16:
	;
	v86 = v79
	goto L17
L17:
	;
	v87 = v86
	goto L8
L18:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 340, 4)))
	v94 = int32(1)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if base.Ui32(v96) < base.Ui32(v95) {
		v110 = v94
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 576, 4)))
	if v113 != 0 {
		goto L28
	} else {
		goto L29
	}
L20:
	;
	goto L19
L21:
	;
	v99 = v95
	goto L22
L22:
	;
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
	if v101 == int64(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v110 = int32(0)
	goto L20
L24:
	;
	v105 = v99 + int32(8)
	if base.Ui32(v105) <= base.Ui32(v96) {
		v99 = v105
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	goto L23
L27:
	;
	v110 = v94
	goto L20
L28:
	;
	base.MemoryFill(m, l1, int32(0), v113)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 116, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v118 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v122 = l0 + int32(5428)
	v124 = v30 & int32(1)
	v127 = v117
	v131 = v28
	goto L34
L32:
	;
	goto L33
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 8))) = v50 + v87
	v543 = int32(0)
	goto L3
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5436, 4))) = int32(0)
	v150 = int32(145)
	if base.Ui64(v50) <= base.Ui64(v131) {
		v543 = v150
		goto L3
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v153 = F__ZN16Transparent_file9get_valueEy(m, v152, v131)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L1
	} else {
		goto L38
	}
L37:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	if v110 != 0 {
		goto L109
	} else {
		goto L110
	}
L38:
	;
	if v153 != int32(34) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v163 = v131
	goto L42
L40:
	;
	goto L41
L41:
	;
	v252 = v131 + int64(1)
	if base.Ui64(v50) <= base.Ui64(v252) {
		v376 = v252
		goto L37
	} else {
		goto L69
	}
L42:
	;
	v181 = v163 + int64(1)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v183 = F__ZN16Transparent_file9get_valueEy(m, v182, v163)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L1
	} else {
		goto L48
	}
L44:
	;
	v249 = v247 + int64(1)
	if base.Ui64(v249) < base.Ui64(v50) {
		v163 = v249
		goto L42
	} else {
		goto L68
	}
L45:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 1))) = uint8(v195)
	v243 = F__ZN6String6appendEPKcm(m, v122, v26+int32(12), int32(1))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L1
	} else {
		goto L67
	}
L46:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 15, 1))) = uint8(v183)
	v237 = F__ZN6String6appendEPKcm(m, v122, v26+int32(15), int32(1))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L1
	} else {
		goto L66
	}
L47:
	;
	if v50 != v181 {
		goto L46
	} else {
		goto L64
	}
L48:
	;
	if v183 != int32(92) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if v183&int32(255) != int32(44) {
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if v50 == v181 {
		goto L46
	} else {
		goto L53
	}
L52:
	;
	v376 = v181
	goto L37
L53:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v194 = v163 + int64(1)
	v195 = F__ZN16Transparent_file9get_valueEy(m, v192, v194)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L1
	} else {
		goto L58
	}
L54:
	;
	v217 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 13, 1))) = uint8(v217)
	v222 = F__ZN6String6appendEPKcm(m, v122, v26+int32(13), int32(1))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L1
	} else {
		goto L62
	}
L55:
	;
	if v198 == int32(34) {
		goto L45
	} else {
		goto L61
	}
L56:
	;
	v208 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 11, 1))) = uint8(v208)
	v213 = F__ZN6String6appendEPKcm(m, v122, v26+int32(11), int32(1))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L1
	} else {
		goto L60
	}
L57:
	;
	v201 = int32(13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10, 1))) = uint8(v201)
	v206 = F__ZN6String6appendEPKcm(m, v122, v26+int32(10), int32(1))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L1
	} else {
		goto L59
	}
L58:
	;
	v198 = v195 & int32(255)
	switch v198 - int32(92) {
	case 0:
		goto L45
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21:
		goto L54
	case 18:
		goto L56
	case 22:
		goto L57
	default:
		goto L55
	}
L59:
	;
	v247 = v194
	goto L44
L60:
	;
	v247 = v194
	goto L44
L61:
	;
	goto L54
L62:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 14, 1))) = uint8(v195)
	v228 = F__ZN6String6appendEPKcm(m, v122, v26+int32(14), int32(1))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v247 = v194
	goto L44
L64:
	;
	if v183 == int32(34) {
		v543 = v150
		goto L3
	} else {
		goto L65
	}
L65:
	;
	goto L46
L66:
	;
	v247 = v163
	goto L44
L67:
	;
	v247 = v194
	goto L44
L68:
	;
	v376 = v249
	goto L37
L69:
	;
	v260 = v252
	v261 = v131
	goto L70
L70:
	;
	v278 = v261 + int64(2)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v280 = F__ZN16Transparent_file9get_valueEy(m, v279, v260)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L1
	} else {
		goto L74
	}
L71:
	;
	v376 = v368
	goto L37
L72:
	;
	v368 = v366 + int64(1)
	if base.Ui64(v368) < base.Ui64(v50) {
		v260 = v368
		v261 = v366
		goto L70
	} else {
		goto L107
	}
L73:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 9, 1))) = uint8(v280)
	v361 = F__ZN6String6appendEPKcm(m, v122, v26+int32(9), int32(1))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L1
	} else {
		goto L106
	}
L74:
	;
	if v280 == int32(34) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	if v50 == v278 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	v310 = base.B2i32(v50 == v278)
	if v50 == v278 {
		goto L89
	} else {
		goto L90
	}
L78:
	;
	v376 = v50 - int64(2) + int64(3)
	goto L37
L79:
	;
	goto L80
L80:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v289 = v261 + int64(2)
	v290 = F__ZN16Transparent_file9get_valueEy(m, v287, v289)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L1
	} else {
		goto L81
	}
L81:
	;
	if v290 == int32(44) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v376 = v261 + int64(3)
	goto L37
L83:
	;
	goto L84
L84:
	;
	if v124 == int32(0) {
		goto L73
	} else {
		goto L85
	}
L85:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v299 = F__ZN16Transparent_file9get_valueEy(m, v298, v289)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L1
	} else {
		goto L86
	}
L86:
	;
	if v299 != int32(34) {
		goto L73
	} else {
		goto L87
	}
L87:
	;
	v303 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3, 1))) = uint8(v303)
	v308 = F__ZN6String6appendEPKcm(m, v122, v26+int32(3), int32(1))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L1
	} else {
		goto L88
	}
L88:
	;
	v366 = v289
	goto L72
L89:
	;
	if v50 == v278 {
		v543 = v150
		goto L3
	} else {
		goto L105
	}
L90:
	;
	if v280 != int32(92) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v314 = F__ZN16Transparent_file9get_valueEy(m, v313, v278)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L1
	} else {
		goto L97
	}
L92:
	;
	v342 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7, 1))) = uint8(v342)
	v347 = F__ZN6String6appendEPKcm(m, v122, v26+int32(7), int32(1))
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L1
	} else {
		goto L103
	}
L93:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))) = uint8(v314)
	v340 = F__ZN6String6appendEPKcm(m, v122, v26+int32(6), int32(1))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L1
	} else {
		goto L102
	}
L94:
	;
	if v314 != int32(34) {
		goto L92
	} else {
		goto L100
	}
L95:
	;
	v327 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 5, 1))) = uint8(v327)
	v332 = F__ZN6String6appendEPKcm(m, v122, v26+int32(5), int32(1))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L1
	} else {
		goto L99
	}
L96:
	;
	v320 = int32(13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v320)
	v325 = F__ZN6String6appendEPKcm(m, v122, v26+int32(4), int32(1))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L1
	} else {
		goto L98
	}
L97:
	;
	switch v314&int32(255) - int32(92) {
	case 0:
		goto L93
	default:
		goto L94
	case 18:
		goto L95
	case 22:
		goto L96
	}
L98:
	;
	v366 = v278
	goto L72
L99:
	;
	v366 = v278
	goto L72
L100:
	;
	if v124 != 0 {
		goto L92
	} else {
		goto L101
	}
L101:
	;
	goto L93
L102:
	;
	v366 = v278
	goto L72
L103:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 1))) = uint8(v314)
	v353 = F__ZN6String6appendEPKcm(m, v122, v26+int32(8), int32(1))
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L1
	} else {
		goto L104
	}
L104:
	;
	v366 = v278
	goto L72
L105:
	;
	goto L73
L106:
	;
	v366 = v260
	goto L72
L107:
	;
	goto L71
L108:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	if v502 != 0 {
		v127 = v127 + int32(4)
		v131 = v376
		goto L34
	} else {
		goto L143
	}
L109:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 336, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 100, 2))))
	v403 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+int32(base.Ui32(v397)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if int64(base.Ui64(v403)>>(uint(base.I64_extend_i32_u(v397))%64))&int64(1) == int64(0) {
		goto L108
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 244, 4)))
	v413 = m.T0[v412].(func(*base.Module, int32) int32)(m, v393)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L1
	} else {
		goto L113
	}
L112:
	;
	goto L111
L113:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5432, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5436, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5428, 4)))
	v421 = base.B2i32(v413 == int32(247))
	if v413 == int32(247) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v422 = int32(0)
	goto L116
L115:
	;
	v422 = int32(2)
	goto L116
L116:
	;
	v423 = m.G0
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 12, 4)))
	if v425 != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 10364, 4))) = v422
	goto L122
L118:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 32, 4)))
	v431 = v426
	goto L117
L119:
	;
	goto L120
L120:
	;
	v427 = m.G1
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+int32(372))), 0, 4)))
	goto L121
L121:
	;
	v431 = v430
	goto L117
L122:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 52, 4)))
	v436 = m.T0[v435].(func(*base.Module, int32, int32, int32, int32) int32)(m, v424, v415, v416, v417)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 10364, 4))) = v432
	if v436 != 0 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	v438 = int32(m.ExcTag)
	v439 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v423
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 10364, 4))) = v432
	{
		m.ExcTag = uint32(v438)
		m.ExcVals[0] = uint64(v439)
		m.ExcPending = 1
	}
	goto L1
L125:
	;
	goto L123
L126:
	;
	v446 = v421
	goto L128
L127:
	;
	v446 = int32(1)
	goto L128
L128:
	;
	if v446 == int32(0) {
		v543 = v150
		goto L3
	} else {
		goto L129
	}
L129:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 96, 1))))
	if v450&int32(16) == int32(0) {
		goto L108
	} else {
		goto L130
	}
L130:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 4, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 148, 4)))
	switch v456 - int32(1) {
	case 0:
		goto L137
	case 1:
		goto L136
	case 2:
		goto L135
	case 3:
		goto L134
	default:
		v475 = int64(0)
		goto L132
	case 7:
		goto L133
	}
L131:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 4, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456+v479)), 0, 4)))
	if v481 == int32(0) {
		goto L108
	} else {
		goto L138
	}
L132:
	;
	v478 = base.I32_wrap_i64(v475)
	goto L131
L133:
	;
	v474 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 8)))
	v475 = v474
	goto L132
L134:
	;
	v472 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4))))
	v478 = base.I32_wrap_i64(v472)
	goto L131
L135:
	;
	v464 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 2))))
	v467 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455+int32(2))), 0, 1))))
	v478 = base.I32_wrap_i64(v464 | v467<<(uint(int64(16))%64))
	goto L131
L136:
	;
	v462 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 2))))
	v478 = base.I32_wrap_i64(v462)
	goto L131
L137:
	;
	v460 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 1))))
	v478 = base.I32_wrap_i64(v460)
	goto L131
L138:
	;
	v484 = F_alloc_root(m, v32, v478)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L1
	} else {
		goto L139
	}
L139:
	;
	if v478 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	base.MemoryCopy(m, v484, v481, v478)
	goto L142
L141:
	;
	goto L142
L142:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487+v456)), 0, 4))) = v484
	goto L108
L143:
	;
	goto L35
L144:
	;
	goto L6
}
func F__ZN7ha_tina16init_tina_writerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v16 int32
	_ = v16
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21 int32
	_ = v21
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	v2 = int32(0)
	v5 = int64(0)
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 684, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 696, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 8))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 8))) = v12
	v16 = int32(510)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v16)
	v18, v18__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v8, int32(18), v18, v18__h)
	v21 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 34, 1))) = uint8(v21)
	v26 = F_my_seek(m, v11, v5, v2, v2)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		v32 = F_my_write(m, v11, v8, int32(35), int32(0))
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			if v32 == int32(35) {
				v37 = F_my_sync(m, v11, int32(16))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
					v44 = F_my_open(m, v39+int32(4), int32(335544321), int32(16))
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4))) = v44
						v48 = int32(-1)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
						if v44 == v48 {
							v52 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 692, 1))) = uint8(v52)
							v54 = m.G1
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(368))), 0, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
							if v58 == int32(0) {
								v69 = v48
							} else {
								v61 = m.G1
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(368))), 0, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
								v69 = v65
							}
						} else {
							v66 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 681, 1))) = uint8(v66)
							v69 = int32(0)
						}
						m.G0 = v8 + int32(48)
						return v69
					}
				}
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
				v44 = F_my_open(m, v39+int32(4), int32(335544321), int32(16))
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4))) = v44
					v48 = int32(-1)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
					if v44 == v48 {
						v52 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 692, 1))) = uint8(v52)
						v54 = m.G1
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(368))), 0, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
						if v58 == int32(0) {
							v69 = v48
						} else {
							v61 = m.G1
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(368))), 0, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
							v69 = v65
						}
					} else {
						v66 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 681, 1))) = uint8(v66)
						v69 = int32(0)
					}
					m.G0 = v8 + int32(48)
					return v69
				}
			}
		}
	}
}
func F__ZN7ha_tina5extraE17ha_extra_function(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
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
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	switch l1 - int32(22) {
	case 0:
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
		v27 = F___pthread_mutex_lock(m, v24+int32(536))
		mBase = m.M
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
		v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 681, 1))))
		if v29 == int32(1) {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 684, 4)))
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 692, 1))))
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 696, 8)))
			v35 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10, 8))) = v35
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 8))) = v34
			v38 = int32(510)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v38)
			v40, v40__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v9, int32(18), v40, v40__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 34, 1))) = uint8(v33)
			v45 = int32(0)
			v47 = F_my_seek(m, v32, v35, v45, v45)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				v53 = F_my_write(m, v32, v9, int32(35), int32(0))
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					if v53 == int32(35) {
						v58 = F_my_sync(m, v32, int32(16))
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 688, 4)))
							v63 = F_my_close(m, v61, int32(0))
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
								v66 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 681, 1))) = uint8(v66)
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
								v72 = v68
								v75 = F___pthread_mutex_unlock(m, v72+int32(536))
								mBase = m.M
								m.G0 = v9 + int32(48)
								return int32(0)
							}
						}
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 688, 4)))
						v63 = F_my_close(m, v61, int32(0))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
							v66 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 681, 1))) = uint8(v66)
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
							v72 = v68
							v75 = F___pthread_mutex_unlock(m, v72+int32(536))
							mBase = m.M
							m.G0 = v9 + int32(48)
							return int32(0)
						}
					}
				}
			}
		} else {
			v72 = v28
			v75 = F___pthread_mutex_unlock(m, v72+int32(536))
			mBase = m.M
			m.G0 = v9 + int32(48)
			return int32(0)
		}
	default:
		m.G0 = v9 + int32(48)
		return int32(0)
	case 14:
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
		v14 = int32(536)
		v16 = F___pthread_mutex_lock(m, v13+v14)
		mBase = m.M
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
		v18 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 524, 1))) = uint8(v18)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
		v23 = F___pthread_mutex_unlock(m, v20+v14)
		mBase = m.M
		m.G0 = v9 + int32(48)
		return int32(0)
	}
}
func F__ZN7ha_tina7rnd_endEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int64
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v66 int64
	_ = v66
	var v70 int64
	_ = v70
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v73 int32
	_ = v73
	var v75 int64
	_ = v75
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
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
	var v91 int64
	_ = v91
	var v95 int64
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v106 int64
	_ = v106
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	var v132 int64
	_ = v132
	var v136 int64
	_ = v136
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	var v147 int64
	_ = v147
	var v148 int32
	_ = v148
	var v149 int64
	_ = v149
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int64
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int64
	_ = v240
	var v243 int32
	_ = v243
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v253 int64
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	v2 = int32(0)
	v4 = int64(0)
	v10 = m.G0
	v12 = v10 - int32(512)
	m.G0 = v12
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13669, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13668, 1))) = uint8(v14)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13652, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13648, 4)))
	if v16-v17 <= v2 {
		v279 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(512)
	return v279
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4)))
	F__ZN16Transparent_file9init_buffEi(m, v21, v22)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13648, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13652, 4)))
	F_my_qsort(m, v27, (v28-v27)>>(uint(int32(4))%32), int32(16), int32(12919))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 680, 1))))
	if v37 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v44 = F_fn_format(m, v12, v40, int32(8951523), int32(8749624), int32(6))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L3
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v63 = v17
	v66 = v4
	v70 = v4
	goto L13
L9:
	;
	v49 = F_my_create(m, v44, int32(0), int32(335577088), int32(16))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5424, 4))) = v49
	if v49 < int32(0) {
		v279 = int32(-1)
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 680, 1))) = uint8(v56)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 8))) = int64(0)
	goto L8
L12:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5424, 4)))
	v271 = F_my_close(m, v269, int32(0))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L3
	} else {
		goto L73
	}
L13:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 8)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13652, 4)))
	if v73 == v63 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v157 = int32(-1)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5424, 4)))
	v160 = F_my_sync(m, v158, int32(16))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L3
	} else {
		goto L44
	}
L15:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13652, 4)))
	if v80 == v63 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v79 = v72
	goto L15
L17:
	;
	goto L18
L18:
	;
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	if base.Ui64(v75) <= base.Ui64(v72) {
		v79 = v75
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 8)))
	v79 = v78
	goto L15
L20:
	;
	v85 = int32(0)
	goto L22
L21:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	v85 = base.B2i32(v79 == v83)
	goto L22
L22:
	;
	if v79 != v66 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5424, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 8)))
	v95 = v79 - v66
	v98 = F_my_write(m, v87, v89+base.I32_wrap_i64(v66-v91), base.I32_wrap_i64(v95), int32(20))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L3
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if v85 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	if v98 != 0 {
		goto L12
	} else {
		goto L27
	}
L27:
	;
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 8))) = v100 + v95
	goto L25
L28:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 16, 8)))
	if v79 == v149 {
		goto L39
	} else {
		goto L40
	}
L29:
	;
	v140 = v63
	v143 = v79
	v147 = v70
	goto L28
L30:
	;
	goto L31
L31:
	;
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 8)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 16, 8)))
	if base.Ui64(v106) < base.Ui64(v108) {
		v132 = v106
		v136 = v70
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v140 = v63 + int32(16)
	v143 = v132
	v147 = v136
	goto L28
L33:
	;
	goto L34
L34:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v120 = F__ZN16Transparent_file9read_nextEv(m, v119)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L3
	} else {
		goto L36
	}
L35:
	;
	v132 = v124
	v136 = v120
	goto L32
L36:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 8)))
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 8)))
	if v120 == int64(-1) {
		v132 = v124
		v136 = v120
		goto L32
	} else {
		goto L37
	}
L37:
	;
	if base.Ui64(v123) <= base.Ui64(v124) {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	v152 = F__ZN16Transparent_file9read_nextEv(m, v151)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L3
	} else {
		goto L42
	}
L40:
	;
	v154 = v147
	goto L41
L41:
	;
	if v154 != int64(-1) {
		v63 = v140
		v66 = v143
		v70 = v154
		goto L13
	} else {
		goto L43
	}
L42:
	;
	v154 = v152
	goto L41
L43:
	;
	goto L14
L44:
	;
	if v160 != 0 {
		v279 = v157
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5424, 4)))
	v164 = F_my_close(m, v162, int32(0))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L3
	} else {
		goto L46
	}
L46:
	;
	if v164 != 0 {
		v279 = v157
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v167 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 680, 1))) = uint8(v167)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 681, 1))))
	if v170 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 688, 4)))
	v175 = F_my_close(m, v173, int32(0))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L3
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4)))
	v182 = F_my_close(m, v180, int32(0))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L3
	} else {
		goto L53
	}
L51:
	;
	if v175 != 0 {
		v279 = v157
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v178 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 681, 1))) = uint8(v178)
	goto L50
L53:
	;
	if v182 != 0 {
		v279 = v157
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v188 = F_my_delete(m, v184+int32(4), int32(0))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L3
	} else {
		goto L55
	}
L55:
	;
	if v188 != 0 {
		v279 = v157
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	v195 = F_fn_format(m, v12, v191, int32(8951523), int32(8749624), int32(6))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L3
	} else {
		goto L57
	}
L57:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v201 = F_my_rename(m, v195, v197+int32(4), int32(0))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L3
	} else {
		goto L58
	}
L58:
	;
	if v201 != 0 {
		v279 = v157
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v208 = F_my_open(m, v203+int32(4), int32(67108864), int32(16))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L3
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v208
	if v208 == int32(-1) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v213 = m.G1
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+int32(368))), 0, 4)))
	goto L64
L62:
	;
	goto L63
L63:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 704, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 704, 4))) = v226 + int32(1)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 704, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v231
	v233 = int32(0)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 684, 4)))
	v235 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 696, 8)))
	v236 = m.G0
	v238 = v236 - int32(48)
	m.G0 = v238
	v240 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 10, 8))) = v240
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 2, 8))) = v235
	v243 = int32(510)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 2))) = uint16(v243)
	v245, v245__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v238, int32(18), v245, v245__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 34, 1))) = uint8(v233)
	v253 = F_my_seek(m, v234, v240, v233, v233)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L3
	} else {
		goto L67
	}
L64:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	if v217 == int32(0) {
		v279 = v157
		goto L1
	} else {
		goto L65
	}
L65:
	;
	v220 = m.G1
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(368))), 0, 4)))
	goto L66
L66:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v279 = v224
	goto L1
L67:
	;
	v257 = F_my_write(m, v234, v238, int32(35), int32(0))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L3
	} else {
		goto L68
	}
L68:
	;
	if v257 == int32(35) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v262 = F_my_sync(m, v234, int32(16))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L3
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	m.G0 = v238 + int32(48)
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 8))) = v267
	v279 = v233
	goto L1
L72:
	;
	goto L71
L73:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v274 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 680, 1))) = uint8(v274)
	v279 = int32(-1)
	goto L1
}
func F__ZN7ha_tina8rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int64
	_ = v6
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 692, 1))))
	if v4 != 0 {
		v21 = int32(145)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13669, 1))) = uint8(base.B2i32(v21 == int32(137)))
		return v21
	} else {
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 8))) = v6
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 8)))
		if v8 == int64(0) {
			v21 = int32(137)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13669, 1))) = uint8(base.B2i32(v21 == int32(137)))
			return v21
		} else {
			v12 = F__ZN7ha_tina16find_current_rowEPh(m, l0, l1)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v12 != 0 {
					v21 = v12
				} else {
					v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v16 + int64(1)
					v21 = int32(0)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13669, 1))) = uint8(base.B2i32(v21 == int32(137)))
				return v21
			}
		}
	}
}
