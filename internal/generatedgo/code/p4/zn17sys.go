package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Sys_var_timestamp14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 float64
	_ = v11
	var v14 int64
	_ = v14
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v100 int64
	_ = v100
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v7 == int32(0) {
		v105 = int64(0)
		v108 = int32(7424)
	} else {
		v11 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		v14 = base.I64_trunc_sat_f64_u(base.F64_mul(v11, float64(1e+06)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7424, 8))) = v14
		if v14 != int64(0) {
			v18 = int64(1000000)
			v19 = base.I64_div_u_s(v14, v18)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4))) = uint32(v19)
			v77 = base.I32_wrap_i64(v14 - v19*v18)
		} else {
			v28 = m.G0
			v29 = int32(16)
			v30 = v28 - v29
			m.G0 = v30
			v33 = F___clock_gettime(m, int32(0), v30)
			mBase = m.M
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
			v35 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))))
			m.G0 = v30 + v29
			v42 = base.I64_div_u_s(v35, int64(1000))
			v43 = v34*int64(1000000) + v42
			v44 = int64(1000000)
			v45 = base.I64_div_u_s(v43, v44)
			v49 = base.I32_wrap_i64(v43 - v45*v44)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10664, 4)))
			v51 = base.I32_wrap_i64(v45)
			if v50 < v51 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v49
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10664, 4))) = v51
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10656, 8))) = v43
				v73 = v51
				v74 = v49
			} else {
				if v51 == v50 {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4)))
					if base.Ui32(v54) < base.Ui32(v49) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10664, 4))) = v51
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10656, 8))) = v43
						v73 = v51
						v74 = v49
					} else {
						v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10656, 8)))
						if base.Ui64(v56) <= base.Ui64(v43) {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4)))
							if base.Ui32(v61) <= base.Ui32(int32(999998)) {
								v65 = v61 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v65
								v73 = v50
								v74 = v65
							} else {
								v67 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v67
								v71 = v50 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10664, 4))) = v71
								v73 = v71
								v74 = v67
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10664, 4))) = v51
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10656, 8))) = v43
							v73 = v51
							v74 = v49
						}
					}
				} else {
					v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10656, 8)))
					if base.Ui64(v56) <= base.Ui64(v43) {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4)))
						if base.Ui32(v61) <= base.Ui32(int32(999998)) {
							v65 = v61 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v65
							v73 = v50
							v74 = v65
						} else {
							v67 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v67
							v71 = v50 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10664, 4))) = v71
							v73 = v71
							v74 = v67
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10664, 4))) = v51
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10656, 8))) = v43
						v73 = v51
						v74 = v49
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4))) = v73
			v77 = v74
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7420, 4))) = v77
		v85 = m.G0
		v86 = int32(16)
		v87 = v85 - v86
		m.G0 = v87
		v90 = F___clock_gettime(m, int32(1), v87)
		mBase = m.M
		v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
		v92 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4))))
		m.G0 = v87 + v86
		v100 = base.I64_div_u_s(v92+v91*int64(1000000000), int64(1000))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7456, 8))) = v100
		v105 = v100
		v108 = int32(7448)
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+l1)), 0, 8))) = v105
	return int32(0)
}
