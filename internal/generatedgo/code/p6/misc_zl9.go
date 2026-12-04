package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL9put_dboptPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = F_strlen(m, l0)
	mBase = m.M
	v13 = int32(27473816)
	v16 = F___pthread_rwlock_trywrlock(m, v13)
	mBase = m.M
	if v16 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v83 = F_my_hash_search(m, int32(27473856), l0, v12)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	goto L1
L3:
	;
	v21 = int32(-100)
	goto L4
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 0, 4)))
	if v23 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v36 = F___pthread_rwlock_trywrlock(m, v13)
	mBase = m.M
	if v36 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 4, 4)))
	if v26 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v27 = base.AtomicFence(m)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 0, 4)))
	if v28 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 4, 4)))
	if v31 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v32 = base.AtomicFence(m)
	v34 = v21 + int32(2)
	if v34 != 0 {
		v21 = v34
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	goto L13
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 0, 4)))
	if v42 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v76 = F___pthread_rwlock_trywrlock(m, v13)
	mBase = m.M
	if v76 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 4, 4)))
	v52 = base.AtomicRmwCmpxchg32(m, v13, int32(4), v48, v48+int32(1))
	if v48 != v52 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v55 = v42 | int32(-2147483648)
	v57 = base.AtomicRmwCmpxchg32(m, v13, int32(0), v42, v55)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 8, 4)))
	v59 = F___timedwait(m, v13, v55)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 4, 4)))
	v67 = base.AtomicRmwCmpxchg32(m, v13, int32(4), v63, v63-int32(1))
	if v63 != v67 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v59 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v59 != int32(27) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	goto L14
L26:
	;
	return int32(0)
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v83
	if v83 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v182 = int32(27473816)
	goto L51
L29:
	;
	v90 = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v90
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v90)), 0, 8))) = int64(1025)
	v96 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v12 + v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v10 + int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v10 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(0)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414800, 0, 4)))
	v116 = F_my_multi_malloc(m, int32(48), v10)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L26
	} else {
		goto L32
	}
L30:
	;
	v137 = v83
	goto L31
L31:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4))) = v140
	v142 = int32(0)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v143 == v142 {
		v180 = v142
		goto L28
	} else {
		goto L40
	}
L32:
	;
	if v116 == int32(0) {
		v180 = v96
		goto L28
	} else {
		goto L33
	}
L33:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v121
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v125 = F___stpcpy(m, v124, l0)
	mBase = m.M
	goto L34
L34:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4))) = v12
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4))) = v128
	v131 = F_my_hash_insert(m, int32(27473856), v126)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L26
	} else {
		goto L35
	}
L35:
	;
	if v131 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	F_my_free(m, v133)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L26
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v137 = v136
	goto L31
L39:
	;
	v180 = v131
	goto L28
L40:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 12, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	if v148 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 16, 4))) = v176
	v180 = v142
	goto L28
L42:
	;
	goto L41
L43:
	;
	v150 = v146
	v151 = v147
	v152 = v148
	goto L46
L44:
	;
	v164 = v146
	goto L45
L45:
	;
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v168)
	goto L42
L46:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v154)
	if v154 == int32(0) {
		goto L42
	} else {
		goto L48
	}
L47:
	;
	v164 = v159
	goto L45
L48:
	;
	v158 = int32(1)
	v159 = v150 + v158
	v163 = v152 - v158
	if v163 != 0 {
		v150 = v159
		v151 = v151 + v158
		v152 = v163
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	m.G0 = v10 + int32(48)
	return v180
L51:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 4, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473816, 0, 4)))
	v194 = int32(1)
	v198 = v193 & int32(2147483647)
	if v198 != v194 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v205 != 0 {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	v201 = v193 - v194
	goto L55
L54:
	;
	v201 = int32(0)
	goto L55
L55:
	;
	if v198 != int32(2147483647) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v205 = v201
	goto L58
L57:
	;
	v205 = int32(0)
	goto L58
L58:
	;
	v207 = base.AtomicRmwCmpxchg32(m, v182, int32(0), v193, v205)
	if v207 != v193 {
		goto L51
	} else {
		goto L59
	}
L59:
	;
	goto L52
L60:
	;
	goto L50
L61:
	;
	v209 = int32(0)
	if base.B2i32(v192 == v209)&base.B2i32(v209 <= v193) != 0 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	F___wasilibc_futex_wake_wasix(m, v182, v198)
	mBase = m.M
	goto L60
}
