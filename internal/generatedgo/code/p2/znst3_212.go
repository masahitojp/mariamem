package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int64
	_ = v137
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v164 int64
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v13 == int32(0) {
		v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v164
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
		v168 = int32(8)
		v171 = l2 + v168
		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v168)), 0, 4))) = v172
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
		m.G0 = v11 + int32(16)
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v17 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
		v19 = base.B2i32(v17 < int32(0))
		if v17 < int32(0) {
			v20 = v16
		} else {
			v20 = v17
		}
		if v20 == int32(0) {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4)))
			m.T0[v68].(func(*base.Module, int32, int32, int32))(m, v11+int32(4), v65, v66)
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
				return
			} else {
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
				v76 = base.B2i32(v74 < int32(0))
				if v74 < int32(0) {
					v77 = v71
				} else {
					v77 = v11 + int32(4)
				}
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				if v74 < int32(0) {
					v79 = v78
				} else {
					v79 = v74
				}
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v86 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
				v88 = base.B2i32(v86 < int32(0))
				if v86 < int32(0) {
					v89 = v80&int32(2147483647) - int32(1)
				} else {
					v89 = int32(10)
				}
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				if v86 < int32(0) {
					v91 = v90
				} else {
					v91 = v86
				}
				if base.Ui32(v79) <= base.Ui32(v89-v91) {
					if v79 == int32(0) {
					} else {
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v86 < int32(0) {
							v99 = v96
						} else {
							v99 = l2
						}
						if v79 != 0 {
							base.MemoryCopy(m, v91+v99, v77, v79)
						} else {
						}
						v102 = v79 + v91
						v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
						if v103 < int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v102
						} else {
							v108 = v102 & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))) = uint8(v108)
						}
						v111 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v99)), 0, 1))) = uint8(v111)
					}
					v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
					if int32(0) <= v142 {
					} else {
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
						if v146 == int32(0) {
						} else {
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v150 == int32(0) {
							} else {
								v154 = F_malloc_usable_size(m, v146)
								mBase = m.M
								v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
							}
						}
						F_dlfree(m, v146)
						mBase = m.M
					}
					v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v164
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
					v168 = int32(8)
					v171 = l2 + v168
					v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v168)), 0, 4))) = v172
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
					m.G0 = v11 + int32(16)
					return
				} else {
					F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m, l2, v89, v79+v91-v89, v91, v91, int32(0), v79, v77)
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
						v118 = int32(m.ExcTag)
						v119 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
						if v122 < int32(0) {
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
							if v126 == int32(0) {
							} else {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v130 == int32(0) {
								} else {
									v134 = F_malloc_usable_size(m, v126)
									mBase = m.M
									v137 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v134))
								}
							}
							F_dlfree(m, v126)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v118)
							m.ExcVals[0] = uint64(v119)
							m.ExcPending = 1
						}
						return
					} else {
						v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
						if int32(0) <= v142 {
						} else {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
							if v146 == int32(0) {
							} else {
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v150 == int32(0) {
								} else {
									v154 = F_malloc_usable_size(m, v146)
									mBase = m.M
									v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
								}
							}
							F_dlfree(m, v146)
							mBase = m.M
						}
						v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v164
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
						v168 = int32(8)
						v171 = l2 + v168
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v168)), 0, 4))) = v172
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
						m.G0 = v11 + int32(16)
						return
					}
				}
			}
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v17 < int32(0) {
				v29 = v23&int32(2147483647) - int32(1)
			} else {
				v29 = int32(10)
			}
			if base.Ui32(int32(2)) <= base.Ui32(v29-v20) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v17 < int32(0) {
					v36 = v33
				} else {
					v36 = l2
				}
				v38 = int32(8250)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v20)), 0, 2))) = uint16(v38)
				v41 = v20 + int32(2)
				v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
				if v42 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v41
				} else {
					v47 = v41 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))) = uint8(v47)
				}
				v50 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v36)), 0, 1))) = uint8(v50)
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4)))
				m.T0[v68].(func(*base.Module, int32, int32, int32))(m, v11+int32(4), v65, v66)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
					v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
					v76 = base.B2i32(v74 < int32(0))
					if v74 < int32(0) {
						v77 = v71
					} else {
						v77 = v11 + int32(4)
					}
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					if v74 < int32(0) {
						v79 = v78
					} else {
						v79 = v74
					}
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v86 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
					v88 = base.B2i32(v86 < int32(0))
					if v86 < int32(0) {
						v89 = v80&int32(2147483647) - int32(1)
					} else {
						v89 = int32(10)
					}
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					if v86 < int32(0) {
						v91 = v90
					} else {
						v91 = v86
					}
					if base.Ui32(v79) <= base.Ui32(v89-v91) {
						if v79 == int32(0) {
						} else {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v86 < int32(0) {
								v99 = v96
							} else {
								v99 = l2
							}
							if v79 != 0 {
								base.MemoryCopy(m, v91+v99, v77, v79)
							} else {
							}
							v102 = v79 + v91
							v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
							if v103 < int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v102
							} else {
								v108 = v102 & int32(127)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))) = uint8(v108)
							}
							v111 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v99)), 0, 1))) = uint8(v111)
						}
						v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
						if int32(0) <= v142 {
						} else {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
							if v146 == int32(0) {
							} else {
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v150 == int32(0) {
								} else {
									v154 = F_malloc_usable_size(m, v146)
									mBase = m.M
									v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
								}
							}
							F_dlfree(m, v146)
							mBase = m.M
						}
						v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v164
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
						v168 = int32(8)
						v171 = l2 + v168
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v168)), 0, 4))) = v172
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
						m.G0 = v11 + int32(16)
						return
					} else {
						F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m, l2, v89, v79+v91-v89, v91, v91, int32(0), v79, v77)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							v118 = int32(m.ExcTag)
							v119 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
							if v122 < int32(0) {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
								if v126 == int32(0) {
								} else {
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v130 == int32(0) {
									} else {
										v134 = F_malloc_usable_size(m, v126)
										mBase = m.M
										v137 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v134))
									}
								}
								F_dlfree(m, v126)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v118)
								m.ExcVals[0] = uint64(v119)
								m.ExcPending = 1
							}
							return
						} else {
							v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
							if int32(0) <= v142 {
							} else {
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
								if v146 == int32(0) {
								} else {
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v150 == int32(0) {
									} else {
										v154 = F_malloc_usable_size(m, v146)
										mBase = m.M
										v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
									}
								}
								F_dlfree(m, v146)
								mBase = m.M
							}
							v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v164
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
							v168 = int32(8)
							v171 = l2 + v168
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v168)), 0, 4))) = v172
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
							m.G0 = v11 + int32(16)
							return
						}
					}
				}
			} else {
				v53 = int32(2)
				F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m, l2, v29, v20-v29+v53, v20, v20, int32(0), v53, int32(8928244))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					return
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4)))
					m.T0[v68].(func(*base.Module, int32, int32, int32))(m, v11+int32(4), v65, v66)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
						v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
						v76 = base.B2i32(v74 < int32(0))
						if v74 < int32(0) {
							v77 = v71
						} else {
							v77 = v11 + int32(4)
						}
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						if v74 < int32(0) {
							v79 = v78
						} else {
							v79 = v74
						}
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v86 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
						v88 = base.B2i32(v86 < int32(0))
						if v86 < int32(0) {
							v89 = v80&int32(2147483647) - int32(1)
						} else {
							v89 = int32(10)
						}
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						if v86 < int32(0) {
							v91 = v90
						} else {
							v91 = v86
						}
						if base.Ui32(v79) <= base.Ui32(v89-v91) {
							if v79 == int32(0) {
							} else {
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								if v86 < int32(0) {
									v99 = v96
								} else {
									v99 = l2
								}
								if v79 != 0 {
									base.MemoryCopy(m, v91+v99, v77, v79)
								} else {
								}
								v102 = v79 + v91
								v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
								if v103 < int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v102
								} else {
									v108 = v102 & int32(127)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))) = uint8(v108)
								}
								v111 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v99)), 0, 1))) = uint8(v111)
							}
							v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
							if int32(0) <= v142 {
							} else {
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
								if v146 == int32(0) {
								} else {
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v150 == int32(0) {
									} else {
										v154 = F_malloc_usable_size(m, v146)
										mBase = m.M
										v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
									}
								}
								F_dlfree(m, v146)
								mBase = m.M
							}
							v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v164
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
							v168 = int32(8)
							v171 = l2 + v168
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v168)), 0, 4))) = v172
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
							m.G0 = v11 + int32(16)
							return
						} else {
							F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m, l2, v89, v79+v91-v89, v91, v91, int32(0), v79, v77)
							mBase = m.M
							v117 = m.ExcPending
							if v117 != 0 {
								v118 = int32(m.ExcTag)
								v119 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
								if v122 < int32(0) {
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
									if v126 == int32(0) {
									} else {
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v130 == int32(0) {
										} else {
											v134 = F_malloc_usable_size(m, v126)
											mBase = m.M
											v137 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v134))
										}
									}
									F_dlfree(m, v126)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v118)
									m.ExcVals[0] = uint64(v119)
									m.ExcPending = 1
								}
								return
							} else {
								v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
								if int32(0) <= v142 {
								} else {
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
									if v146 == int32(0) {
									} else {
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v150 == int32(0) {
										} else {
											v154 = F_malloc_usable_size(m, v146)
											mBase = m.M
											v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
										}
									}
									F_dlfree(m, v146)
									mBase = m.M
								}
								v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v164
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
								v168 = int32(8)
								v171 = l2 + v168
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v168)), 0, 4))) = v172
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(0)
								m.G0 = v11 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__212__get_sp_mutEPKv(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v2 = int32(1540483477)
	v3 = l0 * v2
	v10 = (int32(base.Ui32(v3)>>(uint(int32(24))%32))^v3)*v2 ^ int32(1866966612)
	v15 = (int32(base.Ui32(v10)>>(uint(int32(13))%32)) ^ v10) * v2
	return (int32(base.Ui32(v15)>>(uint(int32(15))%32))^v15)&int32(31)<<(uint(int32(2))%32) + int32(18126576)
}
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE14__erase_uniqueIS2_EEmRKT_(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int64
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int64
	_ = v190
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585036, 0, 4)))
	if v13 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v19 = base.I32_wrap_i64(v18)
	v20 = int32(1)
	v23 = base.I32_popcnt(v13)
	if base.Ui32(v23) <= base.Ui32(v20) {
		v28 = v19 & (v13 - v20)
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v28<<(uint(int32(2))%32))), 0, 4)))
	if v32 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	if base.Ui32(v19) < base.Ui32(v13) {
		v28 = v19
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v27 = base.I32_rem_u_s(v19, v13)
	v28 = v27
	goto L3
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v35 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if base.Ui32(v23) < base.Ui32(int32(2)) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v80 = v10 + int32(4)
	v81 = int32(27585032)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 4, 4)))
	v90 = base.I32_popcnt(v89)
	if base.Ui32(v90) <= base.Ui32(int32(1)) {
		goto L35
	} else {
		goto L36
	}
