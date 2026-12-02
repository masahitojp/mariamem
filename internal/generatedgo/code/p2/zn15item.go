package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Item_cache_time11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int64
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v10 != 0 {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v19 != 0 {
			v119 = int32(0)
			m.G0 = v8 - int32(-64)
			return v119
		} else {
			v20 = m.G1
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458972, 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458952, 0, 4)))
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1884, 1))))
			if v31&int32(4) != 0 {
				v34 = int32(64)
			} else {
				v34 = int32(32)
			}
			v38 = base.I64_extend_i32_u(v25|v27|v34) | int64(4294967296)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v38
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v38
			F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), v23, v6+int32(-4), l0, v8)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return int32(0)
			} else {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
				if v47 == int32(2) {
					v51 = v6 + int32(-52)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
					v57 = int32(100)
					v63 = base.I64_extend_i32_u(v54 + (v55+v56*v57)*v57)
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 32, 4)))
					if int32(0) < v64 {
						v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4))))
						v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4))))
						v69 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))))
						v70 = int64(100)
						v79 = v67 + (v68+(v69+v63*v70)*v70)*v70
					} else {
						v79 = v63
					}
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
					v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 28, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
					v87 = F_longlong2decimal(m, v79, l1)
					mBase = m.M
					if v80 != 0 {
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v93 = base.I32_div_s(v89-int32(1), int32(9))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v93<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v80 * int32(1000)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v81&int32(255) != int32(0)))
					v119 = l1
				} else {
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v110 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v110
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v110)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
					v119 = v110
				}
				m.G0 = v8 - int32(-64)
				return v119
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 876, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 != 0 {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v19 != 0 {
					v119 = int32(0)
					m.G0 = v8 - int32(-64)
					return v119
				} else {
					v20 = m.G1
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458972, 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458952, 0, 4)))
					v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1884, 1))))
					if v31&int32(4) != 0 {
						v34 = int32(64)
					} else {
						v34 = int32(32)
					}
					v38 = base.I64_extend_i32_u(v25|v27|v34) | int64(4294967296)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8))) = v38
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v38
					F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v6+int32(-52), v23, v6+int32(-4), l0, v8)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
						if v47 == int32(2) {
							v51 = v6 + int32(-52)
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
							v57 = int32(100)
							v63 = base.I64_extend_i32_u(v54 + (v55+v56*v57)*v57)
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 32, 4)))
							if int32(0) < v64 {
								v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4))))
								v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4))))
								v69 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))))
								v70 = int64(100)
								v79 = v67 + (v68+(v69+v63*v70)*v70)*v70
							} else {
								v79 = v63
							}
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
							v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 28, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
							v87 = F_longlong2decimal(m, v79, l1)
							mBase = m.M
							if v80 != 0 {
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v93 = base.I32_div_s(v89-int32(1), int32(9))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v93<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v80 * int32(1000)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
							} else {
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v81&int32(255) != int32(0)))
							v119 = l1
						} else {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v110 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v110
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v110)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
							v119 = v110
						}
						m.G0 = v8 - int32(-64)
						return v119
					}
				}
			} else {
				v119 = int32(0)
				m.G0 = v8 - int32(-64)
				return v119
			}
		}
	}
}
func F__ZN15Item_direct_ref10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 1))))
	if v9&int32(4) == int32(0) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32, int32, int32) int32)(m, v8, l1, v7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 != 0 {
				v30 = int32(1)
				return v30
			} else {
				v22 = int32(1)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 696, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, v8, v22)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					if v26 != 0 {
						v30 = v22
						return v30
					} else {
						v28 = F__ZN8Item_ref10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							v30 = v28
							return v30
						}
					}
				}
			}
		}
	} else {
		v22 = int32(1)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 696, 4)))
		v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, v8, v22)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v26 != 0 {
				v30 = v22
				return v30
			} else {
				v28 = F__ZN8Item_ref10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					v30 = v28
					return v30
				}
			}
		}
	}
}
func F__ZN15Item_func_crc327val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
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
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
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
	var v61 int64
	_ = v61
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v6) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int64)(m, v10)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int64(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v19)
			if v19 != 0 {
				v61 = int64(0)
				return v61
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 4)))
				v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, v23, l0+int32(128))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int64(0)
				} else {
					v41 = base.I32_wrap_i64(v13)
					v44 = v28
					if v44 == int32(0) {
						v47 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v47)
						return int64(0)
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v41, v51, v52)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int64(0)
						} else {
							v61 = base.I64_extend_i32_u(v54)
							return v61
						}
					}
				}
			}
		}
	} else {
		v30 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 4)))
		v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v33, l0+int32(128))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int64(0)
		} else {
			v41 = int32(0)
			v44 = v38
			if v44 == int32(0) {
				v47 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v47)
				return int64(0)
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v41, v51, v52)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int64(0)
				} else {
					v61 = base.I64_extend_i32_u(v54)
					return v61
				}
			}
		}
	}
}
func F__ZN15Item_func_crc32D2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16587816)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN15Item_func_floor6int_opEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v239 int32
	_ = v239
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v470 int32
	_ = v470
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v517 int32
	_ = v517
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v538 int32
	_ = v538
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v599 int32
	_ = v599
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v641 int32
	_ = v641
	var v657 int32
	_ = v657
	var v674 int32
	_ = v674
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v686 int32
	_ = v686
	var v687 int64
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v696 float64
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v703 float64
	_ = v703
	var v707 int64
	_ = v707
	v6 = m.G0
	v8 = v6 - int32(128)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v8 + int32(128)
	return v707
