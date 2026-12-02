package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212system_errorC2EiRKNS_14error_categoryEPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int64
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int64
	_ = v134
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l1
	v15 = F_strlen(m, l3)
	mBase = m.M
	if base.Ui32(v15) < base.Ui32(int32(2147483640)) {
		if base.Ui32(int32(11)) <= base.Ui32(v15) {
			v21 = v15 | int32(7)
			v24 = F__Znwm(m, v21+int32(1))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v21 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v15
				v36 = v24
				if v15 == int32(0) {
					v41 = v36
				} else {
					base.MemoryCopy(m, v36, l3, v15)
					v41 = v36
				}
				v44 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v41)), 0, 1))) = uint8(v44)
				F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m, v11+int32(20), v11+int32(12), v11)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					v78 = int32(m.ExcTag)
					v79 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))))
					if v82 < int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
						if v86 == int32(0) {
						} else {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v90 == int32(0) {
							} else {
								v94 = F_malloc_usable_size(m, v86)
								mBase = m.M
								v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
							}
						}
						F_dlfree(m, v86)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v78)
						m.ExcVals[0] = uint64(v79)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					v54 = F__ZNSt13runtime_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, l0, v11+int32(20))
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						v56 = int32(m.ExcTag)
						v57 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 31, 1))))
						if v60 < int32(0) {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
							if v64 == int32(0) {
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v68 == int32(0) {
								} else {
									v72 = F_malloc_usable_size(m, v64)
									mBase = m.M
									v75 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v72))
								}
							}
							F_dlfree(m, v64)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v56)
							m.ExcVals[0] = uint64(v57)
							m.ExcPending = 1
						}
						v78 = int32(m.ExcTag)
						v79 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))))
						if v82 < int32(0) {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
							if v86 == int32(0) {
							} else {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v90 == int32(0) {
								} else {
									v94 = F_malloc_usable_size(m, v86)
									mBase = m.M
									v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
								}
							}
							F_dlfree(m, v86)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v78)
							m.ExcVals[0] = uint64(v79)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						v102 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 31, 1))))
						if v102 < int32(0) {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
							if v106 == int32(0) {
							} else {
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v110 == int32(0) {
								} else {
									v114 = F_malloc_usable_size(m, v106)
									mBase = m.M
									v117 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v114))
								}
							}
							F_dlfree(m, v106)
							mBase = m.M
						} else {
						}
						v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))))
						if v119 < int32(0) {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
							if v123 == int32(0) {
							} else {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v127 == int32(0) {
								} else {
									v131 = F_malloc_usable_size(m, v123)
									mBase = m.M
									v134 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v131))
								}
							}
							F_dlfree(m, v123)
							mBase = m.M
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(8962344)
						m.G0 = v11 + int32(32)
						return v54
					}
				}
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))) = uint8(v15)
			if v15 == int32(0) {
				v41 = v11
			} else {
				v36 = v11
				if v15 == int32(0) {
					v41 = v36
				} else {
					base.MemoryCopy(m, v36, l3, v15)
					v41 = v36
				}
			}
			v44 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v41)), 0, 1))) = uint8(v44)
			F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m, v11+int32(20), v11+int32(12), v11)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				v78 = int32(m.ExcTag)
				v79 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))))
				if v82 < int32(0) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
					if v86 == int32(0) {
					} else {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v90 == int32(0) {
						} else {
							v94 = F_malloc_usable_size(m, v86)
							mBase = m.M
							v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
						}
					}
					F_dlfree(m, v86)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v78)
					m.ExcVals[0] = uint64(v79)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v54 = F__ZNSt13runtime_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, l0, v11+int32(20))
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					v56 = int32(m.ExcTag)
					v57 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 31, 1))))
					if v60 < int32(0) {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
						if v64 == int32(0) {
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v68 == int32(0) {
							} else {
								v72 = F_malloc_usable_size(m, v64)
								mBase = m.M
								v75 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v72))
							}
						}
						F_dlfree(m, v64)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v56)
						m.ExcVals[0] = uint64(v57)
						m.ExcPending = 1
					}
					v78 = int32(m.ExcTag)
					v79 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))))
					if v82 < int32(0) {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
						if v86 == int32(0) {
						} else {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v90 == int32(0) {
							} else {
								v94 = F_malloc_usable_size(m, v86)
								mBase = m.M
								v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
							}
						}
						F_dlfree(m, v86)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v78)
						m.ExcVals[0] = uint64(v79)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					v102 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 31, 1))))
					if v102 < int32(0) {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
						if v106 == int32(0) {
						} else {
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v110 == int32(0) {
							} else {
								v114 = F_malloc_usable_size(m, v106)
								mBase = m.M
								v117 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v114))
							}
						}
						F_dlfree(m, v106)
						mBase = m.M
					} else {
					}
					v119 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))))
					if v119 < int32(0) {
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
						if v123 == int32(0) {
						} else {
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v127 == int32(0) {
							} else {
								v131 = F_malloc_usable_size(m, v123)
								mBase = m.M
								v134 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v131))
							}
						}
						F_dlfree(m, v123)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(8962344)
					m.G0 = v11 + int32(32)
					return v54
				}
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v101 = m.ExcPending
		if v101 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__215recursive_mutex4lockEv(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = F___pthread_mutex_lock(m, l0)
	if v2 != 0 {
		F__ZNSt3__220__throw_system_errorEiPKc(m, v2, int32(8684464))
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return
	}
}
func F__ZNSt3__218condition_variable10notify_allEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(0) {
		v9 = F___private_cond_signal(m, l0, int32(-1))
		mBase = m.M
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v10 != 0 {
			v12 = l0 + int32(8)
			for {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v19 = base.AtomicRmwCmpxchg32(m, v12, int32(0), v15, v15+int32(1))
				if v15 != v19 {
					continue
				} else {
					break
				}
				break
			}
			F___wasilibc_futex_wake_wasix(m, v12, int32(2147483647))
			mBase = m.M
		} else {
		}
	}
	return
}
func F__ZNSt3__221recursive_timed_mutexC2Ev(m *base.Module, l0 int32) int32 {
	base.MemoryFill(m, l0, int32(0), int32(80))
	return l0
}
func F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE5clearEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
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
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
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
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v8 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = int32(0)
	v85 = (v79 - v75) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v85) {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v75 = v9
	v79 = v8
	v80 = l0 + int32(20)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v14 = l0 + int32(20)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v16 = int32(7)
	v18 = int32(33554428)
	v20 = v9 + int32(base.Ui32(v15)>>(uint(v16)%32))&v18
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = int32(511)
	v24 = int32(3)
	v26 = v21 + v15&v22<<(uint(v24)%32)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v28 = v27 + v15
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(base.Ui32(v28)>>(uint(v16)%32))&v18)), 0, 4)))
	v39 = v34 + v28&v22<<(uint(v24)%32)
	if v26 == v39 {
		v75 = v9
		v79 = v8
		v80 = v14
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v43 = v26
	v45 = v20
	goto L6
L6:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v48 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v75 = v72
	v79 = v73
	v80 = v14
	goto L1
L8:
	;
	v61 = v43 + int32(8)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v61-v62 == int32(4096) {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	v53 = base.AtomicRmwAdd32(m, v48, int32(4), int32(-1))
	if v53 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	m.T0[v55].(func(*base.Module, int32))(m, v48)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return
L12:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v48)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	goto L8
L14:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v69 = v66
	v70 = v45 + int32(4)
	goto L16
L15:
	;
	v69 = v61
	v70 = v45
	goto L16
L16:
	;
	if v69 != v39 {
		v43 = v69
		v45 = v70
		goto L6
	} else {
		goto L17
	}
L17:
	;
	goto L7
L18:
	;
	v89 = v75
	goto L21
L19:
	;
	v120 = v85
	goto L20
L20:
	;
	switch v120 - int32(1) {
	case 0:
		v129 = int32(256)
		goto L29
	case 1:
		goto L30
	default:
		goto L28
	}
L21:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v95 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v120 = v115
	goto L20
L23:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v110 = v108 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v114 = int32(2)
	v115 = (v112 - v110) >> (uint(v114) % 32)
	if base.Ui32(v114) < base.Ui32(v115) {
		v89 = v110
		goto L21
	} else {
		goto L27
	}
L24:
	;
	F_dlfree(m, v95)
	mBase = m.M
	goto L23
L25:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v99 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v103 = F_malloc_usable_size(m, v95)
	mBase = m.M
	v106 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v103))
	goto L24
