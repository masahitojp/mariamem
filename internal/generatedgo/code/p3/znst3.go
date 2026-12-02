package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	if v3 != 0 {
		v6 = F__ZNSt3__215__thread_structD2Ev(m, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			if v6 == int32(0) {
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v11 == int32(0) {
				} else {
					v15 = F_malloc_usable_size(m, v6)
					mBase = m.M
					v18 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v15))
				}
			}
			F_dlfree(m, v6)
			mBase = m.M
			return
		}
	} else {
		return
	}
}
func F__ZNSt3__212future_errorC2ENS_10error_codeE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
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
	var v59 int64
	_ = v59
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	F__ZNKSt3__215error_condition7messageEv(m, v6+int32(4), l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v16 = F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, l0, v6+int32(4))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			v18 = int32(m.ExcTag)
			v19 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v22 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))))
			if v22 < int32(0) {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
				if v26 == int32(0) {
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v30 == int32(0) {
					} else {
						v34 = F_malloc_usable_size(m, v26)
						mBase = m.M
						v37 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v34))
					}
				}
				F_dlfree(m, v26)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v18)
				m.ExcVals[0] = uint64(v19)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))))
			if v40 < int32(0) {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(8963316)
			v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v59
			m.G0 = v6 + int32(16)
			return v16
		}
	}
}
func F__ZNSt3__212system_errorC2ENS_10error_codeEPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int64
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int64
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = F_strlen(m, l2)
	mBase = m.M
	if base.Ui32(v12) < base.Ui32(int32(2147483640)) {
		if base.Ui32(int32(11)) <= base.Ui32(v12) {
			v18 = v12 | int32(7)
			v21 = F__Znwm(m, v18+int32(1))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v18 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v21
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v12
				v35 = v21
				if v12 == int32(0) {
					v40 = v35
				} else {
					base.MemoryCopy(m, v35, l2, v12)
					v40 = v35
				}
				v43 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v40)), 0, 1))) = uint8(v43)
				F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m, v10+int32(20), l1, v10+int32(8))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v77 = int32(m.ExcTag)
					v78 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
					if v81 < int32(0) {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						if v85 == int32(0) {
						} else {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v89 == int32(0) {
							} else {
								v93 = F_malloc_usable_size(m, v85)
								mBase = m.M
								v96 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v93))
							}
						}
						F_dlfree(m, v85)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v77)
						m.ExcVals[0] = uint64(v78)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					v53 = F__ZNSt13runtime_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, l0, v10+int32(20))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						v55 = int32(m.ExcTag)
						v56 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))))
						if v59 < int32(0) {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
							if v63 == int32(0) {
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v67 == int32(0) {
								} else {
									v71 = F_malloc_usable_size(m, v63)
									mBase = m.M
									v74 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v71))
								}
							}
							F_dlfree(m, v63)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v55)
							m.ExcVals[0] = uint64(v56)
							m.ExcPending = 1
						}
						v77 = int32(m.ExcTag)
						v78 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
						if v81 < int32(0) {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							if v85 == int32(0) {
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v89 == int32(0) {
								} else {
									v93 = F_malloc_usable_size(m, v85)
									mBase = m.M
									v96 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v93))
								}
							}
							F_dlfree(m, v85)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v77)
							m.ExcVals[0] = uint64(v78)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))))
						if v101 < int32(0) {
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
							if v105 == int32(0) {
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v109 == int32(0) {
								} else {
									v113 = F_malloc_usable_size(m, v105)
									mBase = m.M
									v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
								}
							}
							F_dlfree(m, v105)
							mBase = m.M
						} else {
						}
						v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
						if v118 < int32(0) {
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							if v122 == int32(0) {
							} else {
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v126 == int32(0) {
								} else {
									v130 = F_malloc_usable_size(m, v122)
									mBase = m.M
									v133 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v130))
								}
							}
							F_dlfree(m, v122)
							mBase = m.M
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(8962344)
						v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 8))) = v137
						m.G0 = v10 + int32(32)
						return v53
					}
				}
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))) = uint8(v12)
			v32 = v10 + int32(8)
			if v12 == int32(0) {
				v40 = v32
			} else {
				v35 = v32
				if v12 == int32(0) {
					v40 = v35
				} else {
					base.MemoryCopy(m, v35, l2, v12)
					v40 = v35
				}
			}
			v43 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v40)), 0, 1))) = uint8(v43)
			F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m, v10+int32(20), l1, v10+int32(8))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				v77 = int32(m.ExcTag)
				v78 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
				if v81 < int32(0) {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					if v85 == int32(0) {
					} else {
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v89 == int32(0) {
						} else {
							v93 = F_malloc_usable_size(m, v85)
							mBase = m.M
							v96 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v93))
						}
					}
					F_dlfree(m, v85)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v77)
					m.ExcVals[0] = uint64(v78)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v53 = F__ZNSt13runtime_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, l0, v10+int32(20))
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v55 = int32(m.ExcTag)
					v56 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))))
					if v59 < int32(0) {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
						if v63 == int32(0) {
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v67 == int32(0) {
							} else {
								v71 = F_malloc_usable_size(m, v63)
								mBase = m.M
								v74 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v71))
							}
						}
						F_dlfree(m, v63)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v55)
						m.ExcVals[0] = uint64(v56)
						m.ExcPending = 1
					}
					v77 = int32(m.ExcTag)
					v78 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
					if v81 < int32(0) {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						if v85 == int32(0) {
						} else {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v89 == int32(0) {
							} else {
								v93 = F_malloc_usable_size(m, v85)
								mBase = m.M
								v96 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v93))
							}
						}
						F_dlfree(m, v85)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v77)
						m.ExcVals[0] = uint64(v78)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))))
					if v101 < int32(0) {
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
						if v105 == int32(0) {
						} else {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v109 == int32(0) {
							} else {
								v113 = F_malloc_usable_size(m, v105)
								mBase = m.M
								v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
							}
						}
						F_dlfree(m, v105)
						mBase = m.M
					} else {
					}
					v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
					if v118 < int32(0) {
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						if v122 == int32(0) {
						} else {
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v126 == int32(0) {
							} else {
								v130 = F_malloc_usable_size(m, v122)
								mBase = m.M
								v133 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v130))
							}
						}
						F_dlfree(m, v122)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(8962344)
					v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 8))) = v137
					m.G0 = v10 + int32(32)
					return v53
				}
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v100 = m.ExcPending
		if v100 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__213shared_futureIvEaSERKS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v4 != 0 {
		v7 = base.AtomicRmwAdd32(m, v4, int32(4), int32(1))
	} else {
	}
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 == int32(0) {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v20
		return l0
	} else {
		v13 = base.AtomicRmwAdd32(m, v8, int32(4), int32(-1))
		if v13 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v20
			return l0
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			m.T0[v15].(func(*base.Module, int32))(m, v8)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v20
				return l0
			}
		}
	}
}
func F__ZNSt3__214codecvt_bynameIwc11__mbstate_tED2Ev(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		return v2
	}
}
func F__ZNSt3__215time_get_bynameIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	F__ZNSt3__218__time_get_storageIcED2B8ne200100Ev(m, l0+int32(12))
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
func F__ZNSt3__218basic_stringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(16854928)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16854888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(16853964)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(16854908)
	v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 55, 1))))
	if v11 < int32(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		if v15 == int32(0) {
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v19 == int32(0) {
			} else {
				v23 = F_malloc_usable_size(m, v15)
				mBase = m.M
				v26 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v23))
			}
		}
		F_dlfree(m, v15)
		mBase = m.M
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(16853556)
	v34 = F__ZNSt3__26localeD1Ev(m, l0+int32(16))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		return int32(0)
	} else {
		v38 = F__ZNSt3__28ios_baseD2Ev(m, l0-int32(-64))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}
