package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Protocol_text14store_longlongExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int64
	_ = v54
	var v59 int32
	_ = v59
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	if l2 != 0 {
		v12 = int32(10)
	} else {
		v12 = int32(-10)
	}
	v17 = m.G0
	v19 = v17 - int32(80)
	if int64(0) <= l1 {
		if l1 != int64(0) {
			v36 = l1
			v37 = v8
			v38 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 1))) = uint8(v38)
			v41 = v19 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v36) {
				v44 = v36
				v47 = v41
				for {
					v52 = v47 - int32(1)
					v54 = base.I64_div_u_s(v44, int64(10))
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v44+v54*int64(4294967286)))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v59)
					if base.Ui64(int64(21474836479)) < base.Ui64(v44) {
						v44 = v54
						v47 = v52
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v44) < base.Ui64(int64(10)) {
					v96 = v52
				} else {
					v65 = v54
					v68 = v52
					v75 = base.I32_wrap_i64(v65)
					v76 = v68
					for {
						v81 = v76 - int32(1)
						v83 = base.I32_div_u_s(v75, int32(10))
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
						if base.Ui32(int32(9)) < base.Ui32(v75) {
							v75 = v83
							v76 = v81
							continue
						} else {
							break
						}
						break
					}
					v96 = v81
				}
			} else {
				v65 = v36
				v68 = v41
				v75 = base.I32_wrap_i64(v65)
				v76 = v68
				for {
					v81 = v76 - int32(1)
					v83 = base.I32_div_u_s(v75, int32(10))
					v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
					if base.Ui32(int32(9)) < base.Ui32(v75) {
						v75 = v83
						v76 = v81
						continue
					} else {
						break
					}
					break
				}
				v96 = v81
			}
			v104 = v37 - int32(1)
			v105 = v96
			for {
				v109 = int32(1)
				v110 = v104 + v109
				v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v111)
				if v111 != 0 {
					v104 = v110
					v105 = v105 + v109
					continue
				} else {
					break
				}
				break
			}
			v117 = v110
		} else {
			v32 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v32)
			v117 = v8 + int32(1)
		}
	} else {
		if int32(0) <= v12 {
			if l1 != int64(0) {
				v36 = l1
				v37 = v8
				v38 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 1))) = uint8(v38)
				v41 = v19 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v36) {
					v44 = v36
					v47 = v41
					for {
						v52 = v47 - int32(1)
						v54 = base.I64_div_u_s(v44, int64(10))
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v44+v54*int64(4294967286)))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v59)
						if base.Ui64(int64(21474836479)) < base.Ui64(v44) {
							v44 = v54
							v47 = v52
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v44) < base.Ui64(int64(10)) {
						v96 = v52
					} else {
						v65 = v54
						v68 = v52
						v75 = base.I32_wrap_i64(v65)
						v76 = v68
						for {
							v81 = v76 - int32(1)
							v83 = base.I32_div_u_s(v75, int32(10))
							v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9690384, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
							if base.Ui32(int32(9)) < base.Ui32(v75) {
								v75 = v83
								v76 = v81
								continue
							} else {
								break
							}
							break
						}
						v96 = v81
					}
				} else {
					v65 = v36
					v68 = v41
					v75 = base.I32_wrap_i64(v65)
					v76 = v68
					for {
						v81 = v76 - int32(1)
						v83 = base.I32_div_u_s(v75, int32(10))
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
						if base.Ui32(int32(9)) < base.Ui32(v75) {
							v75 = v83
							v76 = v81
							continue
						} else {
							break
						}
						break
					}
					v96 = v81
				}
				v104 = v37 - int32(1)
				v105 = v96
				for {
					v109 = int32(1)
					v110 = v104 + v109
					v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v111)
					if v111 != 0 {
						v104 = v110
						v105 = v105 + v109
						continue
					} else {
						break
					}
					break
				}
				v117 = v110
			} else {
				v32 = int32(48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v32)
				v117 = v8 + int32(1)
			}
		} else {
			v24 = int32(45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v24)
			v36 = int64(0) - l1
			v37 = v8 + int32(1)
			v38 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 1))) = uint8(v38)
			v41 = v19 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v36) {
				v44 = v36
				v47 = v41
				for {
					v52 = v47 - int32(1)
					v54 = base.I64_div_u_s(v44, int64(10))
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v44+v54*int64(4294967286)))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v59)
					if base.Ui64(int64(21474836479)) < base.Ui64(v44) {
						v44 = v54
						v47 = v52
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v44) < base.Ui64(int64(10)) {
					v96 = v52
				} else {
					v65 = v54
					v68 = v52
					v75 = base.I32_wrap_i64(v65)
					v76 = v68
					for {
						v81 = v76 - int32(1)
						v83 = base.I32_div_u_s(v75, int32(10))
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
						if base.Ui32(int32(9)) < base.Ui32(v75) {
							v75 = v83
							v76 = v81
							continue
						} else {
							break
						}
						break
					}
					v96 = v81
				}
			} else {
				v65 = v36
				v68 = v41
				v75 = base.I32_wrap_i64(v65)
				v76 = v68
				for {
					v81 = v76 - int32(1)
					v83 = base.I32_div_u_s(v75, int32(10))
					v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v83*int32(246)+v75)&int32(255))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
					if base.Ui32(int32(9)) < base.Ui32(v75) {
						v75 = v83
						v76 = v81
						continue
					} else {
						break
					}
					break
				}
				v96 = v81
			}
			v104 = v37 - int32(1)
			v105 = v96
			for {
				v109 = int32(1)
				v110 = v104 + v109
				v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v111)
				if v111 != 0 {
					v104 = v110
					v105 = v105 + v109
					continue
				} else {
					break
				}
				break
			}
			v117 = v110
		}
	}
	v122 = v117 - v8
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2488, 4)))
	if v124 == int32(0) {
		v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
		v141 = m.T0[v140].(func(*base.Module, int32, int32, int32) int32)(m, l0, v8, v122)
		mBase = m.M
		v142 = m.ExcPending
		if v142 != 0 {
			return int32(0)
		} else {
			v143 = v141
			m.G0 = v8 + int32(32)
			return v143
		}
	} else {
		v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 13, 1))))
		if v127&int32(32) == int32(0) {
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
			v141 = m.T0[v140].(func(*base.Module, int32, int32, int32) int32)(m, l0, v8, v122)
			mBase = m.M
			v142 = m.ExcPending
			if v142 != 0 {
				return int32(0)
			} else {
				v143 = v141
				m.G0 = v8 + int32(32)
				return v143
			}
		} else {
			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
			v135 = m.T0[v134].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v8, v122, int32(18519836), v124)
			mBase = m.M
			v138 = m.ExcPending
			if v138 != 0 {
				return int32(0)
			} else {
				v143 = v135
				m.G0 = v8 + int32(32)
				return v143
			}
		}
	}
}
func F__ZN13Protocol_textD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16007856)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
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
			if l0 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v24 == int32(0) {
				} else {
					v28 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		}
	} else {
		if l0 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v24 == int32(0) {
			} else {
				v28 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