L2:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 0, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 128, 4)))
	v696 = m.T0[v695].(func(*base.Module, int32) float64)(m, v693)
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L5
	} else {
		goto L160
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v8 + int32(28)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v39 = F__ZN4VDecC2EP4Item(m, v8-int32(-64), v38)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L10
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int64)(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L8
	}
L5:
	;
	return int64(0)
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	switch v20 {
	case 0, 2:
		goto L4
	default:
		goto L2
	case 4:
		goto L3
	}
L8:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
	v707 = v26
	goto L1
L9:
	;
	v707 = int64(0)
	goto L1
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v41 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v43 = v8 + int32(8)
	v44 = int32(0)
	goto L16
L12:
	;
	goto L13
L13:
	;
	v689 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v689)
	goto L9
L14:
	;
	if v674&int32(30) != 0 {
		goto L154
	} else {
		goto L155
	}
L16:
	;
	v63 = int32(0)
	v67 = base.I32_div_u_s(v63, int32(9))
	v68 = v63 - v67
	goto L17
L17:
	;
	v71 = int32(0)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v71 < v72 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v75 = int32(8)
	goto L20
L19:
	;
	v75 = v71
	goto L20
L20:
	;
	v78 = base.I32_div_s(v75+v72, int32(9))
	v80 = int32(0)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v80 < v81 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v84 = int32(8)
	goto L23
L22:
	;
	v84 = v80
	goto L23
L23:
	;
	v87 = base.I32_div_s(v84+v81, int32(9))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	switch int32(4) {
	case 0:
		goto L25
	default:
		v99 = int32(5)
		goto L24
	case 3:
		goto L27
	case 4:
		goto L26
	}
L24:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	v101 = v68 + v78
	if v88 < v101 {
		goto L34
	} else {
		goto L35
	}
L25:
	;
	v99 = int32(10)
	goto L24
L26:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 1))))
	if v96 != 0 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 1))))
	if v92 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v93 = int32(10)
	goto L30
L29:
	;
	v93 = int32(0)
	goto L30
L30:
	;
	v99 = v93
	goto L24
L31:
	;
	v97 = int32(0)
	goto L33
L32:
	;
	v97 = int32(10)
	goto L33
L33:
	;
	v99 = v97
	goto L24
L34:
	;
	v104 = v88 - v78
	v107 = v104 * int32(9)
	v108 = v104
	v109 = int32(1)
	goto L36
L35:
	;
	v107 = v44
	v108 = v68
	v109 = v44
	goto L36
L36:
	;
	if v107+v72 < int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v113 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v113
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v113)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8))) = int64(1)
	v674 = v113
	goto L14
L38:
	;
	goto L39
L39:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	if v41 != v43 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if v108 < v87 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v188 = v100
	v189 = v120
	goto L42
L42:
	;
	if v87 < v108 {
		goto L58
	} else {
		goto L59
	}
L43:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v176)
	if v78 < v88 {
		goto L53
	} else {
		goto L54
	}
L44:
	;
	v123 = v87
	goto L46
L45:
	;
	v123 = v108
	goto L46
L46:
	;
	v126 = (v78 + v123) << (uint(int32(2)) % 32)
	if v126 <= int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v166 = v100
	v167 = v100
	goto L43
L48:
	;
	goto L49
L49:
	;
	v129 = int32(2)
	v142 = v78<<(uint(v129)%32) + v123<<(uint(v129)%32) + v100 - int32(4)
	v143 = v120 + v126
	goto L50
L50:
	;
	v153 = int32(4)
	v154 = v143 - v153
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v155
	if base.Ui32(v120) < base.Ui32(v154) {
		v142 = v142 - v153
		v143 = v154
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	v166 = v160
	v167 = v160
	goto L43
L52:
	;
	goto L51
L53:
	;
	v179 = v78
	goto L55
L54:
	;
	v179 = v88
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v179 * int32(9)
	v188 = v166
	v189 = v167
	goto L42
L56:
	;
	v674 = v657
	goto L14
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v630
	v657 = v641
	goto L56
L58:
	;
	if v88 < v101 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v215 <= v107 {
		v630 = v107
		v641 = v109
		goto L57
	} else {
		goto L65
	}
L61:
	;
	v200 = v88
	goto L63
L62:
	;
	v200 = v101
	goto L63
L63:
	;
	v204 = (v200 - (v78 + v87)) << (uint(int32(2)) % 32)
	if v204 == int32(0) {
		v630 = v107
		v641 = v109
		goto L57
	} else {
		goto L64
	}
L64:
	;
	v207 = int32(2)
	base.MemoryFill(m, v188+v78<<(uint(v207)%32)+v87<<(uint(v207)%32), int32(0), v204)
	v630 = v107
	v641 = v109
	goto L57
L65:
	;
	v217 = v108 + v78
	v221 = v217<<(uint(int32(2))%32) - int32(4)
	v222 = v188 + v221
	v224 = v108 * int32(9)
	if v224 == v107 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	if v387 <= int32(999999999) {
		goto L97
	} else {
		goto L98
	}
L67:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v377 + int32(1)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v386 = v222
	v387 = v381
	goto L66
L68:
	;
	if int32(0) < v217 {
		goto L67
	} else {
		goto L95
	}
L69:
	;
	v226 = v221 + v189
	switch v99 {
	case 0:
		goto L76
	default:
		goto L74
	case 5:
		goto L75
	}
L70:
	;
	goto L71
L71:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v307 = int32(2)
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224<<(uint(v307)%32)+(v107^int32(-1))<<(uint(v307)%32)+int32(16035024))), 0, 4)))
	v317 = base.I32_div_s(v306, v316)
	v318 = int32(10)
	v319 = base.I32_div_s(v317, v318)
	v322 = v317 - v319*v318
	if v99 < v322 {
		goto L89
	} else {
		goto L90
	}
