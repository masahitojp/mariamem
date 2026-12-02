package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"math"
	"unsafe"
)

func F__ZN11Field_float5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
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
					*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = base.F32_demote_f64(v121)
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
					v80 = float64(3.4028234663852886e+38)
					v81 = v12
				} else {
					v29 = float64(1)
					v30 = v16 - v26
					if base.Ui32(int32(309)) <= base.Ui32(v30) {
						v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16007632, 0, 8)))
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
					v58 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51<<(uint(v56)%32))), 16005168, 8)))
					v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(v56)%32))), 16005168, 8)))
					v65 = base.F64_add(base.F64_mul(v49, v58), base.F64_div(float64(-1), v63))
					v66 = float64(3.4028234663852886e+38)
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
						*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = base.F32_demote_f64(v121)
						return v122
					}
				} else {
					v89 = int32(0)
					if base.F64_lt(v80, v81) == v89 {
						v121 = v81
						v122 = v89
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = base.F32_demote_f64(v121)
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
							*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = base.F32_demote_f64(v121)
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
				v80 = float64(3.4028234663852886e+38)
				v81 = v12
			} else {
				v29 = float64(1)
				v30 = v16 - v26
				if base.Ui32(int32(309)) <= base.Ui32(v30) {
					v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 16007632, 0, 8)))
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
				v58 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51<<(uint(v56)%32))), 16005168, 8)))
				v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(v56)%32))), 16005168, 8)))
				v65 = base.F64_add(base.F64_mul(v49, v58), base.F64_div(float64(-1), v63))
				v66 = float64(3.4028234663852886e+38)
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
					*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = base.F32_demote_f64(v121)
					return v122
				}
			} else {
				v89 = int32(0)
				if base.F64_lt(v80, v81) == v89 {
					v121 = v81
					v122 = v89
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = base.F32_demote_f64(v121)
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
						*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = base.F32_demote_f64(v121)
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
			*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = base.F32_demote_f64(v121)
			return v122
		}
	}
}
