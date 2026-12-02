package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_net_clear_error(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 95, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v2
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548648, 0, 4)))
	v10 = F___stpcpy(m, l0+int32(607), v9)
	mBase = m.M
	return
}
func F_net_real_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v348 int32
	_ = v348
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v376 int32
	_ = v376
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = l2
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZN11Query_cache6insertEP3THDP15Query_cache_tlsPKcmj(m, v18, v18+int32(568), l1, l2, v17)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	if v18 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L3
L6:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v76 == int32(2) {
		goto L17
	} else {
		goto L18
	}
L7:
	;
	v28 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v18, int32(16484), 4)))))
	if v28 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v32 = v18 + int32(16404)
	v33 = F___pthread_mutex_lock(m, v32)
	mBase = m.M
	v35 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v18, int32(16484), 4)))))
	if v35 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	goto L12
L10:
	;
	goto L11
L11:
	;
	v64 = F___pthread_mutex_unlock(m, v32)
	mBase = m.M
	goto L6
L12:
	;
	v50 = F___pthread_cond_timedwait(m, v18+int32(16432), v32, int32(0))
	mBase = m.M
	goto L14
L13:
	;
	goto L11
L14:
	;
	v52 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v18, int32(16484), 4)))))
	if v52 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	m.G0 = v14 + int32(32)
	return v376
L17:
	;
	v376 = int32(-1)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v80 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v80)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v82 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v243 = v236 + v240
	v246 = int32(0)
	v248 = v240
	goto L70
L21:
	;
	v236 = l2
	v240 = l1
	goto L20
L22:
	;
	goto L23
L23:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470972, 0, 4)))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 79, 1))))
	if v91 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v92 = int32(65552)
	goto L26
L25:
	;
	v92 = int32(16)
	goto L26
L26:
	;
	v93 = F_my_malloc(m, l2+int32(8), v92)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	if v93 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(1041)
	v99 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v99)
	v101 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v101)
	v376 = int32(1)
	goto L16
L29:
	;
	goto L30
L30:
	;
	v105 = v93 + int32(7)
	if l2 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	base.MemoryCopy(m, v105, l1, l2)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v108 != int32(2) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v112 = v14 + int32(24)
	v115 = v14 + int32(28)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	if base.Ui32(v116) <= base.Ui32(int32(49)) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v214 = int32(0)
	goto L36
L36:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 2))) = uint16(v214)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))) = uint16(v219)
	v221 = int32(16)
	v222 = int32(base.Ui32(v214) >> (uint(v221) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 6, 1))) = uint8(v222)
	v225 = int32(base.Ui32(v219) >> (uint(v221) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 2, 1))) = uint8(v225)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v227 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 3, 1))) = uint8(v227)
	v233 = v219 + int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v233
	v236 = v233
	v240 = v93
	goto L20
L37:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v208 != 0 {
		goto L67
	} else {
		goto L68
	}
L38:
	;
	v119 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v119
	v208 = v119
	goto L37
L39:
	;
	goto L40
L40:
	;
	v122 = m.G0
	v124 = v122 + int32(-64)
	m.G0 = v124
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v130 = base.I32_div_u_s(v126*int32(120), int32(100))
	v132 = v130 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v132
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893424, 0, 4)))
	v137 = F_my_malloc(m, v132, int32(16))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L4
	} else {
		goto L42
	}
L41:
	;
	m.G0 = v124 - int32(-64)
	if v190 != 0 {
		goto L60
	} else {
		goto L61
	}
L42:
	;
	if v137 == int32(0) {
		v190 = int32(0)
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4))) = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 48, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 44, 4))) = int32(7451)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 40, 4))) = int32(7452)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 24, 4))) = v151
	v156 = F_deflateInit_(m, v122+int32(-56), int32(-1))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L4
	} else {
		goto L46
	}
L44:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	if base.Ui32(v181) <= base.Ui32(v180) {
		goto L56
	} else {
		goto L57
	}
L45:
	;
	F_my_free(m, v137)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L4
	} else {
		goto L55
	}
L46:
	;
	if v156 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v161 = F_deflate(m, v122+int32(-56), int32(4))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L4
	} else {
		goto L48
	}
