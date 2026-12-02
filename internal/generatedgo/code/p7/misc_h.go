package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_HmacKeyHashUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v87 int32
	_ = v87
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v91 int32
	_ = v91
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v95 int32
	_ = v95
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	switch l0 - int32(3) {
	case 0:
		v7 = int32(64)
		v13 = m.G0
		v15 = v13 - int32(16)
		m.G0 = v15
		v17 = int32(-173)
		if l1 == int32(0) {
			v125 = v17
		} else {
			if l2 == int32(0) {
				v125 = v17
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if base.Ui32(int32(63)) < base.Ui32(v25) {
					v125 = int32(-132)
				} else {
					v28 = int32(0)
					if l2|v7 == v28 {
						v125 = v28
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v33 = v32 + v7
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v33
						if base.Ui32(v33) < base.Ui32(v32) {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v36 + int32(1)
						} else {
						}
						v41 = l1 + int32(12)
						if v25 == int32(0) {
							v69 = l2
							v70 = v7
						} else {
							v47 = int32(64) - v25
							if base.Ui32(v47) <= base.Ui32(v7) {
								v49 = int32(-1)
							} else {
								v49 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v49
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
							v57 = v51&v47 | v7&(v53^int32(-1))
							if v57 != 0 {
								base.MemoryCopy(m, v41+v25, l2, v57)
							} else {
							}
							v60 = v57 + v25
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v60
							v62 = v7 - v57
							v63 = l2 + v57
							if v60 != int32(64) {
								v69 = v63
								v70 = v62
							} else {
								F_Transform_1(m, l1, v41)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
								v69 = v63
								v70 = v62
							}
						}
						if base.Ui32(int32(64)) <= base.Ui32(v70) {
							v76 = v69
							v77 = v70
							for {
								v83 = int32(48)
								v87 = int32(32)
								v91 = int32(16)
								v95 = int32(0)
								base.Simd_p_fx23(m, v76, v41)
								F_Transform_1(m, l1, v41)
								mBase = m.M
								v100 = int32(-64)
								v101 = v76 - v100
								v103 = v77 + v100
								if base.Ui32(int32(63)) < base.Ui32(v103) {
									v76 = v101
									v77 = v103
									continue
								} else {
									break
								}
								break
							}
							v107 = v101
							v108 = v103
						} else {
							v107 = v69
							v108 = v70
						}
						if v108 == int32(0) {
							v125 = v28
						} else {
							if v108 != 0 {
								base.MemoryCopy(m, v41, v107, v108)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v108
							v125 = v28
						}
					}
				}
			}
		}
		m.G0 = v15 + int32(16)
		return v125
	case 1:
		v131 = F_wc_ShaUpdate(m, l1, l2, int32(64))
		mBase = m.M
		return v131
	case 2:
		v134 = F_wc_Sha256Update(m, l1, l2, int32(64))
		mBase = m.M
		return v134
	case 3:
		v137 = F_wc_Sha256Update(m, l1, l2, int32(64))
		mBase = m.M
		return v137
	case 4:
		v140 = F_wc_Sha512Update(m, l1, l2, int32(128))
		mBase = m.M
		return v140
	case 5:
		v143 = F_wc_Sha512Update(m, l1, l2, int32(128))
		mBase = m.M
		v144 = v143
		return v144
	default:
		v144 = int32(0)
		return v144
	}
}
func F_history_state_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	F_my_free(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L6
	} else {
		goto L9
	}
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	F_my_free(m, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	if v8 != 0 {
		v6 = v8
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	return
}
func F_hypot(m *base.Module, l0 float64, l1 float64) float64 {
	var v12 float64
	_ = v12
	var v13 float64
	_ = v13
	var v16 int32
	_ = v16
	var v17 float64
	_ = v17
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v23 float64
	_ = v23
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v42 float64
	_ = v42
	var v50 float64
	_ = v50
	var v55 float64
	_ = v55
	var v56 float64
	_ = v56
	var v57 float64
	_ = v57
	var v58 float64
	_ = v58
	var v59 float64
	_ = v59
	var v60 float64
	_ = v60
	var v61 float64
	_ = v61
	var v63 float64
	_ = v63
	var v64 float64
	_ = v64
	var v73 float64
	_ = v73
	var v75 float64
	_ = v75
	var v76 float64
	_ = v76
	var v97 float64
	_ = v97
	v12 = base.F64_abs(l0)
	v13 = base.F64_abs(l1)
	v16 = base.B2i32(base.Ui64(base.I64_reinterpret_f64(v12)) < base.Ui64(base.I64_reinterpret_f64(v13)))
	if base.Ui64(base.I64_reinterpret_f64(v12)) < base.Ui64(base.I64_reinterpret_f64(v13)) {
		v17 = v12
	} else {
		v17 = v13
	}
	v18 = base.I64_reinterpret_f64(v17)
	v20 = int64(base.Ui64(v18) >> (uint(int64(52)) % 64))
	if v20 != int64(2047) {
		if base.Ui64(base.I64_reinterpret_f64(v12)) < base.Ui64(base.I64_reinterpret_f64(v13)) {
			v23 = v13
		} else {
			v23 = v12
		}
		if v18 == int64(0) {
			return v23
		} else {
			v27 = base.I64_reinterpret_f64(v23)
			v29 = int64(base.Ui64(v27) >> (uint(int64(52)) % 64))
			if v29 == int64(2047) {
				return v23
			} else {
				if int32(65) <= base.I32_wrap_i64(v29)-base.I32_wrap_i64(v20) {
					return base.F64_add(v12, v13)
				} else {
					if base.Ui64(int64(6908521828386340864)) <= base.Ui64(v27) {
						v42 = float64(1.90109156629516e-211)
						v55 = base.F64_mul(v23, v42)
						v56 = base.F64_mul(v17, v42)
						v57 = float64(5.260135901548374e+210)
					} else {
						if base.Ui64(int64(2580562586483294207)) < base.Ui64(v18) {
							v55 = v23
							v56 = v17
							v57 = float64(1)
						} else {
							v50 = float64(5.260135901548374e+210)
							v55 = base.F64_mul(v23, v50)
							v56 = base.F64_mul(v17, v50)
							v57 = float64(1.90109156629516e-211)
						}
					}
					v58 = base.F64_mul(v55, v55)
					v59 = base.F64_mul(v56, v56)
					v60 = float64(1.34217729e+08)
					v61 = base.F64_mul(v56, v60)
					v63 = base.F64_add(v61, base.F64_sub(v56, v61))
					v64 = base.F64_sub(v56, v63)
					v73 = base.F64_mul(v55, v60)
					v75 = base.F64_add(v73, base.F64_sub(v55, v73))
					v76 = base.F64_sub(v55, v75)
					v97 = base.F64_mul(v57, base.F64_sqrt(base.F64_add(v58, base.F64_add(v59, base.F64_add(base.F64_add(base.F64_mul(v64, v64), base.F64_add(base.F64_mul(base.F64_add(v63, v63), v64), base.F64_sub(base.F64_mul(v63, v63), v59))), base.F64_add(base.F64_mul(v76, v76), base.F64_add(base.F64_mul(base.F64_add(v75, v75), v76), base.F64_sub(base.F64_mul(v75, v75), v58))))))))
					return v97
				}
			}
		}
	} else {
		v97 = v17
		return v97
	}
}
