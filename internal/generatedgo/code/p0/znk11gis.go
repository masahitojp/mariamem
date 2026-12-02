package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11Gis_polygon11centroid_xyEPdS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv2, __sv2__h, __sv3, __sv3__h, __sv5, __sv5__h, __sv6, __sv6__h uint64
	_, _, _, _, _, _, _, _ = __sv2, __sv2__h, __sv3, __sv3__h, __sv5, __sv5__h, __sv6, __sv6__h
	var __sa1 [2]uint64
	_ = __sa1
	var __sa4 [2]uint64
	_ = __sa4
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 float64
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 float64
	_ = v77
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v90 int32
	_ = v90
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v95 int32
	_ = v95
	var v103 float64
	_ = v103
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v106 float64
	_ = v106
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v121 float64
	_ = v121
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v134 float64
	_ = v134
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v154 float64
	_ = v154
	var v155, v155__h uint64
	_, _ = v155, v155__h
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v177 int32
	_ = v177
	v20 = int32(1)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = v21 + int32(4)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v24) < base.Ui32(v23) {
		v177 = v20
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v177
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v26 == int32(0) {
		v177 = v20
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v33 = v23
	v43, v43__h = 0x0, 0x0
	v45 = v26
	v46 = int32(1)
	v48 = float64(0)
	goto L4
L4:
	;
	v50 = v33 + int32(4)
	if base.Ui32(v24) < base.Ui32(v50) {
		v177 = v20
		goto L1
	} else {
		goto L6
	}
L5:
	;
	v159 = int32(0)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = base.Simd_p_f64x2_extract_lane(v155, v155__h, v159)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = base.Simd_p_f64x2_extract_lane(v155, v155__h, int32(1))
	v177 = v159
	goto L1
L6:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v52 == int32(0) {
		v177 = v20
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if base.Ui32(int32(base.Ui32(v24-v50)>>(uint(int32(4))%32))) < base.Ui32(v52) {
		v177 = v20
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v60 = v33 + int32(20)
	v62 = v52 - int32(1)
	if v62 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v134 = base.F64_abs(v121)
	if base.F64_gt(v134, float64(1e-10)) != 0 {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v66, v66__h = 0x0, 0x0
	v118 = v60
	v121 = float64(0)
	v123, v123__h = v66, v66__h
	v124, v124__h = v66, v66__h
	goto L9
L11:
	;
	goto L12
L12:
	;
	v68, v68__h = base.Simd_p_v128_load(m, v50, int32(0))
	v70, v70__h = 0x0, 0x0
	v71 = v62
	v74 = v60
	v77 = float64(0)
	v79, v79__h = v70, v70__h
	v80, v80__h = v70, v70__h
	v81, v81__h = v68, v68__h
	goto L13
L13:
	;
	v90 = int32(0)
	v91, v91__h = base.Simd_p_v128_load(m, v74, v90)
	v95 = int32(1)
	v103 = base.F64_sub(base.F64_mul(base.Simd_p_f64x2_extract_lane(v81, v81__h, v90), base.Simd_p_f64x2_extract_lane(v91, v91__h, v95)), base.F64_mul(base.Simd_p_f64x2_extract_lane(v91, v91__h, v90), base.Simd_p_f64x2_extract_lane(v81, v81__h, v95)))
	__sa1 = base.Simd_f64x2_relaxed_madd(base.Simd_p_pack(base.Simd_p_f64x2_add(v81, v81__h, v91, v91__h)), base.Simd_p_pack(base.Simd_p_f64x2_splat(v103)), [2]uint64{v79, v79__h})
	v105, v105__h = __sa1[0], __sa1[1]
	v106 = base.F64_add(v77, v103)
	v109, v109__h = base.Simd_p_f64x2_add(v80, v80__h, v91, v91__h)
	v111 = v71 - v95
	if v111 != 0 {
		v71 = v111
		v74 = v74 + int32(16)
		v77 = v106
		v79, v79__h = v105, v105__h
		v80, v80__h = v109, v109__h
		v81, v81__h = v91, v91__h
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v118 = v50 + v52<<(uint(int32(4))%32)
	v121 = v106
	v123, v123__h = v105, v105__h
	v124, v124__h = v109, v109__h
	goto L9
L15:
	;
	goto L14
L16:
	;
	__sv2, __sv2__h = base.Simd_p_f64x2_splat(v121)
	v144, v144__h = base.Simd_p_fx138(m, v123, v123__h, __sv2, __sv2__h, 0x4008000000000000, 0x4008000000000000)
	goto L18
L17:
	;
	__sv3, __sv3__h = base.Simd_p_f64x2_splat(base.F64_convert_i32_u(v62))
	v144, v144__h = base.Simd_p_f64x2_div(v124, v124__h, __sv3, __sv3__h)
	goto L18
L18:
	;
	if v46 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v158 = v45 - int32(1)
	if v158 != 0 {
		v33 = v118
		v43, v43__h = v155, v155__h
		v45 = v158
		v46 = int32(0)
		v48 = v154
		goto L4
	} else {
		goto L23
	}
L20:
	;
	v154 = v134
	v155, v155__h = v144, v144__h
	goto L19
L21:
	;
	goto L22
L22:
	;
	v154 = v48
	__sv5, __sv5__h = base.Simd_p_f64x2_splat(v134)
	__sa4 = base.Simd_f64x2_relaxed_madd(base.Simd_p_pack(base.Simd_p_f64x2_splat(v48)), [2]uint64{v43, v43__h}, base.Simd_p_pack(base.Simd_p_fx139(m, __sv5, __sv5__h, v144, v144__h)))
	__sv6, __sv6__h = base.Simd_p_f64x2_splat(base.F64_abs(base.F64_sub(v48, v134)))
	v155, v155__h = base.Simd_p_f64x2_div(__sa4[0], __sa4[1], __sv6, __sv6__h)
	goto L19
L23:
	;
	goto L5
}