L72:
	;
	v299 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v299
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v299)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8))) = int64(1)
	v674 = v299
	goto L14
L73:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v386 = v222
	v387 = v298
	goto L66
L74:
	;
	if v217 == int32(0) {
		goto L72
	} else {
		goto L87
	}
L75:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
	if int32(599999999) < v252 {
		goto L68
	} else {
		goto L82
	}
L76:
	;
	v227 = v87 - v108
	if v227 <= int32(0) {
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v239 = v226 + v227<<(uint(int32(2))%32)
	goto L78
L78:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	if v248 != 0 {
		goto L68
	} else {
		goto L80
	}
L79:
	;
	goto L74
L80:
	;
	v250 = v239 - int32(4)
	if base.Ui32(v226) < base.Ui32(v250) {
		v239 = v250
		goto L78
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	if v252 < int32(500000000) {
		goto L74
	} else {
		goto L83
	}
L83:
	;
	goto L84
L84:
	;
	if v217 <= int32(0) {
		goto L74
	} else {
		goto L85
	}
L85:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	if v261&int32(1) == int32(0) {
		goto L73
	} else {
		goto L86
	}
L86:
	;
	goto L67
L87:
	;
	goto L73
L88:
	;
	v338 = (v336 - v322) * v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v338
	v386 = v222
	v387 = v338
	goto L66
L89:
	;
	v336 = v317 + int32(10)
	goto L88
L90:
	;
	if v99 != int32(5) {
		v336 = v317
		goto L88
	} else {
		goto L91
	}
L91:
	;
	if v322 != int32(5) {
		v336 = v317
		goto L88
	} else {
		goto L92
	}
L92:
	;
	goto L93
L93:
	;
	if v319&int32(1) == int32(0) {
		v336 = v317
		goto L88
	} else {
		goto L94
	}
L94:
	;
	goto L89
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 4))) = int32(1000000000)
	v360 = v222 + int32(4)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4)))
	v386 = v360
	v387 = v361
	goto L66
L96:
	;
	if v87 <= v567 {
		goto L138
	} else {
		goto L139
	}
L97:
	;
	v399 = int32(2)
	v405 = int32(8)
	v411 = int32(-5) - v386
	v415 = v386
	v416 = v386 + v217<<(uint(v399)%32) - v78<<(uint(v399)%32) + v405
	v417 = v386 + v405
	goto L100
L98:
	;
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v387 - int32(1000000000)
	v470 = v386 - int32(4)
	goto L113
L100:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	if v426 != 0 {
		v562 = v107
		v564 = v415
		v567 = v108
		v568 = v78
		v573 = v109
		goto L96
	} else {
		goto L102
	}
L101:
	;
	v437 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v437)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(1)
	if v437 < v107 {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	v427 = int32(4)
	v428 = v411 + v427
	v430 = v417 - v427
	v432 = v416 - v427
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	if v415 != v433 {
		v411 = v428
		v415 = v415 - v427
		v416 = v432
		v417 = v430
		goto L100
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	v445 = v107
	goto L106
L105:
	;
	v445 = v437
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v445
	if v108 < int32(0) {
		v657 = v437
		goto L56
	} else {
		goto L107
	}
L107:
	;
	if base.Ui32(v430) < base.Ui32(v432) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v450 = v432
	goto L110
L109:
	;
	v450 = v430
	goto L110
L110:
	;
	v455 = (v450+v428)&int32(-4) + int32(4)
	if v455 == int32(0) {
		v657 = v437
		goto L56
	} else {
		goto L111
	}
L111:
	;
	v458 = int32(0)
	base.MemoryFill(m, v433, v458, v455)
	v674 = v458
	goto L14
L112:
	;
	v498 = v108 - int32(1)
	v499 = base.B2i32(v217 < v88)
	if v217 < v88 {
		goto L120
	} else {
		goto L121
	}
L113:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	if base.Ui32(v470) < base.Ui32(v481) {
		goto L112
	} else {
		goto L115
	}
L114:
	;
	v562 = v107
	v564 = v492 + int32(4)
	v567 = v108
	v568 = v78
	v573 = v109
	goto L96
L115:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4)))
	v487 = base.B2i32(v485 < int32(999999999))
	if v485 < int32(999999999) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v488 = int32(1)
	goto L118
L117:
	;
	v488 = int32(-999999999)
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4))) = v488 + v485
	v492 = v470 - int32(4)
	if v487 == int32(0) {
		v470 = v492
		goto L113
	} else {
		goto L119
	}
L119:
	;
	goto L114
L120:
	;
	v500 = v108
	goto L122
L121:
	;
	v500 = v498
	goto L122