L9:
	;
	v42 = v35
	goto L12
L10:
	;
	goto L11
L11:
	;
	v56 = v35
	goto L21
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v19 != v49 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L1
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v55 != 0 {
		v42 = v55
		goto L12
	} else {
		goto L20
	}
L15:
	;
	if (v13-int32(1))&v49 == v28 {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 8)))
	if v53 == v18 {
		v72 = v42
		goto L8
	} else {
		goto L19
	}
L18:
	;
	goto L1
L19:
	;
	goto L14
L20:
	;
	goto L13
L21:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	if v19 != v63 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L1
L23:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if v71 != 0 {
		v56 = v71
		goto L21
	} else {
		goto L32
	}
L24:
	;
	if base.Ui32(v13) <= base.Ui32(v63) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8)))
	if v69 == v18 {
		v72 = v56
		goto L8
	} else {
		goto L31
	}
L27:
	;
	v66 = base.I32_rem_u_s(v63, v13)
	v67 = v66
	goto L29
L28:
	;
	v67 = v63
	goto L29
L29:
	;
	if v67 == v28 {
		goto L23
	} else {
		goto L30
	}
L30:
	;
	goto L1
L31:
	;
	goto L23
L32:
	;
	goto L22
L33:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(0)
	if v177 != 0 {
		goto L69
	} else {
		goto L70
	}
