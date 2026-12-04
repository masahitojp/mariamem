package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = F_strlen(m, l1)
	v4 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m, l0, l1, v3)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v4 = F_strlen(m, l2)
	v5 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKcm(m, l0, l1, l2, v4)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m *base.Module) {
	var v3 int32
	_ = v3
	F__ZNSt3__220__throw_length_errorB8ne200100EPKc(m, int32(8602536))
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int64
	_ = v91
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	if base.Ui32(l2) <= base.Ui32(int32(1073741814)-l1) {
		v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if base.Ui32(l1) <= base.Ui32(int32(536870898)) {
			v20 = l1 + l2
			v22 = l1 << (uint(int32(1)) % 32)
			if base.Ui32(v22) < base.Ui32(v20) {
				v24 = v20
			} else {
				v24 = v22
			}
			v25 = int32(1)
			v28 = v24 | v25 + v25
			if base.Ui32(int32(1073741824)) <= base.Ui32(v28) {
				F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
				mBase = m.M
				v108 = m.ExcPending
				if v108 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v32 = v28
				if v15 < int32(0) {
					v35 = v16
				} else {
					v35 = l0
				}
				v38 = F__Znwm(m, v32<<(uint(int32(2))%32))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					if l4 == int32(0) {
					} else {
						v43 = l4 << (uint(int32(2)) % 32)
						if v43 == int32(0) {
						} else {
							base.MemoryCopy(m, v38, v35, v43)
						}
					}
					if l6 == int32(0) {
					} else {
						v51 = l6 << (uint(int32(2)) % 32)
						if v51 == int32(0) {
						} else {
							base.MemoryCopy(m, v38+l4<<(uint(int32(2))%32), l7, v51)
						}
					}
					v59 = l4 + l5
					v60 = l3 - v59
					if l3 == v59 {
					} else {
						v63 = v60 << (uint(int32(2)) % 32)
						if v63 == int32(0) {
						} else {
							v66 = int32(2)
							v67 = l4 << (uint(v66) % 32)
							base.MemoryCopy(m, v38+v67+l6<<(uint(v66)%32), v67+v35+l5<<(uint(v66)%32), v63)
						}
					}
					if l1 != int32(1) {
						if v35 == int32(0) {
						} else {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v84 == int32(0) {
							} else {
								v88 = F_malloc_usable_size(m, v35)
								mBase = m.M
								v91 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v88))
							}
						}
						F_dlfree(m, v35)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v32 | int32(-2147483648)
					v98 = l4 + l6 + v60
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v98
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v98<<(uint(int32(2))%32))), 0, 4))) = int32(0)
					return
				}
			}
		} else {
			v32 = int32(1073741815)
			if v15 < int32(0) {
				v35 = v16
			} else {
				v35 = l0
			}
			v38 = F__Znwm(m, v32<<(uint(int32(2))%32))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return
			} else {
				if l4 == int32(0) {
				} else {
					v43 = l4 << (uint(int32(2)) % 32)
					if v43 == int32(0) {
					} else {
						base.MemoryCopy(m, v38, v35, v43)
					}
				}
				if l6 == int32(0) {
				} else {
					v51 = l6 << (uint(int32(2)) % 32)
					if v51 == int32(0) {
					} else {
						base.MemoryCopy(m, v38+l4<<(uint(int32(2))%32), l7, v51)
					}
				}
				v59 = l4 + l5
				v60 = l3 - v59
				if l3 == v59 {
				} else {
					v63 = v60 << (uint(int32(2)) % 32)
					if v63 == int32(0) {
					} else {
						v66 = int32(2)
						v67 = l4 << (uint(v66) % 32)
						base.MemoryCopy(m, v38+v67+l6<<(uint(v66)%32), v67+v35+l5<<(uint(v66)%32), v63)
					}
				}
				if l1 != int32(1) {
					if v35 == int32(0) {
					} else {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v84 == int32(0) {
						} else {
							v88 = F_malloc_usable_size(m, v35)
							mBase = m.M
							v91 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v88))
						}
					}
					F_dlfree(m, v35)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v32 | int32(-2147483648)
				v98 = l4 + l6 + v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v98
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v98<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v106 = m.ExcPending
		if v106 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v3 = l2
	if base.Ui32(v3) <= base.Ui32(int32(1)) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v3)
		v24 = l0
		v30 = v3<<(uint(int32(2))%32) + int32(4)
		if v30 != 0 {
			base.MemoryCopy(m, v24, l1, v30)
		} else {
		}
		return
	} else {
		if base.Ui32(int32(1073741816)) <= base.Ui32(v3) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v12 = v3 | int32(1)
			v17 = F__Znwm(m, v12<<(uint(int32(2))%32)+int32(4))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v3
				v24 = v17
				v30 = v3<<(uint(int32(2))%32) + int32(4)
				if v30 != 0 {
					base.MemoryCopy(m, v24, l1, v30)
				} else {
				}
				return
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertENS_11__wrap_iterIPKwEEw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v11 = base.B2i32(v9 < int32(0))
	if v9 < int32(0) {
		v12 = v8
	} else {
		v12 = l0
	}
	v13 = l1 - v12
	v15 = v13 >> (uint(int32(2)) % 32)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = int32(1)
	if v9 < int32(0) {
		v22 = v16&int32(2147483647) - v19
	} else {
		v22 = v19
	}
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v9 < int32(0) {
		v24 = v23
	} else {
		v24 = v9
	}
	if v22 == v24 {
		v26 = int32(1)
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, l0, v24, v26, v24, v15, int32(0), v26)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v24 + int32(1)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v47 = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v47)), 0, 4))) = l2
			v53 = v24 + int32(1)
			v57 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v53<<(uint(int32(2))%32))), 0, 4))) = v57
			v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v59 < v57 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v53
			} else {
				v64 = v53 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v64)
			}
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v59 < int32(0) {
				v69 = v66
			} else {
				v69 = l0
			}
			return v69 + v13
		}
	} else {
		if v24 == v15 {
			v47 = v12
		} else {
			v40 = (v24 - v15) << (uint(int32(2)) % 32)
			if v40 == int32(0) {
				v47 = v12
			} else {
				v43 = v13 + v12
				base.MemoryCopy(m, v43+int32(4), v43, v40)
				v47 = v12
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v47)), 0, 4))) = l2
		v53 = v24 + int32(1)
		v57 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v53<<(uint(int32(2))%32))), 0, 4))) = v57
		v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		if v59 < v57 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v53
		} else {
			v64 = v53 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v64)
		}
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v59 < int32(0) {
			v69 = v66
		} else {
			v69 = l0
		}
		return v69 + v13
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmPKwm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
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
		v18 = int32(1)
		if v10 < int32(0) {
			v21 = v15&int32(2147483647) - v18
		} else {
			v21 = v18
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
					v31 = int32(2)
					v33 = v29 + l1<<(uint(v31)%32)
					v36 = (v13 - l1) << (uint(v31) % 32)
					if v36 != 0 {
						base.MemoryCopy(m, v33+l3<<(uint(int32(2))%32), v33, v36)
					} else {
					}
					if base.Ui32(l2) < base.Ui32(v29+v13<<(uint(int32(2))%32)) {
						v46 = l3
					} else {
						v46 = int32(0)
					}
					if base.Ui32(v33) <= base.Ui32(l2) {
						v49 = v46
					} else {
						v49 = int32(0)
					}
					v53 = l2 + v49<<(uint(int32(2))%32)
				} else {
					v53 = l2
				}
				v57 = l3 << (uint(int32(2)) % 32)
				if v57 != 0 {
					base.MemoryCopy(m, v29+l1<<(uint(int32(2))%32), v53, v57)
				} else {
				}
				v62 = l3 + v13
				v63 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v63 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v62
				} else {
					v68 = v62 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v68)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v62<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return l0
			}
		} else {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m, l0, v21, l3+v13-v21, v13, l1, int32(0), l3, l2)
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				return int32(0)
			} else {
				return l0
			}
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v85 = m.ExcPending
		if v85 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7replaceEmmPKw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v8 = int32(0)
	for {
		v12 = v8 + int32(4)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v8)), 0, 4)))
		if v13 != 0 {
			v8 = v12
			continue
		} else {
			break
		}
		break
	}
	v18 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7replaceEmmPKwm(m, l0, l1, l2, l3, (v12-int32(4))>>(uint(int32(2))%32))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		return v18
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7replaceEmmRKS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		if v10 < int32(0) {
			v22 = v21
		} else {
			v22 = l3
		}
		v24 = v13 - l4
		if base.Ui32(v24) < base.Ui32(l5) {
			v26 = v24
		} else {
			v26 = l5
		}
		v27 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7replaceEmmPKwm(m, l0, l1, l2, l4<<(uint(int32(2))%32)+v22, v26)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			return v27
		}
	}
}