L122:
	;
	v501 = int32(0)
	if v501 < v500 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v504 = v500
	goto L125
L124:
	;
	v504 = v501
	goto L125
L125:
	;
	v505 = v78 + v504
	v508 = v481 + v505<<(uint(int32(2))%32)
	if int32(0) < v505 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v517 = v508
	goto L129
L127:
	;
	v538 = v508
	goto L128
L128:
	;
	if v217 < v88 {
		goto L132
	} else {
		goto L133
	}
L129:
	;
	v529 = v517 - int32(4)
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v530
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	if base.Ui32(v532) < base.Ui32(v529) {
		v517 = v529
		goto L129
	} else {
		goto L131
	}
L130:
	;
	v538 = v529
	goto L128
L131:
	;
	goto L130
L132:
	;
	v549 = v107
	goto L134
L133:
	;
	v549 = v498 * int32(9)
	goto L134
L134:
	;
	if v217 < v88 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v551 = v109
	goto L137
L136:
	;
	v551 = int32(1)
	goto L137
L137:
	;
	v552 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 4))) = v552
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v554 + v552
	v562 = v549
	v564 = v538
	v567 = v500
	v568 = v78 + v552
	v573 = v551
	goto L96
L138:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v611 = base.I32_rem_s(v609, int32(9))
	if v611 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L139:
	;
	if v562|v568 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v579 = v567 + v568
	goto L142
L141:
	;
	v579 = int32(1)
	goto L142
L142:
	;
	if v88 <= v579 {
		goto L138
	} else {
		goto L143
	}
L143:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	v582 = int32(2)
	v583 = v579 << (uint(v582) % 32)
	v584 = v581 + v583
	v586 = v584 + int32(4)
	v589 = v88<<(uint(v582)%32) + v581
	if base.Ui32(v589) < base.Ui32(v586) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v591 = v586
	goto L146
L145:
	;
	v591 = v589
	goto L146
L146:
	;
	v599 = (v591+(v581^int32(-1))-v583)&int32(-4) + int32(4)
	if v599 == int32(0) {
		goto L138
	} else {
		goto L147
	}
L147:
	;
	base.MemoryFill(m, v584, int32(0), v599)
	goto L138
L148:
	;
	v624 = int32(0)
	if v624 < v562 {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611<<(uint(int32(2))%32)+int32(16035024))), 0, 4)))
	if v614 < v619 {
		goto L148
	} else {
		goto L150
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v609 + int32(1)
	goto L148
L151:
	;
	v627 = v562
	goto L153
L152:
	;
	v627 = v624
	goto L153
L153:
	;
	v630 = v627
	v641 = v573
	goto L57
L154:
	;
	v679 = F__Z25decimal_operation_resultsiPKcS0_(m, v674, int32(8951523), int32(8762854))
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L5
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v682 = base.B2i32(int32(1) < v674)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v682)
	if int32(1) < v674 {
		goto L9
	} else {
		goto L158
	}
L157:
	;
	goto L156
L158:
	;
	v686 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	v687 = F__ZNK10my_decimal11to_longlongEb(m, v8+int32(8), v686)
	mBase = m.M
	v688 = m.ExcPending
	if v688 != 0 {
		goto L5
	} else {
		goto L159
	}
L159:
	;
	v707 = v687
	goto L1
L160:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4)))
	v700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v700)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 8))) = v696
	v703 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 8)))
	v707 = base.I64_trunc_sat_f64_s(base.F64_floor(v703))
	goto L1
}
func F__ZN15Item_func_match5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZN6String6appendEPKcm(m, l1, int32(8920682), int32(7))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v16) < base.Ui32(int32(2)) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v66 = F__ZN6String6appendEPKcm(m, l1, int32(8895856), int32(10))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4)))
	m.T0[v22].(func(*base.Module, int32, int32, int32))(m, v20, l1, l2)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v25) < base.Ui32(int32(3)) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v33 = int32(8)
	v35 = int32(2)
	goto L7
L7:
	;
	v37 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v37)
	v42 = F__ZN6String6appendEPKcm(m, l1, v10+int32(15), int32(1))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	goto L3
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v33)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 296, 4)))
	m.T0[v48].(func(*base.Module, int32, int32, int32))(m, v46, l1, l2)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v54 = v35 + int32(1)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v54) < base.Ui32(v55) {
		v33 = v33 + int32(4)
		v35 = v54
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 296, 4)))
	m.T0[v71].(func(*base.Module, int32, int32, int32))(m, v69, l1, l2)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v74&int32(1) != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v91 = F__ZN6String6appendEPKcm(m, l1, int32(8892323), int32(2))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L1
	} else {
		goto L21
	}
L15:
	;
	v79 = F__ZN6String6appendEPKcm(m, l1, int32(8656679), int32(16))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L1
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if v74&int32(4) == int32(0) {
		goto L14
	} else {
		goto L19
	}
L18:
	;
	goto L14
L19:
	;
	v87 = F__ZN6String6appendEPKcm(m, l1, int32(8560926), int32(21))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	goto L14
