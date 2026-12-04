package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetMyVersion(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v5
	v12, v12__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v8, int32(24), v12, v12__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v5)
	v19 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v8 + int32(15)
	v29 = F_GetASN_Items(m, int32(15939928), v8+int32(16), v19, v5, l0, l1, l3)
	mBase = m.M
	if v29 == v5 {
		v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v32
		v34 = v32
	} else {
		v34 = v29
	}
	m.G0 = v8 + int32(48)
	return v34
}
func F__my_thread_var(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v4 int32
	_ = v4
	v1 = m.G1
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1+int32(368))), 0, 4)))
	return v4
}
func F_my_aes_crypt_update(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 == int32(0) {
		return int32(-101)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v13
		}
	}
}
func F_my_block_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int64
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int64
	_ = v75
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int64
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
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v137 int32
	_ = v137
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(l3) < base.Ui64(v10) {
		if base.Ui64(l3+base.I64_extend_i32_u(l2)) <= base.Ui64(v10) {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			v19 = F_my_pwrite(m, v15, l1, l2, l3, v16|int32(4))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				return v19
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
			v25 = v10 - l3
			v26 = base.I32_wrap_i64(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			v30 = F_my_pwrite(m, v24, l1, v26, l3, v27|int32(4))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if v30 != 0 {
					v32 = int32(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v32
					v36 = v32
				} else {
					v36 = int32(0)
				}
				v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v43 = l1 + v26
				v44 = l2 - v26
				v45 = v25&int64(4294967295) + l3
				v47 = v41
				v48 = v36
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v51 = v49 - v50
				if base.Ui64(v45) < base.Ui64(v47+base.I64_extend_i32_u(v51)) {
					v56 = base.I32_wrap_i64(v45 - v47)
					v57 = v51 - v56
					if base.Ui32(v57) < base.Ui32(v44) {
						v59 = v57
					} else {
						v59 = v44
					}
					if v59 != 0 {
						base.MemoryCopy(m, v50+v56, v43, v59)
					} else {
					}
					v62 = v44 - v59
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v64 = v63 + v59
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					if base.Ui32(v65) < base.Ui32(v64) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v64
					} else {
					}
					if v62 == int32(0) {
						v137 = v48
						return v137
					} else {
						v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v72 = v43 + v59
						v73 = v62
						v75 = v70
						v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))))
						if base.Ui64(v78) < base.Ui64(v75+v79) {
							v82 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(22)
							v85 = m.G1
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(22)
							v91 = int32(-1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v91
							return v91
						} else {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							v97 = v95 - v96
							if v97 != 0 {
								base.MemoryCopy(m, v96, v72, v97)
							} else {
							}
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v99 + v97
							v102 = int32(-1)
							v104 = F_my_b_flush_io_cache(m, l0, int32(1))
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								return int32(0)
							} else {
								if v104 != 0 {
									v137 = v102
									return v137
								} else {
									if v73 == v97 {
										v137 = v48
										return v137
									} else {
										v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
										v108 = v72 + v97
										v109 = v73 - v97
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
										v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, l0, v108, v109)
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return int32(0)
										} else {
											if v111 != 0 {
												if v111 != 0 {
													v137 = v102
												} else {
													v137 = v48
												}
											} else {
												v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v115 = base.I32_wrap_i64(v113 - v107)
												if v109 == v115 {
													if v111 != 0 {
														v137 = v102
													} else {
														v137 = v48
													}
												} else {
													v117 = v109 - v115
													if v117 != 0 {
														v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
														base.MemoryCopy(m, v118, v115+v108, v117)
													} else {
													}
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v121 + v117
													v137 = v48
												}
											}
											return v137
										}
									}
								}
							}
						}
					}
				} else {
					v72 = v43
					v73 = v44
					v75 = v47
					v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))))
					if base.Ui64(v78) < base.Ui64(v75+v79) {
						v82 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(22)
						v85 = m.G1
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(22)
						v91 = int32(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v91
						return v91
					} else {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						v97 = v95 - v96
						if v97 != 0 {
							base.MemoryCopy(m, v96, v72, v97)
						} else {
						}
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v99 + v97
						v102 = int32(-1)
						v104 = F_my_b_flush_io_cache(m, l0, int32(1))
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							return int32(0)
						} else {
							if v104 != 0 {
								v137 = v102
								return v137
							} else {
								if v73 == v97 {
									v137 = v48
									return v137
								} else {
									v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									v108 = v72 + v97
									v109 = v73 - v97
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
									v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, l0, v108, v109)
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										return int32(0)
									} else {
										if v111 != 0 {
											if v111 != 0 {
												v137 = v102
											} else {
												v137 = v48
											}
										} else {
											v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
											v115 = base.I32_wrap_i64(v113 - v107)
											if v109 == v115 {
												if v111 != 0 {
													v137 = v102
												} else {
													v137 = v48
												}
											} else {
												v117 = v109 - v115
												if v117 != 0 {
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
													base.MemoryCopy(m, v118, v115+v108, v117)
												} else {
												}
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v121 + v117
												v137 = v48
											}
										}
										return v137
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v43 = l1
		v44 = l2
		v45 = l3
		v47 = v10
		v48 = int32(0)
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v51 = v49 - v50
		if base.Ui64(v45) < base.Ui64(v47+base.I64_extend_i32_u(v51)) {
			v56 = base.I32_wrap_i64(v45 - v47)
			v57 = v51 - v56
			if base.Ui32(v57) < base.Ui32(v44) {
				v59 = v57
			} else {
				v59 = v44
			}
			if v59 != 0 {
				base.MemoryCopy(m, v50+v56, v43, v59)
			} else {
			}
			v62 = v44 - v59
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v64 = v63 + v59
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			if base.Ui32(v65) < base.Ui32(v64) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v64
			} else {
			}
			if v62 == int32(0) {
				v137 = v48
				return v137
			} else {
				v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v72 = v43 + v59
				v73 = v62
				v75 = v70
				v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
				v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))))
				if base.Ui64(v78) < base.Ui64(v75+v79) {
					v82 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(22)
					v85 = m.G1
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(22)
					v91 = int32(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v91
					return v91
				} else {
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					v97 = v95 - v96
					if v97 != 0 {
						base.MemoryCopy(m, v96, v72, v97)
					} else {
					}
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v99 + v97
					v102 = int32(-1)
					v104 = F_my_b_flush_io_cache(m, l0, int32(1))
					mBase = m.M
					v105 = m.ExcPending
					if v105 != 0 {
						return int32(0)
					} else {
						if v104 != 0 {
							v137 = v102
							return v137
						} else {
							if v73 == v97 {
								v137 = v48
								return v137
							} else {
								v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								v108 = v72 + v97
								v109 = v73 - v97
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
								v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, l0, v108, v109)
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									return int32(0)
								} else {
									if v111 != 0 {
										if v111 != 0 {
											v137 = v102
										} else {
											v137 = v48
										}
									} else {
										v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
										v115 = base.I32_wrap_i64(v113 - v107)
										if v109 == v115 {
											if v111 != 0 {
												v137 = v102
											} else {
												v137 = v48
											}
										} else {
											v117 = v109 - v115
											if v117 != 0 {
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
												base.MemoryCopy(m, v118, v115+v108, v117)
											} else {
											}
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v121 + v117
											v137 = v48
										}
									}
									return v137
								}
							}
						}
					}
				}
			}
		} else {
			v72 = v43
			v73 = v44
			v75 = v47
			v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))))
			if base.Ui64(v78) < base.Ui64(v75+v79) {
				v82 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(22)
				v85 = m.G1
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(22)
				v91 = int32(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v91
				return v91
			} else {
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				v97 = v95 - v96
				if v97 != 0 {
					base.MemoryCopy(m, v96, v72, v97)
				} else {
				}
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v99 + v97
				v102 = int32(-1)
				v104 = F_my_b_flush_io_cache(m, l0, int32(1))
				mBase = m.M
				v105 = m.ExcPending
				if v105 != 0 {
					return int32(0)
				} else {
					if v104 != 0 {
						v137 = v102
						return v137
					} else {
						if v73 == v97 {
							v137 = v48
							return v137
						} else {
							v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v108 = v72 + v97
							v109 = v73 - v97
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
							v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, l0, v108, v109)
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								if v111 != 0 {
									if v111 != 0 {
										v137 = v102
									} else {
										v137 = v48
									}
								} else {
									v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									v115 = base.I32_wrap_i64(v113 - v107)
									if v109 == v115 {
										if v111 != 0 {
											v137 = v102
										} else {
											v137 = v48
										}
									} else {
										v117 = v109 - v115
										if v117 != 0 {
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
											base.MemoryCopy(m, v118, v115+v108, v117)
										} else {
										}
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v121 + v117
										v137 = v48
									}
								}
								return v137
							}
						}
					}
				}
			}
		}
	}
}
func F_my_casefold_multiply_2(m *base.Module, l0 int32) int32 {
	return int32(2)
}
func F_my_charpos_mb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	v5 = int32(0)
	v8 = base.B2i32(l3 != v5)
	if l3 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v43 != 0 {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v42 = l1
	v43 = v8
	goto L1
L3:
	;
	goto L4
L4:
	;
	if base.Ui32(l2) <= base.Ui32(l1) {
		v42 = l1
		v43 = v8
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v17 = l3 - int32(1)
	v18 = l1
	goto L6
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32, int32) int32)(m, l0, v18, l2)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v42 = v30
	v43 = v32
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	if v23 <= int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v29 = int32(1)
	goto L12
L11:
	;
	v29 = v23
	goto L12
L12:
	;
	v30 = v18 + v29
	v31 = int32(0)
	v32 = base.B2i32(v17 != v31)
	if v17 == v31 {
		v42 = v30
		v43 = v32
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(v30) < base.Ui32(l2) {
		v17 = v17 - int32(1)
		v18 = v30
		goto L6
	} else {
		goto L14
	}
L14:
	;
	goto L7
L15:
	;
	v48 = l2 - l1 + int32(2)
	goto L17
L16:
	;
	v48 = v42 - l1
	goto L17
L17:
	;
	return v48
}
func F_my_charpos_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	v5 = l2 - l1
	if base.Ui32(v5) < base.Ui32(l3) {
		v11 = v5 + int32(2)
	} else {
		v11 = l3 << (uint(int32(1)) % 32)
	}
	return v11
}
func F_my_coll_parser_scan_character_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v104 int32
	_ = v104
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v15 != int32(5) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 - int32(-64)
	return v137
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = int32(8530170)
	v26 = F_my_snprintf(m, l0+int32(140), int32(128), int32(8674284), v11+int32(-16))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v36 = l1
	v38 = l2
	goto L9
L5:
	;
	return int32(0)
L6:
	;
	v137 = int32(0)
	goto L1
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l3
	v128 = F_my_snprintf(m, l0+int32(140), int32(128), int32(8599046), v13)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L5
	} else {
		goto L32
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = l3
	v120 = F_my_snprintf(m, l0+int32(140), int32(128), int32(8599046), v11+int32(-32))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L5
	} else {
		goto L31
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v41 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v30
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v47 != int32(5) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v45 = v38 - int32(1)
	if v45 != 0 {
		v36 = v36 + int32(4)
		v38 = v45
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	goto L10
L14:
	;
	goto L8
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(8530170)
	v58 = F_my_snprintf(m, l0+int32(140), int32(128), int32(8674284), v11+int32(-48))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v61
	v63 = int32(24)
	base.Simd_p_fx1(m, l0)
	v68 = l0 + v63
	F_my_coll_lexem_next(m, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L5
	} else {
		goto L19
	}
L18:
	;
	v137 = int32(0)
	goto L1
L19:
	;
	v71 = int32(1)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v72 != int32(5) {
		v137 = v71
		goto L1
	} else {
		goto L20
	}
L20:
	;
	goto L21
L21:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v91 = l1
	v93 = l2
	goto L23
L22:
	;
	v137 = v71
	goto L1
L23:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	if v96 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v85
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v102
	v104 = int32(0)
	base.Simd_p_fx0(m, v68, l0)
	F_my_coll_lexem_next(m, v68)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L5
	} else {
		goto L29
	}
L25:
	;
	v100 = v93 - int32(1)
	if v100 != 0 {
		v91 = v91 + int32(4)
		v93 = v100
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	goto L7
L29:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v110 == int32(5) {
		goto L21
	} else {
		goto L30
	}
L30:
	;
	goto L22
L31:
	;
	v137 = int32(0)
	goto L1
L32:
	;
	v137 = int32(0)
	goto L1
}
func F_my_collations_equal_on_repertoire(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if (v12^v13)&int32(131072) != 0 {
		v55 = v4
		m.G0 = v10 + int32(16)
		return v55
	} else {
		if base.Ui32(l2) < base.Ui32(int32(16)) {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4)))
			m.T0[v33].(func(*base.Module, int32, int32, int32))(m, v10+int32(8), l0, l2)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 64, 4)))
				m.T0[v42].(func(*base.Module, int32, int32, int32))(m, v10+int32(8), l1, l2)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v45 = int32(0)
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					v55 = base.B2i32(v38 != v45) & base.B2i32(v47 != v45) & base.B2i32(v38 == v47)
					m.G0 = v10 + int32(16)
					return v55
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			if v19 == int32(0) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4)))
				m.T0[v33].(func(*base.Module, int32, int32, int32))(m, v10+int32(8), l0, l2)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 64, 4)))
					m.T0[v42].(func(*base.Module, int32, int32, int32))(m, v10+int32(8), l1, l2)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						v45 = int32(0)
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v55 = base.B2i32(v38 != v45) & base.B2i32(v47 != v45) & base.B2i32(v38 == v47)
						m.G0 = v10 + int32(16)
						return v55
					}
				}
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
				if v22 == int32(0) {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4)))
					m.T0[v33].(func(*base.Module, int32, int32, int32))(m, v10+int32(8), l0, l2)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 64, 4)))
						m.T0[v42].(func(*base.Module, int32, int32, int32))(m, v10+int32(8), l1, l2)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							v45 = int32(0)
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v55 = base.B2i32(v38 != v45) & base.B2i32(v47 != v45) & base.B2i32(v38 == v47)
							m.G0 = v10 + int32(16)
							return v55
						}
					}
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 168, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 4)))
					if v25 != v26 {
						v55 = v4
						m.G0 = v10 + int32(16)
						return v55
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4)))
						m.T0[v33].(func(*base.Module, int32, int32, int32))(m, v10+int32(8), l0, l2)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 64, 4)))
							m.T0[v42].(func(*base.Module, int32, int32, int32))(m, v10+int32(8), l1, l2)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								v45 = int32(0)
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v55 = base.B2i32(v38 != v45) & base.B2i32(v47 != v45) & base.B2i32(v38 == v47)
								m.G0 = v10 + int32(16)
								return v55
							}
						}
					}
				}
			}
		}
	}
}
func F_my_date_to_str(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	v3 = int32(0)
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v6 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v6)
	v8 = int32(100)
	v9 = base.I32_div_u_s(v5, v8)
	v12 = int32(1)
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9&int32(255)<<(uint(v12)%32))), 16019760, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v14)
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v5-v9*v8)&int32(65535)<<(uint(v12)%32))), 16019760, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))) = uint16(v23)
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v6)
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(v12)%32))), 16019760, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))) = uint16(v30)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v3)
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32<<(uint(v12)%32))), 16019760, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v37)
	return int32(10)
}
func F_my_instr_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v138 int32
	_ = v138
	v8 = int32(0)
	if base.Ui32(l2) < base.Ui32(l4) {
		v138 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v138
L2:
	;
	if l4 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v119)), 0, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+l5)), 0, 4))) = v116
	v138 = v121
	goto L1
L4:
	;
	if l6 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v29 = l2 - l4 + int32(1)
	if v29 == int32(0) {
		v138 = v8
		goto L1
	} else {
		goto L10
	}
L7:
	;
	return int32(1)
L8:
	;
	goto L9
L9:
	;
	v20 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v20
	v114 = v20
	v116 = v20
	v119 = int32(4)
	v121 = int32(1)
	v124 = int32(8)
	goto L3
L10:
	;
	v32 = l1 + v29
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v34)), 0, 1))))
	v44 = l1
	goto L11
L11:
	;
	v50 = v44 + int32(1)
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v51)), 0, 1))))
	if v36 != v53 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v96 = int32(2)
	if l6 == int32(0) {
		v138 = v96
		goto L1
	} else {
		goto L26
	}
L13:
	;
	if v50 == v32 {
		v138 = v8
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if l4 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v44 = v50
	goto L11
L17:
	;
	goto L12
L18:
	;
	v61 = int32(1)
	goto L19
L19:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v44)), 0, 1))))
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v72)), 0, 1))))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+l3)), 0, 1))))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v76)), 0, 1))))
	if v74 == v78 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v50 != v32 {
		v44 = v50
		goto L11
	} else {
		goto L25
	}
L21:
	;
	v81 = v61 + int32(1)
	if v81 != l4 {
		v61 = v81
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	goto L17
L25:
	;
	v138 = v8
	goto L1
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v103 = v50 + (l1 ^ int32(-1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v103
	if l6 == int32(1) {
		v138 = v96
		goto L1
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4))) = v103
	v114 = v103 + l4
	v116 = l4
	v119 = int32(16)
	v121 = v96
	v124 = int32(20)
	goto L3
}
func F_my_is_symlink(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v63 int64
	_ = v63
	var v65 int32
	_ = v65
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v84 int64
	_ = v84
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v96 int64
	_ = v96
	var v100 int64
	_ = v100
	var v104 int64
	_ = v104
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	v6 = m.G0
	v8 = v6 - int32(144)
	m.G0 = v8
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v17 = m.G1
	v19 = v17 + int32(328)
	v22 = F___wasilibc_find_relpath_alloc(m, l0, v12+int32(12), v19, v17+int32(332))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 == int32(-1) {
			v28 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(44)
			v144 = int32(-1)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v41 = m.G0
			v43 = v41 + int32(-64)
			m.G0 = v43
			v50 = F___wasi_path_filestat_get(m, v22, int32(0), v31, v43)
			mBase = m.M
			if v50 != 0 {
				v51 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v50
				v134 = int32(-1)
			} else {
				v53 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v53
				v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v55
				v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v57
				v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v59
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 8))) = v53
				v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v63
				v65 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 100, 4))) = v65
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4))) = v65
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(32))), 0, 8))) = v53
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(40))), 0, 8))) = v53
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8-int32(-64))), 0, 8))) = v53
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 56, 8)))
				v83 = int64(1000000000)
				v84 = base.I64_div_u_s(v82, v83)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 8))) = v84
				v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 48, 8)))
				v88 = base.I64_div_u_s(v86, v83)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 8))) = v88
				v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 8)))
				v92 = base.I64_div_u_s(v90, v83)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 8))) = v92
				v96 = v90 - v92*v83
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = uint32(v96)
				v100 = v86 - v88*v83
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = uint32(v100)
				v104 = v82 - v84*v83
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = uint32(v104)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(140))), 0, 4))) = v65
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(132))), 0, 8))) = v53
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(124))), 0, 8))) = v53
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 8))) = v53
				v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 1))))
				v124 = (v120 - int32(1)) & int32(255)
				if base.Ui32(int32(8)) < base.Ui32(v124) {
					v134 = v65
				} else {
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(int32(2))%32))), 8954352, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4))) = v131
					v134 = v65
				}
			}
			m.G0 = v43 - int32(-64)
			v144 = v134
		}
		m.G0 = v12 + int32(16)
		v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
		m.G0 = v8 + int32(144)
		return base.B2i32(v144 == int32(0)) & base.B2i32(v148&int32(57344) == int32(40960))
	}
}
func F_my_lengthsp_utf32(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	if l2 < int32(4) {
		v32 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v32
L2:
	;
	v10 = l2
	goto L3
L3:
	;
	v11 = l1 - int32(4) + v10
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(3))), 0, 1))))
	if v14 != int32(32) {
		v32 = v10
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v32 = v27
	goto L1
L5:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(2))), 0, 1))))
	if v19 != 0 {
		v32 = v10
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(1))), 0, 1))))
	if v22 != 0 {
		v32 = v10
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	if v23 != 0 {
		v32 = v10
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v27 = v10 - int32(4)
	if base.B2i32(v10 < int32(8)) == int32(0) {
		v10 = v27
		goto L3
	} else {
		goto L9
	}
L9:
	;
	goto L4
}
func F_my_longlong10_to_str_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(80)
	if v6 <= l3 {
		v31 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 1))) = uint8(v31)
		if l4 == int64(0) {
			v44 = int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 63, 1))) = uint8(v44)
			v121 = l1
			v123 = v13 + int32(63)
			v126 = v6
			v130 = int32(1)
		} else {
			v37 = l1
			v38 = l2
			v39 = l4
			v40 = v6
			v41 = v13 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v39) {
				v52 = v41
				v53 = v39
				for {
					v60 = v52 - int32(1)
					v62 = base.I64_div_u_s(v53, int64(10))
					v68 = base.I32_wrap_i64(v53+v62*int64(246)) + int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v68)
					if base.Ui64(int64(21474836479)) < base.Ui64(v53) {
						v52 = v60
						v53 = v62
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v53) < base.Ui64(int64(10)) {
					v110 = v60
				} else {
					v77 = v60
					v78 = v62
					v88 = v77
					v90 = base.I32_wrap_i64(v78)
					for {
						v96 = v88 - int32(1)
						v98 = base.I32_div_u_s(v90, int32(10))
						v103 = v98*int32(246) + v90 + int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v103)
						if base.Ui32(int32(9)) < base.Ui32(v90) {
							v88 = v96
							v90 = v98
							continue
						} else {
							break
						}
						break
					}
					v110 = v96
				}
			} else {
				v77 = v41
				v78 = v39
				v88 = v77
				v90 = base.I32_wrap_i64(v78)
				for {
					v96 = v88 - int32(1)
					v98 = base.I32_div_u_s(v90, int32(10))
					v103 = v98*int32(246) + v90 + int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v103)
					if base.Ui32(int32(9)) < base.Ui32(v90) {
						v88 = v96
						v90 = v98
						continue
					} else {
						break
					}
					break
				}
				v110 = v96
			}
			v117 = v41 - v110
			if base.Ui32(v38) < base.Ui32(v117) {
				v119 = v38
			} else {
				v119 = v117
			}
			v121 = v37
			v123 = v110
			v126 = v40
			v130 = v119
		}
	} else {
		if int64(0) <= l4 {
			v31 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 1))) = uint8(v31)
			if l4 == int64(0) {
				v44 = int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 63, 1))) = uint8(v44)
				v121 = l1
				v123 = v13 + int32(63)
				v126 = v6
				v130 = int32(1)
			} else {
				v37 = l1
				v38 = l2
				v39 = l4
				v40 = v6
				v41 = v13 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v39) {
					v52 = v41
					v53 = v39
					for {
						v60 = v52 - int32(1)
						v62 = base.I64_div_u_s(v53, int64(10))
						v68 = base.I32_wrap_i64(v53+v62*int64(246)) + int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v68)
						if base.Ui64(int64(21474836479)) < base.Ui64(v53) {
							v52 = v60
							v53 = v62
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v53) < base.Ui64(int64(10)) {
						v110 = v60
					} else {
						v77 = v60
						v78 = v62
						v88 = v77
						v90 = base.I32_wrap_i64(v78)
						for {
							v96 = v88 - int32(1)
							v98 = base.I32_div_u_s(v90, int32(10))
							v103 = v98*int32(246) + v90 + int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v103)
							if base.Ui32(int32(9)) < base.Ui32(v90) {
								v88 = v96
								v90 = v98
								continue
							} else {
								break
							}
							break
						}
						v110 = v96
					}
				} else {
					v77 = v41
					v78 = v39
					v88 = v77
					v90 = base.I32_wrap_i64(v78)
					for {
						v96 = v88 - int32(1)
						v98 = base.I32_div_u_s(v90, int32(10))
						v103 = v98*int32(246) + v90 + int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v103)
						if base.Ui32(int32(9)) < base.Ui32(v90) {
							v88 = v96
							v90 = v98
							continue
						} else {
							break
						}
						break
					}
					v110 = v96
				}
				v117 = v41 - v110
				if base.Ui32(v38) < base.Ui32(v117) {
					v119 = v38
				} else {
					v119 = v117
				}
				v121 = v37
				v123 = v110
				v126 = v40
				v130 = v119
			}
		} else {
			v18 = int32(45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v18)
			v20 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 1))) = uint8(v20)
			v22 = int32(1)
			v37 = l1 + v22
			v38 = l2 - v22
			v39 = int64(0) - l4
			v40 = v22
			v41 = v13 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v39) {
				v52 = v41
				v53 = v39
				for {
					v60 = v52 - int32(1)
					v62 = base.I64_div_u_s(v53, int64(10))
					v68 = base.I32_wrap_i64(v53+v62*int64(246)) + int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v68)
					if base.Ui64(int64(21474836479)) < base.Ui64(v53) {
						v52 = v60
						v53 = v62
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v53) < base.Ui64(int64(10)) {
					v110 = v60
				} else {
					v77 = v60
					v78 = v62
					v88 = v77
					v90 = base.I32_wrap_i64(v78)
					for {
						v96 = v88 - int32(1)
						v98 = base.I32_div_u_s(v90, int32(10))
						v103 = v98*int32(246) + v90 + int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v103)
						if base.Ui32(int32(9)) < base.Ui32(v90) {
							v88 = v96
							v90 = v98
							continue
						} else {
							break
						}
						break
					}
					v110 = v96
				}
			} else {
				v77 = v41
				v78 = v39
				v88 = v77
				v90 = base.I32_wrap_i64(v78)
				for {
					v96 = v88 - int32(1)
					v98 = base.I32_div_u_s(v90, int32(10))
					v103 = v98*int32(246) + v90 + int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v103)
					if base.Ui32(int32(9)) < base.Ui32(v90) {
						v88 = v96
						v90 = v98
						continue
					} else {
						break
					}
					break
				}
				v110 = v96
			}
			v117 = v41 - v110
			if base.Ui32(v38) < base.Ui32(v117) {
				v119 = v38
			} else {
				v119 = v117
			}
			v121 = v37
			v123 = v110
			v126 = v40
			v130 = v119
		}
	}
	if v130 != 0 {
		base.MemoryCopy(m, v121, v123, v130)
	} else {
	}
	return v130 + v126
}
func F_my_malloc_c(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895580, 0, 4)))
	v6 = F_my_malloc(m, l0, int32(16))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_my_message_sql(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = l2 & int32(2048)
	v15 = l2 & int32(1024)
	v16 = m.G1
	if l2&int32(128) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l1
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893936, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v46
		if v13 != 0 {
			v52 = int32(1570)
		} else {
			v52 = int32(1571)
		}
		if v15 != 0 {
			v53 = int32(1569)
		} else {
			v53 = v52
		}
		m.T0[v53].(func(*base.Module, int32, int32))(m, int32(8513707), v10)
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return
		} else {
			m.G0 = v10 + int32(16)
			return
		}
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
		if v21 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l1
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893936, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v46
			if v13 != 0 {
				v52 = int32(1570)
			} else {
				v52 = int32(1571)
			}
			if v15 != 0 {
				v53 = int32(1569)
			} else {
				v53 = v52
			}
			m.T0[v53].(func(*base.Module, int32, int32))(m, int32(8513707), v10)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return
			} else {
				m.G0 = v10 + int32(16)
				return
			}
		} else {
			if l2&int32(4096) != 0 {
				v26 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10448, 1))) = uint8(v26)
			} else {
			}
			if v13 != 0 {
				v32 = int32(1)
			} else {
				v32 = int32(2)
			}
			if v15 != 0 {
				v33 = int32(0)
			} else {
				v33 = v32
			}
			F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_(m, v21, l0, int32(16009792), v33, l1)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				if l2&int32(64) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l1
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893936, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v46
					if v13 != 0 {
						v52 = int32(1570)
					} else {
						v52 = int32(1571)
					}
					if v15 != 0 {
						v53 = int32(1569)
					} else {
						v53 = v52
					}
					m.T0[v53].(func(*base.Module, int32, int32))(m, int32(8513707), v10)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return
					} else {
						m.G0 = v10 + int32(16)
						return
					}
				} else {
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7541, 1))))
					if v38&int32(1) == int32(0) {
						m.G0 = v10 + int32(16)
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l1
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893936, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v46
						if v13 != 0 {
							v52 = int32(1570)
						} else {
							v52 = int32(1571)
						}
						if v15 != 0 {
							v53 = int32(1569)
						} else {
							v53 = v52
						}
						m.T0[v53].(func(*base.Module, int32, int32))(m, int32(8513707), v10)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return
						} else {
							m.G0 = v10 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F_my_native_to_mb_big5(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v14 int32
	_ = v14
	v2 = l1
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		if v2 <= int32(255) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
			return int32(1)
		} else {
			v14 = int32(base.Ui32(v2) >> (uint(int32(8)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v14)
			if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
				return int32(-102)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v2)
				return int32(2)
			}
		}
	}
}
func F_my_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	v6 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	v17 = m.G1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18894988, 0, 4)))
	if l4&int32(26) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = v6
	goto L3
L2:
	;
	v23 = v20
	goto L3
L3:
	;
	v24 = v23 | l4
	v26 = v24 & int32(512)
	v28 = v24 & int32(6)
	if v28 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	m.G0 = v15 + int32(32)
	return v337
L5:
	;
	if v28 != 0 {
		goto L99
	} else {
		goto L100
	}
L6:
	;
	if v24&int32(26) == int32(0) {
		goto L70
	} else {
		goto L71
	}
L7:
	;
	if v26 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	if v26 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L10:
	;
	v71 = l1
	v72 = l2
	v73 = l3
	v77 = v6
	goto L26
L11:
	;
	goto L10
L12:
	;
	goto L13
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v45 = F___wrap_pread(m, l0, l1, l2, l3)
	mBase = m.M
	if l2 == v45 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v217 = v45
	v220 = v6
	goto L6
L16:
	;
	v320 = l2
	v323 = v6
	goto L5
L17:
	;
	goto L18
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(368))), 0, 4)))
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v47
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v53 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v56 = m.G1
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(368))), 0, 4)))
	goto L23
L21:
	;
	v63 = v53
	goto L22
L22:
	;
	v64 = int32(1)
	if base.Ui32(v64) < base.Ui32(v45+v64) {
		v217 = v45
		v220 = v6
		goto L6
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(175)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v63 = v62
	goto L22
L24:
	;
	if v63 == int32(27) {
		goto L14
	} else {
		goto L25
	}
L25:
	;
	goto L15
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v84 = F___wrap_pread(m, l0, v71, v72, v73)
	mBase = m.M
	if v84 == v72 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v320 = v72
	v323 = v77
	goto L5
L29:
	;
	goto L30
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v87 = m.G1
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(368))), 0, 4)))
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v86
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v92 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v95 = m.G1
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(368))), 0, 4)))
	goto L35
L33:
	;
	v102 = v92
	goto L34
L34:
	;
	v105 = int32(1)
	v106 = v84 + v105
	if base.B2i32(v102 == int32(27))&base.B2i32(base.Ui32(v106) <= base.Ui32(v105)) != 0 {
		goto L26
	} else {
		goto L36
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = int32(175)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v102 = v101
	goto L34
L36:
	;
	if base.Ui32(v106) < base.Ui32(int32(2)) {
		v217 = v84
		v220 = v77
		goto L6
	} else {
		goto L37
	}
L37:
	;
	v71 = v71 + v84
	v72 = v72 - v84
	v73 = v73 + base.I64_extend_i32_u(v84)
	v77 = v84 + v77
	goto L26
L38:
	;
	goto L41
L39:
	;
	goto L40
L40:
	;
	v163 = l1
	v164 = l2
	v165 = l3
	v169 = v6
	goto L55
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v133 = F___wrap_pread(m, l0, l1, l2, l3)
	mBase = m.M
	if v133 == l2 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v320 = l2
	v323 = v6
	goto L5
L43:
	;
	goto L42
L44:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v136 = m.G1
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+int32(368))), 0, 4)))
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = v135
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v133 == int32(-1) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v145 = v141
	goto L48
L47:
	;
	v145 = int32(0)
	goto L48
L48:
	;
	if v145 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v148 = m.G1
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(368))), 0, 4)))
	goto L52
L50:
	;
	v155 = v141
	goto L51
L51:
	;
	v156 = int32(1)
	if base.Ui32(v156) < base.Ui32(v133+v156) {
		v217 = v133
		v220 = v6
		goto L6
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = int32(175)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v155 = v154
	goto L51
L53:
	;
	if v155 == int32(27) {
		goto L41
	} else {
		goto L54
	}
L54:
	;
	v217 = v133
	v220 = v6
	goto L6
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v176 = F___wrap_pread(m, l0, v163, v164, v165)
	mBase = m.M
	if v176 == v164 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v320 = v164
	v323 = v169
	goto L5
L58:
	;
	goto L59
L59:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v179 = m.G1
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(368))), 0, 4)))
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v178
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v176 == int32(-1) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v188 = v184
	goto L63
L62:
	;
	v188 = int32(0)
	goto L63
L63:
	;
	if v188 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v191 = m.G1
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+int32(368))), 0, 4)))
	goto L67
L65:
	;
	v198 = v184
	goto L66
L66:
	;
	v201 = int32(1)
	v202 = v176 + v201
	if base.B2i32(v198 == int32(27))&base.B2i32(base.Ui32(v202) <= base.Ui32(v201)) != 0 {
		goto L55
	} else {
		goto L68
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = int32(175)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v198 = v197
	goto L66
L68:
	;
	if base.Ui32(v202) < base.Ui32(int32(2)) {
		v217 = v176
		v220 = v169
		goto L6
	} else {
		goto L69
	}
L69:
	;
	v163 = v163 + v176
	v164 = v164 - v176
	v165 = v165 + base.I64_extend_i32_u(v176)
	v169 = v176 + v169
	goto L55
L70:
	;
	v313 = int32(-1)
	if v217 == v313 {
		v337 = v313
		goto L4
	} else {
		goto L97
	}
L71:
	;
	v229 = int32(-1)
	if v217 == v229 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v235 = int32(8749734)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v237) <= base.Ui32(l0) {
		v252 = v235
		goto L76
	} else {
		goto L77
	}
L73:
	;
	goto L74
L74:
	;
	if v28 == int32(0) {
		goto L70
	} else {
		goto L86
	}
L75:
	;
	v255 = m.G1
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(368))), 0, 4)))
	goto L83
L76:
	;
	goto L75
L77:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
	v243 = v240 + l0<<(uint(int32(3))%32)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	if v244 == int32(0) {
		v252 = v235
		goto L76
	} else {
		goto L78
	}
