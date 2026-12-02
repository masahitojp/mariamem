package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__my_b_cache_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v193 int32
	_ = v193
	v4 = int32(0)
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v15 = v10 + base.I64_extend_i32_u(v11-v12)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v16 == v4 {
		v59 = base.I32_wrap_i64(v15) & int32(4095)
		if base.Ui32(int32(8192)-v59) <= base.Ui32(l2) {
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			if base.Ui64(v62) <= base.Ui64(v15) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 8))) = int64(1)
				return int32(1)
			} else {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
				v71 = l2&int32(-4096) - v59
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				v73 = F_my_read(m, v68, l1, v71, v72)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return int32(0)
				} else {
					if v73 != v71 {
						v76 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v73
						return v76
					} else {
						v86 = l1 + v71
						v87 = l2 - v71
						v88 = int32(0)
						v89 = v71
						v90 = v15 + base.I64_extend_i32_u(v71)
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
						v92 = v91 - v88
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
						if v93 != int32(4) {
							v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
							v97 = v96 - v90
							v98 = base.I64_extend_i32_u(v92)
							if base.Ui64(v97) < base.Ui64(v98) {
								v100 = v97
							} else {
								v100 = v98
							}
							v102 = base.I32_wrap_i64(v100)
						} else {
							v102 = v92
						}
						if v102 == int32(0) {
							if v87 == int32(0) {
								v164 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v164
								if v89 == v164 {
									v193 = v164
								} else {
									v172 = v164
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
									v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v179 + v172
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v87 + v179
									v184 = int32(0)
									if v87 == v184 {
										v193 = v184
									} else {
										if v87 == int32(0) {
											v193 = v184
										} else {
											base.MemoryCopy(m, v86, v179, v87)
											v193 = v184
										}
									}
								}
								return v193
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v89
								return int32(1)
							}
						} else {
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
							if v112 == int32(0) {
							} else {
								if l0 == v112 {
								} else {
									v119 = v112
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 132, 4))) = int32(1)
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 128, 4)))
										if v127 != l0 {
											v119 = v127
											continue
										} else {
											break
										}
										break
									}
								}
							}
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							v141 = F_my_read(m, v138, v139, v102, v140)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								if base.Ui32(v141) < base.Ui32(v87) {
									v147 = base.B2i32(v141 == int32(-1))
									if v141 == int32(-1) {
									} else {
										if v141 == int32(0) {
										} else {
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											base.MemoryCopy(m, v86, v150, v141)
										}
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v155
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v155
									if v141 == int32(-1) {
										v160 = int32(-1)
									} else {
										v160 = v141 + v89
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v160
									return int32(1)
								} else {
									if v141 == int32(-1) {
										v147 = base.B2i32(v141 == int32(-1))
										if v141 == int32(-1) {
										} else {
											if v141 == int32(0) {
											} else {
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												base.MemoryCopy(m, v86, v150, v141)
											}
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v155
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v155
										if v141 == int32(-1) {
											v160 = int32(-1)
										} else {
											v160 = v141 + v89
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v160
										return int32(1)
									} else {
										v172 = v141
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
										v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v179 + v172
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v87 + v179
										v184 = int32(0)
										if v87 == v184 {
											v193 = v184
										} else {
											if v87 == int32(0) {
												v193 = v184
											} else {
												base.MemoryCopy(m, v86, v179, v87)
												v193 = v184
											}
										}
										return v193
									}
								}
							}
						}
					}
				}
			}
		} else {
			v86 = l1
			v87 = l2
			v88 = v59
			v89 = v4
			v90 = v15
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			v92 = v91 - v88
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			if v93 != int32(4) {
				v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
				v97 = v96 - v90
				v98 = base.I64_extend_i32_u(v92)
				if base.Ui64(v97) < base.Ui64(v98) {
					v100 = v97
				} else {
					v100 = v98
				}
				v102 = base.I32_wrap_i64(v100)
			} else {
				v102 = v92
			}
			if v102 == int32(0) {
				if v87 == int32(0) {
					v164 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v164
					if v89 == v164 {
						v193 = v164
					} else {
						v172 = v164
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
						v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v179 + v172
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v87 + v179
						v184 = int32(0)
						if v87 == v184 {
							v193 = v184
						} else {
							if v87 == int32(0) {
								v193 = v184
							} else {
								base.MemoryCopy(m, v86, v179, v87)
								v193 = v184
							}
						}
					}
					return v193
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v89
					return int32(1)
				}
			} else {
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
				if v112 == int32(0) {
				} else {
					if l0 == v112 {
					} else {
						v119 = v112
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 132, 4))) = int32(1)
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 128, 4)))
							if v127 != l0 {
								v119 = v127
								continue
							} else {
								break
							}
							break
						}
					}
				}
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				v141 = F_my_read(m, v138, v139, v102, v140)
				mBase = m.M
				v142 = m.ExcPending
				if v142 != 0 {
					return int32(0)
				} else {
					if base.Ui32(v141) < base.Ui32(v87) {
						v147 = base.B2i32(v141 == int32(-1))
						if v141 == int32(-1) {
						} else {
							if v141 == int32(0) {
							} else {
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								base.MemoryCopy(m, v86, v150, v141)
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v155
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v155
						if v141 == int32(-1) {
							v160 = int32(-1)
						} else {
							v160 = v141 + v89
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v160
						return int32(1)
					} else {
						if v141 == int32(-1) {
							v147 = base.B2i32(v141 == int32(-1))
							if v141 == int32(-1) {
							} else {
								if v141 == int32(0) {
								} else {
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									base.MemoryCopy(m, v86, v150, v141)
								}
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
							v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v155
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v155
							if v141 == int32(-1) {
								v160 = int32(-1)
							} else {
								v160 = v141 + v89
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v160
							return int32(1)
						} else {
							v172 = v141
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
							v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v179 + v172
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v87 + v179
							v184 = int32(0)
							if v87 == v184 {
								v193 = v184
							} else {
								if v87 == int32(0) {
									v193 = v184
								} else {
									base.MemoryCopy(m, v86, v179, v87)
									v193 = v184
								}
							}
							return v193
						}
					}
				}
			}
		}
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
		v20 = int32(0)
		v22 = F_my_seek(m, v19, v15, v20, v20)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22 == int64(-1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
				return int32(1)
			} else {
				v28 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v28
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
				if v30 == v28 {
				} else {
					if l0 == v30 {
					} else {
						v37 = v30
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 132, 4))) = int32(1)
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 128, 4)))
							if v45 != l0 {
								v37 = v45
								continue
							} else {
								break
							}
							break
						}
					}
				}
				v59 = base.I32_wrap_i64(v15) & int32(4095)
				if base.Ui32(int32(8192)-v59) <= base.Ui32(l2) {
					v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					if base.Ui64(v62) <= base.Ui64(v15) {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 8))) = int64(1)
						return int32(1)
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
						v71 = l2&int32(-4096) - v59
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v73 = F_my_read(m, v68, l1, v71, v72)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							if v73 != v71 {
								v76 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v76
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v73
								return v76
							} else {
								v86 = l1 + v71
								v87 = l2 - v71
								v88 = int32(0)
								v89 = v71
								v90 = v15 + base.I64_extend_i32_u(v71)
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
								v92 = v91 - v88
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
								if v93 != int32(4) {
									v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
									v97 = v96 - v90
									v98 = base.I64_extend_i32_u(v92)
									if base.Ui64(v97) < base.Ui64(v98) {
										v100 = v97
									} else {
										v100 = v98
									}
									v102 = base.I32_wrap_i64(v100)
								} else {
									v102 = v92
								}
								if v102 == int32(0) {
									if v87 == int32(0) {
										v164 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v164
										if v89 == v164 {
											v193 = v164
										} else {
											v172 = v164
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
											v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v179 + v172
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v87 + v179
											v184 = int32(0)
											if v87 == v184 {
												v193 = v184
											} else {
												if v87 == int32(0) {
													v193 = v184
												} else {
													base.MemoryCopy(m, v86, v179, v87)
													v193 = v184
												}
											}
										}
										return v193
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v89
										return int32(1)
									}
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
									if v112 == int32(0) {
									} else {
										if l0 == v112 {
										} else {
											v119 = v112
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 132, 4))) = int32(1)
												v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 128, 4)))
												if v127 != l0 {
													v119 = v127
													continue
												} else {
													break
												}
												break
											}
										}
									}
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
									v141 = F_my_read(m, v138, v139, v102, v140)
									mBase = m.M
									v142 = m.ExcPending
									if v142 != 0 {
										return int32(0)
									} else {
										if base.Ui32(v141) < base.Ui32(v87) {
											v147 = base.B2i32(v141 == int32(-1))
											if v141 == int32(-1) {
											} else {
												if v141 == int32(0) {
												} else {
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													base.MemoryCopy(m, v86, v150, v141)
												}
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
											v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v155
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v155
											if v141 == int32(-1) {
												v160 = int32(-1)
											} else {
												v160 = v141 + v89
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v160
											return int32(1)
										} else {
											if v141 == int32(-1) {
												v147 = base.B2i32(v141 == int32(-1))
												if v141 == int32(-1) {
												} else {
													if v141 == int32(0) {
													} else {
														v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
														base.MemoryCopy(m, v86, v150, v141)
													}
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
												v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v155
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v155
												if v141 == int32(-1) {
													v160 = int32(-1)
												} else {
													v160 = v141 + v89
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v160
												return int32(1)
											} else {
												v172 = v141
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
												v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v179 + v172
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v87 + v179
												v184 = int32(0)
												if v87 == v184 {
													v193 = v184
												} else {
													if v87 == int32(0) {
														v193 = v184
													} else {
														base.MemoryCopy(m, v86, v179, v87)
														v193 = v184
													}
												}
												return v193
											}
										}
									}
								}
							}
						}
					}
				} else {
					v86 = l1
					v87 = l2
					v88 = v59
					v89 = v4
					v90 = v15
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
					v92 = v91 - v88
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
					if v93 != int32(4) {
						v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						v97 = v96 - v90
						v98 = base.I64_extend_i32_u(v92)
						if base.Ui64(v97) < base.Ui64(v98) {
							v100 = v97
						} else {
							v100 = v98
						}
						v102 = base.I32_wrap_i64(v100)
					} else {
						v102 = v92
					}
					if v102 == int32(0) {
						if v87 == int32(0) {
							v164 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v164
							if v89 == v164 {
								v193 = v164
							} else {
								v172 = v164
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
								v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v179 + v172
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v87 + v179
								v184 = int32(0)
								if v87 == v184 {
									v193 = v184
								} else {
									if v87 == int32(0) {
										v193 = v184
									} else {
										base.MemoryCopy(m, v86, v179, v87)
										v193 = v184
									}
								}
							}
							return v193
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v89
							return int32(1)
						}
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
						if v112 == int32(0) {
						} else {
							if l0 == v112 {
							} else {
								v119 = v112
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 132, 4))) = int32(1)
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 128, 4)))
									if v127 != l0 {
										v119 = v127
										continue
									} else {
										break
									}
									break
								}
							}
						}
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v141 = F_my_read(m, v138, v139, v102, v140)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							return int32(0)
						} else {
							if base.Ui32(v141) < base.Ui32(v87) {
								v147 = base.B2i32(v141 == int32(-1))
								if v141 == int32(-1) {
								} else {
									if v141 == int32(0) {
									} else {
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										base.MemoryCopy(m, v86, v150, v141)
									}
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v155
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v155
								if v141 == int32(-1) {
									v160 = int32(-1)
								} else {
									v160 = v141 + v89
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v160
								return int32(1)
							} else {
								if v141 == int32(-1) {
									v147 = base.B2i32(v141 == int32(-1))
									if v141 == int32(-1) {
									} else {
										if v141 == int32(0) {
										} else {
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											base.MemoryCopy(m, v86, v150, v141)
										}
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v155
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v155
									if v141 == int32(-1) {
										v160 = int32(-1)
									} else {
										v160 = v141 + v89
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v160
									return int32(1)
								} else {
									v172 = v141
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v90
									v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v179 + v172
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v87 + v179
									v184 = int32(0)
									if v87 == v184 {
										v193 = v184
									} else {
										if v87 == int32(0) {
											v193 = v184
										} else {
											base.MemoryCopy(m, v86, v179, v87)
											v193 = v184
										}
									}
									return v193
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__my_b_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v23 int32
	_ = v23
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v9 = v7 - v8
	if v8 != v7 {
		if v9 != 0 {
			base.MemoryCopy(m, l1, v8, v9)
		} else {
		}
		v14 = l2 - v9
		v15 = l1 + v9
	} else {
		v14 = l2
		v15 = l1
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32) int32)(m, l0, v15, v14)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 == int32(0) {
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			if v23 < int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v23 + v9
			}
		}
		return v17
	}
}
func F_my_b_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v6+l2) <= base.Ui32(v5) {
		if l2 != 0 {
			base.MemoryCopy(m, l1, v6, l2)
		} else {
		}
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v10 + l2
		return int32(0)
	} else {
		v15 = F__my_b_read(m, l0, l1, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			return v15
		}
	}
}
