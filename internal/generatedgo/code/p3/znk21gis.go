package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK21Gis_multi_line_string12store_shapesEP23Gcalc_shape_transporter(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 float64
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 float64
	_ = v40
	var v42 float64
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 float64
	_ = v83
	var v85 float64
	_ = v85
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 float64
	_ = v95
	var v96 float64
	_ = v96
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v122 float64
	_ = v122
	var v123 float64
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 float64
	_ = v174
	var v180 float64
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	v7 = float64(0)
	v15 = int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = v16 + int32(4)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v19) < base.Ui32(v18) {
		v192 = v15
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v192
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, l1, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v24 != 0 {
		v192 = v15
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v21 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	goto L8
L8:
	;
	v35 = v18
	v39 = v21
	v40 = v7
	v42 = v7
	goto L9
L9:
	;
	v47 = v35 + int32(5)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v48) < base.Ui32(v47) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v192 = v181
	goto L1
L11:
	;
	return int32(1)
L12:
	;
	goto L13
L13:
	;
	v53 = v35 + int32(9)
	if base.Ui32(v48) < base.Ui32(v53) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(1)
L15:
	;
	goto L16
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v57 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(1)
L18:
	;
	goto L19
L19:
	;
	v64 = int32(base.Ui32(v48-v53) >> (uint(int32(4)) % 32))
	if base.Ui32(v64) < base.Ui32(v57) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return int32(1)
L21:
	;
	goto L22
L22:
	;
	v69 = v39 - int32(1)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v77 = v53
	v79 = int32(0)
	v80 = v57
	v83 = v40
	v85 = v42
	goto L24
L24:
	;
	if v80 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L10
L26:
	;
	v181 = int32(1)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 28, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, float64, float64) int32)(m, l1, v180, v174)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L3
	} else {
		goto L47
	}
L27:
	;
	v168 = v92
	v171 = v94
	v174 = v95
	v180 = v96
	goto L26
L28:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L3
	} else {
		goto L39
	}
L29:
	;
	v92 = v77 + int32(16)
	v94 = v80 - int32(1)
	v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 8)))
	v96 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 8)))
	if v79&base.F64_eq(v96, v85) == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	if base.F64_ne(v95, v83) != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	if v94 == int32(0) {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v108 = int32(2) - v80
	v109 = v92
	goto L33
L33:
	;
	v122 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(8))), 0, 8)))
	v123 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
	if base.F64_ne(v123, v85) != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v168 = v109 + int32(16)
	v171 = int32(0) - v108
	v174 = v122
	v180 = v123
	goto L26
L35:
	;
	goto L34
L36:
	;
	if base.F64_ne(v122, v83) != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v128 = int32(1)
	v129 = v108 + v128
	if v129 != v128 {
		v108 = v129
		v109 = v109 + int32(16)
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L28
L39:
	;
	if v152 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	return int32(1)
L41:
	;
	goto L42
L42:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v158 = int32(4)
	if base.Ui32(v64) < base.Ui32(v157) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v163 = int32(-1)
	goto L45
L44:
	;
	v163 = v157<<(uint(v158)%32) | v158
	goto L45
L45:
	;
	if v69 != 0 {
		v35 = v47 + v163
		v39 = v69
		v40 = v83
		v42 = v85
		goto L9
	} else {
		goto L46
	}
L46:
	;
	v192 = int32(0)
	goto L1
L47:
	;
	if v184 == int32(0) {
		v77 = v168
		v79 = v181
		v80 = v171
		v83 = v174
		v85 = v180
		goto L24
	} else {
		goto L48
	}
L48:
	;
	goto L25
}