L78:
	;
	if int32(0) <= l0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
	if v249 != 0 {
		v252 = v244
		goto L76
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v252 = int32(8793401)
	goto L76
L82:
	;
	goto L81
L83:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v252
	F_my_error(m, int32(2), v24&int32(1088)|int32(4), v15+int32(16))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	return int32(0)
L85:
	;
	v337 = v229
	goto L4
L86:
	;
	v278 = int32(8749734)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v280) <= base.Ui32(l0) {
		v295 = v278
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v298 = m.G1
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+int32(368))), 0, 4)))
	goto L95
L88:
	;
	goto L87
L89:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
	v286 = v283 + l0<<(uint(int32(3))%32)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	if v287 == int32(0) {
		v295 = v278
		goto L88
	} else {
		goto L90
	}
L90:
	;
	if int32(0) <= l0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4)))
	if v292 != 0 {
		v295 = v287
		goto L88
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v295 = int32(8793401)
	goto L88
L94:
	;
	goto L93
L95:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v295
	F_my_error(m, int32(9), v24&int32(1088)|int32(4), v15)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L84
	} else {
		goto L96
	}
L96:
	;
	v337 = v229
	goto L4
L97:
	;
	if v28 != 0 {
		v337 = v313
		goto L4
	} else {
		goto L98
	}
L98:
	;
	v320 = v217
	v323 = v220
	goto L5
L99:
	;
	v330 = int32(0)
	goto L101
L100:
	;
	v330 = v320 + v323
	goto L101
L101:
	;
	v337 = v330
	goto L4
}
func F_my_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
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
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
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
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v197 int32
	_ = v197
	v6 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18894988, 0, 4)))
	if l4&int32(26) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = v6
	goto L3
L2:
	;
	v22 = v19
	goto L3
L3:
	;
	v23 = v22 | l4
	v24 = F___wrap_pwrite(m, l0, l1, l2, l3)
	mBase = m.M
	if l2 == v24 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	m.G0 = v15 + int32(16)
	return v197
L5:
	;
	if v179&int32(6) != 0 {
		v197 = v6
		goto L4
	} else {
		goto L61
	}
L6:
	;
	v176 = l2
	v179 = v23
	v181 = v6
	goto L5
L7:
	;
	goto L8
L8:
	;
	v26 = m.G1
	v28 = l1
	v29 = l2
	v30 = l3
	v31 = v24
	v32 = v23
	v34 = v6
	v36 = v6
	goto L9
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v40 = m.G1
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(368))), 0, 4)))
	goto L11
L10:
	;
	if v63&int32(6) == int32(0) {
		goto L47
	} else {
		goto L48
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v39
	if v31 != int32(-1) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v52 = v28 + v31
	v53 = v29 - v31
	v54 = v30 + base.I64_extend_i32_u(v31)
	v55 = v31 + v34
	goto L14
L13:
	;
	v52 = v28
	v53 = v29
	v54 = v30
	v55 = v34
	goto L14
L14:
	;
	v58 = m.G1
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(368))), 0, 4)))
	goto L15
L15:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 136, 4)))
	if v62 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v63 = v32 & int32(-33)
	goto L18
L17:
	;
	v63 = v32
	goto L18
L18:
	;
	v64 = m.G1
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(368))), 0, 4)))
	goto L21
L19:
	;
	if base.Ui32(int32(-2)) <= base.Ui32(v31-int32(1)) {
		goto L41
	} else {
		goto L42
	}
L20:
	;
	v87 = int32(8749734)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v89) <= base.Ui32(l0) {
		v104 = v87
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v68 != int32(51) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v71 = m.G1
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(368))), 0, 4)))
	goto L25
L23:
	;
	goto L24
L24:
	;
	if v63&int32(32) == int32(0) {
		goto L19
	} else {
		goto L28
	}
L25:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v75 != int32(19) {
		goto L19
	} else {
		goto L26
	}
L26:
	;
	if v63&int32(32) != 0 {
		goto L20
	} else {
		goto L27
	}
L27:
	;
	goto L19
L28:
	;
	goto L20
L29:
	;
	F_wait_for_free_space(m, v104, v36)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L37
	} else {
		goto L38
	}
L30:
	;
	goto L29
L31:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
	v95 = v92 + l0<<(uint(int32(3))%32)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v96 == int32(0) {
		v104 = v87
		goto L30
	} else {
		goto L32
	}
L32:
	;
	if int32(0) <= l0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	if v101 != 0 {
		v104 = v96
		goto L30
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v104 = int32(8793401)
	goto L30
L36:
	;
	goto L35
L37:
	;
	return int32(0)
L38:
	;
	v113 = F___wrap_pwrite(m, l0, v52, v53, v54)
	mBase = m.M
	if v113 != v53 {
		v28 = v52
		v29 = v53
		v30 = v54
		v31 = v113
		v32 = v63
		v34 = v55
		v36 = v36 + int32(1)
		goto L9
	} else {
		goto L39
	}
L39:
	;
	v176 = v53
	v179 = v63
	v181 = v55
	goto L5
L40:
	;
	goto L10
L41:
	;
	v119 = m.G1
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(368))), 0, 4)))
	goto L44
L42:
	;
	goto L43
L43:
	;
	v126 = F___wrap_pwrite(m, l0, v52, v53, v54)
	mBase = m.M
	if v126 != v53 {
		v28 = v52
		v29 = v53
		v30 = v54
		v31 = v126
		v32 = v63
		v34 = v55
		goto L9
	} else {
		goto L46
	}
L44:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v123 != int32(27) {
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v176 = v53
	v179 = v63
	v181 = v55
	goto L5
L47:
	;
	v176 = v31
	v179 = v63
	v181 = v55
	goto L5
L48:
	;
	goto L49
L49:
	;
	v132 = int32(-1)
	if v63&int32(26) == int32(0) {
		v197 = v132
		goto L4
	} else {
		goto L50
	}
L50:
	;
	v140 = int32(8749734)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v142) <= base.Ui32(l0) {
		v157 = v140
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v160 = m.G1
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(368))), 0, 4)))
	goto L59
L52:
	;
	goto L51
L53:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
	v148 = v145 + l0<<(uint(int32(3))%32)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if v149 == int32(0) {
		v157 = v140
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if int32(0) <= l0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4)))
	if v154 != 0 {
		v157 = v149
		goto L52
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v157 = int32(8793401)
	goto L52
L58:
	;
	goto L57
L59:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v157
	F_my_error(m, int32(3), v63&int32(1088)|int32(4), v15)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L37
	} else {
		goto L60
	}
L60:
	;
	v197 = v132
	goto L4
L61:
	;
	v197 = v176 + v181
	goto L4
}
func F_my_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v165 int32
	_ = v165
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v246 int32
	_ = v246
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281, v281__h uint64
	_, _ = v281, v281__h
	var v282 int32
	_ = v282
	var v284, v284__h uint64
	_, _ = v284, v284__h
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v429 int32
	_ = v429
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v525 int32
	_ = v525
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v605 int32
	_ = v605
	var v614 int32
	_ = v614
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650, v650__h uint64
	_, _ = v650, v650__h
	var v651 int32
	_ = v651
	var v653, v653__h uint64
	_, _ = v653, v653__h
	var v659 int32
	_ = v659
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v838 int32
	_ = v838
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v887 int32
	_ = v887
	var v896 int32
	_ = v896
	var v902 int32
	_ = v902
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v932, v932__h uint64
	_, _ = v932, v932__h
	var v933 int32
	_ = v933
	var v935, v935__h uint64
	_, _ = v935, v935__h
	var v940 int32
	_ = v940
	var v943 int32
	_ = v943
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v962 int32
	_ = v962
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v1004 int32
	_ = v1004
	var v1005, v1005__h uint64
	_, _ = v1005, v1005__h
	var v1007, v1007__h uint64
	_, _ = v1007, v1007__h
	var v1012 int32
	_ = v1012
	var v1017 int32
	_ = v1017
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1216 int32
	_ = v1216
	var v1225 int32
	_ = v1225
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1261, v1261__h uint64
	_, _ = v1261, v1261__h
	var v1262 int32
	_ = v1262
	var v1264, v1264__h uint64
	_, _ = v1264, v1264__h
	var v1270 int32
	_ = v1270
	var v1277 int32
	_ = v1277
	var v1279 int32
	_ = v1279
	var v1317 int32
	_ = v1317
	var v1319 int32
	_ = v1319
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1356 int32
	_ = v1356
	var v1359 int32
	_ = v1359
	var v1361 int32
	_ = v1361
	var v1362 int32
	_ = v1362
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1417 int32
	_ = v1417
	var v1419 int32
	_ = v1419
	var v1420 int32
	_ = v1420
	var v1428 int32
	_ = v1428
	var v1437 int32
	_ = v1437
	var v1471 int32
	_ = v1471
	var v1472 int32
	_ = v1472
	var v1473, v1473__h uint64
	_, _ = v1473, v1473__h
	var v1474 int32
	_ = v1474
	var v1476, v1476__h uint64
	_, _ = v1476, v1476__h
	var v1482 int32
	_ = v1482
	var v1489 int32
	_ = v1489
	var v1491 int32
	_ = v1491
	var v1529 int32
	_ = v1529
	var v1531 int32
	_ = v1531
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1568 int32
	_ = v1568
	var v1571 int32
	_ = v1571
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1623 int32
	_ = v1623
	var v1625 int32
	_ = v1625
	var v1663 int32
	_ = v1663
	var v1665 int32
	_ = v1665
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1702 int32
	_ = v1702
	var v1705 int32
	_ = v1705
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1725 int32
	_ = v1725
	var v1754 int32
	_ = v1754
	var v1755 int32
	_ = v1755
	var v1758 int32
	_ = v1758
	var v1760 int32
	_ = v1760
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1766 int32
	_ = v1766
	var v1772 int32
	_ = v1772
	var v1781 int32
	_ = v1781
	var v1815 int32
	_ = v1815
	var v1816 int32
	_ = v1816
	var v1817, v1817__h uint64
	_, _ = v1817, v1817__h
	var v1818 int32
	_ = v1818
	var v1820, v1820__h uint64
	_, _ = v1820, v1820__h
	var v1826 int32
	_ = v1826
	var v1833 int32
	_ = v1833
	var v1835 int32
	_ = v1835
	var v1873 int32
	_ = v1873
	var v1875 int32
	_ = v1875
	var v1908 int32
	_ = v1908
	var v1909 int32
	_ = v1909
	var v1912 int32
	_ = v1912
	var v1915 int32
	_ = v1915
	var v1927 int32
	_ = v1927
	var v1956 int32
	_ = v1956
	var v1957 int32
	_ = v1957
	var v1958 int32
	_ = v1958
	var v1959 int32
	_ = v1959
	var v1962 int32
	_ = v1962
	var v1964 int32
	_ = v1964
	var v1965 int32
	_ = v1965
	var v1966 int32
	_ = v1966
	var v1970 int32
	_ = v1970
	var v1972 int32
	_ = v1972
	var v1973 int32
	_ = v1973
	var v1981 int32
	_ = v1981
	var v1990 int32
	_ = v1990
	var v1996 int32
	_ = v1996
	var v2024 int32
	_ = v2024
	var v2025 int32
	_ = v2025
	var v2026, v2026__h uint64
	_, _ = v2026, v2026__h
	var v2027 int32
	_ = v2027
	var v2029, v2029__h uint64
	_, _ = v2029, v2029__h
	var v2034 int32
	_ = v2034
	var v2037 int32
	_ = v2037
	var v2043 int32
	_ = v2043
	var v2045 int32
	_ = v2045
	var v2083 int32
	_ = v2083
	var v2085 int32
	_ = v2085
	var v2118 int32
	_ = v2118
	var v2119 int32
	_ = v2119
	var v2122 int32
	_ = v2122
	var v2125 int32
	_ = v2125
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2170 int32
	_ = v2170
	var v2171 int32
	_ = v2171
	var v2174 int32
	_ = v2174
	var v2175 int32
	_ = v2175
	var v2178 int32
	_ = v2178
	var v2179 int32
	_ = v2179
	var v2182 int32
	_ = v2182
	var v2183 int32
	_ = v2183
	var v2186 int32
	_ = v2186
	var v2187 int32
	_ = v2187
	var v2191 int32
	_ = v2191
	var v2192 int32
	_ = v2192
	var v2195 int32
	_ = v2195
	var v2196 int32
	_ = v2196
	var v2238 int32
	_ = v2238
	var v2239 int32
	_ = v2239
	var v2243 int32
	_ = v2243
	var v2245 int32
	_ = v2245
	var v2246 int32
	_ = v2246
	var v2254 int32
	_ = v2254
	var v2263 int32
	_ = v2263
	var v2265 int32
	_ = v2265
	var v2297 int32
	_ = v2297
	var v2298 int32
	_ = v2298
	var v2299, v2299__h uint64
	_, _ = v2299, v2299__h
	var v2300 int32
	_ = v2300
	var v2302, v2302__h uint64
	_, _ = v2302, v2302__h
	var v2307 int32
	_ = v2307
	var v2310 int32
	_ = v2310
	var v2316 int32
	_ = v2316
	var v2318 int32
	_ = v2318
	var v2356 int32
	_ = v2356
	var v2358 int32
	_ = v2358
	var v2391 int32
	_ = v2391
	var v2392 int32
	_ = v2392
	var v2395 int32
	_ = v2395
	var v2398 int32
	_ = v2398
	var v2403 int32
	_ = v2403
	var v2404 int32
	_ = v2404
	var v2446 int32
	_ = v2446
	var v2447 int32
	_ = v2447
	var v2451 int32
	_ = v2451
	var v2453 int32
	_ = v2453
	var v2454 int32
	_ = v2454
	var v2462 int32
	_ = v2462
	var v2471 int32
	_ = v2471
	var v2477 int32
	_ = v2477
	var v2505 int32
	_ = v2505
	var v2506 int32
	_ = v2506
	var v2507, v2507__h uint64
	_, _ = v2507, v2507__h
	var v2508 int32
	_ = v2508
	var v2510, v2510__h uint64
	_, _ = v2510, v2510__h
	var v2515 int32
	_ = v2515
	var v2518 int32
	_ = v2518
	var v2524 int32
	_ = v2524
	var v2526 int32
	_ = v2526
	var v2564 int32
	_ = v2564
	var v2566 int32
	_ = v2566
	var v2599 int32
	_ = v2599
	var v2600 int32
	_ = v2600
	var v2603 int32
	_ = v2603
	var v2606 int32
	_ = v2606
	var v2648 int32
	_ = v2648
	var v2649 int32
	_ = v2649
	var v2650 int32
	_ = v2650
	var v2651 int32
	_ = v2651
	var v2656 int32
	_ = v2656
	var v2658 int32
	_ = v2658
	var v2660 int32
	_ = v2660
	var v2661 int32
	_ = v2661
	var v2669 int32
	_ = v2669
	var v2678 int32
	_ = v2678
	var v2682 int32
	_ = v2682
	var v2684 int32
	_ = v2684
	var v2712 int32
	_ = v2712
	var v2713, v2713__h uint64
	_, _ = v2713, v2713__h
	var v2714 int32
	_ = v2714
	var v2716, v2716__h uint64
	_, _ = v2716, v2716__h
	var v2721 int32
	_ = v2721
	var v2726 int32
	_ = v2726
	var v2732 int32
	_ = v2732
	var v2734 int32
	_ = v2734
	var v2771 int32
	_ = v2771
	var v2773 int32
	_ = v2773
	var v2806 int32
	_ = v2806
	var v2807 int32
	_ = v2807
	var v2810 int32
	_ = v2810
	var v2813 int32
	_ = v2813
	var v2854 int32
	_ = v2854
	var v2855 int32
	_ = v2855
	var v2856 int32
	_ = v2856
	var v2859 int32
	_ = v2859
	var v2860 int32
	_ = v2860
	var v2863 int32
	_ = v2863
	var v2864 int32
	_ = v2864
	var v2865 int32
	_ = v2865
	var v2868 int32
	_ = v2868
	var v2869 int32
	_ = v2869
	var v2872 int32
	_ = v2872
	var v2873 int32
	_ = v2873
	var v2874 int32
	_ = v2874
	var v2877 int32
	_ = v2877
	var v2878 int32
	_ = v2878
	var v2884 int32
	_ = v2884
	var v2885 int32
	_ = v2885
	var v2886 int32
	_ = v2886
	var v2889 int32
	_ = v2889
	var v2890 int32
	_ = v2890
	var v2901 int32
	_ = v2901
	var v2932 int32
	_ = v2932
	var v2933 int32
	_ = v2933
	var v2936 int32
	_ = v2936
	var v2938 int32
	_ = v2938
	var v2940 int32
	_ = v2940
	var v2941 int32
	_ = v2941
	var v2944 int32
	_ = v2944
	var v2950 int32
	_ = v2950
	var v2959 int32
	_ = v2959
	var v2993 int32
	_ = v2993
	var v2994 int32
	_ = v2994
	var v2995, v2995__h uint64
	_, _ = v2995, v2995__h
	var v2996 int32
	_ = v2996
	var v2998, v2998__h uint64
	_, _ = v2998, v2998__h
	var v3004 int32
	_ = v3004
	var v3011 int32
	_ = v3011
	var v3013 int32
	_ = v3013
	var v3051 int32
	_ = v3051
	var v3053 int32
	_ = v3053
	var v3086 int32
	_ = v3086
	var v3087 int32
	_ = v3087
	var v3090 int32
	_ = v3090
	var v3093 int32
	_ = v3093
	var v3098 int32
	_ = v3098
	var v3099 int32
	_ = v3099
	var v3100 int32
	_ = v3100
	var v3111 int32
	_ = v3111
	var v3142 int32
	_ = v3142
	var v3143 int32
	_ = v3143
	var v3146 int32
	_ = v3146
	var v3148 int32
	_ = v3148
	var v3150 int32
	_ = v3150
	var v3151 int32
	_ = v3151
	var v3162 int32
	_ = v3162
	var v3171 int32
	_ = v3171
	var v3177 int32
	_ = v3177
	var v3205 int32
	_ = v3205
	var v3206 int32
	_ = v3206
	var v3207, v3207__h uint64
	_, _ = v3207, v3207__h
	var v3208 int32
	_ = v3208
	var v3210, v3210__h uint64
	_, _ = v3210, v3210__h
	var v3215 int32
	_ = v3215
	var v3218 int32
	_ = v3218
	var v3224 int32
	_ = v3224
	var v3226 int32
	_ = v3226
	var v3264 int32
	_ = v3264
	var v3266 int32
	_ = v3266
	var v3299 int32
	_ = v3299
	var v3300 int32
	_ = v3300
	var v3303 int32
	_ = v3303
	var v3306 int32
	_ = v3306
	var v3316 int32
	_ = v3316
	var v3347 int32
	_ = v3347
	var v3348 int32
	_ = v3348
	var v3351 int32
	_ = v3351
	var v3353 int32
	_ = v3353
	var v3355 int32
	_ = v3355
	var v3356 int32
	_ = v3356
	var v3364 int32
	_ = v3364
	var v3372 int32
	_ = v3372
	var v3374 int32
	_ = v3374
	var v3376 int32
	_ = v3376
	var v3406 int32
	_ = v3406
	var v3407, v3407__h uint64
	_, _ = v3407, v3407__h
	var v3409, v3409__h uint64
	_, _ = v3409, v3409__h
	var v3414 int32
	_ = v3414
	var v3419 int32
	_ = v3419
	var v3425 int32
	_ = v3425
	var v3427 int32
	_ = v3427
	var v3464 int32
	_ = v3464
	var v3466 int32
	_ = v3466
	var v3499 int32
	_ = v3499
	var v3500 int32
	_ = v3500
	var v3503 int32
	_ = v3503
	var v3506 int32
	_ = v3506
	var v3547 int32
	_ = v3547
	var v3548 int32
	_ = v3548
	var v3551 int32
	_ = v3551
	var v3552 int32
	_ = v3552
	var v3555 int32
	_ = v3555
	var v3556 int32
	_ = v3556
	var v3559 int32
	_ = v3559
	var v3560 int32
	_ = v3560
	var v3563 int32
	_ = v3563
	var v3564 int32
	_ = v3564
	var v3567 int32
	_ = v3567
	var v3568 int32
	_ = v3568
	var v3572 int32
	_ = v3572
	var v3573 int32
	_ = v3573
	var v3576 int32
	_ = v3576
	var v3577 int32
	_ = v3577
	var v3619 int32
	_ = v3619
	var v3620 int32
	_ = v3620
	var v3624 int32
	_ = v3624
	var v3626 int32
	_ = v3626
	var v3627 int32
	_ = v3627
	var v3635 int32
	_ = v3635
	var v3645 int32
	_ = v3645
	var v3678 int32
	_ = v3678
	var v3679 int32
	_ = v3679
	var v3680, v3680__h uint64
	_, _ = v3680, v3680__h
	var v3681 int32
	_ = v3681
	var v3683, v3683__h uint64
	_, _ = v3683, v3683__h
	var v3689 int32
	_ = v3689
	var v3696 int32
	_ = v3696
	var v3699 int32
	_ = v3699
	var v3736 int32
	_ = v3736
	var v3739 int32
	_ = v3739
	var v3771 int32
	_ = v3771
	var v3772 int32
	_ = v3772
	var v3775 int32
	_ = v3775
	var v3778 int32
	_ = v3778
	var v3783 int32
	_ = v3783
	var v3784 int32
	_ = v3784
	var v3826 int32
	_ = v3826
	var v3827 int32
	_ = v3827
	var v3831 int32
	_ = v3831
	var v3833 int32
	_ = v3833
	var v3834 int32
	_ = v3834
	var v3842 int32
	_ = v3842
	var v3852 int32
	_ = v3852
	var v3885 int32
	_ = v3885
	var v3886 int32
	_ = v3886
	var v3887, v3887__h uint64
	_, _ = v3887, v3887__h
	var v3888 int32
	_ = v3888
	var v3890, v3890__h uint64
	_, _ = v3890, v3890__h
	var v3896 int32
	_ = v3896
	var v3903 int32
	_ = v3903
	var v3906 int32
	_ = v3906
	var v3943 int32
	_ = v3943
	var v3946 int32
	_ = v3946
	var v3978 int32
	_ = v3978
	var v3979 int32
	_ = v3979
	var v3982 int32
	_ = v3982
	var v3985 int32
	_ = v3985
	var v4031 int32
	_ = v4031
	var v4032 int32
	_ = v4032
	var v4071 int32
	_ = v4071
	var v4072 int32
	_ = v4072
	var v4105 int32
	_ = v4105
	var v4106 int32
	_ = v4106
	var v4115 int32
	_ = v4115
	var v4148 int32
	_ = v4148
	var v4149 int32
	_ = v4149
	var v4150 int32
	_ = v4150
	var v4159 int32
	_ = v4159
	var v4192 int32
	_ = v4192
	var v4193 int32
	_ = v4193
	var v4201 int32
	_ = v4201
	var v4235 int32
	_ = v4235
	var v4236 int32
	_ = v4236
	var v4237 int32
	_ = v4237
	var v4245 int32
	_ = v4245
	var v4280 int32
	_ = v4280
	var v4281 int32
	_ = v4281
	var v4284 int32
	_ = v4284
	var v4286 int32
	_ = v4286
	var v4288 int32
	_ = v4288
	var v4289 int32
	_ = v4289
	var v4297 int32
	_ = v4297
	var v4307 int32
	_ = v4307
	var v4310 int32
	_ = v4310
	var v4311 int32
	_ = v4311
	var v4339 int32
	_ = v4339
	var v4340, v4340__h uint64
	_, _ = v4340, v4340__h
	var v4342, v4342__h uint64
	_, _ = v4342, v4342__h
	var v4347 int32
	_ = v4347
	var v4352 int32
	_ = v4352
	var v4355 int32
	_ = v4355
	var v4358 int32
	_ = v4358
	var v4394 int32
	_ = v4394
	var v4397 int32
	_ = v4397
	var v4432 int32
	_ = v4432
	var v4433 int32
	_ = v4433
	var v4436 int32
	_ = v4436
	var v4439 int32
	_ = v4439
	var v4480 int32
	_ = v4480
	var v4481 int32
	_ = v4481
	var v4491 int32
	_ = v4491
	var v4492 int32
	_ = v4492
	var v4525 int32
	_ = v4525
	var v4526 int32
	_ = v4526
	var v4533 int32
	_ = v4533
	var v4537 int32
	_ = v4537
	var v4544 int32
	_ = v4544
	var v4557 int32
	_ = v4557
	var v4585 int32
	_ = v4585
	var v4586 int32
	_ = v4586
	var v4587 int32
	_ = v4587
	var v4589 int32
	_ = v4589
	var v4590 int32
	_ = v4590
	var v4599 int32
	_ = v4599
	var v4605 int32
	_ = v4605
	var v4609 int32
	_ = v4609
	var v4610 int32
	_ = v4610
	var v4611 int32
	_ = v4611
	var v4612 int32
	_ = v4612
	var v4618 int32
	_ = v4618
	var v4620 int32
	_ = v4620
	var v4652 int32
	_ = v4652
	v40 = m.G0
	v42 = v40 - int32(256)
	m.G0 = v42
	if base.Ui32(int32(2)) <= base.Ui32(l1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v48 = int32(0)
	v53 = int32(1)
	v67 = v42 - (l2+int32(15))&int32(-16)
	m.G0 = v67
	v71 = l0
	v73 = l2
	v74 = l3
	v83 = l0 + l2*(l1-v53)
	v89 = base.B2i32(l0&int32(3) == v48) & base.B2i32(l2 == int32(4))
	v93 = v42 | int32(8)
	v94 = v48 - l2
	v95 = v67
	v96 = v42
	v102 = l2 + v53
	v104 = l2 << (uint(v53) % 32)
	goto L4
L2:
	;
	v4652 = v42
	goto L3
L3:
	;
	m.G0 = v4652 + int32(256)
	return
L4:
	;
	v111 = base.I32_div_u_s(v83-v71, v73)
	v113 = v111 + int32(1)
	if base.Ui32(v113) <= base.Ui32(int32(9)) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v4652 = v4612
	goto L3
L6:
	;
	if base.Ui32(v4612) < base.Ui32(v4609) {
		v71 = v4587
		v73 = v4589
		v74 = v4590
		v83 = v4599
		v89 = v4605
		v93 = v4609
		v94 = v4610
		v95 = v4611
		v96 = v4612
		v102 = v4618
		v104 = v4620
		goto L4
	} else {
		goto L451
	}
L7:
	;
	v4585 = v93 - int32(8)
	v4586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4585)), 0, 4)))
	v4587 = v4586
	v4589 = v73
	v4590 = v74
	v4599 = v4557
	v4605 = v89
	v4609 = v4585
	v4610 = v94
	v4611 = v95
	v4612 = v96
	v4618 = v102
	v4620 = v104
	goto L6
L8:
	;
	v116 = v71 + v73
	if base.Ui32(v116) <= base.Ui32(v83) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v570 = int32(base.Ui32(v113) >> (uint(int32(1)) % 32))
	v571 = v570 * v73
	v572 = v71 + v571
	if base.Ui32(int32(41)) <= base.Ui32(v113) {
		goto L57
	} else {
		goto L58
	}
L11:
	;
	v119 = v71 + v102
	v122 = v71 + v104
	v136 = v116
	v139 = v71
	v149 = v94 - v71
	v150 = v119
	v151 = int32(0)
	v152 = v122
	goto L14
L12:
	;
	goto L13
L13:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93-int32(4))), 0, 4)))
	v4557 = v568
	goto L7
L14:
	;
	if base.Ui32(v136) <= base.Ui32(v71) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v525 = v73 + v136
	if base.Ui32(v525) <= base.Ui32(v83) {
		v136 = v525
		v139 = v73 + v139
		v149 = v149 - v73
		v150 = v73 + v150
		v151 = v151 + int32(1)
		v152 = v73 + v152
		goto L14
	} else {
		goto L49
	}
L17:
	;
	if v89 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v165 = v73 * v151
	v179 = v139
	v181 = v136
	v185 = v152
	v188 = v150
	v190 = int32(0)
	v191 = v149
	goto L21
L19:
	;
	goto L20
L20:
	;
	v429 = int32(0)
	goto L44
L21:
	;
	v210 = v181 + v94
	v211 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v210, v181)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L16
L23:
	;
	return
L24:
	;
	if v211 <= int32(0) {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v215 = v73 * v190
	v216 = v165 + v119 - v215
	v217 = v122 + v165 - v215
	if base.Ui32(v217) < base.Ui32(v216) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	if base.Ui32(v71) < base.Ui32(v210) {
		v179 = v179 + v94
		v181 = v210
		v185 = v185 - v73
		v188 = v188 - v73
		v190 = v190 + int32(1)
		v191 = v73 + v191
		goto L21
	} else {
		goto L43
	}
L27:
	;
	v334 = v294
	v337 = v297
	goto L40
L28:
	;
	v219 = v216
	goto L30
L29:
	;
	v219 = v217
	goto L30
L30:
	;
	v221 = v219 + (v215 + (v94 - (v71 + v165)))
	if base.Ui32(v221) < base.Ui32(int32(16)) {
		v294 = v210
		v297 = v181
		goto L27
	} else {
		goto L31
	}
L31:
	;
	if base.B2i32(base.Ui32(v71+(v165-v215)) < base.Ui32(v219))&base.B2i32(base.Ui32(v181) < base.Ui32(v219+v94)) != 0 {
		v294 = v210
		v297 = v181
		goto L27
	} else {
		goto L32
	}
L32:
	;
	if base.Ui32(v185) < base.Ui32(v188) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v231 = v188
	goto L35
L34:
	;
	v231 = v185
	goto L35
L35:
	;
	v233 = int32(-16)
	v236 = v221 & v233
	v246 = int32(0)
	goto L36
L36:
	;
	v279 = v246 + v181
	v280 = int32(0)
	base.Simd_p_fx7(m, v279, v246, v179)
	v290 = v246 + int32(16)
	if (v231+v191)&v233 != v290 {
		v246 = v290
		goto L36
	} else {
		goto L38
	}
L37:
	;
	if v221 == v236 {
		goto L26
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v294 = v210 + v236
	v297 = v181 + v236
	goto L27
L40:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v373)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))) = uint8(v372)
	v376 = int32(1)
	v379 = v337 + v376
	if base.Ui32(v379) < base.Ui32(v73+v181) {
		v334 = v334 + v376
		v337 = v379
		goto L40
	} else {
		goto L42
	}
L41:
	;
	goto L26
L42:
	;
	goto L41
L43:
	;
	goto L22
L44:
	;
	v467 = v429 + v139
	v468 = v429 + v136
	v469 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v467, v468)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L23
	} else {
		goto L46
	}
L45:
	;
	goto L16
L46:
	;
	if v469 <= int32(0) {
		goto L16
	} else {
		goto L47
	}
L47:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4))) = v474
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4))) = v473
	v477 = v429 - v73
	if base.Ui32(v71) < base.Ui32(v136+v477) {
		v429 = v477
		goto L44
	} else {
		goto L48
	}
L48:
	;
	goto L45
L49:
	;
	goto L15
L50:
	;
	if v73 != 0 {
		goto L395
	} else {
		goto L396
	}
L51:
	;
	v1956 = v572 + v577
	v1957 = v572 - v577
	v1958 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v1956, v1957)
	mBase = m.M
	v1959 = m.ExcPending
	if v1959 != 0 {
		goto L23
	} else {
		goto L196
	}
L52:
	;
	v1754 = v71 + v577
	v1755 = int32(1)
	v1758 = v71 + v73*(v576+v1755)
	v1760 = v1725 + v1755
	if base.Ui32(v1760) < base.Ui32(v1758) {
		goto L176
	} else {
		goto L177
	}
L53:
	;
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 0, 4)))
	v1712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 0, 4))) = v1712
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v1711
	v1927 = v1710
	goto L51
L54:
	;
	if v89 == int32(0) {
		v1725 = v807
		goto L52
	} else {
		goto L174
	}
L55:
	;
	v1663 = v1623
	v1665 = v1625
	goto L171
L56:
	;
	v1623 = v580
	v1625 = v838
	goto L55
L57:
	;
	v576 = int32(base.Ui32(v113) >> (uint(int32(3)) % 32))
	v577 = v576 * v73
	v579 = v577 << (uint(int32(1)) % 32)
	v580 = v71 + v579
	v581 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v580, v71)
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L23
	} else {
		goto L63
	}
L58:
	;
	goto L59
L59:
	;
	v945 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v83, v71)
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		goto L23
	} else {
		goto L112
	}
L60:
	;
	v867 = v71 + v577
	v868 = int32(1)
	v871 = v73*(v576+v868) + v71
	v873 = v838 + v868
	if base.Ui32(v873) < base.Ui32(v871) {
		goto L97
	} else {
		goto L98
	}
L61:
	;
	v824 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v580, v789)
	mBase = m.M
	v825 = m.ExcPending
	if v825 != 0 {
		goto L23
	} else {
		goto L95
	}
L62:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4))) = v821
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 4))) = v820
	v1927 = v819
	goto L51
L63:
	;
	if v581 < int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	if v89 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L66
L66:
	;
	v807 = v71 + v577
	v808 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v807, v71)
	mBase = m.M
	v809 = m.ExcPending
	if v809 != 0 {
		goto L23
	} else {
		goto L90
	}
L67:
	;
	v587 = int32(1)
	v588 = v580 + v587
	v594 = v71 + v73*(v576<<(uint(v587)%32)|v587)
	if base.Ui32(v594) < base.Ui32(v588) {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	goto L69
L69:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 4)))
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 4))) = v795
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v794
	v798 = v71 + v577
	v799 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v798, v71)
	mBase = m.M
	v800 = m.ExcPending
	if v800 != 0 {
		goto L23
	} else {
		goto L86
	}
L70:
	;
	v789 = v71 + v577
	v790 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v789, v71)
	mBase = m.M
	v791 = m.ExcPending
	if v791 != 0 {
		goto L23
	} else {
		goto L84
	}
L71:
	;
	v706 = v666
	v708 = v668
	goto L81
L72:
	;
	v596 = v588
	goto L74
L73:
	;
	v596 = v594
	goto L74
L74:
	;
	v597 = v596 - v580
	if base.Ui32(v597) < base.Ui32(int32(16)) {
		v666 = v71
		v668 = v580
		goto L71
	} else {
		goto L75
	}
L75:
	;
	if base.B2i32(base.Ui32(v71) < base.Ui32(v596))&base.B2i32(base.Ui32(v580) < base.Ui32(v596-v579)) != 0 {
		v666 = v71
		v668 = v580
		goto L71
	} else {
		goto L76
	}
L76:
	;
	v605 = v597 & int32(-16)
	v614 = int32(0)
	goto L77
