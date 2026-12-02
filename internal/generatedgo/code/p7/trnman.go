package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_trnman_new_trn(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int64
	_ = v76
	var v80 int64
	_ = v80
	var v84 int64
	_ = v84
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v161 int64
	_ = v161
	var v165 int32
	_ = v165
	var v167 int64
	_ = v167
	var v173, v173__h uint64
	_, _ = v173, v173__h
	var v180 int32
	_ = v180
	var v182 int64
	_ = v182
	var v188 int64
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = F___pthread_mutex_lock(m, int32(18999032))
	mBase = m.M
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998900, 0, 4)))
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v243
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4))) = l0
	v98 = F_lf_pinbox_get_pins(m, int32(18998932))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L13
	} else {
		goto L22
	}
L3:
	;
	v18 = v15
	goto L6
L4:
	;
	goto L5
L5:
	;
	v39 = F_my_malloc(m, int32(112), int32(48))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
	v26 = base.AtomicRmwCmpxchg32(m, int32(0), int32(18998900), v18, v24)
	if v18 != v26 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v26
	if v26 != 0 {
		v90 = v26
		goto L2
	} else {
		goto L12
	}
L8:
	;
	if v26 != 0 {
		v18 = v26
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	goto L10
L12:
	;
	goto L5
L13:
	;
	return int32(0)
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v39
	if v39 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v47 = F___pthread_mutex_unlock(m, int32(18999032))
	mBase = m.M
	v243 = int32(0)
	goto L1
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4))) = int32(0)
	v51 = int32(18998896)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998896, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998896, 0, 4))) = v53 + int32(1)
	v63 = m.G0
	v65 = v63 - int32(32)
	v66 = int32(16)
	v67 = v65 + v66
	v68 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8))) = v68
	v70 = int32(24)
	v71 = v65 + v70
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 8))) = v68
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 8))) = v68
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(8))), 0, 8))) = v76
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v66)), 0, 8))) = v80
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v70)), 0, 8))) = v84
	goto L20
L18:
	;
	v90 = v39
	goto L2
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v98
	if v98 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v104 = v90 + int32(8)
	v105 = F___pthread_mutex_lock(m, v104)
	mBase = m.M
	v106 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 108, 2))) = uint16(v106)
	v108 = F___pthread_mutex_unlock(m, v104)
	mBase = m.M
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998900, 0, 4)))
	v113 = v110
	goto L26
L24:
	;
	goto L25
L25:
	;
	v126 = int32(18998484)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4)))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 56, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 44, 4))) = int32(18998552)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 64, 8))) = v128
	v132 = int32(18998904)
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
	v135 = v133 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 56, 8))) = v135
	v137 = int32(18998600)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998600, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 48, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 44, 4))) = v90
	v141 = int32(18998888)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998888, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998888, 0, 4))) = v143 + int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998600, 0, 4))) = v90
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4)))
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8))) = v154
	v157 = F___pthread_mutex_unlock(m, int32(18999032))
	mBase = m.M
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 64, 8)))
	if v158 == int64(0) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 44, 4))) = v113
	v121 = base.AtomicRmwCmpxchg32(m, int32(0), int32(18998900), v113, v90)
	if v121 != v113 {
		v113 = v121
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v124 = F___pthread_mutex_unlock(m, int32(18999032))
	mBase = m.M
	v243 = int32(0)
	goto L1
L28:
	;
	goto L27
L29:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 64, 8))) = v161 + int64(1)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v165 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 110, 2))) = uint16(v165)
	v167 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 36, 8))) = v167
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 72, 8))) = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 80, 8))) = v167
	v173, v173__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v90, int32(88), v173, v173__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 104, 4))) = v165
	v180 = F___pthread_mutex_lock(m, v90+int32(8))
	mBase = m.M
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
	v188 = base.I64_rem_u_s((v182+base.I64_extend_i32_u(v90))*int64(312089), int64(65535))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4)))
	v194 = base.I32_wrap_i64(v188) + int32(1)
	v196 = v193
	v200 = v193
	goto L32
L32:
	;
	v203 = v196 + v194<<(uint(int32(2))%32)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	if v204 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 108, 2))) = uint16(v194)
	v227 = F___pthread_mutex_unlock(m, v223+int32(8))
	mBase = m.M
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v232 = F_lf_hash_insert(m, int32(18998912), v229, v10+int32(12))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L13
	} else {
		goto L45
	}
L34:
	;
	goto L33
L35:
	;
	v207 = int32(0)
	v209 = base.AtomicRmwCmpxchg32(m, v203, v207, v207, v90)
	if v209 == v207 {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	v214 = v196
	v215 = v200
	goto L37
L37:
	;
	v216 = int32(1)
	v218 = v194 + v216
	v220 = base.B2i32(v218 == int32(65536))
	if v218 == int32(65536) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4)))
	v214 = v213
	v215 = v213
	goto L37
L39:
	;
	v221 = v216
	goto L41
L40:
	;
	v221 = v218
	goto L41
L41:
	;
	if v218 == int32(65536) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v222 = v215
	goto L44
L43:
	;
	v222 = v214
	goto L44
L44:
	;
	v194 = v221
	v196 = v222
	v200 = v215
	goto L32
L45:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v232 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v243 = v234
	goto L1
L47:
	;
	goto L48
L48:
	;
	v237 = int32(0)
	v239 = F_trnman_end_trn(m, v234, v237)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L13
	} else {
		goto L49
	}
L49:
	;
	v243 = v237
	goto L1
}