L48:
	;
	if v161 != int32(1) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v167 = F_deflateEnd(m, v122+int32(-56))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L4
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v169
	v173 = F_deflateEnd(m, v122+int32(-56))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L4
	} else {
		goto L53
	}
L52:
	;
	goto L45
L53:
	;
	if v173 == int32(0) {
		goto L44
	} else {
		goto L54
	}
L54:
	;
	goto L45
L55:
	;
	v190 = int32(0)
	goto L41
L56:
	;
	v183 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v183
	F_my_free(m, v137)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L4
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v181
	v190 = v137
	goto L41
L59:
	;
	v190 = v183
	goto L41
L60:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	if v195 != 0 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v208 = base.B2i32(v200 == int32(0))
	goto L37
L63:
	;
	base.MemoryCopy(m, v105, v190, v195)
	goto L65
L64:
	;
	goto L65
L65:
	;
	F_my_free(m, v190)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L4
	} else {
		goto L66
	}
L66:
	;
	v208 = int32(0)
	goto L37
L67:
	;
	v211 = int32(0)
	goto L69
L68:
	;
	v211 = v210
	goto L69
L69:
	;
	v214 = v211
	goto L36
L70:
	;
	if v248 == v243 {
		v360 = v4
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v361 != 0 {
		goto L105
	} else {
		goto L106
	}
L72:
	;
	goto L71
L73:
	;
	v260 = v248
	goto L74
L74:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v269 = v243 - v260
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 172, 4)))
	v271 = m.T0[v270].(func(*base.Module, int32, int32, int32) int32)(m, v268, v260, v269)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L4
	} else {
		goto L76
	}
L75:
	;
	v360 = v4
	goto L72
L76:
	;
	if v271 <= int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 204, 4)))
	v277 = m.T0[v276].(func(*base.Module, int32) int32)(m, v275)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L4
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v343 != 0 {
		goto L101
	} else {
		goto L102
	}
L80:
	;
	if v271 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v291 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v291)
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 132, 4)))
	if v294 == v291 {
		goto L87
	} else {
		goto L88
	}
L82:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v246) < base.Ui32(v282) {
		v246 = v246 + int32(1)
		v248 = v260
		goto L70
	} else {
		goto L85
	}
L83:
	;
	if v277 != 0 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v290 = int32(1)
	goto L81
L85:
	;
	v290 = base.B2i32(v277 == int32(0))
	goto L81
L86:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
	if base.Ui32(int32(3)) < base.Ui32(v335) {
		goto L97
	} else {
		goto L98
	}
L87:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v297 != 0 {
		v329 = v297
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	if v290 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L89
L91:
	;
	v301 = int32(1160)
	goto L93
L92:
	;
	v301 = int32(1161)
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v301
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
	if base.Ui32(v304) < base.Ui32(int32(4)) {
		v329 = v301
		goto L86
	} else {
		goto L94
	}
L94:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 132, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 164, 4)))
	v311 = m.T0[v310].(func(*base.Module, int32) int32)(m, v308)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L4
	} else {
		goto L95
	}
L95:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4))) = v269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(16))), 0, 4))) = v313
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v309
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = base.I64_extend_i32_s(v307)
	F__Z17sql_print_warningPKcz(m, int32(8665555), v14)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L4
	} else {
		goto L96
	}
L96:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v329 = v327
	goto L86
L97:
	;
	v338 = int32(64)
	goto L99
L98:
	;
	v338 = int32(0)
	goto L99
L99:
	;
	F_my_error(m, v329, v338, int32(0))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L4
	} else {
		goto L100
	}
L100:
	;
	v360 = int32(1)
	goto L72
L101:
	;
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 3792, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 3792, 8))) = v344 + base.I64_extend_i32_u(v271)
	goto L103
L102:
	;
	goto L103
L103:
	;
	v348 = v260 + v271
	if v348 != v243 {
		v260 = v348
		goto L74
	} else {
		goto L104
	}
L104:
	;
	goto L75
L105:
	;
	F_my_free(m, v240)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L4
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v364 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v364)
	v376 = v360
	goto L16
L108:
	;
	goto L107
}