L77:
	;
	v648 = v614 + v580
	v649 = int32(0)
	base.Simd_p_fx7(m, v648, v71, v614)
	v659 = v614 + int32(16)
	if v605 != v659 {
		v614 = v659
		goto L77
	} else {
		goto L79
	}
L78:
	;
	if v605 == v597 {
		goto L70
	} else {
		goto L80
	}
L79:
	;
	goto L78
L80:
	;
	v666 = v71 + v605
	v668 = v580 + v605
	goto L71
L81:
	;
	v741 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 1))))
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 1))) = uint8(v742)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 1))) = uint8(v741)
	v745 = int32(1)
	v748 = v708 + v745
	if base.Ui32(v748) < base.Ui32(v73+v580) {
		v706 = v706 + v745
		v708 = v748
		goto L81
	} else {
		goto L83
	}
L82:
	;
	goto L70
L83:
	;
	goto L82
L84:
	;
	if int32(0) <= v790 {
		goto L61
	} else {
		goto L85
	}
L85:
	;
	v1725 = v789
	goto L52
L86:
	;
	if v799 < int32(0) {
		v1710 = v798
		goto L53
	} else {
		goto L87
	}
L87:
	;
	v803 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v580, v798)
	mBase = m.M
	v804 = m.ExcPending
	if v804 != 0 {
		goto L23
	} else {
		goto L88
	}
L88:
	;
	if v803 < int32(0) {
		v819 = v798
		goto L62
	} else {
		goto L89
	}
L89:
	;
	v1927 = v798
	goto L51
L90:
	;
	if v808 < int32(0) {
		goto L54
	} else {
		goto L91
	}
L91:
	;
	v812 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v580, v807)
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L23
	} else {
		goto L92
	}
L92:
	;
	if int32(0) <= v812 {
		v1927 = v807
		goto L51
	} else {
		goto L93
	}
L93:
	;
	if v89 == int32(0) {
		v838 = v807
		goto L60
	} else {
		goto L94
	}
L94:
	;
	v819 = v807
	goto L62
L95:
	;
	if int32(0) <= v824 {
		v1927 = v789
		goto L51
	} else {
		goto L96
	}
L96:
	;
	v838 = v789
	goto L60
L97:
	;
	v875 = v871
	goto L99
L98:
	;
	v875 = v873
	goto L99
L99:
	;
	v876 = v875 - v838
	if base.Ui32(v876) < base.Ui32(int32(16)) {
		goto L56
	} else {
		goto L100
	}
L100:
	;
	if base.B2i32(base.Ui32(v580) < base.Ui32(v867+v876))&base.B2i32(base.Ui32(v838) < base.Ui32(v71+(v875+v579-v838))) != 0 {
		goto L56
	} else {
		goto L101
	}
L101:
	;
	v887 = v876 & int32(-16)
	v896 = int32(0)
	v902 = v887
	goto L102
L102:
	;
	v930 = v896 + v867
	v931 = int32(0)
	base.Simd_p_fx7(m, v930, v896, v580)
	v940 = int32(16)
	v943 = v902 - v940
	if v943 != 0 {
		v896 = v896 + v940
		v902 = v943
		goto L102
	} else {
		goto L104
	}
L103:
	;
	if v876 == v887 {
		v1927 = v838
		goto L51
	} else {
		goto L105
	}
L104:
	;
	goto L103
L105:
	;
	v1623 = v580 + v887
	v1625 = v867 + v887
	goto L55
L106:
	;
	v4031 = v83 + v94
	v4032 = v71 + v73
	goto L50
L107:
	;
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4)))
	v1575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = v1575
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 0, 4))) = v1574
	goto L106
L108:
	;
	v1412 = int32(1)
	v1413 = v572 + v1412
	v1417 = v71 + v73*(v570+v1412)
	if base.Ui32(v1417) < base.Ui32(v1413) {
		goto L159
	} else {
		goto L160
	}
L109:
	;
	if v89 != 0 {
		v1573 = v71
		goto L107
	} else {
		goto L157
	}
L110:
	;
	v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v1362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v1362
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v1361
	v1365 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v572, v71)
	mBase = m.M
	v1366 = m.ExcPending
	if v1366 != 0 {
		goto L23
	} else {
		goto L153
	}
L111:
	;
	v1200 = int32(1)
	v1201 = v572 + v1200
	v1205 = v73*(v570+v1200) + v71
	if base.Ui32(v1205) < base.Ui32(v1201) {
		goto L141
	} else {
		goto L142
	}
L112:
	;
	if v945 < int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	if v89 != 0 {
		goto L110
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v1153 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v572, v71)
	mBase = m.M
	v1154 = m.ExcPending
	if v1154 != 0 {
		goto L23
	} else {
		goto L135
	}
L116:
	;
	v949 = v83 + v73
	v951 = v83 + int32(1)
	if base.Ui32(v951) < base.Ui32(v949) {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	v1145 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v572, v71)
	mBase = m.M
	v1146 = m.ExcPending
	if v1146 != 0 {
		goto L23
	} else {
		goto L131
	}
L118:
	;
	v1062 = v1023
	v1064 = v1025
	goto L128
L119:
	;
	v953 = v949
	goto L121
L120:
	;
	v953 = v951
	goto L121
L121:
	;
	v954 = v953 - v83
	if base.Ui32(v954) < base.Ui32(int32(16)) {
		v1023 = v83
		v1025 = v71
		goto L118
	} else {
		goto L122
	}
L122:
	;
	if base.B2i32(base.Ui32(v83) < base.Ui32(v71+v954))&base.B2i32(base.Ui32(v71) < base.Ui32(v953)) != 0 {
		v1023 = v83
		v1025 = v71
		goto L118
	} else {
		goto L123
	}
L123:
	;
	v962 = v954 & int32(-16)
	v970 = v83
	v972 = v71
	v973 = v962
	goto L124
L124:
	;
	v1004 = int32(0)
	base.Simd_p_fx8(m, v970, v972)
	v1012 = int32(16)
	v1017 = v973 - v1012
	if v1017 != 0 {
		v970 = v970 + v1012
		v972 = v972 + v1012
		v973 = v1017
		goto L124
	} else {
		goto L126
	}
L125:
	;
	if v954 == v962 {
		goto L117
	} else {
		goto L127
	}
L126:
	;
	goto L125
L127:
	;
	v1023 = v83 + v962
	v1025 = v71 + v962
	goto L118
L128:
	;
	v1097 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))))
	v1098 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 1))) = uint8(v1098)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 1))) = uint8(v1097)
	v1101 = int32(1)
	v1104 = v1062 + v1101
	if base.Ui32(v1104) < base.Ui32(v949) {
		v1062 = v1104
		v1064 = v1064 + v1101
		goto L128
	} else {
		goto L130
	}
L129:
	;
	goto L117
L130:
	;
	goto L129
L131:
	;
	if v1145 < int32(0) {
		goto L108
	} else {
		goto L132
	}
L132:
	;
	v1149 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v83, v572)
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		goto L23
	} else {
		goto L133
	}
L133:
	;
	if v1149 < int32(0) {
		goto L111
	} else {
		goto L134
	}
L134:
	;
	goto L106
L135:
	;
	if v1153 < int32(0) {
		goto L109
	} else {
		goto L136
	}
L136:
	;
	v1157 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v83, v572)
	mBase = m.M
	v1158 = m.ExcPending
	if v1158 != 0 {
		goto L23
	} else {
		goto L137
	}
L137:
	;
	if int32(0) <= v1157 {
		goto L106
	} else {
		goto L138
	}
L138:
	;
	if v89 != 0 {
		v1573 = v83
		goto L107
	} else {
		goto L139
	}
L139:
	;
	goto L111
L140:
	;
	v1317 = v1277
	v1319 = v1279
	goto L150
L141:
	;
	v1207 = v1201
	goto L143
L142:
	;
	v1207 = v1205
	goto L143
L143:
	;
	v1208 = v1207 - v572
	if base.Ui32(v1208) < base.Ui32(int32(16)) {
		v1277 = v572
		v1279 = v83
		goto L140
	} else {
		goto L144
	}
L144:
	;
	if base.B2i32(base.Ui32(v572) < base.Ui32(v83+v1208))&base.B2i32(base.Ui32(v83) < base.Ui32(v1207)) != 0 {
		v1277 = v572
		v1279 = v83
		goto L140
	} else {
		goto L145
	}
L145:
	;
	v1216 = v1208 & int32(-16)
	v1225 = int32(0)
	goto L146
L146:
	;
	v1259 = v572 + v1225
	v1260 = int32(0)
	base.Simd_p_fx7(m, v1259, v1225, v83)
	v1270 = v1225 + int32(16)
	if v1216 != v1270 {
		v1225 = v1270
		goto L146
	} else {
		goto L148
	}
L147:
	;
	if v1216 == v1208 {
		goto L106
	} else {
		goto L149
	}
L148:
	;
	goto L147
L149:
	;
	v1277 = v572 + v1216
	v1279 = v83 + v1216
	goto L140
L150:
	;
	v1352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317)), 0, 1))))
	v1353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317)), 0, 1))) = uint8(v1353)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 0, 1))) = uint8(v1352)
	v1356 = int32(1)
	v1359 = v1317 + v1356
	if base.Ui32(v1359) < base.Ui32(v572+v73) {
		v1317 = v1359
		v1319 = v1319 + v1356
		goto L150
	} else {
		goto L152
	}
L151:
	;
	goto L106
L152:
	;
	goto L151
L153:
	;
	if v1365 < int32(0) {
		v1573 = v71
		goto L107
	} else {
		goto L154
	}
L154:
	;
	v1369 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v83, v572)
	mBase = m.M
	v1370 = m.ExcPending
	if v1370 != 0 {
		goto L23
	} else {
		goto L155
	}
L155:
	;
	if v1369 < int32(0) {
		v1573 = v83
		goto L107
	} else {
		goto L156
	}
L156:
	;
	goto L106
L157:
	;
	goto L108
L158:
	;
	v1529 = v1489
	v1531 = v1491
	goto L168
L159:
	;
	v1419 = v1413
	goto L161
L160:
	;
	v1419 = v1417
	goto L161
L161:
	;
	v1420 = v1419 - v572
	if base.Ui32(v1420) < base.Ui32(int32(16)) {
		v1489 = v572
		v1491 = v71
		goto L158
	} else {
		goto L162
	}
L162:
	;
	if base.B2i32(base.Ui32(v572) < base.Ui32(v1419-v571))&base.B2i32(base.Ui32(v71) < base.Ui32(v1419)) != 0 {
		v1489 = v572
		v1491 = v71
		goto L158
	} else {
		goto L163
	}
L163:
	;
	v1428 = v1420 & int32(-16)
	v1437 = int32(0)
	goto L164
L164:
	;
	v1471 = v572 + v1437
	v1472 = int32(0)
	base.Simd_p_fx7(m, v1471, v71, v1437)
	v1482 = v1437 + int32(16)
	if v1428 != v1482 {
		v1437 = v1482
		goto L164
	} else {
		goto L166
	}
L165:
	;
	if v1428 == v1420 {
		goto L106
	} else {
		goto L167
	}
L166:
	;
	goto L165
L167:
	;
	v1489 = v572 + v1428
	v1491 = v71 + v1428
	goto L158
L168:
	;
	v1564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 0, 1))))
	v1565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 0, 1))) = uint8(v1565)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 0, 1))) = uint8(v1564)
	v1568 = int32(1)
	v1571 = v1529 + v1568
	if base.Ui32(v1571) < base.Ui32(v572+v73) {
		v1529 = v1571
		v1531 = v1531 + v1568
		goto L168
	} else {
		goto L170
	}
L169:
	;
	goto L106
L170:
	;
	goto L169
L171:
	;
	v1698 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1665)), 0, 1))))
	v1699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1663)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1665)), 0, 1))) = uint8(v1699)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1663)), 0, 1))) = uint8(v1698)
	v1702 = int32(1)
	v1705 = v1665 + v1702
	if base.Ui32(v1705) < base.Ui32(v73+v867) {
		v1663 = v1663 + v1702
		v1665 = v1705
		goto L171
	} else {
		goto L173
	}
L172:
	;
	v1927 = v838
	goto L51
L173:
	;
	goto L172
L174:
	;
	v1710 = v807
	goto L53
L175:
	;
	v1873 = v1833
	v1875 = v1835
	goto L185
L176:
	;
	v1762 = v1758
	goto L178
L177:
	;
	v1762 = v1760
	goto L178
L178:
	;
	v1763 = v1762 - v1725
	if base.Ui32(v1763) < base.Ui32(int32(16)) {
		v1833 = v71
		v1835 = v1725
		goto L175
	} else {
		goto L179
	}
L179:
	;
	v1766 = v71 + v1763
	if base.B2i32(base.Ui32(v1725) < base.Ui32(v1766))&base.B2i32(base.Ui32(v71) < base.Ui32(v1766+v577)) != 0 {
		v1833 = v71
		v1835 = v1725
		goto L175
	} else {
		goto L180
	}
L180:
	;
	v1772 = v1763 & int32(-16)
	v1781 = int32(0)
	goto L181
L181:
	;
	v1815 = v1781 + v1754
	v1816 = int32(0)
	base.Simd_p_fx7(m, v1815, v71, v1781)
	v1826 = v1781 + int32(16)
	if v1772 != v1826 {
		v1781 = v1826
		goto L181
	} else {
		goto L183
	}
L182:
	;
	if v1772 == v1763 {
		v1927 = v1725
		goto L51
	} else {
		goto L184
	}
L183:
	;
	goto L182
L184:
	;
	v1833 = v71 + v1772
	v1835 = v1754 + v1772
	goto L175
L185:
	;
	v1908 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 0, 1))))
	v1909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 0, 1))) = uint8(v1909)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 0, 1))) = uint8(v1908)
	v1912 = int32(1)
	v1915 = v1875 + v1912
	if base.Ui32(v1915) < base.Ui32(v73+v1754) {
		v1873 = v1873 + v1912
		v1875 = v1915
		goto L185
	} else {
		goto L187
	}
L186:
	;
	v1927 = v1725
	goto L51
L187:
	;
	goto L186
L188:
	;
	v2648 = int32(0) - v577
	v2649 = v83 - v579
	v2650 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v83, v2649)
	mBase = m.M
	v2651 = m.ExcPending
	if v2651 != 0 {
		goto L23
	} else {
		goto L264
	}
L189:
	;
	v2446 = int32(1)
	v2447 = v572 + v2446
	v2451 = v73*(v570+v2446) + v71
	if base.Ui32(v2451) < base.Ui32(v2447) {
		goto L245
	} else {
		goto L246
	}
L190:
	;
	v2403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4)))
	v2404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = v2404
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 0, 4))) = v2403
	goto L188
L191:
	;
	if v89 == int32(0) {
		goto L189
	} else {
		goto L242
	}
L192:
	;
	v2238 = int32(1)
	v2239 = v572 + v2238
	v2243 = v73*(v570+v2238) + v71
	if base.Ui32(v2243) < base.Ui32(v2239) {
		goto L230
	} else {
		goto L231
	}
L193:
	;
	v2195 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v1956, v572)
	mBase = m.M
	v2196 = m.ExcPending
	if v2196 != 0 {
		goto L23
	} else {
		goto L226
	}
L194:
	;
	v2191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4)))
	v2192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1956)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = v2192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1956)), 0, 4))) = v2191
	goto L188
L195:
	;
	v2178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1956)), 0, 4)))
	v2179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1956)), 0, 4))) = v2179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 0, 4))) = v2178
	v2182 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v572, v1957)
	mBase = m.M
	v2183 = m.ExcPending
	if v2183 != 0 {
		goto L23
	} else {
		goto L222
	}
L196:
	;
	if v1958 < int32(0) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	if v89 != 0 {
		goto L195
	} else {
		goto L200
	}
L198:
	;
	goto L199
L199:
	;
	v2170 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v572, v1957)
	mBase = m.M
	v2171 = m.ExcPending
	if v2171 != 0 {
		goto L23
	} else {
		goto L217
	}
L200:
	;
	v1962 = v570 + v576
	v1964 = v73*v1962 + v71
	v1965 = int32(1)
	v1966 = v1964 + v1965
	v1970 = v73*(v1962+v1965) + v71
	if base.Ui32(v1970) < base.Ui32(v1966) {
		goto L203
	} else {
		goto L204
	}
L201:
	;
	v2166 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v572, v1957)
	mBase = m.M
	v2167 = m.ExcPending
	if v2167 != 0 {
		goto L23
	} else {
		goto L215
	}
L202:
	;
	v2083 = v2043
	v2085 = v2045
	goto L212
L203:
	;
	v1972 = v1966
	goto L205
L204:
	;
	v1972 = v1970
	goto L205
L205:
	;
	v1973 = v1972 - v1964
	if base.Ui32(v1973) < base.Ui32(int32(16)) {
		v2043 = v1957
		v2045 = v1956
		goto L202
	} else {
		goto L206
	}
L206:
	;
	if base.B2i32(base.Ui32(v1957) < base.Ui32(v1972))&base.B2i32(base.Ui32(v1956) < base.Ui32(v1972-v579)) != 0 {
		v2043 = v1957
		v2045 = v1956
		goto L202
	} else {
		goto L207
	}
L207:
	;
	v1981 = v1973 & int32(-16)
	v1990 = int32(0)
	v1996 = v1981
	goto L208
L208:
	;
	v2024 = v1990 + v1956
	v2025 = int32(0)
	base.Simd_p_fx7(m, v2024, v1990, v1957)
	v2034 = int32(16)
	v2037 = v1996 - v2034
	if v2037 != 0 {
		v1990 = v1990 + v2034
		v1996 = v2037
		goto L208
	} else {
		goto L210
	}
L209:
	;
	if v1973 == v1981 {
		goto L201
	} else {
		goto L211
	}
L210:
	;
	goto L209
L211:
	;
	v2043 = v1957 + v1981
	v2045 = v1956 + v1981
	goto L202
L212:
	;
	v2118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085)), 0, 1))))
	v2119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2083)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085)), 0, 1))) = uint8(v2119)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2083)), 0, 1))) = uint8(v2118)
	v2122 = int32(1)
	v2125 = v2085 + v2122
	if base.Ui32(v2125) < base.Ui32(v73+v1956) {
		v2083 = v2083 + v2122
		v2085 = v2125
		goto L212
	} else {
		goto L214
	}
L213:
	;
	goto L201
L214:
	;
	goto L213
L215:
	;
	if int32(0) <= v2166 {
		goto L193
	} else {
		goto L216
	}
L216:
	;
	goto L189
L217:
	;
	if v2170 < int32(0) {
		goto L191
	} else {
		goto L218
	}
L218:
	;
	v2174 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v1956, v572)
	mBase = m.M
	v2175 = m.ExcPending
	if v2175 != 0 {
		goto L23
	} else {
		goto L219
	}
L219:
	;
	if int32(0) <= v2174 {
		goto L188
	} else {
		goto L220
	}
L220:
	;
	if v89 != 0 {
		goto L194
	} else {
		goto L221
	}
L221:
	;
	goto L192
L222:
	;
	if v2182 < int32(0) {
		goto L190
	} else {
		goto L223
	}
L223:
	;
	v2186 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v1956, v572)
	mBase = m.M
	v2187 = m.ExcPending
	if v2187 != 0 {
		goto L23
	} else {
		goto L224
	}
L224:
	;
	if int32(0) <= v2186 {
		goto L188
	} else {
		goto L225
	}
L225:
	;
	goto L194
L226:
	;
	if int32(0) <= v2195 {
		goto L188
	} else {
		goto L227
	}
L227:
	;
	goto L192
L228:
	;
	v2356 = v2316
	v2358 = v2318
	goto L239
L229:
	;
	v2316 = v1956
	v2318 = v572
	goto L228
L230:
	;
	v2245 = v2239
	goto L232
L231:
	;
	v2245 = v2243
	goto L232
L232:
	;
	v2246 = v2245 - v572
	if base.Ui32(v2246) < base.Ui32(int32(16)) {
		goto L229
	} else {
		goto L233
	}
L233:
	;
	if base.B2i32(base.Ui32(v572) < base.Ui32(v2245+v577))&base.B2i32(base.Ui32(v1956) < base.Ui32(v2245)) != 0 {
		goto L229
	} else {
		goto L234
	}
L234:
	;
	v2254 = v2246 & int32(-16)
	v2263 = int32(0)
	v2265 = v2254
	goto L235
L235:
	;
	v2297 = v572 + v2263
	v2298 = int32(0)
	base.Simd_p_fx7(m, v2297, v2263, v1956)
	v2307 = int32(16)
	v2310 = v2265 - v2307
	if v2310 != 0 {
		v2263 = v2263 + v2307
		v2265 = v2310
		goto L235
	} else {
		goto L237
	}
L236:
	;
	if v2246 == v2254 {
		goto L188
	} else {
		goto L238
	}
L237:
	;
	goto L236
L238:
	;
	v2316 = v1956 + v2254
	v2318 = v572 + v2254
	goto L228
L239:
	;
	v2391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2358)), 0, 1))))
	v2392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2356)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2358)), 0, 1))) = uint8(v2392)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2356)), 0, 1))) = uint8(v2391)
	v2395 = int32(1)
	v2398 = v2358 + v2395
	if base.Ui32(v2398) < base.Ui32(v572+v73) {
		v2356 = v2356 + v2395
		v2358 = v2398
		goto L239
	} else {
		goto L241
	}
L240:
	;
	goto L188
L241:
	;
	goto L240
L242:
	;
	goto L190
L243:
	;
	v2564 = v2524
	v2566 = v2526
	goto L254
L244:
	;
	v2524 = v1957
	v2526 = v572
	goto L243
L245:
	;
	v2453 = v2447
	goto L247
L246:
	;
	v2453 = v2451
	goto L247
L247:
	;
	v2454 = v2453 - v572
	if base.Ui32(v2454) < base.Ui32(int32(16)) {
		goto L244
	} else {
		goto L248
	}
L248:
	;
	if base.B2i32(base.Ui32(v572) < base.Ui32(v2453-v577))&base.B2i32(base.Ui32(v1957) < base.Ui32(v2453)) != 0 {
		goto L244
	} else {
		goto L249
	}
L249:
	;
	v2462 = v2454 & int32(-16)
	v2471 = int32(0)
	v2477 = v2462
	goto L250
L250:
	;
	v2505 = v572 + v2471
	v2506 = int32(0)
	base.Simd_p_fx7(m, v2505, v2471, v1957)
	v2515 = int32(16)
	v2518 = v2477 - v2515
	if v2518 != 0 {
		v2471 = v2471 + v2515
		v2477 = v2518
		goto L250
	} else {
		goto L252
	}
L251:
	;
	if v2454 == v2462 {
		goto L188
	} else {
		goto L253
	}
L252:
	;
	goto L251
L253:
	;
	v2524 = v1957 + v2462
	v2526 = v572 + v2462
	goto L243
L254:
	;
	v2599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2566)), 0, 1))))
	v2600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2564)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2566)), 0, 1))) = uint8(v2600)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2564)), 0, 1))) = uint8(v2599)
	v2603 = int32(1)
	v2606 = v2566 + v2603
	if base.Ui32(v2606) < base.Ui32(v572+v73) {
		v2564 = v2564 + v2603
		v2566 = v2606
		goto L254
	} else {
		goto L256
	}
L255:
	;
	goto L188
L256:
	;
	goto L255
L257:
	;
	v3347 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v3316, v1927)
	mBase = m.M
	v3348 = m.ExcPending
	if v3348 != 0 {
		goto L23
	} else {
		goto L334
	}
L258:
	;
	v3142 = v83 + v2648
	v3143 = int32(1)
	v3146 = v73*(v3143-v576) + v83
	v3148 = v3111 + v3143
	if base.Ui32(v3148) < base.Ui32(v3146) {
		goto L314
	} else {
		goto L315
	}
L259:
	;
	v3099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3098)), 0, 4)))
	v3100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2649)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3098)), 0, 4))) = v3100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2649)), 0, 4))) = v3099
	v3316 = v3098
	goto L257
L260:
	;
	if v89 == int32(0) {
		v3111 = v2872
		goto L258
	} else {
		goto L311
	}
L261:
	;
	v2932 = v83 + v2648
	v2933 = int32(1)
	v2936 = v83 + v73*(v2933-v576)
	v2938 = v2901 + v2933
	if base.Ui32(v2938) < base.Ui32(v2936) {
		goto L299
	} else {
		goto L300
	}
L262:
	;
	v2889 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v83, v2854)
	mBase = m.M
	v2890 = m.ExcPending
	if v2890 != 0 {
		goto L23
	} else {
		goto L296
	}
L263:
	;
	v2885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2884)), 0, 4)))
	v2886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2884)), 0, 4))) = v2886
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v2885
	v3316 = v2884
	goto L257
L264:
	;
	if v2650 < int32(0) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	if v89 == int32(0) {
		goto L268
	} else {
		goto L269
	}
L266:
	;
	goto L267
L267:
	;
	v2872 = v83 + v2648
	v2873 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v2872, v2649)
	mBase = m.M
	v2874 = m.ExcPending
	if v2874 != 0 {
		goto L23
	} else {
		goto L291
	}
L268:
	;
	v2656 = v83 + v73
	v2658 = v83 + int32(1)
	if base.Ui32(v2658) < base.Ui32(v2656) {
		goto L273
	} else {
		goto L274
	}
L269:
	;
	goto L270
L270:
	;
	v2859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v2860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2649)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v2860
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2649)), 0, 4))) = v2859
	v2863 = v83 + v2648
	v2864 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v2863, v2649)
	mBase = m.M
	v2865 = m.ExcPending
	if v2865 != 0 {
		goto L23
	} else {
		goto L287
	}
L271:
	;
	v2854 = v83 + v2648
	v2855 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v2854, v2649)
	mBase = m.M
	v2856 = m.ExcPending
	if v2856 != 0 {
		goto L23
	} else {
		goto L285
	}
L272:
	;
	v2771 = v2732
	v2773 = v2734
	goto L282
L273:
	;
	v2660 = v2656
	goto L275
L274:
	;
	v2660 = v2658
	goto L275
L275:
	;
	v2661 = v2660 - v83
	if base.Ui32(v2661) < base.Ui32(int32(16)) {
		v2732 = v2649
		v2734 = v83
		goto L272
	} else {
		goto L276
	}
L276:
	;
	if base.B2i32(base.Ui32(v2649) < base.Ui32(v2660))&base.B2i32(base.Ui32(v83) < base.Ui32(v2660-v579)) != 0 {
		v2732 = v2649
		v2734 = v83
		goto L272
	} else {
		goto L277
	}
L277:
	;
	v2669 = v2661 & int32(-16)
	v2678 = v83
	v2682 = v2669
	v2684 = int32(0)
	goto L278
L278:
	;
	v2712 = int32(0)
	base.Simd_p_fx7(m, v2678, v2649, v2684)
	v2721 = int32(16)
	v2726 = v2682 - v2721
	if v2726 != 0 {
		v2678 = v2678 + v2721
		v2682 = v2726
		v2684 = v2684 + v2721
		goto L278
	} else {
		goto L280
	}
L279:
	;
	if v2661 == v2669 {
		goto L271
	} else {
		goto L281
	}
L280:
	;
	goto L279
L281:
	;
	v2732 = v2649 + v2669
	v2734 = v83 + v2669
	goto L272
L282:
	;
	v2806 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2773)), 0, 1))))
	v2807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2773)), 0, 1))) = uint8(v2807)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 0, 1))) = uint8(v2806)
	v2810 = int32(1)
	v2813 = v2773 + v2810
	if base.Ui32(v2813) < base.Ui32(v2656) {
		v2771 = v2771 + v2810
		v2773 = v2813
		goto L282
	} else {
		goto L284
	}
L283:
	;
	goto L271
L284:
	;
	goto L283
L285:
	;
	if int32(0) <= v2855 {
		goto L262
	} else {
		goto L286
	}
L286:
	;
	v3111 = v2854
	goto L258
L287:
	;
	if v2864 < int32(0) {
		v3098 = v2863
		goto L259
	} else {
		goto L288
	}
L288:
	;
	v2868 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v83, v2863)
	mBase = m.M
	v2869 = m.ExcPending
	if v2869 != 0 {
		goto L23
	} else {
		goto L289
	}
L289:
	;
	if v2868 < int32(0) {
		v2884 = v2863
		goto L263
	} else {
		goto L290
	}
L290:
	;
	v3316 = v2863
	goto L257
L291:
	;
	if v2873 < int32(0) {
		goto L260
	} else {
		goto L292
	}
L292:
	;
	v2877 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v83, v2872)
	mBase = m.M
	v2878 = m.ExcPending
	if v2878 != 0 {
		goto L23
	} else {
		goto L293
	}
L293:
	;
	if int32(0) <= v2877 {
		v3316 = v2872
		goto L257
	} else {
		goto L294
	}
L294:
	;
	if v89 == int32(0) {
		v2901 = v2872
		goto L261
	} else {
		goto L295
	}
L295:
	;
	v2884 = v2872
	goto L263
L296:
	;
	if int32(0) <= v2889 {
		v3316 = v2854
		goto L257
	} else {
		goto L297
	}
L297:
	;
	v2901 = v2854
	goto L261
L298:
	;
	v3051 = v3011
	v3053 = v3013
	goto L308
L299:
	;
	v2940 = v2936
	goto L301
L300:
	;
	v2940 = v2938
	goto L301
L301:
	;
	v2941 = v2940 - v2901
	if base.Ui32(v2941) < base.Ui32(int32(16)) {
		v3011 = v83
		v3013 = v2901
		goto L298
	} else {
		goto L302
	}
L302:
	;
	v2944 = v83 + v2941
	if base.B2i32(base.Ui32(v2901) < base.Ui32(v2944))&base.B2i32(base.Ui32(v83) < base.Ui32(v2944+v2648)) != 0 {
		v3011 = v83
		v3013 = v2901
		goto L298
	} else {
		goto L303
	}
L303:
	;
	v2950 = v2941 & int32(-16)
	v2959 = int32(0)
	goto L304
L304:
	;
	v2993 = v2959 + v2932
	v2994 = int32(0)
	base.Simd_p_fx7(m, v2993, v2959, v83)
	v3004 = v2959 + int32(16)
	if v2950 != v3004 {
		v2959 = v3004
		goto L304
	} else {
		goto L306
	}
L305:
	;
	if v2950 == v2941 {
		v3316 = v2901
		goto L257
	} else {
		goto L307
	}
L306:
	;
	goto L305
L307:
	;
	v3011 = v83 + v2950
	v3013 = v2932 + v2950
	goto L298
L308:
	;
	v3086 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3053)), 0, 1))))
	v3087 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3051)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3053)), 0, 1))) = uint8(v3087)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3051)), 0, 1))) = uint8(v3086)
	v3090 = int32(1)
	v3093 = v3053 + v3090
	if base.Ui32(v3093) < base.Ui32(v73+v2932) {
		v3051 = v3051 + v3090
		v3053 = v3093
		goto L308
	} else {
		goto L310
	}
L309:
	;
	v3316 = v2901
	goto L257
L310:
	;
	goto L309
L311:
	;
	v3098 = v2872
	goto L259
L312:
	;
	v3264 = v3224
	v3266 = v3226
	goto L323
L313:
	;
	v3224 = v2649
	v3226 = v3111
	goto L312
L314:
	;
	v3150 = v3146
	goto L316
L315:
	;
	v3150 = v3148
	goto L316
L316:
	;
	v3151 = v3150 - v3111
	if base.Ui32(v3151) < base.Ui32(int32(16)) {
		goto L313
	} else {
		goto L317
	}
L317:
	;
	if base.B2i32(base.Ui32(v2649) < base.Ui32(v3142+v3151))&base.B2i32(base.Ui32(v3111) < base.Ui32(v83+(v3150-(v3111+v579)))) != 0 {
		goto L313
	} else {
		goto L318
	}
L318:
	;
	v3162 = v3151 & int32(-16)
	v3171 = int32(0)
	v3177 = v3162
	goto L319
L319:
	;
	v3205 = v3171 + v3142
	v3206 = int32(0)
	base.Simd_p_fx7(m, v3205, v3171, v2649)
	v3215 = int32(16)
	v3218 = v3177 - v3215
	if v3218 != 0 {
		v3171 = v3171 + v3215
		v3177 = v3218
		goto L319
	} else {
		goto L321
	}
L320:
	;
	if v3162 == v3151 {
		v3316 = v3111
		goto L257
	} else {
		goto L322
	}
L321:
	;
	goto L320
L322:
	;
	v3224 = v2649 + v3162
	v3226 = v3142 + v3162
	goto L312
L323:
	;
	v3299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3266)), 0, 1))))
	v3300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3264)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3266)), 0, 1))) = uint8(v3300)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3264)), 0, 1))) = uint8(v3299)
	v3303 = int32(1)
	v3306 = v3266 + v3303
	if base.Ui32(v3306) < base.Ui32(v73+v3142) {
		v3264 = v3264 + v3303
		v3266 = v3306
		goto L323
	} else {
		goto L325
	}
L324:
	;
	v3316 = v3111
	goto L257
L325:
	;
	goto L324
L326:
	;
	v4031 = v83
	v4032 = v71
	goto L50
L327:
	;
	v3826 = int32(1)
	v3827 = v572 + v3826
	v3831 = v73*(v570+v3826) + v71
	if base.Ui32(v3831) < base.Ui32(v3827) {
		goto L383
	} else {
		goto L384
	}
L328:
	;
	v3783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4)))
	v3784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = v3784
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 0, 4))) = v3783
	goto L326
L329:
	;
	if v89 == int32(0) {
		goto L327
	} else {
		goto L380
	}
L330:
	;
	v3619 = int32(1)
	v3620 = v572 + v3619
	v3624 = v73*(v570+v3619) + v71
	if base.Ui32(v3624) < base.Ui32(v3620) {
		goto L368
	} else {
		goto L369
	}
L331:
	;
	v3576 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v3316, v572)
	mBase = m.M
	v3577 = m.ExcPending
	if v3577 != 0 {
		goto L23
	} else {
		goto L364
	}
L332:
	;
	v3572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4)))
	v3573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3316)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = v3573
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3316)), 0, 4))) = v3572
	goto L326
L333:
	;
	v3559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3316)), 0, 4)))
	v3560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3316)), 0, 4))) = v3560
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927)), 0, 4))) = v3559
	v3563 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v572, v1927)
	mBase = m.M
	v3564 = m.ExcPending
	if v3564 != 0 {
		goto L23
	} else {
		goto L360
	}
L334:
	;
	if v3347 < int32(0) {
		goto L335
	} else {
		goto L336
	}
L335:
	;
	if v89 != 0 {
		goto L333
	} else {
		goto L338
	}
L336:
	;
	goto L337
