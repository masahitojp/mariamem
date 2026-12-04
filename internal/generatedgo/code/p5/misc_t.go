package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___tan(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 float64
	_ = v23
	var v27 float64
	_ = v27
	var v28 float64
	_ = v28
	var v29 int32
	_ = v29
	var v30 float64
	_ = v30
	var v31 float64
	_ = v31
	var v34 float64
	_ = v34
	var v73 float64
	_ = v73
	var v74 float64
	_ = v74
	var v77 int32
	_ = v77
	var v81 float64
	_ = v81
	var v86 float64
	_ = v86
	var v88 float64
	_ = v88
	var v90 float64
	_ = v90
	var v93 float64
	_ = v93
	var v95 int64
	_ = v95
	var v97 float64
	_ = v97
	var v101 float64
	_ = v101
	var v113 float64
	_ = v113
	v7 = int32(0)
	v9 = base.I64_reinterpret_f64(l0)
	v13 = base.B2i32(base.Ui64(v9&int64(9223372002495037440)) < base.Ui64(int64(4604249089280835585)))
	if v13 == v7 {
		v22 = base.B2i32(int64(0) <= v9)
		if int64(0) <= v9 {
			v23 = l1
		} else {
			v23 = base.F64_neg(l1)
		}
		v27 = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), v23))
		v28 = float64(0)
		v29 = v22
	} else {
		v27 = l0
		v28 = l1
		v29 = v7
	}
	v30 = base.F64_mul(v27, v27)
	v31 = base.F64_mul(v27, v30)
	v34 = base.F64_mul(v30, v30)
	v73 = base.F64_add(base.F64_mul(v31, float64(0.3333333333333341)), base.F64_add(base.F64_mul(v30, base.F64_add(base.F64_mul(v31, base.F64_add(base.F64_add(base.F64_mul(v34, base.F64_add(base.F64_mul(v34, base.F64_add(base.F64_mul(v34, base.F64_add(base.F64_mul(v34, base.F64_add(base.F64_mul(v34, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(v30, base.F64_add(base.F64_mul(v34, base.F64_add(base.F64_mul(v34, base.F64_add(base.F64_mul(v34, base.F64_add(base.F64_mul(v34, base.F64_add(base.F64_mul(v34, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), v28)), v28))
	v74 = base.F64_add(v27, v73)
	if v13 == int32(0) {
		v77 = int32(1)
		v81 = base.F64_convert_i32_s(v77 - l2<<(uint(v77)%32))
		v86 = base.F64_add(v27, base.F64_sub(v73, base.F64_div(base.F64_mul(v74, v74), base.F64_add(v74, v81))))
		v88 = base.F64_sub(v81, base.F64_add(v86, v86))
		if v29 != 0 {
			v90 = v88
		} else {
			v90 = base.F64_neg(v88)
		}
		return v90
	} else {
		if l2 != 0 {
			v93 = base.F64_div(float64(-1), v74)
			v95 = int64(-4294967296)
			v97 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v93) & v95)
			v101 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v74) & v95)
			v113 = base.F64_add(base.F64_mul(v93, base.F64_add(base.F64_mul(v97, base.F64_sub(v73, base.F64_sub(v101, v27))), base.F64_add(base.F64_mul(v97, v101), float64(1)))), v97)
		} else {
			v113 = v74
		}
		return v113
	}
}
func F___towlower_l(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v117 int32
	_ = v117
	v2 = int32(0)
	if base.Ui32(int32(131071)) < base.Ui32(l0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v117
L2:
	;
	v117 = l0
	goto L1
L3:
	;
	v12 = int32(255)
	v13 = l0 & v12
	v14 = int32(3)
	v15 = base.I32_div_u_s(v13, v14)
	v21 = int32(2)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((l0-v15*v14)&v12<<(uint(v21)%32))), 16489312, 4)))
	v24 = int32(8)
	v25 = int32(base.Ui32(l0) >> (uint(v24) % 32))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16490688, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26*int32(86)+v15)), 16490688, 1))))
	v35 = base.I32_rem_u_s(int32(base.Ui32(v23*v30)>>(uint(int32(11))%32)), int32(6))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16493360, 1))))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v35+v36)<<(uint(v21)%32))), 16489328, 4)))
	v42 = v40 >> (uint(v24) % 32)
	v44 = v40 & v12
	if base.Ui32(v44) <= base.Ui32(int32(1)) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v117 = v42&(int32(0)-(v2^v44)) + l0
	goto L1
