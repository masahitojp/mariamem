package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK12ha_partition11table_flagsEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v64 int64
	_ = v64
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
	if base.Ui32(int32(-2)) <= base.Ui32(v5-int32(3)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	if v10 != int32(2) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v64 = int64(563087459483656)
	goto L3
L3:
	;
	return v64
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v15 = v13 + int32(192)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if base.Ui32(v19) <= base.Ui32(v20) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v52 = int32(0)
	goto L6
L6:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v52<<(uint(int32(2))%32))), 0, 4)))
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 8)))
	v64 = v58&int64(-712621040877833) | int64(563087459483656)
	goto L3
L7:
	;
	if v47 != int32(-1) {
		goto L17
	} else {
		goto L18
	}
L8:
	;
	v23 = int32(0)
	v24 = v19
	goto L11
L9:
	;
	goto L10
L10:
	;
	v47 = int32(-1)
	goto L7
L11:
	;
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	if v27 != int64(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v47 = base.I32_wrap_i64(base.I64_ctz(v27)) + v23
	goto L7
L14:
	;
	goto L15
L15:
	;
	v36 = v24 + int32(8)
	if base.Ui32(v36) <= base.Ui32(v20) {
		v23 = v23 - int32(-64)
		v24 = v36
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	v51 = v47
	goto L19
L18:
	;
	v51 = int32(0)
	goto L19
L19:
	;
	v52 = v51
	goto L6
}
func F__ZNK12ha_partition12get_row_typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v77 int64
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v166 int64
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v181 int64
	_ = v181
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v226 int32
	_ = v226
	v6 = int32(-1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v9 = v7 + int32(168)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if base.Ui32(v13) <= base.Ui32(v14) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v226
L2:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v42) <= base.Ui32(v41) {
		v226 = v6
		goto L1
	} else {
		goto L12
	}
L3:
	;
	v17 = int32(0)
	v18 = v13
	goto L6
L4:
	;
	goto L5
L5:
	;
	v41 = int32(-1)
	goto L2
L6:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	if v21 != int64(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	v41 = base.I32_wrap_i64(base.I64_ctz(v21)) + v17
	goto L2
L9:
	;
	goto L10
L10:
	;
	v30 = v18 + int32(8)
	if base.Ui32(v30) <= base.Ui32(v14) {
		v17 = v17 - int32(-64)
		v18 = v30
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v41<<(uint(int32(2))%32))), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 112, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v57 = v55 + int32(192)
	v62 = int32(-1)
	v64 = v41 + int32(1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4)))
	if base.Ui32(v65) <= base.Ui32(v64) {
		v117 = v62
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v126) < base.Ui32(v127) {
		goto L28
	} else {
		goto L29
	}
L16:
	;
	v126 = v117
	goto L15
L17:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v72 = v67 + int32(base.Ui32(v64)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	v77 = v73 & (int64(-1) << (uint(base.I64_extend_i32_u(v64)) % 64))
	if v77 == int64(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v83 = v72 + int32(8)
	v84 = v64
	goto L21
L19:
	;
	goto L20
L20:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v77)>>(uint(base.I64_extend_i32_u(v64&int32(63)))%64)))&int32(1) != 0 {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	if base.Ui32(v80) < base.Ui32(v83) {
		v117 = v62
		goto L16
	} else {
		goto L23
	}
L22:
	;
	v126 = base.I32_wrap_i64(base.I64_ctz(v92)) | v91&int32(-64)
	goto L15
L23:
	;
	v91 = v84 - int32(-64)
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8)))
	if v92 == int64(0) {
		v83 = v83 + int32(8)
		v84 = v91
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v126 = v64
	goto L15
L26:
	;
	goto L27
L27:
	;
	v117 = base.I32_wrap_i64(base.I64_ctz(v77)) | v64&int32(-64)
	goto L16
L28:
	;
	v130 = v126
	goto L31
L29:
	;
	goto L30
L30:
	;
	v226 = v51
	goto L1
L31:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v130<<(uint(int32(2))%32))), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 112, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32) int32)(m, v138)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L13
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	if v141 != v51 {
		v226 = v6
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v146 = v144 + int32(192)
	v151 = int32(-1)
	v153 = v130 + int32(1)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16, 4)))
	if base.Ui32(v154) <= base.Ui32(v153) {
		v206 = v151
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v215) < base.Ui32(v216) {
		v130 = v215
		goto L31
	} else {
		goto L48
	}
L36:
	;
	v215 = v206
	goto L35
L37:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v161 = v156 + int32(base.Ui32(v153)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 8)))
	v166 = v162 & (int64(-1) << (uint(base.I64_extend_i32_u(v153)) % 64))
	if v166 == int64(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	v172 = v161 + int32(8)
	v173 = v153
	goto L41
L39:
	;
	goto L40
L40:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v166)>>(uint(base.I64_extend_i32_u(v153&int32(63)))%64)))&int32(1) != 0 {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	if base.Ui32(v169) < base.Ui32(v172) {
		v206 = v151
		goto L36
	} else {
		goto L43
	}
L42:
	;
	v215 = base.I32_wrap_i64(base.I64_ctz(v181)) | v180&int32(-64)
	goto L35
L43:
	;
	v180 = v173 - int32(-64)
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 8)))
	if v181 == int64(0) {
		v172 = v172 + int32(8)
		v173 = v180
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v215 = v153
	goto L35
L46:
	;
	goto L47
L47:
	;
	v206 = base.I32_wrap_i64(base.I64_ctz(v166)) | v153&int32(-64)
	goto L36
L48:
	;
	goto L32
}