L34:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
	v102 = v99 + v98<<(uint(int32(2))%32)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v107 = v103
	goto L39
L35:
	;
	v98 = (v89 - int32(1)) & v88
	goto L34
L36:
	;
	goto L37
L37:
	;
	if base.Ui32(v88) < base.Ui32(v89) {
		v98 = v88
		goto L34
	} else {
		goto L38
	}
L38:
	;
	v97 = base.I32_rem_u_s(v88, v89)
	v98 = v97
	goto L34
L39:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v113 != v72 {
		v107 = v113
		goto L39
	} else {
		goto L41
	}
L40:
	;
	if int32(27585040) != v107 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L40
L42:
	;
	v144 = int32(0)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	if v145 == v144 {
		v165 = v144
		goto L61
	} else {
		goto L62
	}
L43:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if base.Ui32(v90) <= base.Ui32(int32(1)) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	goto L45
L45:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	if v129 != 0 {
		goto L52
	} else {
		goto L53
	}
L46:
	;
	if v126 == v98 {
		goto L42
	} else {
		goto L51
	}
L47:
	;
	v126 = v118 & (v89 - int32(1))
	goto L46
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(v118) < base.Ui32(v89) {
		v126 = v118
		goto L46
	} else {
		goto L50
	}
L50:
	;
	v125 = base.I32_rem_u_s(v118, v89)
	v126 = v125
	goto L46