L21:
	;
	m.G0 = v10 + int32(16)
	return
}
func F__ZN15Item_func_right7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32) int32)(m, v9, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int64)(m, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 74, 1))))
			if v24 == int32(0) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
				if v28 == int32(0) {
					if int64(0) < v20 {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
						if base.Ui64(base.I64_extend_i32_u(v41)) <= base.Ui64(v20) {
							return v12
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 104, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
							v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, v45, v46, v41+v46)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								v52 = base.I32_wrap_i64(v20)
								if base.Ui32(v50) <= base.Ui32(v52) {
									return v12
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 104, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
									v62 = m.T0[v61].(func(*base.Module, int32, int32, int32, int32) int32)(m, v55, v56, v56+v57, v50-v52)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										return int32(0)
									} else {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
										v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
										if v66 == int32(1) {
											v69 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v69)
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
											F_my_free(m, v71)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												return int32(0)
											} else {
												v75 = l0 + int32(128)
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v64 - v62
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v62 + v76
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												if v82 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v82 - v62
												} else {
												}
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v85
												v90 = v75
												return v90
											}
										} else {
											v75 = l0 + int32(128)
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v64 - v62
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v62 + v76
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											if v82 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v82 - v62
											} else {
											}
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v85
											v90 = v75
											return v90
										}
									}
								}
							}
						}
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10, 1))))
						if v35 != 0 {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
							if base.Ui64(base.I64_extend_i32_u(v41)) <= base.Ui64(v20) {
								return v12
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 104, 4)))
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
								v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, v45, v46, v41+v46)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									v52 = base.I32_wrap_i64(v20)
									if base.Ui32(v50) <= base.Ui32(v52) {
										return v12
									} else {
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 104, 4)))
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
										v62 = m.T0[v61].(func(*base.Module, int32, int32, int32, int32) int32)(m, v55, v56, v56+v57, v50-v52)
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											return int32(0)
										} else {
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
											v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
											if v66 == int32(1) {
												v69 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v69)
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
												F_my_free(m, v71)
												mBase = m.M
												v73 = m.ExcPending
												if v73 != 0 {
													return int32(0)
												} else {
													v75 = l0 + int32(128)
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v64 - v62
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v62 + v76
													v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
													if v82 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v82 - v62
													} else {
													}
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v85
													v90 = v75
													return v90
												}
											} else {
												v75 = l0 + int32(128)
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v64 - v62
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v62 + v76
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												if v82 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v82 - v62
												} else {
												}
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v85
												v90 = v75
												return v90
											}
										}
									}
								}
							}
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 880, 4)))
							v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, l0, l1)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								return v38
							}
						}
					}
				} else {
					v90 = int32(0)
					return v90
				}
			} else {
				v92 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v92)
				return int32(0)
			}
		}
	}
}
func F__ZN15Item_func_rtrim7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v322 int32
	_ = v322
	var v323 int64
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(800)
	m.G0 = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v13 + int32(32)
	goto L3
L1:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v355 == int32(1) {
		goto L121
	} else {
		goto L122
	}
L2:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v343
	v348 = v292
	goto L1
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 148, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, v28, l1)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v322 = int32(m.ExcTag)
	v323 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v326 == int32(1) {
		goto L112
	} else {
		goto L113
	}
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v35)
	if v35 != 0 {
		v348 = v3
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v37 != int32(2) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v55 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v53 = l0 + int32(152)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 148, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32) int32)(m, v42, v13+int32(8))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v51)
	if v51 != 0 {
		v348 = v3
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v53 = v47
	goto L8
L14:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v85 = v84 + v59
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	if v55 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L15:
	;
	v63 = l0 + int32(128)
	if v61 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	v61 = v58
	goto L15
L17:
	;
	goto L18
L18:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	if base.Ui32(v55) <= base.Ui32(v59) {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v61 = v59
	goto L15
L20:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 880, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32, int32) int32)(m, l0, v63)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L5
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v71
	v75 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(132), v70, v61)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L5
	} else {
		goto L24
	}
L23:
	;
	v348 = v68
	goto L1
L24:
	;
	if v75 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v77 = int32(0)
	F_my_error(m, int32(1037), v61, v77)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L5
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v82
	v348 = v63
	goto L1
L28:
	;
	v348 = v77
	goto L1
L29:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	if v266+v267 == v258 {
		goto L93
	} else {
		goto L94
	}
L30:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 88, 4)))
	if base.Ui32(v91) < base.Ui32(int32(2)) {
		v126 = v84
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v148 = int32(0) - v55
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 88, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v150) {
		goto L55
	} else {
		goto L56
	}
L33:
	;
	if v85 == v126 {
		goto L48
	} else {
		goto L49
	}
L34:
	;
	v97 = v84
	v101 = v84
	goto L35
L35:
	;
	if base.Ui32(v85) <= base.Ui32(v97) {
		v126 = v101
		goto L33
	} else {
		goto L37
	}
L37:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 104, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 88, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v108, v97, v85)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L5
	} else {
		goto L38
	}
L38:
	;
	v114 = base.B2i32(v111 < int32(2))
	if v111 < int32(2) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v115 = int32(0)
	goto L41
L40:
	;
	v115 = v111
	goto L41
L41:
	;
	v116 = v97 + v115
	if v111 < int32(2) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v117 = v97 + int32(1)
	goto L44
L43:
	;
	v117 = v116
	goto L44
L44:
	;
	if v111 < int32(2) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v118 = v101
	goto L47
L46:
	;
	v118 = v116
	goto L47
L47:
	;
	v97 = v117
	v101 = v118
	goto L35
L48:
	;
	v258 = v126
	goto L29