func F__ZNSt3__218condition_variable15__do_timed_waitERNS_11unique_lockINS_5mutexEEENS_6chrono10time_pointINS5_12system_clockENS5_8durationIxNS_5ratioILx1ELx1000000000EEEEEEE(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if v10 == int32(0) {
		F__ZNSt3__220__throw_system_errorEiPKc(m, int32(63), int32(8688306))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return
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
	} else {
		v17 = int64(6442450944000059713)
		if v17 <= l2 {
			v20 = v17
		} else {
			v20 = l2
		}
		v22 = base.I64_div_s(v20, int64(1000000000))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v22
		v26 = v22*int64(3294967296) + v20
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = uint32(v26)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v29 = F___pthread_cond_timedwait(m, l0, v28, v8)
		mBase = m.M
		if v29 == int32(0) {
			m.G0 = v8 + int32(16)
			return
		} else {
			if v29 == int32(73) {
				m.G0 = v8 + int32(16)
				return
			} else {
				F__ZNSt3__220__throw_system_errorEiPKc(m, v29, int32(8683525))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return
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
	}
}
func F__ZNSt3__24stofERKNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPm(m *base.Module, l0 int32, l1 int32) float32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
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
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v149 int64
	_ = v149
	var v150 int64
	_ = v150
	var v154 int32
	_ = v154
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v204 int64
	_ = v204
	var v209 int64
	_ = v209
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v215 int64
	_ = v215
	var v216 int64
	_ = v216
	var v218 int64
	_ = v218
	var v222 int64
	_ = v222
	var v226 int64
	_ = v226
	var v227 int64
	_ = v227
	var v231 int32
	_ = v231
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int64
	_ = v324
	var v326 int32
	_ = v326
	var v331 int64
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int64
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int64
	_ = v405
	var v407 int32
	_ = v407
	var v412 int64
	_ = v412
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int64
	_ = v424
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v445 int32
	_ = v445
	var v446 int64
	_ = v446
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(1718580339)
	v20 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))) = uint8(v20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v3
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v25 < v3 {
		v28 = v24
	} else {
		v28 = l0
	}
	v29 = m.G1
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v31 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v31
	v34 = v14 + int32(12)
	v35 = m.G0
	v37 = v35 - int32(224)
	m.G0 = v37
	base.MemoryFill(m, v37+int32(24), v31, int32(136))
	v46 = int32(4)
	v47 = v37 + int32(160) | v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 4))) = int32(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 52, 4))) = int32(65)
	v65 = v28 - v46
	for {
		v71 = v65 + int32(4)
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
		if v72 == int32(0) {
			v79 = int32(0)
		} else {
			v76 = F_wcschr(m, v72)
			mBase = m.M
			v79 = base.B2i32(v76 != int32(0))
		}
		if v79 != 0 {
			v65 = v71
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 104, 4))) = v71
	v82 = v37 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 104, 8))) = int64(0)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 40, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 112, 8))) = base.I64_extend_i32_s(v87 - v88)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 100, 4))) = v92
	F___floatscan(m, v37, v37+int32(24), int32(0), int32(1))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		v445 = int32(m.ExcTag)
		v446 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v14
		v449 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
		if v449 < int32(0) {
			v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			F___wrap_free(m, v453)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v445)
			m.ExcVals[0] = uint64(v446)
			m.ExcPending = 1
		}
		return float32(0)
	} else {
		v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 8)))
		v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
		if v34 != 0 {
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 136, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 4)))
			v114 = v110 + (v111 - v112)
			if v114 != 0 {
				v118 = v71 + v114<<(uint(int32(2))%32)
			} else {
				v118 = v28
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v118
		} else {
		}
		v128 = m.G0
		v130 = v128 - int32(32)
		m.G0 = v130
		v133 = v108 & int64(281474976710655)
		v137 = int64(base.Ui64(v108)>>(uint(int64(48))%64)) & int64(32767)
		v138 = base.I32_wrap_i64(v137)
		if base.Ui32(v138-int32(16257)) <= base.Ui32(int32(253)) {
			v145 = base.I32_wrap_i64(int64(base.Ui64(v133) >> (uint(int64(25)) % 64)))
			v149 = v108 & int64(33554431)
			v150 = int64(16777216)
			if v149 == v150 {
				v154 = base.B2i32(v109 == int64(0))
			} else {
				v154 = base.B2i32(base.Ui64(v149) < base.Ui64(v150))
			}
			if v154 == int32(0) {
				v167 = v145 + int32(1)
			} else {
				if v109|(v149^int64(16777216)) != int64(0) {
					v167 = v145
				} else {
					v167 = v145&int32(1) + v145
				}
			}
			v170 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v167))
			if base.Ui32(int32(8388607)) < base.Ui32(v167) {
				v171 = int32(0)
			} else {
				v171 = v167
			}
			if base.Ui32(int32(8388607)) < base.Ui32(v167) {
				v174 = int32(-16255)
			} else {
				v174 = int32(-16256)
			}
			v251 = v171
			v253 = v174 + v138
		} else {
			if v109|v133 == int64(0) {
				if base.Ui32(int32(16510)) < base.Ui32(v138) {
					v251 = int32(0)
					v253 = int32(255)
				} else {
					v193 = base.B2i32(v137 == int64(0))
					if v137 == int64(0) {
						v194 = int32(16256)
					} else {
						v194 = int32(16257)
					}
					v195 = v194 - v138
					if int32(112) < v195 {
						v198 = int32(0)
						v251 = v198
						v253 = v198
					} else {
						if v137 == int64(0) {
							v204 = v133
						} else {
							v204 = v133 | int64(281474976710656)
						}
						F___ashlti3(m, v130+int32(16), v109, v204, int32(128)-v195)
						mBase = m.M
						F___lshrti3(m, v130, v109, v204, v195)
						mBase = m.M
						v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8)))
						v212 = base.I32_wrap_i64(int64(base.Ui64(v209) >> (uint(int64(25)) % 64)))
						v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8)))
						v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 8)))
						v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 24, 8)))
						v218 = int64(0)
						v222 = v213 | base.I64_extend_i32_u(base.B2i32(v138 != v194)&base.B2i32(v215|v216 != v218))
						v226 = v209 & int64(33554431)
						v227 = int64(16777216)
						if v226 == v227 {
							v231 = base.B2i32(v222 == v218)
						} else {
							v231 = base.B2i32(base.Ui64(v226) < base.Ui64(v227))
						}
						if v231 == int32(0) {
							v244 = v212 + int32(1)
						} else {
							if v222|(v226^int64(16777216)) != int64(0) {
								v244 = v212
							} else {
								v244 = v212&int32(1) + v212
							}
						}
						v248 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v244))
						if base.Ui32(int32(8388607)) < base.Ui32(v244) {
							v249 = v244 ^ int32(8388608)
						} else {
							v249 = v244
						}
						v251 = v249
						v253 = v248
					}
				}
			} else {
				if v137 != int64(32767) {
					if base.Ui32(int32(16510)) < base.Ui32(v138) {
						v251 = int32(0)
						v253 = int32(255)
					} else {
						v193 = base.B2i32(v137 == int64(0))
						if v137 == int64(0) {
							v194 = int32(16256)
						} else {
							v194 = int32(16257)
						}
						v195 = v194 - v138
						if int32(112) < v195 {
							v198 = int32(0)
							v251 = v198
							v253 = v198
						} else {
							if v137 == int64(0) {
								v204 = v133
							} else {
								v204 = v133 | int64(281474976710656)
							}
							F___ashlti3(m, v130+int32(16), v109, v204, int32(128)-v195)
							mBase = m.M
							F___lshrti3(m, v130, v109, v204, v195)
							mBase = m.M
							v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8)))
							v212 = base.I32_wrap_i64(int64(base.Ui64(v209) >> (uint(int64(25)) % 64)))
							v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8)))
							v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 8)))
							v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 24, 8)))
							v218 = int64(0)
							v222 = v213 | base.I64_extend_i32_u(base.B2i32(v138 != v194)&base.B2i32(v215|v216 != v218))
							v226 = v209 & int64(33554431)
							v227 = int64(16777216)
							if v226 == v227 {
								v231 = base.B2i32(v222 == v218)
							} else {
								v231 = base.B2i32(base.Ui64(v226) < base.Ui64(v227))
							}
							if v231 == int32(0) {
								v244 = v212 + int32(1)
							} else {
								if v222|(v226^int64(16777216)) != int64(0) {
									v244 = v212
								} else {
									v244 = v212&int32(1) + v212
								}
							}
							v248 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v244))
							if base.Ui32(int32(8388607)) < base.Ui32(v244) {
								v249 = v244 ^ int32(8388608)
							} else {
								v249 = v244
							}
							v251 = v249
							v253 = v248
						}
					}
				} else {
					v251 = base.I32_wrap_i64(int64(base.Ui64(v133)>>(uint(int64(25))%64))) | int32(4194304)
					v253 = int32(255)
				}
			}
		}
		m.G0 = v130 + int32(32)
		m.G0 = v37 + int32(224)
		v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v30
		if v272 == int32(68) {
			v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v277 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
			if v277 < int32(0) {
				v280 = v276
			} else {
				v280 = v277
			}
			v282 = v280 + int32(14)
			if base.Ui32(int32(2147483640)) <= base.Ui32(v282) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v286 = m.ExcPending
				if v286 != 0 {
					v445 = int32(m.ExcTag)
					v446 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v14
					v449 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
					if v449 < int32(0) {
						v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
						v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
						F___wrap_free(m, v453)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v445)
						m.ExcVals[0] = uint64(v446)
						m.ExcPending = 1
					}
					return float32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(v282) <= base.Ui32(int32(10)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v282)
					v312 = v14 + int32(16)
					if v280 == int32(0) {
						v321 = v312
					} else {
						v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
						if v277 < int32(0) {
							v318 = v315
						} else {
							v318 = v14
						}
						base.MemoryCopy(m, v312, v318, v280)
						v321 = v312
					}
					v322 = v280 + v321
					v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 8))) = v324
					v326 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 14, 1))) = uint8(v326)
					v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(6))), 0, 8))) = v331
					v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
					v336 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
					if v336 < int32(0) {
						v339 = v333
					} else {
						v339 = v14 + int32(16)
					}
					F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v339)
					mBase = m.M
					v341 = m.ExcPending
					if v341 != 0 {
						v342 = int32(m.ExcTag)
						v343 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						v347 = v14 + int32(16)
						v348 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 11, 1))))
						if v348 < int32(0) {
							v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 8, 4)))
							v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
							F___wrap_free(m, v352)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v342)
							m.ExcVals[0] = uint64(v343)
							m.ExcPending = 1
						}
						v445 = int32(m.ExcTag)
						v446 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						v449 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
						if v449 < int32(0) {
							v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
							v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							F___wrap_free(m, v453)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v445)
							m.ExcVals[0] = uint64(v446)
							m.ExcPending = 1
						}
						return float32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v301 = v282 | int32(7) + int32(1)
					v302 = F__Znwm(m, v301)
					mBase = m.M
					v303 = m.ExcPending
					if v303 != 0 {
						v445 = int32(m.ExcTag)
						v446 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						v449 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
						if v449 < int32(0) {
							v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
							v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							F___wrap_free(m, v453)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v445)
							m.ExcVals[0] = uint64(v446)
							m.ExcPending = 1
						}
						return float32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v282
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v302
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v301 | int32(-2147483648)
						if v280 == int32(0) {
							v321 = v302
						} else {
							v312 = v302
							if v280 == int32(0) {
								v321 = v312
							} else {
								v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
								if v277 < int32(0) {
									v318 = v315
								} else {
									v318 = v14
								}
								base.MemoryCopy(m, v312, v318, v280)
								v321 = v312
							}
						}
						v322 = v280 + v321
						v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 8))) = v324
						v326 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 14, 1))) = uint8(v326)
						v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(6))), 0, 8))) = v331
						v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
						v336 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
						if v336 < int32(0) {
							v339 = v333
						} else {
							v339 = v14 + int32(16)
						}
						F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v339)
						mBase = m.M
						v341 = m.ExcPending
						if v341 != 0 {
							v342 = int32(m.ExcTag)
							v343 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v347 = v14 + int32(16)
							v348 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 11, 1))))
							if v348 < int32(0) {
								v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 8, 4)))
								v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
								F___wrap_free(m, v352)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v342)
								m.ExcVals[0] = uint64(v343)
								m.ExcPending = 1
							}
							v445 = int32(m.ExcTag)
							v446 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v449 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
							if v449 < int32(0) {
								v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
								v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
								F___wrap_free(m, v453)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v445)
								m.ExcVals[0] = uint64(v446)
								m.ExcPending = 1
							}
							return float32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		} else {
			v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			if v355 != v28 {
				if l1 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = (v355 - v28) >> (uint(int32(2)) % 32)
				} else {
				}
				v462 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
				if v462 < int32(0) {
					v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
					F___wrap_free(m, v466)
					mBase = m.M
				} else {
				}
				m.G0 = v14 + int32(32)
				return base.F32_reinterpret_i32(base.I32_wrap_i64(int64(base.Ui64(v108)>>(uint(int64(32))%64)))&int32(-2147483648) | v253<<(uint(int32(23))%32) | v251)
			} else {
				v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
				v358 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
				if v358 < int32(0) {
					v361 = v357
				} else {
					v361 = v358
				}
				v363 = v361 + int32(15)
				if base.Ui32(int32(2147483640)) <= base.Ui32(v363) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v367 = m.ExcPending
					if v367 != 0 {
						v445 = int32(m.ExcTag)
						v446 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						v449 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
						if v449 < int32(0) {
							v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
							v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							F___wrap_free(m, v453)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v445)
							m.ExcVals[0] = uint64(v446)
							m.ExcPending = 1
						}
						return float32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v363) <= base.Ui32(int32(10)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v363)
						v393 = v14 + int32(16)
						if v361 == int32(0) {
							v402 = v393
						} else {
							v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							if v358 < int32(0) {
								v399 = v396
							} else {
								v399 = v14
							}
							base.MemoryCopy(m, v393, v399, v361)
							v402 = v393
						}
						v403 = v361 + v402
						v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 8))) = v405
						v407 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 15, 1))) = uint8(v407)
						v412 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+int32(7))), 0, 8))) = v412
						v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
						v417 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
						if v417 < int32(0) {
							v420 = v414
						} else {
							v420 = v14 + int32(16)
						}
						F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v420)
						mBase = m.M
						v422 = m.ExcPending
						if v422 != 0 {
							v423 = int32(m.ExcTag)
							v424 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v428 = v14 + int32(16)
							v429 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 11, 1))))
							if v429 < int32(0) {
								v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 8, 4)))
								v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4)))
								F___wrap_free(m, v433)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v423)
								m.ExcVals[0] = uint64(v424)
								m.ExcPending = 1
							}
							v445 = int32(m.ExcTag)
							v446 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v449 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
							if v449 < int32(0) {
								v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
								v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
								F___wrap_free(m, v453)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v445)
								m.ExcVals[0] = uint64(v446)
								m.ExcPending = 1
							}
							return float32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v382 = v363 | int32(7) + int32(1)
						v383 = F__Znwm(m, v382)
						mBase = m.M
						v384 = m.ExcPending
						if v384 != 0 {
							v445 = int32(m.ExcTag)
							v446 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v449 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
							if v449 < int32(0) {
								v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
								v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
								F___wrap_free(m, v453)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v445)
								m.ExcVals[0] = uint64(v446)
								m.ExcPending = 1
							}
							return float32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v363
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v383
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v382 | int32(-2147483648)
							if v361 == int32(0) {
								v402 = v383
							} else {
								v393 = v383
								if v361 == int32(0) {
									v402 = v393
								} else {
									v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
									if v358 < int32(0) {
										v399 = v396
									} else {
										v399 = v14
									}
									base.MemoryCopy(m, v393, v399, v361)
									v402 = v393
								}
							}
							v403 = v361 + v402
							v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 8))) = v405
							v407 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 15, 1))) = uint8(v407)
							v412 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+int32(7))), 0, 8))) = v412
							v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
							v417 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
							if v417 < int32(0) {
								v420 = v414
							} else {
								v420 = v14 + int32(16)
							}
							F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v420)
							mBase = m.M
							v422 = m.ExcPending
							if v422 != 0 {
								v423 = int32(m.ExcTag)
								v424 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v14
								v428 = v14 + int32(16)
								v429 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 11, 1))))
								if v429 < int32(0) {
									v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 8, 4)))
									v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4)))
									F___wrap_free(m, v433)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v423)
									m.ExcVals[0] = uint64(v424)
									m.ExcPending = 1
								}
								v445 = int32(m.ExcTag)
								v446 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v14
								v449 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
								if v449 < int32(0) {
									v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
									v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
									F___wrap_free(m, v453)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v445)
									m.ExcVals[0] = uint64(v446)
									m.ExcPending = 1
								}
								return float32(0)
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
func F__ZNSt3__26chrono12system_clock9to_time_tERKNS0_10time_pointIS1_NS0_8durationIxNS_5ratioILx1ELx1000000EEEEEEE(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v4 int64
	_ = v4
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v4 = base.I64_div_s(v2, int64(1000000))
	return v4
}
func F__ZNSt3__26futureIvED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 == int32(0) {
		return l0
	} else {
		v8 = base.AtomicRmwAdd32(m, v3, int32(4), int32(-1))
		if v8 != 0 {
			return l0
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			m.T0[v10].(func(*base.Module, int32))(m, v3)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				return l0
			}
		}
	}
}
func F__ZNSt3__26locale8__globalEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	v2 = m.G0
	v5 = base.AtomicLoad32_8u(m, int32(27462520), int32(0))
	if v5&int32(1) != 0 {
		return int32(27462516)
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27462520))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				return int32(27462516)
			} else {
				v15 = F__ZNSt3__26locale7classicEv(m)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					v17 = int32(m.ExcTag)
					v18 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v2
					F___cxa_guard_abort(m, int32(27462520))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
					} else {
						{
							m.ExcTag = uint32(v17)
							m.ExcVals[0] = uint64(v18)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462516, 0, 4))) = v26
					if v26 != int32(27462352) {
						v32 = base.AtomicRmwAdd32(m, v26, int32(4), int32(1))
					} else {
					}
					F___cxa_guard_release(m, int32(27462520))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						return int32(27462516)
					}
				}
			}
		}
	}
}
func F__ZNSt3__26localeC2ERKS0_PKci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v131 int64
	_ = v131
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l2 != 0 {
		v15 = F__Znwm(m, int32(156))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			v85 = v5
			v88 = int32(m.ExcTag)
			v89 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			if l2 == int32(0) {
			} else {
				v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
				if int32(0) <= v94 {
				} else {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
					if v98 == int32(0) {
					} else {
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v102 == int32(0) {
						} else {
							v106 = F_malloc_usable_size(m, v98)
							mBase = m.M
							v109 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v106))
						}
					}
					F_dlfree(m, v98)
					mBase = m.M
				}
			}
			{
				m.ExcTag = uint32(v88)
				m.ExcVals[0] = uint64(v89)
				m.ExcPending = 1
			}
			v114 = v85
			v117 = int32(m.ExcTag)
			v118 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			if l2 != 0 {
				if v114 == int32(0) {
				} else {
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v124 == int32(0) {
					} else {
						v128 = F_malloc_usable_size(m, v114)
						mBase = m.M
						v131 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v128))
					}
				}
				F_dlfree(m, v114)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v117)
				m.ExcVals[0] = uint64(v118)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v18 = F_strlen(m, l2)
			mBase = m.M
			if base.Ui32(int32(2147483640)) <= base.Ui32(v18) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					v114 = v15
					v117 = int32(m.ExcTag)
					v118 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					if l2 != 0 {
						if v114 == int32(0) {
						} else {
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v124 == int32(0) {
							} else {
								v128 = F_malloc_usable_size(m, v114)
								mBase = m.M
								v131 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v128))
							}
						}
						F_dlfree(m, v114)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v117)
						m.ExcVals[0] = uint64(v118)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(int32(11)) <= base.Ui32(v18) {
					v28 = v18 | int32(7) + int32(1)
					v29 = F__Znwm(m, v28)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						v114 = v15
						v117 = int32(m.ExcTag)
						v118 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						if l2 != 0 {
							if v114 == int32(0) {
							} else {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v124 == int32(0) {
								} else {
									v128 = F_malloc_usable_size(m, v114)
									mBase = m.M
									v131 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v128))
								}
							}
							F_dlfree(m, v114)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v117)
							m.ExcVals[0] = uint64(v118)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v29
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v18
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v28 | int32(-2147483648)
						v41 = v29
						if v18 == int32(0) {
							v46 = v41
						} else {
							base.MemoryCopy(m, v41, l2, v18)
							v46 = v41
						}
						v49 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v46)), 0, 1))) = uint8(v49)
						v53 = F__ZNSt3__26locale5__impC2ERKS1_RKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEi(m, v15, v17, v12+int32(4), l3)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							v85 = v15
							v88 = int32(m.ExcTag)
							v89 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							if l2 == int32(0) {
							} else {
								v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
								if int32(0) <= v94 {
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
									if v98 == int32(0) {
									} else {
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v102 == int32(0) {
										} else {
											v106 = F_malloc_usable_size(m, v98)
											mBase = m.M
											v109 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v106))
										}
									}
									F_dlfree(m, v98)
									mBase = m.M
								}
							}
							{
								m.ExcTag = uint32(v88)
								m.ExcVals[0] = uint64(v89)
								m.ExcPending = 1
							}
							v114 = v85
							v117 = int32(m.ExcTag)
							v118 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							if l2 != 0 {
								if v114 == int32(0) {
								} else {
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v124 == int32(0) {
									} else {
										v128 = F_malloc_usable_size(m, v114)
										mBase = m.M
										v131 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v128))
									}
								}
								F_dlfree(m, v114)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v117)
								m.ExcVals[0] = uint64(v118)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
							if v55 < int32(0) {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
								if v59 == int32(0) {
								} else {
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v63 == int32(0) {
									} else {
										v67 = F_malloc_usable_size(m, v59)
										mBase = m.M
										v70 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v67))
									}
								}
								F_dlfree(m, v59)
								mBase = m.M
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v53
							v75 = base.AtomicRmwAdd32(m, v53, int32(4), int32(1))
							m.G0 = v12 + int32(16)
							return l0
						}
					}
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))) = uint8(v18)
					v38 = v12 + int32(4)
					if v18 == int32(0) {
						v46 = v38
					} else {
						v41 = v38
						if v18 == int32(0) {
							v46 = v41
						} else {
							base.MemoryCopy(m, v41, l2, v18)
							v46 = v41
						}
					}
					v49 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v46)), 0, 1))) = uint8(v49)
					v53 = F__ZNSt3__26locale5__impC2ERKS1_RKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEi(m, v15, v17, v12+int32(4), l3)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						v85 = v15
						v88 = int32(m.ExcTag)
						v89 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						if l2 == int32(0) {
						} else {
							v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
							if int32(0) <= v94 {
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
								if v98 == int32(0) {
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v102 == int32(0) {
									} else {
										v106 = F_malloc_usable_size(m, v98)
										mBase = m.M
										v109 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v106))
									}
								}
								F_dlfree(m, v98)
								mBase = m.M
							}
						}
						{
							m.ExcTag = uint32(v88)
							m.ExcVals[0] = uint64(v89)
							m.ExcPending = 1
						}
						v114 = v85
						v117 = int32(m.ExcTag)
						v118 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						if l2 != 0 {
							if v114 == int32(0) {
							} else {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v124 == int32(0) {
								} else {
									v128 = F_malloc_usable_size(m, v114)
									mBase = m.M
									v131 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v128))
								}
							}
							F_dlfree(m, v114)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v117)
							m.ExcVals[0] = uint64(v118)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
						if v55 < int32(0) {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							if v59 == int32(0) {
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v63 == int32(0) {
								} else {
									v67 = F_malloc_usable_size(m, v59)
									mBase = m.M
									v70 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v67))
								}
							}
							F_dlfree(m, v59)
							mBase = m.M
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v53
						v75 = base.AtomicRmwAdd32(m, v53, int32(4), int32(1))
						m.G0 = v12 + int32(16)
						return l0
					}
				}
			}
		}
	} else {
		F__ZNSt3__221__throw_runtime_errorEPKc(m, int32(8575114))
		mBase = m.M
		v82 = m.ExcPending
		if v82 != 0 {
			v85 = v5
			v88 = int32(m.ExcTag)
			v89 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			if l2 == int32(0) {
			} else {
				v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
				if int32(0) <= v94 {
				} else {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
					if v98 == int32(0) {
					} else {
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v102 == int32(0) {
						} else {
							v106 = F_malloc_usable_size(m, v98)
							mBase = m.M
							v109 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v106))
						}
					}
					F_dlfree(m, v98)
					mBase = m.M
				}
			}
			{
				m.ExcTag = uint32(v88)
				m.ExcVals[0] = uint64(v89)
				m.ExcPending = 1
			}
			v114 = v85
			v117 = int32(m.ExcTag)
			v118 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			if l2 != 0 {
				if v114 == int32(0) {
				} else {
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v124 == int32(0) {
					} else {
						v128 = F_malloc_usable_size(m, v114)
						mBase = m.M
						v131 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v128))
					}
				}
				F_dlfree(m, v114)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v117)
				m.ExcVals[0] = uint64(v118)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__26stoullERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPmi(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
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
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v93 int32
	_ = v93
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int64
	_ = v172
	var v174 int32
	_ = v174
	var v179 int64
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v210 int64
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8574982, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(4))), 0, 2))) = uint16(v15)
	v17 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))) = uint8(v17)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 1))) = uint8(v4)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8574978, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v4
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v27 < v4 {
		v30 = v26
	} else {
		v30 = l0
	}
	v31 = m.G1
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(0)
	v37 = F_strtoull(m, v30, v10+int32(12), l2)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		v209 = int32(m.ExcTag)
		v210 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
		if v213 < int32(0) {
			v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			F___wrap_free(m, v217)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v209)
			m.ExcVals[0] = uint64(v210)
			m.ExcPending = 1
		}
		return int64(0)
	} else {
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v32
		if v39 == int32(68) {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
			if v44 < int32(0) {
				v47 = v43
			} else {
				v47 = v44
			}
			v49 = v47 + int32(14)
			if base.Ui32(int32(2147483640)) <= base.Ui32(v49) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v209 = int32(m.ExcTag)
					v210 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
					if v213 < int32(0) {
						v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
						F___wrap_free(m, v217)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v209)
						m.ExcVals[0] = uint64(v210)
						m.ExcPending = 1
					}
					return int64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(v49) <= base.Ui32(int32(10)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(24))), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))) = uint8(v49)
					v78 = v10 + int32(16)
					if v47 == int32(0) {
						v87 = v78
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
						if v44 < int32(0) {
							v85 = v82
						} else {
							v85 = v10
						}
						base.MemoryCopy(m, v78, v85, v47)
						v87 = v78
					}
					v89 = v47 + v87
					v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v91
					v93 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 14, 1))) = uint8(v93)
					v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(6))), 0, 8))) = v98
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
					v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))))
					if v103 < int32(0) {
						v106 = v100
					} else {
						v106 = v10 + int32(16)
					}
					F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v106)
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						v109 = int32(m.ExcTag)
						v110 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v114 = v10 + int32(16)
						v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 11, 1))))
						if v115 < int32(0) {
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
							F___wrap_free(m, v119)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
						v209 = int32(m.ExcTag)
						v210 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
						if v213 < int32(0) {
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							F___wrap_free(m, v217)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v209)
							m.ExcVals[0] = uint64(v210)
							m.ExcPending = 1
						}
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v68 = v49 | int32(7) + int32(1)
					v69 = F__Znwm(m, v68)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						v209 = int32(m.ExcTag)
						v210 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
						if v213 < int32(0) {
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							F___wrap_free(m, v217)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v209)
							m.ExcVals[0] = uint64(v210)
							m.ExcPending = 1
						}
						return int64(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v69
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v68 | int32(-2147483648)
						if v47 == int32(0) {
							v87 = v69
						} else {
							v78 = v69
							if v47 == int32(0) {
								v87 = v78
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
								if v44 < int32(0) {
									v85 = v82
								} else {
									v85 = v10
								}
								base.MemoryCopy(m, v78, v85, v47)
								v87 = v78
							}
						}
						v89 = v47 + v87
						v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v91
						v93 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 14, 1))) = uint8(v93)
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(6))), 0, 8))) = v98
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
						v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))))
						if v103 < int32(0) {
							v106 = v100
						} else {
							v106 = v10 + int32(16)
						}
						F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v106)
						mBase = m.M
						v108 = m.ExcPending
						if v108 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v114 = v10 + int32(16)
							v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 11, 1))))
							if v115 < int32(0) {
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
								F___wrap_free(m, v119)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v109)
								m.ExcVals[0] = uint64(v110)
								m.ExcPending = 1
							}
							v209 = int32(m.ExcTag)
							v210 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
							if v213 < int32(0) {
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
								F___wrap_free(m, v217)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v209)
								m.ExcVals[0] = uint64(v210)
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
			v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			if v122 != v30 {
				if l1 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v122 - v30
				} else {
				}
				v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
				if v224 < int32(0) {
					v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					F___wrap_free(m, v228)
					mBase = m.M
				} else {
				}
				m.G0 = v10 + int32(32)
				return v37
			} else {
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
				if v125 < int32(0) {
					v128 = v124
				} else {
					v128 = v125
				}
				v130 = v128 + int32(15)
				if base.Ui32(int32(2147483640)) <= base.Ui32(v130) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v134 = m.ExcPending
					if v134 != 0 {
						v209 = int32(m.ExcTag)
						v210 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
						if v213 < int32(0) {
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							F___wrap_free(m, v217)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v209)
							m.ExcVals[0] = uint64(v210)
							m.ExcPending = 1
						}
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v130) <= base.Ui32(int32(10)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(24))), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))) = uint8(v130)
						v159 = v10 + int32(16)
						if v128 == int32(0) {
							v168 = v159
						} else {
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							if v125 < int32(0) {
								v166 = v163
							} else {
								v166 = v10
							}
							base.MemoryCopy(m, v159, v166, v128)
							v168 = v159
						}
						v170 = v128 + v168
						v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v172
						v174 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 15, 1))) = uint8(v174)
						v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(7))), 0, 8))) = v179
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
						v184 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))))
						if v184 < int32(0) {
							v187 = v181
						} else {
							v187 = v10 + int32(16)
						}
						F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v187)
						mBase = m.M
						v189 = m.ExcPending
						if v189 != 0 {
							v190 = int32(m.ExcTag)
							v191 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v195 = v10 + int32(16)
							v196 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 11, 1))))
							if v196 < int32(0) {
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4)))
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
								F___wrap_free(m, v200)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v190)
								m.ExcVals[0] = uint64(v191)
								m.ExcPending = 1
							}
							v209 = int32(m.ExcTag)
							v210 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
							if v213 < int32(0) {
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
								F___wrap_free(m, v217)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v209)
								m.ExcVals[0] = uint64(v210)
								m.ExcPending = 1
							}
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v149 = v130 | int32(7) + int32(1)
						v150 = F__Znwm(m, v149)
						mBase = m.M
						v151 = m.ExcPending
						if v151 != 0 {
							v209 = int32(m.ExcTag)
							v210 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
							if v213 < int32(0) {
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
								F___wrap_free(m, v217)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v209)
								m.ExcVals[0] = uint64(v210)
								m.ExcPending = 1
							}
							return int64(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v130
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v150
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v149 | int32(-2147483648)
							if v128 == int32(0) {
								v168 = v150
							} else {
								v159 = v150
								if v128 == int32(0) {
									v168 = v159
								} else {
									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
									if v125 < int32(0) {
										v166 = v163
									} else {
										v166 = v10
									}
									base.MemoryCopy(m, v159, v166, v128)
									v168 = v159
								}
							}
							v170 = v128 + v168
							v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v172
							v174 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 15, 1))) = uint8(v174)
							v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(7))), 0, 8))) = v179
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							v184 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))))
							if v184 < int32(0) {
								v187 = v181
							} else {
								v187 = v10 + int32(16)
							}
							F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v187)
							mBase = m.M
							v189 = m.ExcPending
							if v189 != 0 {
								v190 = int32(m.ExcTag)
								v191 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v195 = v10 + int32(16)
								v196 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 11, 1))))
								if v196 < int32(0) {
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4)))
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
									F___wrap_free(m, v200)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v190)
									m.ExcVals[0] = uint64(v191)
									m.ExcPending = 1
								}
								v209 = int32(m.ExcTag)
								v210 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
								if v213 < int32(0) {
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
									F___wrap_free(m, v217)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v209)
									m.ExcVals[0] = uint64(v210)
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
func F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m *base.Module, l0 int32, l1 int32) {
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
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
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
			v32 = l0 + int32(12)
			v35 = v10 - v24
			v37 = v35 >> (uint(int32(1)) % 32)
			if base.Ui32(v28) < base.Ui32(v37) {
				v39 = v37
			} else {
				v39 = v28
			}
			if base.Ui32(int32(2147483644)) <= base.Ui32(v35) {
				v42 = int32(1073741823)
			} else {
				v42 = v39
			}
			if v42 == int32(0) {
				v58 = int32(0)
				v59 = v25 + v58
				v61 = l1 << (uint(int32(2)) % 32)
				if v61 != 0 {
					base.MemoryFill(m, v59, int32(0), v61)
				} else {
				}
				v66 = v59 - v27<<(uint(int32(2))%32)
				if v25 != 0 {
					base.MemoryCopy(m, v66, v24, v25)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v61 + v59
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v66
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v58 + v42<<(uint(int32(2))%32)
				if v70 != 0 {
					if v70 == v32 {
						v78 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v78)
						return
					} else {
						if v70 == int32(0) {
						} else {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v83 == int32(0) {
							} else {
								v87 = F_malloc_usable_size(m, v70)
								mBase = m.M
								v90 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v87))
							}
						}
						F_dlfree(m, v70)
						mBase = m.M
						return
					}
				} else {
					return
				}
			} else {
				if base.Ui32(int32(30)) < base.Ui32(v42) {
					if base.Ui32(int32(1073741824)) <= base.Ui32(v42) {
						F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v56 = F__Znwm(m, v42<<(uint(int32(2))%32))
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return
						} else {
							v58 = v56
							v59 = v25 + v58
							v61 = l1 << (uint(int32(2)) % 32)
							if v61 != 0 {
								base.MemoryFill(m, v59, int32(0), v61)
							} else {
							}
							v66 = v59 - v27<<(uint(int32(2))%32)
							if v25 != 0 {
								base.MemoryCopy(m, v66, v24, v25)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v61 + v59
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v66
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v58 + v42<<(uint(int32(2))%32)
							if v70 != 0 {
								if v70 == v32 {
									v78 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v78)
									return
								} else {
									if v70 == int32(0) {
									} else {
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v83 == int32(0) {
										} else {
											v87 = F_malloc_usable_size(m, v70)
											mBase = m.M
											v90 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v87))
										}
									}
									F_dlfree(m, v70)
									mBase = m.M
									return
								}
							} else {
								return
							}
						}
					}
				} else {
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
					if v47&int32(1) != 0 {
						if base.Ui32(int32(1073741824)) <= base.Ui32(v42) {
							F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v56 = F__Znwm(m, v42<<(uint(int32(2))%32))
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return
							} else {
								v58 = v56
								v59 = v25 + v58
								v61 = l1 << (uint(int32(2)) % 32)
								if v61 != 0 {
									base.MemoryFill(m, v59, int32(0), v61)
								} else {
								}
								v66 = v59 - v27<<(uint(int32(2))%32)
								if v25 != 0 {
									base.MemoryCopy(m, v66, v24, v25)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v61 + v59
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v66
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v58 + v42<<(uint(int32(2))%32)
								if v70 != 0 {
									if v70 == v32 {
										v78 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v78)
										return
									} else {
										if v70 == int32(0) {
										} else {
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v83 == int32(0) {
											} else {
												v87 = F_malloc_usable_size(m, v70)
												mBase = m.M
												v90 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v87))
											}
										}
										F_dlfree(m, v70)
										mBase = m.M
										return
									}
								} else {
									return
								}
							}
						}
					} else {
						v50 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v50)
						v58 = v32
						v59 = v25 + v58
						v61 = l1 << (uint(int32(2)) % 32)
						if v61 != 0 {
							base.MemoryFill(m, v59, int32(0), v61)
						} else {
						}
						v66 = v59 - v27<<(uint(int32(2))%32)
						if v25 != 0 {
							base.MemoryCopy(m, v66, v24, v25)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v61 + v59
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v66
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v58 + v42<<(uint(int32(2))%32)
						if v70 != 0 {
							if v70 == v32 {
								v78 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v78)
								return
							} else {
								if v70 == int32(0) {
								} else {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v83 == int32(0) {
									} else {
										v87 = F_malloc_usable_size(m, v70)
										mBase = m.M
										v90 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v87))
									}
								}
								F_dlfree(m, v70)
								mBase = m.M
								return
							}
						} else {
							return
						}
					}
				}
			}
		} else {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v93 = m.ExcPending
			if v93 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__27codecvtIwc11__mbstate_tEC1Em(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16501280)
	v7 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1 - v7
	v12 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v12&v7 != 0 {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v40
		return l0
	} else {
		v16 = F___cxa_guard_acquire(m, int32(27462348))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 == int32(0) {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v40
				return l0
			} else {
				v23 = F___newlocale(m, int32(8796173))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					v25 = int32(m.ExcTag)
					v26 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v4
					F___cxa_guard_abort(m, int32(27462348))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
					} else {
						{
							m.ExcTag = uint32(v25)
							m.ExcVals[0] = uint64(v26)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v23
					F___cxa_guard_release(m, int32(27462348))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v40
						return l0
					}
				}
			}
		}
	}
}
func F__ZNSt3__27promiseIvE13set_exceptionESt13exception_ptr(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 != 0 {
		v10 = v6 + int32(12)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v11
		F___cxa_increment_exception_refcount(m, v11)
		mBase = m.M
		F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr(m, v8, v10)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			v16 = int32(m.ExcTag)
			v17 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v20 = F__ZNSt13exception_ptrD2Ev(m, v10)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
			} else {
				{
					m.ExcTag = uint32(v16)
					m.ExcVals[0] = uint64(v17)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v26 = F__ZNSt13exception_ptrD2Ev(m, v10)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				m.G0 = v6 + int32(16)
				return
			}
		}
	} else {
		F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(3))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__2L13utf16_to_utf8EPKtS1_RS1_PhS3_RS3_mNS_12codecvt_modeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v281 int32
	_ = v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0
	if l7&int32(2) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l4-l3 < int32(3) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v38 = l0
	goto L3
