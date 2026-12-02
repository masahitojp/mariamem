package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_b_safe_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int64
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v132 int64
	_ = v132
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int64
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
	var v167 int64
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v10 == int32(3) {
		v14 = l0 + int32(48)
		v15 = F___pthread_mutex_lock(m, v14)
		mBase = m.M
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v18 = v16 - v17
		if base.Ui32(l2) <= base.Ui32(v18) {
			v96 = l1
			v97 = l2
			if v97 != 0 {
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				base.MemoryCopy(m, v103, v96, v97)
			} else {
			}
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v105 + v97
			v108 = F___pthread_mutex_unlock(m, v14)
			mBase = m.M
			v117 = int32(0)
			return v117
		} else {
			if v18 != 0 {
				base.MemoryCopy(m, v17, l1, v18)
			} else {
			}
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v21 + v18
			v25 = F_my_b_flush_io_cache(m, l0, int32(0))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					v29 = F___pthread_mutex_unlock(m, v14)
					mBase = m.M
					v117 = int32(1)
					return v117
				} else {
					v31 = l1 + v18
					v32 = l2 - v18
					if base.Ui32(v32) < base.Ui32(int32(4096)) {
						v96 = v31
						v97 = v32
						if v97 != 0 {
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							base.MemoryCopy(m, v103, v96, v97)
						} else {
						}
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v105 + v97
						v108 = F___pthread_mutex_unlock(m, v14)
						mBase = m.M
						v117 = int32(0)
						return v117
					} else {
						v36 = v32 & int32(-4096)
						v37 = base.I64_extend_i32_u(v36)
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						if v38&int32(3145728) == int32(0) {
							v73 = v38
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
							v79 = F_my_write(m, v76, v31, v36, v73|int32(4))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								return int32(0)
							} else {
								if v79 == int32(0) {
									v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v90 + v37
									v96 = v31 + v36
									v97 = v32 & int32(4095)
									if v97 != 0 {
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
										base.MemoryCopy(m, v103, v96, v97)
									} else {
									}
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v105 + v97
									v108 = F___pthread_mutex_unlock(m, v14)
									mBase = m.M
									v117 = int32(0)
								} else {
									v86 = F___pthread_mutex_unlock(m, v14)
									mBase = m.M
									v87 = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v87
									v117 = v87
								}
								return v117
							}
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997296, 0, 4)))
							if v44 == int32(0) {
								v73 = v38
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
								v79 = F_my_write(m, v76, v31, v36, v73|int32(4))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									return int32(0)
								} else {
									if v79 == int32(0) {
										v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v90 + v37
										v96 = v31 + v36
										v97 = v32 & int32(4095)
										if v97 != 0 {
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
											base.MemoryCopy(m, v103, v96, v97)
										} else {
										}
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v105 + v97
										v108 = F___pthread_mutex_unlock(m, v14)
										mBase = m.M
										v117 = int32(0)
									} else {
										v86 = F___pthread_mutex_unlock(m, v14)
										mBase = m.M
										v87 = int32(-1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v87
										v117 = v87
									}
									return v117
								}
							} else {
								v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
								v48 = v47 + v37
								v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
								if base.Ui64(v48) <= base.Ui64(v49) {
									v73 = v38
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
									v79 = F_my_write(m, v76, v31, v36, v73|int32(4))
									mBase = m.M
									v80 = m.ExcPending
									if v80 != 0 {
										return int32(0)
									} else {
										if v79 == int32(0) {
											v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v90 + v37
											v96 = v31 + v36
											v97 = v32 & int32(4095)
											if v97 != 0 {
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
												base.MemoryCopy(m, v103, v96, v97)
											} else {
											}
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v105 + v97
											v108 = F___pthread_mutex_unlock(m, v14)
											mBase = m.M
											v117 = int32(0)
										} else {
											v86 = F___pthread_mutex_unlock(m, v14)
											mBase = m.M
											v87 = int32(-1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v87
											v117 = v87
										}
										return v117
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v48
									v60 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(base.Ui32(v38^int32(-1))>>(uint(int32(21))%32))&int32(1))
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
										if v60 == int32(0) {
											v73 = v62
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
											v79 = F_my_write(m, v76, v31, v36, v73|int32(4))
											mBase = m.M
											v80 = m.ExcPending
											if v80 != 0 {
												return int32(0)
											} else {
												if v79 == int32(0) {
													v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v90 + v37
													v96 = v31 + v36
													v97 = v32 & int32(4095)
													if v97 != 0 {
														v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
														base.MemoryCopy(m, v103, v96, v97)
													} else {
													}
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v105 + v97
													v108 = F___pthread_mutex_unlock(m, v14)
													mBase = m.M
													v117 = int32(0)
												} else {
													v86 = F___pthread_mutex_unlock(m, v14)
													mBase = m.M
													v87 = int32(-1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v87
													v117 = v87
												}
												return v117
											}
										} else {
											if v62&int32(16) != 0 {
												v67 = int32(0)
												F_my_error(m, v60, v67, v67)
												mBase = m.M
												v70 = m.ExcPending
												if v70 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
													v86 = F___pthread_mutex_unlock(m, v14)
													mBase = m.M
													v87 = int32(-1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v87
													v117 = v87
													return v117
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(-1)
												v86 = F___pthread_mutex_unlock(m, v14)
												mBase = m.M
												v87 = int32(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v87
												v117 = v87
												return v117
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
		v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		if base.Ui32(v120+l2) <= base.Ui32(v119) {
			v123 = int32(0)
			if l2 == v123 {
				v181 = v123
				return v181
			} else {
				if l2 != 0 {
					base.MemoryCopy(m, v120, l1, l2)
				} else {
				}
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v127 + l2
				return int32(0)
			}
		} else {
			v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v134 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))))
			if base.Ui64(v132) < base.Ui64(v133+v134) {
				v137 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = int32(22)
				v140 = m.G1
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(22)
				v146 = int32(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v146
				return v146
			} else {
				v150 = v119 - v120
				if v150 != 0 {
					base.MemoryCopy(m, v120, l1, v150)
				} else {
				}
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v152 + v150
				v155 = int32(1)
				v157 = F_my_b_flush_io_cache(m, l0, v155)
				mBase = m.M
				v158 = m.ExcPending
				if v158 != 0 {
					return int32(0)
				} else {
					if v157 != 0 {
						v181 = v155
						return v181
					} else {
						if l2 == v150 {
							v181 = int32(0)
							return v181
						} else {
							v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v162 = l1 + v150
							v163 = l2 - v150
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
							v165 = m.T0[v164].(func(*base.Module, int32, int32, int32) int32)(m, l0, v162, v163)
							mBase = m.M
							v166 = m.ExcPending
							if v166 != 0 {
								return int32(0)
							} else {
								if v165 != 0 {
									v181 = v165
								} else {
									v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									v169 = base.I32_wrap_i64(v167 - v161)
									if v163 == v169 {
										v181 = v165
									} else {
										v171 = v163 - v169
										if v171 != 0 {
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
											base.MemoryCopy(m, v172, v169+v162, v171)
										} else {
										}
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v175 + v171
										v181 = int32(0)
									}
								}
								return v181
							}
						}
					}
				}
			}
		}
	}
}