L27:
	;
	goto L22
L28:
	;
	return
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v129
	goto L28
L30:
	;
	v129 = int32(512)
	goto L29
}
func F__ZNSt3__25stollERKNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPmi(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v110 int64
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int64
	_ = v178
	var v180 int32
	_ = v180
	var v185 int64
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int64
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int64
	_ = v259
	var v261 int32
	_ = v261
	var v266 int64
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int64
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v296 int32
	_ = v296
	var v297 int64
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8575404, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(4))), 0, 1))) = uint8(v18)
	v20 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))) = uint8(v20)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 5, 1))) = uint8(v4)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8575400, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v4
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v30 < v4 {
		v33 = v29
	} else {
		v33 = l0
	}
	v34 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v36
	v39 = v13 + int32(12)
	v40 = m.G0
	v42 = v40 - int32(208)
	m.G0 = v42
	base.MemoryFill(m, v42+int32(8), v36, int32(136))
	v51 = int32(4)
	v52 = v42 + int32(144) | v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4))) = int32(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = int32(64)
	v70 = v33 - v51
	for {
		v75 = v70 + int32(4)
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
		if v76 == int32(0) {
			v83 = int32(0)
		} else {
			v80 = F_wcschr(m, v76)
			mBase = m.M
			v83 = base.B2i32(v80 != int32(0))
		}
		if v83 != 0 {
			v70 = v75
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 4))) = v75
	v86 = v42 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 104, 8))) = int64(0)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 112, 8))) = base.I64_extend_i32_s(v91 - v92)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 100, 4))) = v96
	v110 = F___intscan(m, v42+int32(8), l2, int32(1), int64(-9223372036854775807-1))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		v296 = int32(m.ExcTag)
		v297 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v13
		v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
		if v300 < int32(0) {
			v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			F___wrap_free(m, v304)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v296)
			m.ExcVals[0] = uint64(v297)
			m.ExcPending = 1
		}
		return int64(0)
	} else {
		if v39 != 0 {
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 120, 4)))
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
			v116 = v112 + (v113 - v114)
			if v116 != 0 {
				v120 = v75 + v116<<(uint(int32(2))%32)
			} else {
				v120 = v33
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v120
		} else {
		}
		m.G0 = v42 + int32(208)
		v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v35
		if v126 == int32(68) {
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
			if v131 < int32(0) {
				v134 = v130
			} else {
				v134 = v131
			}
			v136 = v134 + int32(14)
			if base.Ui32(int32(2147483640)) <= base.Ui32(v136) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v140 = m.ExcPending
				if v140 != 0 {
					v296 = int32(m.ExcTag)
					v297 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v13
					v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
					if v300 < int32(0) {
						v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
						v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						F___wrap_free(m, v304)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v296)
						m.ExcVals[0] = uint64(v297)
						m.ExcPending = 1
					}
					return int64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(v136) <= base.Ui32(int32(10)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))) = uint8(v136)
					v165 = v13 + int32(16)
					if v134 == int32(0) {
						v174 = v165
					} else {
						v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						if v131 < int32(0) {
							v172 = v169
						} else {
							v172 = v13
						}
						base.MemoryCopy(m, v165, v172, v134)
						v174 = v165
					}
					v176 = v134 + v174
					v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 8))) = v178
					v180 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 1))) = uint8(v180)
					v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(6))), 0, 8))) = v185
					v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
					v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
					if v190 < int32(0) {
						v193 = v187
					} else {
						v193 = v13 + int32(16)
					}
					F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v193)
					mBase = m.M
					v195 = m.ExcPending
					if v195 != 0 {
						v196 = int32(m.ExcTag)
						v197 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v201 = v13 + int32(16)
						v202 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 11, 1))))
						if v202 < int32(0) {
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
							v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
							F___wrap_free(m, v206)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v196)
							m.ExcVals[0] = uint64(v197)
							m.ExcPending = 1
						}
						v296 = int32(m.ExcTag)
						v297 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v300 < int32(0) {
							v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v304)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v296)
							m.ExcVals[0] = uint64(v297)
							m.ExcPending = 1
						}
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v155 = v136 | int32(7) + int32(1)
					v156 = F__Znwm(m, v155)
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						v296 = int32(m.ExcTag)
						v297 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v300 < int32(0) {
							v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v304)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v296)
							m.ExcVals[0] = uint64(v297)
							m.ExcPending = 1
						}
						return int64(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v136
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v156
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v155 | int32(-2147483648)
						if v134 == int32(0) {
							v174 = v156
						} else {
							v165 = v156
							if v134 == int32(0) {
								v174 = v165
							} else {
								v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								if v131 < int32(0) {
									v172 = v169
								} else {
									v172 = v13
								}
								base.MemoryCopy(m, v165, v172, v134)
								v174 = v165
							}
						}
						v176 = v134 + v174
						v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 8))) = v178
						v180 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 1))) = uint8(v180)
						v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(6))), 0, 8))) = v185
						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
						v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
						if v190 < int32(0) {
							v193 = v187
						} else {
							v193 = v13 + int32(16)
						}
						F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v193)
						mBase = m.M
						v195 = m.ExcPending
						if v195 != 0 {
							v196 = int32(m.ExcTag)
							v197 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v201 = v13 + int32(16)
							v202 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 11, 1))))
							if v202 < int32(0) {
								v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
								v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
								F___wrap_free(m, v206)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v196)
								m.ExcVals[0] = uint64(v197)
								m.ExcPending = 1
							}
							v296 = int32(m.ExcTag)
							v297 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v300 < int32(0) {
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v304)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v296)
								m.ExcVals[0] = uint64(v297)
								m.ExcPending = 1
							}
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		} else {
			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			if v209 != v33 {
				if l1 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = (v209 - v33) >> (uint(int32(2)) % 32)
				} else {
				}
				v313 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
				if v313 < int32(0) {
					v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
					v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					F___wrap_free(m, v317)
					mBase = m.M
				} else {
				}
				m.G0 = v13 + int32(32)
				return v110
			} else {
				v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				v212 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
				if v212 < int32(0) {
					v215 = v211
				} else {
					v215 = v212
				}
				v217 = v215 + int32(15)
				if base.Ui32(int32(2147483640)) <= base.Ui32(v217) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v221 = m.ExcPending
					if v221 != 0 {
						v296 = int32(m.ExcTag)
						v297 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v300 < int32(0) {
							v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v304)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v296)
							m.ExcVals[0] = uint64(v297)
							m.ExcPending = 1
						}
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v217) <= base.Ui32(int32(10)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))) = uint8(v217)
						v246 = v13 + int32(16)
						if v215 == int32(0) {
							v255 = v246
						} else {
							v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							if v212 < int32(0) {
								v253 = v250
							} else {
								v253 = v13
							}
							base.MemoryCopy(m, v246, v253, v215)
							v255 = v246
						}
						v257 = v215 + v255
						v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 8))) = v259
						v261 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 15, 1))) = uint8(v261)
						v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(7))), 0, 8))) = v266
						v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
						v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
						if v271 < int32(0) {
							v274 = v268
						} else {
							v274 = v13 + int32(16)
						}
						F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v274)
						mBase = m.M
						v276 = m.ExcPending
						if v276 != 0 {
							v277 = int32(m.ExcTag)
							v278 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v282 = v13 + int32(16)
							v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 11, 1))))
							if v283 < int32(0) {
								v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
								v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
								F___wrap_free(m, v287)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v277)
								m.ExcVals[0] = uint64(v278)
								m.ExcPending = 1
							}
							v296 = int32(m.ExcTag)
							v297 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v300 < int32(0) {
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v304)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v296)
								m.ExcVals[0] = uint64(v297)
								m.ExcPending = 1
							}
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v236 = v217 | int32(7) + int32(1)
						v237 = F__Znwm(m, v236)
						mBase = m.M
						v238 = m.ExcPending
						if v238 != 0 {
							v296 = int32(m.ExcTag)
							v297 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v300 < int32(0) {
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v304)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v296)
								m.ExcVals[0] = uint64(v297)
								m.ExcPending = 1
							}
							return int64(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v217
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v237
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v236 | int32(-2147483648)
							if v215 == int32(0) {
								v255 = v237
							} else {
								v246 = v237
								if v215 == int32(0) {
									v255 = v246
								} else {
									v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
									if v212 < int32(0) {
										v253 = v250
									} else {
										v253 = v13
									}
									base.MemoryCopy(m, v246, v253, v215)
									v255 = v246
								}
							}
							v257 = v215 + v255
							v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 8))) = v259
							v261 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 15, 1))) = uint8(v261)
							v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(7))), 0, 8))) = v266
							v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
							v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
							if v271 < int32(0) {
								v274 = v268
							} else {
								v274 = v13 + int32(16)
							}
							F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v274)
							mBase = m.M
							v276 = m.ExcPending
							if v276 != 0 {
								v277 = int32(m.ExcTag)
								v278 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v282 = v13 + int32(16)
								v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 11, 1))))
								if v283 < int32(0) {
									v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
									v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
									F___wrap_free(m, v287)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v277)
									m.ExcVals[0] = uint64(v278)
									m.ExcPending = 1
								}
								v296 = int32(m.ExcTag)
								v297 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
								if v300 < int32(0) {
									v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
									v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
									F___wrap_free(m, v304)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v296)
									m.ExcVals[0] = uint64(v297)
									m.ExcPending = 1
								}
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__26chrono12steady_clock3nowEv(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v19 = F___wasi_clock_time_get(m, int32(1), int64(1), v14+int32(8))
	mBase = m.M
	if v19 != 0 {
		v20 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v19
		v36 = int32(-1)
	} else {
		v23 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v23
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
		v26 = int64(1000000000)
		v27 = base.I64_div_u_s(v25, v26)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v27
		v31 = v25 - v27*v26
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = uint32(v31)
		v36 = v23
	}
	m.G0 = v14 + int32(16)
	if v36 == int32(0) {
		v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
		v56 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))))
		m.G0 = v6 + int32(16)
		return v56 + v55*int64(1000000000)
	} else {
		v42 = m.G1
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
		F__ZNSt3__220__throw_system_errorEiPKc(m, v43, int32(8685587))
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int64(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__26chrono12system_clock3nowEv(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v19 = F___wasi_clock_time_get(m, int32(0), int64(1), v14+int32(8))
	mBase = m.M
	if v19 != 0 {
		v20 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v19
		v36 = int32(-1)
	} else {
		v23 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v23
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
		v26 = int64(1000000000)
		v27 = base.I64_div_u_s(v25, v26)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v27
		v31 = v25 - v27*v26
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = uint32(v31)
		v36 = v23
	}
	m.G0 = v14 + int32(16)
	if v36 == int32(0) {
		v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		m.G0 = v6 + int32(16)
		v61 = base.I32_div_s(v56, int32(1000))
		return base.I64_extend_i32_s(v61) + v55*int64(1000000)
	} else {
		v42 = m.G1
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
		F__ZNSt3__220__throw_system_errorEiPKc(m, v43, int32(8685550))
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int64(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__26locale14__install_ctorERKS0_PNS0_5facetEl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v16 int64
	_ = v16
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	v7 = m.G0
	if l2 != 0 {
		v9 = F__Znwm(m, int32(156))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			v14 = int32(0)
			v15 = int32(m.ExcTag)
			v16 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			if v14 == int32(0) {
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v22 == int32(0) {
				} else {
					v26 = F_malloc_usable_size(m, v14)
					mBase = m.M
					v29 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v26))
				}
			}
			F_dlfree(m, v14)
			mBase = m.M
			{
				m.ExcTag = uint32(v15)
				m.ExcVals[0] = uint64(v16)
				m.ExcPending = 1
			}
			return
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v12 = F__ZNSt3__26locale5__impC2ERKS1_PNS0_5facetEl(m, v9, v11, l2, l3)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				v14 = v9
				v15 = int32(m.ExcTag)
				v16 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				if v14 == int32(0) {
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v22 == int32(0) {
					} else {
						v26 = F_malloc_usable_size(m, v14)
						mBase = m.M
						v29 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v26))
					}
				}
				F_dlfree(m, v14)
				mBase = m.M
				{
					m.ExcTag = uint32(v15)
					m.ExcVals[0] = uint64(v16)
					m.ExcPending = 1
				}
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12
				v37 = v12
				v41 = base.AtomicRmwAdd32(m, v37, int32(4), int32(1))
				return
			}
		}
	} else {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32
		if v32 == int32(27462352) {
		} else {
			v37 = v32
			v41 = base.AtomicRmwAdd32(m, v37, int32(4), int32(1))
		}
		return
	}
}
func F__ZNSt3__26localeC2ERKS0_S2_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v38 int32
	_ = v38
	v7 = m.G0
	v9 = F__Znwm(m, int32(156))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		v15 = int32(0)
		v16 = int32(m.ExcTag)
		v17 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		if v15 == int32(0) {
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v23 == int32(0) {
			} else {
				v27 = F_malloc_usable_size(m, v15)
				mBase = m.M
				v30 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v27))
			}
		}
		F_dlfree(m, v15)
		mBase = m.M
		{
			m.ExcTag = uint32(v16)
			m.ExcVals[0] = uint64(v17)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v13 = F__ZNSt3__26locale5__impC2ERKS1_S3_i(m, v9, v11, v12, l3)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			v15 = v9
			v16 = int32(m.ExcTag)
			v17 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			if v15 == int32(0) {
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v23 == int32(0) {
				} else {
					v27 = F_malloc_usable_size(m, v15)
					mBase = m.M
					v30 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v27))
				}
			}
			F_dlfree(m, v15)
			mBase = m.M
			{
				m.ExcTag = uint32(v16)
				m.ExcVals[0] = uint64(v17)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
			v38 = base.AtomicRmwAdd32(m, v13, int32(4), int32(1))
			return l0
		}
	}
}
func F__ZNSt3__26localeaSERKS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v4 != int32(27462352) {
		v9 = base.AtomicRmwAdd32(m, v4, int32(4), int32(1))
	} else {
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 == int32(27462352) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
		return l0
	} else {
		v15 = base.AtomicRmwAdd32(m, v10, int32(4), int32(-1))
		if v15 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
			return l0
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
			m.T0[v17].(func(*base.Module, int32))(m, v10)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
				return l0
			}
		}
	}
}
func F__ZNSt3__26threadC2IZN7Manager4openERK5FrameEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS8_DpOT0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v82 int32
	_ = v82
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = F__Znwm(m, int32(4))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		v16 = int32(0)
		v17 = int32(m.ExcTag)
		v18 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		if v16 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v24 == int32(0) {
			} else {
				v28 = F_malloc_usable_size(m, v16)
				mBase = m.M
				v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
			}
		}
		F_dlfree(m, v16)
		mBase = m.M
		{
			m.ExcTag = uint32(v17)
			m.ExcVals[0] = uint64(v18)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v14 = F__ZNSt3__215__thread_structC2Ev(m, v12)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			v16 = v12
			v17 = int32(m.ExcTag)
			v18 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			if v16 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v24 == int32(0) {
				} else {
					v28 = F_malloc_usable_size(m, v16)
					mBase = m.M
					v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
				}
			}
			F_dlfree(m, v16)
			mBase = m.M
			{
				m.ExcTag = uint32(v17)
				m.ExcVals[0] = uint64(v18)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v14
			v38 = F__Znwm(m, int32(16))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				v75 = int32(m.ExcTag)
				v76 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v9+int32(12))
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
				} else {
					{
						m.ExcTag = uint32(v75)
						m.ExcVals[0] = uint64(v76)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v14
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v41
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 8))) = v43
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v38
				v52 = F___wrap_pthread_create(m, l0, int32(0), int32(118), v38)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v64 = int32(m.ExcTag)
					v65 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager4openERK5FrameEUlvE_EEENS3_ISB_EEED2B8ne200100Ev(m, v9+int32(8))
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
					}
					v75 = int32(m.ExcTag)
					v76 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v9+int32(12))
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
					} else {
						{
							m.ExcTag = uint32(v75)
							m.ExcVals[0] = uint64(v76)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v52 == int32(0) {
						m.G0 = v9 + int32(16)
						return l0
					} else {
						F__ZNSt3__220__throw_system_errorEiPKc(m, v52, int32(8683714))
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							v64 = int32(m.ExcTag)
							v65 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager4openERK5FrameEUlvE_EEENS3_ISB_EEED2B8ne200100Ev(m, v9+int32(8))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
							}
							v75 = int32(m.ExcTag)
							v76 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v9+int32(12))
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
							} else {
								{
									m.ExcTag = uint32(v75)
									m.ExcVals[0] = uint64(v76)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__26vectorIN5tpool5aiocbENS_9allocatorIS2_EEE8__appendEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v161 int32
	_ = v161
	var v162, v162__h uint64
	_, _ = v162, v162__h
	var v163 int32
	_ = v163
	var v164, v164__h uint64
	_, _ = v164, v164__h
	var v165 int64
	_ = v165
	var v166 int32
	_ = v166
	var v177 int32
	_ = v177
	var v181 int64
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v231 int64
	_ = v231
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v22 = base.I32_div_s(v18-v19, int32(80))
	if base.Ui32(l1) <= base.Ui32(v22) {
		if l1 != 0 {
			v25 = l1 * int32(80)
			v28 = v25
			v29 = v19
			for {
				v41 = v29 + int32(44)
				v42 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v42
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v42
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v42
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(16855996)
				v53 = int32(80)
				v56 = v28 - v53
				if v56 != 0 {
					v28 = v56
					v29 = v29 + v53
					continue
				} else {
					break
				}
				break
			}
			v70 = v19 + v25
		} else {
			v70 = v19
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v70
		m.G0 = v16 + int32(32)
		return
	} else {
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v73 = v19 - v72
		v75 = base.I32_div_s(v73, int32(80))
		v76 = v75 + l1
		if base.Ui32(int32(53687092)) <= base.Ui32(v76) {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v252 = m.ExcPending
			if v252 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = l0
			v84 = base.I32_div_s(v18-v72, int32(80))
			v86 = v84 << (uint(int32(1)) % 32)
			if base.Ui32(v76) < base.Ui32(v86) {
				v88 = v86
			} else {
				v88 = v76
			}
			if base.Ui32(int32(26843545)) <= base.Ui32(v84) {
				v91 = int32(53687091)
			} else {
				v91 = v88
			}
			if v91 != 0 {
				if base.Ui32(int32(53687092)) <= base.Ui32(v91) {
					F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
					mBase = m.M
					v250 = m.ExcPending
					if v250 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v96 = F__Znwm(m, v91*int32(80))
					mBase = m.M
					v97 = m.ExcPending
					if v97 != 0 {
						return
					} else {
						v98 = v96
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v98
						v100 = int32(80)
						v102 = v98 + v91*v100
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v102
						v104 = v98 + v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v104
						v107 = l1 * v100
						v110 = v107
						v111 = v104
						for {
							v123 = v111 + int32(44)
							v124 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 12, 4))) = v124
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4))) = v124
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4))) = v124
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = int32(16855996)
							v135 = int32(80)
							v138 = v110 - v135
							if v138 != 0 {
								v110 = v138
								v111 = v111 + v135
								continue
							} else {
								break
							}
							break
						}
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v143 = base.I32_div_s(v139-v140, int32(-80))
						v146 = v104 + v143*int32(80)
						if v140 != v139 {
							v149 = v140
							v150 = v146
							for {
								v161 = int32(0)
								v162, v162__h = base.Simd_p_v128_load_rng(m, v149, v161, int32(0), int32(32))
								v163 = int32(16)
								v164, v164__h = base.Simd_p_v128_load_nc(m, v149, v163)
								v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 32, 8)))
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(44))), 0, 4))) = int32(16855996)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 40, 4))) = v166
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 32, 8))) = v165
								base.Simd_p_v128_store(m, v150, v163, v164, v164__h)
								base.Simd_p_v128_store(m, v150, v161, v162, v162__h)
								v177 = int32(48)
								v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v177)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v177)), 0, 8))) = v181
								v183 = int32(56)
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v183)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v183)), 0, 4))) = v187
								v189 = int32(-64)
								v194, v194__h = base.Simd_p_fx119(m, v149-v189, v161, v150-v189)
								v197 = int32(80)
								v200 = v149 + v197
								if v200 != v139 {
									v149 = v200
									v150 = v150 + v197
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v104 + v107
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v146
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v102
						if v140 == int32(0) {
						} else {
							if v140 == int32(0) {
							} else {
								v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v224 == int32(0) {
								} else {
									v228 = F_malloc_usable_size(m, v140)
									mBase = m.M
									v231 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v228))
								}
							}
							F_dlfree(m, v140)
							mBase = m.M
						}
						m.G0 = v16 + int32(32)
						return
					}
				}
			} else {
				v98 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v98
				v100 = int32(80)
				v102 = v98 + v91*v100
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v102
				v104 = v98 + v73
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v104
				v107 = l1 * v100
				v110 = v107
				v111 = v104
				for {
					v123 = v111 + int32(44)
					v124 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 12, 4))) = v124
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4))) = v124
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4))) = v124
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = int32(16855996)
					v135 = int32(80)
					v138 = v110 - v135
					if v138 != 0 {
						v110 = v138
						v111 = v111 + v135
						continue
					} else {
						break
					}
					break
				}
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v143 = base.I32_div_s(v139-v140, int32(-80))
				v146 = v104 + v143*int32(80)
				if v140 != v139 {
					v149 = v140
					v150 = v146
					for {
						v161 = int32(0)
						v162, v162__h = base.Simd_p_v128_load_rng(m, v149, v161, int32(0), int32(32))
						v163 = int32(16)
						v164, v164__h = base.Simd_p_v128_load_nc(m, v149, v163)
						v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 32, 8)))
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(44))), 0, 4))) = int32(16855996)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 40, 4))) = v166
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 32, 8))) = v165
						base.Simd_p_v128_store(m, v150, v163, v164, v164__h)
						base.Simd_p_v128_store(m, v150, v161, v162, v162__h)
						v177 = int32(48)
						v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v177)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v177)), 0, 8))) = v181
						v183 = int32(56)
						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v183)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v183)), 0, 4))) = v187
						v189 = int32(-64)
						v194, v194__h = base.Simd_p_fx119(m, v149-v189, v161, v150-v189)
						v197 = int32(80)
						v200 = v149 + v197
						if v200 != v139 {
							v149 = v200
							v150 = v150 + v197
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v104 + v107
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v146
				v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v102
				if v140 == int32(0) {
				} else {
					if v140 == int32(0) {
					} else {
						v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v224 == int32(0) {
						} else {
							v228 = F_malloc_usable_size(m, v140)
							mBase = m.M
							v231 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v228))
						}
					}
					F_dlfree(m, v140)
					mBase = m.M
				}
				m.G0 = v16 + int32(32)
				return
			}
		}
	}
}
func F__ZNSt3__26vectorIP11buf_block_tNS_9allocatorIS2_EEE8__appendEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(l1) <= base.Ui32((v10-v11)>>(uint(int32(2))%32)) {
		if l1 != 0 {
			v17 = l1 << (uint(int32(2)) % 32)
			if v17 != 0 {
				base.MemoryFill(m, v11, int32(0), v17)
			} else {
			}
			v22 = v17 + v11
		} else {
			v22 = v11
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v22
		return
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v25 = v11 - v24
		v27 = v25 >> (uint(int32(2)) % 32)
		v28 = v27 + l1
		if base.Ui32(v28) < base.Ui32(int32(1073741824)) {
			v33 = v10 - v24
			v35 = v33 >> (uint(int32(1)) % 32)
			if base.Ui32(v28) < base.Ui32(v35) {
				v37 = v35
			} else {
				v37 = v28
			}
			if base.Ui32(int32(2147483644)) <= base.Ui32(v33) {
				v40 = int32(1073741823)
			} else {
				v40 = v37
			}
			if v40 != 0 {
				if base.Ui32(int32(1073741824)) <= base.Ui32(v40) {
					F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v45 = F__Znwm(m, v40<<(uint(int32(2))%32))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return
					} else {
						v47 = v45
						v48 = v47 + v25
						v50 = l1 << (uint(int32(2)) % 32)
						if v50 != 0 {
							base.MemoryFill(m, v48, int32(0), v50)
						} else {
						}
						v55 = v48 - v27<<(uint(int32(2))%32)
						if v25 != 0 {
							base.MemoryCopy(m, v55, v24, v25)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v47 + v40<<(uint(int32(2))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v50 + v48
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v55
						if v24 != 0 {
							if v24 == int32(0) {
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v67 == int32(0) {
								} else {
									v71 = F_malloc_usable_size(m, v24)
									mBase = m.M
									v74 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v71))
								}
							}
							F_dlfree(m, v24)
							mBase = m.M
						} else {
						}
						return
					}
				}
			} else {
				v47 = int32(0)
				v48 = v47 + v25
				v50 = l1 << (uint(int32(2)) % 32)
				if v50 != 0 {
					base.MemoryFill(m, v48, int32(0), v50)
				} else {
				}
				v55 = v48 - v27<<(uint(int32(2))%32)
				if v25 != 0 {
					base.MemoryCopy(m, v55, v24, v25)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v47 + v40<<(uint(int32(2))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v50 + v48
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v55
				if v24 != 0 {
					if v24 == int32(0) {
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v67 == int32(0) {
						} else {
							v71 = F_malloc_usable_size(m, v24)
							mBase = m.M
							v74 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v71))
						}
					}
					F_dlfree(m, v24)
					mBase = m.M
				} else {
				}
				return
			}
		} else {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module) {
	var v3 int32
	_ = v3
	F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, int32(8519668))
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int64
	_ = v167
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) < base.Ui32(v14) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13 + int32(4)
		return
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v22 = v13 - v21
		v26 = v22>>(uint(int32(2))%32) + int32(1)
		if base.Ui32(v26) < base.Ui32(int32(1073741824)) {
			v30 = v14 - v21
			v32 = v30 >> (uint(int32(1)) % 32)
			if base.Ui32(v26) < base.Ui32(v32) {
				v34 = v32
			} else {
				v34 = v26
			}
			if base.Ui32(int32(2147483644)) <= base.Ui32(v30) {
				v37 = int32(1073741823)
			} else {
				v37 = v34
			}
			v38 = F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m, v37)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return
			} else {
				v40 = v38 + v22
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v41
				v47 = v40 + int32(4)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v51 = v40 + (v48 - v49)
				if v48 == v49 {
					v144 = v48
				} else {
					v55 = v49 - v48 - int32(4)
					if base.Ui32(v55) < base.Ui32(int32(44)) {
						v99 = v51
						v101 = v48
						v111 = v99
						v113 = v101
						for {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v122
							v124 = int32(4)
							v127 = v113 + v124
							if v127 != v49 {
								v111 = v111 + v124
								v113 = v127
								continue
							} else {
								break
							}
							break
						}
					} else {
						if base.Ui32(int32(-16)) < base.Ui32(v49+v21-(v13+v38)) {
							v99 = v51
							v101 = v48
							v111 = v99
							v113 = v101
							for {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v122
								v124 = int32(4)
								v127 = v113 + v124
								if v127 != v49 {
									v111 = v111 + v124
									v113 = v127
									continue
								} else {
									break
								}
								break
							}
						} else {
							v63 = int32(2)
							v66 = int32(base.Ui32(v55)>>(uint(v63)%32)) + int32(1)
							v68 = v66 & int32(2147483644)
							v70 = v68 << (uint(v63) % 32)
							v75 = v48
							v77 = v51
							v79 = v68
							for {
								v85 = int32(0)
								base.Simd_p_fx0(m, v75, v77)
								v89 = int32(16)
								v94 = v79 - int32(4)
								if v94 != 0 {
									v75 = v75 + v89
									v77 = v77 + v89
									v79 = v94
									continue
								} else {
									break
								}
								break
							}
							if v68 == v66 {
							} else {
								v99 = v51 + v70
								v101 = v48 + v70
								v111 = v99
								v113 = v101
								for {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = v122
									v124 = int32(4)
									v127 = v113 + v124
									if v127 != v49 {
										v111 = v111 + v124
										v113 = v127
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v144 = v141
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38 + v37<<(uint(int32(2))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v47
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51
				if v144 != 0 {
					if v144 == int32(0) {
					} else {
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v160 == int32(0) {
						} else {
							v164 = F_malloc_usable_size(m, v144)
							mBase = m.M
							v167 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v164))
						}
					}
					F_dlfree(m, v144)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v47
				return
			}
		} else {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v97 = m.ExcPending
			if v97 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__28numpunctIwED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16501368)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v8 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v12 == int32(0) {
			} else {
				v16 = F_malloc_usable_size(m, v8)
				mBase = m.M
				v19 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v16))
			}
		}
		F_dlfree(m, v8)
		mBase = m.M
	} else {
	}
	return l0
}
func F__ZNSt3__28time_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	v4 = F__ZNSt3__210__time_putD2Ev(m, l0+int32(8))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v9 == int32(0) {
			} else {
				v13 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v16 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v13))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZNSt3__29to_stringEi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	v12 = v9 + v8
	if l1 < int32(0) {
		v17 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 5, 1))) = uint8(v17)
		v23 = int32(0) - l1
		v24 = v9 + int32(6)
	} else {
		v23 = l1
		v24 = v9 + int32(5)
	}
	v25 = v12 - v24
	if v25 <= int32(9) {
		v29 = int32(1)
		v36 = int32(base.Ui32((int32(32)-base.I32_clz(v23|v29))*int32(1233)) >> (uint(int32(12)) % 32))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36<<(uint(int32(2))%32))), 8961776, 4)))
		if v25 < v36-base.B2i32(base.Ui32(v23) < base.Ui32(v39))+v29 {
			v320 = v12
		} else {
			if base.Ui32(v23) <= base.Ui32(int32(999999)) {
				if base.Ui32(v23) <= base.Ui32(int32(9999)) {
					if base.Ui32(v23) <= base.Ui32(int32(99)) {
						if base.Ui32(v23) <= base.Ui32(int32(9)) {
							v57 = v23 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v57)
							v318 = v24 + int32(1)
						} else {
							v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23<<(uint(int32(1))%32))), 8961824, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v63)
							v318 = v24 + int32(2)
						}
					} else {
						v68 = v23 & int32(65535)
						v70 = base.I32_div_u_s(v68, int32(100))
						if base.Ui32(v23) <= base.Ui32(int32(999)) {
							v74 = v70 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v74)
							v77 = base.I32_rem_u_s(v68, int32(100))
							v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77<<(uint(int32(1))%32))), 8961824, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v80)
							v318 = v24 + int32(3)
						} else {
							v84 = int32(1)
							v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70<<(uint(v84)%32))), 8961824, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v86)
							v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v23-v70*int32(100))&int32(65535)<<(uint(v84)%32))), 8961824, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v95)
							v318 = v24 + int32(4)
						}
					}
				} else {
					v100 = base.I32_div_u_s(v23, int32(10000))
					if base.Ui32(v23) <= base.Ui32(int32(99999)) {
						v104 = v100 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v104)
						v107 = base.I32_rem_u_s(v23, int32(10000))
						v108 = int32(100)
						v109 = base.I32_div_u_s(v107, v108)
						v110 = int32(1)
						v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109<<(uint(v110)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v112)
						v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v107-v109*v108)&int32(65535)<<(uint(v110)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v121)
						v318 = v24 + int32(5)
					} else {
						v125 = int32(1)
						v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100<<(uint(v125)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v127)
						v131 = v23 - v100*int32(10000)
						v132 = int32(65535)
						v134 = int32(100)
						v135 = base.I32_div_u_s(v131&v132, v134)
						v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135<<(uint(v125)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v138)
						v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v131-v135*v134)&v132<<(uint(v125)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v147)
						v318 = v24 + int32(6)
					}
				}
			} else {
				if base.Ui32(v23) <= base.Ui32(int32(99999999)) {
					v154 = base.I32_div_u_s(v23, int32(1000000))
					if base.Ui32(v23) <= base.Ui32(int32(9999999)) {
						v158 = v154 + int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v158)
						v161 = base.I32_rem_u_s(v23, int32(1000000))
						v162 = int32(10000)
						v163 = base.I32_div_u_s(v161, v162)
						v164 = int32(1)
						v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163<<(uint(v164)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v166)
						v170 = v161 - v163*v162
						v171 = int32(65535)
						v173 = int32(100)
						v174 = base.I32_div_u_s(v170&v171, v173)
						v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174<<(uint(v164)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v177)
						v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v170-v174*v173)&v171<<(uint(v164)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v186)
						v318 = v24 + int32(7)
					} else {
						v190 = int32(1)
						v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154<<(uint(v190)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v192)
						v196 = v23 - v154*int32(1000000)
						v197 = int32(10000)
						v198 = base.I32_div_u_s(v196, v197)
						v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198<<(uint(v190)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v201)
						v205 = v196 - v198*v197
						v206 = int32(65535)
						v208 = int32(100)
						v209 = base.I32_div_u_s(v205&v206, v208)
						v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209<<(uint(v190)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v212)
						v221 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v205-v209*v208)&v206<<(uint(v190)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v221)
						v318 = v24 + int32(8)
					}
				} else {
					v226 = base.I32_div_u_s(v23, int32(100000000))
					if base.Ui32(v23) <= base.Ui32(int32(999999999)) {
						v230 = v226 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v230)
						v233 = base.I32_rem_u_s(v23, int32(100000000))
						v234 = int32(1000000)
						v235 = base.I32_div_u_s(v233, v234)
						v236 = int32(1)
						v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235<<(uint(v236)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v238)
						v242 = v233 - v235*v234
						v243 = int32(10000)
						v244 = base.I32_div_u_s(v242, v243)
						v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244<<(uint(v236)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v247)
						v251 = v242 - v244*v243
						v252 = int32(65535)
						v254 = int32(100)
						v255 = base.I32_div_u_s(v251&v252, v254)
						v258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255<<(uint(v236)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v258)
						v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v251-v255*v254)&v252<<(uint(v236)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 2))) = uint16(v267)
						v318 = v24 + int32(9)
					} else {
						v271 = int32(1)
						v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226<<(uint(v271)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v273)
						v277 = v23 - v226*int32(100000000)
						v278 = int32(1000000)
						v279 = base.I32_div_u_s(v277, v278)
						v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279<<(uint(v271)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v282)
						v286 = v277 - v279*v278
						v287 = int32(10000)
						v288 = base.I32_div_u_s(v286, v287)
						v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288<<(uint(v271)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v291)
						v295 = v286 - v288*v287
						v296 = int32(65535)
						v298 = int32(100)
						v299 = base.I32_div_u_s(v295&v296, v298)
						v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299<<(uint(v271)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v302)
						v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v295-v299*v298)&v296<<(uint(v271)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))) = uint16(v311)
						v318 = v24 + int32(10)
					}
				}
			}
			v320 = v318
		}
	} else {
		if base.Ui32(v23) <= base.Ui32(int32(999999)) {
			if base.Ui32(v23) <= base.Ui32(int32(9999)) {
				if base.Ui32(v23) <= base.Ui32(int32(99)) {
					if base.Ui32(v23) <= base.Ui32(int32(9)) {
						v57 = v23 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v57)
						v318 = v24 + int32(1)
					} else {
						v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23<<(uint(int32(1))%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v63)
						v318 = v24 + int32(2)
					}
				} else {
					v68 = v23 & int32(65535)
					v70 = base.I32_div_u_s(v68, int32(100))
					if base.Ui32(v23) <= base.Ui32(int32(999)) {
						v74 = v70 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v74)
						v77 = base.I32_rem_u_s(v68, int32(100))
						v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77<<(uint(int32(1))%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v80)
						v318 = v24 + int32(3)
					} else {
						v84 = int32(1)
						v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70<<(uint(v84)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v86)
						v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v23-v70*int32(100))&int32(65535)<<(uint(v84)%32))), 8961824, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v95)
						v318 = v24 + int32(4)
					}
				}
			} else {
				v100 = base.I32_div_u_s(v23, int32(10000))
				if base.Ui32(v23) <= base.Ui32(int32(99999)) {
					v104 = v100 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v104)
					v107 = base.I32_rem_u_s(v23, int32(10000))
					v108 = int32(100)
					v109 = base.I32_div_u_s(v107, v108)
					v110 = int32(1)
					v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109<<(uint(v110)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v112)
					v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v107-v109*v108)&int32(65535)<<(uint(v110)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v121)
					v318 = v24 + int32(5)
				} else {
					v125 = int32(1)
					v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100<<(uint(v125)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v127)
					v131 = v23 - v100*int32(10000)
					v132 = int32(65535)
					v134 = int32(100)
					v135 = base.I32_div_u_s(v131&v132, v134)
					v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135<<(uint(v125)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v138)
					v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v131-v135*v134)&v132<<(uint(v125)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v147)
					v318 = v24 + int32(6)
				}
			}
		} else {
			if base.Ui32(v23) <= base.Ui32(int32(99999999)) {
				v154 = base.I32_div_u_s(v23, int32(1000000))
				if base.Ui32(v23) <= base.Ui32(int32(9999999)) {
					v158 = v154 + int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v158)
					v161 = base.I32_rem_u_s(v23, int32(1000000))
					v162 = int32(10000)
					v163 = base.I32_div_u_s(v161, v162)
					v164 = int32(1)
					v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163<<(uint(v164)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v166)
					v170 = v161 - v163*v162
					v171 = int32(65535)
					v173 = int32(100)
					v174 = base.I32_div_u_s(v170&v171, v173)
					v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174<<(uint(v164)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v177)
					v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v170-v174*v173)&v171<<(uint(v164)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v186)
					v318 = v24 + int32(7)
				} else {
					v190 = int32(1)
					v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154<<(uint(v190)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v192)
					v196 = v23 - v154*int32(1000000)
					v197 = int32(10000)
					v198 = base.I32_div_u_s(v196, v197)
					v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198<<(uint(v190)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v201)
					v205 = v196 - v198*v197
					v206 = int32(65535)
					v208 = int32(100)
					v209 = base.I32_div_u_s(v205&v206, v208)
					v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209<<(uint(v190)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v212)
					v221 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v205-v209*v208)&v206<<(uint(v190)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v221)
					v318 = v24 + int32(8)
				}
			} else {
				v226 = base.I32_div_u_s(v23, int32(100000000))
				if base.Ui32(v23) <= base.Ui32(int32(999999999)) {
					v230 = v226 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v230)
					v233 = base.I32_rem_u_s(v23, int32(100000000))
					v234 = int32(1000000)
					v235 = base.I32_div_u_s(v233, v234)
					v236 = int32(1)
					v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235<<(uint(v236)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v238)
					v242 = v233 - v235*v234
					v243 = int32(10000)
					v244 = base.I32_div_u_s(v242, v243)
					v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244<<(uint(v236)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v247)
					v251 = v242 - v244*v243
					v252 = int32(65535)
					v254 = int32(100)
					v255 = base.I32_div_u_s(v251&v252, v254)
					v258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255<<(uint(v236)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v258)
					v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v251-v255*v254)&v252<<(uint(v236)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 2))) = uint16(v267)
					v318 = v24 + int32(9)
				} else {
					v271 = int32(1)
					v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226<<(uint(v271)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v273)
					v277 = v23 - v226*int32(100000000)
					v278 = int32(1000000)
					v279 = base.I32_div_u_s(v277, v278)
					v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279<<(uint(v271)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v282)
					v286 = v277 - v279*v278
					v287 = int32(10000)
					v288 = base.I32_div_u_s(v286, v287)
					v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288<<(uint(v271)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v291)
					v295 = v286 - v288*v287
					v296 = int32(65535)
					v298 = int32(100)
					v299 = base.I32_div_u_s(v295&v296, v298)
					v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299<<(uint(v271)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v302)
					v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v295-v299*v298)&v296<<(uint(v271)%32))), 8961824, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))) = uint16(v311)
					v318 = v24 + int32(10)
				}
			}
		}
		v320 = v318
	}
	v323 = v320 - (v9 + int32(5))
	if base.Ui32(v323) < base.Ui32(int32(2147483640)) {
		if base.Ui32(v323) <= base.Ui32(int32(10)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v323)
			v340 = l0
			if v320 == v9+int32(5) {
			} else {
				if v323 == int32(0) {
				} else {
					base.MemoryCopy(m, v340, v9+int32(5), v323)
				}
			}
			v352 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+v323)), 0, 1))) = uint8(v352)
			m.G0 = v9 + int32(16)
			return
		} else {
			v330 = v323 | int32(7)
			v333 = F__Znwm(m, v330+int32(1))
			mBase = m.M
			v334 = m.ExcPending
			if v334 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v330 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v333
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v323
				v340 = v333
				if v320 == v9+int32(5) {
				} else {
					if v323 == int32(0) {
					} else {
						base.MemoryCopy(m, v340, v9+int32(5), v323)
					}
				}
				v352 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+v323)), 0, 1))) = uint8(v352)
				m.G0 = v9 + int32(16)
				return
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v358 = m.ExcPending
		if v358 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__2L12ucs4_to_utf8EPKjS1_RS1_PhS3_RS3_mNS_12codecvt_modeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v195 int32
	_ = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0
	if l7&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v195
