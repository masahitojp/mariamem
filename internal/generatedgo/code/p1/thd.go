package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_thd_ddl_options(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	return v2 + int32(3528)
}
func F_thd_get_error_number(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 4)))
	return v3
}
func F_thd_gmt_sec_to_TIME(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v12 int32
	_ = v12
	if l0 != 0 {
		v7 = l0 + int32(2524)
	} else {
		v7 = int32(27401404)
	}
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	m.T0[v10].(func(*base.Module, int32, int32, int32))(m, v8, l1, l2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		return
	}
}
func F_thd_kill_level(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v2 = int32(0)
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v3 == v2 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10632, 4)))
		if v6 == int32(0) {
			v29 = v2
			return v29
		} else {
			v9 = m.G1
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
			if v12 != l0 {
				v29 = v2
				return v29
			} else {
				F__ZN10Apc_target20process_apc_requestsEb(m, l0+int32(10624), int32(0))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			}
		}
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
		if v25&int32(1) != 0 {
			v28 = int32(100)
		} else {
			v28 = int32(50)
		}
		v29 = v28
		return v29
	}
}
func F_thd_progress_end(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7520, 4)))
	if v2 == v3 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7520, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7504, 8))) = int64(0)
	} else {
	}
	return
}
func F_thd_progress_report(m *base.Module, l0 int32, l1 int64, l2 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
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
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7520, 4)))
	if v5 != v6 {
		return
	} else {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7504, 8)))
		if l2 != v8 {
			v11 = l0 + int32(5216)
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
			if v18&int32(15) == int32(0) {
				v24 = int32(10)
				v26 = base.AtomicRmwCmpxchg32(m, v11, int32(4), int32(0), v24)
				v159 = v26 & v24
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v32 = v30 & int32(1073741823)
				v33 = m.G1
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(4))), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
				if v32 != v37 {
					v62 = int32(56)
					if v32 == int32(1073741822) {
						v146 = v62
						v152 = v146
					} else {
						if v32 == int32(0) {
							if v30 == int32(0) {
								if v29&int32(128) != 0 {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4)))
									if v74 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4))) = int32(-12)
									} else {
									}
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = l0 + int32(5232)
									if v79 != 0 {
										v85 = v37 | int32(-2147483648)
									} else {
										v85 = v37
									}
									v87 = v85
								} else {
									v87 = v37
								}
								v92 = base.AtomicRmwCmpxchg32(m, v11, int32(4), v30, v87|v30&int32(1073741824))
								if v30 != v92 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
									v96 = int32(12)
									if v29&v96 == v96 {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										if v100 != 0 {
											v146 = v62
											v152 = v146
										} else {
											v152 = int32(10)
										}
									} else {
										v152 = int32(10)
									}
								} else {
									if v29&int32(8) == int32(0) {
										v119 = v30
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
										v125 = v36 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
										v128 = l0 + int32(5232)
										if v122 != v125 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
										v134 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
										if v119 == v134 {
											v146 = v134
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
											v146 = int32(62)
										}
										v152 = v146
									} else {
										v106 = v30
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										if v109 == int32(0) {
											v119 = v106
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
											v125 = v36 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
											v128 = l0 + int32(5232)
											if v122 != v125 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
											v134 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
											if v119 == v134 {
												v146 = v134
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
												v146 = int32(62)
											}
											v152 = v146
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
											if v29&int32(4) != 0 {
												v118 = int32(56)
											} else {
												v118 = int32(10)
											}
											v152 = v118
										}
									}
								}
							} else {
								if v29&int32(4) != 0 {
									if v29&int32(128) != 0 {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4)))
										if v74 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4))) = int32(-12)
										} else {
										}
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = l0 + int32(5232)
										if v79 != 0 {
											v85 = v37 | int32(-2147483648)
										} else {
											v85 = v37
										}
										v87 = v85
									} else {
										v87 = v37
									}
									v92 = base.AtomicRmwCmpxchg32(m, v11, int32(4), v30, v87|v30&int32(1073741824))
									if v30 != v92 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
										v96 = int32(12)
										if v29&v96 == v96 {
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											if v100 != 0 {
												v146 = v62
												v152 = v146
											} else {
												v152 = int32(10)
											}
										} else {
											v152 = int32(10)
										}
									} else {
										if v29&int32(8) == int32(0) {
											v119 = v30
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
											v125 = v36 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
											v128 = l0 + int32(5232)
											if v122 != v125 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
											v134 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
											if v119 == v134 {
												v146 = v134
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
												v146 = int32(62)
											}
											v152 = v146
										} else {
											v106 = v30
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											if v109 == int32(0) {
												v119 = v106
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
												v125 = v36 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
												v128 = l0 + int32(5232)
												if v122 != v125 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
												v134 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
												if v119 == v134 {
													v146 = v134
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
													v146 = int32(62)
												}
												v152 = v146
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
												if v29&int32(4) != 0 {
													v118 = int32(56)
												} else {
													v118 = int32(10)
												}
												v152 = v118
											}
										}
									}
								} else {
									v152 = int32(10)
								}
							}
						} else {
							v152 = int32(10)
						}
					}
				} else {
					if v29&int32(8) == int32(0) {
						if v29&int32(3) != int32(1) {
							v62 = int32(56)
							if v32 == int32(1073741822) {
								v146 = v62
								v152 = v146
							} else {
								if v32 == int32(0) {
									if v30 == int32(0) {
										if v29&int32(128) != 0 {
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4)))
											if v74 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4))) = int32(-12)
											} else {
											}
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = l0 + int32(5232)
											if v79 != 0 {
												v85 = v37 | int32(-2147483648)
											} else {
												v85 = v37
											}
											v87 = v85
										} else {
											v87 = v37
										}
										v92 = base.AtomicRmwCmpxchg32(m, v11, int32(4), v30, v87|v30&int32(1073741824))
										if v30 != v92 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
											v96 = int32(12)
											if v29&v96 == v96 {
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
												if v100 != 0 {
													v146 = v62
													v152 = v146
												} else {
													v152 = int32(10)
												}
											} else {
												v152 = int32(10)
											}
										} else {
											if v29&int32(8) == int32(0) {
												v119 = v30
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
												v125 = v36 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
												v128 = l0 + int32(5232)
												if v122 != v125 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
												v134 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
												if v119 == v134 {
													v146 = v134
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
													v146 = int32(62)
												}
												v152 = v146
											} else {
												v106 = v30
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
												if v109 == int32(0) {
													v119 = v106
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
													v125 = v36 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
													v128 = l0 + int32(5232)
													if v122 != v125 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
													v134 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
													if v119 == v134 {
														v146 = v134
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
														v146 = int32(62)
													}
													v152 = v146
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
													if v29&int32(4) != 0 {
														v118 = int32(56)
													} else {
														v118 = int32(10)
													}
													v152 = v118
												}
											}
										}
									} else {
										if v29&int32(4) != 0 {
											if v29&int32(128) != 0 {
												v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4)))
												if v74 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4))) = int32(-12)
												} else {
												}
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = l0 + int32(5232)
												if v79 != 0 {
													v85 = v37 | int32(-2147483648)
												} else {
													v85 = v37
												}
												v87 = v85
											} else {
												v87 = v37
											}
											v92 = base.AtomicRmwCmpxchg32(m, v11, int32(4), v30, v87|v30&int32(1073741824))
											if v30 != v92 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
												v96 = int32(12)
												if v29&v96 == v96 {
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
													if v100 != 0 {
														v146 = v62
														v152 = v146
													} else {
														v152 = int32(10)
													}
												} else {
													v152 = int32(10)
												}
											} else {
												if v29&int32(8) == int32(0) {
													v119 = v30
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
													v125 = v36 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
													v128 = l0 + int32(5232)
													if v122 != v125 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
													v134 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
													if v119 == v134 {
														v146 = v134
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
														v146 = int32(62)
													}
													v152 = v146
												} else {
													v106 = v30
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
													if v109 == int32(0) {
														v119 = v106
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
														v125 = v36 + int32(72)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
														v128 = l0 + int32(5232)
														if v122 != v125 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
														v134 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
														if v119 == v134 {
															v146 = v134
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
															v146 = int32(62)
														}
														v152 = v146
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
														if v29&int32(4) != 0 {
															v118 = int32(56)
														} else {
															v118 = int32(10)
														}
														v152 = v118
													}
												}
											}
										} else {
											v152 = int32(10)
										}
									}
								} else {
									v152 = int32(10)
								}
							}
						} else {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
							if base.Ui32(int32(2147483646)) < base.Ui32(v55) {
								v146 = int32(6)
								v152 = v146
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v55 + int32(1)
								v152 = int32(0)
							}
						}
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
						if int32(0) <= v43 {
							if v29&int32(3) != int32(1) {
								v62 = int32(56)
								if v32 == int32(1073741822) {
									v146 = v62
									v152 = v146
								} else {
									if v32 == int32(0) {
										if v30 == int32(0) {
											if v29&int32(128) != 0 {
												v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4)))
												if v74 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4))) = int32(-12)
												} else {
												}
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = l0 + int32(5232)
												if v79 != 0 {
													v85 = v37 | int32(-2147483648)
												} else {
													v85 = v37
												}
												v87 = v85
											} else {
												v87 = v37
											}
											v92 = base.AtomicRmwCmpxchg32(m, v11, int32(4), v30, v87|v30&int32(1073741824))
											if v30 != v92 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
												v96 = int32(12)
												if v29&v96 == v96 {
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
													if v100 != 0 {
														v146 = v62
														v152 = v146
													} else {
														v152 = int32(10)
													}
												} else {
													v152 = int32(10)
												}
											} else {
												if v29&int32(8) == int32(0) {
													v119 = v30
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
													v125 = v36 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
													v128 = l0 + int32(5232)
													if v122 != v125 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
													v134 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
													if v119 == v134 {
														v146 = v134
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
														v146 = int32(62)
													}
													v152 = v146
												} else {
													v106 = v30
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
													if v109 == int32(0) {
														v119 = v106
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
														v125 = v36 + int32(72)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
														v128 = l0 + int32(5232)
														if v122 != v125 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
														v134 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
														if v119 == v134 {
															v146 = v134
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
															v146 = int32(62)
														}
														v152 = v146
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
														if v29&int32(4) != 0 {
															v118 = int32(56)
														} else {
															v118 = int32(10)
														}
														v152 = v118
													}
												}
											}
										} else {
											if v29&int32(4) != 0 {
												if v29&int32(128) != 0 {
													v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4)))
													if v74 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4))) = int32(-12)
													} else {
													}
													v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = l0 + int32(5232)
													if v79 != 0 {
														v85 = v37 | int32(-2147483648)
													} else {
														v85 = v37
													}
													v87 = v85
												} else {
													v87 = v37
												}
												v92 = base.AtomicRmwCmpxchg32(m, v11, int32(4), v30, v87|v30&int32(1073741824))
												if v30 != v92 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
													v96 = int32(12)
													if v29&v96 == v96 {
														v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
														if v100 != 0 {
															v146 = v62
															v152 = v146
														} else {
															v152 = int32(10)
														}
													} else {
														v152 = int32(10)
													}
												} else {
													if v29&int32(8) == int32(0) {
														v119 = v30
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
														v125 = v36 + int32(72)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
														v128 = l0 + int32(5232)
														if v122 != v125 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
														v134 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
														if v119 == v134 {
															v146 = v134
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
															v146 = int32(62)
														}
														v152 = v146
													} else {
														v106 = v30
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
														if v109 == int32(0) {
															v119 = v106
															v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
															v125 = v36 + int32(72)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
															v128 = l0 + int32(5232)
															if v122 != v125 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
															v134 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
															if v119 == v134 {
																v146 = v134
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
																v146 = int32(62)
															}
															v152 = v146
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
															if v29&int32(4) != 0 {
																v118 = int32(56)
															} else {
																v118 = int32(10)
															}
															v152 = v118
														}
													}
												}
											} else {
												v152 = int32(10)
											}
										}
									} else {
										v152 = int32(10)
									}
								}
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
								if base.Ui32(int32(2147483646)) < base.Ui32(v55) {
									v146 = int32(6)
									v152 = v146
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v55 + int32(1)
									v152 = int32(0)
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
							v106 = v30 & int32(1073741824)
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							if v109 == int32(0) {
								v119 = v106
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v122
								v125 = v36 + int32(72)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v125
								v128 = l0 + int32(5232)
								if v122 != v125 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(4))), 0, 4))) = v128
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4))) = v128
								v134 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v134
								if v119 == v134 {
									v146 = v134
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
									v146 = int32(62)
								}
								v152 = v146
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = int32(0)
								if v29&int32(4) != 0 {
									v118 = int32(56)
								} else {
									v118 = int32(10)
								}
								v152 = v118
							}
						}
					}
				}
				v159 = v152
			}
			if v159 != 0 {
				return
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7504, 8))) = l2
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7496, 8))) = l1
				v162 = F___pthread_mutex_unlock(m, v11)
				mBase = m.M
				v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7481, 1))))
				if v165 != int32(1) {
					return
				} else {
					F__ZL17thd_send_progressP3THD(m, l0)
					mBase = m.M
					v169 = m.ExcPending
					if v169 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7496, 8))) = l1
			v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7481, 1))))
			if v165 != int32(1) {
				return
			} else {
				F__ZL17thd_send_progressP3THD(m, l0)
				mBase = m.M
				v169 = m.ExcPending
				if v169 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F_thd_test_options(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	return v2 & int64(1572864)
}
