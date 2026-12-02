package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module) {
	var v3 int32
	_ = v3
	F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, int32(8602517))
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	if base.Ui32(l2) <= base.Ui32(int32(2147483638)-l1) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v17 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		if v17 < int32(0) {
			v20 = v16
		} else {
			v20 = l0
		}
		if base.Ui32(l1) <= base.Ui32(int32(1073741810)) {
			v24 = l1 + l2
			v26 = l1 << (uint(int32(1)) % 32)
			if base.Ui32(v26) < base.Ui32(v24) {
				v28 = v24
			} else {
				v28 = v26
			}
			if base.Ui32(v28) < base.Ui32(int32(11)) {
				v35 = int32(11)
			} else {
				v35 = v28 | int32(7) + int32(1)
			}
			v37 = v35
		} else {
			v37 = int32(2147483639)
		}
		v38 = F__Znwm(m, v37)
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return
		} else {
			if l4 == int32(0) {
			} else {
				if l4 == int32(0) {
				} else {
					base.MemoryCopy(m, v38, v20, l4)
				}
			}
			if l6 == int32(0) {
			} else {
				if l6 == int32(0) {
				} else {
					base.MemoryCopy(m, v38+l4, l7, l6)
				}
			}
			v51 = l4 + l5
			v52 = l3 - v51
			if l3 == v51 {
			} else {
				if v52 == int32(0) {
				} else {
					base.MemoryCopy(m, v38+l4+l6, l4+v20+l5, v52)
				}
			}
			if l1 != int32(10) {
				if v20 == int32(0) {
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v66 == int32(0) {
					} else {
						v70 = F_malloc_usable_size(m, v20)
						mBase = m.M
						v73 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v70))
					}
				}
				F_dlfree(m, v20)
				mBase = m.M
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v37 | int32(-2147483648)
			v80 = l4 + l6 + v52
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v80
			v83 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v80)), 0, 1))) = uint8(v83)
			return
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v86 = m.ExcPending
		if v86 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v15 = base.B2i32(v13 < int32(0))
	if v13 < int32(0) {
		v16 = v7&int32(2147483647) - int32(1)
	} else {
		v16 = int32(10)
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v13 < int32(0) {
		v18 = v17
	} else {
		v18 = v13
	}
	v20 = F_strlen(m, l1)
	mBase = m.M
	if base.Ui32(v20) <= base.Ui32(v16-v18) {
		if v20 == int32(0) {
			return l0
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v13 < int32(0) {
				v27 = v24
			} else {
				v27 = l0
			}
			if v20 != 0 {
				base.MemoryCopy(m, v27+v18, l1, v20)
			} else {
			}
			v30 = v20 + v18
			v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v31 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v30
			} else {
				v36 = v30 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v36)
			}
			v39 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v27)), 0, 1))) = uint8(v39)
			return l0
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m, l0, v16, v20+v18-v16, v18, v18, int32(0), v20, l1)
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertENS_11__wrap_iterIPKcEEc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	v3 = l2
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v12 = base.B2i32(v10 < int32(0))
	if v10 < int32(0) {
		v13 = v9
	} else {
		v13 = l0
	}
	v14 = l1 - v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v10 < int32(0) {
		v21 = v15&int32(2147483647) - int32(1)
	} else {
		v21 = int32(10)
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v10 < int32(0) {
		v23 = v22
	} else {
		v23 = v10
	}
	if v21 == v23 {
		v25 = int32(2147483639)
		if v23 == v25 {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v117 = m.ExcPending
			if v117 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if base.Ui32(v23) <= base.Ui32(int32(1073741810)) {
				v31 = int32(1)
				if v23 != 0 {
					v34 = v23 << (uint(v31) % 32)
				} else {
					v34 = v31
				}
				if base.Ui32(v34) < base.Ui32(int32(11)) {
					v41 = int32(11)
				} else {
					v41 = v34 | int32(7) + int32(1)
				}
				v43 = v41
			} else {
				v43 = v25
			}
			v44 = F__Znwm(m, v43)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				if l1 == v13 {
				} else {
					if v14 == int32(0) {
					} else {
						base.MemoryCopy(m, v44, v13, v14)
					}
				}
				if v23 == v14 {
				} else {
					v53 = v23 - v14
					if v53 == int32(0) {
					} else {
						base.MemoryCopy(m, v44+v14+int32(1), v14+v13, v53)
					}
				}
				v63 = v23 + int32(1)
				if v63 != int32(11) {
					if v13 == int32(0) {
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v69 == int32(0) {
						} else {
							v73 = F_malloc_usable_size(m, v13)
							mBase = m.M
							v76 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v73))
						}
					}
					F_dlfree(m, v13)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v63
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v43 | int32(-2147483648)
				v94 = v44
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v14)), 0, 1))) = uint8(v3)
				v99 = v23 + int32(1)
				v101 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v99)), 0, 1))) = uint8(v101)
				v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v103 < v101 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v99
				} else {
					v108 = v99 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v108)
				}
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v103 < int32(0) {
					v113 = v110
				} else {
					v113 = l0
				}
				return v113 + v14
			}
		}
	} else {
		if v23 == v14 {
		} else {
			v84 = v23 - v14
			if v84 == int32(0) {
			} else {
				v87 = v14 + v13
				base.MemoryCopy(m, v87+int32(1), v87, v84)
			}
		}
		v94 = v13
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v14)), 0, 1))) = uint8(v3)
		v99 = v23 + int32(1)
		v101 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v99)), 0, 1))) = uint8(v101)
		v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		if v103 < v101 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v99
		} else {
			v108 = v99 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v108)
		}
		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v103 < int32(0) {
			v113 = v110
		} else {
			v113 = l0
		}
		return v113 + v14
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	v6 = F_strlen(m, l1)
	mBase = m.M
	if base.Ui32(v6) < base.Ui32(int32(2147483640)) {
		if base.Ui32(int32(11)) <= base.Ui32(v6) {
			v12 = v6 | int32(7)
			v15 = F__Znwm(m, v12+int32(1))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v6
				v27 = v15
				if v6 == int32(0) {
					v32 = v27
				} else {
					base.MemoryCopy(m, v27, l1, v6)
					v32 = v27
				}
				v35 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v32)), 0, 1))) = uint8(v35)
				return l0
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v6)
			if v6 == int32(0) {
				v32 = l0
			} else {
				v27 = l0
				if v6 == int32(0) {
					v32 = v27
				} else {
					base.MemoryCopy(m, v27, l1, v6)
					v32 = v27
				}
			}
			v35 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v32)), 0, 1))) = uint8(v35)
			return l0
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	v2 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v2 < int32(0) {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v6 == int32(0) {
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v10 == int32(0) {
			} else {
				v14 = F_malloc_usable_size(m, v6)
				mBase = m.M
				v17 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v14))
			}
		}
		F_dlfree(m, v6)
		mBase = m.M
	} else {
	}
	return l0
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6appendEmw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	if l1 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v12 = int32(1)
		v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		v17 = base.B2i32(v15 < int32(0))
		if v15 < int32(0) {
			v18 = v9&int32(2147483647) - v12
		} else {
			v18 = v12
		}
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v15 < int32(0) {
			v20 = v19
		} else {
			v20 = v15
		}
		if base.Ui32(l1) <= base.Ui32(v18-v20) {
			v35 = int32(base.Ui32(v9) >> (uint(int32(24)) % 32))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.I32_extend8_s(v35) < int32(0) {
				v40 = v36
			} else {
				v40 = l0
			}
			v43 = v40 + v20<<(uint(int32(2))%32)
			v45 = l1 & int32(7)
			if v45 == int32(0) {
				v66 = v43
				v67 = l1
			} else {
				v53 = v43
				v56 = v45
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = l2
					v60 = v53 + int32(4)
					v62 = v56 - int32(1)
					if v62 != 0 {
						v53 = v60
						v56 = v62
						continue
					} else {
						break
					}
					break
				}
				v66 = v60
				v67 = l1 & int32(-8)
			}
			if base.Ui32(int32(8)) <= base.Ui32(l1) {
				v76 = v66
				v77 = v67
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(28))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(24))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(20))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(16))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(12))), 0, 4))) = l2
					v97 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v97)), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(4))), 0, 4))) = l2
					v106 = v77 - v97
					if v106 != 0 {
						v76 = v76 + int32(32)
						v77 = v106
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v115 = l1 + v20
			v116 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v116 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v115
			} else {
				v121 = v115 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v121)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v115<<(uint(int32(2))%32))), 0, 4))) = int32(0)
			return l0
		} else {
			v27 = int32(0)
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, l0, v18, l1+v20-v18, v20, v20, v27, v27)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v20
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				v35 = v34
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if base.I32_extend8_s(v35) < int32(0) {
					v40 = v36
				} else {
					v40 = l0
				}
				v43 = v40 + v20<<(uint(int32(2))%32)
				v45 = l1 & int32(7)
				if v45 == int32(0) {
					v66 = v43
					v67 = l1
				} else {
					v53 = v43
					v56 = v45
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = l2
						v60 = v53 + int32(4)
						v62 = v56 - int32(1)
						if v62 != 0 {
							v53 = v60
							v56 = v62
							continue
						} else {
							break
						}
						break
					}
					v66 = v60
					v67 = l1 & int32(-8)
				}
				if base.Ui32(int32(8)) <= base.Ui32(l1) {
					v76 = v66
					v77 = v67
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(28))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(24))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(20))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(16))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(12))), 0, 4))) = l2
						v97 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v97)), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(4))), 0, 4))) = l2
						v106 = v77 - v97
						if v106 != 0 {
							v76 = v76 + int32(32)
							v77 = v106
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				v115 = l1 + v20
				v116 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v116 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v115
				} else {
					v121 = v115 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v121)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v115<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return l0
			}
		}
	} else {
		return l0
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmPKw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v7 = int32(0)
	for {
		v11 = v7 + int32(4)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v7)), 0, 4)))
		if v12 != 0 {
			v7 = v11
			continue
		} else {
			break
		}
		break
	}
	v17 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmPKwm(m, l0, l1, l2, (v11-int32(4))>>(uint(int32(2))%32))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		return v17
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmRKS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
	v11 = base.B2i32(v9 < int32(0))
	if v9 < int32(0) {
		v12 = v8
	} else {
		v12 = v9
	}
	if base.Ui32(v12) < base.Ui32(l3) {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		if v9 < int32(0) {
			v21 = v20
		} else {
			v21 = l2
		}
		v23 = v12 - l3
		if base.Ui32(v23) < base.Ui32(l4) {
			v25 = v23
		} else {
			v25 = l4
		}
		v26 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmPKwm(m, l0, l1, l3<<(uint(int32(2))%32)+v21, v25)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			return v26
		}
	}
}