L2:
	;
	if l4-l3 < int32(3) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v36 = l0
	goto L4
L4:
	;
	if base.Ui32(v36) < base.Ui32(l1) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	return int32(1)
L6:
	;
	goto L7
L7:
	;
	v18 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3 + v18
	v21 = int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v21)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v23 + v18
	v27 = int32(187)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v27)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v29 + v18
	v33 = int32(191)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v33)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v36 = v35
	goto L4
L8:
	;
	v38 = v36
	goto L11
L9:
	;
	goto L10
L10:
	;
	v195 = int32(0)
	goto L1
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if base.Ui32(l6) < base.Ui32(v46) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return int32(2)
L14:
	;
	goto L15
L15:
	;
	if v46&int32(-2048) == int32(55296) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(2)
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(v46) <= base.Ui32(int32(127)) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v175 = v173 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v175
	if base.Ui32(v175) < base.Ui32(l1) {
		v38 = v175
		goto L11
	} else {
		goto L39
	}
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if l4-v59 <= int32(0) {
		v195 = int32(1)
		goto L1
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(v46) <= base.Ui32(int32(2047)) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v59 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v46)
	goto L19
L24:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if l4-v69 < int32(2) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v93 = l4 - v92
	if base.Ui32(v46) <= base.Ui32(int32(65535)) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	return int32(1)