L51:
	;
	goto L45
L52:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	if base.Ui32(v90) <= base.Ui32(int32(1)) {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(0)
	goto L42
L55:
	;
	if v138 == v98 {
		goto L42
	} else {
		goto L60
	}
L56:
	;
	v138 = v130 & (v89 - int32(1))
	goto L55
L57:
	;
	goto L58
L58:
	;
	if base.Ui32(v130) < base.Ui32(v89) {
		v138 = v130
		goto L55
	} else {
		goto L59
	}
L59:
	;
	v137 = base.I32_rem_u_s(v130, v89)
	v138 = v137
	goto L55
L60:
	;
	goto L54
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(0)
	v169 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 1))) = uint8(v169)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v72
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 12, 4))) = v173 - v169
	goto L33
L62:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	if base.Ui32(v90) <= base.Ui32(int32(1)) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v98 == v156 {
		v165 = v145
		goto L61
	} else {
		goto L68
	}
L64:
	;
	v156 = v148 & (v89 - int32(1))
	goto L63
L65:
	;
	goto L66
L66:
	;
	if base.Ui32(v148) < base.Ui32(v89) {
		v156 = v148
		goto L63
	} else {
		goto L67
	}
L67:
	;
	v155 = base.I32_rem_u_s(v148, v89)
	v156 = v155
	goto L63
L68:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+v156<<(uint(int32(2))%32))), 0, 4))) = v107
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v165 = v163
	goto L61
L69:
	;
	if v177 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	goto L71
L71:
	;
	goto L1
L72:
	;
	goto L71
L73:
	;
	F_dlfree(m, v177)
	mBase = m.M
	goto L72
