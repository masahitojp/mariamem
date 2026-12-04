package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxa_allocate_exception(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	v4 = m.G0
	v8 = (l0 + int32(95)) & int32(-16)
	v9 = F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm(m, v8)
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			if v8 != 0 {
				base.MemoryFill(m, v9, int32(0), v8)
			} else {
			}
			return v9 + int32(80)
		} else {
			F__ZSt9terminatev(m)
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F___cxa_atexit(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	F___lock(m, int32(18998144))
	mBase = m.M
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998148, 0, 4)))
	if v7 == int32(0) {
		v11 = int32(18998156)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998148, 0, 4))) = v11
		v14 = v11
	} else {
		v14 = v7
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998152, 0, 4)))
	if v16 == int32(32) {
		v21 = F_calloc(m, int32(260), int32(1))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			if v21 == int32(0) {
			} else {
				v25 = int32(18998148)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998148, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998148, 0, 4))) = v21
				v31 = v21
				v32 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998152, 0, 4))) = v32 + int32(1)
				v39 = v31 + v32<<(uint(int32(2))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(132))), 0, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(4))), 0, 4))) = l0
			}
			v49 = int32(18998144)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998144, 0, 4)))
			if int32(0) <= v51 {
			} else {
				for {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998144, 0, 4)))
					v60 = base.AtomicRmwCmpxchg32(m, v49, int32(0), v56, v56+int32(2147483647))
					if v56 != v60 {
						continue
					} else {
						break
					}
					break
				}
				if v56 == int32(-2147483647) {
				} else {
					F___wasilibc_futex_wake_wasix(m, v49, int32(1))
					mBase = m.M
				}
			}
			return
		}
	} else {
		v31 = v14
		v32 = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998152, 0, 4))) = v32 + int32(1)
		v39 = v31 + v32<<(uint(int32(2))%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(132))), 0, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(4))), 0, 4))) = l0
		v49 = int32(18998144)
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998144, 0, 4)))
		if int32(0) <= v51 {
		} else {
			for {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998144, 0, 4)))
				v60 = base.AtomicRmwCmpxchg32(m, v49, int32(0), v56, v56+int32(2147483647))
				if v56 != v60 {
					continue
				} else {
					break
				}
				break
			}
			if v56 == int32(-2147483647) {
			} else {
				F___wasilibc_futex_wake_wasix(m, v49, int32(1))
				mBase = m.M
			}
		}
		return
	}
}
func F___cxa_guard_release(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v8 = int32(1)
	base.AtomicStore32_8(m, l0, v2, v8)
	v12 = F___pthread_mutex_lock(m, int32(18890900))
	mBase = m.M
	if v12 == v2 {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
		v16 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v16)
		v19 = F___pthread_mutex_unlock(m, int32(18890900))
		mBase = m.M
		if v19 == int32(0) {
			if v15&int32(4) != 0 {
				v37 = int32(18890924)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890924, 0, 4)))
				if v39 == int32(0) {
					v43 = F___private_cond_signal(m, v37, int32(-1))
					mBase = m.M
					v62 = v43
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890924, 12, 4)))
					if v44 != 0 {
						v46 = int32(18890932)
						for {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890932, 0, 4)))
							v53 = base.AtomicRmwCmpxchg32(m, v46, int32(0), v49, v49+int32(1))
							if v49 != v53 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v46, int32(2147483647))
						mBase = m.M
					} else {
					}
					v62 = int32(0)
				}
				if v62 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(8626035)
					F___abort_message(m, int32(8441033), v6)
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v6 + int32(48)
					return
				}
			} else {
				m.G0 = v6 + int32(48)
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(8626035)
			F___abort_message(m, int32(8419289), v6+int32(16))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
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
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(8626035)
		F___abort_message(m, int32(8419316), v6+int32(32))
		mBase = m.M
		v72 = m.ExcPending
		if v72 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F___cxa_increment_exception_refcount(m *base.Module, l0 int32) {
	var v6 int32
	_ = v6
	if l0 != 0 {
		v6 = base.AtomicRmwAdd32(m, l0-int32(36), int32(0), int32(1))
	} else {
	}
	return
}
func F___cxa_thread_atexit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	v5 = m.G0
	goto L2
L1:
	;
	v111 = F___wrap_malloc(m, int32(12))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L34
	} else {
		goto L39
	}
L2:
	;
	v8 = base.AtomicLoad32_8u(m, int32(27745960), int32(0))
	if v8&int32(1) != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L37
L4:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L34
	} else {
		goto L35
	}
L5:
	;
	v73 = m.G1
	v75 = v73 + int32(384)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	if v76 != 0 {
		goto L1
	} else {
		goto L29
	}
L6:
	;
	v12 = F___cxa_guard_acquire(m, int32(27745960))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if v12 == int32(0) {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v21 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(4))), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4)))
	if v25 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v60 != 0 {
		goto L23
	} else {
		goto L24
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4))) = int32(18890992)
	goto L12
L11:
	;
	goto L12
L12:
	;
	F___pthread_rwlock_wrlock(m, int32(18891504))
	mBase = m.M
	goto L13
L13:
	;
	goto L15
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891536, 0, 4)))
	v37 = v35
	goto L17
L16:
	;
	F___pthread_rwlock_unlock(m, int32(18891504))
	mBase = m.M
	goto L9
L17:
	;
	v42 = v37 << (uint(int32(2)) % 32)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 18891552, 4)))
	if v43 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v60 = int32(6)
	goto L16
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745964, 0, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(18891552))), 0, 4))) = int32(12553)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891536, 0, 4))) = v37
	v60 = int32(0)
	goto L16
L20:
	;
	goto L21
L21:
	;
	v56 = (v37 + int32(1)) & int32(127)
	if v56 != v35 {
		v37 = v56
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	F___abort_message(m, int32(8894363), int32(0))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	F___cxa_atexit(m, int32(12552))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L27
	}
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	F___cxa_guard_release(m, int32(27745960))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L28
	}
L28:
	;
	goto L5
L29:
	;
	v77 = int32(27745964)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745964, 0, 4)))
	v81 = m.G1
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(4))), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 68, 4)))
	v88 = v85 + v78<<(uint(int32(2))%32)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v77 != v89 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L3
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v77
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 38, 1))))
	v94 = v92 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 38, 1))) = uint8(v94)
	goto L33
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	return int32(0)
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	goto L38
L38:
	;
	v107 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v107)
	goto L1
L39:
	;
	if v111 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	return int32(-1)
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = l0
	v119 = m.G1
	v121 = v119 + int32(388)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = v122
	return int32(0)
}
func F___cxa_uncaught_exception(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	v3 = m.G1
	v5 = v3 + int32(348)
	if v5 == int32(0) {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
		return base.B2i32(v13 != int32(0))
	}
}