L3:
	;
	if base.Ui32(v38) < base.Ui32(l1) {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	return int32(1)
L5:
	;
	goto L6
L6:
	;
	v20 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3 + v20
	v23 = int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v23)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v25 + v20
	v29 = int32(187)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v29)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v31 + v20
	v35 = int32(191)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v35)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v38 = v37
	goto L3
L7:
	;
	return v281
L8:
	;
	v41 = v38
	goto L11
L9:
	;
	goto L10
L10:
	;
	v281 = int32(0)
	goto L7
L11:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))))
	if base.Ui32(l6) < base.Ui32(v51) {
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
	if base.Ui32(v51) <= base.Ui32(int32(127)) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v260 = v258 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v260
	if base.Ui32(v260) < base.Ui32(l1) {
		v41 = v260
		goto L11
	} else {
		goto L50
	}
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if l4-v58 <= int32(0) {
		v281 = int32(1)
		goto L7
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v51) <= base.Ui32(int32(2047)) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v58 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v51)
	goto L16
L21:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if l4-v68 < int32(2) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v51) <= base.Ui32(int32(55295)) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	return int32(1)
L25:
	;
	goto L26
L26:
	;
	v74 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v68 + v74
	v80 = int32(base.Ui32(v51)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v80)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v82 + v74
	v89 = v51&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))) = uint8(v89)
	goto L16
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if l4-v93 < int32(3) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	if base.Ui32(v51) <= base.Ui32(int32(56319)) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	return int32(1)
L31:
	;
	goto L32