L74:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v183 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v187 = F_malloc_usable_size(m, v177)
	mBase = m.M
	v190 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v187))
	goto L73
}
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int64
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	v3 = int32(0)
	if l1 != 0 {
		if base.Ui32(int32(1073741824)) <= base.Ui32(l1) {
			F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
			mBase = m.M
			v180 = m.ExcPending
			if v180 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v13 = F__Znwm(m, l1<<(uint(int32(2))%32))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
				if v15 != 0 {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v15 == int32(0) {
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v21 == int32(0) {
						} else {
							v25 = F_malloc_usable_size(m, v15)
							mBase = m.M
							v28 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v25))
						}
					}
					F_dlfree(m, v15)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
				v32 = l1 & int32(3)
				if base.Ui32(int32(4)) <= base.Ui32(l1) {
					v40 = int32(12)
					v42 = v3
					for {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v50 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v40-int32(12))), 0, 4))) = v50
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v40-int32(8))), 0, 4))) = v50
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v60 = int32(4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v40-v60)), 0, 4))) = v50
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v40)), 0, 4))) = v50
						v71 = v42 + v60
						if l1&int32(1073741820) != v71 {
							v40 = v40 + int32(16)
							v42 = v71
							continue
						} else {
							break
						}
						break
					}
					if v32 == int32(0) {
					} else {
						v79 = v71
						v87 = v79 << (uint(int32(2)) % 32)
						v88 = v32
						for {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v87)), 0, 4))) = int32(0)
							v100 = v88 - int32(1)
							if v100 != 0 {
								v87 = v87 + int32(4)
								v88 = v100
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v79 = v3
					v87 = v79 << (uint(int32(2)) % 32)
					v88 = v32
					for {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v87)), 0, 4))) = int32(0)
						v100 = v88 - int32(1)
						if v100 != 0 {
							v87 = v87 + int32(4)
							v88 = v100
							continue
						} else {
							break
						}
						break
					}
				}
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v109 == int32(0) {
				} else {
					v113 = l0 + int32(8)
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
					v116 = l1 - int32(1)
					if l1&v116 == int32(0) {
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v182 = v116 & v114
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v182<<(uint(int32(2))%32))), 0, 4))) = v113
						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
						if v187 == int32(0) {
						} else {
							v194 = v109
							v195 = v187
							v197 = v182
							for {
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4)))
								v201 = v200 & (l1 - int32(1))
								if v197 == v201 {
									v221 = v195
									v222 = v197
								} else {
									v204 = v201 << (uint(int32(2)) % 32)
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v206 = v204 + v205
									v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
									if v207 != 0 {
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v208
										v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+v204)), 0, 4)))
										v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v213
										v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v204)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = v195
										v221 = v194
										v222 = v197
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v194
										v221 = v195
										v222 = v201
									}
								}
								v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
								if v224 != 0 {
									v194 = v221
									v195 = v224
									v197 = v222
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						if base.Ui32(l1) <= base.Ui32(v114) {
							v121 = base.I32_rem_u_s(v114, l1)
							v122 = v121
						} else {
							v122 = v114
						}
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v122<<(uint(int32(2))%32))), 0, 4))) = v113
						v130 = v109
						v133 = v122
						for {
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
							if v136 == int32(0) {
								break
							} else {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
								if base.Ui32(l1) <= base.Ui32(v139) {
									v141 = base.I32_rem_u_s(v139, l1)
									v142 = v141
								} else {
									v142 = v139
								}
								if v142 == v133 {
									v130 = v136
									continue
								} else {
									v145 = v142 << (uint(int32(2)) % 32)
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v147 = v145 + v146
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
									if v148 != 0 {
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v149
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+v145)), 0, 4)))
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = v154
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v145)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v136
										continue
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v130
										v130 = v136
										v133 = v142
										continue
									}
									continue
								}
								continue
							}
							break
						}
					}
				}
				return
			}
		}
	} else {
		v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		if v161 != 0 {
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v161 == int32(0) {
			} else {
				v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v168 == int32(0) {
				} else {
					v172 = F_malloc_usable_size(m, v161)
					mBase = m.M
					v175 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v172))
				}
			}
			F_dlfree(m, v161)
			mBase = m.M
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
		return
	}
}
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIybEENS_22__unordered_map_hasherIyS2_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS2_S7_S5_Lb1EEENS_9allocatorIS2_EEE25__emplace_unique_key_argsIyJRyRKbEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS2_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int64
	_ = v140
	var v142 int32
	_ = v142
	var v144 float32
	_ = v144
	var v145 int32
	_ = v145
	var v148 float32
	_ = v148
	var v155 int32
	_ = v155
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 float32
	_ = v187
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int64
	_ = v220
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int64
	_ = v233
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v306 int32
	_ = v306
	v6 = int32(0)
	v15 = m.G0
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v18 = int32(1540483477)
	v19 = base.I32_wrap_i64(v16) * v18
	v20 = int32(24)
	v33 = base.I32_wrap_i64(int64(base.Ui64(v16)>>(uint(int64(32))%64))) * v18
	v39 = ((int32(base.Ui32(v19)>>(uint(v20)%32))^v19)*v18^int32(-561034072))*v18 ^ (int32(base.Ui32(v33)>>(uint(v20)%32))^v33)*v18
	v44 = (int32(base.Ui32(v39)>>(uint(int32(13))%32)) ^ v39) * v18
	v47 = int32(base.Ui32(v44)>>(uint(int32(15))%32)) ^ v44
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v48 == v6 {
		v128 = v6
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v306)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v294
	return