L49:
	;
	goto L50
L50:
	;
	v134 = v85
	goto L51
L51:
	;
	v143 = v134 - int32(1)
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	if v144 != v89&int32(255) {
		v258 = v134
		goto L29
	} else {
		goto L53
	}
L52:
	;
	v258 = v126
	goto L29
L53:
	;
	if v126 != v143 {
		v134 = v143
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v155 = v85
	goto L58
L56:
	;
	goto L57
L57:
	;
	v218 = v85
	goto L80
L58:
	;
	v166 = v84
	goto L60
L60:
	;
	v173 = v166 + v55
	if base.Ui32(v173) < base.Ui32(v155) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v173 != v155 {
		v258 = v155
		goto L29
	} else {
		goto L69
	}
L62:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 104, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4)))
	v179 = m.T0[v178].(func(*base.Module, int32, int32, int32) int32)(m, v176, v166, v155)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L5
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	goto L61
L65:
	;
	if v179 <= int32(1) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v183 = int32(1)
	goto L68
L67:
	;
	v183 = v179
	goto L68
L68:
	;
	v166 = v166 + v183
	goto L60
L69:
	;
	v186 = int32(0)
	if v55 == v186 {
		v210 = v186
		goto L71
	} else {
		goto L72
	}
L70:
	;
	if v210 != 0 {
		v258 = v155
		goto L29
	} else {
		goto L79
	}
L71:
	;
	goto L70
L72:
	;
	v191 = v166
	v192 = v86
	v193 = v55
	goto L73
L73:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	if v197 == v198 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v210 = v197 - v198
	goto L71
L75:
	;
	v200 = int32(1)
	v205 = v193 - v200
	if v205 != 0 {
		v191 = v191 + v200
		v192 = v192 + v200
		v193 = v205
		goto L73
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	goto L74
L78:
	;
	v210 = v186
	goto L71
L79:
	;
	v155 = v155 + v148
	goto L58
L80:
	;
	if base.Ui32(v218) < base.Ui32(v55+v84) {
		v258 = v218
		goto L29
	} else {
		goto L82
	}
L81:
	;
	v258 = v218
	goto L29
L82:
	;
	v226 = v218 + v148
	v227 = int32(0)
	if v55 == v227 {
		v251 = v227
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v251 == int32(0) {
		v218 = v226
		goto L80
	} else {
		goto L92
	}
L84:
	;
	goto L83
L85:
	;
	v232 = v226
	v233 = v86
	v234 = v55
	goto L86
L86:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))))
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	if v238 == v239 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v251 = v238 - v239
	goto L84
L88:
	;
	v241 = int32(1)
	v246 = v234 - v241
	if v246 != 0 {
		v232 = v232 + v241
		v233 = v233 + v241
		v234 = v246
		goto L86
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	goto L87
L91:
	;
	v251 = v227
	goto L84
L92:
	;
	goto L81
L93:
	;
	v271 = l0 + int32(128)
	if v267 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	goto L95
L95:
	;
	v292 = l0 + int32(128)
	if v266 == v258 {
		goto L105
	} else {
		goto L106
	}
L96:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 880, 4)))
	v276 = m.T0[v275].(func(*base.Module, int32, int32) int32)(m, l0, v271)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L5
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v278
	v282 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(132), v266, v267)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L5
	} else {
		goto L100
	}
L99:
	;
	v348 = v276
	goto L1
L100:
	;
	if v282 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v284 = int32(0)
	F_my_error(m, int32(1037), v267, v284)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L5
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v289
	v348 = v271
	goto L1
L104:
	;
	v348 = v284
	goto L1
L105:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 880, 4)))
	v296 = m.T0[v295].(func(*base.Module, int32, int32) int32)(m, l0, v292)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L5
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v298
	v302 = v258 - v266
	v303 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(132), v266, v302)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L5
	} else {
		goto L109
	}
L108:
	;
	v348 = v296
	goto L1
L109:
	;
	if v303 == int32(0) {
		goto L2
	} else {
		goto L110
	}
L110:
	;
	v307 = int32(0)
	F_my_error(m, int32(1037), v302, v307)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L5
	} else {
		goto L111
	}
L111:
	;
	v348 = v307
	goto L1
L112:
	;
	v329 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v329)
	goto L115
L113:
	;
	goto L114
L114:
	;
	{
		m.ExcTag = uint32(v322)
		m.ExcVals[0] = uint64(v323)
		m.ExcPending = 1
	}
	goto L119
L115:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v331)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L114
L117:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L116
L119:
	;
	return int32(0)
L120:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L121:
	;
	v358 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v358)
	goto L124
L122:
	;
	goto L123
L123:
	;
	m.G0 = v13 + int32(800)
	return v348
L124:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v360)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	goto L123
L126:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L119
	} else {
		goto L128
	}
L127:
	;
	goto L125