L337:
	;
	v3551 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v572, v1927)
	mBase = m.M
	v3552 = m.ExcPending
	if v3552 != 0 {
		goto L23
	} else {
		goto L355
	}
L338:
	;
	v3351 = v3316 + v73
	v3353 = v3316 + int32(1)
	if base.Ui32(v3353) < base.Ui32(v3351) {
		goto L341
	} else {
		goto L342
	}
L339:
	;
	v3547 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v572, v1927)
	mBase = m.M
	v3548 = m.ExcPending
	if v3548 != 0 {
		goto L23
	} else {
		goto L353
	}
L340:
	;
	v3464 = v3425
	v3466 = v3427
	goto L350
L341:
	;
	v3355 = v3351
	goto L343
L342:
	;
	v3355 = v3353
	goto L343
L343:
	;
	v3356 = v3355 - v3316
	if base.Ui32(v3356) < base.Ui32(int32(16)) {
		v3425 = v1927
		v3427 = v3316
		goto L340
	} else {
		goto L344
	}
L344:
	;
	if base.B2i32(base.Ui32(v1927) < base.Ui32(v3355))&base.B2i32(base.Ui32(v3316) < base.Ui32(v1927+v3356)) != 0 {
		v3425 = v1927
		v3427 = v3316
		goto L340
	} else {
		goto L345
	}
L345:
	;
	v3364 = v3356 & int32(-16)
	v3372 = v1927
	v3374 = v3316
	v3376 = v3364
	goto L346
L346:
	;
	v3406 = int32(0)
	base.Simd_p_fx8(m, v3374, v3372)
	v3414 = int32(16)
	v3419 = v3376 - v3414
	if v3419 != 0 {
		v3372 = v3372 + v3414
		v3374 = v3374 + v3414
		v3376 = v3419
		goto L346
	} else {
		goto L348
	}
L347:
	;
	if v3356 == v3364 {
		goto L339
	} else {
		goto L349
	}
L348:
	;
	goto L347
L349:
	;
	v3425 = v1927 + v3364
	v3427 = v3316 + v3364
	goto L340
L350:
	;
	v3499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3466)), 0, 1))))
	v3500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3464)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3466)), 0, 1))) = uint8(v3500)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3464)), 0, 1))) = uint8(v3499)
	v3503 = int32(1)
	v3506 = v3466 + v3503
	if base.Ui32(v3506) < base.Ui32(v3351) {
		v3464 = v3464 + v3503
		v3466 = v3506
		goto L350
	} else {
		goto L352
	}
L351:
	;
	goto L339
L352:
	;
	goto L351
L353:
	;
	if int32(0) <= v3547 {
		goto L331
	} else {
		goto L354
	}
L354:
	;
	goto L327
L355:
	;
	if v3551 < int32(0) {
		goto L329
	} else {
		goto L356
	}
L356:
	;
	v3555 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v3316, v572)
	mBase = m.M
	v3556 = m.ExcPending
	if v3556 != 0 {
		goto L23
	} else {
		goto L357
	}
L357:
	;
	if int32(0) <= v3555 {
		v4031 = v83
		v4032 = v71
		goto L50
	} else {
		goto L358
	}
L358:
	;
	if v89 != 0 {
		goto L332
	} else {
		goto L359
	}
L359:
	;
	goto L330
L360:
	;
	if v3563 < int32(0) {
		goto L328
	} else {
		goto L361
	}
L361:
	;
	v3567 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v3316, v572)
	mBase = m.M
	v3568 = m.ExcPending
	if v3568 != 0 {
		goto L23
	} else {
		goto L362
	}
L362:
	;
	if int32(0) <= v3567 {
		v4031 = v83
		v4032 = v71
		goto L50
	} else {
		goto L363
	}
L363:
	;
	goto L332
L364:
	;
	if int32(0) <= v3576 {
		v4031 = v83
		v4032 = v71
		goto L50
	} else {
		goto L365
	}
L365:
	;
	goto L330
L366:
	;
	v3736 = v3696
	v3739 = v3699
	goto L377
L367:
	;
	v3696 = v572
	v3699 = v3316
	goto L366
L368:
	;
	v3626 = v3620
	goto L370
L369:
	;
	v3626 = v3624
	goto L370
L370:
	;
	v3627 = v3626 - v572
	if base.Ui32(v3627) < base.Ui32(int32(16)) {
		goto L367
	} else {
		goto L371
	}
L371:
	;
	if base.B2i32(base.Ui32(v572) < base.Ui32(v3316+v3627))&base.B2i32(base.Ui32(v3316) < base.Ui32(v3626)) != 0 {
		goto L367
	} else {
		goto L372
	}
L372:
	;
	v3635 = v3627 & int32(-16)
	v3645 = int32(0)
	goto L373
L373:
	;
	v3678 = v572 + v3645
	v3679 = int32(0)
	base.Simd_p_fx7(m, v3678, v3645, v3316)
	v3689 = v3645 + int32(16)
	if v3635 != v3689 {
		v3645 = v3689
		goto L373
	} else {
		goto L375
	}
L374:
	;
	if v3627 == v3635 {
		v4031 = v83
		v4032 = v71
		goto L50
	} else {
		goto L376
	}
L375:
	;
	goto L374
L376:
	;
	v3696 = v572 + v3635
	v3699 = v3316 + v3635
	goto L366
L377:
	;
	v3771 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3736)), 0, 1))))
	v3772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3739)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3736)), 0, 1))) = uint8(v3772)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3739)), 0, 1))) = uint8(v3771)
	v3775 = int32(1)
	v3778 = v3736 + v3775
	if base.Ui32(v3778) < base.Ui32(v572+v73) {
		v3736 = v3778
		v3739 = v3739 + v3775
		goto L377
	} else {
		goto L379
	}
L378:
	;
	goto L326
L379:
	;
	goto L378
L380:
	;
	goto L328
L381:
	;
	v3943 = v3903
	v3946 = v3906
	goto L392
L382:
	;
	v3903 = v572
	v3906 = v1927
	goto L381
L383:
	;
	v3833 = v3827
	goto L385
L384:
	;
	v3833 = v3831
	goto L385
L385:
	;
	v3834 = v3833 - v572
	if base.Ui32(v3834) < base.Ui32(int32(16)) {
		goto L382
	} else {
		goto L386
	}
L386:
	;
	if base.B2i32(base.Ui32(v572) < base.Ui32(v3834+v1927))&base.B2i32(base.Ui32(v1927) < base.Ui32(v3833)) != 0 {
		goto L382
	} else {
		goto L387
	}
L387:
	;
	v3842 = v3834 & int32(-16)
	v3852 = int32(0)
	goto L388
L388:
	;
	v3885 = v572 + v3852
	v3886 = int32(0)
	base.Simd_p_fx7(m, v3885, v3852, v1927)
	v3896 = v3852 + int32(16)
	if v3842 != v3896 {
		v3852 = v3896
		goto L388
	} else {
		goto L390
	}
L389:
	;
	if v3834 == v3842 {
		v4031 = v83
		v4032 = v71
		goto L50
	} else {
		goto L391
	}
L390:
	;
	goto L389
L391:
	;
	v3903 = v572 + v3842
	v3906 = v1927 + v3842
	goto L381
L392:
	;
	v3978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3943)), 0, 1))))
	v3979 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3946)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3943)), 0, 1))) = uint8(v3979)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3946)), 0, 1))) = uint8(v3978)
	v3982 = int32(1)
	v3985 = v3943 + v3982
	if base.Ui32(v3985) < base.Ui32(v572+v73) {
		v3943 = v3985
		v3946 = v3946 + v3982
		goto L392
	} else {
		goto L394
	}
L393:
	;
	goto L326
L394:
	;
	goto L393
L395:
	;
	base.MemoryCopy(m, v95, v572, v73)
	goto L397
L396:
	;
	goto L397
L397:
	;
	v4071 = v4031
	v4072 = v4032
	goto L399
L398:
	;
	v4525 = v83 - v4492
	v4526 = v4491 - v71
	if v4526 <= int32(0) {
		goto L439
	} else {
		goto L440
	}
L399:
	;
	v4105 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v4072, v95)
	mBase = m.M
	v4106 = m.ExcPending
	if v4106 != 0 {
		goto L23
	} else {
		goto L401
	}
L400:
	;
	if v4245 != v4159 {
		v4491 = v4245
		v4492 = v4159
		goto L398
	} else {
		goto L438
	}
L401:
	;
	if v4105 < int32(0) {
		goto L402
	} else {
		goto L403
	}
L402:
	;
	v4115 = v4072
	goto L405
L403:
	;
	v4159 = v4072
	goto L404
L404:
	;
	v4192 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v95, v4071)
	mBase = m.M
	v4193 = m.ExcPending
	if v4193 != 0 {
		goto L23
	} else {
		goto L409
	}
L405:
	;
	v4148 = v73 + v4115
	v4149 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v4148, v95)
	mBase = m.M
	v4150 = m.ExcPending
	if v4150 != 0 {
		goto L23
	} else {
		goto L407
	}
L406:
	;
	v4159 = v4148
	goto L404
L407:
	;
	if v4149 < int32(0) {
		v4115 = v4148
		goto L405
	} else {
		goto L408
	}
L408:
	;
	goto L406
L409:
	;
	if v4192 < int32(0) {
		goto L410
	} else {
		goto L411
	}
L410:
	;
	v4201 = v4071
	goto L413
L411:
	;
	v4245 = v4071
	goto L412
L412:
	;
	if base.Ui32(v4159) < base.Ui32(v4245) {
		goto L417
	} else {
		goto L418
	}
L413:
	;
	v4235 = v4201 + v94
	v4236 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v95, v4235)
	mBase = m.M
	v4237 = m.ExcPending
	if v4237 != 0 {
		goto L23
	} else {
		goto L415
	}
L414:
	;
	v4245 = v4235
	goto L412
L415:
	;
	if v4236 < int32(0) {
		v4201 = v4235
		goto L413
	} else {
		goto L416
	}
L416:
	;
	goto L414
L417:
	;
	if v89 != 0 {
		goto L421
	} else {
		goto L422
	}
L418:
	;
	goto L419
L419:
	;
	goto L400
L420:
	;
	v4480 = v73 + v4159
	v4481 = v4245 + v94
	if base.Ui32(v4480) <= base.Ui32(v4481) {
		v4071 = v4481
		v4072 = v4480
		goto L399
	} else {
		goto L437
	}
L421:
	;
	v4280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4159)), 0, 4)))
	v4281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4245)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4159)), 0, 4))) = v4281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4245)), 0, 4))) = v4280
	goto L420
L422:
	;
	goto L423
L423:
	;
	v4284 = v4159 + v73
	v4286 = v4159 + int32(1)
	if base.Ui32(v4286) < base.Ui32(v4284) {
		goto L425
	} else {
		goto L426
	}
L424:
	;
	v4394 = v4355
	v4397 = v4358
	goto L434
L425:
	;
	v4288 = v4284
	goto L427
L426:
	;
	v4288 = v4286
	goto L427
L427:
	;
	v4289 = v4288 - v4159
	if base.Ui32(v4289) < base.Ui32(int32(16)) {
		v4355 = v4245
		v4358 = v4159
		goto L424
	} else {
		goto L428
	}
L428:
	;
	if base.B2i32(base.Ui32(v4245) < base.Ui32(v4288))&base.B2i32(base.Ui32(v4159) < base.Ui32(v4245+v4289)) != 0 {
		v4355 = v4245
		v4358 = v4159
		goto L424
	} else {
		goto L429
	}
L429:
	;
	v4297 = v4289 & int32(-16)
	v4307 = v4159
	v4310 = v4245
	v4311 = v4297
	goto L430
L430:
	;
	v4339 = int32(0)
	base.Simd_p_fx8(m, v4307, v4310)
	v4347 = int32(16)
	v4352 = v4311 - v4347
	if v4352 != 0 {
		v4307 = v4307 + v4347
		v4310 = v4310 + v4347
		v4311 = v4352
		goto L430
	} else {
		goto L432
	}
L431:
	;
	if v4289 == v4297 {
		goto L420
	} else {
		goto L433
	}
L432:
	;
	goto L431
L433:
	;
	v4355 = v4245 + v4297
	v4358 = v4159 + v4297
	goto L424
L434:
	;
	v4432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4397)), 0, 1))))
	v4433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4394)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4397)), 0, 1))) = uint8(v4433)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4394)), 0, 1))) = uint8(v4432)
	v4436 = int32(1)
	v4439 = v4397 + v4436
	if base.Ui32(v4439) < base.Ui32(v4284) {
		v4394 = v4394 + v4436
		v4397 = v4439
		goto L434
	} else {
		goto L436
	}
L435:
	;
	goto L420
L436:
	;
	goto L435
L437:
	;
	v4491 = v4481
	v4492 = v4480
	goto L398
L438:
	;
	v4491 = v4245 + v94
	v4492 = v73 + v4159
	goto L398
L439:
	;
	if int32(0) < v4525 {
		goto L442
	} else {
		goto L443
	}
L440:
	;
	goto L441
L441:
	;
	if int32(0) < v4525 {
		goto L445
	} else {
		goto L446
	}
L442:
	;
	v4587 = v4492
	v4589 = v73
	v4590 = v74
	v4599 = v83
	v4605 = v89
	v4609 = v93
	v4610 = v94
	v4611 = v95
	v4612 = v96
	v4618 = v102
	v4620 = v104
	goto L6
L443:
	;
	goto L444
L444:
	;
	v4533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93-int32(4))), 0, 4)))
	v4557 = v4533
	goto L7
L445:
	;
	v4537 = v93 + int32(8)
	if base.Ui32(v4525) < base.Ui32(v4526) {
		goto L448
	} else {
		goto L449
	}
L446:
	;
	v4544 = v93
	goto L447
L447:
	;
	v4587 = v71
	v4589 = v73
	v4590 = v74
	v4599 = v4491
	v4605 = v89
	v4609 = v4544
	v4610 = v94
	v4611 = v95
	v4612 = v96
	v4618 = v102
	v4620 = v104
	goto L6
L448:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v4491
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v71
	v4587 = v4492
	v4589 = v73
	v4590 = v74
	v4599 = v83
	v4605 = v89
	v4609 = v4537
	v4610 = v94
	v4611 = v95
	v4612 = v96
	v4618 = v102
	v4620 = v104
	goto L6
L449:
	;
	goto L450
L450:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v4492
	v4544 = v4537
	goto L447
L451:
	;
	goto L5
}
func F_my_qsort2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v168 int32
	_ = v168
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v251 int32
	_ = v251
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286, v286__h uint64
	_, _ = v286, v286__h
	var v287 int32
	_ = v287
	var v289, v289__h uint64
	_, _ = v289, v289__h
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v437 int32
	_ = v437
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v535 int32
	_ = v535
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v616 int32
	_ = v616
	var v626 int32
	_ = v626
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662, v662__h uint64
	_, _ = v662, v662__h
	var v663 int32
	_ = v663
	var v665, v665__h uint64
	_, _ = v665, v665__h
	var v671 int32
	_ = v671
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v854 int32
	_ = v854
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v903 int32
	_ = v903
	var v913 int32
	_ = v913
	var v919 int32
	_ = v919
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v949, v949__h uint64
	_, _ = v949, v949__h
	var v950 int32
	_ = v950
	var v952, v952__h uint64
	_, _ = v952, v952__h
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v979 int32
	_ = v979
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v1022 int32
	_ = v1022
	var v1023, v1023__h uint64
	_, _ = v1023, v1023__h
	var v1025, v1025__h uint64
	_, _ = v1025, v1025__h
	var v1030 int32
	_ = v1030
	var v1035 int32
	_ = v1035
	var v1042 int32
	_ = v1042
	var v1044 int32
	_ = v1044
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1121 int32
	_ = v1121
	var v1124 int32
	_ = v1124
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1238 int32
	_ = v1238
	var v1248 int32
	_ = v1248
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1284, v1284__h uint64
	_, _ = v1284, v1284__h
	var v1285 int32
	_ = v1285
	var v1287, v1287__h uint64
	_, _ = v1287, v1287__h
	var v1293 int32
	_ = v1293
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1342 int32
	_ = v1342
	var v1344 int32
	_ = v1344
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1381 int32
	_ = v1381
	var v1384 int32
	_ = v1384
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1443 int32
	_ = v1443
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1454 int32
	_ = v1454
	var v1464 int32
	_ = v1464
	var v1498 int32
	_ = v1498
	var v1499 int32
	_ = v1499
	var v1500, v1500__h uint64
	_, _ = v1500, v1500__h
	var v1501 int32
	_ = v1501
	var v1503, v1503__h uint64
	_, _ = v1503, v1503__h
	var v1509 int32
	_ = v1509
	var v1517 int32
	_ = v1517
	var v1519 int32
	_ = v1519
	var v1558 int32
	_ = v1558
	var v1560 int32
	_ = v1560
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1597 int32
	_ = v1597
	var v1600 int32
	_ = v1600
	var v1602 int32
	_ = v1602
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1654 int32
	_ = v1654
	var v1656 int32
	_ = v1656
	var v1695 int32
	_ = v1695
	var v1697 int32
	_ = v1697
	var v1730 int32
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1734 int32
	_ = v1734
	var v1737 int32
	_ = v1737
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1758 int32
	_ = v1758
	var v1787 int32
	_ = v1787
	var v1788 int32
	_ = v1788
	var v1791 int32
	_ = v1791
	var v1793 int32
	_ = v1793
	var v1795 int32
	_ = v1795
	var v1796 int32
	_ = v1796
	var v1799 int32
	_ = v1799
	var v1805 int32
	_ = v1805
	var v1815 int32
	_ = v1815
	var v1849 int32
	_ = v1849
	var v1850 int32
	_ = v1850
	var v1851, v1851__h uint64
	_, _ = v1851, v1851__h
	var v1852 int32
	_ = v1852
	var v1854, v1854__h uint64
	_, _ = v1854, v1854__h
	var v1860 int32
	_ = v1860
	var v1868 int32
	_ = v1868
	var v1870 int32
	_ = v1870
	var v1909 int32
	_ = v1909
	var v1911 int32
	_ = v1911
	var v1944 int32
	_ = v1944
	var v1945 int32
	_ = v1945
	var v1948 int32
	_ = v1948
	var v1951 int32
	_ = v1951
	var v1964 int32
	_ = v1964
	var v1993 int32
	_ = v1993
	var v1994 int32
	_ = v1994
	var v1995 int32
	_ = v1995
	var v1996 int32
	_ = v1996
	var v1999 int32
	_ = v1999
	var v2001 int32
	_ = v2001
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2007 int32
	_ = v2007
	var v2009 int32
	_ = v2009
	var v2010 int32
	_ = v2010
	var v2018 int32
	_ = v2018
	var v2028 int32
	_ = v2028
	var v2034 int32
	_ = v2034
	var v2062 int32
	_ = v2062
	var v2063 int32
	_ = v2063
	var v2064, v2064__h uint64
	_, _ = v2064, v2064__h
	var v2065 int32
	_ = v2065
	var v2067, v2067__h uint64
	_, _ = v2067, v2067__h
	var v2072 int32
	_ = v2072
	var v2075 int32
	_ = v2075
	var v2082 int32
	_ = v2082
	var v2084 int32
	_ = v2084
	var v2123 int32
	_ = v2123
	var v2125 int32
	_ = v2125
	var v2158 int32
	_ = v2158
	var v2159 int32
	_ = v2159
	var v2162 int32
	_ = v2162
	var v2165 int32
	_ = v2165
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2211 int32
	_ = v2211
	var v2212 int32
	_ = v2212
	var v2215 int32
	_ = v2215
	var v2216 int32
	_ = v2216
	var v2219 int32
	_ = v2219
	var v2220 int32
	_ = v2220
	var v2223 int32
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2227 int32
	_ = v2227
	var v2228 int32
	_ = v2228
	var v2232 int32
	_ = v2232
	var v2233 int32
	_ = v2233
	var v2236 int32
	_ = v2236
	var v2237 int32
	_ = v2237
	var v2280 int32
	_ = v2280
	var v2281 int32
	_ = v2281
	var v2285 int32
	_ = v2285
	var v2287 int32
	_ = v2287
	var v2288 int32
	_ = v2288
	var v2296 int32
	_ = v2296
	var v2306 int32
	_ = v2306
	var v2308 int32
	_ = v2308
	var v2340 int32
	_ = v2340
	var v2341 int32
	_ = v2341
	var v2342, v2342__h uint64
	_, _ = v2342, v2342__h
	var v2343 int32
	_ = v2343
	var v2345, v2345__h uint64
	_, _ = v2345, v2345__h
	var v2350 int32
	_ = v2350
	var v2353 int32
	_ = v2353
	var v2360 int32
	_ = v2360
	var v2362 int32
	_ = v2362
	var v2401 int32
	_ = v2401
	var v2403 int32
	_ = v2403
	var v2436 int32
	_ = v2436
	var v2437 int32
	_ = v2437
	var v2440 int32
	_ = v2440
	var v2443 int32
	_ = v2443
	var v2448 int32
	_ = v2448
	var v2449 int32
	_ = v2449
	var v2492 int32
	_ = v2492
	var v2493 int32
	_ = v2493
	var v2497 int32
	_ = v2497
	var v2499 int32
	_ = v2499
	var v2500 int32
	_ = v2500
	var v2508 int32
	_ = v2508
	var v2518 int32
	_ = v2518
	var v2524 int32
	_ = v2524
	var v2552 int32
	_ = v2552
	var v2553 int32
	_ = v2553
	var v2554, v2554__h uint64
	_, _ = v2554, v2554__h
	var v2555 int32
	_ = v2555
	var v2557, v2557__h uint64
	_, _ = v2557, v2557__h
	var v2562 int32
	_ = v2562
	var v2565 int32
	_ = v2565
	var v2572 int32
	_ = v2572
	var v2574 int32
	_ = v2574
	var v2613 int32
	_ = v2613
	var v2615 int32
	_ = v2615
	var v2648 int32
	_ = v2648
	var v2649 int32
	_ = v2649
	var v2652 int32
	_ = v2652
	var v2655 int32
	_ = v2655
	var v2698 int32
	_ = v2698
	var v2699 int32
	_ = v2699
	var v2700 int32
	_ = v2700
	var v2701 int32
	_ = v2701
	var v2706 int32
	_ = v2706
	var v2708 int32
	_ = v2708
	var v2710 int32
	_ = v2710
	var v2711 int32
	_ = v2711
	var v2719 int32
	_ = v2719
	var v2729 int32
	_ = v2729
	var v2733 int32
	_ = v2733
	var v2735 int32
	_ = v2735
	var v2763 int32
	_ = v2763
	var v2764, v2764__h uint64
	_, _ = v2764, v2764__h
	var v2765 int32
	_ = v2765
	var v2767, v2767__h uint64
	_, _ = v2767, v2767__h
	var v2772 int32
	_ = v2772
	var v2777 int32
	_ = v2777
	var v2784 int32
	_ = v2784
	var v2786 int32
	_ = v2786
	var v2824 int32
	_ = v2824
	var v2826 int32
	_ = v2826
	var v2859 int32
	_ = v2859
	var v2860 int32
	_ = v2860
	var v2863 int32
	_ = v2863
	var v2866 int32
	_ = v2866
	var v2908 int32
	_ = v2908
	var v2909 int32
	_ = v2909
	var v2910 int32
	_ = v2910
	var v2913 int32
	_ = v2913
	var v2914 int32
	_ = v2914
	var v2917 int32
	_ = v2917
	var v2918 int32
	_ = v2918
	var v2919 int32
	_ = v2919
	var v2922 int32
	_ = v2922
	var v2923 int32
	_ = v2923
	var v2926 int32
	_ = v2926
	var v2927 int32
	_ = v2927
	var v2928 int32
	_ = v2928
	var v2931 int32
	_ = v2931
	var v2932 int32
	_ = v2932
	var v2938 int32
	_ = v2938
	var v2939 int32
	_ = v2939
	var v2940 int32
	_ = v2940
	var v2943 int32
	_ = v2943
	var v2944 int32
	_ = v2944
	var v2956 int32
	_ = v2956
	var v2987 int32
	_ = v2987
	var v2988 int32
	_ = v2988
	var v2991 int32
	_ = v2991
	var v2993 int32
	_ = v2993
	var v2995 int32
	_ = v2995
	var v2996 int32
	_ = v2996
	var v2999 int32
	_ = v2999
	var v3005 int32
	_ = v3005
	var v3015 int32
	_ = v3015
	var v3049 int32
	_ = v3049
	var v3050 int32
	_ = v3050
	var v3051, v3051__h uint64
	_, _ = v3051, v3051__h
	var v3052 int32
	_ = v3052
	var v3054, v3054__h uint64
	_, _ = v3054, v3054__h
	var v3060 int32
	_ = v3060
	var v3068 int32
	_ = v3068
	var v3070 int32
	_ = v3070
	var v3109 int32
	_ = v3109
	var v3111 int32
	_ = v3111
	var v3144 int32
	_ = v3144
	var v3145 int32
	_ = v3145
	var v3148 int32
	_ = v3148
	var v3151 int32
	_ = v3151
	var v3156 int32
	_ = v3156
	var v3157 int32
	_ = v3157
	var v3158 int32
	_ = v3158
	var v3170 int32
	_ = v3170
	var v3201 int32
	_ = v3201
	var v3202 int32
	_ = v3202
	var v3205 int32
	_ = v3205
	var v3207 int32
	_ = v3207
	var v3209 int32
	_ = v3209
	var v3210 int32
	_ = v3210
	var v3221 int32
	_ = v3221
	var v3231 int32
	_ = v3231
	var v3237 int32
	_ = v3237
	var v3265 int32
	_ = v3265
	var v3266 int32
	_ = v3266
	var v3267, v3267__h uint64
	_, _ = v3267, v3267__h
	var v3268 int32
	_ = v3268
	var v3270, v3270__h uint64
	_, _ = v3270, v3270__h
	var v3275 int32
	_ = v3275
	var v3278 int32
	_ = v3278
	var v3285 int32
	_ = v3285
	var v3287 int32
	_ = v3287
	var v3326 int32
	_ = v3326
	var v3328 int32
	_ = v3328
	var v3361 int32
	_ = v3361
	var v3362 int32
	_ = v3362
	var v3365 int32
	_ = v3365
	var v3368 int32
	_ = v3368
	var v3379 int32
	_ = v3379
	var v3410 int32
	_ = v3410
	var v3411 int32
	_ = v3411
	var v3414 int32
	_ = v3414
	var v3416 int32
	_ = v3416
	var v3418 int32
	_ = v3418
	var v3419 int32
	_ = v3419
	var v3427 int32
	_ = v3427
	var v3436 int32
	_ = v3436
	var v3438 int32
	_ = v3438
	var v3440 int32
	_ = v3440
	var v3470 int32
	_ = v3470
	var v3471, v3471__h uint64
	_, _ = v3471, v3471__h
	var v3473, v3473__h uint64
	_, _ = v3473, v3473__h
	var v3478 int32
	_ = v3478
	var v3483 int32
	_ = v3483
	var v3490 int32
	_ = v3490
	var v3492 int32
	_ = v3492
	var v3530 int32
	_ = v3530
	var v3532 int32
	_ = v3532
	var v3565 int32
	_ = v3565
	var v3566 int32
	_ = v3566
	var v3569 int32
	_ = v3569
	var v3572 int32
	_ = v3572
	var v3614 int32
	_ = v3614
	var v3615 int32
	_ = v3615
	var v3618 int32
	_ = v3618
	var v3619 int32
	_ = v3619
	var v3622 int32
	_ = v3622
	var v3623 int32
	_ = v3623
	var v3626 int32
	_ = v3626
	var v3627 int32
	_ = v3627
	var v3630 int32
	_ = v3630
	var v3631 int32
	_ = v3631
	var v3634 int32
	_ = v3634
	var v3635 int32
	_ = v3635
	var v3639 int32
	_ = v3639
	var v3640 int32
	_ = v3640
	var v3643 int32
	_ = v3643
	var v3644 int32
	_ = v3644
	var v3687 int32
	_ = v3687
	var v3688 int32
	_ = v3688
	var v3692 int32
	_ = v3692
	var v3694 int32
	_ = v3694
	var v3695 int32
	_ = v3695
	var v3703 int32
	_ = v3703
	var v3714 int32
	_ = v3714
	var v3747 int32
	_ = v3747
	var v3748 int32
	_ = v3748
	var v3749, v3749__h uint64
	_, _ = v3749, v3749__h
	var v3750 int32
	_ = v3750
	var v3752, v3752__h uint64
	_, _ = v3752, v3752__h
	var v3758 int32
	_ = v3758
	var v3766 int32
	_ = v3766
	var v3769 int32
	_ = v3769
	var v3807 int32
	_ = v3807
	var v3810 int32
	_ = v3810
	var v3842 int32
	_ = v3842
	var v3843 int32
	_ = v3843
	var v3846 int32
	_ = v3846
	var v3849 int32
	_ = v3849
	var v3854 int32
	_ = v3854
	var v3855 int32
	_ = v3855
	var v3898 int32
	_ = v3898
	var v3899 int32
	_ = v3899
	var v3903 int32
	_ = v3903
	var v3905 int32
	_ = v3905
	var v3906 int32
	_ = v3906
	var v3914 int32
	_ = v3914
	var v3925 int32
	_ = v3925
	var v3958 int32
	_ = v3958
	var v3959 int32
	_ = v3959
	var v3960, v3960__h uint64
	_, _ = v3960, v3960__h
	var v3961 int32
	_ = v3961
	var v3963, v3963__h uint64
	_, _ = v3963, v3963__h
	var v3969 int32
	_ = v3969
	var v3977 int32
	_ = v3977
	var v3980 int32
	_ = v3980
	var v4018 int32
	_ = v4018
	var v4021 int32
	_ = v4021
	var v4053 int32
	_ = v4053
	var v4054 int32
	_ = v4054
	var v4057 int32
	_ = v4057
	var v4060 int32
	_ = v4060
	var v4108 int32
	_ = v4108
	var v4109 int32
	_ = v4109
	var v4149 int32
	_ = v4149
	var v4150 int32
	_ = v4150
	var v4183 int32
	_ = v4183
	var v4184 int32
	_ = v4184
	var v4194 int32
	_ = v4194
	var v4227 int32
	_ = v4227
	var v4228 int32
	_ = v4228
	var v4229 int32
	_ = v4229
	var v4239 int32
	_ = v4239
	var v4272 int32
	_ = v4272
	var v4273 int32
	_ = v4273
	var v4282 int32
	_ = v4282
	var v4316 int32
	_ = v4316
	var v4317 int32
	_ = v4317
	var v4318 int32
	_ = v4318
	var v4327 int32
	_ = v4327
	var v4362 int32
	_ = v4362
	var v4363 int32
	_ = v4363
	var v4366 int32
	_ = v4366
	var v4368 int32
	_ = v4368
	var v4370 int32
	_ = v4370
	var v4371 int32
	_ = v4371
	var v4379 int32
	_ = v4379
	var v4390 int32
	_ = v4390
	var v4393 int32
	_ = v4393
	var v4394 int32
	_ = v4394
	var v4422 int32
	_ = v4422
	var v4423, v4423__h uint64
	_, _ = v4423, v4423__h
	var v4425, v4425__h uint64
	_, _ = v4425, v4425__h
	var v4430 int32
	_ = v4430
	var v4435 int32
	_ = v4435
	var v4438 int32
	_ = v4438
	var v4442 int32
	_ = v4442
	var v4478 int32
	_ = v4478
	var v4482 int32
	_ = v4482
	var v4517 int32
	_ = v4517
	var v4518 int32
	_ = v4518
	var v4521 int32
	_ = v4521
	var v4524 int32
	_ = v4524
	var v4566 int32
	_ = v4566
	var v4567 int32
	_ = v4567
	var v4578 int32
	_ = v4578
	var v4579 int32
	_ = v4579
	var v4612 int32
	_ = v4612
	var v4613 int32
	_ = v4613
	var v4620 int32
	_ = v4620
	var v4624 int32
	_ = v4624
	var v4631 int32
	_ = v4631
	var v4645 int32
	_ = v4645
	var v4673 int32
	_ = v4673
	var v4674 int32
	_ = v4674
	var v4675 int32
	_ = v4675
	var v4677 int32
	_ = v4677
	var v4678 int32
	_ = v4678
	var v4679 int32
	_ = v4679
	var v4688 int32
	_ = v4688
	var v4694 int32
	_ = v4694
	var v4698 int32
	_ = v4698
	var v4699 int32
	_ = v4699
	var v4700 int32
	_ = v4700
	var v4701 int32
	_ = v4701
	var v4707 int32
	_ = v4707
	var v4709 int32
	_ = v4709
	var v4742 int32
	_ = v4742
	v41 = m.G0
	v43 = v41 - int32(256)
	m.G0 = v43
	if base.Ui32(int32(2)) <= base.Ui32(l1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v49 = int32(0)
	v54 = int32(1)
	v68 = v43 - (l2+int32(15))&int32(-16)
	m.G0 = v68
	v72 = l0
	v74 = l2
	v75 = l3
	v76 = l4
	v85 = l0 + l2*(l1-v54)
	v91 = base.B2i32(l0&int32(3) == v49) & base.B2i32(l2 == int32(4))
	v95 = v43 | int32(8)
	v96 = v49 - l2
	v97 = v68
	v98 = v43
	v104 = l2 + v54
	v106 = l2 << (uint(v54) % 32)
	goto L4
L2:
	;
	v4742 = v43
	goto L3
L3:
	;
	m.G0 = v4742 + int32(256)
	return
L4:
	;
	v113 = base.I32_div_u_s(v85-v72, v74)
	v115 = v113 + int32(1)
	if base.Ui32(v115) <= base.Ui32(int32(9)) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v4742 = v4701
	goto L3
L6:
	;
	if base.Ui32(v4701) < base.Ui32(v4698) {
		v72 = v4675
		v74 = v4677
		v75 = v4678
		v76 = v4679
		v85 = v4688
		v91 = v4694
		v95 = v4698
		v96 = v4699
		v97 = v4700
		v98 = v4701
		v104 = v4707
		v106 = v4709
		goto L4
	} else {
		goto L451
	}
L7:
	;
	v4673 = v95 - int32(8)
	v4674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4673)), 0, 4)))
	v4675 = v4674
	v4677 = v74
	v4678 = v75
	v4679 = v76
	v4688 = v4645
	v4694 = v91
	v4698 = v4673
	v4699 = v96
	v4700 = v97
	v4701 = v98
	v4707 = v104
	v4709 = v106
	goto L6