L32:
	;
	v99 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v93 + v99
	v105 = int32(base.Ui32(v51)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))) = uint8(v105)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v107 + v99
	v113 = int32(63)
	v115 = int32(128)
	v116 = int32(base.Ui32(v51)>>(uint(int32(6))%32))&v113 | v115
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v116)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v118 + v99
	v125 = v51&v113 | v115
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v125)
	goto L16
L33:
	;
	v129 = int32(1)
	if l1-v41 < int32(3) {
		v281 = v129
		goto L7
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if base.Ui32(v51) < base.Ui32(int32(57344)) {
		goto L44
	} else {
		goto L45
	}
L36:
	;
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 2))))
	if v133&int32(64512) != int32(56320) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	return int32(2)
L38:
	;
	goto L39
L39:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if l4-v140 < int32(4) {
		v281 = v129
		goto L7
	} else {
		goto L40
	}
L40:
	;
	v146 = int32(10)
	v151 = v51 & int32(960)
	if base.Ui32(l6) < base.Ui32(v133&int32(1023)|(v51<<(uint(v146)%32)&int32(64512)|v151<<(uint(v146)%32))+int32(65536)) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	return int32(2)
L42:
	;
	goto L43
L43:
	;
	v161 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v41 + v161
	v164 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v140 + v164
	v167 = int32(6)
	v170 = int32(base.Ui32(v151)>>(uint(v167)%32)) + v164
	v174 = int32(base.Ui32(v170)>>(uint(v161)%32)) | int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))) = uint8(v174)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v176 + v164
	v180 = int32(4)
	v182 = int32(48)
	v186 = int32(15)
	v189 = int32(128)
	v190 = v170<<(uint(v180)%32)&v182 | int32(base.Ui32(v51)>>(uint(v161)%32))&v186 | v189
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v190)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v192 + v164
	v206 = int32(base.Ui32(v133)>>(uint(v167)%32))&v186 | v51<<(uint(v180)%32)&v182 | v189
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))) = uint8(v206)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v208 + v164
	v215 = v133&int32(63) | v189
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v215)
	goto L16
L44:
	;
	return int32(2)
L45:
	;
	goto L46
L46:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if l4-v221 < int32(3) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	return int32(1)
L48:
	;
	goto L49
L49:
	;
	v227 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v221 + v227
	v233 = int32(base.Ui32(v51)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))) = uint8(v233)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v235 + v227
	v242 = int32(base.Ui32(v51)>>(uint(int32(6))%32)) & int32(191)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))) = uint8(v242)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v244 + v227
	v251 = v51&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v251)
	goto L16
L50:
	;
	goto L12
}
func F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v5 = F_strlen(m, l1)
	mBase = m.M
	v6 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKcm(m, l2, int32(0), l1, v5)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = int64(0)
		v12 = int32(8)
		v15 = v6 + v12
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v12)), 0, 4))) = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(0)
		return
	}
}
