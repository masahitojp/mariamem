package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z9flst_initRK11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	v5 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l2, l0, l1, int32(0))
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		F__ZL14flst_zero_bothRK11buf_block_tPhP5mtr_t(m, l0, l1+int32(4), l2)
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	}
}
func F__Z9lock_waitP9que_thr_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int64
	_ = v74
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v227 int64
	_ = v227
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v326 int32
	_ = v326
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int64
	_ = v350
	var v351 int64
	_ = v351
	var v358 int64
	_ = v358
	var v359 int64
	_ = v359
	var v360 int32
	_ = v360
	var v362 int64
	_ = v362
	var v367 int32
	_ = v367
	var v370 int64
	_ = v370
	var v372 int64
	_ = v372
	var v376 int64
	_ = v376
	var v380 int64
	_ = v380
	var v390 int32
	_ = v390
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = int32(40)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v19)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v19)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1464, 4)))
	if v25 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = F__Z21thd_lock_wait_timeoutP3THD(m, v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v32 = int32(0)
	goto L3
L3:
	;
	v36 = m.G0
	v37 = int32(16)
	v38 = v36 - v37
	m.G0 = v38
	v41 = F___clock_gettime(m, int32(0), v38)
	mBase = m.M
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8)))
	v43 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))))
	m.G0 = v38 + v37
	v50 = base.I64_div_u_s(v43, int64(1000))
	v51 = v42*int64(1000000) + v50
	goto L6
L4:
	;
	return int32(0)
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v32 = v30
	goto L3
L6:
	;
	v53 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v24, int32(128), 4)))))
	if v53 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	m.G0 = v17 + int32(16)
	return v426
L8:
	;
	v57 = base.AtomicLoad32_8u(m, v24, int32(192))
	if v57 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v24, int32(184), 8))), uint64(v51))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 56, 4)))
	v74 = v51 * int64(1000)
	v75 = int64(1000000000)
	v76 = base.I64_div_u_s(v74, v75)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = v76 + base.I64_extend_i32_u(v32)
	v82 = v74 - v76*v75
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = uint32(v82)
	v85 = v72 & int32(8)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1464, 4)))
	if base.Ui32(int32(100000000)) <= base.Ui32(v32) {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	v60 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4))) = v60
	v426 = v60
	goto L7
L12:
	;
	goto L13
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4)))
	if v63 != int32(15) {
		v426 = v63
		goto L7
	} else {
		goto L14
	}
L14:
	;
	v66 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4))) = v66
	v426 = v66
	goto L7
L15:
	;
	F_thd_wait_begin(m, v86, v102)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L4
	} else {
		goto L23
	}
L16:
	;
	if v85 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	if v85 == int32(0) {
		v101 = int32(0)
		v102 = int32(3)
		goto L15
	} else {
		goto L22
	}
L19:
	;
	v92 = int32(6)
	goto L21
L20:
	;
	v92 = int32(3)
	goto L21
L21:
	;
	v101 = int32(1)
	v102 = v92
	goto L15
L22:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	v101 = base.B2i32(base.Ui64(v97) < base.Ui64(int64(5)))
	v102 = int32(6)
	goto L15
L23:
	;
	v106 = F___pthread_mutex_lock(m, int32(27585536))
	mBase = m.M
	v108 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v24, int32(128), 4)))))
	if v108 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v421 = F___pthread_mutex_unlock(m, int32(27585536))
	mBase = m.M
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1464, 4)))
	F_thd_wait_end(m, v422)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L4
	} else {
		goto L115
	}
L25:
	;
	F__ZN10lock_sys_t6cancelILb0EEE7dberr_tP5trx_tP9ib_lock_t(m, v24, v390)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L4
	} else {
		goto L113
	}
L26:
	;
	if v71 == int32(1) {
		goto L70
	} else {
		goto L71
	}
L27:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1438, 1))))
	if v109 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v213 = base.AtomicLoad32_8u(m, v24, int32(192))
	if v213 == int32(1) {
		goto L66
	} else {
		goto L67
	}
