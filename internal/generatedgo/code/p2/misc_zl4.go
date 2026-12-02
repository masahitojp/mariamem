package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL41binlog_savepoint_rollback_can_release_mdlP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	v2 = int32(0)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v5&int32(128) != 0 {
		v40 = v2
		return v40
	} else {
		v8 = int32(1)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))))
		if v13 != 0 {
			v15 = v8
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
			v15 = v14
		}
		if base.B2i32(v9 == v8)&(v15&int32(1)) != 0 {
			v40 = v2
			return v40
		} else {
			if v9 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
				if v21&int32(1) != 0 {
					v40 = v2
					return v40
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
					if v24 == int32(0) {
						return int32(1)
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(40))), 0, 4)))
						if v31 == int32(0) {
							v36 = int32(4)
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
							v36 = v35
						}
						v40 = base.B2i32(v36 != int32(2))
						return v40
					}
				}
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
				if v24 == int32(0) {
					return int32(1)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(40))), 0, 4)))
					if v31 == int32(0) {
						v36 = int32(4)
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
						v36 = v35
					}
					v40 = base.B2i32(v36 != int32(2))
					return v40
				}
			}
		}
	}
}
func F__ZL46innobase_rollback_to_savepoint_can_release_mdlP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v2 = F__ZL16check_trx_existsP3THD(m, l0)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1284, 4)))
		return base.B2i32(v6 == int32(0))
	}
}
func F__ZL4authP13st_plugin_vioP25st_mysql_server_auth_info(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v12 = F_my_random_bytes(m, v7+int32(16), int32(32))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32, int32, int32) int32)(m, l0, v7+int32(16), int32(32))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v20 != 0 {
				v114 = v3
				m.G0 = v7 + int32(80)
				return v114
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, l0, v7+int32(12))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if v25 != 0 {
						v114 = v3
						m.G0 = v7 + int32(80)
						return v114
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v30 = m.T0[v29].(func(*base.Module, int32, int32, int32) int32)(m, l0, v27, int32(20))
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							if v30 != 0 {
								v114 = v3
								m.G0 = v7 + int32(80)
								return v114
							} else {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, l0, v7+int32(8))
								mBase = m.M
								v36 = m.ExcPending
								if v36 != 0 {
									return int32(0)
								} else {
									if v35 < int32(0) {
										v114 = v3
									} else {
										if v35 != int32(96) {
											v114 = int32(2)
										} else {
											v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
											v43 = int32(0)
											v47 = int32(16)
											v49 = int32(64)
											base.Simd_p_fx471(m, v42, v7)
											v54 = v7 + v47
											v57 = v27 + int32(20)
											v60 = v42 + int32(32)
											v64 = m.G0
											v66 = v64 - int32(112)
											m.G0 = v66
											if v60 == int32(0) {
												v105 = v43
											} else {
												if v54 == int32(0) {
													v105 = v43
												} else {
													if v57 == int32(0) {
														v105 = v43
													} else {
														v80 = F_wc_ed25519_init(m, v66+int32(8))
														mBase = m.M
														if v80 != 0 {
															v105 = v43
														} else {
															v84 = F_wc_ed25519_import_public(m, v57, int32(32), v66+int32(8))
															mBase = m.M
															if v84 == int32(0) {
																v87 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4))) = v87
																v94 = F_wc_ed25519_verify_msg(m, v60, int32(64), v54, v49, v66+int32(4), v66+int32(8))
																mBase = m.M
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
																v101 = base.B2i32(v94 == v87) & base.B2i32(v97 != v87)
															} else {
																v101 = v43
															}
															F_wc_ed25519_free(m, v66+int32(8))
															mBase = m.M
															v105 = v101
														}
													}
												}
											}
											m.G0 = v66 + int32(112)
											if v105 == int32(1) {
												v111 = int32(-1)
											} else {
												v111 = int32(2)
											}
											v114 = v111
										}
									}
									m.G0 = v7 + int32(80)
									return v114
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL4initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = int32(12847)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = int32(12848)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = int32(12849)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(12850)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27747656, 0, 4))) = l0
	v12 = int32(12851)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v12
	v16 = int32(12852)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(12853)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(12854)
	return int32(0)
}