L2:
	;
	v135 = F__Znwm(m, int32(24))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L33
	} else {
		goto L34
	}
L3:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v52 = int32(1)
	v55 = base.I32_popcnt(v48)
	if base.Ui32(v55) <= base.Ui32(v52) {
		v60 = v47 & (v48 - v52)
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v60<<(uint(int32(2))%32))), 0, 4)))
	if v64 == int32(0) {
		v128 = v60
		goto L2
	} else {
		goto L7
	}
L5:
	;
	if base.Ui32(v47) < base.Ui32(v48) {
		v60 = v47
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v59 = base.I32_rem_u_s(v47, v48)
	v60 = v59
	goto L4
L7:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v67 == int32(0) {
		v128 = v60
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(v55) < base.Ui32(int32(2)) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v76 = v67
	goto L12
L10:
	;
	goto L11
L11:
	;
	v98 = v67
	goto L21
L12:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	if v47 != v88 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v128 = v60
	goto L2
L14:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v95 != 0 {
		v76 = v95
		goto L12
	} else {
		goto L20
	}
L15:
	;
	if v88&(v48-int32(1)) != v60 {
		v128 = v60
		goto L2
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 8)))
	if v92 != v16 {
		goto L14
	} else {
		goto L19
	}
L18:
	;
	goto L14
L19:
	;
	v294 = v76
	v306 = int32(0)
	goto L1
L20:
	;
	goto L13
L21:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	if v47 != v110 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v128 = v60
	goto L2
L23:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v119 != 0 {
		v98 = v119
		goto L21
	} else {
		goto L32
	}
L24:
	;
	if base.Ui32(v48) <= base.Ui32(v110) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 8)))
	if v116 != v16 {
		goto L23
	} else {
		goto L31
	}
L27:
	;
	v113 = base.I32_rem_u_s(v110, v48)
	v114 = v113
	goto L29
L28:
	;
	v114 = v110
	goto L29
L29:
	;
	if v114 != v60 {
		v128 = v60
		goto L2
	} else {
		goto L30
	}
L30:
	;
	goto L23
L31:
	;
	v294 = v98
	v306 = int32(0)
	goto L1
L32:
	;
	goto L22
L33:
	;
	return
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(0)
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 8))) = v140
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 1))) = uint8(v142)
	v144 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v148 = base.F32_convert_i32_u(v145 + int32(1))
	if v48 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v254 = v251 + v250<<(uint(int32(2))%32)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	if v255 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L36:
	;
	if base.F32_lt(base.F32_mul(v144, base.F32_convert_i32_u(v48)), v148) == int32(0) {
		v248 = v48
		v250 = v128
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L41
L39:
	;
	goto L38
L40:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v240 = v238 - int32(1)
	if v238&v240 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L41:
	;
	v155 = int32(1)
	v165 = base.B2i32(v48&(v48-v155) != int32(0)) | base.B2i32(base.Ui32(v48) < base.Ui32(int32(3))) | v48<<(uint(v155)%32)
	v168 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(v148, v144)))
	if base.Ui32(v168) < base.Ui32(v165) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L40
