package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN6Unique5mergeEP5TABLEPhmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v79 int32
	_ = v79
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v106 int64
	_ = v106
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int64
	_ = v148
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	v12 = m.G0
	v14 = v12 - int32(176)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v17 - v18
	base.MemoryFill(m, v14+int32(32), int32(0), int32(136))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 4))) = int32(18521900)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 137, 1))) = uint8(v18)
	v31 = l0 + int32(608)
	goto L2
L1:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 1))))
	if v220 == int32(1) {
		goto L45
	} else {
		goto L46
	}
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	if v32 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v171
	v206 = int32(0)
	v215 = v165 | base.B2i32(v169 != v206) | base.B2i32(v175 != v206)
	goto L1
L4:
	;
	v184 = int32(m.ExcTag)
	v185 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 1))))
	if v188 == int32(1) {
		goto L36
	} else {
		goto L37
	}
L5:
	;
	v35 = int32(27405984)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
	if v39 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	base.MemoryFill(m, v14+int32(40), int32(0), int32(128))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4))) = l1
	v79 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 1))) = uint8(v79)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 4))) = int32(11791)
	v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8))) = v83
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v85
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v89
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 144, 8))) = v91
	v93 = l3 - v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v93
	v95 = int32(15)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v97 = base.I32_div_u_s(v96, v85)
	if base.Ui32(v97) <= base.Ui32(v95) {
		goto L17
	} else {
		goto L18
	}
L8:
	;
	v68 = F_open_cached_file(m, v31, v64, int32(8718604), int32(65536), int32(2097168))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L15
	}
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v64 = v43
	goto L8
L10:
	;
	goto L11
L11:
	;
	v45 = int32(27406024)
	v46 = F___pthread_mutex_lock(m, v45)
	mBase = m.M
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v48<<(uint(int32(2))%32))), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
	if v48 != v56 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v58 = v48 + int32(1)
	goto L14
L13:
	;
	v58 = int32(0)
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4))) = v58
	v60 = F___pthread_mutex_unlock(m, v45)
	mBase = m.M
	v64 = v52
	goto L8
L15:
	;
	if v68 != 0 {
		v215 = int32(1)
		goto L1
	} else {
		goto L16
	}
L16:
	;
	goto L7
L17:
	;
	v100 = v95
	goto L19
L18:
	;
	v100 = v97
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 4))) = l2 + v100*v85
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v106
	v115 = l0 + int32(40)
	v116 = F__Z15merge_many_buffP10Sort_param20Bounds_checked_arrayIhEP11Merge_chunkPjP11st_io_cache(m, v14+int32(32), v14+int32(8), v16, v14+int32(172), v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	v118 = int32(1)
	if v116 != 0 {
		v165 = v118
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v169 = F_my_b_flush_io_cache(m, v31, int32(1))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L4
	} else {
		goto L34
	}
L22:
	;
	v120 = F_my_b_flush_io_cache(m, v115, int32(1))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	if v120 != 0 {
		v165 = v118
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v125 = F_reinit_io_cache(m, v115, int32(1), int64(0), int32(0))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v125 != 0 {
		v165 = v118
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v127 = int32(0)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	if v131 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v132 = int32(-4)
	goto L29
L28:
	;
	v132 = v127
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v128 + v132
	if l4 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v135 + int32(1)
	v215 = v127
	goto L1
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = l2
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4)))
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v142
	v144 = m.G0
	v146 = v144 - int32(16)
	m.G0 = v146
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 8))) = v148
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8))) = v148
	v157 = F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i(m, v14+int32(32), v115, v31, v146, v16, v16, v16+v141*int32(48), int32(1))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L4
	} else {
		goto L33
	}
L33:
	;
	m.G0 = v146 + int32(16)
	v165 = base.B2i32(v157 != int32(0))
	goto L21
L34:
	;
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	v175 = F_reinit_io_cache(m, v31, int32(1), int64(0), int32(0))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L4
	} else {
		goto L35
	}
L35:
	;
	goto L3
L36:
	;
	v191 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 1))) = uint8(v191)
	goto L39
L37:
	;
	goto L38
L38:
	;
	{
		m.ExcTag = uint32(v184)
		m.ExcVals[0] = uint64(v185)
		m.ExcPending = 1
	}
	goto L43
L39:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 120, 4)))
	F_my_free(m, v193)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L38
L41:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L40
L43:
	;
	return int32(0)
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v223 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 1))) = uint8(v223)
	goto L48
L46:
	;
	goto L47
L47:
	;
	m.G0 = v14 + int32(176)
	return v215 & int32(1)
L48:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 120, 4)))
	F_my_free(m, v225)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L47
L50:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L43
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
