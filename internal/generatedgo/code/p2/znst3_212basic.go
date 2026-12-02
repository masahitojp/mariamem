package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmmc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int64
	_ = v93
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v13 < int32(0) {
		v16 = v12
	} else {
		v16 = v13
	}
	if base.Ui32(l1) <= base.Ui32(v16) {
		if l2 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v25 = base.B2i32(v13 < int32(0))
			if v13 < int32(0) {
				v26 = v18&int32(2147483647) - int32(1)
			} else {
				v26 = int32(10)
			}
			if base.Ui32(l2) <= base.Ui32(v26-v16) {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v13 < int32(0) {
					v30 = v29
				} else {
					v30 = l0
				}
				if l1 == v16 {
					v100 = v30
				} else {
					v32 = v16 - l1
					if v32 == int32(0) {
						v100 = v30
					} else {
						v35 = l1 + v30
						base.MemoryCopy(m, v35+l2, v35, v32)
						v100 = v30
					}
				}
				if l2 != 0 {
					base.MemoryFill(m, l1+v100, l3, l2)
				} else {
				}
				v108 = l2 + v16
				v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v109 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v108
				} else {
					v114 = v108 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v114)
				}
				v117 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v100)), 0, 1))) = uint8(v117)
				return l0
			} else {
				v38 = int32(2147483639)
				v39 = l2 + v16
				if base.Ui32(v38-v26) < base.Ui32(v39-v26) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v130 = m.ExcPending
					if v130 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v13 < int32(0) {
						v47 = v44
					} else {
						v47 = l0
					}
					if base.Ui32(v26) <= base.Ui32(int32(1073741810)) {
						v52 = v26 << (uint(int32(1)) % 32)
						if base.Ui32(v52) < base.Ui32(v39) {
							v54 = v39
						} else {
							v54 = v52
						}
						if base.Ui32(v54) < base.Ui32(int32(11)) {
							v61 = int32(11)
						} else {
							v61 = v54 | int32(7) + int32(1)
						}
						v62 = v61
					} else {
						v62 = v38
					}
					v63 = F__Znwm(m, v62)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						if l1 == int32(0) {
						} else {
							if l1 == int32(0) {
							} else {
								base.MemoryCopy(m, v63, v47, l1)
							}
						}
						if l1 == v16 {
						} else {
							v73 = v16 - l1
							if v73 == int32(0) {
							} else {
								base.MemoryCopy(m, l1+v63+l2, l1+v47, v73)
							}
						}
						if v26 != int32(10) {
							if v47 == int32(0) {
							} else {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v86 == int32(0) {
								} else {
									v90 = F_malloc_usable_size(m, v47)
									mBase = m.M
									v93 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v90))
								}
							}
							F_dlfree(m, v47)
							mBase = m.M
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v63
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v62 | int32(-2147483648)
						v100 = v63
						if l2 != 0 {
							base.MemoryFill(m, l1+v100, l3, l2)
						} else {
						}
						v108 = l2 + v16
						v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						if v109 < int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v108
						} else {
							v114 = v108 & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v114)
						}
						v117 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v100)), 0, 1))) = uint8(v117)
						return l0
					}
				}
			}
		} else {
			return l0
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v128 = m.ExcPending
		if v128 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	v3 = l2
	if base.Ui32(v3) < base.Ui32(int32(2147483640)) {
		if base.Ui32(int32(11)) <= base.Ui32(v3) {
			v11 = v3 | int32(7)
			v14 = F__Znwm(m, v11+int32(1))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v11 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v3
				v26 = v14
				if v3 == int32(0) {
					v31 = v26
				} else {
					base.MemoryCopy(m, v26, l1, v3)
					v31 = v26
				}
				v34 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v31)), 0, 1))) = uint8(v34)
				return l0
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v3)
			if v3 == int32(0) {
				v31 = l0
			} else {
				v26 = l0
				if v3 == int32(0) {
					v31 = v26
				} else {
					base.MemoryCopy(m, v26, l1, v3)
					v31 = v26
				}
			}
			v34 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v31)), 0, 1))) = uint8(v34)
			return l0
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2ERKS5_mmRKS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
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
		if base.Ui32(int32(2147483640)) <= base.Ui32(v17) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if base.Ui32(int32(11)) <= base.Ui32(v17) {
				v24 = v17 | int32(7)
				v27 = F__Znwm(m, v24+int32(1))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v24 - int32(2147483647)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v17
					v39 = v27
					if v17 == int32(0) {
						v46 = v39
					} else {
						if v10 < int32(0) {
							v43 = v20
						} else {
							v43 = l1
						}
						base.MemoryCopy(m, v39, v43+l2, v17)
						v46 = v39
					}
					v49 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v46)), 0, 1))) = uint8(v49)
					return l0
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v17)
				if v17 == int32(0) {
					v46 = l0
				} else {
					v39 = l0
					if v17 == int32(0) {
						v46 = v39
					} else {
						if v10 < int32(0) {
							v43 = v20
						} else {
							v43 = l1
						}
						base.MemoryCopy(m, v39, v43+l2, v17)
						v46 = v39
					}
				}
				v49 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v46)), 0, 1))) = uint8(v49)
				return l0
			}
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE5eraseB8ne200100ENS_11__wrap_iterIPKwEE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v8 = base.B2i32(v6 < int32(0))
	if v6 < int32(0) {
		v9 = v5
	} else {
		v9 = l0
	}
	v12 = (l1 - v9) >> (uint(int32(2)) % 32)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 < int32(0) {
		v14 = v13
	} else {
		v14 = v6
	}
	if base.Ui32(v14) < base.Ui32(v12) {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v18 = int32(1)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		v27 = base.B2i32(v25 < int32(0))
		if v25 < int32(0) {
			v28 = v24
		} else {
			v28 = v25
		}
		v29 = v28 - v12
		if base.Ui32(v29) < base.Ui32(v18) {
			v31 = v29
		} else {
			v31 = v18
		}
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v25 < int32(0) {
			v33 = v32
		} else {
			v33 = l0
		}
		if base.Ui32(v18) < base.Ui32(v29) {
			v37 = (v29 - v31) << (uint(int32(2)) % 32)
			if v37 != 0 {
				v38 = int32(2)
				v40 = v33 + v12<<(uint(v38)%32)
				base.MemoryCopy(m, v40, v40+v31<<(uint(v38)%32), v37)
			} else {
			}
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v48 = v46
		} else {
			v48 = v25
		}
		v49 = v28 - v31
		if base.I32_extend8_s(v48) < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v49
		} else {
			v55 = v49 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v55)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v49<<(uint(int32(2))%32))), 0, 4))) = int32(0)
		return
	}
}