L43:
	;
	v219 = int32(m.ExcTag)
	v220 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	if v135 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L44:
	;
	if base.Ui32(v182) <= base.Ui32(v181) {
		goto L53
	} else {
		goto L54
	}
L45:
	;
	v170 = v165
	goto L47
L46:
	;
	v170 = v168
	goto L47
L47:
	;
	if v170 == int32(1) {
		v181 = v48
		v182 = int32(2)
		goto L44
	} else {
		goto L48
	}
L48:
	;
	if v170&(v170-int32(1)) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v181 = v48
	v182 = v170
	goto L44
L50:
	;
	goto L51
L51:
	;
	v178 = F__ZNSt3__212__next_primeEm(m, v170)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L43
	} else {
		goto L52
	}
L52:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v181 = v180
	v182 = v178
	goto L44
L53:
	;
	if base.Ui32(v181) <= base.Ui32(v182) {
		goto L40
	} else {
		goto L56
	}
L54:
	;
	v213 = v182
	goto L55
L55:
	;
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m, l1, v213)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L43
	} else {
		goto L69
	}
L56:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v187 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v190 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(v185), v187)))
	if base.Ui32(v181) < base.Ui32(int32(3)) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if base.Ui32(v208) < base.Ui32(v182) {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	v206 = F__ZNSt3__212__next_primeEm(m, v190)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L43
	} else {
		goto L64
	}
L59:
	;
	if base.Ui32(int32(1)) < base.Ui32(base.I32_popcnt(v181)) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v196 = int32(1)
	if base.Ui32(v190) < base.Ui32(int32(2)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v205 = v190
	goto L63
L62:
	;
	v205 = v196 << (uint(int32(32)-base.I32_clz(v190-v196)) % 32)
	goto L63
L63:
	;
	v208 = v205
	goto L57
L64:
	;
	v208 = v206
	goto L57
L65:
	;
	v210 = v182
	goto L67
L66:
	;
	v210 = v208
	goto L67
L67:
	;
	if base.Ui32(v181) <= base.Ui32(v210) {
		goto L40
	} else {
		goto L68
	}
L68:
	;
	v213 = v210
	goto L55
L69:
	;
	goto L42
L70:
	;
	{
		m.ExcTag = uint32(v219)
		m.ExcVals[0] = uint64(v220)
		m.ExcPending = 1
	}
	goto L33
L71:
	;
	F_dlfree(m, v135)
	mBase = m.M
	goto L70
L72:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v226 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v230 = F_malloc_usable_size(m, v135)
	mBase = m.M
	v233 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v230))
	goto L71
L74:
	;
	v248 = v238
	v250 = v47 & v240
	goto L35
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v47) < base.Ui32(v238) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v248 = v238
	v250 = v47
	goto L35
L78:
	;
	goto L79
L79:
	;
	v246 = base.I32_rem_u_s(v47, v238)
	v248 = v238
	v250 = v246
	goto L35
L80:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v288 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v287 + v288
	v294 = v135
	v306 = v288
	goto L1
L81:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = l1 + int32(8)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if v264 == int32(0) {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v135
	goto L80
L84:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 4, 4)))
	v269 = v248 - int32(1)
	if v248&v269 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+v276<<(uint(int32(2))%32))), 0, 4))) = v135
	goto L80
L86:
	;
	v276 = v267 & v269
	goto L85
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(v267) < base.Ui32(v248) {
		v276 = v267
		goto L85
	} else {
		goto L89
	}
L89:
	;
	v275 = base.I32_rem_u_s(v267, v248)
	v276 = v275
	goto L85
}
