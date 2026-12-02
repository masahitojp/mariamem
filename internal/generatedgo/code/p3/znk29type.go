package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK29Type_handler_timestamp_common10cmp_nativeERK6NativeS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v69 int64
	_ = v69
	var v77 int32
	_ = v77
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int64
	_ = v154
	var v155 int64
	_ = v155
	var v159 int64
	_ = v159
	var v163 int64
	_ = v163
	var v171 int32
	_ = v171
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v223 int64
	_ = v223
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v243 int32
	_ = v243
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v14 == v15 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v243
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v19 = int32(0)
	if v14 == v19 {
		v43 = v19
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	if v14 != 0 {
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v243 = v43
	goto L1
L6:
	;
	goto L5
L7:
	;
	v24 = v17
	v25 = v18
	v26 = v14
	goto L8
L8:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v30 == v31 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v43 = v30 - v31
	goto L6
L10:
	;
	v33 = int32(1)
	v38 = v26 - v33
	if v38 != 0 {
		v24 = v24 + v33
		v25 = v25 + v33
		v26 = v38
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v43 = v19
	goto L6
L14:
	;
	v243 = int32(0) - v235
	goto L1
L15:
	;
	v235 = v4
	goto L14
L16:
	;
	if v216 == int32(0) {
		v243 = v140
		goto L1
	} else {
		goto L56
	}
L17:
	;
	if v122 != 0 {
		v243 = v46
		goto L1
	} else {
		goto L55
	}
L18:
	;
	v140 = int32(1)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v143 = v137 - int32(5)
	if base.Ui32(v143) < base.Ui32(int32(3)) {
		goto L39
	} else {
		goto L40
	}
L19:
	;
	v46 = int32(1)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v49 = v14 - int32(5)
	if base.Ui32(v49) < base.Ui32(int32(3)) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	if v15 == int32(0) {
		goto L15
	} else {
		goto L38
	}
L22:
	;
	v57 = v49<<(uint(v46)%32) + int32(2)
	goto L24
L23:
	;
	v57 = int32(0)
	goto L24
L24:
	;
	v58 = int32(0)
	v60 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3, 1))))
	v61 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 1))))
	v65 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1, 1))))
	v69 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v60 | v61<<(uint(int64(8))%64) | v65<<(uint(int64(16))%64) | v69<<(uint(int64(24))%64)
	if base.Ui32(int32(6)) < base.Ui32(v57) {
		v116 = v58
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v123 == int32(0) {
		goto L17
	} else {
		goto L37
	}
L26:
	;
	goto L25
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v116
	goto L26
L28:
	;
	v77 = int32(1) << (uint(v57) % 32)
	if v77&int32(6) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v109
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57<<(uint(int32(2))%32))), 16949520, 4)))
	if base.Ui32(v109) <= base.Ui32(v113) {
		goto L26
	} else {
		goto L36
	}
L30:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 5, 1))))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))))
	v109 = (v102 | v103<<(uint(int32(8))%32)) * int32(100)
	goto L29
L31:
	;
	if v77&int32(24) != 0 {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))))
	v109 = v99 * int32(10000)
	goto L29
L34:
	;
	if int32(1)<<(uint(v57)%32)&int32(96) == int32(0) {
		v116 = v58
		goto L27
	} else {
		goto L35
	}
L35:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 1))))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 5, 1))))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))))
	v109 = v90 | v91<<(uint(int32(8))%32) | v95<<(uint(int32(16))%32)
	goto L29
L36:
	;
	v116 = v113
	goto L27
L37:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v136 = v126
	v137 = v123
	v138 = v127
	v139 = base.B2i32(v122 == int32(0))
	goto L18
L38:
	;
	v136 = v4
	v137 = v15
	v138 = int64(0)
	v139 = int32(1)
	goto L18
L39:
	;
	v151 = v143<<(uint(v140)%32) + int32(2)
	goto L41
L40:
	;
	v151 = int32(0)
	goto L41
L41:
	;
	v152 = int32(0)
	v154 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 3, 1))))
	v155 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 2, 1))))
	v159 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 1, 1))))
	v163 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v154 | v155<<(uint(int64(8))%64) | v159<<(uint(int64(16))%64) | v163<<(uint(int64(24))%64)
	if base.Ui32(int32(6)) < base.Ui32(v151) {
		v210 = v152
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v139 == int32(0) {
		goto L16
	} else {
		goto L54
	}
L43:
	;
	goto L42
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v210
	goto L43
L45:
	;
	v171 = int32(1) << (uint(v151) % 32)
	if v171&int32(6) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v203
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151<<(uint(int32(2))%32))), 16949520, 4)))
	if base.Ui32(v203) <= base.Ui32(v207) {
		goto L43
	} else {
		goto L53
	}
L47:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 5, 1))))
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 1))))
	v203 = (v196 | v197<<(uint(int32(8))%32)) * int32(100)
	goto L46
L48:
	;
	if v171&int32(24) != 0 {
		goto L47
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 1))))
	v203 = v193 * int32(10000)
	goto L46
L51:
	;
	if int32(1)<<(uint(v151)%32)&int32(96) == int32(0) {
		v210 = v152
		goto L44
	} else {
		goto L52
	}
L52:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 6, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 5, 1))))
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 1))))
	v203 = v184 | v185<<(uint(int32(8))%32) | v189<<(uint(int32(16))%32)
	goto L46
L53:
	;
	v210 = v207
	goto L44
L54:
	;
	v235 = base.B2i32(v216 != int32(0))
	goto L14
L55:
	;
	v235 = v4
	goto L14
L56:
	;
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	if v138 < v223 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v243 = int32(-1)
	goto L1
L58:
	;
	goto L59
L59:
	;
	if v223 < v138 {
		v243 = v140
		goto L1
	} else {
		goto L60
	}
L60:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if base.Ui32(v136) < base.Ui32(v228) {
		v243 = int32(-1)
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v243 = base.B2i32(base.Ui32(v228) < base.Ui32(v136))
	goto L1
}
