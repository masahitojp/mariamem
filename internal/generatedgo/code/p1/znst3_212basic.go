package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE26__erase_external_with_moveEmm(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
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
			v20 = v14 - v16
			if v20 != 0 {
				v21 = l1 + v18
				base.MemoryCopy(m, v21, v21+v16, v20)
			} else {
			}
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v27 = v25
		} else {
			v27 = v10
		}
		v28 = v13 - v16
		if base.I32_extend8_s(v27) < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v28
		} else {
			v34 = v28 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v34)
		}
		v37 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v18)), 0, 1))) = uint8(v37)
	} else {
	}
	return
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendERKS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v13 = base.B2i32(v11 < int32(0))
	if v11 < int32(0) {
		v14 = v10
	} else {
		v14 = v11
	}
	if base.Ui32(l2) <= base.Ui32(v14) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v11 < int32(0) {
			v17 = v16
		} else {
			v17 = l1
		}
		v18 = v17 + l2
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		v27 = base.B2i32(v25 < int32(0))
		if v25 < int32(0) {
			v28 = v19&int32(2147483647) - int32(1)
		} else {
			v28 = int32(10)
		}
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v25 < int32(0) {
			v30 = v29
		} else {
			v30 = v25
		}
		v32 = v14 - l2
		if base.Ui32(v32) < base.Ui32(l3) {
			v34 = v32
		} else {
			v34 = l3
		}
		if base.Ui32(v34) <= base.Ui32(v28-v30) {
			if v34 == int32(0) {
				return l0
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v25 < int32(0) {
					v41 = v38
				} else {
					v41 = l0
				}
				if v34 != 0 {
					base.MemoryCopy(m, v41+v30, v18, v34)
				} else {
				}
				v44 = v34 + v30
				v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v45 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v44
				} else {
					v50 = v44 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v50)
				}
				v53 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v41)), 0, 1))) = uint8(v53)
				return l0
			}
		} else {
			F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m, l0, v28, v34+v30-v28, v30, v30, int32(0), v34, v18)
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				return int32(0)
			} else {
				return l0
			}
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v65 = m.ExcPending
		if v65 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmRKS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		if v9 < int32(0) {
			v19 = v18
		} else {
			v19 = l2
		}
		v21 = v12 - l3
		if base.Ui32(v21) < base.Ui32(l4) {
			v23 = v21
		} else {
			v23 = l4
		}
		v24 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKcm(m, l0, l1, v19+l3, v23)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			return v24
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6__initEPKwmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	if base.Ui32(l3) < base.Ui32(int32(1073741816)) {
		if base.Ui32(l3) <= base.Ui32(int32(1)) {
			v11 = l2 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v11)
			v26 = l0
			if l2 == int32(0) {
			} else {
				v32 = l2 << (uint(int32(2)) % 32)
				if v32 == int32(0) {
				} else {
					base.MemoryCopy(m, v26, l1, v32)
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+l2<<(uint(int32(2))%32))), 0, 4))) = int32(0)
			return
		} else {
			v14 = l3 | int32(1)
			v19 = F__Znwm(m, v14<<(uint(int32(2))%32)+int32(4))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v14 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
				v26 = v19
				if l2 == int32(0) {
				} else {
					v32 = l2 << (uint(int32(2)) % 32)
					if v32 == int32(0) {
					} else {
						base.MemoryCopy(m, v26, l1, v32)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+l2<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6appendEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v53 int32
	_ = v53
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = int32(1)
	v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v15 = base.B2i32(v13 < int32(0))
	if v13 < int32(0) {
		v16 = v7&int32(2147483647) - v10
	} else {
		v16 = v10
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v13 < int32(0) {
		v18 = v17
	} else {
		v18 = v13
	}
	if base.Ui32(l2) <= base.Ui32(v16-v18) {
		if l2 == int32(0) {
			return l0
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v13 < int32(0) {
				v26 = v23
			} else {
				v26 = l0
			}
			v28 = l2 << (uint(int32(2)) % 32)
			if v28 != 0 {
				base.MemoryCopy(m, v26+v18<<(uint(int32(2))%32), l1, v28)
			} else {
			}
			v33 = l2 + v18
			v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v34 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v33
			} else {
				v39 = v33 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v39)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v33<<(uint(int32(2))%32))), 0, 4))) = int32(0)
			return l0
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m, l0, v16, l2+v18-v16, v18, v18, int32(0), l2, l1)
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmmw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v150 int32
	_ = v150
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v10 < int32(0) {
		v13 = v9
	} else {
		v13 = v10
	}
	if base.Ui32(l1) <= base.Ui32(v13) {
		if l2 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v18 = int32(1)
			v22 = base.B2i32(v10 < int32(0))
			if v10 < int32(0) {
				v23 = v15&int32(2147483647) - v18
			} else {
				v23 = v18
			}
			if base.Ui32(l2) <= base.Ui32(v23-v13) {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v10 < int32(0) {
					v27 = v26
				} else {
					v27 = l0
				}
				if l1 == v13 {
					v52 = v27
				} else {
					v31 = (v13 - l1) << (uint(int32(2)) % 32)
					if v31 == int32(0) {
						v52 = v27
					} else {
						v34 = int32(2)
						v36 = v27 + l1<<(uint(v34)%32)
						base.MemoryCopy(m, v36+l2<<(uint(v34)%32), v36, v31)
						v52 = v27
					}
				}
				v55 = v52 + l1<<(uint(int32(2))%32)
				v57 = l2 & int32(7)
				if v57 == int32(0) {
					v76 = v55
					v80 = l2
				} else {
					v63 = v55
					v66 = v57
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = l3
						v72 = v63 + int32(4)
						v74 = v66 - int32(1)
						if v74 != 0 {
							v63 = v72
							v66 = v74
							continue
						} else {
							break
						}
						break
					}
					v76 = v72
					v80 = l2 & int32(-8)
				}
				if base.Ui32(int32(8)) <= base.Ui32(l2) {
					v86 = v76
					v90 = v80
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(28))), 0, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(24))), 0, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(20))), 0, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(16))), 0, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(12))), 0, 4))) = l3
						v109 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v109)), 0, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(4))), 0, 4))) = l3
						v118 = v90 - v109
						if v118 != 0 {
							v86 = v86 + int32(32)
							v90 = v118
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				v127 = l2 + v13
				v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v128 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v127
				} else {
					v133 = v127 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v133)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v127<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return l0
			} else {
				v41 = l2 + v13
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, l0, v23, v41-v23, v13, l1, int32(0), l2)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v41
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v52 = v49
					v55 = v52 + l1<<(uint(int32(2))%32)
					v57 = l2 & int32(7)
					if v57 == int32(0) {
						v76 = v55
						v80 = l2
					} else {
						v63 = v55
						v66 = v57
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = l3
							v72 = v63 + int32(4)
							v74 = v66 - int32(1)
							if v74 != 0 {
								v63 = v72
								v66 = v74
								continue
							} else {
								break
							}
							break
						}
						v76 = v72
						v80 = l2 & int32(-8)
					}
					if base.Ui32(int32(8)) <= base.Ui32(l2) {
						v86 = v76
						v90 = v80
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(28))), 0, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(24))), 0, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(20))), 0, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(16))), 0, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(12))), 0, 4))) = l3
							v109 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v109)), 0, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(4))), 0, 4))) = l3
							v118 = v90 - v109
							if v118 != 0 {
								v86 = v86 + int32(32)
								v90 = v118
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v127 = l2 + v13
					v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					if v128 < int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v127
					} else {
						v133 = v127 & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v133)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v127<<(uint(int32(2))%32))), 0, 4))) = int32(0)
					return l0
				}
			}
		} else {
			return l0
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v150 = m.ExcPending
		if v150 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
