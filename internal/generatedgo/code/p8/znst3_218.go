package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__218__time_get_storageIcEC2EPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int64
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int64
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int64
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v230 int32
	_ = v230
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v269 int64
	_ = v269
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = F__ZNSt3__210__time_getC2EPKc(m, l0, l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		base.MemoryFill(m, v10+int32(4), int32(0), int32(528))
		v22 = F__ZNSt3__212ctype_bynameIcEC2EPKcm(m, v8+int32(12), l1, int32(1))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			v36 = int32(m.ExcTag)
			v37 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 531, 1))))
			if v40 < int32(0) {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 528, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 520, 4)))
				if v44 == int32(0) {
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v48 == int32(0) {
					} else {
						v52 = F_malloc_usable_size(m, v44)
						mBase = m.M
						v55 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v52))
					}
				}
				F_dlfree(m, v44)
				mBase = m.M
			} else {
			}
			v57 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 519, 1))))
			if v57 < int32(0) {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 516, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 508, 4)))
				if v61 == int32(0) {
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v65 == int32(0) {
					} else {
						v69 = F_malloc_usable_size(m, v61)
						mBase = m.M
						v72 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v69))
					}
				}
				F_dlfree(m, v61)
				mBase = m.M
			} else {
			}
			v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 507, 1))))
			if v74 < int32(0) {
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 504, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 496, 4)))
				if v78 == int32(0) {
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v82 == int32(0) {
					} else {
						v86 = F_malloc_usable_size(m, v78)
						mBase = m.M
						v89 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v86))
					}
				}
				F_dlfree(m, v78)
				mBase = m.M
			} else {
			}
			v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 495, 1))))
			if v91 < int32(0) {
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 492, 4)))
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 4)))
				if v95 == int32(0) {
				} else {
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v99 == int32(0) {
					} else {
						v103 = F_malloc_usable_size(m, v95)
						mBase = m.M
						v106 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v103))
					}
				}
				F_dlfree(m, v95)
				mBase = m.M
			} else {
			}
			v108 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 483, 1))))
			if v108 < int32(0) {
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4)))
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 472, 4)))
				if v112 == int32(0) {
				} else {
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v116 == int32(0) {
					} else {
						v120 = F_malloc_usable_size(m, v112)
						mBase = m.M
						v123 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v120))
					}
				}
				F_dlfree(m, v112)
				mBase = m.M
			} else {
			}
			v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 471, 1))))
			if v125 < int32(0) {
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 468, 4)))
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 460, 4)))
				if v129 == int32(0) {
				} else {
					v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v133 == int32(0) {
					} else {
						v137 = F_malloc_usable_size(m, v129)
						mBase = m.M
						v140 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v137))
					}
				}
				F_dlfree(m, v129)
				mBase = m.M
			} else {
			}
			v144 = int32(288)
			for {
				v148 = l0 + v144
				v151 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(171))), 0, 1))))
				if v151 < int32(0) {
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(168))), 0, 4)))
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(160))), 0, 4)))
					if v159 == int32(0) {
					} else {
						v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v163 == int32(0) {
						} else {
							v167 = F_malloc_usable_size(m, v159)
							mBase = m.M
							v170 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v167))
						}
					}
					F_dlfree(m, v159)
					mBase = m.M
				} else {
				}
				v173 = v144 - int32(12)
				if v173 != 0 {
					v144 = v173
					continue
				} else {
					break
				}
				break
			}
			v176 = int32(0)
			for {
				v180 = l0 + v176
				v183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(171))), 0, 1))))
				if v183 < int32(0) {
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(168))), 0, 4)))
					v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(160))), 0, 4)))
					if v191 == int32(0) {
					} else {
						v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v195 == int32(0) {
						} else {
							v199 = F_malloc_usable_size(m, v191)
							mBase = m.M
							v202 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v199))
						}
					}
					F_dlfree(m, v191)
					mBase = m.M
				} else {
				}
				v205 = v176 - int32(12)
				if v205 != int32(-168) {
					v176 = v205
					continue
				} else {
					break
				}
				break
			}
			v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			if base.B2i32(v208 != int32(0))&base.B2i32(v208 != int32(8960504))&base.B2i32(v208 != int32(8960528))&base.B2i32(v208 != int32(27462128))&base.B2i32(v208 != int32(27462152)) != 0 {
				F_dlfree(m, v208)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v36)
				m.ExcVals[0] = uint64(v37)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16510636)
			F__ZNSt3__218__time_get_storageIcE4initERKNS_5ctypeIcEE(m, v10, v22)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				v28 = int32(m.ExcTag)
				v29 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v32 = F__ZNSt3__212ctype_bynameIcED1Ev(m, v22)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
				} else {
					{
						m.ExcTag = uint32(v28)
						m.ExcVals[0] = uint64(v29)
						m.ExcPending = 1
					}
				}
				v36 = int32(m.ExcTag)
				v37 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 531, 1))))
				if v40 < int32(0) {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 528, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 520, 4)))
					if v44 == int32(0) {
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v48 == int32(0) {
						} else {
							v52 = F_malloc_usable_size(m, v44)
							mBase = m.M
							v55 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v52))
						}
					}
					F_dlfree(m, v44)
					mBase = m.M
				} else {
				}
				v57 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 519, 1))))
				if v57 < int32(0) {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 516, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 508, 4)))
					if v61 == int32(0) {
					} else {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v65 == int32(0) {
						} else {
							v69 = F_malloc_usable_size(m, v61)
							mBase = m.M
							v72 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v69))
						}
					}
					F_dlfree(m, v61)
					mBase = m.M
				} else {
				}
				v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 507, 1))))
				if v74 < int32(0) {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 504, 4)))
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 496, 4)))
					if v78 == int32(0) {
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v82 == int32(0) {
						} else {
							v86 = F_malloc_usable_size(m, v78)
							mBase = m.M
							v89 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v86))
						}
					}
					F_dlfree(m, v78)
					mBase = m.M
				} else {
				}
				v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 495, 1))))
				if v91 < int32(0) {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 492, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 4)))
					if v95 == int32(0) {
					} else {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v99 == int32(0) {
						} else {
							v103 = F_malloc_usable_size(m, v95)
							mBase = m.M
							v106 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v103))
						}
					}
					F_dlfree(m, v95)
					mBase = m.M
				} else {
				}
				v108 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 483, 1))))
				if v108 < int32(0) {
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4)))
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 472, 4)))
					if v112 == int32(0) {
					} else {
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v116 == int32(0) {
						} else {
							v120 = F_malloc_usable_size(m, v112)
							mBase = m.M
							v123 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v120))
						}
					}
					F_dlfree(m, v112)
					mBase = m.M
				} else {
				}
				v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 471, 1))))
				if v125 < int32(0) {
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 468, 4)))
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 460, 4)))
					if v129 == int32(0) {
					} else {
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v133 == int32(0) {
						} else {
							v137 = F_malloc_usable_size(m, v129)
							mBase = m.M
							v140 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v137))
						}
					}
					F_dlfree(m, v129)
					mBase = m.M
				} else {
				}
				v144 = int32(288)
				for {
					v148 = l0 + v144
					v151 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(171))), 0, 1))))
					if v151 < int32(0) {
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(168))), 0, 4)))
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(160))), 0, 4)))
						if v159 == int32(0) {
						} else {
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v163 == int32(0) {
							} else {
								v167 = F_malloc_usable_size(m, v159)
								mBase = m.M
								v170 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v167))
							}
						}
						F_dlfree(m, v159)
						mBase = m.M
					} else {
					}
					v173 = v144 - int32(12)
					if v173 != 0 {
						v144 = v173
						continue
					} else {
						break
					}
					break
				}
				v176 = int32(0)
				for {
					v180 = l0 + v176
					v183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(171))), 0, 1))))
					if v183 < int32(0) {
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(168))), 0, 4)))
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(160))), 0, 4)))
						if v191 == int32(0) {
						} else {
							v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v195 == int32(0) {
							} else {
								v199 = F_malloc_usable_size(m, v191)
								mBase = m.M
								v202 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v199))
							}
						}
						F_dlfree(m, v191)
						mBase = m.M
					} else {
					}
					v205 = v176 - int32(12)
					if v205 != int32(-168) {
						v176 = v205
						continue
					} else {
						break
					}
					break
				}
				v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				if base.B2i32(v208 != int32(0))&base.B2i32(v208 != int32(8960504))&base.B2i32(v208 != int32(8960528))&base.B2i32(v208 != int32(27462128))&base.B2i32(v208 != int32(27462152)) != 0 {
					F_dlfree(m, v208)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v36)
					m.ExcVals[0] = uint64(v37)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16501160)
				v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
				if base.B2i32(v230 != int32(0))&base.B2i32(v230 != int32(8960504))&base.B2i32(v230 != int32(8960528))&base.B2i32(v230 != int32(27462128))&base.B2i32(v230 != int32(27462152)) != 0 {
					F_dlfree(m, v230)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16500084)
				v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
				if v251 == int32(0) {
				} else {
					v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 1))))
					if v254&int32(1) == int32(0) {
					} else {
						if v251 == int32(0) {
						} else {
							v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v262 == int32(0) {
							} else {
								v266 = F_malloc_usable_size(m, v251)
								mBase = m.M
								v269 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v266))
							}
						}
						F_dlfree(m, v251)
						mBase = m.M
					}
				}
				m.G0 = v8 + int32(32)
				return v10
			}
		}
	}
}
