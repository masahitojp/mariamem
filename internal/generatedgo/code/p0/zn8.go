package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8Datafile8shutdownEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v46 int32
	_ = v46
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v3 != int32(-1) {
		v6 = F__Z18os_file_close_funci(m, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			if v6 == int32(0) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8465871), int32(8705155), int32(156))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(-1)
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v12 != 0 {
					if v12 == int32(0) {
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v16 == int32(0) {
						} else {
							v20 = F_malloc_usable_size(m, v12)
							mBase = m.M
							v23 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v20))
						}
					}
					F_dlfree(m, v12)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
				} else {
				}
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				if v27 == int32(0) {
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v31 == int32(0) {
					} else {
						v35 = F_malloc_usable_size(m, v27)
						mBase = m.M
						v38 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v35))
					}
				}
				F_dlfree(m, v27)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
				return
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v12 != 0 {
			if v12 == int32(0) {
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v16 == int32(0) {
				} else {
					v20 = F_malloc_usable_size(m, v12)
					mBase = m.M
					v23 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v20))
				}
			}
			F_dlfree(m, v12)
			mBase = m.M
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
		} else {
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v27 == int32(0) {
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v31 == int32(0) {
			} else {
				v35 = F_malloc_usable_size(m, v27)
				mBase = m.M
				v38 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v35))
			}
		}
		F_dlfree(m, v27)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
		return
	}
}
func F__ZN8DatafileD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16858644)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v7 != int32(-1) {
		v10 = F__Z18os_file_close_funci(m, v7)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v4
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
			if v10 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(-1)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v25 != 0 {
					if v25 == int32(0) {
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v29 == int32(0) {
						} else {
							v33 = F_malloc_usable_size(m, v25)
							mBase = m.M
							v36 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v33))
						}
					}
					F_dlfree(m, v25)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
				} else {
				}
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				if v40 == int32(0) {
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v44 == int32(0) {
					} else {
						v48 = F_malloc_usable_size(m, v40)
						mBase = m.M
						v51 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v48))
					}
				}
				F_dlfree(m, v40)
				mBase = m.M
				if l0 == int32(0) {
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v56 == int32(0) {
					} else {
						v60 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v63 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v60))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				return
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8465871), int32(8705155), int32(156))
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					m.ExcPending = 0
					m.G0 = v4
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
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v25 != 0 {
			if v25 == int32(0) {
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v29 == int32(0) {
				} else {
					v33 = F_malloc_usable_size(m, v25)
					mBase = m.M
					v36 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v33))
				}
			}
			F_dlfree(m, v25)
			mBase = m.M
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
		} else {
		}
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v40 == int32(0) {
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v44 == int32(0) {
			} else {
				v48 = F_malloc_usable_size(m, v40)
				mBase = m.M
				v51 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v48))
			}
		}
		F_dlfree(m, v40)
		mBase = m.M
		if l0 == int32(0) {
		} else {
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v56 == int32(0) {
			} else {
				v60 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v63 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v60))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZN8DatetimeC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int64
	_ = v15
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v89, v89__h uint64
	_, _ = v89, v89__h
	v9 = m.G0
	v11 = v9 - int32(80)
	m.G0 = v11
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	if v15&int64(17179869184) == int64(0) {
		v20 = int32(32)
	} else {
		v20 = int32(64)
	}
	v25 = base.I32_wrap_i64(v15) & int32(58720256)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
		v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v28)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v34 == int32(11) {
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1888, 1))))
				if v39&int32(4) == int32(0) {
					v45 = int32(16951912)
				} else {
					v45 = int32(16951908)
				}
			} else {
				v45 = int32(16951908)
			}
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 332, 4)))
			v51 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, v11+int32(8), v25|(v20|v46))
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				if v51 != 0 {
					v79 = int32(-2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v79
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v82
					v85, v85__h, v89, v89__h = base.Simd_p_fx202(m, v11, l0)
					m.G0 = v11 + int32(80)
					return l0
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
					if v54 != int32(2) {
						v76 = v54
						if v76 != 0 {
						} else {
							v79 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v79
						}
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v82
						v85, v85__h, v89, v89__h = base.Simd_p_fx202(m, v11, l0)
						m.G0 = v11 + int32(80)
						return l0
					} else {
						v61 = F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m, l1, v11+int32(8), v11+int32(44), v25)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							if v61 != 0 {
								v63 = int32(-2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v63
								v76 = v63
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v66
								base.Simd_p_fx128(m, v11)
								v76 = v66
							}
							if v76 != 0 {
							} else {
								v79 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v79
							}
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v82
							v85, v85__h, v89, v89__h = base.Simd_p_fx202(m, v11, l0)
							m.G0 = v11 + int32(80)
							return l0
						}
					}
				}
			}
		}
	}
}
func F__ZN8POSITIONC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v30 int32
	_ = v30
	v2, v2__h = 0x0, 0x0
	v3 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v3
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v3
	base.Simd_p_v128_store(m, l0, int32(16), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(40), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(120), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(136), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(272), v2, v2__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 2))) = uint16(v5)
	v30 = int32(61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v30
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v30
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = v3
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 2))) = uint16(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = int32(16945680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = int32(16945936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = int32(16945868)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(16945792)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v5
	return l0
}