L30:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27585320, 0, 1))))
	if v117 == int32(0) {
		v182 = v108
		goto L35
	} else {
		goto L36
	}
L31:
	;
	v110 = F__Z18trx_is_interruptedPK5trx_t(m, v24)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L4
	} else {
		goto L32
	}
L32:
	;
	if v110 == int32(0) {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4))) = int32(12)
	v390 = v108
	goto L25
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4))) = int32(16)
	goto L24
L35:
	;
	if v182 != int32(-1) {
		goto L26
	} else {
		goto L65
	}
L36:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	if v120 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v154 != 0 {
		goto L54
	} else {
		goto L55
	}
L38:
	;
	v154 = v120
	goto L37
L39:
	;
	goto L40
L40:
	;
	if v120 == v24 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v154 = v120
	goto L37
L42:
	;
	goto L43
L43:
	;
	v124 = int32(1)
	v126 = v120
	v131 = v124
	v134 = v124
	v135 = v24
	goto L44
L44:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 132, 4)))
	if v140 == int32(0) {
		v154 = v140
		goto L37
	} else {
		goto L46
	}
L45:
	;
	v154 = v140
	goto L37
L46:
	;
	v143 = int32(1)
	v146 = base.B2i32(v131 == v134)
	if v131 == v134 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v147 = v143
	goto L49
L48:
	;
	v147 = v131 + v143
	goto L49
L49:
	;
	if v131 == v134 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v148 = v126
	goto L52
L51:
	;
	v148 = v135
	goto L52
L52:
	;
	if v148 != v140 {
		v126 = v140
		v131 = v147
		v134 = v134 << (uint(v146) % 32)
		v135 = v148
		goto L44
	} else {
		goto L53
	}
L53:
	;
	goto L45
L54:
	;
	v166 = F__ZN8DeadlockL6reportEP5trx_tb(m, v24, int32(1))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L4
	} else {
		goto L57
	}
L55:
	;
	v171 = v108
	goto L56
L56:
	;
	v173 = base.AtomicLoad32_8u(m, v24, int32(192))
	if v173 != int32(1) {
		v182 = v171
		goto L35
	} else {
		goto L59
	}
L57:
	;
	if v166 == v24 {
		goto L34
	} else {
		goto L58
	}
L58:
	;
	v170 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v24, int32(128), 4)))))
	v171 = v170
	goto L56
L59:
	;
	if v171 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	F__ZN10lock_sys_t6cancelILb0EEE7dberr_tP5trx_tP9ib_lock_t(m, v24, v171)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L4
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	F__ZN10lock_sys_t14deadlock_checkEv(m)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L4
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	goto L34
L65:
	;
	goto L34
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4))) = int32(16)
	goto L24
L67:
	;
	goto L68
L68:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4)))
	if v218 != int32(15) {
		goto L24
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4))) = int32(0)
	goto L24
L70:
	;
	v225 = int32(27585568)
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585568, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585568, 0, 8))) = v227 + int64(524289)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4)))
	switch v231 {
	case 0:
		goto L74
	default:
		v326 = v182
		goto L73
	case 15:
		goto L75
	}
L73:
	;
	if v71 != int32(1) {
		goto L105
	} else {
		goto L106
	}
L74:
	;
	v235 = v24 + int32(136)
	if v101 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4))) = int32(0)
	goto L74
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4))) = int32(12)
	v326 = v310
	goto L73
L77:
	;
	v240 = v182
	goto L80
L78:
	;
	goto L79
L79:
	;
	if v182 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L80:
	;
	if v240 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4))) = int32(33)
	v271 = int32(27585596)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585596, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585596, 0, 4))) = v273 + int32(1)
	v326 = v258
	goto L73
L82:
	;
	v326 = int32(0)
	goto L73
L83:
	;
	goto L84
