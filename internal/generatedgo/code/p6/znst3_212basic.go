package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v17 = base.B2i32(v15 < int32(0))
	if v15 < int32(0) {
		v18 = v9&int32(2147483647) - int32(1)
	} else {
		v18 = int32(10)
	}
	if base.Ui32(l2) <= base.Ui32(v18) {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v15 < int32(0) {
			v21 = v20
		} else {
			v21 = l0
		}
		if l2 != 0 {
			if l2 != 0 {
				base.MemoryCopy(m, v21, l1, l2)
			} else {
			}
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v26 = v23
		} else {
			v26 = int32(base.Ui32(v9) >> (uint(int32(24)) % 32))
		}
		if base.I32_extend8_s(v26) < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
			v83 = v21
		} else {
			v32 = l2 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v32)
			v83 = v21
		}
		v87 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v83)), 0, 1))) = uint8(v87)
		return l0
	} else {
		if base.Ui32(int32(2147483638)-v18) < base.Ui32(l2-v18) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v91 = m.ExcPending
			if v91 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.Ui32(v18) <= base.Ui32(int32(1073741810)) {
				v44 = v18 << (uint(int32(1)) % 32)
				if base.Ui32(v44) < base.Ui32(l2) {
					v46 = l2
				} else {
					v46 = v44
				}
				if base.Ui32(v46) < base.Ui32(int32(11)) {
					v53 = int32(11)
				} else {
					v53 = v46 | int32(7) + int32(1)
				}
				v55 = v53
			} else {
				v55 = int32(2147483639)
			}
			v56 = F__Znwm(m, v55)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				if l2 != 0 {
					base.MemoryCopy(m, v56, l1, l2)
				} else {
				}
				if v18 != int32(10) {
					if v15 < int32(0) {
						v65 = v39
					} else {
						v65 = l0
					}
					if v65 == int32(0) {
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v69 == int32(0) {
						} else {
							v73 = F_malloc_usable_size(m, v65)
							mBase = m.M
							v76 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v73))
						}
					}
					F_dlfree(m, v65)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v56
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v55 | int32(-2147483648)
				v83 = v56
				v87 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v83)), 0, 1))) = uint8(v87)
				return l0
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6__initEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v3 = l2
	if base.Ui32(v3) < base.Ui32(int32(2147483640)) {
		if base.Ui32(int32(11)) <= base.Ui32(v3) {
			v11 = v3 | int32(7)
			v14 = F__Znwm(m, v11+int32(1))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v11 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v3
				v24 = v14
				if v3 == int32(0) {
					v30 = v24
				} else {
					base.MemoryCopy(m, v24, l1, v3)
					v30 = v24
				}
				v34 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v3)), 0, 1))) = uint8(v34)
				return
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v3)
			if v3 == int32(0) {
				v30 = l0
			} else {
				v24 = l0
				if v3 == int32(0) {
					v30 = v24
				} else {
					base.MemoryCopy(m, v24, l1, v3)
					v30 = v24
				}
			}
			v34 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v3)), 0, 1))) = uint8(v34)
			return
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	if l1 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v16 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		v18 = base.B2i32(v16 < int32(0))
		if v16 < int32(0) {
			v19 = v10&int32(2147483647) - int32(1)
		} else {
			v19 = int32(10)
		}
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v16 < int32(0) {
			v21 = v20
		} else {
			v21 = v16
		}
		if base.Ui32(l1) <= base.Ui32(v19-v21) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v10 < int32(0) {
				v27 = v24
			} else {
				v27 = l0
			}
			v82 = l1 + v21
			v83 = v27
			if l1 != 0 {
				base.MemoryFill(m, v21+v83, l2, l1)
			} else {
			}
			v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v88 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v82
			} else {
				v93 = v82 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v93)
			}
			v96 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v83)), 0, 1))) = uint8(v96)
			return l0
		} else {
			v29 = int32(2147483639)
			v30 = l1 + v21
			if base.Ui32(v29-v19) < base.Ui32(v30-v19) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v16 < int32(0) {
					v38 = v35
				} else {
					v38 = l0
				}
				if base.Ui32(v19) <= base.Ui32(int32(1073741810)) {
					v43 = v19 << (uint(int32(1)) % 32)
					if base.Ui32(v43) < base.Ui32(v30) {
						v45 = v30
					} else {
						v45 = v43
					}
					if base.Ui32(v45) < base.Ui32(int32(11)) {
						v52 = int32(11)
					} else {
						v52 = v45 | int32(7) + int32(1)
					}
					v53 = v52
				} else {
					v53 = v29
				}
				v54 = F__Znwm(m, v53)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return int32(0)
				} else {
					if v21 == int32(0) {
					} else {
						if v21 == int32(0) {
						} else {
							base.MemoryCopy(m, v54, v38, v21)
						}
					}
					if v19 != int32(10) {
						if v38 == int32(0) {
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v68 == int32(0) {
							} else {
								v72 = F_malloc_usable_size(m, v38)
								mBase = m.M
								v75 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v72))
							}
						}
						F_dlfree(m, v38)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v54
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v21
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53 | int32(-2147483648)
					v82 = v30
					v83 = v54
					if l1 != 0 {
						base.MemoryFill(m, v21+v83, l2, l1)
					} else {
					}
					v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					if v88 < int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v82
					} else {
						v93 = v82 & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v93)
					}
					v96 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v83)), 0, 1))) = uint8(v96)
					return l0
				}
			}
		}
	} else {
		return l0
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6assignERKS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v10 = base.B2i32(v8 < int32(0))
	if v8 < int32(0) {
		v11 = v7
	} else {
		v11 = v8
	}
	if base.Ui32(v11) < base.Ui32(l2) {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v8 < int32(0) {
			v18 = v17
		} else {
			v18 = l1
		}
		v20 = v11 - l2
		if base.Ui32(v20) < base.Ui32(l3) {
			v22 = v20
		} else {
			v22 = l3
		}
		v23 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m, l0, v18+l2, v22)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			return v23
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6assignEmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if int32(0) <= v15 {
		v18 = int32(10)
	} else {
		v18 = v10&int32(2147483647) - int32(1)
	}
	if base.Ui32(v18) < base.Ui32(l1) {
		if base.Ui32(int32(2147483639)-v18) < base.Ui32(l1-v18) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v81 = m.ExcPending
			if v81 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.Ui32(int32(1073741811)) <= base.Ui32(v18) {
				v27 = int32(2147483639)
				v29 = F__Znwm(m, v27)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v49 = v29
					v50 = v27
					if v15 < int32(0) {
						v53 = v24
					} else {
						v53 = l0
					}
					if v53 == int32(0) {
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v57 == int32(0) {
						} else {
							v61 = F_malloc_usable_size(m, v53)
							mBase = m.M
							v64 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v61))
						}
					}
					F_dlfree(m, v53)
					mBase = m.M
					v66 = v49
					v67 = v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v66
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v67 | int32(-2147483648)
					v82 = v66
					if l1 != 0 {
						base.MemoryFill(m, v82, l2, l1)
					} else {
					}
					v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					v87 = v82
					v90 = v86
					if base.I32_extend8_s(v90) < int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
					} else {
						v96 = l1 & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v96)
					}
					v99 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v87)), 0, 1))) = uint8(v99)
					return l0
				}
			} else {
				v35 = v18 << (uint(int32(1)) % 32)
				if base.Ui32(v35) < base.Ui32(l1) {
					v37 = l1
				} else {
					v37 = v35
				}
				if base.Ui32(v37) < base.Ui32(int32(11)) {
					v44 = int32(11)
				} else {
					v44 = v37 | int32(7) + int32(1)
				}
				v45 = F__Znwm(m, v44)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					if v18 == int32(10) {
						v66 = v45
						v67 = v44
					} else {
						v49 = v45
						v50 = v44
						if v15 < int32(0) {
							v53 = v24
						} else {
							v53 = l0
						}
						if v53 == int32(0) {
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v57 == int32(0) {
							} else {
								v61 = F_malloc_usable_size(m, v53)
								mBase = m.M
								v64 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v61))
							}
						}
						F_dlfree(m, v53)
						mBase = m.M
						v66 = v49
						v67 = v50
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v66
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v67 | int32(-2147483648)
					v82 = v66
					if l1 != 0 {
						base.MemoryFill(m, v82, l2, l1)
					} else {
					}
					v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					v87 = v82
					v90 = v86
					if base.I32_extend8_s(v90) < int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
					} else {
						v96 = l1 & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v96)
					}
					v99 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v87)), 0, 1))) = uint8(v99)
					return l0
				}
			}
		}
	} else {
		v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v10 < int32(0) {
			v77 = v74
		} else {
			v77 = l0
		}
		if l1 != 0 {
			v82 = v77
			if l1 != 0 {
				base.MemoryFill(m, v82, l2, l1)
			} else {
			}
			v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v87 = v82
			v90 = v86
		} else {
			v87 = v77
			v90 = int32(base.Ui32(v10) >> (uint(int32(24)) % 32))
		}
		if base.I32_extend8_s(v90) < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
		} else {
			v96 = l1 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v96)
		}
		v99 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v87)), 0, 1))) = uint8(v99)
		return l0
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7replaceEmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v5 = F_strlen(m, l3)
	v6 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7replaceEmmPKcm(m, l0, l1, l2, l3, v5)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7replaceEmmPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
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
		if v12 < int32(0) {
			v23 = v17&int32(2147483647) - int32(1)
		} else {
			v23 = int32(10)
		}
		v24 = v15 - l1
		if base.Ui32(v24) < base.Ui32(l2) {
			v26 = v24
		} else {
			v26 = l2
		}
		if base.Ui32(l4) <= base.Ui32(v23+(v26-v15)) {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v12 < int32(0) {
				v33 = v30
			} else {
				v33 = l0
			}
			if l4 == v26 {
				v81 = l1
				v82 = l4
				v83 = l3
				v85 = l4
				if v82 == int32(0) {
				} else {
					if v82 == int32(0) {
					} else {
						base.MemoryCopy(m, v81+v33, v83, v82)
					}
				}
				v95 = v82 - v85 + v15
				v96 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if int32(0) <= v96 {
					v108 = v95 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v108)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v95
				}
				v111 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v33)), 0, 1))) = uint8(v111)
				return l0
			} else {
				if base.Ui32(v24) <= base.Ui32(l2) {
					v81 = l1
					v82 = l4
					v83 = l3
					v85 = v26
					if v82 == int32(0) {
					} else {
						if v82 == int32(0) {
						} else {
							base.MemoryCopy(m, v81+v33, v83, v82)
						}
					}
					v95 = v82 - v85 + v15
					v96 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					if int32(0) <= v96 {
						v108 = v95 & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v108)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v95
					}
					v111 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v33)), 0, 1))) = uint8(v111)
					return l0
				} else {
					v36 = v24 - v26
					v37 = l1 + v33
					if base.Ui32(l4) < base.Ui32(v26) {
						if l4 == int32(0) {
						} else {
							if l4 == int32(0) {
							} else {
								base.MemoryCopy(m, v37, l3, l4)
							}
						}
						if v36 != 0 {
							base.MemoryCopy(m, l4+v37, v26+v37, v36)
						} else {
						}
						v48 = l4 - v26 + v15
						v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						if int32(0) <= v49 {
							v101 = v48 & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v101)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v48
						}
						v104 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v33)), 0, 1))) = uint8(v104)
						return l0
					} else {
						if base.Ui32(v15+v33) <= base.Ui32(l3) {
							v71 = l1
							v72 = l4
							v73 = l3
							v74 = v26
						} else {
							if base.Ui32(l3) < base.Ui32(v37+int32(1)) {
								v71 = l1
								v72 = l4
								v73 = l3
								v74 = v26
							} else {
								if base.Ui32(v26+v37) <= base.Ui32(l3) {
									v71 = l1
									v72 = l4
									v73 = l3 + (l4 - v26)
									v74 = v26
								} else {
									if l2 == int32(0) {
									} else {
										if v26 == int32(0) {
										} else {
											base.MemoryCopy(m, v37, l3, v26)
										}
									}
									v71 = l1 + v26
									v72 = l4 - v26
									v73 = l3 + l4
									v74 = int32(0)
								}
							}
						}
						if v36 == int32(0) {
							v81 = v71
							v82 = v72
							v83 = v73
							v85 = v74
						} else {
							v77 = v71 + v33
							base.MemoryCopy(m, v77+v72, v77+v74, v36)
							v81 = v71
							v82 = v72
							v83 = v73
							v85 = v74
						}
						if v82 == int32(0) {
						} else {
							if v82 == int32(0) {
							} else {
								base.MemoryCopy(m, v81+v33, v83, v82)
							}
						}
						v95 = v82 - v85 + v15
						v96 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						if int32(0) <= v96 {
							v108 = v95 & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v108)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v95
						}
						v111 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v33)), 0, 1))) = uint8(v111)
						return l0
					}
				}
			}
		} else {
			F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m, l0, v23, l4+v15-(v26+v23), v15, l1, v26, l4, l3)
			mBase = m.M
			v120 = m.ExcPending
			if v120 != 0 {
				return int32(0)
			} else {
				return l0
			}
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v123 = m.ExcPending
		if v123 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7replaceEmmRKS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 11, 1))))
	v12 = base.B2i32(v10 < int32(0))
	if v10 < int32(0) {
		v13 = v9
	} else {
		v13 = v10
	}
	if base.Ui32(v13) < base.Ui32(l4) {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		if v10 < int32(0) {
			v20 = v19
		} else {
			v20 = l3
		}
		v22 = v13 - l4
		if base.Ui32(v22) < base.Ui32(l5) {
			v24 = v22
		} else {
			v24 = l5
		}
		v25 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7replaceEmmPKcm(m, l0, l1, l2, v20+l4, v24)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			return v25
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = int32(1)
	v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v16 = base.B2i32(v14 < int32(0))
	if v14 < int32(0) {
		v17 = v8&int32(2147483647) - v11
	} else {
		v17 = v11
	}
	if base.Ui32(l2) <= base.Ui32(v17) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v14 < int32(0) {
			v20 = v19
		} else {
			v20 = l0
		}
		if l2 != 0 {
			v22 = l2 << (uint(int32(2)) % 32)
			if v22 != 0 {
				base.MemoryCopy(m, v20, l1, v22)
			} else {
			}
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v28 = v24
		} else {
			v28 = int32(base.Ui32(v8) >> (uint(int32(24)) % 32))
		}
		if base.I32_extend8_s(v28) < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
		} else {
			v34 = l2 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v34)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+l2<<(uint(int32(2))%32))), 0, 4))) = int32(0)
		return l0
	} else {
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v14 < int32(0) {
			v44 = v43
		} else {
			v44 = v14
		}
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m, l0, v17, l2-v17, v44, int32(0), v44, l2, l1)
		mBase = m.M
		v49 = m.ExcPending
		if v49 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6assignERKS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v10 = base.B2i32(v8 < int32(0))
	if v8 < int32(0) {
		v11 = v7
	} else {
		v11 = v8
	}
	if base.Ui32(v11) < base.Ui32(l2) {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v8 < int32(0) {
			v20 = v19
		} else {
			v20 = l1
		}
		v22 = v11 - l2
		if base.Ui32(v22) < base.Ui32(l3) {
			v24 = v22
		} else {
			v24 = l3
		}
		v25 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, l0, l2<<(uint(int32(2))%32)+v20, v24)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			return v25
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6resizeEmw(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v12 = base.B2i32(v10 < int32(0))
	if v10 < int32(0) {
		v13 = v9
	} else {
		v13 = v10
	}
	if base.Ui32(v13) < base.Ui32(l1) {
		v15 = l1 - v13
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v19 = int32(1)
		if v10 < int32(0) {
			v22 = v16&int32(2147483647) - v19
		} else {
			v22 = v19
		}
		if base.Ui32(v15) <= base.Ui32(v22-v13) {
			v34 = int32(base.Ui32(v16) >> (uint(int32(24)) % 32))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.I32_extend8_s(v34) < int32(0) {
				v39 = v35
			} else {
				v39 = l0
			}
			v42 = v39 + v13<<(uint(int32(2))%32)
			v44 = v15 & int32(7)
			if v44 != 0 {
				v50 = v42
				v52 = v44
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = l2
					v57 = v50 + int32(4)
					v59 = v52 - int32(1)
					if v59 != 0 {
						v50 = v57
						v52 = v59
						continue
					} else {
						break
					}
					break
				}
				v63 = v57
				v67 = l1 - v13 - v44
			} else {
				v63 = v42
				v67 = v15
			}
			if base.Ui32(v13-l1) <= base.Ui32(int32(-8)) {
				v74 = v63
				v78 = v67
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(28))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(24))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(20))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(16))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(12))), 0, 4))) = l2
					v95 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v95)), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(4))), 0, 4))) = l2
					v104 = v78 - v95
					if v104 != 0 {
						v74 = v74 + int32(32)
						v78 = v104
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v113 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
				v133 = v39
			} else {
				v118 = l1 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v118)
				v133 = v39
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+l1<<(uint(int32(2))%32))), 0, 4))) = int32(0)
			return
		} else {
			v28 = int32(0)
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, l0, v22, l1-v22, v13, v13, v28, v28)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				v34 = v33
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if base.I32_extend8_s(v34) < int32(0) {
					v39 = v35
				} else {
					v39 = l0
				}
				v42 = v39 + v13<<(uint(int32(2))%32)
				v44 = v15 & int32(7)
				if v44 != 0 {
					v50 = v42
					v52 = v44
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = l2
						v57 = v50 + int32(4)
						v59 = v52 - int32(1)
						if v59 != 0 {
							v50 = v57
							v52 = v59
							continue
						} else {
							break
						}
						break
					}
					v63 = v57
					v67 = l1 - v13 - v44
				} else {
					v63 = v42
					v67 = v15
				}
				if base.Ui32(v13-l1) <= base.Ui32(int32(-8)) {
					v74 = v63
					v78 = v67
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(28))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(24))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(20))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(16))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(12))), 0, 4))) = l2
						v95 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v95)), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(4))), 0, 4))) = l2
						v104 = v78 - v95
						if v104 != 0 {
							v74 = v74 + int32(32)
							v78 = v104
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v113 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
					v133 = v39
				} else {
					v118 = l1 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v118)
					v133 = v39
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+l1<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return
			}
		}
	} else {
		if v10 < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
			v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v133 = v123
		} else {
			v125 = l1 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v125)
			v133 = l0
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+l1<<(uint(int32(2))%32))), 0, 4))) = int32(0)
		return
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	v11 = int32(1073741815)
	if base.Ui32(l2) <= base.Ui32(v11-l1) {
		v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if base.Ui32(l1) <= base.Ui32(int32(536870898)) {
			v19 = l1 + l2
			v21 = l1 << (uint(int32(1)) % 32)
			if base.Ui32(v21) < base.Ui32(v19) {
				v23 = v19
			} else {
				v23 = v21
			}
			v24 = int32(1)
			v27 = v23 | v24 + v24
			if base.Ui32(int32(1073741824)) <= base.Ui32(v27) {
				F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v31 = v27
				if v15 < int32(0) {
					v34 = v16
				} else {
					v34 = l0
				}
				v37 = F__Znwm(m, v31<<(uint(int32(2))%32))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return
				} else {
					if l4 == int32(0) {
					} else {
						v42 = l4 << (uint(int32(2)) % 32)
						if v42 == int32(0) {
						} else {
							base.MemoryCopy(m, v37, v34, v42)
						}
					}
					v47 = l4 + l5
					if l3 == v47 {
					} else {
						v51 = (l3 - v47) << (uint(int32(2)) % 32)
						if v51 == int32(0) {
						} else {
							v54 = int32(2)
							v55 = l4 << (uint(v54) % 32)
							base.MemoryCopy(m, v37+v55+l6<<(uint(v54)%32), v55+v34+l5<<(uint(v54)%32), v51)
						}
					}
					if l1 != int32(1) {
						if v34 == int32(0) {
						} else {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v72 == int32(0) {
							} else {
								v76 = F_malloc_usable_size(m, v34)
								mBase = m.M
								v79 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v76))
							}
						}
						F_dlfree(m, v34)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v37
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v31 | int32(-2147483648)
					return
				}
			}
		} else {
			v31 = v11
			if v15 < int32(0) {
				v34 = v16
			} else {
				v34 = l0
			}
			v37 = F__Znwm(m, v31<<(uint(int32(2))%32))
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return
			} else {
				if l4 == int32(0) {
				} else {
					v42 = l4 << (uint(int32(2)) % 32)
					if v42 == int32(0) {
					} else {
						base.MemoryCopy(m, v37, v34, v42)
					}
				}
				v47 = l4 + l5
				if l3 == v47 {
				} else {
					v51 = (l3 - v47) << (uint(int32(2)) % 32)
					if v51 == int32(0) {
					} else {
						v54 = int32(2)
						v55 = l4 << (uint(v54) % 32)
						base.MemoryCopy(m, v37+v55+l6<<(uint(v54)%32), v55+v34+l5<<(uint(v54)%32), v51)
					}
				}
				if l1 != int32(1) {
					if v34 == int32(0) {
					} else {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v72 == int32(0) {
						} else {
							v76 = F_malloc_usable_size(m, v34)
							mBase = m.M
							v79 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v76))
						}
					}
					F_dlfree(m, v34)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v31 | int32(-2147483648)
				return
			}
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
