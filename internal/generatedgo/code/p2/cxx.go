package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxx_global_array_dtor_13(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	v4 = m.G0
	v5 = m.G1
	v7 = v5 + int32(388)
	goto L1
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v11 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v11 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v12
	goto L7
L5:
	;
	goto L6
L6:
	;
	v24 = m.G1
	v27 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(384))), 0, 1))) = uint8(v27)
	return
L7:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	m.T0[v15].(func(*base.Module, int32))(m, v14)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L3
L11:
	;
	return
L12:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L13:
	;
	goto L1
L14:
	;
	F_dlfree(m, v11)
	mBase = m.M
	goto L13
L15:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v32 == int32(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v36 = F_malloc_usable_size(m, v11)
	mBase = m.M
	v39 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v36))
	goto L14
}
func F___cxx_global_array_dtor_2(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18554275, 0, 1))))
	if v3 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18554272, 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18554264, 0, 4)))
		if v9 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, v9)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, v9)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e1(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	v2 = m.G0
	v4 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5flushEv(m, int32(27585804))
	v5 = m.ExcPending
	if v5 != 0 {
		m.ExcPending = 0
		m.G0 = v2
		F__ZSt9terminatev(m)
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v7 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5flushEv(m, int32(27586156))
		v8 = m.ExcPending
		if v8 != 0 {
			m.ExcPending = 0
			m.G0 = v2
			F__ZSt9terminatev(m)
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v10 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv(m, int32(27585892))
			v11 = m.ExcPending
			if v11 != 0 {
				m.ExcPending = 0
				m.G0 = v2
				F__ZSt9terminatev(m)
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v13 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv(m, int32(27586244))
				v14 = m.ExcPending
				if v14 != 0 {
					m.ExcPending = 0
					m.G0 = v2
					F__ZSt9terminatev(m)
					v20 = m.ExcPending
					if v20 != 0 {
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
		}
	}
}
func F___cxx_global_array_dtor_x2e15_3(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567936, 0, 4))) = int32(16856024)
	v6 = F__ZNSt3__218condition_variableD2Ev(m, int32(27567976))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v9 = F__ZNSt3__25mutexD2Ev(m, int32(27567952))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	}
}
func F___cxx_global_array_dtor_x2e31_4(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585112, 0, 4)))
	if v4 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585116, 0, 4))) = v4
		if v4 == int32(0) {
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v10 == int32(0) {
			} else {
				v14 = F_malloc_usable_size(m, v4)
				mBase = m.M
				v17 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v14))
			}
		}
		F_dlfree(m, v4)
		mBase = m.M
	} else {
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585040, 0, 4)))
	if v20 != 0 {
		v21 = v20
		for {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			if v21 == int32(0) {
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v27 == int32(0) {
				} else {
					v31 = F_malloc_usable_size(m, v21)
					mBase = m.M
					v34 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v31))
				}
			}
			F_dlfree(m, v21)
			mBase = m.M
			if v23 != 0 {
				v21 = v23
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v38 = int32(27585032)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4))) = int32(0)
	if v39 != 0 {
		if v39 == int32(0) {
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v46 == int32(0) {
			} else {
				v50 = F_malloc_usable_size(m, v39)
				mBase = m.M
				v53 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v50))
			}
		}
		F_dlfree(m, v39)
		mBase = m.M
	} else {
	}
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585008, 0, 4)))
	if v56 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585012, 0, 4))) = v56
		if v56 == int32(0) {
		} else {
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v62 == int32(0) {
			} else {
				v66 = F_malloc_usable_size(m, v56)
				mBase = m.M
				v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
			}
		}
		F_dlfree(m, v56)
		mBase = m.M
	} else {
	}
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584880, 0, 4)))
	if v72 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584884, 0, 4))) = v72
		if v72 == int32(0) {
		} else {
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v78 == int32(0) {
			} else {
				v82 = F_malloc_usable_size(m, v72)
				mBase = m.M
				v85 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v82))
			}
		}
		F_dlfree(m, v72)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e34_3(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	F__ZN21rpl_binlog_state_baseD2Ev(m, int32(27612324))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e36_2(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = F__ZNSt3__26threadD2Ev(m, int32(27612392))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e40_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462739, 0, 1))))
	if v3 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462736, 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462728, 0, 4)))
		if v9 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, v9)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, v9)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e42_2(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498892, 0, 4))) = int32(16842808)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498944, 0, 1))))
	if v6 == int32(1) {
		v9 = m.G0
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498944, 0, 1))) = uint8(v11)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498928, 0, 4)))
		F_my_free(m, v14)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e44(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743352, 0, 4))) = int32(16856024)
	v6 = F__ZNSt3__218condition_variableD2Ev(m, int32(27743392))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v9 = F__ZNSt3__25mutexD2Ev(m, int32(27743368))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	}
}
func F___cxx_global_array_dtor_x2e55_2(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = F__ZNSt3__25mutexD2Ev(m, int32(27743696))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e74(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400628, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400624, 0, 4)))
	if v6 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v4
	} else {
	}
	if v4 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400624, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v9
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e82(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27471392, 0, 1))))
	if v3 == int32(1) {
		v6 = m.G0
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27471392, 0, 1))) = uint8(v8)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471376, 0, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e85_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	v3 = int32(288)
	for {
		v6 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(27463119))), 0, 1))))
		if v6 < int32(0) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(27463116))), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(27463108))), 0, 4)))
			if v14 == int32(0) {
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v18 == int32(0) {
				} else {
					v22 = F_malloc_usable_size(m, v14)
					mBase = m.M
					v25 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v22))
				}
			}
			F_dlfree(m, v14)
			mBase = m.M
		} else {
		}
		v28 = v3 - int32(12)
		if v28 != 0 {
			v3 = v28
			continue
		} else {
			break
		}
		break
	}
	return
}