L8:
	;
	v118 = v72 + v74
	if base.Ui32(v118) <= base.Ui32(v85) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v581 = int32(base.Ui32(v115) >> (uint(int32(1)) % 32))
	v582 = v581 * v74
	v583 = v72 + v582
	if base.Ui32(int32(41)) <= base.Ui32(v115) {
		goto L57
	} else {
		goto L58
	}
L11:
	;
	v121 = v72 + v104
	v124 = v72 + v106
	v139 = v118
	v142 = v72
	v152 = v96 - v72
	v153 = v121
	v154 = int32(0)
	v155 = v124
	goto L14
L12:
	;
	goto L13
L13:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(4))), 0, 4)))
	v4645 = v579
	goto L7
L14:
	;
	if base.Ui32(v139) <= base.Ui32(v72) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v535 = v74 + v139
	if base.Ui32(v535) <= base.Ui32(v85) {
		v139 = v535
		v142 = v74 + v142
		v152 = v152 - v74
		v153 = v74 + v153
		v154 = v154 + int32(1)
		v155 = v74 + v155
		goto L14
	} else {
		goto L49
	}
L17:
	;
	if v91 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v168 = v74 * v154
	v183 = v142
	v185 = v139
	v189 = v155
	v192 = v153
	v194 = int32(0)
	v195 = v152
	goto L21
L19:
	;
	goto L20
L20:
	;
	v437 = int32(0)
	goto L44
L21:
	;
	v214 = v185 + v96
	v215 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v214, v185)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L16
L23:
	;
	return
L24:
	;
	if v215 <= int32(0) {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v219 = v74 * v194
	v220 = v168 + v121 - v219
	v221 = v124 + v168 - v219
	if base.Ui32(v221) < base.Ui32(v220) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	if base.Ui32(v72) < base.Ui32(v214) {
		v183 = v183 + v96
		v185 = v214
		v189 = v189 - v74
		v192 = v192 - v74
		v194 = v194 + int32(1)
		v195 = v74 + v195
		goto L21
	} else {
		goto L43
	}
L27:
	;
	v340 = v299
	v344 = v303
	goto L40
L28:
	;
	v223 = v220
	goto L30
L29:
	;
	v223 = v221
	goto L30
L30:
	;
	v225 = v223 + (v219 + (v96 - (v72 + v168)))
	if base.Ui32(v225) < base.Ui32(int32(16)) {
		v299 = v214
		v303 = v185
		goto L27
	} else {
		goto L31
	}
L31:
	;
	if base.B2i32(base.Ui32(v72+(v168-v219)) < base.Ui32(v223))&base.B2i32(base.Ui32(v185) < base.Ui32(v223+v96)) != 0 {
		v299 = v214
		v303 = v185
		goto L27
	} else {
		goto L32
	}
L32:
	;
	if base.Ui32(v189) < base.Ui32(v192) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v235 = v192
	goto L35
L34:
	;
	v235 = v189
	goto L35
L35:
	;
	v237 = int32(-16)
	v240 = v225 & v237
	v251 = int32(0)
	goto L36
L36:
	;
	v284 = v251 + v185
	v285 = int32(0)
	base.Simd_p_fx7(m, v284, v251, v183)
	v295 = v251 + int32(16)
	if (v235+v195)&v237 != v295 {
		v251 = v295
		goto L36
	} else {
		goto L38
	}
L37:
	;
	if v225 == v240 {
		goto L26
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v299 = v214 + v240
	v303 = v185 + v240
	goto L27
L40:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))) = uint8(v380)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v379)
	v383 = int32(1)
	v386 = v344 + v383
	if base.Ui32(v386) < base.Ui32(v74+v185) {
		v340 = v340 + v383
		v344 = v386
		goto L40
	} else {
		goto L42
	}
L41:
	;
	goto L26
L42:
	;
	goto L41
L43:
	;
	goto L22
L44:
	;
	v476 = v437 + v142
	v477 = v437 + v139
	v478 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v476, v477)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L23
	} else {
		goto L46
	}
L45:
	;
	goto L16
L46:
	;
	if v478 <= int32(0) {
		goto L16
	} else {
		goto L47
	}
L47:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v483
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4))) = v482
	v486 = v437 - v74
	if base.Ui32(v72) < base.Ui32(v139+v486) {
		v437 = v486
		goto L44
	} else {
		goto L48
	}
L48:
	;
	goto L45
L49:
	;
	goto L15
L50:
	;
	if v74 != 0 {
		goto L395
	} else {
		goto L396
	}
L51:
	;
	v1993 = v583 + v588
	v1994 = v583 - v588
	v1995 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v1993, v1994)
	mBase = m.M
	v1996 = m.ExcPending
	if v1996 != 0 {
		goto L23
	} else {
		goto L196
	}
L52:
	;
	v1787 = v72 + v588
	v1788 = int32(1)
	v1791 = v72 + v74*(v587+v1788)
	v1793 = v1758 + v1788
	if base.Ui32(v1793) < base.Ui32(v1791) {
		goto L176
	} else {
		goto L177
	}
L53:
	;
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1742)), 0, 4)))
	v1744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1742)), 0, 4))) = v1744
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v1743
	v1964 = v1742
	goto L51
L54:
	;
	if v91 == int32(0) {
		v1758 = v822
		goto L52
	} else {
		goto L174
	}
L55:
	;
	v1695 = v1654
	v1697 = v1656
	goto L171
L56:
	;
	v1654 = v591
	v1656 = v854
	goto L55
L57:
	;
	v587 = int32(base.Ui32(v115) >> (uint(int32(3)) % 32))
	v588 = v587 * v74
	v590 = v588 << (uint(int32(1)) % 32)
	v591 = v72 + v590
	v592 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v591, v72)
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L23
	} else {
		goto L63
	}
L58:
	;
	goto L59
L59:
	;
	v962 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v85, v72)
	mBase = m.M
	v963 = m.ExcPending
	if v963 != 0 {
		goto L23
	} else {
		goto L112
	}
L60:
	;
	v883 = v72 + v588
	v884 = int32(1)
	v887 = v74*(v587+v884) + v72
	v889 = v854 + v884
	if base.Ui32(v889) < base.Ui32(v887) {
		goto L97
	} else {
		goto L98
	}
L61:
	;
	v839 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v591, v804)
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		goto L23
	} else {
		goto L95
	}
L62:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 0, 4)))
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 0, 4))) = v836
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4))) = v835
	v1964 = v834
	goto L51
L63:
	;
	if v592 < int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	if v91 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L66
L66:
	;
	v822 = v72 + v588
	v823 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v822, v72)
	mBase = m.M
	v824 = m.ExcPending
	if v824 != 0 {
		goto L23
	} else {
		goto L90
	}
L67:
	;
	v598 = int32(1)
	v599 = v591 + v598
	v605 = v72 + v74*(v587<<(uint(v598)%32)|v598)
	if base.Ui32(v605) < base.Ui32(v599) {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	goto L69
L69:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4)))
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4))) = v810
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v809
	v813 = v72 + v588
	v814 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v813, v72)
	mBase = m.M
	v815 = m.ExcPending
	if v815 != 0 {
		goto L23
	} else {
		goto L86
	}
L70:
	;
	v804 = v72 + v588
	v805 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v804, v72)
	mBase = m.M
	v806 = m.ExcPending
	if v806 != 0 {
		goto L23
	} else {
		goto L84
	}
L71:
	;
	v720 = v679
	v722 = v681
	goto L81
L72:
	;
	v607 = v599
	goto L74
L73:
	;
	v607 = v605
	goto L74
L74:
	;
	v608 = v607 - v591
	if base.Ui32(v608) < base.Ui32(int32(16)) {
		v679 = v72
		v681 = v591
		goto L71
	} else {
		goto L75
	}
L75:
	;
	if base.B2i32(base.Ui32(v72) < base.Ui32(v607))&base.B2i32(base.Ui32(v591) < base.Ui32(v607-v590)) != 0 {
		v679 = v72
		v681 = v591
		goto L71
	} else {
		goto L76
	}
L76:
	;
	v616 = v608 & int32(-16)
	v626 = int32(0)
	goto L77
L77:
	;
	v660 = v626 + v591
	v661 = int32(0)
	base.Simd_p_fx7(m, v660, v72, v626)
	v671 = v626 + int32(16)
	if v616 != v671 {
		v626 = v671
		goto L77
	} else {
		goto L79
	}
L78:
	;
	if v616 == v608 {
		goto L70
	} else {
		goto L80
	}
L79:
	;
	goto L78
L80:
	;
	v679 = v72 + v616
	v681 = v591 + v616
	goto L71
L81:
	;
	v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 1))))
	v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 1))) = uint8(v756)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 1))) = uint8(v755)
	v759 = int32(1)
	v762 = v722 + v759
	if base.Ui32(v762) < base.Ui32(v74+v591) {
		v720 = v720 + v759
		v722 = v762
		goto L81
	} else {
		goto L83
	}
L82:
	;
	goto L70
L83:
	;
	goto L82
L84:
	;
	if int32(0) <= v805 {
		goto L61
	} else {
		goto L85
	}
L85:
	;
	v1758 = v804
	goto L52
L86:
	;
	if v814 < int32(0) {
		v1742 = v813
		goto L53
	} else {
		goto L87
	}
L87:
	;
	v818 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v591, v813)
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L23
	} else {
		goto L88
	}
L88:
	;
	if v818 < int32(0) {
		v834 = v813
		goto L62
	} else {
		goto L89
	}
L89:
	;
	v1964 = v813
	goto L51
L90:
	;
	if v823 < int32(0) {
		goto L54
	} else {
		goto L91
	}
L91:
	;
	v827 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v591, v822)
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L23
	} else {
		goto L92
	}
L92:
	;
	if int32(0) <= v827 {
		v1964 = v822
		goto L51
	} else {
		goto L93
	}
L93:
	;
	if v91 == int32(0) {
		v854 = v822
		goto L60
	} else {
		goto L94
	}
L94:
	;
	v834 = v822
	goto L62
L95:
	;
	if int32(0) <= v839 {
		v1964 = v804
		goto L51
	} else {
		goto L96
	}
L96:
	;
	v854 = v804
	goto L60
L97:
	;
	v891 = v887
	goto L99
L98:
	;
	v891 = v889
	goto L99
L99:
	;
	v892 = v891 - v854
	if base.Ui32(v892) < base.Ui32(int32(16)) {
		goto L56
	} else {
		goto L100
	}
L100:
	;
	if base.B2i32(base.Ui32(v591) < base.Ui32(v883+v892))&base.B2i32(base.Ui32(v854) < base.Ui32(v72+(v891+v590-v854))) != 0 {
		goto L56
	} else {
		goto L101
	}
L101:
	;
	v903 = v892 & int32(-16)
	v913 = int32(0)
	v919 = v903
	goto L102
L102:
	;
	v947 = v913 + v883
	v948 = int32(0)
	base.Simd_p_fx7(m, v947, v913, v591)
	v957 = int32(16)
	v960 = v919 - v957
	if v960 != 0 {
		v913 = v913 + v957
		v919 = v960
		goto L102
	} else {
		goto L104
	}
L103:
	;
	if v892 == v903 {
		v1964 = v854
		goto L51
	} else {
		goto L105
	}
L104:
	;
	goto L103
L105:
	;
	v1654 = v591 + v903
	v1656 = v883 + v903
	goto L55
L106:
	;
	v4108 = v85 + v96
	v4109 = v72 + v74
	goto L50
L107:
	;
	v1603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	v1604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4))) = v1604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 0, 4))) = v1603
	goto L106
L108:
	;
	v1438 = int32(1)
	v1439 = v583 + v1438
	v1443 = v72 + v74*(v581+v1438)
	if base.Ui32(v1443) < base.Ui32(v1439) {
		goto L159
	} else {
		goto L160
	}
L109:
	;
	if v91 != 0 {
		v1602 = v72
		goto L107
	} else {
		goto L157
	}
L110:
	;
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v1387
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v1386
	v1390 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v583, v72)
	mBase = m.M
	v1391 = m.ExcPending
	if v1391 != 0 {
		goto L23
	} else {
		goto L153
	}
L111:
	;
	v1222 = int32(1)
	v1223 = v583 + v1222
	v1227 = v74*(v581+v1222) + v72
	if base.Ui32(v1227) < base.Ui32(v1223) {
		goto L141
	} else {
		goto L142
	}
L112:
	;
	if v962 < int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	if v91 != 0 {
		goto L110
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v1174 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v583, v72)
	mBase = m.M
	v1175 = m.ExcPending
	if v1175 != 0 {
		goto L23
	} else {
		goto L135
	}
L116:
	;
	v966 = v85 + v74
	v968 = v85 + int32(1)
	if base.Ui32(v968) < base.Ui32(v966) {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	v1166 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v583, v72)
	mBase = m.M
	v1167 = m.ExcPending
	if v1167 != 0 {
		goto L23
	} else {
		goto L131
	}
L118:
	;
	v1082 = v1042
	v1084 = v1044
	goto L128
L119:
	;
	v970 = v966
	goto L121
L120:
	;
	v970 = v968
	goto L121
L121:
	;
	v971 = v970 - v85
	if base.Ui32(v971) < base.Ui32(int32(16)) {
		v1042 = v85
		v1044 = v72
		goto L118
	} else {
		goto L122
	}
L122:
	;
	if base.B2i32(base.Ui32(v85) < base.Ui32(v72+v971))&base.B2i32(base.Ui32(v72) < base.Ui32(v970)) != 0 {
		v1042 = v85
		v1044 = v72
		goto L118
	} else {
		goto L123
	}
L123:
	;
	v979 = v971 & int32(-16)
	v988 = v85
	v990 = v72
	v991 = v979
	goto L124
L124:
	;
	v1022 = int32(0)
	base.Simd_p_fx8(m, v988, v990)
	v1030 = int32(16)
	v1035 = v991 - v1030
	if v1035 != 0 {
		v988 = v988 + v1030
		v990 = v990 + v1030
		v991 = v1035
		goto L124
	} else {
		goto L126
	}
L125:
	;
	if v971 == v979 {
		goto L117
	} else {
		goto L127
	}
L126:
	;
	goto L125
L127:
	;
	v1042 = v85 + v979
	v1044 = v72 + v979
	goto L118
L128:
	;
	v1117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 0, 1))))
	v1118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 0, 1))) = uint8(v1118)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 1))) = uint8(v1117)
	v1121 = int32(1)
	v1124 = v1082 + v1121
	if base.Ui32(v1124) < base.Ui32(v966) {
		v1082 = v1124
		v1084 = v1084 + v1121
		goto L128
	} else {
		goto L130
	}
L129:
	;
	goto L117
L130:
	;
	goto L129
L131:
	;
	if v1166 < int32(0) {
		goto L108
	} else {
		goto L132
	}
L132:
	;
	v1170 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v85, v583)
	mBase = m.M
	v1171 = m.ExcPending
	if v1171 != 0 {
		goto L23
	} else {
		goto L133
	}
L133:
	;
	if v1170 < int32(0) {
		goto L111
	} else {
		goto L134
	}
L134:
	;
	goto L106
L135:
	;
	if v1174 < int32(0) {
		goto L109
	} else {
		goto L136
	}
L136:
	;
	v1178 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v85, v583)
	mBase = m.M
	v1179 = m.ExcPending
	if v1179 != 0 {
		goto L23
	} else {
		goto L137
	}
L137:
	;
	if int32(0) <= v1178 {
		goto L106
	} else {
		goto L138
	}
L138:
	;
	if v91 != 0 {
		v1602 = v85
		goto L107
	} else {
		goto L139
	}
L139:
	;
	goto L111
L140:
	;
	v1342 = v1301
	v1344 = v1303
	goto L150
L141:
	;
	v1229 = v1223
	goto L143
L142:
	;
	v1229 = v1227
	goto L143
L143:
	;
	v1230 = v1229 - v583
	if base.Ui32(v1230) < base.Ui32(int32(16)) {
		v1301 = v583
		v1303 = v85
		goto L140
	} else {
		goto L144
	}
L144:
	;
	if base.B2i32(base.Ui32(v583) < base.Ui32(v85+v1230))&base.B2i32(base.Ui32(v85) < base.Ui32(v1229)) != 0 {
		v1301 = v583
		v1303 = v85
		goto L140
	} else {
		goto L145
	}
L145:
	;
	v1238 = v1230 & int32(-16)
	v1248 = int32(0)
	goto L146
L146:
	;
	v1282 = v583 + v1248
	v1283 = int32(0)
	base.Simd_p_fx7(m, v1282, v1248, v85)
	v1293 = v1248 + int32(16)
	if v1238 != v1293 {
		v1248 = v1293
		goto L146
	} else {
		goto L148
	}
L147:
	;
	if v1238 == v1230 {
		goto L106
	} else {
		goto L149
	}
L148:
	;
	goto L147
L149:
	;
	v1301 = v583 + v1238
	v1303 = v85 + v1238
	goto L140
L150:
	;
	v1377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 0, 1))))
	v1378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 0, 1))) = uint8(v1378)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 0, 1))) = uint8(v1377)
	v1381 = int32(1)
	v1384 = v1342 + v1381
	if base.Ui32(v1384) < base.Ui32(v583+v74) {
		v1342 = v1384
		v1344 = v1344 + v1381
		goto L150
	} else {
		goto L152
	}
L151:
	;
	goto L106
L152:
	;
	goto L151
L153:
	;
	if v1390 < int32(0) {
		v1602 = v72
		goto L107
	} else {
		goto L154
	}
L154:
	;
	v1394 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v85, v583)
	mBase = m.M
	v1395 = m.ExcPending
	if v1395 != 0 {
		goto L23
	} else {
		goto L155
	}
L155:
	;
	if v1394 < int32(0) {
		v1602 = v85
		goto L107
	} else {
		goto L156
	}
L156:
	;
	goto L106
L157:
	;
	goto L108
L158:
	;
	v1558 = v1517
	v1560 = v1519
	goto L168
L159:
	;
	v1445 = v1439
	goto L161
L160:
	;
	v1445 = v1443
	goto L161
L161:
	;
	v1446 = v1445 - v583
	if base.Ui32(v1446) < base.Ui32(int32(16)) {
		v1517 = v583
		v1519 = v72
		goto L158
	} else {
		goto L162
	}
L162:
	;
	if base.B2i32(base.Ui32(v583) < base.Ui32(v1445-v582))&base.B2i32(base.Ui32(v72) < base.Ui32(v1445)) != 0 {
		v1517 = v583
		v1519 = v72
		goto L158
	} else {
		goto L163
	}
L163:
	;
	v1454 = v1446 & int32(-16)
	v1464 = int32(0)
	goto L164
L164:
	;
	v1498 = v583 + v1464
	v1499 = int32(0)
	base.Simd_p_fx7(m, v1498, v72, v1464)
	v1509 = v1464 + int32(16)
	if v1454 != v1509 {
		v1464 = v1509
		goto L164
	} else {
		goto L166
	}
L165:
	;
	if v1454 == v1446 {
		goto L106
	} else {
		goto L167
	}
L166:
	;
	goto L165
L167:
	;
	v1517 = v583 + v1454
	v1519 = v72 + v1454
	goto L158
L168:
	;
	v1593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 0, 1))))
	v1594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1560)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 0, 1))) = uint8(v1594)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1560)), 0, 1))) = uint8(v1593)
	v1597 = int32(1)
	v1600 = v1558 + v1597
	if base.Ui32(v1600) < base.Ui32(v583+v74) {
		v1558 = v1600
		v1560 = v1560 + v1597
		goto L168
	} else {
		goto L170
	}
L169:
	;
	goto L106
L170:
	;
	goto L169
L171:
	;
	v1730 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 0, 1))))
	v1731 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1695)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 0, 1))) = uint8(v1731)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1695)), 0, 1))) = uint8(v1730)
	v1734 = int32(1)
	v1737 = v1697 + v1734
	if base.Ui32(v1737) < base.Ui32(v74+v883) {
		v1695 = v1695 + v1734
		v1697 = v1737
		goto L171
	} else {
		goto L173
	}
L172:
	;
	v1964 = v854
	goto L51
L173:
	;
	goto L172
L174:
	;
	v1742 = v822
	goto L53
L175:
	;
	v1909 = v1868
	v1911 = v1870
	goto L185
L176:
	;
	v1795 = v1791
	goto L178
L177:
	;
	v1795 = v1793
	goto L178
L178:
	;
	v1796 = v1795 - v1758
	if base.Ui32(v1796) < base.Ui32(int32(16)) {
		v1868 = v72
		v1870 = v1758
		goto L175
	} else {
		goto L179
	}
L179:
	;
	v1799 = v72 + v1796
	if base.B2i32(base.Ui32(v1758) < base.Ui32(v1799))&base.B2i32(base.Ui32(v72) < base.Ui32(v1799+v588)) != 0 {
		v1868 = v72
		v1870 = v1758
		goto L175
	} else {
		goto L180
	}
L180:
	;
	v1805 = v1796 & int32(-16)
	v1815 = int32(0)
	goto L181
L181:
	;
	v1849 = v1815 + v1787
	v1850 = int32(0)
	base.Simd_p_fx7(m, v1849, v72, v1815)
	v1860 = v1815 + int32(16)
	if v1805 != v1860 {
		v1815 = v1860
		goto L181
	} else {
		goto L183
	}
L182:
	;
	if v1805 == v1796 {
		v1964 = v1758
		goto L51
	} else {
		goto L184
	}
L183:
	;
	goto L182
L184:
	;
	v1868 = v72 + v1805
	v1870 = v1787 + v1805
	goto L175
L185:
	;
	v1944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1911)), 0, 1))))
	v1945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1909)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1911)), 0, 1))) = uint8(v1945)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1909)), 0, 1))) = uint8(v1944)
	v1948 = int32(1)
	v1951 = v1911 + v1948
	if base.Ui32(v1951) < base.Ui32(v74+v1787) {
		v1909 = v1909 + v1948
		v1911 = v1951
		goto L185
	} else {
		goto L187
	}
L186:
	;
	v1964 = v1758
	goto L51
L187:
	;
	goto L186
L188:
	;
	v2698 = int32(0) - v588
	v2699 = v85 - v590
	v2700 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v85, v2699)
	mBase = m.M
	v2701 = m.ExcPending
	if v2701 != 0 {
		goto L23
	} else {
		goto L264
	}
L189:
	;
	v2492 = int32(1)
	v2493 = v583 + v2492
	v2497 = v74*(v581+v2492) + v72
	if base.Ui32(v2497) < base.Ui32(v2493) {
		goto L245
	} else {
		goto L246
	}
L190:
	;
	v2448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	v2449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1994)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4))) = v2449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1994)), 0, 4))) = v2448
	goto L188
L191:
	;
	if v91 == int32(0) {
		goto L189
	} else {
		goto L242
	}
L192:
	;
	v2280 = int32(1)
	v2281 = v583 + v2280
	v2285 = v74*(v581+v2280) + v72
	if base.Ui32(v2285) < base.Ui32(v2281) {
		goto L230
	} else {
		goto L231
	}
L193:
	;
	v2236 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v1993, v583)
	mBase = m.M
	v2237 = m.ExcPending
	if v2237 != 0 {
		goto L23
	} else {
		goto L226
	}
L194:
	;
	v2232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	v2233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4))) = v2233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 0, 4))) = v2232
	goto L188
L195:
	;
	v2219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 0, 4)))
	v2220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1994)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 0, 4))) = v2220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1994)), 0, 4))) = v2219
	v2223 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v583, v1994)
	mBase = m.M
	v2224 = m.ExcPending
	if v2224 != 0 {
		goto L23
	} else {
		goto L222
	}
L196:
	;
	if v1995 < int32(0) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	if v91 != 0 {
		goto L195
	} else {
		goto L200
	}
L198:
	;
	goto L199
L199:
	;
	v2211 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v583, v1994)
	mBase = m.M
	v2212 = m.ExcPending
	if v2212 != 0 {
		goto L23
	} else {
		goto L217
	}
L200:
	;
	v1999 = v581 + v587
	v2001 = v74*v1999 + v72
	v2002 = int32(1)
	v2003 = v2001 + v2002
	v2007 = v74*(v1999+v2002) + v72
	if base.Ui32(v2007) < base.Ui32(v2003) {
		goto L203
	} else {
		goto L204
	}
L201:
	;
	v2207 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v583, v1994)
	mBase = m.M
	v2208 = m.ExcPending
	if v2208 != 0 {
		goto L23
	} else {
		goto L215
	}
L202:
	;
	v2123 = v2082
	v2125 = v2084
	goto L212
L203:
	;
	v2009 = v2003
	goto L205
L204:
	;
	v2009 = v2007
	goto L205
L205:
	;
	v2010 = v2009 - v2001
	if base.Ui32(v2010) < base.Ui32(int32(16)) {
		v2082 = v1994
		v2084 = v1993
		goto L202
	} else {
		goto L206
	}
L206:
	;
	if base.B2i32(base.Ui32(v1994) < base.Ui32(v2009))&base.B2i32(base.Ui32(v1993) < base.Ui32(v2009-v590)) != 0 {
		v2082 = v1994
		v2084 = v1993
		goto L202
	} else {
		goto L207
	}
L207:
	;
	v2018 = v2010 & int32(-16)
	v2028 = int32(0)
	v2034 = v2018
	goto L208
L208:
	;
	v2062 = v2028 + v1993
	v2063 = int32(0)
	base.Simd_p_fx7(m, v2062, v2028, v1994)
	v2072 = int32(16)
	v2075 = v2034 - v2072
	if v2075 != 0 {
		v2028 = v2028 + v2072
		v2034 = v2075
		goto L208
	} else {
		goto L210
	}
L209:
	;
	if v2010 == v2018 {
		goto L201
	} else {
		goto L211
	}
L210:
	;
	goto L209
L211:
	;
	v2082 = v1994 + v2018
	v2084 = v1993 + v2018
	goto L202
L212:
	;
	v2158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2125)), 0, 1))))
	v2159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2123)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2125)), 0, 1))) = uint8(v2159)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2123)), 0, 1))) = uint8(v2158)
	v2162 = int32(1)
	v2165 = v2125 + v2162
	if base.Ui32(v2165) < base.Ui32(v74+v1993) {
		v2123 = v2123 + v2162
		v2125 = v2165
		goto L212
	} else {
		goto L214
	}
L213:
	;
	goto L201
L214:
	;
	goto L213
L215:
	;
	if int32(0) <= v2207 {
		goto L193
	} else {
		goto L216
	}
L216:
	;
	goto L189
L217:
	;
	if v2211 < int32(0) {
		goto L191
	} else {
		goto L218
	}
L218:
	;
	v2215 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v1993, v583)
	mBase = m.M
	v2216 = m.ExcPending
	if v2216 != 0 {
		goto L23
	} else {
		goto L219
	}
L219:
	;
	if int32(0) <= v2215 {
		goto L188
	} else {
		goto L220
	}
L220:
	;
	if v91 != 0 {
		goto L194
	} else {
		goto L221
	}
L221:
	;
	goto L192
L222:
	;
	if v2223 < int32(0) {
		goto L190
	} else {
		goto L223
	}
L223:
	;
	v2227 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v1993, v583)
	mBase = m.M
	v2228 = m.ExcPending
	if v2228 != 0 {
		goto L23
	} else {
		goto L224
	}
L224:
	;
	if int32(0) <= v2227 {
		goto L188
	} else {
		goto L225
	}
L225:
	;
	goto L194
L226:
	;
	if int32(0) <= v2236 {
		goto L188
	} else {
		goto L227
	}
L227:
	;
	goto L192
L228:
	;
	v2401 = v2360
	v2403 = v2362
	goto L239
L229:
	;
	v2360 = v1993
	v2362 = v583
	goto L228
L230:
	;
	v2287 = v2281
	goto L232
L231:
	;
	v2287 = v2285
	goto L232
L232:
	;
	v2288 = v2287 - v583
	if base.Ui32(v2288) < base.Ui32(int32(16)) {
		goto L229
	} else {
		goto L233
	}
L233:
	;
	if base.B2i32(base.Ui32(v583) < base.Ui32(v2287+v588))&base.B2i32(base.Ui32(v1993) < base.Ui32(v2287)) != 0 {
		goto L229
	} else {
		goto L234
	}
L234:
	;
	v2296 = v2288 & int32(-16)
	v2306 = int32(0)
	v2308 = v2296
	goto L235
L235:
	;
	v2340 = v583 + v2306
	v2341 = int32(0)
	base.Simd_p_fx7(m, v2340, v2306, v1993)
	v2350 = int32(16)
	v2353 = v2308 - v2350
	if v2353 != 0 {
		v2306 = v2306 + v2350
		v2308 = v2353
		goto L235
	} else {
		goto L237
	}
L236:
	;
	if v2288 == v2296 {
		goto L188
	} else {
		goto L238
	}
L237:
	;
	goto L236
L238:
	;
	v2360 = v1993 + v2296
	v2362 = v583 + v2296
	goto L228
L239:
	;
	v2436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2403)), 0, 1))))
	v2437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2401)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2403)), 0, 1))) = uint8(v2437)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2401)), 0, 1))) = uint8(v2436)
	v2440 = int32(1)
	v2443 = v2403 + v2440
	if base.Ui32(v2443) < base.Ui32(v583+v74) {
		v2401 = v2401 + v2440
		v2403 = v2443
		goto L239
	} else {
		goto L241
	}
L240:
	;
	goto L188
L241:
	;
	goto L240
L242:
	;
	goto L190
L243:
	;
	v2613 = v2572
	v2615 = v2574
	goto L254
L244:
	;
	v2572 = v1994
	v2574 = v583
	goto L243
L245:
	;
	v2499 = v2493
	goto L247
L246:
	;
	v2499 = v2497
	goto L247
L247:
	;
	v2500 = v2499 - v583
	if base.Ui32(v2500) < base.Ui32(int32(16)) {
		goto L244
	} else {
		goto L248
	}
L248:
	;
	if base.B2i32(base.Ui32(v583) < base.Ui32(v2499-v588))&base.B2i32(base.Ui32(v1994) < base.Ui32(v2499)) != 0 {
		goto L244
	} else {
		goto L249
	}
L249:
	;
	v2508 = v2500 & int32(-16)
	v2518 = int32(0)
	v2524 = v2508
	goto L250
L250:
	;
	v2552 = v583 + v2518
	v2553 = int32(0)
	base.Simd_p_fx7(m, v2552, v2518, v1994)
	v2562 = int32(16)
	v2565 = v2524 - v2562
	if v2565 != 0 {
		v2518 = v2518 + v2562
		v2524 = v2565
		goto L250
	} else {
		goto L252
	}
L251:
	;
	if v2500 == v2508 {
		goto L188
	} else {
		goto L253
	}
L252:
	;
	goto L251
L253:
	;
	v2572 = v1994 + v2508
	v2574 = v583 + v2508
	goto L243
L254:
	;
	v2648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2615)), 0, 1))))
	v2649 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2613)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2615)), 0, 1))) = uint8(v2649)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2613)), 0, 1))) = uint8(v2648)
	v2652 = int32(1)
	v2655 = v2615 + v2652
	if base.Ui32(v2655) < base.Ui32(v583+v74) {
		v2613 = v2613 + v2652
		v2615 = v2655
		goto L254
	} else {
		goto L256
	}
L255:
	;
	goto L188
L256:
	;
	goto L255
L257:
	;
	v3410 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v3379, v1964)
	mBase = m.M
	v3411 = m.ExcPending
	if v3411 != 0 {
		goto L23
	} else {
		goto L334
	}
L258:
	;
	v3201 = v85 + v2698
	v3202 = int32(1)
	v3205 = v74*(v3202-v587) + v85
	v3207 = v3170 + v3202
	if base.Ui32(v3207) < base.Ui32(v3205) {
		goto L314
	} else {
		goto L315
	}
L259:
	;
	v3157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3156)), 0, 4)))
	v3158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2699)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3156)), 0, 4))) = v3158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2699)), 0, 4))) = v3157
	v3379 = v3156
	goto L257
L260:
	;
	if v91 == int32(0) {
		v3170 = v2926
		goto L258
	} else {
		goto L311
	}
L261:
	;
	v2987 = v85 + v2698
	v2988 = int32(1)
	v2991 = v85 + v74*(v2988-v587)
	v2993 = v2956 + v2988
	if base.Ui32(v2993) < base.Ui32(v2991) {
		goto L299
	} else {
		goto L300
	}
L262:
	;
	v2943 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v85, v2908)
	mBase = m.M
	v2944 = m.ExcPending
	if v2944 != 0 {
		goto L23
	} else {
		goto L296
	}
L263:
	;
	v2939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2938)), 0, 4)))
	v2940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2938)), 0, 4))) = v2940
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v2939
	v3379 = v2938
	goto L257
L264:
	;
	if v2700 < int32(0) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	if v91 == int32(0) {
		goto L268
	} else {
		goto L269
	}
L266:
	;
	goto L267
L267:
	;
	v2926 = v85 + v2698
	v2927 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v2926, v2699)
	mBase = m.M
	v2928 = m.ExcPending
	if v2928 != 0 {
		goto L23
	} else {
		goto L291
	}
L268:
	;
	v2706 = v85 + v74
	v2708 = v85 + int32(1)
	if base.Ui32(v2708) < base.Ui32(v2706) {
		goto L273
	} else {
		goto L274
	}
L269:
	;
	goto L270
L270:
	;
	v2913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v2914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2699)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v2914
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2699)), 0, 4))) = v2913
	v2917 = v85 + v2698
	v2918 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v2917, v2699)
	mBase = m.M
	v2919 = m.ExcPending
	if v2919 != 0 {
		goto L23
	} else {
		goto L287
	}
L271:
	;
	v2908 = v85 + v2698
	v2909 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v2908, v2699)
	mBase = m.M
	v2910 = m.ExcPending
	if v2910 != 0 {
		goto L23
	} else {
		goto L285
	}
L272:
	;
	v2824 = v2784
	v2826 = v2786
	goto L282
L273:
	;
	v2710 = v2706
	goto L275
L274:
	;
	v2710 = v2708
	goto L275
L275:
	;
	v2711 = v2710 - v85
	if base.Ui32(v2711) < base.Ui32(int32(16)) {
		v2784 = v2699
		v2786 = v85
		goto L272
	} else {
		goto L276
	}
L276:
	;
	if base.B2i32(base.Ui32(v2699) < base.Ui32(v2710))&base.B2i32(base.Ui32(v85) < base.Ui32(v2710-v590)) != 0 {
		v2784 = v2699
		v2786 = v85
		goto L272
	} else {
		goto L277
	}
L277:
	;
	v2719 = v2711 & int32(-16)
	v2729 = v85
	v2733 = v2719
	v2735 = int32(0)
	goto L278
