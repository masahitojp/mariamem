package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = v9 & int32(2147483647)
	if base.Ui32(l2) < base.Ui32(v11) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if l2 == int32(0) {
			v77 = v14
		} else {
			if l2 == int32(0) {
				v77 = v14
			} else {
				base.MemoryCopy(m, v14, l1, l2)
				v77 = v14
			}
		}
		v81 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v77)), 0, 1))) = uint8(v81)
		return l0
	} else {
		v20 = int32(2147483639)
		if base.Ui32(v20-v11) < base.Ui32(l2-v11+int32(1)) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v85 = m.ExcPending
			if v85 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v29 = v11 - int32(1)
			if base.Ui32(v29) <= base.Ui32(int32(1073741810)) {
				v34 = v29 << (uint(int32(1)) % 32)
				if base.Ui32(v34) < base.Ui32(l2) {
					v36 = l2
				} else {
					v36 = v34
				}
				if base.Ui32(v36) < base.Ui32(int32(11)) {
					v43 = int32(11)
				} else {
					v43 = v36 | int32(7) + int32(1)
				}
				v45 = v43
			} else {
				v45 = v20
			}
			v46 = F__Znwm(m, v45)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return int32(0)
			} else {
				if l2 == int32(0) {
				} else {
					if l2 == int32(0) {
					} else {
						base.MemoryCopy(m, v46, l1, l2)
					}
				}
				if v11 != int32(11) {
					if v9 < int32(0) {
						v59 = v27
					} else {
						v59 = l0
					}
					if v59 == int32(0) {
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v63 == int32(0) {
						} else {
							v67 = F_malloc_usable_size(m, v59)
							mBase = m.M
							v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
						}
					}
					F_dlfree(m, v59)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v46
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v45 | int32(-2147483648)
				v77 = v46
				v81 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v77)), 0, 1))) = uint8(v81)
				return l0
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	v3 = l2
	if base.Ui32(v3) <= base.Ui32(int32(10)) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v3)
		v22 = l0
		v26 = v3 + int32(1)
		if v26 != 0 {
			base.MemoryCopy(m, v22, l1, v26)
		} else {
		}
		return
	} else {
		if base.Ui32(int32(2147483640)) <= base.Ui32(v3) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v12 = v3 | int32(7)
			v15 = F__Znwm(m, v12+int32(1))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v3
				v22 = v15
				v26 = v3 + int32(1)
				if v26 != 0 {
					base.MemoryCopy(m, v22, l1, v26)
				} else {
				}
				return
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6__initEPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	if base.Ui32(l3) < base.Ui32(int32(2147483640)) {
		if base.Ui32(l3) <= base.Ui32(int32(10)) {
			v11 = l2 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v11)
			v24 = l0
			if l2 == int32(0) {
			} else {
				if l2 == int32(0) {
				} else {
					base.MemoryCopy(m, v24, l1, l2)
				}
			}
			v33 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+l2)), 0, 1))) = uint8(v33)
			return
		} else {
			v14 = l3 | int32(7)
			v17 = F__Znwm(m, v14+int32(1))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v14 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
				v24 = v17
				if l2 == int32(0) {
				} else {
					if l2 == int32(0) {
					} else {
						base.MemoryCopy(m, v24, l1, l2)
					}
				}
				v33 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+l2)), 0, 1))) = uint8(v33)
				return
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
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
			if l2 != 0 {
				base.MemoryCopy(m, v18+v26, l1, l2)
			} else {
			}
			v29 = l2 + v18
			v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v30 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29
			} else {
				v35 = v29 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v35)
			}
			v38 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v26)), 0, 1))) = uint8(v38)
			return l0
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m, l0, v16, l2+v18-v16, v18, v18, int32(0), l2, l1)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6resizeEmc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v7 < int32(0) {
		v10 = v6
	} else {
		v10 = v7
	}
	if base.Ui32(v10) < base.Ui32(l1) {
		v13 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, l0, l1-v10, l2)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			return
		}
	} else {
		if v7 < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = v18
		} else {
			v20 = l1 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v20)
			v22 = l0
		}
		v24 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+l1)), 0, 1))) = uint8(v24)
		return
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	v2 = l1
	v8 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if int32(0) <= v8 {
		v11 = int32(10)
		if v8 != v11 {
			v92 = (v8 + int32(1)) & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v92)
			v94 = l0
			v95 = v8
			v99 = v94 + v95
			v100 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1, 1))) = uint8(v100)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v2)
			return
		} else {
			v42 = v11
			v43 = l0
			v46 = int32(24)
			v50 = v42
			v51 = v43
			v52 = v42 + int32(1)
			v53 = v46
			v54 = F__Znwm(m, v53)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return
			} else {
				if v50 == int32(0) {
				} else {
					if v50 == int32(0) {
					} else {
						base.MemoryCopy(m, v54, v51, v50)
					}
				}
				if v52 != int32(11) {
					if v51 == int32(0) {
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v66 == int32(0) {
						} else {
							v70 = F_malloc_usable_size(m, v51)
							mBase = m.M
							v73 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v70))
						}
					}
					F_dlfree(m, v51)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v54
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53 | int32(-2147483648)
				v79 = v54
				v80 = v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v80 + int32(1)
				v94 = v79
				v95 = v80
				v99 = v94 + v95
				v100 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1, 1))) = uint8(v100)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v2)
				return
			}
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v18 = v16 & int32(2147483647)
		v20 = v18 - int32(1)
		if v15 != v20 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v79 = v22
			v80 = v15
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v80 + int32(1)
			v94 = v79
			v95 = v80
			v99 = v94 + v95
			v100 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1, 1))) = uint8(v100)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v2)
			return
		} else {
			if v18 == int32(2147483640) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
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
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if base.Ui32(int32(1073741810)) < base.Ui32(v20) {
					v50 = v20
					v51 = v25
					v52 = v18
					v53 = int32(2147483639)
				} else {
					if v20 != 0 {
						v30 = int32(1)
						if base.Ui32(v20) < base.Ui32(int32(6)) {
							v38 = int32(11)
						} else {
							v38 = v20<<(uint(v30)%32) | int32(7) + v30
						}
						v40 = v38
					} else {
						v40 = int32(11)
					}
					v42 = v20
					v43 = v25
					v46 = v40
					v50 = v42
					v51 = v43
					v52 = v42 + int32(1)
					v53 = v46
				}
				v54 = F__Znwm(m, v53)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return
				} else {
					if v50 == int32(0) {
					} else {
						if v50 == int32(0) {
						} else {
							base.MemoryCopy(m, v54, v51, v50)
						}
					}
					if v52 != int32(11) {
						if v51 == int32(0) {
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v66 == int32(0) {
							} else {
								v70 = F_malloc_usable_size(m, v51)
								mBase = m.M
								v73 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v70))
							}
						}
						F_dlfree(m, v51)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v54
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53 | int32(-2147483648)
					v79 = v54
					v80 = v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v80 + int32(1)
					v94 = v79
					v95 = v80
					v99 = v94 + v95
					v100 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1, 1))) = uint8(v100)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v2)
					return
				}
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEaSEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v2 = l1
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v4 < int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = v9
	} else {
		v10 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v10)
		v12 = l0
	}
	v13 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))) = uint8(v13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v2)
	return l0
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_no_aliasILb0EEERS5_PKwm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = v6 & int32(2147483647)
	if base.Ui32(l2) < base.Ui32(v8) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if l2 == int32(0) {
		} else {
			v15 = l2 << (uint(int32(2)) % 32)
			if v15 == int32(0) {
			} else {
				base.MemoryCopy(m, v11, l1, v15)
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+l2<<(uint(int32(2))%32))), 0, 4))) = int32(0)
		return l0
	} else {
		v26 = int32(1)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m, l0, v8-v26, l2-v8+v26, v31, int32(0), v31, l2, l1)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7replaceEmmPKwm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v82 int32
	_ = v82
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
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
		if base.Ui32(l4) <= base.Ui32(v23+(v26-v15)) {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v12 < int32(0) {
				v33 = v30
			} else {
				v33 = l0
			}
			if l4 == v26 {
				v111 = l1
				v112 = l4
				v113 = l3
				v115 = l4
				if v112 == int32(0) {
				} else {
					v121 = v112 << (uint(int32(2)) % 32)
					if v121 == int32(0) {
					} else {
						base.MemoryCopy(m, v33+v111<<(uint(int32(2))%32), v113, v121)
					}
				}
				v130 = v112 - v115 + v15
				v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if int32(0) <= v131 {
					v145 = v130 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v145)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v130
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v130<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return l0
			} else {
				if base.Ui32(v24) <= base.Ui32(l2) {
					v111 = l1
					v112 = l4
					v113 = l3
					v115 = v26
					if v112 == int32(0) {
					} else {
						v121 = v112 << (uint(int32(2)) % 32)
						if v121 == int32(0) {
						} else {
							base.MemoryCopy(m, v33+v111<<(uint(int32(2))%32), v113, v121)
						}
					}
					v130 = v112 - v115 + v15
					v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					if int32(0) <= v131 {
						v145 = v130 & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v145)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v130
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v130<<(uint(int32(2))%32))), 0, 4))) = int32(0)
					return l0
				} else {
					v36 = v24 - v26
					v39 = v33 + l1<<(uint(int32(2))%32)
					if base.Ui32(l4) < base.Ui32(v26) {
						if l4 == int32(0) {
						} else {
							v44 = l4 << (uint(int32(2)) % 32)
							if v44 == int32(0) {
							} else {
								base.MemoryCopy(m, v39, l3, v44)
							}
						}
						v50 = v36 << (uint(int32(2)) % 32)
						if v50 != 0 {
							v51 = int32(2)
							base.MemoryCopy(m, v39+l4<<(uint(v51)%32), v39+v26<<(uint(v51)%32), v50)
						} else {
						}
						v59 = l4 - v26 + v15
						v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						if int32(0) <= v60 {
							v136 = v59 & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v136)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v59
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v59<<(uint(int32(2))%32))), 0, 4))) = int32(0)
						return l0
					} else {
						if base.Ui32(v33+v15<<(uint(int32(2))%32)) <= base.Ui32(l3) {
							v93 = l1
							v94 = l4
							v95 = l3
							v96 = v26
						} else {
							if base.Ui32(l3) < base.Ui32(v39+int32(4)) {
								v93 = l1
								v94 = l4
								v95 = l3
								v96 = v26
							} else {
								if base.Ui32(v39+v26<<(uint(int32(2))%32)) <= base.Ui32(l3) {
									v93 = l1
									v94 = l4
									v95 = l3 + (l4-v26)<<(uint(int32(2))%32)
									v96 = v26
								} else {
									if l2 == int32(0) {
									} else {
										v82 = v26 << (uint(int32(2)) % 32)
										if v82 == int32(0) {
										} else {
											base.MemoryCopy(m, v39, l3, v82)
										}
									}
									v93 = l1 + v26
									v94 = l4 - v26
									v95 = l3 + l4<<(uint(int32(2))%32)
									v96 = int32(0)
								}
							}
						}
						v98 = v36 << (uint(int32(2)) % 32)
						if v98 == int32(0) {
							v111 = v93
							v112 = v94
							v113 = v95
							v115 = v96
						} else {
							v101 = int32(2)
							v103 = v33 + v93<<(uint(v101)%32)
							base.MemoryCopy(m, v103+v94<<(uint(v101)%32), v103+v96<<(uint(v101)%32), v98)
							v111 = v93
							v112 = v94
							v113 = v95
							v115 = v96
						}
						if v112 == int32(0) {
						} else {
							v121 = v112 << (uint(int32(2)) % 32)
							if v121 == int32(0) {
							} else {
								base.MemoryCopy(m, v33+v111<<(uint(int32(2))%32), v113, v121)
							}
						}
						v130 = v112 - v115 + v15
						v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						if int32(0) <= v131 {
							v145 = v130 & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v145)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v130
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v130<<(uint(int32(2))%32))), 0, 4))) = int32(0)
						return l0
					}
				}
			}
		} else {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m, l0, v23, l4+v15-(v26+v23), v15, l1, v26, l4, l3)
			mBase = m.M
			v159 = m.ExcPending
			if v159 != 0 {
				return int32(0)
			} else {
				return l0
			}
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v162 = m.ExcPending
		if v162 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9push_backEw(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	v5 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if int32(0) <= v5 {
		v8 = int32(1)
		if v5 == v8 {
			v24 = v8
			v26 = int32(0)
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, l0, v24, int32(1), v24, v24, v26, v26)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				v30 = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v30 + int32(1)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v36 = v35
				v37 = v30
				v41 = v36 + v37<<(uint(int32(2))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = l1
				return
			}
		} else {
			v14 = (v5 + int32(1)) & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v14)
			v36 = l0
			v37 = v5
			v41 = v36 + v37<<(uint(int32(2))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = l1
			return
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v21 = v17&int32(2147483647) - int32(1)
		if v16 != v21 {
			v30 = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v30 + int32(1)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v36 = v35
			v37 = v30
			v41 = v36 + v37<<(uint(int32(2))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = l1
			return
		} else {
			v24 = v21
			v26 = int32(0)
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, l0, v24, int32(1), v24, v24, v26, v26)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				v30 = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v30 + int32(1)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v36 = v35
				v37 = v30
				v41 = v36 + v37<<(uint(int32(2))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = l1
				return
			}
		}
	}
}
