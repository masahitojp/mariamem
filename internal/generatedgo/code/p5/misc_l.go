package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"math"
	"unsafe"
)

func F___letf2(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var v8 int32
	_ = v8
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	v8 = int32(1)
	v12 = l1 & int64(9223372036854775807)
	v13 = int64(9223090561878065152)
	if v12 == v13 {
		v17 = base.B2i32(l0 != int64(0))
	} else {
		v17 = base.B2i32(base.Ui64(v13) < base.Ui64(v12))
	}
	if v17 != 0 {
		v60 = v8
		return v60
	} else {
		v21 = l3 & int64(9223372036854775807)
		v22 = int64(9223090561878065152)
		if v21 == v22 {
			v26 = base.B2i32(l2 != int64(0))
		} else {
			v26 = base.B2i32(base.Ui64(v22) < base.Ui64(v21))
		}
		if v26 != 0 {
			v60 = v8
			return v60
		} else {
			if l0|l2|(v12|v21) == int64(0) {
				return int32(0)
			} else {
				if int64(0) <= l1&l3 {
					if l1 == l3 {
						v40 = base.B2i32(base.Ui64(l0) < base.Ui64(l2))
					} else {
						v40 = base.B2i32(l1 < l3)
					}
					if v40 != 0 {
						return int32(-1)
					} else {
						return base.B2i32(l0^l2|(l1^l3) != int64(0))
					}
				} else {
					if l1 == l3 {
						v52 = base.B2i32(base.Ui64(l2) < base.Ui64(l0))
					} else {
						v52 = base.B2i32(l3 < l1)
					}
					if v52 != 0 {
						return int32(-1)
					} else {
						v60 = base.B2i32(l0^l2|(l1^l3) != int64(0))
						return v60
					}
				}
			}
		}
	}
}
func F_log(m *base.Module, l0 float64) float64 {
	mBase := m.M
	_ = mBase
	var v11 int64
	_ = v11
	var v17 float64
	_ = v17
	var v19 float64
	_ = v19
	var v21 float64
	_ = v21
	var v24 float64
	_ = v24
	var v25 float64
	_ = v25
	var v26 float64
	_ = v26
	var v27 float64
	_ = v27
	var v28 float64
	_ = v28
	var v30 float64
	_ = v30
	var v33 float64
	_ = v33
	var v36 float64
	_ = v36
	var v39 float64
	_ = v39
	var v45 float64
	_ = v45
	var v48 float64
	_ = v48
	var v51 float64
	_ = v51
	var v57 float64
	_ = v57
	var v60 float64
	_ = v60
	var v63 float64
	_ = v63
	var v80 int32
	_ = v80
	var v91 int32
	_ = v91
	var v100 float64
	_ = v100
	var v108 int64
	_ = v108
	var v110 int64
	_ = v110
	var v114 float64
	_ = v114
	var v116 float64
	_ = v116
	var v124 int32
	_ = v124
	var v125 float64
	_ = v125
	var v126 float64
	_ = v126
	var v127 float64
	_ = v127
	var v132 float64
	_ = v132
	var v134 float64
	_ = v134
	var v136 float64
	_ = v136
	var v137 float64
	_ = v137
	var v138 float64
	_ = v138
	var v141 float64
	_ = v141
	var v144 float64
	_ = v144
	var v148 float64
	_ = v148
	var v151 float64
	_ = v151
	var v156 float64
	_ = v156
	var v159 float64
	_ = v159
	var v167 float64
	_ = v167
	v11 = base.I64_reinterpret_f64(l0)
	if base.Ui64(v11-int64(4606619468846596096)) <= base.Ui64(int64(854320534781951)) {
		v17 = base.F64_add(l0, float64(-1))
		v19 = base.F64_mul(v17, float64(1.34217728e+08))
		v21 = base.F64_sub(base.F64_add(v17, v19), v19)
		v24 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949888, 0, 8)))
		v25 = base.F64_mul(base.F64_mul(v21, v21), v24)
		v26 = base.F64_add(v17, v25)
		v27 = base.F64_mul(v17, v17)
		v28 = base.F64_mul(v17, v27)
		v30 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949968, 0, 8)))
		v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949960, 0, 8)))
		v36 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949952, 0, 8)))
		v39 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949944, 0, 8)))
		v45 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949936, 0, 8)))
		v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949928, 0, 8)))
		v51 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949920, 0, 8)))
		v57 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949912, 0, 8)))
		v60 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949904, 0, 8)))
		v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949896, 0, 8)))
		return base.F64_add(v26, base.F64_add(base.F64_mul(v28, base.F64_add(base.F64_mul(v28, base.F64_add(base.F64_mul(v28, base.F64_add(base.F64_mul(v28, v30), base.F64_add(base.F64_mul(v27, v33), base.F64_add(base.F64_mul(v17, v36), v39)))), base.F64_add(base.F64_mul(v27, v45), base.F64_add(base.F64_mul(v17, v48), v51)))), base.F64_add(base.F64_mul(v27, v57), base.F64_add(base.F64_mul(v17, v60), v63)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(v17, v21), v24), base.F64_add(v17, v21)), base.F64_add(v25, base.F64_sub(v17, v26)))))
	} else {
		v80 = base.I32_wrap_i64(int64(base.Ui64(v11) >> (uint(int64(48)) % 64)))
		if base.Ui32(v80-int32(32752)) <= base.Ui32(int32(-32737)) {
			if base.F64_eq(l0, float64(0)) != 0 {
				return math.Float64frombits(uint64(0xfff0000000000000))
			} else {
				if v11 == int64(9218868437227405312) {
					v167 = l0
					return v167
				} else {
					v91 = int32(32752)
					if base.B2i32(v80&v91 != v91)&base.B2i32(int64(0) <= v11) == int32(0) {
						v100 = base.F64_sub(l0, l0)
						return base.F64_div(v100, v100)
					} else {
						v108 = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - int64(234187180623265792)
						v110 = v108 - int64(4604367669032910848)
						v114 = base.F64_convert_i32_s(base.I32_wrap_i64(v110 >> (uint(int64(52)) % 64)))
						v116 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949832, 0, 8)))
						v124 = base.I32_wrap_i64(int64(base.Ui64(v110)>>(uint(int64(45))%64))) & int32(127) << (uint(int32(4)) % 32)
						v125 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 15949984, 8)))
						v126 = base.F64_add(base.F64_mul(v114, v116), v125)
						v127 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 15949976, 8)))
						v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 15952024, 8)))
						v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 15952032, 8)))
						v136 = base.F64_mul(v127, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(v108-v110&int64(-4503599627370496)), v132), v134))
						v137 = base.F64_add(v126, v136)
						v138 = base.F64_mul(v136, v136)
						v141 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949880, 0, 8)))
						v144 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949872, 0, 8)))
						v148 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949864, 0, 8)))
						v151 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949856, 0, 8)))
						v156 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949848, 0, 8)))
						v159 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949840, 0, 8)))
						v167 = base.F64_add(v137, base.F64_add(base.F64_mul(base.F64_mul(v136, v138), base.F64_add(base.F64_mul(v138, base.F64_add(base.F64_mul(v136, v141), v144)), base.F64_add(base.F64_mul(v136, v148), v151))), base.F64_add(base.F64_mul(v138, v156), base.F64_add(base.F64_mul(v114, v159), base.F64_add(v136, base.F64_sub(v126, v137))))))
						return v167
					}
				}
			}
		} else {
			v108 = v11
			v110 = v108 - int64(4604367669032910848)
			v114 = base.F64_convert_i32_s(base.I32_wrap_i64(v110 >> (uint(int64(52)) % 64)))
			v116 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949832, 0, 8)))
			v124 = base.I32_wrap_i64(int64(base.Ui64(v110)>>(uint(int64(45))%64))) & int32(127) << (uint(int32(4)) % 32)
			v125 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 15949984, 8)))
			v126 = base.F64_add(base.F64_mul(v114, v116), v125)
			v127 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 15949976, 8)))
			v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 15952024, 8)))
			v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 15952032, 8)))
			v136 = base.F64_mul(v127, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(v108-v110&int64(-4503599627370496)), v132), v134))
			v137 = base.F64_add(v126, v136)
			v138 = base.F64_mul(v136, v136)
			v141 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949880, 0, 8)))
			v144 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949872, 0, 8)))
			v148 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949864, 0, 8)))
			v151 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949856, 0, 8)))
			v156 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949848, 0, 8)))
			v159 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15949840, 0, 8)))
			v167 = base.F64_add(v137, base.F64_add(base.F64_mul(base.F64_mul(v136, v138), base.F64_add(base.F64_mul(v138, base.F64_add(base.F64_mul(v136, v141), v144)), base.F64_add(base.F64_mul(v136, v148), v151))), base.F64_add(base.F64_mul(v138, v156), base.F64_add(base.F64_mul(v114, v159), base.F64_add(v136, base.F64_sub(v126, v137))))))
			return v167
		}
	}
}
