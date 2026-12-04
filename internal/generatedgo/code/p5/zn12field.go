package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"math"
	"unsafe"
)

func F__ZN12Field_double5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
	var v12 float64
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 float64
	_ = v29
	var v30 int32
	_ = v30
	var v34 float64
	_ = v34
	var v36 float64
	_ = v36
	var v38 int32
	_ = v38
	var v43 float64
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 float64
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 float64
	_ = v58
	var v63 float64
	_ = v63
	var v65 float64
	_ = v65
	var v66 float64
	_ = v66
	var v69 float64
	_ = v69
	var v73 float64
	_ = v73
	var v80 float64
	_ = v80
	var v81 float64
	_ = v81
	var v87 float64
	_ = v87
	var v89 int32
	_ = v89
	var v97 float64
	_ = v97
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 float64
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 float64
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	v3 = float64(0)
	if base.F64_eq(l1, v3) != 0 {
		v12 = v3
	} else {
		v12 = l1
	}
	if base.F64_eq(v12, v12) != 0 {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
		v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		if base.F64_lt(v12, float64(0)) != 0 {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
			if v19&int32(1) != 0 {
				v97 = v3
				F__ZNK5Field11set_warningEji(m, l0, int32(1264))
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					return int32(0)
				} else {
					v121 = v97
					v122 = int32(1)
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8))) = v121
					return v122
				}
			} else {
				if v14 != 0 {
					v24 = int32(39)
				} else {
					v24 = v15
				}
				v26 = v24 & int32(65535)
				if base.Ui32(int32(30)) < base.Ui32(v26) {
					v80 = float64(1.7976931348623157e+308)
					v81 = v12
				} else {
					v29 = float64(1)
					v30 = v16 - v26
					if base.Ui32(int32(309)) <= base.Ui32(v30) {
						v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16009760, 0, 8)))
						v36 = v29
						v38 = v30
						for {
							v43 = base.F64_mul(v34, v36)
							v44 = int32(308)
							v45 = v38 - v44
							if base.Ui32(v44) < base.Ui32(v45) {
								v36 = v43
								v38 = v45
								continue
							} else {
								break
							}
							break
						}
						v49 = v43
						v51 = v45
					} else {
						v49 = v29
						v51 = v30
					}
					v56 = int32(3)
					v58 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51<<(uint(v56)%32))), 16007296, 8)))
					v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(v56)%32))), 16007296, 8)))
					v65 = base.F64_add(base.F64_mul(v49, v58), base.F64_div(float64(-1), v63))
					v66 = float64(1.7976931348623157e+308)
					if base.F64_lt(v65, v66) != 0 {
						v69 = v65
					} else {
						v69 = v66
					}
					if base.F64_eq(base.F64_abs(v12), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
						v80 = v69
						v81 = v12
					} else {
						v73 = base.F64_floor(v12)
						v80 = v69
						v81 = base.F64_add(v73, base.F64_div(base.F64_nearest(base.F64_mul(base.F64_sub(v12, v73), v63)), v63))
					}
				}
				v87 = base.F64_neg(v80)
				if base.F64_lt(v81, v87) != 0 {
					v97 = v87
					F__ZNK5Field11set_warningEji(m, l0, int32(1264))
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
						return int32(0)
					} else {
						v121 = v97
						v122 = int32(1)
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8))) = v121
						return v122
					}
				} else {
					v89 = int32(0)
					if base.F64_lt(v80, v81) == v89 {
						v121 = v81
						v122 = v89
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8))) = v121
						return v122
					} else {
						v97 = v80
						F__ZNK5Field11set_warningEji(m, l0, int32(1264))
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							v121 = v97
							v122 = int32(1)
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8))) = v121
							return v122
						}
					}
				}
			}
		} else {
			if v14 != 0 {
				v24 = int32(39)
			} else {
				v24 = v15
			}
			v26 = v24 & int32(65535)
			if base.Ui32(int32(30)) < base.Ui32(v26) {
				v80 = float64(1.7976931348623157e+308)
				v81 = v12
			} else {
				v29 = float64(1)
				v30 = v16 - v26
				if base.Ui32(int32(309)) <= base.Ui32(v30) {
					v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16009760, 0, 8)))
					v36 = v29
					v38 = v30
					for {
						v43 = base.F64_mul(v34, v36)
						v44 = int32(308)
						v45 = v38 - v44
						if base.Ui32(v44) < base.Ui32(v45) {
							v36 = v43
							v38 = v45
							continue
						} else {
							break
						}
						break
					}
					v49 = v43
					v51 = v45
				} else {
					v49 = v29
					v51 = v30
				}
				v56 = int32(3)
				v58 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51<<(uint(v56)%32))), 16007296, 8)))
				v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(v56)%32))), 16007296, 8)))
				v65 = base.F64_add(base.F64_mul(v49, v58), base.F64_div(float64(-1), v63))
				v66 = float64(1.7976931348623157e+308)
				if base.F64_lt(v65, v66) != 0 {
					v69 = v65
				} else {
					v69 = v66
				}
				if base.F64_eq(base.F64_abs(v12), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
					v80 = v69
					v81 = v12
				} else {
					v73 = base.F64_floor(v12)
					v80 = v69
					v81 = base.F64_add(v73, base.F64_div(base.F64_nearest(base.F64_mul(base.F64_sub(v12, v73), v63)), v63))
				}
			}
			v87 = base.F64_neg(v80)
			if base.F64_lt(v81, v87) != 0 {
				v97 = v87
				F__ZNK5Field11set_warningEji(m, l0, int32(1264))
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					return int32(0)
				} else {
					v121 = v97
					v122 = int32(1)
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8))) = v121
					return v122
				}
			} else {
				v89 = int32(0)
				if base.F64_lt(v80, v81) == v89 {
					v121 = v81
					v122 = v89
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8))) = v121
					return v122
				} else {
					v97 = v80
					F__ZNK5Field11set_warningEji(m, l0, int32(1264))
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
						return int32(0)
					} else {
						v121 = v97
						v122 = int32(1)
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8))) = v121
						return v122
					}
				}
			}
		}
	} else {
		v107 = int32(1)
		F__ZNK5Field11set_warningEji(m, l0, int32(1264))
		mBase = m.M
		v110 = m.ExcPending
		if v110 != 0 {
			return int32(0)
		} else {
			v111 = float64(0)
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v112 == int32(0) {
				v121 = v111
				v122 = v107
			} else {
				v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
				v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
				v117 = v115 | v116
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v117)
				v121 = v111
				v122 = v107
			}
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8))) = v121
			return v122
		}
	}
}
func F__ZN12Field_double7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	var v8 float64
	_ = v8
	var v11 int64
	_ = v11
	var v20 int64
	_ = v20
	var v25 int64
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
	var v33 float64
	_ = v33
	var v34 int32
	_ = v34
	var v35 float64
	_ = v35
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
	v8 = base.F64_nearest(v7)
	if base.F64_le(v8, float64(-9.223372036854776e+18)) != 0 {
		v11 = int64(-9223372036854775807 - 1)
		if base.F64_lt(v8, float64(-9.223372036854776e+18)) != 0 {
			v25 = v11
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v26 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
				v34 = v27
				v35 = v7
			} else {
				v28 = m.G1
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(372))), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
				v34 = v31
				v35 = v33
			}
			F__ZN12Value_source28Converter_double_to_longlong12push_warningEP3THDdb(m, v34, v35, int32(0))
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int64(0)
			} else {
				v43 = v25
				return v43
			}
		} else {
			v43 = v11
			return v43
		}
	} else {
		if base.F64_ge(v8, float64(9.223372036854776e+18)) == int32(0) {
			return base.I64_trunc_sat_f64_s(v8)
		} else {
			v20 = int64(9223372036854775807)
			if base.F64_gt(v8, float64(9.223372036854776e+18)) == int32(0) {
				v43 = v20
				return v43
			} else {
				v25 = v20
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v26 != 0 {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
					v34 = v27
					v35 = v7
				} else {
					v28 = m.G1
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(372))), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
					v34 = v31
					v35 = v33
				}
				F__ZN12Value_source28Converter_double_to_longlong12push_warningEP3THDdb(m, v34, v35, int32(0))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int64(0)
				} else {
					v43 = v25
					return v43
				}
			}
		}
	}
}
func F__ZN12Field_string11sort_stringEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
		v19 = v14
	} else {
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
		v19 = v18
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1883, 1))))
	if v23&int32(128) != 0 {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4)))
		v28 = base.I32_div_u_s(v20, v27)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
		v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int32) int32)(m, v21, v22, v20+v22, v28)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return
		} else {
			v37 = v31
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 4)))
			v44 = base.I32_div_u_s(v42, v43)
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 108, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
			m.T0[v48].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v11+int32(4), v40, l1, l2, v41*v44, v22, v37, int32(192))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return
			} else {
				v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
				if v51&int32(2) != 0 {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v54 != 0 {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
						v60 = v55
					} else {
						v56 = m.G1
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
						v60 = v59
					}
					v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16536, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16536, 8))) = v61 + int64(1)
				} else {
				}
				m.G0 = v11 + int32(16)
				return
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
		v35 = m.T0[v34].(func(*base.Module, int32, int32, int32) int32)(m, v21, v22, v20)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			v37 = v35
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 4)))
			v44 = base.I32_div_u_s(v42, v43)
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 108, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
			m.T0[v48].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v11+int32(4), v40, l1, l2, v41*v44, v22, v37, int32(192))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return
			} else {
				v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
				if v51&int32(2) != 0 {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v54 != 0 {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
						v60 = v55
					} else {
						v56 = m.G1
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
						v60 = v59
					}
					v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16536, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16536, 8))) = v61 + int64(1)
				} else {
				}
				m.G0 = v11 + int32(16)
				return
			}
		}
	}
}
func F__ZN12Field_vector5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v23 int32
	_ = v23
	v3 = l2
	v5 = m.G0
	v7 = v5 - int32(544)
	m.G0 = v7
	v10 = v7 + int32(8)
	base.MemoryFill(m, v10, int32(0), int32(516))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 536, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 528, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(16060548)
	F__ZN12Field_vector18report_wrong_valueERK7ErrConv(m, l0, v10)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(544)
		return int32(1)
	}
}
