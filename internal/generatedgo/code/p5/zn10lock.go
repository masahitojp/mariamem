package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10lock_sys_t10hash_table6resizeEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 float64
	_ = v31
	var v39 int32
	_ = v39
	var v40 float64
	_ = v40
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int64
	_ = v140
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v225 int64
	_ = v225
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v22 = l1 + int32(100)
	v24 = int32(1)
	goto L2
L1:
	;
	v88 = base.I32_div_u_s(v86, int32(15))
	v92 = int32(-64)
	v95 = ((v86+v88)<<(uint(int32(2))%32) - v92) & v92
	v96 = F___wrap_posix_memalign(m, v13+int32(12), int32(64), v95)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L25
	} else {
		goto L26
	}
L2:
	;
	v29 = v24 << (uint(int32(1)) % 32)
	if base.Ui32(v29) < base.Ui32(v22) {
		v24 = v29
		goto L2
	} else {
		goto L4
	}
L3:
	;
	v31 = base.F64_convert_i32_u(v22)
	if base.F64_gt(base.F64_mul(base.F64_convert_i32_u(v24), float64(1.05)), v31) != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L3
L5:
	;
	v39 = base.I32_trunc_sat_f64_u(base.F64_mul(v31, float64(1.0412321)))
	goto L7
L6:
	;
	v39 = v22
	goto L7
L7:
	;
	v40 = base.F64_convert_i32_u(v39)
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(v29), float64(0.95)), v40) != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v48 = base.I32_trunc_sat_f64_u(base.F64_mul(v40, float64(1.1131347)))
	goto L10
L9:
	;
	v48 = v39
	goto L10
L10:
	;
	if base.Ui32(v29-int32(20)) < base.Ui32(v48) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v54 = v48 + int32(30)
	goto L13
L12:
	;
	v54 = v48
	goto L13
L13:
	;
	v58 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(v54), float64(1.0132677)))
	if base.Ui32(v58) < base.Ui32(int32(4)) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v86 = v58
	goto L1
L15:
	;
	goto L16
L16:
	;
	v62 = v58
	goto L17
L17:
	;
	v66 = int32(2)
	goto L20
L18:
	;
	v86 = int32(0)
	goto L1
L19:
	;
	v78 = v62 + int32(1)
	if base.Ui32(int32(3)) < base.Ui32(v78) {
		v62 = v78
		goto L17
	} else {
		goto L24
	}
L20:
	;
	v70 = base.I32_rem_u_s(v62, v66)
	if v70 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L21:
	;
	v86 = v62
	goto L1
L22:
	;
	v74 = v66 + int32(1)
	if base.Ui32(v74*v74) <= base.Ui32(v62) {
		v66 = v74
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	goto L18
L25:
	;
	return
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v96 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v100 = int32(0)
	goto L29
L28:
	;
	v100 = v99
	goto L29
L29:
	;
	if v95 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	base.MemoryFill(m, v100, int32(0), v95)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v108 = base.I32_div_u_s(v103, int32(15))
	if v103+int32(1) != int32(0)-v108 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v113 = v103 + v108
	goto L36
L34:
	;
	goto L35
L35:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v214 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L36:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v113<<(uint(int32(2))%32))), 0, 4)))
	if v126 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L35
L38:
	;
	v134 = v126
	goto L41
L39:
	;
	goto L40
L40:
	;
	if v113 != 0 {
		v113 = v113 - int32(1)
		goto L36
	} else {
		goto L54
	}
L41:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4)))
	v138 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4))) = v138
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 40, 8)))
	v148 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v140)>>(uint(int64(32))%64)))*int32(1048577)+base.I32_wrap_i64(v140), v86)
	v149 = int32(2)
	v153 = base.I32_div_u_s(v148, int32(15))
	v158 = v100 + v148<<(uint(v149)%32) + v153<<(uint(v149)%32) + int32(4)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	if v159 == v138 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L40
L43:
	;
	if v137 != 0 {
		v134 = v137
		goto L41
	} else {
		goto L53
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v134
	goto L43
L45:
	;
	goto L46
L46:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 57, 1))))
	if v163&int32(1) == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v134
	goto L43
L48:
	;
	goto L49
L49:
	;
	v171 = v159
	goto L50
L50:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	if v180 != 0 {
		v171 = v180
		goto L50
	} else {
		goto L52
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4))) = v134
	goto L43
L52:
	;
	goto L51
L53:
	;
	goto L42
L54:
	;
	goto L37
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v100
	m.G0 = v13 + int32(16)
	return
L56:
	;
	F_dlfree(m, v214)
	mBase = m.M
	goto L55
L57:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v218 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v222 = F_malloc_usable_size(m, v214)
	mBase = m.M
	v225 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v222))
	goto L56
}
