package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9MHNSW_Trx10do_prepareEP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 4)))
	if v6 != 0 {
		v7 = int32(138)
	} else {
		v7 = int32(0)
	}
	return v7
}
func F__ZN9MHNSW_Trx9do_commitEP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int64
	_ = v20
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v190 int64
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v290 int32
	_ = v290
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	v14 = m.G0
	v16 = v14 - int32(1312)
	m.G0 = v16
	if l1 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(1312)
	return int32(0)
L2:
	;
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	goto L5
L3:
	;
	goto L4
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18634096, 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v26<<(uint(int32(5))%32))), 7552, 4)))
	goto L7
L5:
	;
	if v20&int64(1572864) != int64(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	if v30 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v34 = v30
	goto L11
L9:
	;
	goto L10
L10:
	;
	v321 = m.G1
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(372))), 0, 4)))
	goto L79
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 500, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 492, 4)))
	if v47 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	v306 = m.T0[v305].(func(*base.Module, int32) int32)(m, v34)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L15
	} else {
		goto L77
	}
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 44, 4)))
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 2))))
	base.MemoryFill(m, v16+int32(8), int32(0), int32(1304))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 564, 4))) = int32(-1)
	v62 = v50 + v52 + int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v62
	v65 = v50 + int32(9)
	v68 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 8))) = base.I64_extend_i32_u(v65) | base.I64_extend_i32_u(v52)<<(uint(v68)%64)
	v73 = int32(3)
	v74 = v51 - v52 - v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = v74
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 8))) = base.I64_extend_i32_u(v62) | base.I64_extend_i32_u(v74)<<(uint(v68)%64)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v16+int32(764), int32(2), v65, v62, v73, int32(1), int32(8595252), int32(2687))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	v95 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, l0, v16+int32(8), int32(1), int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v95 == int32(0) {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 280, 4)))
	if v99 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v95)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L15
	} else {
		goto L76
	}
L20:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 552, 4)))
	if v102 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v107 = v99
	goto L23
L22:
	;
	v105 = F___pthread_mutex_lock(m, v95+int32(176))
	mBase = m.M
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 280, 4)))
	v107 = v106
	goto L23
L23:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 280, 4)))
	if v108 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v111 = base.AtomicRmwAdd32(m, v108, int32(256), int32(1))
	goto L26
L25:
	;
	goto L26
L26:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 552, 4)))
	if v112 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v117 = F___pthread_mutex_unlock(m, v95+int32(176))
	mBase = m.M
	goto L29
L28:
	;
	goto L29
L29:
	;
	if v108 == int32(0) {
		goto L19
	} else {
		goto L30
	}
L30:
	;
	v121 = v108 + int32(424)
	v124 = F___pthread_rwlock_trywrlock(m, v121)
	mBase = m.M
	if v124 != int32(10) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 416, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 416, 8))) = v190 + int64(1)
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 496, 1))))
	if v194 == int32(1) {
		goto L57
	} else {
		goto L58
	}
L32:
	;
	goto L31
L33:
	;
	v129 = int32(-100)
	goto L34
L34:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	if v131 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v144 = F___pthread_rwlock_trywrlock(m, v121)
	mBase = m.M
	if v144 != int32(10) {
		goto L32
	} else {
		goto L42
	}
L36:
	;
	goto L35
L37:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	if v134 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v135 = base.AtomicFence(m)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	if v136 == int32(0) {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	if v139 != 0 {
		goto L36
	} else {
		goto L40
	}
L40:
	;
	v140 = base.AtomicFence(m)
	v142 = v129 + int32(2)
	if v142 != 0 {
		v129 = v142
		goto L34
	} else {
		goto L41
	}
L41:
	;
	goto L36
L42:
	;
	goto L43
L43:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	if v150 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L32
L45:
	;
	v184 = F___pthread_rwlock_trywrlock(m, v121)
	mBase = m.M
	if v184 == int32(10) {
		goto L43
	} else {
		goto L55
	}
L46:
	;
	goto L47
L47:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	v160 = base.AtomicRmwCmpxchg32(m, v121, int32(4), v156, v156+int32(1))
	if v156 != v160 {
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v163 = v150 | int32(-2147483648)
	v165 = base.AtomicRmwCmpxchg32(m, v121, int32(0), v150, v163)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
	v167 = F___timedwait(m, v121, v163)
	mBase = m.M
	goto L50
L49:
	;
	goto L48
L50:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	v175 = base.AtomicRmwCmpxchg32(m, v121, int32(4), v171, v171-int32(1))
	if v171 != v175 {
		goto L50
	} else {
		goto L52
	}
L51:
	;
	if v167 == int32(0) {
		goto L45
	} else {
		goto L53
	}
L52:
	;
	goto L51
L53:
	;
	if v167 != int32(27) {
		goto L32
	} else {
		goto L54
	}
L54:
	;
	goto L45
L55:
	;
	goto L44
L56:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4)))
	m.T0[v273].(func(*base.Module, int32, int32, int32))(m, v108, int32(1), v95)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L15
	} else {
		goto L75
	}
L57:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 8, 4)))
	m.T0[v198].(func(*base.Module, int32, int32))(m, v108, v95)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L15
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 364, 4)))
	if v201 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L56
L61:
	;
	v202 = int32(352)
	v203 = v34 + v202
	v207 = v108 + int32(4)
	v212 = int32(0)
	goto L64
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 468, 4))) = int32(0)
	goto L56
L64:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4)))
	if base.Ui32(v212) < base.Ui32(v223) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L63
L66:
	;
	v231 = F___pthread_mutex_lock(m, v207)
	mBase = m.M
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 476, 4)))
	v235 = F_my_hash_search(m, v108+v202, v230+int32(14), v234)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L15
	} else {
		goto L70
	}
L67:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+v212*int32(12))), 8, 4)))
	v230 = v229
	goto L69
L68:
	;
	v230 = int32(0)
	goto L69
L69:
	;
	goto L66
L70:
	;
	v237 = F___pthread_mutex_unlock(m, v207)
	mBase = m.M
	if v235 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4))) = int32(0)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v241 = v212 + int32(1)
	if v201 != v241 {
		v212 = v241
		goto L64
	} else {
		goto L74
	}
L74:
	;
	goto L65
L75:
	;
	goto L19
L76:
	;
	goto L13
L77:
	;
	if v46 != 0 {
		v34 = v46
		goto L11
	} else {
		goto L78
	}
L78:
	;
	goto L12
L79:
	;
	F_thd_set_ha_data(m, v324, int32(18634096), int32(0))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L15
	} else {
		goto L80
	}
L80:
	;
	goto L1
}