L128:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN15Item_func_sleep18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v4
	return int32(0)
}
func F__ZN15Item_func_sleep7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 float64
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
	var v57 int64
	_ = v57
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v67 int64
	_ = v67
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int64
	_ = v102
	var v106 int64
	_ = v106
	var v110 int64
	_ = v110
	var v114 int64
	_ = v114
	var v118 int64
	_ = v118
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int64
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v187 int64
	_ = v187
	var v192 int64
	_ = v192
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v199 int32
	_ = v199
	var v201 int64
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v328 int64
	_ = v328
	v12 = m.G0
	v14 = v12 - int32(80)
	m.G0 = v14
	v16 = m.G1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) float64)(m, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	return int64(0)
L3:
	;
	if base.F64_lt(v25, float64(1e-05)) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v34 = v14 + int32(4)
	v36 = v14 + int32(56)
	v43 = m.G0
	v44 = int32(16)
	v45 = v43 - v44
	m.G0 = v45
	v48 = F___clock_gettime(m, int32(0), v45)
	mBase = m.M
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
	v50 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4))))
	m.G0 = v45 + v44
	v57 = base.I64_div_u_s(v50, int64(1000))
	goto L7
L5:
	;
	v328 = int64(0)
	goto L6
L6:
	;
	m.G0 = v14 + int32(80)
	return v328
L7:
	;
	v61 = base.I64_trunc_sat_f64_u(base.F64_mul(v25, float64(1e+09))) + (v49*int64(1000000)+v57)*int64(1000)
	v62 = int64(1000000000)
	v63 = base.I64_div_u_s(v61, v62)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 8))) = v63
	v67 = v61 - v63*v62
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4))) = uint32(v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 48, 4))) = int32(0)
	v77 = m.G0
	v79 = v77 - int32(48)
	v81 = v79 + int32(8)
	v82 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8))) = v82
	v85 = v79 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8))) = v82
	v89 = v79 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v82
	v93 = v79 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8))) = v82
	v97 = v79 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 8))) = v82
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8))) = v82
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = v102
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(12))), 0, 8))) = v106
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 8))) = v110
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(28))), 0, 8))) = v114
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(36))), 0, 8))) = v118
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(44))), 0, 8))) = v122
	goto L8
L8:
	;
	v125 = int32(27461988)
	v126 = F___pthread_mutex_lock(m, v125)
	mBase = m.M
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547932, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 7164, 8))) = base.I64_rotl(v128, int64(32))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 7396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 92, 4))) = v125
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 7396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 96, 4))) = v34
	F_thd_wait_begin(m, v19, int32(1))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	goto L10
L10:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10404, 4)))
	if v151 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	F_thd_wait_end(m, v19)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L2
	} else {
		goto L43
	}
L12:
	;
	goto L11
L13:
	;
	v248 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v153 = m.G0
	v155 = v153 - int32(16)
	m.G0 = v155
	v158 = v14 + int32(64)
	goto L17
L16:
	;
	m.G0 = v155 + int32(16)
	if v211 == int32(218) {
		v248 = v211
		goto L12
	} else {
		goto L41
	}
L17:
	;
	v173 = m.G0
	v174 = int32(16)
	v175 = v173 - v174
	m.G0 = v175
	v178 = F___clock_gettime(m, int32(0), v175)
	mBase = m.M
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8)))
	v180 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 4))))
	m.G0 = v175 + v174
	v187 = base.I64_div_u_s(v180, int64(1000))
	goto L19
L18:
	;
	F__ZN3THD17send_kill_messageEv(m, v212)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L2
	} else {
		goto L40
	}
L19:
	;
	v192 = (v179*int64(1000000)+v187)*int64(1000) + int64(5000000000)
	v193 = int64(1000000000)
	v194 = base.I64_div_u_s(v192, v193)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 8))) = v194
	v199 = base.I32_wrap_i64(v192 - v194*v193)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4))) = v199
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 8)))
	if v194 <= v201 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v211 = F___pthread_cond_timedwait(m, v34, int32(27461988), v155)
	mBase = m.M
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 10404, 4)))
	if v213 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	if v201 != v194 {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v206 = int32(0)
	base.Simd_p_fx0(m, v158, v155)
	goto L20
L24:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	if v199 <= v204 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 10632, 4)))
	if v216 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	goto L18
L29:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, v212+int32(10624), int32(0))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L2
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	if base.B2i32(v211 != int32(218))&base.B2i32(v211 != int32(73)) != 0 {
		goto L16
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 8)))
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 8)))
	if v228 < v227 {
		goto L17
	} else {
		goto L34
	}
L34:
	;
	if v228 == v227 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	if v231 != v232 {
		goto L17
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	if v227 < v228 {
		goto L17
	} else {
		goto L39
	}
L38:
	;
	goto L16
L39:
	;
	goto L16
L40:
	;
	goto L16
L41:
	;
	if v211 != int32(73) {
		goto L10
	} else {
		goto L42
	}
L42:
	;
	v248 = v211
	goto L12
L43:
	;
	v260 = F___pthread_mutex_unlock(m, int32(27461988))
	mBase = m.M
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 7396, 4)))
	v262 = int32(56)
	v264 = F___pthread_mutex_lock(m, v261+v262)
	mBase = m.M
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 7396, 4)))
	v266 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 92, 4))) = v266
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 7396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 96, 4))) = v266
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 7396, 4)))
	v274 = F___pthread_mutex_unlock(m, v271+v262)
	mBase = m.M
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v277 == v266 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v328 = base.I64_extend_i32_u(base.B2i32(v248 == int32(0)))
	goto L6
L45:
	;
	goto L44
L46:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
	if v280 == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v284 = v14 + int32(16)
	goto L48
L48:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v292 = base.AtomicRmwCmpxchg32(m, v284, int32(0), v288, v288|int32(-2147483648))
	if v288 != v292 {
		goto L48
	} else {
		goto L50
	}