L5:
	;
	goto L6
L6:
	;
	v53 = v42 & int32(255)
	if v53 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v60 = v53
	v61 = int32(base.Ui32(v42) >> (uint(int32(8)) % 32))
	goto L8
L8:
	;
	v67 = int32(1)
	v68 = int32(base.Ui32(v60) >> (uint(v67) % 32))
	v69 = v68 + v61
	v71 = v69 << (uint(v67) % 32)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16490288, 1))))
	if v72 == v13 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L2
L10:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(16490288))), 1, 1))))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76<<(uint(int32(2))%32))), 16489328, 4)))
	v81 = v79 & int32(255)
	if base.Ui32(v81) <= base.Ui32(int32(1)) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v95 = base.B2i32(base.Ui32(v13) < base.Ui32(v72))
	if base.Ui32(v13) < base.Ui32(v72) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v117 = (int32(0)-(v2^v81))&(v79>>(uint(int32(8))%32)) + l0
	goto L1
L14:
	;
	goto L15
L15:
	;
	goto L17
L17:
	;
	goto L18
L18:
	;
	v117 = int32(1) + l0
	goto L1
L19:
	;
	v96 = v61
	goto L21
L20:
	;
	v96 = v69
	goto L21
L21:
	;
	if base.Ui32(v13) < base.Ui32(v72) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v98 = v68
	goto L24
L23:
	;
	v98 = v60 - v68
	goto L24
L24:
	;
	if v98 != 0 {
		v60 = v98
		v61 = v96
		goto L8
	} else {
		goto L25
	}
L25:
	;
	goto L9
}
func F___tzset(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	v1 = int32(18972736)
	F___lock(m, v1)
	mBase = m.M
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18972736, 0, 4)))
	if int32(0) <= v5 {
	} else {
		for {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18972736, 0, 4)))
			v14 = base.AtomicRmwCmpxchg32(m, v1, int32(0), v10, v10+int32(2147483647))
			if v10 != v14 {
				continue
			} else {
				break
			}
			break
		}
		if v10 == int32(-2147483647) {
		} else {
			F___wasilibc_futex_wake_wasix(m, v1, int32(1))
			mBase = m.M
		}
	}
	return
}
func F_toupper(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	if base.Ui32(l0-int32(97)) < base.Ui32(int32(26)) {
		v8 = l0 & int32(95)
	} else {
		v8 = l0
	}
	return v8
}
func F_tprint(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	if l0 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		v11 = F_vfprintf(m, l0, l1, v10)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			m.G0 = v7 + int32(16)
			return
		}
	} else {
		m.G0 = v7 + int32(16)
		return
	}
}
func F_type_and_offset_read_num(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	v6 = int32(1)
	switch l3 - v6 {
	case 0:
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v23 = v9
		v24 = int32(31)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23&int32(7) + int32(1)
		v31 = int32(base.Ui32(v23) >> (uint(int32(3)) % 32))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v31
		v35 = base.B2i32(base.Ui32(v24) <= base.Ui32(v31))
	case 1:
		v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
		v23 = v11
		v24 = int32(8191)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23&int32(7) + int32(1)
		v31 = int32(base.Ui32(v23) >> (uint(int32(3)) % 32))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v31
		v35 = base.B2i32(base.Ui32(v24) <= base.Ui32(v31))
	case 2:
		v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(2))), 0, 1))))
		v23 = v13 | v16<<(uint(int32(16))%32)
		v24 = int32(2097151)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23&int32(7) + int32(1)
		v31 = int32(base.Ui32(v23) >> (uint(int32(3)) % 32))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v31
		v35 = base.B2i32(base.Ui32(v24) <= base.Ui32(v31))
	case 3:
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v23 = v21
		v24 = int32(536870911)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23&int32(7) + int32(1)
		v31 = int32(base.Ui32(v23) >> (uint(int32(3)) % 32))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v31
		v35 = base.B2i32(base.Ui32(v24) <= base.Ui32(v31))
	default:
		v35 = v6
	}
	return v35
}
