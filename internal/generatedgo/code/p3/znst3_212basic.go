package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE5eraseB8ne200100ENS_11__wrap_iterIPKcEE(m *base.Module, l0 int32, l1 int32) {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v8 = base.B2i32(v6 < int32(0))
	if v6 < int32(0) {
		v9 = v5
	} else {
		v9 = l0
	}
	v10 = l1 - v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 < int32(0) {
		v12 = v11
	} else {
		v12 = v6
	}
	if base.Ui32(v12) < base.Ui32(v10) {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v16 = int32(1)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		v25 = base.B2i32(v23 < int32(0))
		if v23 < int32(0) {
			v26 = v22
		} else {
			v26 = v23
		}
		v27 = v26 - v10
		if base.Ui32(v27) < base.Ui32(v16) {
			v29 = v27
		} else {
			v29 = v16
		}
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v23 < int32(0) {
			v31 = v30
		} else {
			v31 = l0
		}
		if base.Ui32(v16) < base.Ui32(v27) {
			v33 = v27 - v29
			if v33 != 0 {
				v34 = v10 + v31
				base.MemoryCopy(m, v34, v34+v29, v33)
			} else {
			}
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v40 = v38
		} else {
			v40 = v23
		}
		v41 = v26 - v29
		if base.I32_extend8_s(v40) < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v41
		} else {
			v47 = v41 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v47)
		}
		v50 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v31)), 0, 1))) = uint8(v50)
		return
	}
}
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6__initEmc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	v2 = l1
	if base.Ui32(v2) < base.Ui32(int32(2147483640)) {
		if base.Ui32(int32(11)) <= base.Ui32(v2) {
			v11 = v2 | int32(7)
			v14 = F__Znwm(m, v11+int32(1))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v11 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v2
				v24 = v14
				if v2 == int32(0) {
					v30 = v24
				} else {
					base.MemoryFill(m, v24, l2, v2)
					v30 = v24
				}
				v34 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v2)), 0, 1))) = uint8(v34)
				return
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v2)
			if v2 == int32(0) {
				v30 = l0
			} else {
				v24 = l0
				if v2 == int32(0) {
					v30 = v24
				} else {
					base.MemoryFill(m, v24, l2, v2)
					v30 = v24
				}
			}
			v34 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v2)), 0, 1))) = uint8(v34)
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
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v6 = int32(0)
	for {
		v10 = v6 + int32(4)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v6)), 0, 4)))
		if v11 != 0 {
			v6 = v10
			continue
		} else {
			break
		}
		break
	}
	v16 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, l0, l1, (v10-int32(4))>>(uint(int32(2))%32))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return v16
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_no_aliasILb1EEERS5_PKwm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	v3 = l2
	if base.Ui32(v3) <= base.Ui32(int32(1)) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v3)
		if v3 == int32(0) {
			v39 = l0
		} else {
			v13 = v3 << (uint(int32(2)) % 32)
			if v13 == int32(0) {
				v39 = l0
			} else {
				base.MemoryCopy(m, l0, l1, v13)
				v39 = l0
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v3<<(uint(int32(2))%32))), 0, 4))) = int32(0)
		return l0
	} else {
		if base.Ui32(v3-int32(1073741815)) <= base.Ui32(int32(-1073741815)) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v22 = v3 | int32(1)
			v27 = F__Znwm(m, v22<<(uint(int32(2))%32)+int32(4))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v32 = v3 << (uint(int32(2)) % 32)
				if v32 != 0 {
					base.MemoryCopy(m, v27, l1, v32)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v22 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v3
				v39 = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v3<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return l0
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6appendEPKw(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v66 int32
	_ = v66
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
	v23 = int32(0)
	for {
		v27 = v23 + int32(4)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v23)), 0, 4)))
		if v28 != 0 {
			v23 = v27
			continue
		} else {
			break
		}
		break
	}
	v32 = (v27 - int32(4)) >> (uint(int32(2)) % 32)
	if base.Ui32(v32) <= base.Ui32(v16-v18) {
		if v32 == int32(0) {
			return l0
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v13 < int32(0) {
				v39 = v36
			} else {
				v39 = l0
			}
			v41 = v32 << (uint(int32(2)) % 32)
			if v41 != 0 {
				base.MemoryCopy(m, v39+v18<<(uint(int32(2))%32), l1, v41)
			} else {
			}
			v46 = v32 + v18
			v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v47 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v46
			} else {
				v52 = v46 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v52)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v46<<(uint(int32(2))%32))), 0, 4))) = int32(0)
			return l0
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m, l0, v16, v32+v18-v16, v18, v18, int32(0), v32, l1)
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6appendERKS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v13 = base.B2i32(v11 < int32(0))
	if v11 < int32(0) {
		v14 = v10
	} else {
		v14 = v11
	}
	if base.Ui32(l2) <= base.Ui32(v14) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v11 < int32(0) {
			v19 = v18
		} else {
			v19 = l1
		}
		v20 = l2<<(uint(int32(2))%32) + v19
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v24 = int32(1)
		v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		v29 = base.B2i32(v27 < int32(0))
		if v27 < int32(0) {
			v30 = v21&int32(2147483647) - v24
		} else {
			v30 = v24
		}
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v27 < int32(0) {
			v32 = v31
		} else {
			v32 = v27
		}
		v34 = v14 - l2
		if base.Ui32(v34) < base.Ui32(l3) {
			v36 = v34
		} else {
			v36 = l3
		}
		if base.Ui32(v36) <= base.Ui32(v30-v32) {
			if v36 == int32(0) {
				return l0
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v27 < int32(0) {
					v43 = v40
				} else {
					v43 = l0
				}
				v45 = v36 << (uint(int32(2)) % 32)
				if v45 != 0 {
					base.MemoryCopy(m, v43+v32<<(uint(int32(2))%32), v20, v45)
				} else {
				}
				v50 = v36 + v32
				v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v51 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v50
				} else {
					v56 = v50 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v56)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v50<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return l0
			}
		} else {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m, l0, v30, v36+v32-v30, v32, v32, int32(0), v36, v20)
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
				return int32(0)
			} else {
				return l0
			}
		}
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v73 = m.ExcPending
		if v73 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEaSEw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l1
	return l0
}