L278:
	;
	v2763 = int32(0)
	base.Simd_p_fx7(m, v2729, v2699, v2735)
	v2772 = int32(16)
	v2777 = v2733 - v2772
	if v2777 != 0 {
		v2729 = v2729 + v2772
		v2733 = v2777
		v2735 = v2735 + v2772
		goto L278
	} else {
		goto L280
	}
L279:
	;
	if v2711 == v2719 {
		goto L271
	} else {
		goto L281
	}
L280:
	;
	goto L279
L281:
	;
	v2784 = v2699 + v2719
	v2786 = v85 + v2719
	goto L272
L282:
	;
	v2859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2826)), 0, 1))))
	v2860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2824)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2826)), 0, 1))) = uint8(v2860)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2824)), 0, 1))) = uint8(v2859)
	v2863 = int32(1)
	v2866 = v2826 + v2863
	if base.Ui32(v2866) < base.Ui32(v2706) {
		v2824 = v2824 + v2863
		v2826 = v2866
		goto L282
	} else {
		goto L284
	}
L283:
	;
	goto L271
L284:
	;
	goto L283
L285:
	;
	if int32(0) <= v2909 {
		goto L262
	} else {
		goto L286
	}
L286:
	;
	v3170 = v2908
	goto L258
L287:
	;
	if v2918 < int32(0) {
		v3156 = v2917
		goto L259
	} else {
		goto L288
	}
L288:
	;
	v2922 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v85, v2917)
	mBase = m.M
	v2923 = m.ExcPending
	if v2923 != 0 {
		goto L23
	} else {
		goto L289
	}
L289:
	;
	if v2922 < int32(0) {
		v2938 = v2917
		goto L263
	} else {
		goto L290
	}
L290:
	;
	v3379 = v2917
	goto L257
L291:
	;
	if v2927 < int32(0) {
		goto L260
	} else {
		goto L292
	}
L292:
	;
	v2931 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v85, v2926)
	mBase = m.M
	v2932 = m.ExcPending
	if v2932 != 0 {
		goto L23
	} else {
		goto L293
	}
L293:
	;
	if int32(0) <= v2931 {
		v3379 = v2926
		goto L257
	} else {
		goto L294
	}
L294:
	;
	if v91 == int32(0) {
		v2956 = v2926
		goto L261
	} else {
		goto L295
	}
L295:
	;
	v2938 = v2926
	goto L263
L296:
	;
	if int32(0) <= v2943 {
		v3379 = v2908
		goto L257
	} else {
		goto L297
	}
L297:
	;
	v2956 = v2908
	goto L261
L298:
	;
	v3109 = v3068
	v3111 = v3070
	goto L308
L299:
	;
	v2995 = v2991
	goto L301
L300:
	;
	v2995 = v2993
	goto L301
L301:
	;
	v2996 = v2995 - v2956
	if base.Ui32(v2996) < base.Ui32(int32(16)) {
		v3068 = v85
		v3070 = v2956
		goto L298
	} else {
		goto L302
	}
L302:
	;
	v2999 = v85 + v2996
	if base.B2i32(base.Ui32(v2956) < base.Ui32(v2999))&base.B2i32(base.Ui32(v85) < base.Ui32(v2999+v2698)) != 0 {
		v3068 = v85
		v3070 = v2956
		goto L298
	} else {
		goto L303
	}
L303:
	;
	v3005 = v2996 & int32(-16)
	v3015 = int32(0)
	goto L304
L304:
	;
	v3049 = v3015 + v2987
	v3050 = int32(0)
	base.Simd_p_fx7(m, v3049, v3015, v85)
	v3060 = v3015 + int32(16)
	if v3005 != v3060 {
		v3015 = v3060
		goto L304
	} else {
		goto L306
	}
L305:
	;
	if v3005 == v2996 {
		v3379 = v2956
		goto L257
	} else {
		goto L307
	}
L306:
	;
	goto L305
L307:
	;
	v3068 = v85 + v3005
	v3070 = v2987 + v3005
	goto L298
L308:
	;
	v3144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3111)), 0, 1))))
	v3145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3109)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3111)), 0, 1))) = uint8(v3145)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3109)), 0, 1))) = uint8(v3144)
	v3148 = int32(1)
	v3151 = v3111 + v3148
	if base.Ui32(v3151) < base.Ui32(v74+v2987) {
		v3109 = v3109 + v3148
		v3111 = v3151
		goto L308
	} else {
		goto L310
	}
L309:
	;
	v3379 = v2956
	goto L257
L310:
	;
	goto L309
L311:
	;
	v3156 = v2926
	goto L259
L312:
	;
	v3326 = v3285
	v3328 = v3287
	goto L323
L313:
	;
	v3285 = v2699
	v3287 = v3170
	goto L312
L314:
	;
	v3209 = v3205
	goto L316
L315:
	;
	v3209 = v3207
	goto L316
L316:
	;
	v3210 = v3209 - v3170
	if base.Ui32(v3210) < base.Ui32(int32(16)) {
		goto L313
	} else {
		goto L317
	}
L317:
	;
	if base.B2i32(base.Ui32(v2699) < base.Ui32(v3201+v3210))&base.B2i32(base.Ui32(v3170) < base.Ui32(v85+(v3209-(v3170+v590)))) != 0 {
		goto L313
	} else {
		goto L318
	}
L318:
	;
	v3221 = v3210 & int32(-16)
	v3231 = int32(0)
	v3237 = v3221
	goto L319
L319:
	;
	v3265 = v3231 + v3201
	v3266 = int32(0)
	base.Simd_p_fx7(m, v3265, v3231, v2699)
	v3275 = int32(16)
	v3278 = v3237 - v3275
	if v3278 != 0 {
		v3231 = v3231 + v3275
		v3237 = v3278
		goto L319
	} else {
		goto L321
	}
L320:
	;
	if v3221 == v3210 {
		v3379 = v3170
		goto L257
	} else {
		goto L322
	}
L321:
	;
	goto L320
L322:
	;
	v3285 = v2699 + v3221
	v3287 = v3201 + v3221
	goto L312
L323:
	;
	v3361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3328)), 0, 1))))
	v3362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3326)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3328)), 0, 1))) = uint8(v3362)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3326)), 0, 1))) = uint8(v3361)
	v3365 = int32(1)
	v3368 = v3328 + v3365
	if base.Ui32(v3368) < base.Ui32(v74+v3201) {
		v3326 = v3326 + v3365
		v3328 = v3368
		goto L323
	} else {
		goto L325
	}
L324:
	;
	v3379 = v3170
	goto L257
L325:
	;
	goto L324
L326:
	;
	v4108 = v85
	v4109 = v72
	goto L50
L327:
	;
	v3898 = int32(1)
	v3899 = v583 + v3898
	v3903 = v74*(v581+v3898) + v72
	if base.Ui32(v3903) < base.Ui32(v3899) {
		goto L383
	} else {
		goto L384
	}
L328:
	;
	v3854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	v3855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4))) = v3855
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 0, 4))) = v3854
	goto L326
L329:
	;
	if v91 == int32(0) {
		goto L327
	} else {
		goto L380
	}
L330:
	;
	v3687 = int32(1)
	v3688 = v583 + v3687
	v3692 = v74*(v581+v3687) + v72
	if base.Ui32(v3692) < base.Ui32(v3688) {
		goto L368
	} else {
		goto L369
	}
L331:
	;
	v3643 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v3379, v583)
	mBase = m.M
	v3644 = m.ExcPending
	if v3644 != 0 {
		goto L23
	} else {
		goto L364
	}
L332:
	;
	v3639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	v3640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3379)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4))) = v3640
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3379)), 0, 4))) = v3639
	goto L326
L333:
	;
	v3626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3379)), 0, 4)))
	v3627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3379)), 0, 4))) = v3627
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 0, 4))) = v3626
	v3630 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v583, v1964)
	mBase = m.M
	v3631 = m.ExcPending
	if v3631 != 0 {
		goto L23
	} else {
		goto L360
	}
L334:
	;
	if v3410 < int32(0) {
		goto L335
	} else {
		goto L336
	}
L335:
	;
	if v91 != 0 {
		goto L333
	} else {
		goto L338
	}
L336:
	;
	goto L337
L337:
	;
	v3618 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v583, v1964)
	mBase = m.M
	v3619 = m.ExcPending
	if v3619 != 0 {
		goto L23
	} else {
		goto L355
	}
L338:
	;
	v3414 = v3379 + v74
	v3416 = v3379 + int32(1)
	if base.Ui32(v3416) < base.Ui32(v3414) {
		goto L341
	} else {
		goto L342
	}
L339:
	;
	v3614 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v583, v1964)
	mBase = m.M
	v3615 = m.ExcPending
	if v3615 != 0 {
		goto L23
	} else {
		goto L353
	}
L340:
	;
	v3530 = v3490
	v3532 = v3492
	goto L350
L341:
	;
	v3418 = v3414
	goto L343
L342:
	;
	v3418 = v3416
	goto L343
L343:
	;
	v3419 = v3418 - v3379
	if base.Ui32(v3419) < base.Ui32(int32(16)) {
		v3490 = v1964
		v3492 = v3379
		goto L340
	} else {
		goto L344
	}
L344:
	;
	if base.B2i32(base.Ui32(v1964) < base.Ui32(v3418))&base.B2i32(base.Ui32(v3379) < base.Ui32(v1964+v3419)) != 0 {
		v3490 = v1964
		v3492 = v3379
		goto L340
	} else {
		goto L345
	}
L345:
	;
	v3427 = v3419 & int32(-16)
	v3436 = v1964
	v3438 = v3379
	v3440 = v3427
	goto L346
L346:
	;
	v3470 = int32(0)
	base.Simd_p_fx8(m, v3438, v3436)
	v3478 = int32(16)
	v3483 = v3440 - v3478
	if v3483 != 0 {
		v3436 = v3436 + v3478
		v3438 = v3438 + v3478
		v3440 = v3483
		goto L346
	} else {
		goto L348
	}
L347:
	;
	if v3419 == v3427 {
		goto L339
	} else {
		goto L349
	}
L348:
	;
	goto L347
L349:
	;
	v3490 = v1964 + v3427
	v3492 = v3379 + v3427
	goto L340
L350:
	;
	v3565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3532)), 0, 1))))
	v3566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3530)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3532)), 0, 1))) = uint8(v3566)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3530)), 0, 1))) = uint8(v3565)
	v3569 = int32(1)
	v3572 = v3532 + v3569
	if base.Ui32(v3572) < base.Ui32(v3414) {
		v3530 = v3530 + v3569
		v3532 = v3572
		goto L350
	} else {
		goto L352
	}
L351:
	;
	goto L339
L352:
	;
	goto L351
L353:
	;
	if int32(0) <= v3614 {
		goto L331
	} else {
		goto L354
	}
L354:
	;
	goto L327
L355:
	;
	if v3618 < int32(0) {
		goto L329
	} else {
		goto L356
	}
L356:
	;
	v3622 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v3379, v583)
	mBase = m.M
	v3623 = m.ExcPending
	if v3623 != 0 {
		goto L23
	} else {
		goto L357
	}
L357:
	;
	if int32(0) <= v3622 {
		v4108 = v85
		v4109 = v72
		goto L50
	} else {
		goto L358
	}
L358:
	;
	if v91 != 0 {
		goto L332
	} else {
		goto L359
	}
L359:
	;
	goto L330
L360:
	;
	if v3630 < int32(0) {
		goto L328
	} else {
		goto L361
	}
L361:
	;
	v3634 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v3379, v583)
	mBase = m.M
	v3635 = m.ExcPending
	if v3635 != 0 {
		goto L23
	} else {
		goto L362
	}
L362:
	;
	if int32(0) <= v3634 {
		v4108 = v85
		v4109 = v72
		goto L50
	} else {
		goto L363
	}
L363:
	;
	goto L332
L364:
	;
	if int32(0) <= v3643 {
		v4108 = v85
		v4109 = v72
		goto L50
	} else {
		goto L365
	}
L365:
	;
	goto L330
L366:
	;
	v3807 = v3766
	v3810 = v3769
	goto L377
L367:
	;
	v3766 = v583
	v3769 = v3379
	goto L366
L368:
	;
	v3694 = v3688
	goto L370
L369:
	;
	v3694 = v3692
	goto L370
L370:
	;
	v3695 = v3694 - v583
	if base.Ui32(v3695) < base.Ui32(int32(16)) {
		goto L367
	} else {
		goto L371
	}
L371:
	;
	if base.B2i32(base.Ui32(v583) < base.Ui32(v3379+v3695))&base.B2i32(base.Ui32(v3379) < base.Ui32(v3694)) != 0 {
		goto L367
	} else {
		goto L372
	}
L372:
	;
	v3703 = v3695 & int32(-16)
	v3714 = int32(0)
	goto L373
L373:
	;
	v3747 = v583 + v3714
	v3748 = int32(0)
	base.Simd_p_fx7(m, v3747, v3714, v3379)
	v3758 = v3714 + int32(16)
	if v3703 != v3758 {
		v3714 = v3758
		goto L373
	} else {
		goto L375
	}
L374:
	;
	if v3695 == v3703 {
		v4108 = v85
		v4109 = v72
		goto L50
	} else {
		goto L376
	}
L375:
	;
	goto L374
L376:
	;
	v3766 = v583 + v3703
	v3769 = v3379 + v3703
	goto L366
L377:
	;
	v3842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3807)), 0, 1))))
	v3843 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3810)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3807)), 0, 1))) = uint8(v3843)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3810)), 0, 1))) = uint8(v3842)
	v3846 = int32(1)
	v3849 = v3807 + v3846
	if base.Ui32(v3849) < base.Ui32(v583+v74) {
		v3807 = v3849
		v3810 = v3810 + v3846
		goto L377
	} else {
		goto L379
	}
L378:
	;
	goto L326
L379:
	;
	goto L378
L380:
	;
	goto L328
L381:
	;
	v4018 = v3977
	v4021 = v3980
	goto L392
L382:
	;
	v3977 = v583
	v3980 = v1964
	goto L381
L383:
	;
	v3905 = v3899
	goto L385
L384:
	;
	v3905 = v3903
	goto L385
L385:
	;
	v3906 = v3905 - v583
	if base.Ui32(v3906) < base.Ui32(int32(16)) {
		goto L382
	} else {
		goto L386
	}
L386:
	;
	if base.B2i32(base.Ui32(v583) < base.Ui32(v3906+v1964))&base.B2i32(base.Ui32(v1964) < base.Ui32(v3905)) != 0 {
		goto L382
	} else {
		goto L387
	}
L387:
	;
	v3914 = v3906 & int32(-16)
	v3925 = int32(0)
	goto L388
L388:
	;
	v3958 = v583 + v3925
	v3959 = int32(0)
	base.Simd_p_fx7(m, v3958, v3925, v1964)
	v3969 = v3925 + int32(16)
	if v3914 != v3969 {
		v3925 = v3969
		goto L388
	} else {
		goto L390
	}
L389:
	;
	if v3906 == v3914 {
		v4108 = v85
		v4109 = v72
		goto L50
	} else {
		goto L391
	}
L390:
	;
	goto L389
L391:
	;
	v3977 = v583 + v3914
	v3980 = v1964 + v3914
	goto L381
L392:
	;
	v4053 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4018)), 0, 1))))
	v4054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4021)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4018)), 0, 1))) = uint8(v4054)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4021)), 0, 1))) = uint8(v4053)
	v4057 = int32(1)
	v4060 = v4018 + v4057
	if base.Ui32(v4060) < base.Ui32(v583+v74) {
		v4018 = v4060
		v4021 = v4021 + v4057
		goto L392
	} else {
		goto L394
	}
L393:
	;
	goto L326
L394:
	;
	goto L393
L395:
	;
	base.MemoryCopy(m, v97, v583, v74)
	goto L397
L396:
	;
	goto L397
L397:
	;
	v4149 = v4108
	v4150 = v4109
	goto L399
L398:
	;
	v4612 = v85 - v4579
	v4613 = v4578 - v72
	if v4613 <= int32(0) {
		goto L439
	} else {
		goto L440
	}
L399:
	;
	v4183 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v4150, v97)
	mBase = m.M
	v4184 = m.ExcPending
	if v4184 != 0 {
		goto L23
	} else {
		goto L401
	}
L400:
	;
	if v4327 != v4239 {
		v4578 = v4327
		v4579 = v4239
		goto L398
	} else {
		goto L438
	}
L401:
	;
	if v4183 < int32(0) {
		goto L402
	} else {
		goto L403
	}
L402:
	;
	v4194 = v4150
	goto L405
L403:
	;
	v4239 = v4150
	goto L404
L404:
	;
	v4272 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v97, v4149)
	mBase = m.M
	v4273 = m.ExcPending
	if v4273 != 0 {
		goto L23
	} else {
		goto L409
	}
L405:
	;
	v4227 = v74 + v4194
	v4228 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v4227, v97)
	mBase = m.M
	v4229 = m.ExcPending
	if v4229 != 0 {
		goto L23
	} else {
		goto L407
	}
L406:
	;
	v4239 = v4227
	goto L404
L407:
	;
	if v4228 < int32(0) {
		v4194 = v4227
		goto L405
	} else {
		goto L408
	}
L408:
	;
	goto L406
L409:
	;
	if v4272 < int32(0) {
		goto L410
	} else {
		goto L411
	}
L410:
	;
	v4282 = v4149
	goto L413
L411:
	;
	v4327 = v4149
	goto L412
L412:
	;
	if base.Ui32(v4239) < base.Ui32(v4327) {
		goto L417
	} else {
		goto L418
	}
L413:
	;
	v4316 = v4282 + v96
	v4317 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v76, v97, v4316)
	mBase = m.M
	v4318 = m.ExcPending
	if v4318 != 0 {
		goto L23
	} else {
		goto L415
	}
L414:
	;
	v4327 = v4316
	goto L412
L415:
	;
	if v4317 < int32(0) {
		v4282 = v4316
		goto L413
	} else {
		goto L416
	}
L416:
	;
	goto L414
L417:
	;
	if v91 != 0 {
		goto L421
	} else {
		goto L422
	}
L418:
	;
	goto L419
L419:
	;
	goto L400
L420:
	;
	v4566 = v74 + v4239
	v4567 = v4327 + v96
	if base.Ui32(v4566) <= base.Ui32(v4567) {
		v4149 = v4567
		v4150 = v4566
		goto L399
	} else {
		goto L437
	}
L421:
	;
	v4362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4239)), 0, 4)))
	v4363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4327)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4239)), 0, 4))) = v4363
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4327)), 0, 4))) = v4362
	goto L420
L422:
	;
	goto L423
L423:
	;
	v4366 = v4239 + v74
	v4368 = v4239 + int32(1)
	if base.Ui32(v4368) < base.Ui32(v4366) {
		goto L425
	} else {
		goto L426
	}
L424:
	;
	v4478 = v4438
	v4482 = v4442
	goto L434
L425:
	;
	v4370 = v4366
	goto L427
L426:
	;
	v4370 = v4368
	goto L427
L427:
	;
	v4371 = v4370 - v4239
	if base.Ui32(v4371) < base.Ui32(int32(16)) {
		v4438 = v4327
		v4442 = v4239
		goto L424
	} else {
		goto L428
	}
L428:
	;
	if base.B2i32(base.Ui32(v4327) < base.Ui32(v4370))&base.B2i32(base.Ui32(v4239) < base.Ui32(v4327+v4371)) != 0 {
		v4438 = v4327
		v4442 = v4239
		goto L424
	} else {
		goto L429
	}
L429:
	;
	v4379 = v4371 & int32(-16)
	v4390 = v4239
	v4393 = v4327
	v4394 = v4379
	goto L430
L430:
	;
	v4422 = int32(0)
	base.Simd_p_fx8(m, v4390, v4393)
	v4430 = int32(16)
	v4435 = v4394 - v4430
	if v4435 != 0 {
		v4390 = v4390 + v4430
		v4393 = v4393 + v4430
		v4394 = v4435
		goto L430
	} else {
		goto L432
	}
L431:
	;
	if v4371 == v4379 {
		goto L420
	} else {
		goto L433
	}
L432:
	;
	goto L431
L433:
	;
	v4438 = v4327 + v4379
	v4442 = v4239 + v4379
	goto L424
L434:
	;
	v4517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4482)), 0, 1))))
	v4518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4478)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4482)), 0, 1))) = uint8(v4518)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4478)), 0, 1))) = uint8(v4517)
	v4521 = int32(1)
	v4524 = v4482 + v4521
	if base.Ui32(v4524) < base.Ui32(v4366) {
		v4478 = v4478 + v4521
		v4482 = v4524
		goto L434
	} else {
		goto L436
	}
L435:
	;
	goto L420
L436:
	;
	goto L435
L437:
	;
	v4578 = v4567
	v4579 = v4566
	goto L398
L438:
	;
	v4578 = v4327 + v96
	v4579 = v74 + v4239
	goto L398
L439:
	;
	if int32(0) < v4612 {
		goto L442
	} else {
		goto L443
	}
L440:
	;
	goto L441
L441:
	;
	if int32(0) < v4612 {
		goto L445
	} else {
		goto L446
	}
L442:
	;
	v4675 = v4579
	v4677 = v74
	v4678 = v75
	v4679 = v76
	v4688 = v85
	v4694 = v91
	v4698 = v95
	v4699 = v96
	v4700 = v97
	v4701 = v98
	v4707 = v104
	v4709 = v106
	goto L6
L443:
	;
	goto L444
L444:
	;
	v4620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(4))), 0, 4)))
	v4645 = v4620
	goto L7
L445:
	;
	v4624 = v95 + int32(8)
	if base.Ui32(v4612) < base.Ui32(v4613) {
		goto L448
	} else {
		goto L449
	}
L446:
	;
	v4631 = v95
	goto L447
L447:
	;
	v4675 = v72
	v4677 = v74
	v4678 = v75
	v4679 = v76
	v4688 = v4578
	v4694 = v91
	v4698 = v4631
	v4699 = v96
	v4700 = v97
	v4701 = v98
	v4707 = v104
	v4709 = v106
	goto L6
L448:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v4578
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v72
	v4675 = v4579
	v4677 = v74
	v4678 = v75
	v4679 = v76
	v4688 = v85
	v4694 = v91
	v4698 = v4624
	v4699 = v96
	v4700 = v97
	v4701 = v98
	v4707 = v104
	v4709 = v106
	goto L6
L449:
	;
	goto L450
L450:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v4579
	v4631 = v4624
	goto L447
L451:
	;
	goto L5
}
func F_my_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v108 int64
	_ = v108
	var v112 int64
	_ = v112
	var v117 int64
	_ = v117
	var v123 int32
	_ = v123
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int64
	_ = v192
	var v195 int64
	_ = v195
	var v197 int64
	_ = v197
	var v200 int64
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int64
	_ = v239
	var v240 int64
	_ = v240
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int64
	_ = v252
	var v256 int64
	_ = v256
	var v260 int64
	_ = v260
	var v265 int64
	_ = v265
	var v271 int32
	_ = v271
	var v287 int32
	_ = v287
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int64
	_ = v333
	var v336 int64
	_ = v336
	var v338 int64
	_ = v338
	var v341 int64
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int64
	_ = v380
	var v381 int64
	_ = v381
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v393 int64
	_ = v393
	var v397 int64
	_ = v397
	var v401 int64
	_ = v401
	var v406 int64
	_ = v406
	var v412 int32
	_ = v412
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v489 int64
	_ = v489
	var v492 int64
	_ = v492
	var v494 int64
	_ = v494
	var v497 int64
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int64
	_ = v536
	var v537 int64
	_ = v537
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v549 int64
	_ = v549
	var v553 int64
	_ = v553
	var v557 int64
	_ = v557
	var v562 int64
	_ = v562
	var v568 int32
	_ = v568
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v645 int64
	_ = v645
	var v648 int64
	_ = v648
	var v650 int64
	_ = v650
	var v653 int64
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v692 int64
	_ = v692
	var v693 int64
	_ = v693
	var v695 int32
	_ = v695
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v705 int64
	_ = v705
	var v709 int64
	_ = v709
	var v713 int64
	_ = v713
	var v718 int64
	_ = v718
	var v724 int32
	_ = v724
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v763 int32
	_ = v763
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v844 int32
	_ = v844
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v861 int32
	_ = v861
	var v868 int32
	_ = v868
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	v17 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v5
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18894988, 0, 4)))
	if l3&int32(26) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = v5
	goto L3
L2:
	;
	v25 = v22
	goto L3
L3:
	;
	v26 = v25 | l3
	v28 = v26 & int32(6)
	v35 = m.G0
	v37 = v35 - int32(16)
	m.G0 = v37
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v40 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	m.G0 = v15 + int32(32)
	return v868
L5:
	;
	if v28 != 0 {
		goto L221
	} else {
		goto L222
	}
L6:
	;
	if l2 == v73 {
		goto L30
	} else {
		goto L31
	}
L7:
	;
	v42 = F___clock_gettime(m, int32(1), v37)
	mBase = m.M
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	v47 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))))
	if v42 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v52 = int64(0)
	goto L9
L9:
	;
	v53 = m.G0
	v55 = v53 - int32(16)
	m.G0 = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = l1
	v64 = F___wasi_fd_read(m, l0, v55+int32(8), int32(1), v55+int32(4))
	mBase = m.M
	if v64 != 0 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v49 = int64(0)
	goto L12
L11:
	;
	v49 = v44*int64(-1000000000) - v47
	goto L12
L12:
	;
	v52 = v49
	goto L9
L13:
	;
	m.G0 = v55 + int32(16)
	v77 = m.G1
	if v73 < int32(0) {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v65 = m.G1
	if v64 == int32(76) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v73 = v72
	goto L13
L17:
	;
	v69 = int32(8)
	goto L19
L18:
	;
	v69 = v64
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v69
	v73 = int32(-1)
	goto L13
L20:
	;
	m.G0 = v37 + int32(16)
	goto L6
L21:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v81 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(344))), 0, 4)))
	if v86 != 0 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v87 = m.G1
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v90 = F___clock_gettime(m, int32(1), v37)
	mBase = m.M
	v91 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))))
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	v94 = F___pthread_mutex_lock(m, int32(18774108))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(l0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v123 = F___pthread_mutex_unlock(m, int32(18774108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v88
	goto L20
L25:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18873792, 4)))
	if v99 < int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v103 = v99 * int32(440)
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 18831936, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 18831936, 8))) = v104 + base.I64_extend_i32_u(v73)
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 18831952, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 18831952, 8))) = v108 + int64(1)
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 18831968, 8)))
	if v90 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v117 = int64(0)
	goto L29
L28:
	;
	v117 = v92*int64(1000000000) + v91
	goto L29
L29:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 18831968, 8))) = v112 + (v117 + v52)
	goto L24
L30:
	;
	v851 = l2
	v852 = v5
	goto L5
L31:
	;
	goto L32
L32:
	;
	v136 = v26 & int32(512)
	if v136 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if v26&int32(26) != 0 {
		goto L192
	} else {
		goto L193
	}
L34:
	;
	v868 = v738 + v741
	goto L4
L35:
	;
	if v28 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	if v28 != 0 {
		goto L112
	} else {
		goto L113
	}
L38:
	;
	v143 = v73
	goto L41
L39:
	;
	goto L40
L40:
	;
	v287 = v73
	goto L78
L41:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v152 = m.G1
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(368))), 0, 4)))
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v151
	if v143 == int32(-1) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v160 = v151
	goto L46
L45:
	;
	v160 = int32(0)
	goto L46
L46:
	;
	if v160 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v163 = m.G1
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(368))), 0, 4)))
	goto L50
L48:
	;
	goto L49
L49:
	;
	v169 = int32(1)
	if base.Ui32(v169) < base.Ui32(v143+v169) {
		v752 = v151
		v753 = v143
		v754 = v5
		goto L33
	} else {
		goto L51
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = int32(175)
	goto L49
L51:
	;
	if v151 != int32(27) {
		v752 = v151
		v753 = v143
		v754 = v5
		goto L33
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v183 = m.G0
	v185 = v183 - int32(16)
	m.G0 = v185
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v188 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	if v221 != l2 {
		v143 = v221
		goto L41
	} else {
		goto L77
	}
L54:
	;
	v190 = F___clock_gettime(m, int32(1), v185)
	mBase = m.M
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
	v195 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4))))
	if v190 != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v200 = int64(0)
	goto L56
L56:
	;
	v201 = m.G0
	v203 = v201 - int32(16)
	m.G0 = v203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = l1
	v212 = F___wasi_fd_read(m, l0, v203+int32(8), int32(1), v203+int32(4))
	mBase = m.M
	if v212 != 0 {
		goto L61
	} else {
		goto L62
	}
L57:
	;
	v197 = int64(0)
	goto L59
L58:
	;
	v197 = v192*int64(-1000000000) - v195
	goto L59
L59:
	;
	v200 = v197
	goto L56
L60:
	;
	m.G0 = v203 + int32(16)
	v225 = m.G1
	if v221 < int32(0) {
		goto L67
	} else {
		goto L68
	}
L61:
	;
	v213 = m.G1
	if v212 == int32(76) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4)))
	v221 = v220
	goto L60
L64:
	;
	v217 = int32(8)
	goto L66
L65:
	;
	v217 = v212
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4))) = v217
	v221 = int32(-1)
	goto L60
L67:
	;
	m.G0 = v185 + int32(16)
	goto L53
L68:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v229 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(344))), 0, 4)))
	if v234 != 0 {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v235 = m.G1
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v238 = F___clock_gettime(m, int32(1), v185)
	mBase = m.M
	v239 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4))))
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
	v242 = F___pthread_mutex_lock(m, int32(18774108))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(l0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v271 = F___pthread_mutex_unlock(m, int32(18774108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4))) = v236
	goto L67
L72:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18873792, 4)))
	if v247 < int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v251 = v247 * int32(440)
	v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 18831936, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 18831936, 8))) = v252 + base.I64_extend_i32_u(v221)
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 18831952, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 18831952, 8))) = v256 + int64(1)
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 18831968, 8)))
	if v238 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v265 = int64(0)
	goto L76
L75:
	;
	v265 = v240*int64(1000000000) + v239
	goto L76
L76:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 18831968, 8))) = v260 + (v265 + v200)
	goto L71
L77:
	;
	v868 = v5
	goto L4
L78:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v296 = m.G1
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+int32(368))), 0, 4)))
	goto L80
L79:
	;
	v738 = l2
	v741 = v5
	goto L34
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = v295
	if v295 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v303 = m.G1
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+int32(368))), 0, 4)))
	goto L84
L82:
	;
	goto L83
L83:
	;
	v310 = int32(1)
	if base.Ui32(v310) < base.Ui32(v287+v310) {
		v752 = v295
		v753 = v287
		v754 = v5
		goto L33
	} else {
		goto L85
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4))) = int32(175)
	v752 = int32(0)
	v753 = v287
	v754 = v5
	goto L33
L85:
	;
	if v295 != int32(27) {
		v752 = v295
		v753 = v287
		v754 = v5
		goto L33
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v324 = m.G0
	v326 = v324 - int32(16)
	m.G0 = v326
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v329 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v362 != l2 {
		v287 = v362
		goto L78
	} else {
		goto L111
	}
L88:
	;
	v331 = F___clock_gettime(m, int32(1), v326)
	mBase = m.M
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 8)))
	v336 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 8, 4))))
	if v331 != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	v341 = int64(0)
	goto L90
L90:
	;
	v342 = m.G0
	v344 = v342 - int32(16)
	m.G0 = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 8, 4))) = l1
	v353 = F___wasi_fd_read(m, l0, v344+int32(8), int32(1), v344+int32(4))
	mBase = m.M
	if v353 != 0 {
		goto L95
	} else {
		goto L96
	}
L91:
	;
	v338 = int64(0)
	goto L93
L92:
	;
	v338 = v333*int64(-1000000000) - v336
	goto L93
L93:
	;
	v341 = v338
	goto L90
L94:
	;
	m.G0 = v344 + int32(16)
	v366 = m.G1
	if v362 < int32(0) {
		goto L101
	} else {
		goto L102
	}
L95:
	;
	v354 = m.G1
	if v353 == int32(76) {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4)))
	v362 = v361
	goto L94
L98:
	;
	v358 = int32(8)
	goto L100
L99:
	;
	v358 = v353
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4))) = v358
	v362 = int32(-1)
	goto L94
L101:
	;
	m.G0 = v326 + int32(16)
	goto L87
L102:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v370 == int32(0) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+int32(344))), 0, 4)))
	if v375 != 0 {
		goto L101
	} else {
		goto L104
	}
L104:
	;
	v376 = m.G1
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	v379 = F___clock_gettime(m, int32(1), v326)
	mBase = m.M
	v380 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 8, 4))))
	v381 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 8)))
	v383 = F___pthread_mutex_lock(m, int32(18774108))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(l0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v412 = F___pthread_mutex_unlock(m, int32(18774108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4))) = v377
	goto L101
L106:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18873792, 4)))
	if v388 < int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v392 = v388 * int32(440)
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 18831936, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 18831936, 8))) = v393 + base.I64_extend_i32_u(v362)
	v397 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 18831952, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 18831952, 8))) = v397 + int64(1)
	v401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 18831968, 8)))
	if v379 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v406 = int64(0)
	goto L110
L109:
	;
	v406 = v381*int64(1000000000) + v380
	goto L110
L110:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 18831968, 8))) = v401 + (v406 + v341)
	goto L105
L111:
	;
	goto L79
L112:
	;
	v425 = l1
	v426 = l2
	v428 = v73
	v429 = v5
	goto L115
L113:
	;
	goto L114
L114:
	;
	v581 = l1
	v582 = l2
	v584 = v73
	v585 = v5
	goto L154
L115:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v437 = m.G1
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+int32(368))), 0, 4)))
	goto L117
L116:
	;
	v868 = v471
	goto L4
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4))) = v436
	if v428 == int32(-1) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v445 = v436
	goto L120
L119:
	;
	v445 = int32(0)
	goto L120
L120:
	;
	if v445 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v448 = m.G1
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+int32(368))), 0, 4)))
	goto L124
L122:
	;
	goto L123
L123:
	;
	v456 = int32(1)
	v457 = v428 + v456
	if base.B2i32(v436 == int32(27))&base.B2i32(base.Ui32(v457) <= base.Ui32(v456)) == int32(0) {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 4))) = int32(175)
	goto L123
L125:
	;
	if base.Ui32(v457) < base.Ui32(int32(2)) {
		v752 = v436
		v753 = v428
		v754 = v429
		goto L33
	} else {
		goto L128
	}
L126:
	;
	v468 = v425
	v469 = v426
	v470 = v429
	goto L127
