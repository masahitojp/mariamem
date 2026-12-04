package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	v3 = l2
	if base.Ui32(v3) <= base.Ui32(int32(10)) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v3)
		if v3 == int32(0) {
			v36 = l0
		} else {
			if v3 == int32(0) {
				v36 = l0
			} else {
				base.MemoryCopy(m, l0, l1, v3)
				v36 = l0
			}
		}
		v39 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v36)), 0, 1))) = uint8(v39)
		return l0
	} else {
		if base.Ui32(v3-int32(2147483639)) <= base.Ui32(int32(-2147483630)) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v18 = int32(20)
			if base.Ui32(v3) <= base.Ui32(v18) {
				v21 = v18
			} else {
				v21 = v3
			}
			v23 = v21 | int32(7)
			v26 = F__Znwm(m, v23+int32(1))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				if v3 != 0 {
					base.MemoryCopy(m, v26, l1, v3)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v23 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v3
				v36 = v26
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v36)), 0, 1))) = uint8(v39)
				return l0
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v12 = base.B2i32(v10 < int32(0))
	if v10 < int32(0) {
		v13 = v9
	} else {
		v13 = v10
	}
	if base.Ui32(l1) <= base.Ui32(v13) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v10 < int32(0) {
			v21 = v15&int32(2147483647) - int32(1)
		} else {
			v21 = int32(10)
		}
		if base.Ui32(l3) <= base.Ui32(v21-v13) {
			if l3 == int32(0) {
				return l0
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v10 < int32(0) {
					v29 = v26
				} else {
					v29 = l0
				}
				if l1 != v13 {
					v31 = l1 + v29
					v32 = v13 - l1
					if v32 != 0 {
						base.MemoryCopy(m, l3+v31, v31, v32)
					} else {
					}
					if base.Ui32(l2) < base.Ui32(v29+v13) {
						v38 = l3
					} else {
						v38 = int32(0)
					}
					if base.Ui32(v31) <= base.Ui32(l2) {
						v41 = v38
					} else {
						v41 = int32(0)
					}
					v43 = l2 + v41
				} else {
					v43 = l2
				}
				if l3 != 0 {
					base.MemoryCopy(m, l1+v29, v43, l3)
				} else {
				}
				v48 = l3 + v13
				v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v49 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v48
				} else {
					v54 = v48 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v54)
				}
				v57 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v29)), 0, 1))) = uint8(v57)
				return l0
			}
		} else {
			F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m, l0, v21, l3+v13-v21, v13, l1, int32(0), l3, l2)
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
				return int32(0)
			} else {
				return l0
			}
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v69 = m.ExcPending
		if v69 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7replaceEmmmc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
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
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int64
	_ = v111
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v15 = base.B2i32(v13 < int32(0))
	if v13 < int32(0) {
		v16 = v12
	} else {
		v16 = v13
	}
	if base.Ui32(l1) <= base.Ui32(v16) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v13 < int32(0) {
			v24 = v18&int32(2147483647) - int32(1)
		} else {
			v24 = int32(10)
		}
		v25 = v16 - l1
		if base.Ui32(v25) < base.Ui32(l2) {
			v27 = v25
		} else {
			v27 = l2
		}
		if base.Ui32(v24+(v27-v16)) < base.Ui32(l3) {
			v52 = int32(2147483639)
			v55 = l3 + v16 - (v24 + v27)
			if base.Ui32(v55) <= base.Ui32(v52-v24) {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v60 < int32(0) {
					v63 = v59
				} else {
					v63 = l0
				}
				if base.Ui32(v24) <= base.Ui32(int32(1073741810)) {
					v67 = v55 + v24
					v69 = v24 << (uint(int32(1)) % 32)
					if base.Ui32(v69) < base.Ui32(v67) {
						v71 = v67
					} else {
						v71 = v69
					}
					if base.Ui32(v71) < base.Ui32(int32(11)) {
						v78 = int32(11)
					} else {
						v78 = v71 | int32(7) + int32(1)
					}
					v79 = v78
				} else {
					v79 = v52
				}
				v81 = F__Znwm(m, v79)
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					return int32(0)
				} else {
					if l1 == int32(0) {
					} else {
						if l1 == int32(0) {
						} else {
							base.MemoryCopy(m, v81, v63, l1)
						}
					}
					v88 = l1 + v27
					if v16 == v88 {
					} else {
						v90 = v16 - v88
						if v90 == int32(0) {
						} else {
							base.MemoryCopy(m, l1+v81+l3, l1+v63+v27, v90)
						}
					}
					if v24 != int32(10) {
						if v63 == int32(0) {
						} else {
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v104 == int32(0) {
							} else {
								v108 = F_malloc_usable_size(m, v63)
								mBase = m.M
								v111 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v108))
							}
						}
						F_dlfree(m, v63)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v79 | int32(-2147483648)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16 - v27 + l3
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v124 = v122
					if l3 == int32(0) {
						v132 = v124
					} else {
						base.MemoryFill(m, l1+v124, l4, l3)
						v132 = v124
					}
					v136 = l3 - v27 + v16
					v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					if v137 < int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v136
					} else {
						v142 = v136 & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v142)
					}
					v145 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v132)), 0, 1))) = uint8(v145)
					return l0
				}
			} else {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v121 = m.ExcPending
				if v121 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v13 < int32(0) {
				v34 = v31
			} else {
				v34 = l0
			}
			if base.Ui32(v25) <= base.Ui32(l2) {
			} else {
				if l3 == v27 {
				} else {
					v37 = v25 - v27
					if v37 == int32(0) {
					} else {
						v40 = l1 + v34
						base.MemoryCopy(m, v40+l3, v40+v27, v37)
					}
				}
			}
			if l3 == int32(0) {
				v132 = v34
			} else {
				v124 = v34
				if l3 == int32(0) {
					v132 = v124
				} else {
					base.MemoryFill(m, l1+v124, l4, l3)
					v132 = v124
				}
			}
			v136 = l3 - v27 + v16
			v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v137 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v136
			} else {
				v142 = v136 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v142)
			}
			v145 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v132)), 0, 1))) = uint8(v145)
			return l0
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE26__erase_external_with_moveEmm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	if l2 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		v12 = base.B2i32(v10 < int32(0))
		if v10 < int32(0) {
			v13 = v9
		} else {
			v13 = v10
		}
		v14 = v13 - l1
		if base.Ui32(v14) < base.Ui32(l2) {
			v16 = v14
		} else {
			v16 = l2
		}
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v10 < int32(0) {
			v18 = v17
		} else {
			v18 = l0
		}
		if base.Ui32(l2) < base.Ui32(v14) {
			v22 = (v14 - v16) << (uint(int32(2)) % 32)
			if v22 != 0 {
				v23 = int32(2)
				v25 = v18 + l1<<(uint(v23)%32)
				base.MemoryCopy(m, v25, v25+v16<<(uint(v23)%32), v22)
			} else {
			}
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v33 = v31
		} else {
			v33 = v10
		}
		v34 = v13 - v16
		if base.I32_extend8_s(v33) < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v34
		} else {
			v40 = v34 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v40)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v34<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	} else {
	}
	return
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7replaceEmmmw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v14 = base.B2i32(v12 < int32(0))
	if v12 < int32(0) {
		v15 = v11
	} else {
		v15 = v12
	}
	if base.Ui32(l1) <= base.Ui32(v15) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v20 = int32(1)
		if v12 < int32(0) {
			v23 = v17&int32(2147483647) - v20
		} else {
			v23 = v20
		}
		v24 = v15 - l1
		if base.Ui32(v24) < base.Ui32(l2) {
			v26 = v24
		} else {
			v26 = l2
		}
		if base.Ui32(v23+(v26-v15)) < base.Ui32(l3) {
			v59 = l3 + v15
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, l0, v23, v59-(v26+v23), v15, l1, v26, l3)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v59 - v26
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v69 = v66
				v74 = v69 + l1<<(uint(int32(2))%32)
				v76 = l3 & int32(7)
				if v76 == int32(0) {
					v97 = v74
					v101 = l3
				} else {
					v82 = v74
					v83 = v76
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = l4
						v93 = v82 + int32(4)
						v95 = v83 - int32(1)
						if v95 != 0 {
							v82 = v93
							v83 = v95
							continue
						} else {
							break
						}
						break
					}
					v97 = v93
					v101 = l3 & int32(-8)
				}
				if base.Ui32(l3-int32(1)) < base.Ui32(int32(7)) {
					v150 = v69
				} else {
					v109 = v97
					v113 = v101
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(28))), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(24))), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(20))), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(16))), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(12))), 0, 4))) = l4
						v134 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v134)), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(4))), 0, 4))) = l4
						v143 = v113 - v134
						if v143 != 0 {
							v109 = v109 + int32(32)
							v113 = v143
							continue
						} else {
							break
						}
						break
					}
					v150 = v69
				}
				v155 = l3 - v26 + v15
				v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v156 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v155
				} else {
					v161 = v155 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v161)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v155<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return l0
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v12 < int32(0) {
				v33 = v30
			} else {
				v33 = l0
			}
			if base.Ui32(v24) <= base.Ui32(l2) {
			} else {
				if l3 == v26 {
				} else {
					v38 = (v24 - v26) << (uint(int32(2)) % 32)
					if v38 == int32(0) {
					} else {
						v41 = int32(2)
						v43 = v33 + l1<<(uint(v41)%32)
						base.MemoryCopy(m, v43+l3<<(uint(v41)%32), v43+v26<<(uint(v41)%32), v38)
					}
				}
			}
			if l3 == int32(0) {
				v150 = v33
			} else {
				v69 = v33
				v74 = v69 + l1<<(uint(int32(2))%32)
				v76 = l3 & int32(7)
				if v76 == int32(0) {
					v97 = v74
					v101 = l3
				} else {
					v82 = v74
					v83 = v76
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = l4
						v93 = v82 + int32(4)
						v95 = v83 - int32(1)
						if v95 != 0 {
							v82 = v93
							v83 = v95
							continue
						} else {
							break
						}
						break
					}
					v97 = v93
					v101 = l3 & int32(-8)
				}
				if base.Ui32(l3-int32(1)) < base.Ui32(int32(7)) {
					v150 = v69
				} else {
					v109 = v97
					v113 = v101
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(28))), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(24))), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(20))), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(16))), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(12))), 0, 4))) = l4
						v134 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v134)), 0, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(4))), 0, 4))) = l4
						v143 = v113 - v134
						if v143 != 0 {
							v109 = v109 + int32(32)
							v113 = v143
							continue
						} else {
							break
						}
						break
					}
					v150 = v69
				}
			}
			v155 = l3 - v26 + v15
			v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v156 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v155
			} else {
				v161 = v155 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v161)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v155<<(uint(int32(2))%32))), 0, 4))) = int32(0)
			return l0
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v58 = m.ExcPending
		if v58 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7reserveEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v139 int32
	_ = v139
	if base.Ui32(l1) < base.Ui32(int32(1073741816)) {
		v13 = int32(1)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v19 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		if int32(0) <= v19 {
			v22 = v13
		} else {
			v22 = v14&int32(2147483647) - v13
		}
		if base.Ui32(v22) < base.Ui32(l1) {
			v24 = m.G0
			v25 = int32(1)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v34 = base.B2i32(v32 < int32(0))
			if v32 < int32(0) {
				v35 = v26&int32(2147483647) - v25
			} else {
				v35 = v25
			}
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v37 = int32(1)
			v38 = l1 | v37
			if base.Ui32(v38) <= base.Ui32(v37) {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v78 = l0
				v79 = v25
				v80 = v41
				if v26 < int32(0) {
					v85 = v36
				} else {
					v85 = int32(base.Ui32(v26) >> (uint(int32(24)) % 32))
				}
				v87 = v85 + int32(1)
				if v87 == int32(0) {
				} else {
					v91 = v87 << (uint(int32(2)) % 32)
					if v91 == int32(0) {
					} else {
						base.MemoryCopy(m, v78, v80, v91)
					}
				}
				if v79 != 0 {
					if v80 == int32(0) {
					} else {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v99 == int32(0) {
						} else {
							v103 = F_malloc_usable_size(m, v80)
							mBase = m.M
							v106 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v103))
						}
					}
					F_dlfree(m, v80)
					mBase = m.M
				} else {
				}
				if v32 < int32(0) {
					v108 = v36
				} else {
					v108 = v32
				}
				if base.Ui32(int32(2)) <= base.Ui32(v38) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v108
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v78
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38 + int32(1) | int32(-2147483648)
				} else {
					v119 = v108 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v119)
				}
				return
			} else {
				v43 = v38 + int32(1)
				if base.Ui32(v35) < base.Ui32(v38) {
					if base.Ui32(int32(1073741824)) <= base.Ui32(v43) {
						F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
						mBase = m.M
						v122 = m.ExcPending
						if v122 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v49 = F__Znwm(m, v43<<(uint(int32(2))%32))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return
						} else {
							v71 = v49
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v26 < int32(0) {
								v77 = v74
							} else {
								v77 = l0
							}
							v78 = v71
							v79 = int32(base.Ui32(v26) >> (uint(int32(31)) % 32))
							v80 = v77
							if v26 < int32(0) {
								v85 = v36
							} else {
								v85 = int32(base.Ui32(v26) >> (uint(int32(24)) % 32))
							}
							v87 = v85 + int32(1)
							if v87 == int32(0) {
							} else {
								v91 = v87 << (uint(int32(2)) % 32)
								if v91 == int32(0) {
								} else {
									base.MemoryCopy(m, v78, v80, v91)
								}
							}
							if v79 != 0 {
								if v80 == int32(0) {
								} else {
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v99 == int32(0) {
									} else {
										v103 = F_malloc_usable_size(m, v80)
										mBase = m.M
										v106 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v103))
									}
								}
								F_dlfree(m, v80)
								mBase = m.M
							} else {
							}
							if v32 < int32(0) {
								v108 = v36
							} else {
								v108 = v32
							}
							if base.Ui32(int32(2)) <= base.Ui32(v38) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v108
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v78
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38 + int32(1) | int32(-2147483648)
							} else {
								v119 = v108 & int32(127)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v119)
							}
							return
						}
					}
				} else {
					if base.Ui32(int32(1073741824)) <= base.Ui32(v43) {
						F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							v59 = int32(m.ExcTag)
							v60 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v59 == int32(1) {
								m.G0 = v24
								v66 = F___cxa_begin_catch(m, int32(v60))
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return
								} else {
									F___cxa_end_catch(m)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return
									} else {
										return
									}
								}
							} else {
								m.ExcPending = 1
								return
							}
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v57 = F__Znwm(m, v43<<(uint(int32(2))%32))
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							v59 = int32(m.ExcTag)
							v60 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v59 == int32(1) {
								m.G0 = v24
								v66 = F___cxa_begin_catch(m, int32(v60))
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return
								} else {
									F___cxa_end_catch(m)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return
									} else {
										return
									}
								}
							} else {
								m.ExcPending = 1
								return
							}
						} else {
							v71 = v57
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v26 < int32(0) {
								v77 = v74
							} else {
								v77 = l0
							}
							v78 = v71
							v79 = int32(base.Ui32(v26) >> (uint(int32(31)) % 32))
							v80 = v77
							if v26 < int32(0) {
								v85 = v36
							} else {
								v85 = int32(base.Ui32(v26) >> (uint(int32(24)) % 32))
							}
							v87 = v85 + int32(1)
							if v87 == int32(0) {
							} else {
								v91 = v87 << (uint(int32(2)) % 32)
								if v91 == int32(0) {
								} else {
									base.MemoryCopy(m, v78, v80, v91)
								}
							}
							if v79 != 0 {
								if v80 == int32(0) {
								} else {
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v99 == int32(0) {
									} else {
										v103 = F_malloc_usable_size(m, v80)
										mBase = m.M
										v106 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v103))
									}
								}
								F_dlfree(m, v80)
								mBase = m.M
							} else {
							}
							if v32 < int32(0) {
								v108 = v36
							} else {
								v108 = v32
							}
							if base.Ui32(int32(2)) <= base.Ui32(v38) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v108
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v78
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38 + int32(1) | int32(-2147483648)
							} else {
								v119 = v108 & int32(127)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v119)
							}
							return
						}
					}
				}
			}
		} else {
			return
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v139 = m.ExcPending
		if v139 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	v9 = int32(0)
	for {
		v13 = v9 + int32(4)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v9)), 0, 4)))
		if v14 != 0 {
			v9 = v13
			continue
		} else {
			break
		}
		break
	}
	v18 = (v13 - int32(4)) >> (uint(int32(2)) % 32)
	if base.Ui32(v18) < base.Ui32(int32(1073741816)) {
		if base.Ui32(int32(2)) <= base.Ui32(v18) {
			v24 = v18 | int32(1)
			v29 = F__Znwm(m, v24<<(uint(int32(2))%32)+int32(4))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v24 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v29
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v18
				v39 = v29
				v42 = v18 << (uint(int32(2)) % 32)
				if v42 == int32(0) {
					v46 = v39
				} else {
					base.MemoryCopy(m, v39, l1, v42)
					v46 = v39
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v18<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v18)
			if v18 == int32(0) {
				v46 = l0
			} else {
				v39 = l0
				v42 = v18 << (uint(int32(2)) % 32)
				if v42 == int32(0) {
					v46 = v39
				} else {
					base.MemoryCopy(m, v39, l1, v42)
					v46 = v39
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v18<<(uint(int32(2))%32))), 0, 4))) = int32(0)
			return
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v54 = m.ExcPending
		if v54 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2ERKS5_mmRKS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v12 = base.B2i32(v10 < int32(0))
	if v10 < int32(0) {
		v13 = v9
	} else {
		v13 = v10
	}
	if base.Ui32(l2) <= base.Ui32(v13) {
		v15 = v13 - l2
		if base.Ui32(v15) < base.Ui32(l3) {
			v17 = v15
		} else {
			v17 = l3
		}
		if base.Ui32(int32(1073741816)) <= base.Ui32(v17) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if base.Ui32(int32(2)) <= base.Ui32(v17) {
				v24 = v17 | int32(1)
				v29 = F__Znwm(m, v24<<(uint(int32(2))%32)+int32(4))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v24 - int32(2147483647)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v29
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v17
					v41 = v29
					v44 = v17 << (uint(int32(2)) % 32)
					if v44 == int32(0) {
						v52 = v41
					} else {
						if v10 < int32(0) {
							v49 = v20
						} else {
							v49 = l1
						}
						base.MemoryCopy(m, v41, l2<<(uint(int32(2))%32)+v49, v44)
						v52 = v41
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v17<<(uint(int32(2))%32))), 0, 4))) = int32(0)
					return l0
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v17)
				if v17 == int32(0) {
					v52 = l0
				} else {
					v41 = l0
					v44 = v17 << (uint(int32(2)) % 32)
					if v44 == int32(0) {
						v52 = v41
					} else {
						if v10 < int32(0) {
							v49 = v20
						} else {
							v49 = l1
						}
						base.MemoryCopy(m, v41, l2<<(uint(int32(2))%32)+v49, v44)
						v52 = v41
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v17<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return l0
			}
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v61 = m.ExcPending
		if v61 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