L28:
	;
	goto L29
L29:
	;
	v75 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v69 + v75
	v81 = int32(base.Ui32(v46)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v81)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v83 + v75
	v90 = v46&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))) = uint8(v90)
	goto L19
L30:
	;
	if v93 < int32(3) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	if v93 < int32(4) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	return int32(1)
L34:
	;
	goto L35
L35:
	;
	v100 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v92 + v100
	v106 = int32(base.Ui32(v46)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v106)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v108 + v100
	v114 = int32(63)
	v116 = int32(128)
	v117 = int32(base.Ui32(v46)>>(uint(int32(6))%32))&v114 | v116
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v117)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v119 + v100
	v126 = v46&v114 | v116
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v126)
	goto L19
L36:
	;
	return int32(1)
L37:
	;
	goto L38
L38:
	;
	v132 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v92 + v132
	v138 = int32(base.Ui32(v46)>>(uint(int32(18))%32)) | int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v138)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v140 + v132
	v146 = int32(63)
	v148 = int32(128)
	v149 = int32(base.Ui32(v46)>>(uint(int32(12))%32))&v146 | v148
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))) = uint8(v149)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v151 + v132
	v160 = int32(base.Ui32(v46)>>(uint(int32(6))%32))&v146 | v148
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v160)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v162 + v132
	v169 = v46&v146 | v148
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v169)
	goto L19
L39:
	;
	goto L12
}