L127:
	;
	v471 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v471
	v480 = m.G0
	v482 = v480 - int32(16)
	m.G0 = v482
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v485 != 0 {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v468 = v425 + v428
	v469 = v426 - v428
	v470 = v428 + v429
	goto L127
L129:
	;
	if v518 != v469 {
		v425 = v468
		v426 = v469
		v428 = v518
		v429 = v470
		goto L115
	} else {
		goto L153
	}
L130:
	;
	v487 = F___clock_gettime(m, int32(1), v482)
	mBase = m.M
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 8)))
	v492 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 8, 4))))
	if v487 != 0 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	v497 = int64(0)
	goto L132
L132:
	;
	v498 = m.G0
	v500 = v498 - int32(16)
	m.G0 = v500
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 12, 4))) = v469
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 8, 4))) = v468
	v509 = F___wasi_fd_read(m, l0, v500+int32(8), int32(1), v500+int32(4))
	mBase = m.M
	if v509 != 0 {
		goto L137
	} else {
		goto L138
	}
L133:
	;
	v494 = int64(0)
	goto L135
L134:
	;
	v494 = v489*int64(-1000000000) - v492
	goto L135
L135:
	;
	v497 = v494
	goto L132
L136:
	;
	m.G0 = v500 + int32(16)
	v522 = m.G1
	if v518 < int32(0) {
		goto L143
	} else {
		goto L144
	}
L137:
	;
	v510 = m.G1
	if v509 == int32(76) {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	goto L139
L139:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 4, 4)))
	v518 = v517
	goto L136
L140:
	;
	v514 = int32(8)
	goto L142
L141:
	;
	v514 = v509
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4))) = v514
	v518 = int32(-1)
	goto L136
L143:
	;
	m.G0 = v482 + int32(16)
	goto L129
L144:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v526 == int32(0) {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522+int32(344))), 0, 4)))
	if v531 != 0 {
		goto L143
	} else {
		goto L146
	}
L146:
	;
	v532 = m.G1
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 4)))
	v535 = F___clock_gettime(m, int32(1), v482)
	mBase = m.M
	v536 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 8, 4))))
	v537 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 8)))
	v539 = F___pthread_mutex_lock(m, int32(18774108))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(l0) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v568 = F___pthread_mutex_unlock(m, int32(18774108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 4))) = v533
	goto L143
L148:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18873792, 4)))
	if v544 < int32(0) {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v548 = v544 * int32(440)
	v549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 18831936, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 18831936, 8))) = v549 + base.I64_extend_i32_u(v518)
	v553 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 18831952, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 18831952, 8))) = v553 + int64(1)
	v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 18831968, 8)))
	if v535 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v562 = int64(0)
	goto L152
L151:
	;
	v562 = v537*int64(1000000000) + v536
	goto L152
L152:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 18831968, 8))) = v557 + (v562 + v497)
	goto L147
L153:
	;
	goto L116
L154:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v593 = m.G1
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593+int32(368))), 0, 4)))
	goto L156
L155:
	;
	v738 = v625
	v741 = v626
	goto L34
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4))) = v592
	if v592 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v636 = m.G0
	v638 = v636 - int32(16)
	m.G0 = v638
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v641 != 0 {
		goto L167
	} else {
		goto L168
	}
L158:
	;
	v624 = v581 + v584
	v625 = v582 - v584
	v626 = v584 + v585
	goto L157
L159:
	;
	v600 = m.G1
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600+int32(368))), 0, 4)))
	goto L162
L160:
	;
	goto L161
L161:
	;
	v613 = int32(1)
	v614 = v584 + v613
	if base.B2i32(v592 == int32(27))&base.B2i32(base.Ui32(v614) <= base.Ui32(v613)) != 0 {
		v624 = v581
		v625 = v582
		v626 = v585
		goto L157
	} else {
		goto L164
	}
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 4))) = int32(175)
	if base.Ui32(int32(2)) <= base.Ui32(v584+int32(1)) {
		goto L158
	} else {
		goto L163
	}
L163:
	;
	v752 = int32(0)
	v753 = v584
	v754 = v585
	goto L33
L164:
	;
	if base.Ui32(v614) < base.Ui32(int32(2)) {
		v752 = v592
		v753 = v584
		v754 = v585
		goto L33
	} else {
		goto L165
	}
L165:
	;
	goto L158
L166:
	;
	if v674 != v625 {
		v581 = v624
		v582 = v625
		v584 = v674
		v585 = v626
		goto L154
	} else {
		goto L190
	}
L167:
	;
	v643 = F___clock_gettime(m, int32(1), v638)
	mBase = m.M
	v645 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 8)))
	v648 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 8, 4))))
	if v643 != 0 {
		goto L170
	} else {
		goto L171
	}
L168:
	;
	v653 = int64(0)
	goto L169
L169:
	;
	v654 = m.G0
	v656 = v654 - int32(16)
	m.G0 = v656
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 12, 4))) = v625
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 8, 4))) = v624
	v665 = F___wasi_fd_read(m, l0, v656+int32(8), int32(1), v656+int32(4))
	mBase = m.M
	if v665 != 0 {
		goto L174
	} else {
		goto L175
	}
L170:
	;
	v650 = int64(0)
	goto L172
L171:
	;
	v650 = v645*int64(-1000000000) - v648
	goto L172
L172:
	;
	v653 = v650
	goto L169
L173:
	;
	m.G0 = v656 + int32(16)
	v678 = m.G1
	if v674 < int32(0) {
		goto L180
	} else {
		goto L181
	}
L174:
	;
	v666 = m.G1
	if v665 == int32(76) {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	goto L176
L176:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 4, 4)))
	v674 = v673
	goto L173
L177:
	;
	v670 = int32(8)
	goto L179
L178:
	;
	v670 = v665
	goto L179
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 4))) = v670
	v674 = int32(-1)
	goto L173
L180:
	;
	m.G0 = v638 + int32(16)
	goto L166
L181:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v682 == int32(0) {
		goto L180
	} else {
		goto L182
	}
L182:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(344))), 0, 4)))
	if v687 != 0 {
		goto L180
	} else {
		goto L183
	}
L183:
	;
	v688 = m.G1
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	v691 = F___clock_gettime(m, int32(1), v638)
	mBase = m.M
	v692 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 8, 4))))
	v693 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 8)))
	v695 = F___pthread_mutex_lock(m, int32(18774108))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(l0) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v724 = F___pthread_mutex_unlock(m, int32(18774108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4))) = v689
	goto L180
L185:
	;
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18873792, 4)))
	if v700 < int32(0) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	v704 = v700 * int32(440)
	v705 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 18831936, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 18831936, 8))) = v705 + base.I64_extend_i32_u(v674)
	v709 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 18831952, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 18831952, 8))) = v709 + int64(1)
	v713 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 18831968, 8)))
	if v691 != 0 {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v718 = int64(0)
	goto L189
L188:
	;
	v718 = v693*int64(1000000000) + v692
	goto L189
L189:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 18831968, 8))) = v713 + (v718 + v653)
	goto L184
L190:
	;
	goto L155
L191:
	;
	v814 = int32(8749734)
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v816) <= base.Ui32(l0) {
		v831 = v814
		goto L212
	} else {
		goto L213
	}
L192:
	;
	v763 = int32(-1)
	if v753 == v763 {
		goto L195
	} else {
		goto L196
	}
L193:
	;
	goto L194
L194:
	;
	v801 = int32(-1)
	if v753 == v801 {
		v868 = v801
		goto L4
	} else {
		goto L209
	}
L195:
	;
	v769 = int32(8749734)
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v771) <= base.Ui32(l0) {
		v786 = v769
		goto L199
	} else {
		goto L200
	}
L196:
	;
	goto L197
L197:
	;
	if v28 != 0 {
		goto L191
	} else {
		goto L208
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v752
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v786
	F_my_error(m, int32(2), v26&int32(1088)|int32(4), v15)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L206
	} else {
		goto L207
	}
L199:
	;
	goto L198
L200:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
	v777 = v774 + l0<<(uint(int32(3))%32)
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	if v778 == int32(0) {
		v786 = v769
		goto L199
	} else {
		goto L201
	}
L201:
	;
	if int32(0) <= l0 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 4, 4)))
	if v783 != 0 {
		v786 = v778
		goto L199
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v786 = int32(8793401)
	goto L199
L205:
	;
	goto L204
L206:
	;
	return int32(0)
L207:
	;
	v868 = v763
	goto L4
L208:
	;
	v868 = v753 + v754
	goto L4
L209:
	;
	v804 = int32(0)
	if base.B2i32(v136 == v804)&base.B2i32(v28 != v804) == v804 {
		v851 = v753
		v852 = v754
		goto L5
	} else {
		goto L210
	}
L210:
	;
	v868 = v801
	goto L4
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v752
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v831
	F_my_error(m, int32(9), v26&int32(1088)|int32(4), v15+int32(16))
	mBase = m.M
	v844 = m.ExcPending
	if v844 != 0 {
		goto L206
	} else {
		goto L219
	}
L212:
	;
	goto L211
L213:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
	v822 = v819 + l0<<(uint(int32(3))%32)
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 4)))
	if v823 == int32(0) {
		v831 = v814
		goto L212
	} else {
		goto L214
	}
L214:
	;
	if int32(0) <= l0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 4, 4)))
	if v828 != 0 {
		v831 = v823
		goto L212
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v831 = int32(8793401)
	goto L212
L218:
	;
	goto L217
L219:
	;
	if v136 == int32(0) {
		v868 = v763
		goto L4
	} else {
		goto L220
	}
L220:
	;
	v851 = v753
	v852 = v754
	goto L5
L221:
	;
	v861 = int32(0)
	goto L223
L222:
	;
	v861 = v851 + v852
	goto L223
L223:
	;
	v868 = v861
	goto L4
}
func F_my_rename_with_symlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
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
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	v7 = m.G0
	v9 = v7 - int32(1040)
	m.G0 = v9
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18895536, 0, 1))))
	if v12 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v9 + int32(1040)
	return v164
L2:
	;
	v26 = int32(1)
	v28 = v9 + int32(16)
	v29 = F___stpcpy(m, v28, l1)
	mBase = m.M
	goto L10
L3:
	;
	v18 = F_my_readlink(m, v9+int32(528), l0, int32(0))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v24 = F_my_rename(m, l0, l1, l2)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L6
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	if v18 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v164 = v24
	goto L1
L10:
	;
	v32 = F_fn_same(m, v28, v9+int32(528))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(528))), 0, 1))))
	if v39 == int32(0) {
		v62 = v38
		v63 = v39
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v164 = v26
	goto L1
L13:
	;
	v109 = F_my_delete(m, l0, l2)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L6
	} else {
		goto L41
	}
L14:
	;
	if v63-v62 != 0 {
		goto L22
	} else {
		goto L23
	}
L15:
	;
	goto L14
L16:
	;
	if v38 != v39 {
		v62 = v38
		v63 = v39
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v47 = v9 + int32(529)
	v48 = v9 + int32(17)
	goto L18
L18:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if v52 == int32(0) {
		v62 = v51
		v63 = v52
		goto L15
	} else {
		goto L20
	}
L19:
	;
	v62 = v51
	v63 = v52
	goto L15
L20:
	;
	v55 = int32(1)
	if v51 == v52 {
		v47 = v47 + v55
		v48 = v48 + v55
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v66 = F_access(m, v28, int32(0))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L6
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v107 = F_my_symlink(m, v28, l1, l2)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L6
	} else {
		goto L39
	}
L25:
	;
	if v66 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v70 = m.G1
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(368))), 0, 4)))
	goto L29
L27:
	;
	goto L28
L28:
	;
	v87 = F_my_symlink(m, v28, l1, l2)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L6
	} else {
		goto L32
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(20)
	if l2&int32(16) == int32(0) {
		goto L12
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v28
	F_my_error(m, int32(1), int32(0), v9)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L6
	} else {
		goto L31
	}
L31:
	;
	v164 = v26
	goto L1
L32:
	;
	if v87 != 0 {
		v164 = v26
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v91 = F_my_rename(m, v9+int32(528), v28, l2)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L6
	} else {
		goto L34
	}
L34:
	;
	if v91 == int32(0) {
		goto L13
	} else {
		goto L35
	}
L35:
	;
	v95 = m.G1
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(368))), 0, 4)))
	goto L36
L36:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v100 = F_my_delete(m, l1, l2)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	v102 = m.G1
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(368))), 0, 4)))
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = v99
	v164 = v26
	goto L1
L39:
	;
	if v107 != 0 {
		v164 = v26
		goto L1
	} else {
		goto L40
	}
L40:
	;
	goto L13
L41:
	;
	if v109 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v164 = int32(0)
	goto L1
L43:
	;
	goto L44
L44:
	;
	v114 = m.G1
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(368))), 0, 4)))
	goto L45
L45:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v119 = F_my_delete(m, l1, l2)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L6
	} else {
		goto L46
	}
L46:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(528))), 0, 1))))
	if v126 == int32(0) {
		v149 = v125
		v150 = v126
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v150-v149 != 0 {
		goto L55
	} else {
		goto L56
	}
L48:
	;
	goto L47
L49:
	;
	if v125 != v126 {
		v149 = v125
		v150 = v126
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v134 = v9 + int32(529)
	v135 = v9 + int32(17)
	goto L51
L51:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	if v139 == int32(0) {
		v149 = v138
		v150 = v139
		goto L48
	} else {
		goto L53
	}
L52:
	;
	v149 = v138
	v150 = v139
	goto L48
L53:
	;
	v142 = int32(1)
	if v138 == v139 {
		v134 = v134 + v142
		v135 = v135 + v142
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v154 = F_my_rename(m, v28, v9+int32(528), l2)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L6
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v156 = m.G1
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(368))), 0, 4)))
	goto L59