L49:
	;
	v295 = v14 + int32(12)
	goto L51
L50:
	;
	goto L49
L51:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v303 = base.AtomicRmwCmpxchg32(m, v295, int32(0), v299, v299+int32(1))
	if v299 != v303 {
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v305 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v295, v305)
	mBase = m.M
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	if v307&v305 == int32(0) {
		goto L45
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	v313 = v307
	goto L55
L55:
	;
	F___wait(m, v284, int32(0), v313)
	mBase = m.M
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	if v317&int32(2147483647) != 0 {
		v313 = v317
		goto L55
	} else {
		goto L57
	}
L56:
	;
	goto L45
L57:
	;
	goto L56
}
func F__ZN15Item_func_trunc18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v56 int64
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 284, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v45 = v43 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v45)
	v47 = int32(6)
	if base.Ui32(v47) <= base.Ui32(v38) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	return int32(0)
L3:
	;
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v31 = int32(6)
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 2))))
	if base.Ui32(v31) <= base.Ui32(v32) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 260, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32, int32) int32)(m, v25, l1, v16)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v38 = v29
	goto L1
L9:
	;
	v35 = v31
	goto L11
L10:
	;
	v35 = v32
	goto L11
L11:
	;
	v38 = v35
	goto L1
L12:
	;
	v50 = v47
	goto L14
L13:
	;
	v50 = v38
	goto L14
L14:
	;
	v51 = base.I64_extend_i32_u(v50)
	if v38 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v56 = int64(20)
	goto L17
L16:
	;
	v56 = int64(19)
	goto L17
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v51<<(uint(int64(32))%64) | (v56 + v51)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 284, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, v61)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L2
	} else {
		goto L19
	}
L18:
	;
	m.G0 = v13 + int32(32)
	return int32(0)
L19:
	;
	if v64 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 800, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v61)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	if v70 != 0 {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v72, v72__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(12), v72, v72__h)
	v75 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 2))) = uint16(v75)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(18519724)
	goto L24
L23:
	;
	goto L18
L24:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 160, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32) int32)(m, v80, v13+int32(8))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	v170 = int32(m.ExcTag)
	v171 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v174 == int32(1) {
		goto L51
	} else {
		goto L52
	}
L27:
	;
	if v85 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	v92 = int32(0)
	v93 = int32(13)
	goto L32
L29:
	;
	goto L30
L30:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v146 != int32(1) {
		goto L23
	} else {
		goto L45
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v134
	goto L30
L32:
	;
	v104 = int32(base.Ui32(v92+v93) >> (uint(int32(1)) % 32))
	v106 = v104 * int32(12)
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16634992, 8)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v88, v87, base.I32_wrap_i64(v107), base.I32_wrap_i64(int64(base.Ui64(v107)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L26
	} else {
		goto L34
	}
L33:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(16634992))), 8, 4)))
	v134 = v130
	goto L31
L34:
	;
	if v116 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v118 = int32(0)
	v122 = base.B2i32(v118 < v116)
	if v118 < v116 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	goto L33
L38:
	;
	v123 = v104 + int32(1)
	goto L40
L39:
	;
	v123 = v92
	goto L40
L40:
	;
	if v118 < v116 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v126 = v93
	goto L43
L42:
	;
	v126 = v104 - int32(1)
	goto L43
L43:
	;
	if v123 <= v126 {
		v92 = v123
		v93 = v126
		goto L32
	} else {
		goto L44
	}
L44:
	;
	v134 = v118
	goto L31
L45:
	;
	v149 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v149)
	goto L46
L46:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v151)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L25
L48:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L26
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	v177 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v177)
	goto L54
L52:
	;
	goto L53
L53:
	;
	{
		m.ExcTag = uint32(v170)
		m.ExcVals[0] = uint64(v171)
		m.ExcPending = 1
	}
	goto L2
L54:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v179)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L53
L56:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L2
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN15Item_func_truth18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v11 = v9 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v11)
	return v3
}
func F__ZN15Item_func_unhex18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519724)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	v7 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v7)
	if v6&int32(4096) != 0 {
		v13 = int32(223)
	} else {
		v13 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v18 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32(v17+v18) >> (uint(v18) % 32))
	return int32(0)
}
func F__ZN15Item_hex_string5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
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
	var v24 int32
	_ = v24
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v10 = F__ZN6String6appendEPKcm(m, l1, int32(8908866), int32(2))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v16 = F__ZN13Binary_string10append_hexEPKcj(m, l1+int32(4), v14, v15)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			v18 = int32(39)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))) = uint8(v18)
			v23 = F__ZN6String6appendEPKcm(m, l1, v6+int32(15), int32(1))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				m.G0 = v6 + int32(16)
				return
			}
		}
	}
}
func F__ZN15Item_hex_stringC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v6 = m.G0
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = int32(16318056)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16317180)
	F__ZN17Item_hex_constant15hex_string_initEP3THDPKcm(m, v7, l1, l2, l3)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		v14 = int32(m.ExcTag)
		v15 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v18 = F__ZN16Item_basic_valueD2Ev(m, v7)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
		} else {
			{
				m.ExcTag = uint32(v14)
				m.ExcVals[0] = uint64(v15)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = int32(16284772)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16283896)
		return v7
	}
}