L84:
	;
	v256 = F___pthread_cond_timedwait(m, v235, int32(27585536), v17)
	mBase = m.M
	v258 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v24, int32(128), 4)))))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4)))
	switch v259 - int32(12) {
	case 0, 4:
		v326 = v258
		goto L73
	default:
		goto L85
	}
L85:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1438, 1))))
	if v262 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v265 = F__Z18trx_is_interruptedPK5trx_t(m, v24)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L4
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	if v256 == int32(0) {
		v240 = v258
		goto L80
	} else {
		goto L91
	}
L89:
	;
	if v265 != 0 {
		v310 = v258
		goto L76
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	goto L81
L92:
	;
	v326 = int32(0)
	goto L73
L93:
	;
	goto L94
L94:
	;
	goto L95
L95:
	;
	v296 = F___pthread_cond_timedwait(m, v235, int32(27585536), int32(0))
	mBase = m.M
	goto L97
L96:
	;
	v326 = int32(0)
	goto L73
L97:
	;
	v298 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v24, int32(128), 4)))))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4)))
	switch v299 - int32(12) {
	case 0, 4:
		v326 = v298
		goto L73
	default:
		goto L98
	}
L98:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1438, 1))))
	if v302 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v305 = F__Z18trx_is_interruptedPK5trx_t(m, v24)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L4
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	if v298 != 0 {
		goto L95
	} else {
		goto L104
	}
L102:
	;
	if v305 != 0 {
		v310 = v298
		goto L76
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	goto L96
L105:
	;
	if v326 == int32(0) {
		goto L24
	} else {
		goto L112
	}
L106:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1464, 4)))
	v344 = m.G0
	v345 = int32(16)
	v346 = v344 - v345
	m.G0 = v346
	v349 = F___clock_gettime(m, int32(0), v346)
	mBase = m.M
	v350 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 8)))
	v351 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 8, 4))))
	m.G0 = v346 + v345
	v358 = base.I64_div_u_s(v351, int64(1000))
	v359 = v350*int64(1000000) + v358
	goto L107
L107:
	;
	v360 = int32(27585568)
	v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585568, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585568, 0, 8))) = v362 - int64(1)
	if base.Ui64(v359) < base.Ui64(v51) {
		goto L105
	} else {
		goto L108
	}
L108:
	;
	v367 = int32(27585576)
	v370 = base.I64_div_u_s(v359-v51, int64(1000))
	v372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585576, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585576, 0, 8))) = v370 + v372
	v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585584, 0, 8)))
	if base.Ui64(v376) < base.Ui64(v370) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585584, 0, 8))) = v370
	goto L111
L110:
	;
	goto L111
L111:
	;
	v380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 7456, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 7456, 8))) = v380 + v370
	goto L105
L112:
	;
	v390 = v326
	goto L25
L113:
	;
	F__ZN10lock_sys_t14deadlock_checkEv(m)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L4
	} else {
		goto L114
	}
L114:
	;
	goto L24
L115:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1496, 4)))
	v426 = v425
	goto L7
}
func F__Z9thd_whereP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7180, 4)))
	switch v4 - int32(1) {
	case 0, 1:
		v48 = int32(8718414)
		return v48
	case 2:
		return int32(8780549)
	case 3, 4:
		return int32(8719631)
	case 5:
		return int32(8757505)
	case 6:
		return int32(8730367)
	case 7:
		return int32(8754702)
	case 8:
		return int32(8775650)
	case 9:
		return int32(8729411)
	case 10:
		return int32(8747878)
	case 11:
		return int32(8736482)
	case 12:
		return int32(8774241)
	case 13:
		return int32(8767672)
	case 14:
		return int32(8777234)
	case 15:
		return int32(8719562)
	case 16:
		return int32(8767042)
	case 17:
		return int32(8719622)
	case 18:
		return int32(8775327)
	case 19:
		return int32(8750676)
	case 20:
		return int32(8749295)
	case 21:
		return int32(8794751)
	case 22:
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7176, 4)))
		return v45
	default:
		v48 = int32(8749509)
		return v48
	}
}