L58:
	;
	goto L57
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v118
	goto L12
}
func F_my_seek(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = F___lseek(m, l0, l1, l2)
	mBase = m.M
	if v10 != int64(-1) {
		m.G0 = v8 + int32(16)
		return v10
	} else {
		v13 = m.G1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v14
		if l3&int32(16) == int32(0) {
			m.G0 = v8 + int32(16)
			return v10
		} else {
			v27 = int32(8749734)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
			if base.Ui32(v29) <= base.Ui32(l0) {
				v44 = v27
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
				v35 = v32 + l0<<(uint(int32(3))%32)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				if v36 == int32(0) {
					v44 = v27
				} else {
					if int32(0) <= l0 {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
						if v41 != 0 {
							v44 = v36
						} else {
							v44 = int32(8793401)
						}
					} else {
						v44 = int32(8793401)
					}
				}
			}
			v47 = m.G1
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(368))), 0, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v44
			F_my_error(m, int32(33), int32(0), v8)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int64(0)
			} else {
				m.G0 = v8 + int32(16)
				return v10
			}
		}
	}
}
func F_my_sha1_multi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4))) = l1
	v11 = v7 + int32(8)
	if v11 == int32(0) {
	} else {
		v15, v15__h = 0xefcdab8967452301, 0x1032547698badcfe
		v16 = int32(76)
		base.Simd_p_v128_store(m, v11, v16, v15, v15__h)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 8))) = int64(3285377520)
		base.MemoryFill(m, v11, int32(0), v16)
	}
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4))) = v25 + int32(4)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v29 != 0 {
		v31 = v25
		v33 = v29
		for {
			v34 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4))) = v31 + v34
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
			v40 = F_wc_ShaUpdate(m, v7+v34, v33, v39)
			mBase = m.M
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4))) = v41 + int32(4)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
			if v45 != 0 {
				v31 = v41
				v33 = v45
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v52 = F_wc_ShaFinal(m, v7+int32(8), l0)
	mBase = m.M
	m.G0 = v7 + int32(112)
	return
}
func F_my_sha512(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	v5 = m.G0
	v7 = v5 - int32(224)
	m.G0 = v7
	if v7 == int32(0) {
	} else {
		v14 = int32(0)
		base.MemoryFill(m, v7-int32(-64), v14, int32(160))
		v17, v17__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
		base.Simd_p_v128_store(m, v7, int32(48), v17, v17__h)
		v20, v20__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
		base.Simd_p_v128_store(m, v7, int32(32), v20, v20__h)
		v23, v23__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
		base.Simd_p_v128_store(m, v7, int32(16), v23, v23__h)
		v26, v26__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
		base.Simd_p_v128_store(m, v7, v14, v26, v26__h)
		v29, v29__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v7, int32(200), v29, v29__h)
	}
	v34 = F_wc_Sha512Update(m, v7, l1, l2)
	mBase = m.M
	if v7 == int32(0) {
	} else {
		if l0 == int32(0) {
		} else {
			v41 = F_Sha512Final(m, v7)
			mBase = m.M
			if v41 != 0 {
			} else {
				v42 = int32(48)
				v46 = int32(32)
				v50 = int32(16)
				v54 = int32(0)
				v58, v58__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
				v61, v61__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
				v64, v64__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
				v67, v67__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
				base.Simd_p_fx122(m, v7, l0, v58, v58__h, v61, v61__h, v64, v64__h, v67, v67__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 192, 4))) = v54
				v73, v73__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v7, int32(200), v73, v73__h)
			}
		}
	}
	m.G0 = v7 + int32(224)
	return
}
func F_my_string_metadata_get(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	if v12 != int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	if l2 == int32(0) {
		goto L1
	} else {
		goto L26
	}
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 13, 1))))
	if v15&int32(32) != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
	if l3 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v84
	goto L1
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v20&int32(8192) != 0 {
		v84 = int32(255)
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v24 = int32(0)
	if l2 == v24 {
		v84 = v24
		goto L5
	} else {
		goto L10
	}
L9:
	;
	goto L8
L10:
	;
	if l3 == int32(0) {
		v84 = v24
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v33 = l2
	v34 = int32(0)
	goto L12
L12:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	v40 = base.I32_extend8_s(v39)
	if v40 < int32(0) {
		v72 = int32(32)
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v84 = v74
	goto L5
L14:
	;
	v73 = int32(255)
	v74 = v72 | v34
	if v74 == v73 {
		v84 = v73
		goto L5
	} else {
		goto L24
	}
L15:
	;
	if base.Ui32((v40-int32(65))&int32(255)) < base.Ui32(int32(26)) {
		v72 = int32(2)
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if base.Ui32((v40-int32(97))&int32(255)) < base.Ui32(int32(26)) {
		v72 = int32(4)
		goto L14
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32((v40-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v72 = int32(1)
		goto L14
	} else {
		goto L18
	}
L18:
	;
	switch v39 - int32(45) {
	case 0:
		goto L20
	case 1:
		goto L21
	default:
		goto L22
	}
L19:
	;
	v72 = int32(16)
	goto L14
L20:
	;
	v72 = int32(128)
	goto L14
L21:
	;
	v72 = int32(64)
	goto L14
L22:
	;
	if v39 != int32(95) {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v72 = int32(8)
	goto L14
L24:
	;
	v78 = v33 + int32(1)
	if base.Ui32(v78) < base.Ui32(l2+l3) {
		v33 = v78
		v34 = v74
		goto L12
	} else {
		goto L25
	}
L25:
	;
	goto L13
L26:
	;
	if l3 == int32(0) {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v94 = l2 + l3
	v97 = l2
	goto L28
L28:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 20, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v10+int32(12), v97, v94)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L1
L30:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v158 + int32(1)
	v162 = v97 + v156
	if base.Ui32(v162) < base.Ui32(v94) {
		v97 = v162
		goto L28
	} else {
		goto L50
	}
L31:
	;
	return
L32:
	;
	if int32(0) < v106 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v111) {
		v137 = int32(32)
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	if v106 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L36:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137 | v138
	v156 = v106
	goto L30
L37:
	;
	if base.Ui32(v111-int32(65)) < base.Ui32(int32(26)) {
		v137 = int32(2)
		goto L36
	} else {
		goto L38
	}
L38:
	;
	if base.Ui32(v111-int32(97)) < base.Ui32(int32(26)) {
		v137 = int32(4)
		goto L36
	} else {
		goto L39
	}
L39:
	;
	if base.Ui32(v111-int32(48)) < base.Ui32(int32(10)) {
		v137 = int32(1)
		goto L36
	} else {
		goto L40
	}
L40:
	;
	switch v111 - int32(45) {
	case 0:
		goto L42
	case 1:
		goto L43
	default:
		goto L44
	}
L41:
	;
	v137 = int32(16)
	goto L36
L42:
	;
	v137 = int32(128)
	goto L36
L43:
	;
	v137 = int32(64)
	goto L36
L44:
	;
	if v111 != int32(95) {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v137 = int32(8)
	goto L36
L46:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v143 | int32(32)
	v156 = int32(1)
	goto L30
L47:
	;
	goto L48
L48:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v148 | int32(32)
	if base.Ui32(v106) < base.Ui32(int32(-100)) {
		goto L1
	} else {
		goto L49
	}
L49:
	;
	v156 = int32(0) - v106
	goto L30
L50:
	;
	goto L29
}
func F_my_system_gmt_sec(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v87 int32
	_ = v87
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v160 int64
	_ = v160
	var v165 int32
	_ = v165
	var v167 int64
	_ = v167
	var v176 int32
	_ = v176
	var v180 int64
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int64
	_ = v217
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int64
	_ = v227
	var v236 int32
	_ = v236
	var v240 int64
	_ = v240
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int64
	_ = v277
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int64
	_ = v287
	var v296 int32
	_ = v296
	var v300 int64
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v347 int64
	_ = v347
	var v350 int32
	_ = v350
	var v352 int64
	_ = v352
	var v356 int64
	_ = v356
	var v362 int64
	_ = v362
	var v375 int32
	_ = v375
	v7 = int64(0)
	v15 = m.G0
	v17 = v15 + int32(-64)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v19-int32(2039)) < base.Ui32(int32(-70)) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
		v375 = int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v19 != int32(1969) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
			if v19 != int32(2038) {
				if v19 != int32(1970) {
					v98 = int32(31)
					v105 = v27 + v28*v98 + v19*int32(365) - v98
					if base.Ui32(int32(2)) < base.Ui32(v28) {
						v122 = v19
						v124 = v105
						v130 = base.I32_div_s(v28<<(uint(int32(2))%32)+int32(23), int32(-10))
						v133 = v122
						v134 = v27
						v136 = v124 + v130
						v137 = v7
					} else {
						v109 = v19
						v110 = v27
						v112 = v105
						v113 = v7
						v133 = v109 - int32(1)
						v134 = v110
						v136 = v112
						v137 = v113
					}
				} else {
					if v28 != int32(1) {
						v98 = int32(31)
						v105 = v27 + v28*v98 + v19*int32(365) - v98
						if base.Ui32(int32(2)) < base.Ui32(v28) {
							v122 = v19
							v124 = v105
							v130 = base.I32_div_s(v28<<(uint(int32(2))%32)+int32(23), int32(-10))
							v133 = v122
							v134 = v27
							v136 = v124 + v130
							v137 = v7
						} else {
							v109 = v19
							v110 = v27
							v112 = v105
							v113 = v7
							v133 = v109 - int32(1)
							v134 = v110
							v136 = v112
							v137 = v113
						}
					} else {
						v66 = base.B2i32(base.Ui32(v27) < base.Ui32(int32(11)))
						if base.Ui32(v27) < base.Ui32(int32(11)) {
							v67 = v27 + int32(2)
						} else {
							v67 = v27
						}
						if base.Ui32(v27) < base.Ui32(int32(11)) {
							v70 = int64(-2)
						} else {
							v70 = int64(0)
						}
						v84 = int32(1970)
						v85 = v67
						v86 = v70
						v87 = int32(31)
						v109 = v84
						v110 = v85
						v112 = v87 + v85 + v84*int32(365) - int32(31)
						v113 = v86 * int64(371085174374400) >> (uint(int64(32)) % 64)
						v133 = v109 - int32(1)
						v134 = v110
						v136 = v112
						v137 = v113
					}
				}
			} else {
				if v28 != int32(2) {
					if v19 != int32(1970) {
						v98 = int32(31)
						v105 = v27 + v28*v98 + v19*int32(365) - v98
						if base.Ui32(int32(2)) < base.Ui32(v28) {
							v122 = v19
							v124 = v105
							v130 = base.I32_div_s(v28<<(uint(int32(2))%32)+int32(23), int32(-10))
							v133 = v122
							v134 = v27
							v136 = v124 + v130
							v137 = v7
						} else {
							v109 = v19
							v110 = v27
							v112 = v105
							v113 = v7
							v133 = v109 - int32(1)
							v134 = v110
							v136 = v112
							v137 = v113
						}
					} else {
						if v28 != int32(1) {
							v98 = int32(31)
							v105 = v27 + v28*v98 + v19*int32(365) - v98
							if base.Ui32(int32(2)) < base.Ui32(v28) {
								v122 = v19
								v124 = v105
								v130 = base.I32_div_s(v28<<(uint(int32(2))%32)+int32(23), int32(-10))
								v133 = v122
								v134 = v27
								v136 = v124 + v130
								v137 = v7
							} else {
								v109 = v19
								v110 = v27
								v112 = v105
								v113 = v7
								v133 = v109 - int32(1)
								v134 = v110
								v136 = v112
								v137 = v113
							}
						} else {
							v66 = base.B2i32(base.Ui32(v27) < base.Ui32(int32(11)))
							if base.Ui32(v27) < base.Ui32(int32(11)) {
								v67 = v27 + int32(2)
							} else {
								v67 = v27
							}
							if base.Ui32(v27) < base.Ui32(int32(11)) {
								v70 = int64(-2)
							} else {
								v70 = int64(0)
							}
							v84 = int32(1970)
							v85 = v67
							v86 = v70
							v87 = int32(31)
							v109 = v84
							v110 = v85
							v112 = v87 + v85 + v84*int32(365) - int32(31)
							v113 = v86 * int64(371085174374400) >> (uint(int64(32)) % 64)
							v133 = v109 - int32(1)
							v134 = v110
							v136 = v112
							v137 = v113
						}
					}
				} else {
					v52 = base.B2i32(base.Ui32(int32(17)) < base.Ui32(v27))
					if base.Ui32(int32(17)) < base.Ui32(v27) {
						v53 = v27 - int32(2)
					} else {
						v53 = v27
					}
					if base.Ui32(int32(17)) < base.Ui32(v27) {
						v56 = int64(2)
					} else {
						v56 = int64(0)
					}
					v84 = int32(2038)
					v85 = v53
					v86 = v56
					v87 = int32(62)
					v109 = v84
					v110 = v85
					v112 = v87 + v85 + v84*int32(365) - int32(31)
					v113 = v86 * int64(371085174374400) >> (uint(int64(32)) % 64)
					v133 = v109 - int32(1)
					v134 = v110
					v136 = v112
					v137 = v113
				}
			}
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459100, 0, 4)))
			v146 = v25*int32(60) + v24
			v160 = base.I64_extend_i32_s(v139) + (base.I64_extend_i32_s(v26*int32(3600)) + base.I64_extend_i32_s(v146)) + base.I64_extend_i32_u(v136+int32(base.Ui32(v133)>>(uint(int32(2))%32))-int32(719543))*int64(86400) - int64(3600)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v160
			v165 = v15 + int32(-56)
			v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
			if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v167-int64(67908586878892801)) {
				v176 = int32(0)
				F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v176, v15+int32(-16))
				mBase = m.M
				v180 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 36, 4))))
				v182 = F___secs_to_tm(m, v167+v180, v165)
				mBase = m.M
				if v176 <= v182 {
				} else {
					v185 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = int32(61)
				}
			} else {
				v185 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = int32(61)
			}
			v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
			v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
			v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
			if v26 != v190 {
				v200 = int32(24)
				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
				v203 = v134 - v202
				if int32(1) < v203 {
					v208 = int32(-24)
				} else {
					v208 = v203 * v200
				}
				if v203 < int32(-1) {
					v211 = v200
				} else {
					v211 = v208
				}
				v213 = int32(3600)
				v215 = v24 - v188 + (v25-v189)*int32(60) + (v26-v190+v211)*v213
				v217 = v160 + base.I64_extend_i32_s(v215)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v217
				v221 = v139 + v215 + v213
				v225 = v15 + int32(-56)
				v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
				if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v227-int64(67908586878892801)) {
					v236 = int32(0)
					F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v236, v15+int32(-16))
					mBase = m.M
					v240 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 36, 4))))
					v242 = F___secs_to_tm(m, v227+v240, v225)
					mBase = m.M
					if v236 <= v242 {
					} else {
						v245 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
					}
				} else {
					v245 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
				}
				v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
				v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
				v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
				if v26 != v250 {
					v260 = int32(24)
					v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
					v263 = v134 - v262
					if int32(1) < v263 {
						v268 = int32(-24)
					} else {
						v268 = v263 * v260
					}
					if v263 < int32(-1) {
						v271 = v260
					} else {
						v271 = v268
					}
					v273 = int32(3600)
					v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
					v277 = v217 + base.I64_extend_i32_s(v275)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
					v281 = v221 + v275 + v273
					v285 = v15 + int32(-56)
					v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
					if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
						v296 = int32(0)
						F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
						mBase = m.M
						v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
						v302 = F___secs_to_tm(m, v287+v300, v285)
						mBase = m.M
						if v296 <= v302 {
						} else {
							v305 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
						}
					} else {
						v305 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
					}
					v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
					if v26 == v308 {
						v350 = v281
						v352 = v277
					} else {
						v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
						v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
						v318 = int32(24)
						v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
						v321 = v134 - v320
						if int32(1) < v321 {
							v326 = int32(-24)
						} else {
							v326 = v321 * v318
						}
						if v321 < int32(-1) {
							v329 = v318
						} else {
							v329 = v326
						}
						v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
						if v333 != int32(-3600) {
							if v333 != int32(3600) {
								v347 = v277
							} else {
								v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
							}
						} else {
							v347 = v277 - base.I64_extend_i32_u(v146)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
						v350 = v281
						v352 = v347
					}
				} else {
					if v249 != v25 {
						v260 = int32(24)
						v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
						v263 = v134 - v262
						if int32(1) < v263 {
							v268 = int32(-24)
						} else {
							v268 = v263 * v260
						}
						if v263 < int32(-1) {
							v271 = v260
						} else {
							v271 = v268
						}
						v273 = int32(3600)
						v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
						v277 = v217 + base.I64_extend_i32_s(v275)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
						v281 = v221 + v275 + v273
						v285 = v15 + int32(-56)
						v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
						if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
							v296 = int32(0)
							F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
							mBase = m.M
							v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
							v302 = F___secs_to_tm(m, v287+v300, v285)
							mBase = m.M
							if v296 <= v302 {
							} else {
								v305 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
							}
						} else {
							v305 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
						}
						v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
						if v26 == v308 {
							v350 = v281
							v352 = v277
						} else {
							v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
							v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
							v318 = int32(24)
							v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
							v321 = v134 - v320
							if int32(1) < v321 {
								v326 = int32(-24)
							} else {
								v326 = v321 * v318
							}
							if v321 < int32(-1) {
								v329 = v318
							} else {
								v329 = v326
							}
							v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
							if v333 != int32(-3600) {
								if v333 != int32(3600) {
									v347 = v277
								} else {
									v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
								}
							} else {
								v347 = v277 - base.I64_extend_i32_u(v146)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
							v350 = v281
							v352 = v347
						}
					} else {
						if v248 == v24 {
							v350 = v221
							v352 = v217
						} else {
							v260 = int32(24)
							v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
							v263 = v134 - v262
							if int32(1) < v263 {
								v268 = int32(-24)
							} else {
								v268 = v263 * v260
							}
							if v263 < int32(-1) {
								v271 = v260
							} else {
								v271 = v268
							}
							v273 = int32(3600)
							v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
							v277 = v217 + base.I64_extend_i32_s(v275)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
							v281 = v221 + v275 + v273
							v285 = v15 + int32(-56)
							v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
							if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
								v296 = int32(0)
								F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
								mBase = m.M
								v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
								v302 = F___secs_to_tm(m, v287+v300, v285)
								mBase = m.M
								if v296 <= v302 {
								} else {
									v305 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
								}
							} else {
								v305 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
							}
							v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
							if v26 == v308 {
								v350 = v281
								v352 = v277
							} else {
								v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
								v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
								v318 = int32(24)
								v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								v321 = v134 - v320
								if int32(1) < v321 {
									v326 = int32(-24)
								} else {
									v326 = v321 * v318
								}
								if v321 < int32(-1) {
									v329 = v318
								} else {
									v329 = v326
								}
								v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
								if v333 != int32(-3600) {
									if v333 != int32(3600) {
										v347 = v277
									} else {
										v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
									}
								} else {
									v347 = v277 - base.I64_extend_i32_u(v146)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
								v350 = v281
								v352 = v347
							}
						}
					}
				}
			} else {
				if v189 != v25 {
					v200 = int32(24)
					v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
					v203 = v134 - v202
					if int32(1) < v203 {
						v208 = int32(-24)
					} else {
						v208 = v203 * v200
					}
					if v203 < int32(-1) {
						v211 = v200
					} else {
						v211 = v208
					}
					v213 = int32(3600)
					v215 = v24 - v188 + (v25-v189)*int32(60) + (v26-v190+v211)*v213
					v217 = v160 + base.I64_extend_i32_s(v215)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v217
					v221 = v139 + v215 + v213
					v225 = v15 + int32(-56)
					v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
					if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v227-int64(67908586878892801)) {
						v236 = int32(0)
						F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v236, v15+int32(-16))
						mBase = m.M
						v240 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 36, 4))))
						v242 = F___secs_to_tm(m, v227+v240, v225)
						mBase = m.M
						if v236 <= v242 {
						} else {
							v245 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
						}
					} else {
						v245 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
					}
					v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
					v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
					if v26 != v250 {
						v260 = int32(24)
						v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
						v263 = v134 - v262
						if int32(1) < v263 {
							v268 = int32(-24)
						} else {
							v268 = v263 * v260
						}
						if v263 < int32(-1) {
							v271 = v260
						} else {
							v271 = v268
						}
						v273 = int32(3600)
						v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
						v277 = v217 + base.I64_extend_i32_s(v275)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
						v281 = v221 + v275 + v273
						v285 = v15 + int32(-56)
						v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
						if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
							v296 = int32(0)
							F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
							mBase = m.M
							v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
							v302 = F___secs_to_tm(m, v287+v300, v285)
							mBase = m.M
							if v296 <= v302 {
							} else {
								v305 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
							}
						} else {
							v305 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
						}
						v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
						if v26 == v308 {
							v350 = v281
							v352 = v277
						} else {
							v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
							v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
							v318 = int32(24)
							v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
							v321 = v134 - v320
							if int32(1) < v321 {
								v326 = int32(-24)
							} else {
								v326 = v321 * v318
							}
							if v321 < int32(-1) {
								v329 = v318
							} else {
								v329 = v326
							}
							v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
							if v333 != int32(-3600) {
								if v333 != int32(3600) {
									v347 = v277
								} else {
									v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
								}
							} else {
								v347 = v277 - base.I64_extend_i32_u(v146)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
							v350 = v281
							v352 = v347
						}
					} else {
						if v249 != v25 {
							v260 = int32(24)
							v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
							v263 = v134 - v262
							if int32(1) < v263 {
								v268 = int32(-24)
							} else {
								v268 = v263 * v260
							}
							if v263 < int32(-1) {
								v271 = v260
							} else {
								v271 = v268
							}
							v273 = int32(3600)
							v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
							v277 = v217 + base.I64_extend_i32_s(v275)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
							v281 = v221 + v275 + v273
							v285 = v15 + int32(-56)
							v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
							if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
								v296 = int32(0)
								F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
								mBase = m.M
								v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
								v302 = F___secs_to_tm(m, v287+v300, v285)
								mBase = m.M
								if v296 <= v302 {
								} else {
									v305 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
								}
							} else {
								v305 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
							}
							v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
							if v26 == v308 {
								v350 = v281
								v352 = v277
							} else {
								v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
								v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
								v318 = int32(24)
								v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								v321 = v134 - v320
								if int32(1) < v321 {
									v326 = int32(-24)
								} else {
									v326 = v321 * v318
								}
								if v321 < int32(-1) {
									v329 = v318
								} else {
									v329 = v326
								}
								v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
								if v333 != int32(-3600) {
									if v333 != int32(3600) {
										v347 = v277
									} else {
										v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
									}
								} else {
									v347 = v277 - base.I64_extend_i32_u(v146)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
								v350 = v281
								v352 = v347
							}
						} else {
							if v248 == v24 {
								v350 = v221
								v352 = v217
							} else {
								v260 = int32(24)
								v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								v263 = v134 - v262
								if int32(1) < v263 {
									v268 = int32(-24)
								} else {
									v268 = v263 * v260
								}
								if v263 < int32(-1) {
									v271 = v260
								} else {
									v271 = v268
								}
								v273 = int32(3600)
								v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
								v277 = v217 + base.I64_extend_i32_s(v275)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
								v281 = v221 + v275 + v273
								v285 = v15 + int32(-56)
								v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
								if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
									v296 = int32(0)
									F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
									mBase = m.M
									v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
									v302 = F___secs_to_tm(m, v287+v300, v285)
									mBase = m.M
									if v296 <= v302 {
									} else {
										v305 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
									}
								} else {
									v305 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
								}
								v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
								if v26 == v308 {
									v350 = v281
									v352 = v277
								} else {
									v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
									v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
									v318 = int32(24)
									v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									v321 = v134 - v320
									if int32(1) < v321 {
										v326 = int32(-24)
									} else {
										v326 = v321 * v318
									}
									if v321 < int32(-1) {
										v329 = v318
									} else {
										v329 = v326
									}
									v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
									if v333 != int32(-3600) {
										if v333 != int32(3600) {
											v347 = v277
										} else {
											v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
										}
									} else {
										v347 = v277 - base.I64_extend_i32_u(v146)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
									v350 = v281
									v352 = v347
								}
							}
						}
					}
				} else {
					if v188 == v24 {
						v350 = v139
						v352 = v160
					} else {
						v200 = int32(24)
						v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
						v203 = v134 - v202
						if int32(1) < v203 {
							v208 = int32(-24)
						} else {
							v208 = v203 * v200
						}
						if v203 < int32(-1) {
							v211 = v200
						} else {
							v211 = v208
						}
						v213 = int32(3600)
						v215 = v24 - v188 + (v25-v189)*int32(60) + (v26-v190+v211)*v213
						v217 = v160 + base.I64_extend_i32_s(v215)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v217
						v221 = v139 + v215 + v213
						v225 = v15 + int32(-56)
						v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
						if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v227-int64(67908586878892801)) {
							v236 = int32(0)
							F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v236, v15+int32(-16))
							mBase = m.M
							v240 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 36, 4))))
							v242 = F___secs_to_tm(m, v227+v240, v225)
							mBase = m.M
							if v236 <= v242 {
							} else {
								v245 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
							}
						} else {
							v245 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
						}
						v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
						v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
						v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
						if v26 != v250 {
							v260 = int32(24)
							v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
							v263 = v134 - v262
							if int32(1) < v263 {
								v268 = int32(-24)
							} else {
								v268 = v263 * v260
							}
							if v263 < int32(-1) {
								v271 = v260
							} else {
								v271 = v268
							}
							v273 = int32(3600)
							v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
							v277 = v217 + base.I64_extend_i32_s(v275)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
							v281 = v221 + v275 + v273
							v285 = v15 + int32(-56)
							v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
							if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
								v296 = int32(0)
								F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
								mBase = m.M
								v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
								v302 = F___secs_to_tm(m, v287+v300, v285)
								mBase = m.M
								if v296 <= v302 {
								} else {
									v305 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
								}
							} else {
								v305 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
							}
							v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
							if v26 == v308 {
								v350 = v281
								v352 = v277
							} else {
								v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
								v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
								v318 = int32(24)
								v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								v321 = v134 - v320
								if int32(1) < v321 {
									v326 = int32(-24)
								} else {
									v326 = v321 * v318
								}
								if v321 < int32(-1) {
									v329 = v318
								} else {
									v329 = v326
								}
								v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
								if v333 != int32(-3600) {
									if v333 != int32(3600) {
										v347 = v277
									} else {
										v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
									}
								} else {
									v347 = v277 - base.I64_extend_i32_u(v146)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
								v350 = v281
								v352 = v347
							}
						} else {
							if v249 != v25 {
								v260 = int32(24)
								v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								v263 = v134 - v262
								if int32(1) < v263 {
									v268 = int32(-24)
								} else {
									v268 = v263 * v260
								}
								if v263 < int32(-1) {
									v271 = v260
								} else {
									v271 = v268
								}
								v273 = int32(3600)
								v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
								v277 = v217 + base.I64_extend_i32_s(v275)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
								v281 = v221 + v275 + v273
								v285 = v15 + int32(-56)
								v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
								if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
									v296 = int32(0)
									F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
									mBase = m.M
									v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
									v302 = F___secs_to_tm(m, v287+v300, v285)
									mBase = m.M
									if v296 <= v302 {
									} else {
										v305 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
									}
								} else {
									v305 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
								}
								v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
								if v26 == v308 {
									v350 = v281
									v352 = v277
								} else {
									v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
									v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
									v318 = int32(24)
									v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									v321 = v134 - v320
									if int32(1) < v321 {
										v326 = int32(-24)
									} else {
										v326 = v321 * v318
									}
									if v321 < int32(-1) {
										v329 = v318
									} else {
										v329 = v326
									}
									v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
									if v333 != int32(-3600) {
										if v333 != int32(3600) {
											v347 = v277
										} else {
											v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
										}
									} else {
										v347 = v277 - base.I64_extend_i32_u(v146)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
									v350 = v281
									v352 = v347
								}
							} else {
								if v248 == v24 {
									v350 = v221
									v352 = v217
								} else {
									v260 = int32(24)
									v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									v263 = v134 - v262
									if int32(1) < v263 {
										v268 = int32(-24)
									} else {
										v268 = v263 * v260
									}
									if v263 < int32(-1) {
										v271 = v260
									} else {
										v271 = v268
									}
									v273 = int32(3600)
									v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
									v277 = v217 + base.I64_extend_i32_s(v275)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
									v281 = v221 + v275 + v273
									v285 = v15 + int32(-56)
									v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
									if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
										v296 = int32(0)
										F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
										mBase = m.M
										v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
										v302 = F___secs_to_tm(m, v287+v300, v285)
										mBase = m.M
										if v296 <= v302 {
										} else {
											v305 = m.G1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
										}
									} else {
										v305 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
									}
									v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
									if v26 == v308 {
										v350 = v281
										v352 = v277
									} else {
										v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
										v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
										v318 = int32(24)
										v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										v321 = v134 - v320
										if int32(1) < v321 {
											v326 = int32(-24)
										} else {
											v326 = v321 * v318
										}
										if v321 < int32(-1) {
											v329 = v318
										} else {
											v329 = v326
										}
										v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
										if v333 != int32(-3600) {
											if v333 != int32(3600) {
												v347 = v277
											} else {
												v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
											}
										} else {
											v347 = v277 - base.I64_extend_i32_u(v146)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
										v350 = v281
										v352 = v347
									}
								}
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v350
			v356 = v352 + v137
			if base.Ui64(int64(2147483648)) <= base.Ui64(v356) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
				v362 = int64(0)
			} else {
				v362 = v356
			}
			v375 = base.I32_wrap_i64(v362)
		} else {
			if base.Ui32(v28) < base.Ui32(int32(12)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
				v375 = int32(0)
			} else {
				if base.Ui32(int32(30)) < base.Ui32(v27) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
					if v28 != int32(12) {
						v122 = int32(1969)
						v124 = v27 + v28*int32(31) + int32(718654)
						v130 = base.I32_div_s(v28<<(uint(int32(2))%32)+int32(23), int32(-10))
						v133 = v122
						v134 = v27
						v136 = v124 + v130
						v137 = v7
					} else {
						if v27 != int32(31) {
							v122 = int32(1969)
							v124 = v27 + v28*int32(31) + int32(718654)
							v130 = base.I32_div_s(v28<<(uint(int32(2))%32)+int32(23), int32(-10))
							v133 = v122
							v134 = v27
							v136 = v124 + v130
							v137 = v7
						} else {
							v84 = int32(1970)
							v85 = int32(2)
							v86 = int64(-2)
							v87 = int32(31)
							v109 = v84
							v110 = v85
							v112 = v87 + v85 + v84*int32(365) - int32(31)
							v113 = v86 * int64(371085174374400) >> (uint(int64(32)) % 64)
							v133 = v109 - int32(1)
							v134 = v110
							v136 = v112
							v137 = v113
						}
					}
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459100, 0, 4)))
					v146 = v25*int32(60) + v24
					v160 = base.I64_extend_i32_s(v139) + (base.I64_extend_i32_s(v26*int32(3600)) + base.I64_extend_i32_s(v146)) + base.I64_extend_i32_u(v136+int32(base.Ui32(v133)>>(uint(int32(2))%32))-int32(719543))*int64(86400) - int64(3600)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v160
					v165 = v15 + int32(-56)
					v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
					if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v167-int64(67908586878892801)) {
						v176 = int32(0)
						F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v176, v15+int32(-16))
						mBase = m.M
						v180 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 36, 4))))
						v182 = F___secs_to_tm(m, v167+v180, v165)
						mBase = m.M
						if v176 <= v182 {
						} else {
							v185 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = int32(61)
						}
					} else {
						v185 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = int32(61)
					}
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
					v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
					if v26 != v190 {
						v200 = int32(24)
						v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
						v203 = v134 - v202
						if int32(1) < v203 {
							v208 = int32(-24)
						} else {
							v208 = v203 * v200
						}
						if v203 < int32(-1) {
							v211 = v200
						} else {
							v211 = v208
						}
						v213 = int32(3600)
						v215 = v24 - v188 + (v25-v189)*int32(60) + (v26-v190+v211)*v213
						v217 = v160 + base.I64_extend_i32_s(v215)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v217
						v221 = v139 + v215 + v213
						v225 = v15 + int32(-56)
						v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
						if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v227-int64(67908586878892801)) {
							v236 = int32(0)
							F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v236, v15+int32(-16))
							mBase = m.M
							v240 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 36, 4))))
							v242 = F___secs_to_tm(m, v227+v240, v225)
							mBase = m.M
							if v236 <= v242 {
							} else {
								v245 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
							}
						} else {
							v245 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
						}
						v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
						v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
						v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
						if v26 != v250 {
							v260 = int32(24)
							v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
							v263 = v134 - v262
							if int32(1) < v263 {
								v268 = int32(-24)
							} else {
								v268 = v263 * v260
							}
							if v263 < int32(-1) {
								v271 = v260
							} else {
								v271 = v268
							}
							v273 = int32(3600)
							v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
							v277 = v217 + base.I64_extend_i32_s(v275)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
							v281 = v221 + v275 + v273
							v285 = v15 + int32(-56)
							v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
							if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
								v296 = int32(0)
								F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
								mBase = m.M
								v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
								v302 = F___secs_to_tm(m, v287+v300, v285)
								mBase = m.M
								if v296 <= v302 {
								} else {
									v305 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
								}
							} else {
								v305 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
							}
							v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
							if v26 == v308 {
								v350 = v281
								v352 = v277
							} else {
								v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
								v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
								v318 = int32(24)
								v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								v321 = v134 - v320
								if int32(1) < v321 {
									v326 = int32(-24)
								} else {
									v326 = v321 * v318
								}
								if v321 < int32(-1) {
									v329 = v318
								} else {
									v329 = v326
								}
								v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
								if v333 != int32(-3600) {
									if v333 != int32(3600) {
										v347 = v277
									} else {
										v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
									}
								} else {
									v347 = v277 - base.I64_extend_i32_u(v146)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
								v350 = v281
								v352 = v347
							}
						} else {
							if v249 != v25 {
								v260 = int32(24)
								v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								v263 = v134 - v262
								if int32(1) < v263 {
									v268 = int32(-24)
								} else {
									v268 = v263 * v260
								}
								if v263 < int32(-1) {
									v271 = v260
								} else {
									v271 = v268
								}
								v273 = int32(3600)
								v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
								v277 = v217 + base.I64_extend_i32_s(v275)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
								v281 = v221 + v275 + v273
								v285 = v15 + int32(-56)
								v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
								if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
									v296 = int32(0)
									F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
									mBase = m.M
									v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
									v302 = F___secs_to_tm(m, v287+v300, v285)
									mBase = m.M
									if v296 <= v302 {
									} else {
										v305 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
									}
								} else {
									v305 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
								}
								v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
								if v26 == v308 {
									v350 = v281
									v352 = v277
								} else {
									v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
									v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
									v318 = int32(24)
									v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									v321 = v134 - v320
									if int32(1) < v321 {
										v326 = int32(-24)
									} else {
										v326 = v321 * v318
									}
									if v321 < int32(-1) {
										v329 = v318
									} else {
										v329 = v326
									}
									v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
									if v333 != int32(-3600) {
										if v333 != int32(3600) {
											v347 = v277
										} else {
											v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
										}
									} else {
										v347 = v277 - base.I64_extend_i32_u(v146)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
									v350 = v281
									v352 = v347
								}
							} else {
								if v248 == v24 {
									v350 = v221
									v352 = v217
								} else {
									v260 = int32(24)
									v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									v263 = v134 - v262
									if int32(1) < v263 {
										v268 = int32(-24)
									} else {
										v268 = v263 * v260
									}
									if v263 < int32(-1) {
										v271 = v260
									} else {
										v271 = v268
									}
									v273 = int32(3600)
									v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
									v277 = v217 + base.I64_extend_i32_s(v275)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
									v281 = v221 + v275 + v273
									v285 = v15 + int32(-56)
									v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
									if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
										v296 = int32(0)
										F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
										mBase = m.M
										v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
										v302 = F___secs_to_tm(m, v287+v300, v285)
										mBase = m.M
										if v296 <= v302 {
										} else {
											v305 = m.G1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
										}
									} else {
										v305 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
									}
									v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
									if v26 == v308 {
										v350 = v281
										v352 = v277
									} else {
										v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
										v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
										v318 = int32(24)
										v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										v321 = v134 - v320
										if int32(1) < v321 {
											v326 = int32(-24)
										} else {
											v326 = v321 * v318
										}
										if v321 < int32(-1) {
											v329 = v318
										} else {
											v329 = v326
										}
										v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
										if v333 != int32(-3600) {
											if v333 != int32(3600) {
												v347 = v277
											} else {
												v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
											}
										} else {
											v347 = v277 - base.I64_extend_i32_u(v146)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
										v350 = v281
										v352 = v347
									}
								}
							}
						}
					} else {
						if v189 != v25 {
							v200 = int32(24)
							v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
							v203 = v134 - v202
							if int32(1) < v203 {
								v208 = int32(-24)
							} else {
								v208 = v203 * v200
							}
							if v203 < int32(-1) {
								v211 = v200
							} else {
								v211 = v208
							}
							v213 = int32(3600)
							v215 = v24 - v188 + (v25-v189)*int32(60) + (v26-v190+v211)*v213
							v217 = v160 + base.I64_extend_i32_s(v215)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v217
							v221 = v139 + v215 + v213
							v225 = v15 + int32(-56)
							v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
							if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v227-int64(67908586878892801)) {
								v236 = int32(0)
								F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v236, v15+int32(-16))
								mBase = m.M
								v240 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 36, 4))))
								v242 = F___secs_to_tm(m, v227+v240, v225)
								mBase = m.M
								if v236 <= v242 {
								} else {
									v245 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
								}
							} else {
								v245 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
							}
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
							v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
							v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
							if v26 != v250 {
								v260 = int32(24)
								v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								v263 = v134 - v262
								if int32(1) < v263 {
									v268 = int32(-24)
								} else {
									v268 = v263 * v260
								}
								if v263 < int32(-1) {
									v271 = v260
								} else {
									v271 = v268
								}
								v273 = int32(3600)
								v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
								v277 = v217 + base.I64_extend_i32_s(v275)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
								v281 = v221 + v275 + v273
								v285 = v15 + int32(-56)
								v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
								if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
									v296 = int32(0)
									F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
									mBase = m.M
									v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
									v302 = F___secs_to_tm(m, v287+v300, v285)
									mBase = m.M
									if v296 <= v302 {
									} else {
										v305 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
									}
								} else {
									v305 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
								}
								v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
								if v26 == v308 {
									v350 = v281
									v352 = v277
								} else {
									v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
									v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
									v318 = int32(24)
									v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									v321 = v134 - v320
									if int32(1) < v321 {
										v326 = int32(-24)
									} else {
										v326 = v321 * v318
									}
									if v321 < int32(-1) {
										v329 = v318
									} else {
										v329 = v326
									}
									v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
									if v333 != int32(-3600) {
										if v333 != int32(3600) {
											v347 = v277
										} else {
											v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
										}
									} else {
										v347 = v277 - base.I64_extend_i32_u(v146)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
									v350 = v281
									v352 = v347
								}
							} else {
								if v249 != v25 {
									v260 = int32(24)
									v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									v263 = v134 - v262
									if int32(1) < v263 {
										v268 = int32(-24)
									} else {
										v268 = v263 * v260
									}
									if v263 < int32(-1) {
										v271 = v260
									} else {
										v271 = v268
									}
									v273 = int32(3600)
									v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
									v277 = v217 + base.I64_extend_i32_s(v275)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
									v281 = v221 + v275 + v273
									v285 = v15 + int32(-56)
									v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
									if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
										v296 = int32(0)
										F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
										mBase = m.M
										v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
										v302 = F___secs_to_tm(m, v287+v300, v285)
										mBase = m.M
										if v296 <= v302 {
										} else {
											v305 = m.G1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
										}
									} else {
										v305 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
									}
									v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
									if v26 == v308 {
										v350 = v281
										v352 = v277
									} else {
										v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
										v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
										v318 = int32(24)
										v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										v321 = v134 - v320
										if int32(1) < v321 {
											v326 = int32(-24)
										} else {
											v326 = v321 * v318
										}
										if v321 < int32(-1) {
											v329 = v318
										} else {
											v329 = v326
										}
										v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
										if v333 != int32(-3600) {
											if v333 != int32(3600) {
												v347 = v277
											} else {
												v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
											}
										} else {
											v347 = v277 - base.I64_extend_i32_u(v146)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
										v350 = v281
										v352 = v347
									}
								} else {
									if v248 == v24 {
										v350 = v221
										v352 = v217
									} else {
										v260 = int32(24)
										v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										v263 = v134 - v262
										if int32(1) < v263 {
											v268 = int32(-24)
										} else {
											v268 = v263 * v260
										}
										if v263 < int32(-1) {
											v271 = v260
										} else {
											v271 = v268
										}
										v273 = int32(3600)
										v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
										v277 = v217 + base.I64_extend_i32_s(v275)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
										v281 = v221 + v275 + v273
										v285 = v15 + int32(-56)
										v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
										if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
											v296 = int32(0)
											F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
											mBase = m.M
											v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
											v302 = F___secs_to_tm(m, v287+v300, v285)
											mBase = m.M
											if v296 <= v302 {
											} else {
												v305 = m.G1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
											}
										} else {
											v305 = m.G1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
										}
										v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
										if v26 == v308 {
											v350 = v281
											v352 = v277
										} else {
											v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
											v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
											v318 = int32(24)
											v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
											v321 = v134 - v320
											if int32(1) < v321 {
												v326 = int32(-24)
											} else {
												v326 = v321 * v318
											}
											if v321 < int32(-1) {
												v329 = v318
											} else {
												v329 = v326
											}
											v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
											if v333 != int32(-3600) {
												if v333 != int32(3600) {
													v347 = v277
												} else {
													v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
												}
											} else {
												v347 = v277 - base.I64_extend_i32_u(v146)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
											v350 = v281
											v352 = v347
										}
									}
								}
							}
						} else {
							if v188 == v24 {
								v350 = v139
								v352 = v160
							} else {
								v200 = int32(24)
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								v203 = v134 - v202
								if int32(1) < v203 {
									v208 = int32(-24)
								} else {
									v208 = v203 * v200
								}
								if v203 < int32(-1) {
									v211 = v200
								} else {
									v211 = v208
								}
								v213 = int32(3600)
								v215 = v24 - v188 + (v25-v189)*int32(60) + (v26-v190+v211)*v213
								v217 = v160 + base.I64_extend_i32_s(v215)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v217
								v221 = v139 + v215 + v213
								v225 = v15 + int32(-56)
								v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
								if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v227-int64(67908586878892801)) {
									v236 = int32(0)
									F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v236, v15+int32(-16))
									mBase = m.M
									v240 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 36, 4))))
									v242 = F___secs_to_tm(m, v227+v240, v225)
									mBase = m.M
									if v236 <= v242 {
									} else {
										v245 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
									}
								} else {
									v245 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(61)
								}
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
								v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
								v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
								if v26 != v250 {
									v260 = int32(24)
									v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									v263 = v134 - v262
									if int32(1) < v263 {
										v268 = int32(-24)
									} else {
										v268 = v263 * v260
									}
									if v263 < int32(-1) {
										v271 = v260
									} else {
										v271 = v268
									}
									v273 = int32(3600)
									v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
									v277 = v217 + base.I64_extend_i32_s(v275)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
									v281 = v221 + v275 + v273
									v285 = v15 + int32(-56)
									v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
									if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
										v296 = int32(0)
										F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
										mBase = m.M
										v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
										v302 = F___secs_to_tm(m, v287+v300, v285)
										mBase = m.M
										if v296 <= v302 {
										} else {
											v305 = m.G1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
										}
									} else {
										v305 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
									}
									v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
									if v26 == v308 {
										v350 = v281
										v352 = v277
									} else {
										v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
										v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
										v318 = int32(24)
										v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										v321 = v134 - v320
										if int32(1) < v321 {
											v326 = int32(-24)
										} else {
											v326 = v321 * v318
										}
										if v321 < int32(-1) {
											v329 = v318
										} else {
											v329 = v326
										}
										v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
										if v333 != int32(-3600) {
											if v333 != int32(3600) {
												v347 = v277
											} else {
												v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
											}
										} else {
											v347 = v277 - base.I64_extend_i32_u(v146)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
										v350 = v281
										v352 = v347
									}
								} else {
									if v249 != v25 {
										v260 = int32(24)
										v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										v263 = v134 - v262
										if int32(1) < v263 {
											v268 = int32(-24)
										} else {
											v268 = v263 * v260
										}
										if v263 < int32(-1) {
											v271 = v260
										} else {
											v271 = v268
										}
										v273 = int32(3600)
										v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
										v277 = v217 + base.I64_extend_i32_s(v275)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
										v281 = v221 + v275 + v273
										v285 = v15 + int32(-56)
										v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
										if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
											v296 = int32(0)
											F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
											mBase = m.M
											v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
											v302 = F___secs_to_tm(m, v287+v300, v285)
											mBase = m.M
											if v296 <= v302 {
											} else {
												v305 = m.G1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
											}
										} else {
											v305 = m.G1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
										}
										v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
										if v26 == v308 {
											v350 = v281
											v352 = v277
										} else {
											v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
											v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
											v318 = int32(24)
											v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
											v321 = v134 - v320
											if int32(1) < v321 {
												v326 = int32(-24)
											} else {
												v326 = v321 * v318
											}
											if v321 < int32(-1) {
												v329 = v318
											} else {
												v329 = v326
											}
											v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
											if v333 != int32(-3600) {
												if v333 != int32(3600) {
													v347 = v277
												} else {
													v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
												}
											} else {
												v347 = v277 - base.I64_extend_i32_u(v146)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
											v350 = v281
											v352 = v347
										}
									} else {
										if v248 == v24 {
											v350 = v221
											v352 = v217
										} else {
											v260 = int32(24)
											v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
											v263 = v134 - v262
											if int32(1) < v263 {
												v268 = int32(-24)
											} else {
												v268 = v263 * v260
											}
											if v263 < int32(-1) {
												v271 = v260
											} else {
												v271 = v268
											}
											v273 = int32(3600)
											v275 = v24 - v248 + (v25-v249)*int32(60) + (v26-v250+v271)*v273
											v277 = v217 + base.I64_extend_i32_s(v275)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 8))) = v277
											v281 = v221 + v275 + v273
											v285 = v15 + int32(-56)
											v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-8))), 0, 8)))
											if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v287-int64(67908586878892801)) {
												v296 = int32(0)
												F___secs_to_zone(m, v15+int32(-24), v15+int32(-20), v296, v15+int32(-16))
												mBase = m.M
												v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 36, 4))))
												v302 = F___secs_to_tm(m, v287+v300, v285)
												mBase = m.M
												if v296 <= v302 {
												} else {
													v305 = m.G1
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
												}
											} else {
												v305 = m.G1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4))) = int32(61)
											}
											v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
											if v26 == v308 {
												v350 = v281
												v352 = v277
											} else {
												v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
												v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
												v318 = int32(24)
												v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
												v321 = v134 - v320
												if int32(1) < v321 {
													v326 = int32(-24)
												} else {
													v326 = v321 * v318
												}
												if v321 < int32(-1) {
													v329 = v318
												} else {
													v329 = v326
												}
												v333 = v24 - v310 + (v25-v312)*int32(60) + (v26-v308+v329)*int32(3600)
												if v333 != int32(-3600) {
													if v333 != int32(3600) {
														v347 = v277
													} else {
														v347 = v277 + base.I64_extend_i32_u(v25*int32(-60)-v24+int32(3600))
													}
												} else {
													v347 = v277 - base.I64_extend_i32_u(v146)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1299)
												v350 = v281
												v352 = v347
											}
										}
									}
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v350
					v356 = v352 + v137
					if base.Ui64(int64(2147483648)) <= base.Ui64(v356) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
						v362 = int64(0)
					} else {
						v362 = v356
					}
					v375 = base.I32_wrap_i64(v362)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1264)
					v375 = int32(0)
				}
			}
		}
	}
	m.G0 = v17 - int32(-64)
	return v375
}
func F_my_uncompress(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v46 int32
	_ = v46
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v12 != 0 {
		v13 = int32(1)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895600, 0, 4)))
		v17 = F_my_malloc(m, v12, int32(16))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v46 = v13
				m.G0 = v10 + int32(16)
				return v46
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v23
				v27 = F_uncompress(m, v17, v10+int32(12), l0, l1)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v29
					if v27 != 0 {
						F_my_free(m, v17)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							v46 = v13
							m.G0 = v10 + int32(16)
							return v46
						}
					} else {
						if v29 != 0 {
							base.MemoryCopy(m, l0, v17, v29)
						} else {
						}
						F_my_free(m, v17)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							v46 = int32(0)
							m.G0 = v10 + int32(16)
							return v46
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l1
		v46 = int32(0)
		m.G0 = v10 + int32(16)
		return v46
	}
}
func F_my_uni_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	v2 = l1
	if base.Ui32(v2) <= base.Ui32(int32(65535)) {
		if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
			return int32(-102)
		} else {
			if v2&int32(63488) == int32(55296) {
				return int32(0)
			} else {
				v18 = int32(8)
				v24 = v2<<(uint(v18)%32) | int32(base.Ui32(v2&int32(65280))>>(uint(v18)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v24)
				return int32(2)
			}
		}
	} else {
		if base.Ui32(int32(1114111)) < base.Ui32(v2) {
			return int32(0)
		} else {
			if base.Ui32(l3) < base.Ui32(l2+int32(4)) {
				return int32(-104)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v2)
				v39 = v2 - int32(65536)
				v41 = int32(base.Ui32(v39) >> (uint(int32(10)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v41)
				v48 = int32(base.Ui32(v2)>>(uint(int32(8))%32))&int32(3) | int32(220)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v48)
				v53 = int32(base.Ui32(v39)>>(uint(int32(18))%32)) | int32(216)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v53)
				return int32(4)
			}
		}
	}
}
func F_my_utf32_uni(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	if base.Ui32(l2+int32(4)) <= base.Ui32(l3) {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v20 = v14<<(uint(int32(16))%32) | v17<<(uint(int32(24))%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9 | v10<<(uint(int32(8))%32) | v20
		if base.Ui32(v20) <= base.Ui32(int32(1114111)) {
			v27 = int32(4)
		} else {
			v27 = int32(0)
		}
		v29 = v27
	} else {
		v29 = int32(-104)
	}
	return v29
}
func F_my_uuid(m *base.Module, l0 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v26 int64
	_ = v26
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v57 int64
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 float64
	_ = v79
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v109 int64
	_ = v109
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v123 int64
	_ = v123
	var v131 int64
	_ = v131
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v147 int64
	_ = v147
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v160 int32
	_ = v160
	var v162 int64
	_ = v162
	var v165 int64
	_ = v165
	var v171 int32
	_ = v171
	var v211 int32
	_ = v211
	var v215 int64
	_ = v215
	v7 = F___pthread_mutex_lock(m, int32(19001304))
	mBase = m.M
	v11 = m.G0
	v12 = int32(16)
	v13 = v11 - v12
	m.G0 = v13
	v16 = F___clock_gettime(m, int32(1), v13)
	mBase = m.M
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
	v18 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
	m.G0 = v13 + v12
	v26 = base.I64_div_u_s(v18+v17*int64(1000000000), int64(100))
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001264, 0, 8)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001272, 0, 4)))
	v33 = v26 + v28 + base.I64_extend_i32_u(v31)
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001336, 0, 8)))
	if base.Ui64(v35) < base.Ui64(v33) {
		if v31 == int32(0) {
			v165 = v33
		} else {
			v42 = base.I32_wrap_i64(v33 + (v35 ^ int64(-1)))
			if base.Ui32(v31) < base.Ui32(v42) {
				v44 = v31
			} else {
				v44 = v42
			}
			v160 = v31 - v44
			v162 = v33 - base.I64_extend_i32_u(v44)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001272, 0, 4))) = v160
			v165 = v162
		}
	} else {
		if v33 == v35 {
			v51 = v31 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001272, 0, 4))) = v51
			v57 = v33 + base.I64_extend_i32_u(base.B2i32(v51 != int32(0)))
		} else {
			v57 = v33
		}
		if base.Ui64(v35) < base.Ui64(v57) {
			v165 = v57
		} else {
			v61 = int32(19001280)
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001280, 4, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001280, 0, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001280, 8, 4)))
			v71 = base.I32_rem_u_s(v65+v66*int32(3), v70)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001280, 0, 4))) = v71
			v76 = base.I32_rem_u_s(v71+v65+int32(33), v70)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001280, 4, 4))) = v76
			v79 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 19001280, 16, 8)))
			v83 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v71), v79), float64(16383)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001249, 0, 1))) = uint8(v83)
			v89 = int32(base.Ui32(v83)>>(uint(int32(8))%32)) | int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001248, 0, 1))) = uint8(v89)
			v95 = m.G0
			v96 = int32(16)
			v97 = v95 - v96
			m.G0 = v97
			v100 = F___clock_gettime(m, int32(0), v97)
			mBase = m.M
			v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 8)))
			v102 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4))))
			m.G0 = v97 + v96
			v109 = base.I64_div_u_s(v102, int64(1000))
			v116 = m.G0
			v117 = int32(16)
			v118 = v116 - v117
			m.G0 = v118
			v121 = F___clock_gettime(m, int32(1), v118)
			mBase = m.M
			v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8)))
			v123 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4))))
			m.G0 = v118 + v117
			v131 = base.I64_div_u_s(v123+v122*int64(1000000000), int64(100))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001264, 0, 8))) = (v101*int64(1000000)+v109)*int64(10) - v131 + int64(122192928000000000)
			v140 = m.G0
			v141 = int32(16)
			v142 = v140 - v141
			m.G0 = v142
			v145 = F___clock_gettime(m, int32(1), v142)
			mBase = m.M
			v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
			v147 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4))))
			m.G0 = v142 + v141
			v155 = base.I64_div_u_s(v147+v146*int64(1000000000), int64(100))
			v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001264, 0, 8)))
			v160 = int32(0)
			v162 = v155 + v157
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001272, 0, 4))) = v160
			v165 = v162
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001336, 0, 8))) = v165
	v171 = F___pthread_mutex_unlock(m, int32(19001304))
	mBase = m.M
	v211 = int32(0)
	__sv9, __sv9__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v165) >> (uint(int64(24)) % 64))))
	__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v165)>>(uint(int64(16))%64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v165)>>(uint(int64(8))%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(3), base.I32_wrap_i64(v165))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(4), base.I32_wrap_i64(int64(base.Ui64(v165)>>(uint(int64(40))%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(5), base.I32_wrap_i64(int64(base.Ui64(v165)>>(uint(int64(32))%64))))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(6), base.I32_wrap_i64(int64(base.Ui64(v165)>>(uint(int64(56))%64))))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(7), base.I32_wrap_i64(int64(base.Ui64(v165)>>(uint(int64(48))%64))))
	__sv1, __sv1__h = base.Simd_p_v128_or(__sv2, __sv2__h, 0x10000000000000, 0x0)
	base.Simd_p_v128_store64_lane(m, l0, v211, v211, __sv1, __sv1__h)
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001248, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v215
	return
}
func F_my_weight_mb3_utf8mb3_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v8 = int32(128)
	v10 = int32(6)
	v12 = l0<<(uint(int32(12))%32)&int32(61440) | (l1^v8)<<(uint(v10)%32)
	v15 = v12 | (l2 ^ v8)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v12)>>(uint(v10)%32))&int32(1020))), 18129440, 4)))
	if v20 != 0 {
		v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v15&int32(255)<<(uint(int32(1))%32))), 0, 2))))
		v27 = v26
	} else {
		v27 = v15
	}
	return v27
}
