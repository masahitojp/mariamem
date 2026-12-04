package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN6Unique3getEP5TABLE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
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
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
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
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v138 int64
	_ = v138
	var v143 int32
	_ = v143
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v21 = v19 + v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 8))) = base.I64_extend_i32_u(v21)
	v25 = l0 + int32(200)
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v28 = int32(40)
	v29 = l0 + v28
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v32 == int32(2) {
		v35 = v28
	} else {
		v35 = int32(16)
	}
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v35)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v26 == int64(0)-base.I64_extend_i32_s(v37-v38) {
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414684, 0, 4)))
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
		v49 = F_my_malloc(m, v46*v19, int32(65536))
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v49
			if v49 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4))) = int32(0)
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
				if v132 != 0 {
					v133 = int32(11792)
				} else {
					v133 = int32(11793)
				}
				v134 = F_tree_walk(m, v25, v133, l0)
				mBase = m.M
				v135 = m.ExcPending
				if v135 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v49
					v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 8)))
					v138 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 8))) = v137 - v138
					v143 = int32(0)
					m.G0 = v17 + int32(48)
					return v143
				}
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
				v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4)))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
				v60 = v57
				v62 = v55
				v63 = v56
				v64 = v54
				v67 = v57 + v58
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v67
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
				v73, v73__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v17, int32(32), v73, v73__h)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = base.I64_extend_i32_u(v60)
				if v63 == int32(2) {
					v82 = int32(40)
				} else {
					v82 = int32(16)
				}
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v82)), 0, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v62 + base.I64_extend_i32_s(v84-v64)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
				if v91 != 0 {
					v92 = int32(11789)
				} else {
					v92 = int32(11790)
				}
				v93 = F_tree_walk(m, v25, v92, l0)
				mBase = m.M
				v94 = m.ExcPending
				if v94 != 0 {
					return int32(0)
				} else {
					if v93 == int32(0) {
						v97 = F_insert_dynamic(m, l0, v17)
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							return int32(0)
						} else {
							if v97 == int32(0) {
								v103 = F_delete_tree(m, v25, int32(0))
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									v105 = int32(1)
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414768, 0, 4)))
									v108 = int32(16)
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
									v111 = base.I32_div_u_s(v109, v110)
									v113 = v111 + v105
									if base.Ui32(v113) <= base.Ui32(v108) {
										v116 = v108
									} else {
										v116 = v113
									}
									v117 = v116 * v110
									v119 = F_my_malloc(m, v117, int32(65552))
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										return int32(0)
									} else {
										if v119 == int32(0) {
											v143 = v105
											m.G0 = v17 + int32(48)
											return v143
										} else {
											v124 = F__ZN6Unique5mergeEP5TABLEPhmb(m, l0, l1, v119, v117, int32(0))
											mBase = m.M
											v125 = m.ExcPending
											if v125 != 0 {
												return int32(0)
											} else {
												F_my_free(m, v119)
												mBase = m.M
												v127 = m.ExcPending
												if v127 != 0 {
													return int32(0)
												} else {
													v143 = v124
													m.G0 = v17 + int32(48)
													return v143
												}
											}
										}
									}
								}
							} else {
								v143 = int32(1)
								m.G0 = v17 + int32(48)
								return v143
							}
						}
					} else {
						v143 = int32(1)
						m.G0 = v17 + int32(48)
						return v143
					}
				}
			}
		}
	} else {
		v60 = v19
		v62 = v26
		v63 = v32
		v64 = v38
		v67 = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v67
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
		v73, v73__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v17, int32(32), v73, v73__h)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = base.I64_extend_i32_u(v60)
		if v63 == int32(2) {
			v82 = int32(40)
		} else {
			v82 = int32(16)
		}
		v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v82)), 0, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v62 + base.I64_extend_i32_s(v84-v64)
		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
		if v91 != 0 {
			v92 = int32(11789)
		} else {
			v92 = int32(11790)
		}
		v93 = F_tree_walk(m, v25, v92, l0)
		mBase = m.M
		v94 = m.ExcPending
		if v94 != 0 {
			return int32(0)
		} else {
			if v93 == int32(0) {
				v97 = F_insert_dynamic(m, l0, v17)
				mBase = m.M
				v98 = m.ExcPending
				if v98 != 0 {
					return int32(0)
				} else {
					if v97 == int32(0) {
						v103 = F_delete_tree(m, v25, int32(0))
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							v105 = int32(1)
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414768, 0, 4)))
							v108 = int32(16)
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
							v111 = base.I32_div_u_s(v109, v110)
							v113 = v111 + v105
							if base.Ui32(v113) <= base.Ui32(v108) {
								v116 = v108
							} else {
								v116 = v113
							}
							v117 = v116 * v110
							v119 = F_my_malloc(m, v117, int32(65552))
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
								return int32(0)
							} else {
								if v119 == int32(0) {
									v143 = v105
									m.G0 = v17 + int32(48)
									return v143
								} else {
									v124 = F__ZN6Unique5mergeEP5TABLEPhmb(m, l0, l1, v119, v117, int32(0))
									mBase = m.M
									v125 = m.ExcPending
									if v125 != 0 {
										return int32(0)
									} else {
										F_my_free(m, v119)
										mBase = m.M
										v127 = m.ExcPending
										if v127 != 0 {
											return int32(0)
										} else {
											v143 = v124
											m.G0 = v17 + int32(48)
											return v143
										}
									}
								}
							}
						}
					} else {
						v143 = int32(1)
						m.G0 = v17 + int32(48)
						return v143
					}
				}
			} else {
				v143 = int32(1)
				m.G0 = v17 + int32(48)
				return v143
			}
		}
	}
}
func F__ZN6Unique5resetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	F_reset_tree(m, l0+int32(200))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			v14 = F_reinit_io_cache(m, l0+int32(40), int32(2), int64(0), int32(1))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
				F_my_free(m, v16)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return
				} else {
					v19 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4))) = v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v19
					return
				}
			}
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
			F_my_free(m, v16)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				v19 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v19
				return
			}
		}
	}
}
