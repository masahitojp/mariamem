package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_fe_add(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	var v8 int32
	_ = v8
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v12 int32
	_ = v12
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	v8 = int32(0)
	v9, v9__h = base.Simd_p_v128_load_rng(m, l2, v8, int32(0), int32(32))
	v11, v11__h = base.Simd_p_v128_load_rng(m, l1, v8, int32(0), int32(32))
	v12 = int32(16)
	v13, v13__h = base.Simd_p_v128_load_nc(m, l2, v12)
	v15, v15__h = base.Simd_p_v128_load_nc(m, l1, v12)
	v16 = int32(32)
	v17, v17__h = base.Simd_p_v128_load64_zero(m, l2, v16)
	v19, v19__h = base.Simd_p_v128_load64_zero(m, l1, v16)
	__sv1, __sv1__h = base.Simd_p_i32x4_add(v17, v17__h, v19, v19__h)
	base.Simd_p_v128_store64_lane(m, l0, v16, v8, __sv1, __sv1__h)
	base.Simd_p_fx241(m, l0, v13, v13__h, v15, v15__h, v9, v9__h, v11, v11__h)
	return
}
func F_fe_mul121666(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v62 int64
	_ = v62
	var v64 int64
	_ = v64
	var v67 int64
	_ = v67
	var v71 int64
	_ = v71
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v84 int64
	_ = v84
	var v86 int64
	_ = v86
	var v89 int64
	_ = v89
	var v93 int64
	_ = v93
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v106 int64
	_ = v106
	var v108 int64
	_ = v108
	var v111 int64
	_ = v111
	var v115 int64
	_ = v115
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	v15 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
	v16 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))))
	v17 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))))
	v18 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
	v19 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v20 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v21 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v22 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
	v23 = int64(121666)
	v24 = v22 * v23
	v25 = int64(16777216)
	v26 = v24 + v25
	v27 = int64(4261412864)
	v30 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v33 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
	v35 = v33 * v23
	v37 = v35 + v25
	v38 = int64(25)
	v40 = v30*v23 + v37>>(uint(v38)%64)
	v41 = int64(33554432)
	v42 = v40 + v41
	v43 = int64(26)
	v45 = v24 - v26&v27 + int64(base.Ui64(v42)>>(uint(v43)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = uint32(v45)
	v47 = int64(4227858432)
	v49 = v40 - v42&v47
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = uint32(v49)
	v57 = v20 * v23
	v59 = v57 + v25
	v62 = v21*v23 + v59>>(uint(v38)%64)
	v64 = v62 + v41
	v67 = v35 - v37&v27 + int64(base.Ui64(v64)>>(uint(v43)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = uint32(v67)
	v71 = v62 - v64&v47
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = uint32(v71)
	v79 = v18 * v23
	v81 = v79 + v25
	v84 = v19*v23 + v81>>(uint(v38)%64)
	v86 = v84 + v41
	v89 = v57 - v59&v27 + int64(base.Ui64(v86)>>(uint(v43)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v89)
	v93 = v84 - v86&v47
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = uint32(v93)
	v101 = v16 * v23
	v103 = v101 + v25
	v106 = v17*v23 + v103>>(uint(v38)%64)
	v108 = v106 + v41
	v111 = v79 - v81&v27 + int64(base.Ui64(v108)>>(uint(v43)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = uint32(v111)
	v115 = v106 - v108&v47
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = uint32(v115)
	v126 = v26>>(uint(v38)%64)*int64(19) + v15*v23
	v128 = v126 + v41
	v131 = v101 - v103&v27 + int64(base.Ui64(v128)>>(uint(v43)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = uint32(v131)
	v135 = v126 - v128&v47
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = uint32(v135)
	return
}
