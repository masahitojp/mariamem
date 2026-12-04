package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL18bka_range_seq_initPvjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4)))
	m.T0[v6].(func(*base.Module, int32, int32))(m, l0, int32(0))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZL18get_sys_var_lengthPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	return v6
}
func F__ZL18i_s_cmp_reset_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12588)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18745232)
	return int32(0)
}
func F__ZL18lock_table_dequeueP9ib_lock_tb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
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
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v76 int32
	_ = v76
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v126 int32
	_ = v126
	var v146 int32
	_ = v146
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v230 int64
	_ = v230
	var v232 int64
	_ = v232
	var v235 int64
	_ = v235
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v250 int64
	_ = v250
	var v252 int64
	_ = v252
	var v255 int64
	_ = v255
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	switch v20&int32(7) - int32(2) {
	case 0, 1:
		goto L3
	case 2:
		goto L4
	default:
		goto L2
	}
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1284, 4)))
	if v181 != 0 {
		goto L37
	} else {
		goto L38
	}
L3:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4))) = v165 - int32(1)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(328), 4)))))
	if v26 != v18 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L34
	} else {
		goto L35
	}
L8:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704429), int32(3987))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L7
	} else {
		goto L33
	}
L9:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 332, 4))) = v126 - int32(1)
	goto L2
L10:
	;
	v28 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(328), 4))), uint32(v28))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1564, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1568, 4)))
	v34 = v32 << (uint(int32(2)) % 32)
	v36 = v34 - int32(4)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v36)), 0, 4)))
	if l0 == v38 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v36 == int32(0) {
		v76 = v31
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	if v38 != 0 {
		goto L22
	} else {
		goto L23
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1568, 4))) = (v76 - v31) >> (uint(int32(2)) % 32)
	goto L9
L15:
	;
	v44 = v34
	goto L17
L16:
	;
	v76 = v54 - int32(4)
	goto L14
L17:
	;
	v54 = v44 + v31
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54-int32(8))), 0, 4)))
	if v57 != 0 {
		goto L16
	} else {
		goto L19
	}
L18:
	;
	v76 = v31
	goto L14
L19:
	;
	v58 = int32(4)
	v59 = v44 - v58
	if v59 != v58 {
		v44 = v59
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v92 = v34
	goto L27
L22:
	;
	if v36 == int32(0) {
		goto L8
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8589219), int32(8704429), int32(3975))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L7
	} else {
		goto L26
	}
L25:
	;
	goto L21
L26:
	;
	goto L1
L27:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+(v31-int32(8)))), 0, 4)))
	if l0 != v103 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v31-int32(8))), 0, 4))) = int32(0)
	goto L9
L29:
	;
	v105 = int32(4)
	v106 = v92 - v105
	if v106 != v105 {
		v92 = v106
		goto L27
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	goto L8
L33:
	;
	goto L1
L34:
	;
	return
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L34
	} else {
		goto L104
	}
L37:
	;
	v183 = v18 + int32(1284)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1296, 4)))
	v185 = l0 + v184
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
	if v186 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	goto L39
L39:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L34
	} else {
		goto L103
	}
L40:
	;
	if v192 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+v184)), 0, 4))) = v188
	v192 = v188
	goto L40
L42:
	;
	goto L43
L43:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1292, 4))) = v190
	v192 = v190
	goto L40
L44:
	;
	v194 = v192 + v184
	goto L46
L45:
	;
	v194 = v183
	goto L46
L46:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4))) = v195
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8))) = int64(0)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = v199 - int32(1)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 356, 4)))
	if v203 == int32(0) {
		goto L36
	} else {
		goto L47
	}
L47:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v206 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v211 != 0 {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 44, 4))) = v207
	v211 = v207
	goto L48
L50:
	;
	goto L51
L51:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 364, 4))) = v209
	v211 = v209
	goto L48
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(0)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 356, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 356, 4))) = v217 - int32(1)
	v222 = int32(0)
	v223 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
	if v223&int32(8192) == v222 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 48, 4))) = v212
	goto L52
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 360, 4))) = v212
	goto L52
L56:
	;
	v242 = int32(0)
	v243 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
	if v243&int32(16384) == v242 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v228 = int32(27551912)
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551912, 0, 8)))
	v232 = v230 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551912, 0, 8))) = v232
	v235 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551920, 0, 8)))
	if v230 < v235 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551920, 0, 8))) = v232
	goto L56
L59:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v261&int32(6) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	v248 = int32(27552008)
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
	v252 = v250 - int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v252
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552024, 0, 8)))
	if v255 < v250 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552024, 0, 8))) = v252
	goto L59
L62:
	;
	m.G0 = v15 + int32(16)
	return
L63:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4)))
	if v266 == int32(0) {
		goto L62
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	if v19 == int32(0) {
		goto L62
	} else {
		goto L67
	}
L66:
	;
	goto L65
L67:
	;
	v273 = l1
	v274 = int32(0)
	v278 = v19
	goto L68
L68:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 57, 1))))
	if v284&int32(1) != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if v389&int32(1) == int32(0) {
		goto L62
	} else {
		goto L102
	}
L70:
	;
	if v273&int32(1) == int32(0) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	v388 = v273
	v389 = v274
	goto L72
L72:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 48, 4)))
	if v399 != 0 {
		v273 = v388
		v274 = v389
		v278 = v399
		goto L68
	} else {
		goto L101
	}
L73:
	;
	v292 = F___pthread_mutex_lock(m, int32(27587712))
	mBase = m.M
	v294 = int32(1)
	goto L75
L74:
	;
	v294 = v274
	goto L75
L75:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 4)))
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 56, 1))))
	if v296&int32(6) == int32(0) {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v388 = int32(1)
	v389 = v294
	goto L72
L77:
	;
	if v347 != 0 {
		goto L89
	} else {
		goto L90
	}
L78:
	;
	v347 = int32(0)
	goto L77
L79:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 336, 4)))
	if v301 == int32(0) {
		goto L78
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 360, 4)))
	if v304 == v278 {
		goto L78
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	v307 = v304
	goto L84
L84:
	;
	v318 = F__Z16lock_has_to_waitPK9ib_lock_tS1_(m, v278, v307)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L34
	} else {
		goto L86
	}
L85:
	;
	goto L78
L86:
	;
	if v318 != 0 {
		v347 = v307
		goto L77
	} else {
		goto L87
	}
L87:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 48, 4)))
	if v320 != v278 {
		v307 = v320
		goto L84
	} else {
		goto L88
	}
L88:
	;
	goto L85
L89:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v348
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 132, 4))) = v348
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 132, 4)))
	if v352 == int32(0) {
		goto L76
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	goto L96
L92:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27587496, 0, 1))))
	if v356 == int32(0) {
		goto L76
	} else {
		goto L93
	}
L93:
	;
	F__ZNSt3__23setIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7emplaceB8ne200100IJRS2_EEENS_4pairINS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEEDpOT_(m, v15+int32(4), int32(27587776), v15+int32(12))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L34
	} else {
		goto L94
	}
L94:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 1))))
	if v366 != int32(1) {
		goto L76
	} else {
		goto L95
	}
L95:
	;
	v370 = int32(1)
	base.AtomicStore32_8(m, int32(27587792), int32(0), v370)
	goto L76
L96:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v376 = F___pthread_mutex_unlock(m, v373+int32(88))
	mBase = m.M
	goto L97
L97:
	;
	F__ZL10lock_grantP9ib_lock_t(m, v278)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L34
	} else {
		goto L99
	}
L99:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__ZN5trx_t10mutex_lockEv(m, v382)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L34
	} else {
		goto L100
	}
L100:
	;
	goto L76
L101:
	;
	goto L69
L102:
	;
	v405 = F___pthread_mutex_unlock(m, int32(27587712))
	mBase = m.M
	goto L62
L103:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL18my_mb_wc_item_namePK15charset_info_stPmPKhS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v16 = v7
		} else {
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v11 | int32(2097152)
			v16 = int32(1)
		}
		return v16
	}
}
func F__ZL18row_purge_poss_secP12purge_node_tP12dict_index_tPK8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v298 int32
	_ = v298
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v464 int32
	_ = v464
	var v470 int32
	_ = v470
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v542 int32
	_ = v542
	var v553 int32
	_ = v553
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v618 int32
	_ = v618
	var v650 int32
	_ = v650
	var v656 int32
	_ = v656
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v705 int32
	_ = v705
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int64
	_ = v720
	var v721 int32
	_ = v721
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v739 int32
	_ = v739
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v834 int32
	_ = v834
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v916 int32
	_ = v916
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v981 int32
	_ = v981
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1011 int32
	_ = v1011
	var v1017 int32
	_ = v1017
	var v1026 int32
	_ = v1026
	var v1033 int32
	_ = v1033
	var v1052 int32
	_ = v1052
	var v1064 int64
	_ = v1064
	var v1070 int32
	_ = v1070
	var v1091 int32
	_ = v1091
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1100 int32
	_ = v1100
	var v1107 int32
	_ = v1107
	var v1110 int32
	_ = v1110
	var v1111 int64
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1127 int32
	_ = v1127
	var v1158 int32
	_ = v1158
	var v1174 int32
	_ = v1174
	var v1179 int32
	_ = v1179
	var v1204 int32
	_ = v1204
	var v1206 int32
	_ = v1206
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1244 int32
	_ = v1244
	var v1269 int32
	_ = v1269
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1279 int32
	_ = v1279
	var v1288 int32
	_ = v1288
	var v1290 int32
	_ = v1290
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1319 int32
	_ = v1319
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1329 int32
	_ = v1329
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1342 int32
	_ = v1342
	var v1347 int32
	_ = v1347
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1431 int32
	_ = v1431
	var v1433 int32
	_ = v1433
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1483 int32
	_ = v1483
	var v1503 int32
	_ = v1503
	var v1504 int32
	_ = v1504
	var v1507 int32
	_ = v1507
	var v1508 int32
	_ = v1508
	var v1517 int32
	_ = v1517
	var v1520 int32
	_ = v1520
	var v1527 int32
	_ = v1527
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1540 int32
	_ = v1540
	var v1565 int32
	_ = v1565
	var v1567 int32
	_ = v1567
	var v1597 int32
	_ = v1597
	var v1600 int32
	_ = v1600
	var v1601 int32
	_ = v1601
	var v1606 int32
	_ = v1606
	var v1631 int32
	_ = v1631
	var v1633 int32
	_ = v1633
	var v1663 int32
	_ = v1663
	var v1666 int32
	_ = v1666
	var v1673 int32
	_ = v1673
	var v1698 int32
	_ = v1698
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1713 int32
	_ = v1713
	var v1718 int32
	_ = v1718
	var v1726 int32
	_ = v1726
	var v1730 int32
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1734 int32
	_ = v1734
	var v1735 int32
	_ = v1735
	var v1738 int32
	_ = v1738
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1754 int32
	_ = v1754
	var v1758 int32
	_ = v1758
	var v1761 int32
	_ = v1761
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1766 int32
	_ = v1766
	var v1772 int32
	_ = v1772
	var v1779 int32
	_ = v1779
	var v1790 int32
	_ = v1790
	var v1811 int32
	_ = v1811
	var v1814 int32
	_ = v1814
	var v1815 int32
	_ = v1815
	var v1816 int32
	_ = v1816
	var v1823 int32
	_ = v1823
	var v1850 int32
	_ = v1850
	var v1851 int32
	_ = v1851
	var v1855 int32
	_ = v1855
	var v1857 int32
	_ = v1857
	var v1858 int32
	_ = v1858
	var v1860 int32
	_ = v1860
	var v1863 int32
	_ = v1863
	var v1864 int32
	_ = v1864
	var v1874 int32
	_ = v1874
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1939 int32
	_ = v1939
	var v1942 int32
	_ = v1942
	var v1949 int32
	_ = v1949
	var v1972 int32
	_ = v1972
	var v1975 int32
	_ = v1975
	var v1976 int32
	_ = v1976
	var v1977 int32
	_ = v1977
	var v1978 int32
	_ = v1978
	var v1980 int32
	_ = v1980
	var v1981 int32
	_ = v1981
	var v1985 int32
	_ = v1985
	var v1988 int32
	_ = v1988
	var v1989 int32
	_ = v1989
	var v1993 int32
	_ = v1993
	var v1994 int32
	_ = v1994
	var v1997 int32
	_ = v1997
	var v1999 int32
	_ = v1999
	var v2000 int32
	_ = v2000
	var v2001 int32
	_ = v2001
	var v2005 int32
	_ = v2005
	var v2008 int32
	_ = v2008
	var v2011 int32
	_ = v2011
	var v2018 int32
	_ = v2018
	var v2022 int32
	_ = v2022
	var v2034 int32
	_ = v2034
	var v2035 int32
	_ = v2035
	var v2059 int32
	_ = v2059
	var v2061 int32
	_ = v2061
	var v2062 int32
	_ = v2062
	var v2063 int32
	_ = v2063
	var v2066 int32
	_ = v2066
	var v2067 int32
	_ = v2067
	var v2069 int32
	_ = v2069
	var v2070, v2070__h uint64
	_, _ = v2070, v2070__h
	var v2073 int32
	_ = v2073
	var v2074 int32
	_ = v2074
	var v2075 int32
	_ = v2075
	var v2076 int32
	_ = v2076
	var v2077 int32
	_ = v2077
	var v2080, v2080__h uint64
	_, _ = v2080, v2080__h
	var v2086 int32
	_ = v2086
	var v2095 int32
	_ = v2095
	var v2120 int32
	_ = v2120
	var v2121 int32
	_ = v2121
	var v2122 int32
	_ = v2122
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2125 int32
	_ = v2125
	var v2127 int32
	_ = v2127
	var v2128, v2128__h uint64
	_, _ = v2128, v2128__h
	var v2162 int32
	_ = v2162
	var v2174 int32
	_ = v2174
	var v2175 int32
	_ = v2175
	var v2199 int32
	_ = v2199
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2203 int32
	_ = v2203
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2209 int32
	_ = v2209
	var v2210, v2210__h uint64
	_, _ = v2210, v2210__h
	var v2213 int32
	_ = v2213
	var v2214 int32
	_ = v2214
	var v2215 int32
	_ = v2215
	var v2216 int32
	_ = v2216
	var v2217 int32
	_ = v2217
	var v2220, v2220__h uint64
	_, _ = v2220, v2220__h
	var v2226 int32
	_ = v2226
	var v2235 int32
	_ = v2235
	var v2260 int32
	_ = v2260
	var v2261 int32
	_ = v2261
	var v2262 int32
	_ = v2262
	var v2263 int32
	_ = v2263
	var v2264 int32
	_ = v2264
	var v2265 int32
	_ = v2265
	var v2267 int32
	_ = v2267
	var v2268, v2268__h uint64
	_, _ = v2268, v2268__h
	var v2300 int32
	_ = v2300
	var v2303 int32
	_ = v2303
	var v2309 int32
	_ = v2309
	var v2310 int32
	_ = v2310
	var v2316 int32
	_ = v2316
	var v2334 int32
	_ = v2334
	var v2335 int32
	_ = v2335
	var v2338 int32
	_ = v2338
	var v2341 int32
	_ = v2341
	var v2345 int32
	_ = v2345
	var v2348 int32
	_ = v2348
	var v2351 int32
	_ = v2351
	var v2355 int32
	_ = v2355
	var v2356 int32
	_ = v2356
	var v2359 int32
	_ = v2359
	var v2360 int32
	_ = v2360
	var v2365 int32
	_ = v2365
	var v2367 int32
	_ = v2367
	var v2368 int32
	_ = v2368
	var v2369 int32
	_ = v2369
	var v2377 int32
	_ = v2377
	var v2381 int32
	_ = v2381
	var v2386 int32
	_ = v2386
	var v2387 int32
	_ = v2387
	var v2395 int32
	_ = v2395
	var v2405 int32
	_ = v2405
	var v2406 int32
	_ = v2406
	var v2428 int32
	_ = v2428
	var v2431 int32
	_ = v2431
	var v2432 int32
	_ = v2432
	var v2435 int32
	_ = v2435
	var v2437 int32
	_ = v2437
	var v2444 int32
	_ = v2444
	var v2445 int32
	_ = v2445
	var v2446 int32
	_ = v2446
	var v2447 int32
	_ = v2447
	var v2452 int32
	_ = v2452
	var v2455 int32
	_ = v2455
	var v2467 int32
	_ = v2467
	var v2468 int32
	_ = v2468
	var v2492 int32
	_ = v2492
	var v2494 int32
	_ = v2494
	var v2495 int32
	_ = v2495
	var v2496 int32
	_ = v2496
	var v2499 int32
	_ = v2499
	var v2500 int32
	_ = v2500
	var v2502 int32
	_ = v2502
	var v2503, v2503__h uint64
	_, _ = v2503, v2503__h
	var v2506 int32
	_ = v2506
	var v2507 int32
	_ = v2507
	var v2508 int32
	_ = v2508
	var v2509 int32
	_ = v2509
	var v2510 int32
	_ = v2510
	var v2513, v2513__h uint64
	_, _ = v2513, v2513__h
	var v2519 int32
	_ = v2519
	var v2528 int32
	_ = v2528
	var v2553 int32
	_ = v2553
	var v2554 int32
	_ = v2554
	var v2555 int32
	_ = v2555
	var v2556 int32
	_ = v2556
	var v2557 int32
	_ = v2557
	var v2558 int32
	_ = v2558
	var v2560 int32
	_ = v2560
	var v2561, v2561__h uint64
	_, _ = v2561, v2561__h
	var v2593 int32
	_ = v2593
	var v2594 int32
	_ = v2594
	var v2596 int32
	_ = v2596
	var v2597 int32
	_ = v2597
	var v2600 int32
	_ = v2600
	var v2610 int32
	_ = v2610
	var v2614 int32
	_ = v2614
	var v2634 int32
	_ = v2634
	var v2635 int32
	_ = v2635
	var v2636 int32
	_ = v2636
	var v2638 int32
	_ = v2638
	var v2641 int32
	_ = v2641
	var v2645 int32
	_ = v2645
	var v2646 int32
	_ = v2646
	var v2647 int32
	_ = v2647
	var v2648 int32
	_ = v2648
	var v2651 int32
	_ = v2651
	var v2652 int32
	_ = v2652
	var v2653 int32
	_ = v2653
	var v2654 int32
	_ = v2654
	var v2658 int32
	_ = v2658
	var v2659 int32
	_ = v2659
	var v2667 int32
	_ = v2667
	var v2668 int32
	_ = v2668
	var v2690 int32
	_ = v2690
	var v2697 int32
	_ = v2697
	var v2720 int32
	_ = v2720
	var v2721 int32
	_ = v2721
	var v2726 int32
	_ = v2726
	var v2751 int32
	_ = v2751
	var v2753 int32
	_ = v2753
	var v2783 int32
	_ = v2783
	var v2786 int32
	_ = v2786
	var v2793 int32
	_ = v2793
	var v2818 int32
	_ = v2818
	var v2820 int32
	_ = v2820
	var v2824 int32
	_ = v2824
	var v2826 int32
	_ = v2826
	var v2829 int32
	_ = v2829
	var v2844 int32
	_ = v2844
	var v2857 int32
	_ = v2857
	var v2859 int32
	_ = v2859
	var v2862 int32
	_ = v2862
	var v2877 int32
	_ = v2877
	var v2883 int32
	_ = v2883
	var v2885 int32
	_ = v2885
	v5 = int32(0)
	v30 = m.G0
	v32 = v30 - int32(1056)
	m.G0 = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v35 = int32(1)
	v37 = F__ZL25row_purge_reposition_pcur14btr_latch_modeP12purge_node_tP5mtr_t(m, v35, l0, l3)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v37 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v45
	v50 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v45, int32(1024), v45)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v2857 = l3
	v2859 = v35
	v2862 = v32
	v2877 = v34
	goto L5
L5:
	;
	v2883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2857)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v2857, v2877, v2883)
	mBase = m.M
	v2885 = m.ExcPending
	if v2885 != 0 {
		goto L1
	} else {
		goto L344
	}
L6:
	;
	if v50 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v50
	goto L9
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v50
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	v70 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v43, v44, int32(0), int32(base.Ui32(v62)>>(uint(int32(20))%32))&int32(1023), int32(-1), v32+int32(8))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v70
	v75 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 2))))
	if int32(0) <= v75 {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = int32(1)
	v2857 = v2824
	v2859 = v2826
	v2862 = v2829
	v2877 = v2844
	goto L5
L12:
	;
	v2720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v2721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2720)), 8, 4)))
	if v2721 != 0 {
		goto L331
	} else {
		goto L332
	}
L13:
	;
	v1480 = v1451
	v1481 = v1452
	v1483 = v43
	goto L190
L14:
	;
	v1431 = int32(0)
	v1433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	v1441 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v43, v44, v1431, int32(base.Ui32(v1433)>>(uint(int32(20))%32))&int32(1023), int32(-1), v32+int32(8))
	mBase = m.M
	v1442 = m.ExcPending
	if v1442 != 0 {
		goto L1
	} else {
		goto L189
	}
L15:
	;
	v2697 = int32(0)
	goto L12
L16:
	;
	v78 = int32(-6)
	goto L18
L17:
	;
	v78 = int32(-5)
	goto L18
L18:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v78)), 0, 1))))
	if v80&int32(32) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v88 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(2), v44, v43, v70, int32(0), v32, v87)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L1
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v1342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v1342&int32(32) == int32(0) {
		v1451 = v5
		v1452 = v5
		goto L13
	} else {
		goto L180
	}
L22:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v90&int32(32) != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v97 = int32(base.Ui32(v93)>>(uint(int32(14))%32)) & int32(4095)
	if v97 != 0 {
		v115 = v97
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v1275 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v88, v1272, l1, v1273, int32(0))
	mBase = m.M
	v1276 = m.ExcPending
	if v1276 != 0 {
		goto L1
	} else {
		goto L170
	}
L26:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v43)), 6, 1))))
	if v117&int32(128) != 0 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(28))), 0, 4)))
	v104 = int32(base.Ui32(v100)>>(uint(int32(10))%32)) & int32(1023)
	if v104 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v115 = int32(0)
	goto L26
L29:
	;
	goto L30
L30:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v104<<(uint(int32(1))%32))), 4, 2))))
	v115 = v112 & int32(16383)
	goto L26
L31:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v122&int32(1) != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v202 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v88, v199, l1, v200, int32(0))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L1
	} else {
		goto L47
	}
L34:
	;
	v127 = v122 & int32(-2)
	goto L36
L35:
	;
	v127 = int32(0)
	goto L36
L36:
	;
	v128 = F__Z26row_vers_build_clust_v_colP8dtuple_tP12dict_index_tS2_P16mem_block_info_tP5TABLE(m, v88, v44, l1, v121, v127)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	if v128 == int32(0) {
		v2697 = v5
		goto L12
	} else {
		goto L38
	}
L38:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v135 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v88, v132, l1, v133, int32(0))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L1
	} else {
		goto L39
	}
L39:
	;
	if v135 == int32(0) {
		goto L14
	} else {
		goto L40
	}
L40:
	;
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v139 == int32(0) {
		v2697 = v5
		goto L12
	} else {
		goto L41
	}
L41:
	;
	v148 = int32(8)
	v150 = v5
	goto L42
L42:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v173 = v172 + v148
	v174 = int32(8)
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v174)), 0, 1))))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+int32(4))), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173-v174)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	v186 = v185 + v148
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186-v174)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v191 = F__Z8cmp_datammbPKhmS0_m(m, v176, v179, int32(0), v183, v184, v189, v190)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L1
	} else {
		goto L44
	}
L43:
	;
	v2697 = v5
	goto L12
L44:
	;
	if v191 != 0 {
		goto L14
	} else {
		goto L45
	}
L45:
	;
	v196 = v150 + int32(1)
	v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v196) < base.Ui32(v197) {
		v148 = v148 + int32(20)
		v150 = v196
		goto L42
	} else {
		goto L46
	}
L46:
	;
	goto L43
L47:
	;
	if v202 == int32(0) {
		goto L14
	} else {
		goto L48
	}
L48:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+int32(8))), 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1048, 4))) = int32(0)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+int32(44))), 0, 4)))
	v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v219 = v217 & int32(1023)
	if v219 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v228 = v223
	v229 = v208
	v230 = v219 * int32(12)
	v231 = v222
	v235 = v5
	goto L52
L50:
	;
	v298 = v5
	goto L51
L51:
	;
	v317 = int32(base.Ui32(v215) >> (uint(int32(20)) % 32))
	v319 = v317 & int32(1023)
	v320 = int32(0)
	v323 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v320, int32(1024), v320)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L1
	} else {
		goto L61
	}
L52:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 1, 1))))
	if v254&int32(32) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v298 = v278
	goto L51
L54:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(16))), 0, 1))))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(12))), 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v267 = int32(8)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v267)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v267)), 0, 4)))
	v274 = F__Z8cmp_datammbPKhmS0_m(m, v261, v264, int32(0), v266, v269, v270, v273)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L1
	} else {
		goto L57
	}
L55:
	;
	v278 = v235
	goto L56
L56:
	;
	v279 = int32(20)
	v283 = int32(12)
	v286 = v230 - v283
	if v286 != 0 {
		v228 = v228 + v279
		v229 = v229 + v279
		v230 = v286
		v231 = v231 + v283
		v235 = v278
		goto L52
	} else {
		goto L59
	}
L57:
	;
	if v274 != 0 {
		goto L14
	} else {
		goto L58
	}
L58:
	;
	v278 = v235 + int32(1)
	goto L56
L59:
	;
	goto L53
L60:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+int32(36))), 0, 4)))
	v341 = int32(20)
	v342 = v319 * v341
	v346 = (v342 + v341) & int32(65528)
	v347 = v340 + v346
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+int32(24))), 0, 4)))
	if base.Ui32(v350) < base.Ui32(v347) {
		goto L65
	} else {
		goto L66
	}
L61:
	;
	if v323 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v337 = v328
	goto L60
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 4))) = v323
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 4, 4))) = v323
	v337 = v323
	goto L60
L65:
	;
	v354 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v323, v342+int32(16))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L1
	} else {
		goto L68
	}
L66:
	;
	v360 = v337
	v361 = v340
	v362 = v347
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+int32(36))), 0, 4))) = v362
	v366 = v360 + v361
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 6, 2))) = uint16(v319)
	v368 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))) = uint8(v368)
	v372 = v366 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 2, 4))) = v368
	if v319 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(36))), 0, 4)))
	v360 = v354
	v361 = v358
	v362 = v358 + v346
	goto L67
L69:
	;
	v377 = v372
	goto L71
L70:
	;
	v377 = v368
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v366
	v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 6, 2))))
	if v380 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v386 = int32(8)
	v388 = v368
	goto L75
L73:
	;
	goto L74
L74:
	;
	if v319 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4)))
	v412 = v411 + v386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4))) = int32(-1)
	v416 = v412 + int32(8)
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4))) = v417 & int32(-256)
	v422 = v412 - int32(4)
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
	v425 = v423 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))) = uint8(v425)
	v430 = v388 + int32(1)
	v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 6, 2))))
	if base.Ui32(v430) < base.Ui32(v431) {
		v386 = v386 + int32(20)
		v388 = v430
		goto L75
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	goto L76
L78:
	;
	v650 = v44 + int32(28)
	v656 = v43
	v668 = v5
	v669 = v209
	goto L93
L79:
	;
	v464 = int32(0)
	if v319 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	base.MemoryFill(m, v32+int32(16), int32(0), v319)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v470 = v317 & int32(3)
	if base.Ui32(int32(4)) <= base.Ui32(v319) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v480 = int32(76)
	v483 = v464
	goto L86
L84:
	;
	v553 = v464
	goto L85
L85:
	;
	v583 = v553*int32(20) + int32(16)
	v584 = v470
	goto L90
L86:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 12, 4)))
	v509 = v506 + v480 - int32(60)
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4)))
	v511 = int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4))) = v510 & v511
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 12, 4)))
	v518 = v515 + v480 - int32(40)
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4))) = v519 & v511
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 12, 4)))
	v527 = v524 + v480 - int32(20)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = v528 & v511
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 12, 4)))
	v534 = v533 + v480
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4))) = v535 & v511
	v542 = v483 + int32(4)
	if v317&int32(1020) != v542 {
		v480 = v480 + int32(80)
		v483 = v542
		goto L86
	} else {
		goto L88
	}
L87:
	;
	if v470 == int32(0) {
		goto L78
	} else {
		goto L89
	}
L88:
	;
	goto L87
L89:
	;
	v553 = v542
	goto L85
L90:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 12, 4)))
	v610 = v609 + v583
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 4))) = v611 & int32(-256)
	v618 = v584 - int32(1)
	if v618 != 0 {
		v583 = v583 + int32(20)
		v584 = v618
		goto L90
	} else {
		goto L92
	}
L91:
	;
	goto L78
L92:
	;
	goto L91
L93:
	;
	if base.Ui32(v216-v298) <= base.Ui32(v668) {
		v1158 = v668
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v1158 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L95:
	;
	goto L94
L96:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1048, 4)))
	v682 = int32(0)
	v685 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v682, int32(1024), v682)
	mBase = m.M
	v686 = m.ExcPending
	if v686 != 0 {
		goto L1
	} else {
		goto L97
	}
L97:
	;
	if v685 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 8, 4))) = v685
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 4, 4))) = v685
	goto L100
L99:
	;
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1048, 4))) = v685
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v700 = int32(base.Ui32(v696)>>(uint(int32(14))%32)) & int32(4095)
	if v700 != 0 {
		v715 = v700
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v716 = v656 + v715
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 9, 4)))
	v720 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716+int32(8))), 0, 1))))
	v721 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 6, 2))))
	v728 = F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m, v656, v44, v669, v685, v32+int32(1052), l3, int32(3), int32(0), v32+int32(4))
	mBase = m.M
	v729 = m.ExcPending
	if v729 != 0 {
		goto L1
	} else {
		goto L106
	}
L102:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4)))
	v705 = int32(base.Ui32(v701)>>(uint(int32(10))%32)) & int32(1023)
	if v705 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v715 = int32(0)
	goto L101
L104:
	;
	goto L105
L105:
	;
	v712 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+v705<<(uint(int32(1))%32))), 4, 2))))
	v715 = v712 & int32(16383)
	goto L101
L106:
	;
	if v681 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1052, 4)))
	if v796 == int32(0) {
		v1158 = v668
		goto L95
	} else {
		goto L114
	}
L108:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 8, 4)))
	if v732 == int32(0) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v739 = v732
	goto L110
L110:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v681, v739)
	mBase = m.M
	v766 = m.ExcPending
	if v766 != 0 {
		goto L1
	} else {
		goto L112
	}
L111:
	;
	goto L107
L112:
	;
	if v764 != 0 {
		v739 = v764
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	v808 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v796, v44, int32(0), int32(base.Ui32(v800)>>(uint(int32(20))%32))&int32(1023), int32(-1), v32+int32(1048))
	mBase = m.M
	v809 = m.ExcPending
	if v809 != 0 {
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v812 = v810 & int32(1023)
	if v812 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v821 = int32(0)
	v822 = int32(8)
	v834 = v668
	goto L119
L117:
	;
	v1052 = v668
	goto L118
L118:
	;
	v1064 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v1070 = int32(8)
	if v1064 == base.I64_extend_i32_u(int32(base.Ui32((v717^base.I32_rotr(v717, int32(16)))&int32(-16711936))>>(uint(v1070)%32))^base.I32_rotr(v717, v1070))|(base.I64_extend_i32_u(v721<<(uint(v1070)%32)|int32(base.Ui32(v721)>>(uint(v1070)%32)))&int64(65535)<<(uint(int64(40))%64)|v720<<(uint(int64(32))%64)) {
		v1158 = v1052
		goto L95
	} else {
		goto L148
	}
L119:
	;
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v847 = v846 + v821
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 0, 4)))
	v849 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 1, 1))))
	if v849&int32(32) == int32(0) {
		v1026 = v834
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v1052 = v1026
	goto L118
L121:
	;
	v1033 = v821 + int32(12)
	if v812*int32(12) != v1033 {
		v821 = v1033
		v822 = v822 + int32(20)
		v834 = v1026
		goto L119
	} else {
		goto L147
	}
L122:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 12, 4)))
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 24, 4)))
	v860 = int32(base.Ui32(v856)>>(uint(int32(10))%32)) & int32(1023)
	v863 = v855 + v860*int32(20)
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 16, 4)))
	v866 = v864 & int32(255)
	if v866 == int32(0) {
		v1026 = v834
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(16)+v860)), 0, 1))))
	if v872 != 0 {
		v1026 = v834
		goto L121
	} else {
		goto L124
	}
L124:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v874 = v873 + v822
	v875 = int32(8)
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 8, 4)))
	v880 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847+v875)), 0, 2))))
	v882 = v880 & int32(4095)
	if v882 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 12, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 0, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874-v875)), 0, 4)))
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 0, 4)))
	v909 = F__Z8cmp_datammbPKhmS0_m(m, v903, v904, int32(0), v906, v902, v907, v908)
	mBase = m.M
	v910 = m.ExcPending
	if v910 != 0 {
		goto L1
	} else {
		goto L131
	}
L126:
	;
	v902 = v877
	v903 = v866
	goto L125
L127:
	;
	goto L128
L128:
	;
	v885 = int32(-1)
	if v877 == v885 {
		v902 = v885
		v903 = v866
		goto L125
	} else {
		goto L129
	}
L129:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 12, 4)))
	v891 = int32(7)
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 0, 4)))
	v898 = F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m, v888, int32(base.Ui32(v864)>>(uint(int32(24))%32))&v891, int32(base.Ui32(v864)>>(uint(int32(27))%32))&v891, v882, v877, v897)
	mBase = m.M
	v899 = m.ExcPending
	if v899 != 0 {
		goto L1
	} else {
		goto L130
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 8, 4))) = v898
	v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 16, 1))))
	v902 = v898
	v903 = v901
	goto L125
L131:
	;
	if v909 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 4)))
	if v911 != 0 {
		goto L135
	} else {
		goto L136
	}
L133:
	;
	goto L134
L134:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 24, 4)))
	v1017 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(16)+int32(base.Ui32(v1011)>>(uint(int32(10))%32))&int32(1023))), 0, 1))) = uint8(v1017)
	v1026 = v834 + v1017
	goto L121
L135:
	;
	v916 = v911
	goto L138
L136:
	;
	goto L137
L137:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1048, 4)))
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 8, 4)))
	if v974 == int32(0) {
		goto L14
	} else {
		goto L142
	}
L138:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v323, v916)
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		goto L1
	} else {
		goto L140
	}
L139:
	;
	goto L137
L140:
	;
	if v941 != 0 {
		v916 = v941
		goto L138
	} else {
		goto L141
	}
L141:
	;
	goto L139
L142:
	;
	v981 = v974
	goto L143
L143:
	;
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v973, v981)
	mBase = m.M
	v1008 = m.ExcPending
	if v1008 != 0 {
		goto L1
	} else {
		goto L145
	}
L144:
	;
	goto L14
L145:
	;
	if v1006 != 0 {
		v981 = v1006
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	goto L120
L148:
	;
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v1095 = int32(base.Ui32(v1091)>>(uint(int32(14))%32)) & int32(4095)
	if v1095 != 0 {
		v1110 = v1095
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v1111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1052, 4)))
	v1113 = v1112 + v1110
	v1114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113)), 0, 2))))
	v1115 = int32(8)
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1113+int32(2))), 0, 4)))
	if base.Ui64(v1111) <= base.Ui64(base.I64_extend_i32_u(v1114<<(uint(v1115)%32)|int32(base.Ui32(v1114)>>(uint(v1115)%32)))&int64(65535)<<(uint(int64(32))%64)|base.I64_extend_i32_u(int32(base.Ui32((v1127^base.I32_rotr(v1127, int32(16)))&int32(-16711936))>>(uint(v1115)%32))^base.I32_rotr(v1127, v1115))) {
		v656 = v1112
		v668 = v1052
		v669 = v808
		goto L93
	} else {
		goto L154
	}
L150:
	;
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4)))
	v1100 = int32(base.Ui32(v1096)>>(uint(int32(10))%32)) & int32(1023)
	if v1100 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v1110 = int32(0)
	goto L149
L152:
	;
	goto L153
L153:
	;
	v1107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808+v1100<<(uint(int32(1))%32))), 4, 2))))
	v1110 = v1107 & int32(16383)
	goto L149
L154:
	;
	v1158 = v1052
	goto L95
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = int32(0)
	goto L157
L156:
	;
	goto L157
L157:
	;
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 4)))
	if v1174 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v1179 = v1174
	goto L161
L159:
	;
	goto L160
L160:
	;
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1048, 4)))
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 8, 4)))
	if v1237 == int32(0) {
		goto L15
	} else {
		goto L165
	}
L161:
	;
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v323, v1179)
	mBase = m.M
	v1206 = m.ExcPending
	if v1206 != 0 {
		goto L1
	} else {
		goto L163
	}
L162:
	;
	goto L160
L163:
	;
	if v1204 != 0 {
		v1179 = v1204
		goto L161
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	v1244 = v1237
	goto L166
L166:
	;
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1236, v1244)
	mBase = m.M
	v1271 = m.ExcPending
	if v1271 != 0 {
		goto L1
	} else {
		goto L168
	}
L167:
	;
	goto L15
L168:
	;
	if v1269 != 0 {
		v1244 = v1269
		goto L166
	} else {
		goto L169
	}
L169:
	;
	goto L167
L170:
	;
	if v1275 == int32(0) {
		v1451 = v5
		v1452 = v5
		goto L13
	} else {
		goto L171
	}
L171:
	;
	v1279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v1279 == int32(0) {
		goto L15
	} else {
		goto L172
	}
L172:
	;
	v1288 = int32(8)
	v1290 = v5
	goto L173
L173:
	;
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v1313 = v1312 + v1288
	v1314 = int32(8)
	v1316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313+v1314)), 0, 1))))
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313+int32(4))), 0, 4)))
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313-v1314)), 0, 4)))
	v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 4)))
	v1325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 8, 4)))
	v1326 = v1325 + v1288
	v1329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1326-v1314)), 0, 4)))
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1326)), 0, 4)))
	v1331 = F__Z8cmp_datammbPKhmS0_m(m, v1316, v1319, int32(0), v1323, v1324, v1329, v1330)
	mBase = m.M
	v1332 = m.ExcPending
	if v1332 != 0 {
		goto L1
	} else {
		goto L175
	}
L174:
	;
	v1451 = v5
	v1452 = int32(0)
	goto L13
L175:
	;
	if v1331 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v1338 = v1290 + int32(1)
	v1339 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v1338) < base.Ui32(v1339) {
		v1288 = v1288 + int32(20)
		v1290 = v1338
		goto L173
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	goto L174
L179:
	;
	goto L15
L180:
	;
	v1347 = int32(0)
	v1351 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1347, int32(100), v1347)
	mBase = m.M
	v1352 = m.ExcPending
	if v1352 != 0 {
		goto L1
	} else {
		goto L181
	}
L181:
	;
	if v1351 != 0 {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 8, 4))) = v1351
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 4, 4))) = v1351
	goto L184
L183:
	;
	goto L184
L184:
	;
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v1364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v1364&int32(1) != 0 {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v1369 = v1364 & int32(-2)
	goto L187
L186:
	;
	v1369 = v1347
	goto L187
L187:
	;
	v1370 = F__Z23row_vers_build_cur_vrowPKhP12dict_index_tPPtS2_yyP16mem_block_info_tS6_P5mtr_tP5TABLE(m, v43, v44, v32+int32(12), l1, v41, v42, v1363, v1351, l3, v1369)
	mBase = m.M
	v1371 = m.ExcPending
	if v1371 != 0 {
		goto L1
	} else {
		goto L188
	}
L188:
	;
	v1451 = v1351
	v1452 = v1370
	goto L13
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v1441
	v1451 = v1431
	v1452 = int32(0)
	goto L13
L190:
	;
	v1503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v1504 = int32(0)
	v1507 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1504, int32(1024), v1504)
	mBase = m.M
	v1508 = m.ExcPending
	if v1508 != 0 {
		goto L1
	} else {
		goto L192
	}
L192:
	;
	if v1507 != 0 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1507)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1507)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1507)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1507)), 8, 4))) = v1507
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1507)), 4, 4))) = v1507
	goto L195
L194:
	;
	goto L195
L195:
	;
	v1517 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v1517
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v1507
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	v1527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v1533 = F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m, v1483, v44, v1520, v1507, v32+int32(16), l3, int32(8), v1517, (v32+int32(4))&(v1527<<(uint(int32(18))%32)>>(uint(int32(31))%32)))
	mBase = m.M
	v1534 = m.ExcPending
	if v1534 != 0 {
		goto L1
	} else {
		goto L196
	}
L196:
	;
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503)), 8, 4)))
	if v1535 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v1540 = v1535
	goto L200
L198:
	;
	goto L199
L199:
	;
	v1597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	if v1597 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L200:
	;
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1503, v1540)
	mBase = m.M
	v1567 = m.ExcPending
	if v1567 != 0 {
		goto L1
	} else {
		goto L202
	}
L201:
	;
	goto L199
L202:
	;
	if v1565 != 0 {
		v1540 = v1565
		goto L200
	} else {
		goto L203
	}
L203:
	;
	goto L201
L204:
	;
	v1600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1600)), 8, 4)))
	if v1601 != 0 {
		goto L207
	} else {
		goto L208
	}
L205:
	;
	goto L206
L206:
	;
	v1702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	v1710 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1597, v44, int32(0), int32(base.Ui32(v1702)>>(uint(int32(20))%32))&int32(1023), int32(-1), v32+int32(8))
	mBase = m.M
	v1711 = m.ExcPending
	if v1711 != 0 {
		goto L1
	} else {
		goto L220
	}
L207:
	;
	v1606 = v1601
	goto L210
L208:
	;
	goto L209
L209:
	;
	v1663 = int32(1)
	if v1480 == int32(0) {
		v2824 = l3
		v2826 = v1663
		v2829 = v32
		v2844 = v34
		goto L11
	} else {
		goto L214
	}
L210:
	;
	v1631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1606)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1600, v1606)
	mBase = m.M
	v1633 = m.ExcPending
	if v1633 != 0 {
		goto L1
	} else {
		goto L212
	}
L211:
	;
	goto L209
L212:
	;
	if v1631 != 0 {
		v1606 = v1631
		goto L210
	} else {
		goto L213
	}
L213:
	;
	goto L211
L214:
	;
	v1666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 8, 4)))
	if v1666 == int32(0) {
		v2824 = l3
		v2826 = v1663
		v2829 = v32
		v2844 = v34
		goto L11
	} else {
		goto L215
	}
L215:
	;
	v1673 = v1666
	goto L216
L216:
	;
	v1698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1673)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1480, v1673)
	mBase = m.M
	v1700 = m.ExcPending
	if v1700 != 0 {
		goto L1
	} else {
		goto L218
	}
L217:
	;
	v2824 = l3
	v2826 = v1663
	v2829 = v32
	v2844 = v34
	goto L11
L218:
	;
	if v1698 != 0 {
		v1673 = v1698
		goto L216
	} else {
		goto L219
	}
L219:
	;
	goto L217
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v1710
	v1713 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v1713&int32(32) == int32(0) {
		v2405 = v1480
		v2406 = v1481
		goto L222
	} else {
		goto L223
	}
L221:
	;
	v2690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	v1480 = v2667
	v1481 = v2668
	v1483 = v2690
	goto L190
L222:
	;
	v2428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	v2431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	v2432 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2431)), 4, 2))))
	if int32(0) <= v2432 {
		goto L308
	} else {
		goto L309
	}
L223:
	;
	v1718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if v1718 != 0 {
		goto L227
	} else {
		goto L228
	}
L224:
	;
	v1972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1949)), 8, 4)))
	v1975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1972+int32(24))), 0, 4)))
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v1977 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 6, 2))))
	v1978 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 2, 2))))
	v1980 = int32(20)
	v1981 = (v1977 + v1978) * v1980
	v1985 = (v1981 + v1980) & int32(8388600)
	v1988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1972+int32(36))), 0, 4)))
	v1989 = v1985 + v1988
	if base.Ui32(v1975) < base.Ui32(v1989) {
		goto L265
	} else {
		goto L266
	}
L225:
	;
	if v1911 == v1480 {
		v1949 = v1480
		goto L224
	} else {
		goto L262
	}
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v1815
	v1911 = int32(0)
	v1912 = v1815
	goto L225
L227:
	;
	v1726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v1730 = int32(base.Ui32(v1726)>>(uint(int32(10))%32)) & int32(1023)
	if v1730 != 0 {
		goto L231
	} else {
		goto L232
	}
L228:
	;
	goto L229
L229:
	;
	if v1481 != 0 {
		v2405 = v1480
		v2406 = v1481
		goto L222
	} else {
		goto L261
	}
L230:
	;
	if v1811 != 0 {
		v2667 = v1480
		v2668 = v1481
		goto L221
	} else {
		goto L246
	}
L231:
	;
	v1731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1718)), 12, 4)))
	v1734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v1738 = int32(0)
	goto L234
L232:
	;
	goto L233
L233:
	;
	v1811 = int32(0)
	goto L230
L234:
	;
	v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1735+v1738*int32(12))), 0, 4)))
	v1749 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748)), 1, 1))))
	if v1749&int32(32) == int32(0) {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	goto L233
L236:
	;
	v1790 = v1738 + int32(1)
	if v1790 != v1730 {
		v1738 = v1790
		goto L234
	} else {
		goto L245
	}
L237:
	;
	v1754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 44, 4)))
	v1758 = int32(base.Ui32(v1754)>>(uint(int32(20))%32)) & int32(1023)
	if v1758 == int32(0) {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v1761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1734)), 56, 4)))
	v1762 = v1731 + int32(16)
	v1763 = v1761
	v1766 = v1758
	goto L239
L239:
	;
	if v1763 != v1748 {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	goto L236
L241:
	;
	v1779 = v1766 - int32(1)
	if v1779 != 0 {
		v1762 = v1762 + int32(20)
		v1763 = v1763 + int32(32)
		v1766 = v1779
		goto L239
	} else {
		goto L244
	}
L242:
	;
	v1772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 1))))
	if v1772 != 0 {
		goto L241
	} else {
		goto L243
	}
L243:
	;
	v1811 = int32(1)
	goto L230
L244:
	;
	goto L240
L245:
	;
	goto L235
L246:
	;
	if v1480 != 0 {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v1814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480+int32(40))), 0, 4)))
	v1815 = v1480 + v1814
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 8, 4)))
	if v1816 == int32(0) {
		goto L226
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	v1860 = int32(0)
	v1863 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1860, int32(100), v1860)
	mBase = m.M
	v1864 = m.ExcPending
	if v1864 != 0 {
		goto L1
	} else {
		goto L260
	}
L250:
	;
	v1823 = v1816
	goto L251
L251:
	;
	if base.Ui32(v1823) <= base.Ui32(v1815) {
		goto L254
	} else {
		goto L255
	}
L252:
	;
	v1858 = v1815 - v1823
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1850)), 0, 4))) = v1858
	v1911 = v1823
	v1912 = v1858
	goto L225
L253:
	;
	goto L252
L254:
	;
	v1850 = v1823 + int32(36)
	v1851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1850)), 0, 4)))
	if base.Ui32(v1815) <= base.Ui32(v1823+v1851) {
		goto L253
	} else {
		goto L257
	}
L255:
	;
	goto L256
L256:
	;
	v1855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1823)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1480, v1823)
	mBase = m.M
	v1857 = m.ExcPending
	if v1857 != 0 {
		goto L1
	} else {
		goto L258
	}
L257:
	;
	goto L256
L258:
	;
	if v1855 != 0 {
		v1823 = v1855
		goto L251
	} else {
		goto L259
	}
L259:
	;
	goto L226
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 8, 4))) = v1863
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1863)), 4, 4))) = v1863
	v1949 = v1863
	goto L224
L261:
	;
	v1874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	v1481 = int32(0)
	v1483 = v1874
	goto L190
L262:
	;
	v1939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1911+int32(40))), 0, 4)))
	if v1912 != v1939 {
		v1949 = v1480
		goto L224
	} else {
		goto L263
	}
L263:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1480, v1911)
	mBase = m.M
	v1942 = m.ExcPending
	if v1942 != 0 {
		goto L1
	} else {
		goto L264
	}
L264:
	;
	v1949 = v1480
	goto L224
L265:
	;
	v1993 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v1949, v1981+int32(16))
	mBase = m.M
	v1994 = m.ExcPending
	if v1994 != 0 {
		goto L1
	} else {
		goto L268
	}
L266:
	;
	v1999 = v1972
	v2000 = v1988
	v2001 = v1989
	goto L267
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+int32(36))), 0, 4))) = v2001
	v2005 = v1999 + v2000
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 6, 2))) = uint16(v1977)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 2, 2))) = uint16(v1978)
	v2008 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 0, 1))) = uint8(v2008)
	v2011 = v2005 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 8, 4))) = v2011
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 4, 2))) = uint16(v1978)
	if v1977 != 0 {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	v1997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993+int32(36))), 0, 4)))
	v1999 = v1993
	v2000 = v1997
	v2001 = v1997 + v1985
	goto L267
L269:
	;
	v2018 = v2011 + v1978*int32(20)
	goto L271
L270:
	;
	v2018 = v2008
	goto L271
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 12, 4))) = v2018
	if v1978 == int32(0) {
		goto L272
	} else {
		goto L273
	}
L272:
	;
	if v1977 == int32(0) {
		goto L281
	} else {
		goto L282
	}
L273:
	;
	v2022 = int32(0)
	if v1978 != int32(1) {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v2034 = int32(20)
	v2035 = v2022
	goto L277
L275:
	;
	v2095 = v2022
	goto L276
L276:
	;
	v2120 = v2095 * int32(20)
	v2121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 8, 4)))
	v2122 = v2120 + v2121
	v2123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 8, 4)))
	v2124 = v2123 + v2120
	v2125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2124)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2122)), 16, 4))) = v2125
	v2127 = int32(0)
	base.Simd_p_fx0(m, v2124, v2122)
	goto L272
L277:
	;
	v2059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 8, 4)))
	v2061 = int32(20)
	v2062 = v2059 + v2034 - v2061
	v2063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 8, 4)))
	v2066 = v2063 + v2034 - v2061
	v2067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2066)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2062)), 16, 4))) = v2067
	v2069 = int32(0)
	base.Simd_p_fx0(m, v2066, v2062)
	v2073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 8, 4)))
	v2074 = v2073 + v2034
	v2075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 8, 4)))
	v2076 = v2075 + v2034
	v2077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2076)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2074)), 16, 4))) = v2077
	base.Simd_p_fx0(m, v2076, v2074)
	v2086 = v2035 + int32(2)
	if v1978&int32(65534) != v2086 {
		v2034 = v2034 + int32(40)
		v2035 = v2086
		goto L277
	} else {
		goto L279
	}
L278:
	;
	if v1978&int32(1) == int32(0) {
		goto L272
	} else {
		goto L280
	}
L279:
	;
	goto L278
L280:
	;
	v2095 = v2086
	goto L276
L281:
	;
	v2300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 6, 2))))
	if v2300 == int32(0) {
		v2405 = v1949
		v2406 = v2005
		goto L222
	} else {
		goto L290
	}
L282:
	;
	v2162 = int32(0)
	if v1977 != int32(1) {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	v2174 = int32(20)
	v2175 = v2162
	goto L286
L284:
	;
	v2235 = v2162
	goto L285
L285:
	;
	v2260 = v2235 * int32(20)
	v2261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 12, 4)))
	v2262 = v2260 + v2261
	v2263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 12, 4)))
	v2264 = v2263 + v2260
	v2265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2264)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2262)), 16, 4))) = v2265
	v2267 = int32(0)
	base.Simd_p_fx0(m, v2264, v2262)
	goto L281
L286:
	;
	v2199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 12, 4)))
	v2201 = int32(20)
	v2202 = v2199 + v2174 - v2201
	v2203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 12, 4)))
	v2206 = v2203 + v2174 - v2201
	v2207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2206)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2202)), 16, 4))) = v2207
	v2209 = int32(0)
	base.Simd_p_fx0(m, v2206, v2202)
	v2213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 12, 4)))
	v2214 = v2213 + v2174
	v2215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 12, 4)))
	v2216 = v2215 + v2174
	v2217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2216)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2214)), 16, 4))) = v2217
	base.Simd_p_fx0(m, v2216, v2214)
	v2226 = v2175 + int32(2)
	if v1977&int32(65534) != v2226 {
		v2174 = v2174 + int32(40)
		v2175 = v2226
		goto L286
	} else {
		goto L288
	}
L287:
	;
	if v1977&int32(1) == int32(0) {
		goto L281
	} else {
		goto L289
	}
L288:
	;
	goto L287
L289:
	;
	v2235 = v2226
	goto L285
L290:
	;
	v2303 = int32(0)
	v2309 = v2303
	v2310 = v2300
	v2316 = v2303
	goto L291
L291:
	;
	v2334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 12, 4)))
	v2335 = v2334 + v2309
	v2338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2335+int32(8))), 0, 4)))
	if v2338 != int32(-1) {
		goto L293
	} else {
		goto L294
	}
L292:
	;
	v2405 = v1949
	v2406 = v2005
	goto L222
L293:
	;
	v2341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2335)), 0, 4)))
	if v2341 == int32(0) {
		goto L297
	} else {
		goto L298
	}
L294:
	;
	v2387 = v2310
	goto L295
L295:
	;
	v2395 = v2316 + int32(1)
	if base.Ui32(v2395) < base.Ui32(v2387&int32(65535)) {
		v2309 = v2309 + int32(20)
		v2310 = v2387
		v2316 = v2395
		goto L291
	} else {
		goto L307
	}
L296:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2335)), 0, 4))) = v2381
	v2386 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 6, 2))))
	v2387 = v2386
	goto L295
L297:
	;
	v2381 = int32(0)
	goto L296
L298:
	;
	goto L299
L299:
	;
	v2345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1949)), 8, 4)))
	v2348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2345+int32(24))), 0, 4)))
	v2351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2345+int32(36))), 0, 4)))
	v2355 = (v2338 + int32(7)) & int32(-8)
	v2356 = v2351 + v2355
	if base.Ui32(v2348) < base.Ui32(v2356) {
		goto L301
	} else {
		goto L302
	}
L300:
	;
	if v2338 == int32(0) {
		v2381 = v2377
		goto L296
	} else {
		goto L306
	}
L301:
	;
	v2359 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v1949, v2338)
	mBase = m.M
	v2360 = m.ExcPending
	if v2360 != 0 {
		goto L1
	} else {
		goto L304
	}
L302:
	;
	v2367 = v2345
	v2368 = v2351
	v2369 = v2356
	goto L303
L303:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2367+int32(36))), 0, 4))) = v2369
	v2377 = v2367 + v2368
	goto L300
L304:
	;
	if v2359 == int32(0) {
		v2377 = int32(0)
		goto L300
	} else {
		goto L305
	}
L305:
	;
	v2365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2359+int32(36))), 0, 4)))
	v2367 = v2359
	v2368 = v2365
	v2369 = v2365 + v2355
	goto L303
L306:
	;
	base.MemoryCopy(m, v2377, v2341, v2338)
	v2381 = v2377
	goto L296
L307:
	;
	goto L292
L308:
	;
	v2435 = int32(-6)
	goto L310
L309:
	;
	v2435 = int32(-5)
	goto L310
L310:
	;
	v2437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2428+v2435)), 0, 1))))
	if v2437&int32(32) != 0 {
		v2667 = v2405
		v2668 = v2406
		goto L221
	} else {
		goto L311
	}
L311:
	;
	v2444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v2445 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(2), v44, v2428, v2431, int32(0), v32+int32(1052), v2444)
	mBase = m.M
	v2446 = m.ExcPending
	if v2446 != 0 {
		goto L1
	} else {
		goto L312
	}
L312:
	;
	v2447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v2447&int32(32) == int32(0) {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	v2593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1052, 4)))
	v2594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v2596 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v2445, v2593, l1, v2594, int32(0))
	mBase = m.M
	v2597 = m.ExcPending
	if v2597 != 0 {
		goto L1
	} else {
		goto L323
	}
L314:
	;
	v2452 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2445)), 6, 2))))
	if v2452 == int32(0) {
		goto L313
	} else {
		goto L315
	}
L315:
	;
	v2455 = int32(0)
	if v2452 != int32(1) {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v2467 = int32(20)
	v2468 = v2455
	goto L319
L317:
	;
	v2528 = v2455
	goto L318
L318:
	;
	v2553 = v2528 * int32(20)
	v2554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2445)), 12, 4)))
	v2555 = v2553 + v2554
	v2556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2406)), 12, 4)))
	v2557 = v2556 + v2553
	v2558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2557)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2555)), 16, 4))) = v2558
	v2560 = int32(0)
	base.Simd_p_fx0(m, v2557, v2555)
	goto L313
L319:
	;
	v2492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2445)), 12, 4)))
	v2494 = int32(20)
	v2495 = v2492 + v2467 - v2494
	v2496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2406)), 12, 4)))
	v2499 = v2496 + v2467 - v2494
	v2500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2499)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2495)), 16, 4))) = v2500
	v2502 = int32(0)
	base.Simd_p_fx0(m, v2499, v2495)
	v2506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2445)), 12, 4)))
	v2507 = v2506 + v2467
	v2508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2406)), 12, 4)))
	v2509 = v2508 + v2467
	v2510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2509)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2507)), 16, 4))) = v2510
	base.Simd_p_fx0(m, v2509, v2507)
	v2519 = v2468 + int32(2)
	if v2452&int32(65534) != v2519 {
		v2467 = v2467 + int32(40)
		v2468 = v2519
		goto L319
	} else {
		goto L321
	}
L320:
	;
	if v2452&int32(1) == int32(0) {
		goto L313
	} else {
		goto L322
	}
L321:
	;
	goto L320
L322:
	;
	v2528 = v2519
	goto L318
L323:
	;
	if v2596 == int32(0) {
		v2667 = v2405
		v2668 = v2406
		goto L221
	} else {
		goto L324
	}
L324:
	;
	v2600 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v2600 == int32(0) {
		v2697 = v2405
		goto L12
	} else {
		goto L325
	}
L325:
	;
	v2610 = int32(0)
	v2614 = int32(8)
	goto L326
L326:
	;
	v2634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v2635 = v2634 + v2614
	v2636 = int32(8)
	v2638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2635+v2636)), 0, 1))))
	v2641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2635+int32(4))), 0, 4)))
	v2645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2635-v2636)), 0, 4)))
	v2646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2635)), 0, 4)))
	v2647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2596)), 8, 4)))
	v2648 = v2647 + v2614
	v2651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648-v2636)), 0, 4)))
	v2652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2648)), 0, 4)))
	v2653 = F__Z8cmp_datammbPKhmS0_m(m, v2638, v2641, int32(0), v2645, v2646, v2651, v2652)
	mBase = m.M
	v2654 = m.ExcPending
	if v2654 != 0 {
		goto L1
	} else {
		goto L328
	}
L327:
	;
	v2697 = v2405
	goto L12
L328:
	;
	if v2653 != 0 {
		v2667 = v2405
		v2668 = v2406
		goto L221
	} else {
		goto L329
	}
L329:
	;
	v2658 = v2610 + int32(1)
	v2659 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v2658) < base.Ui32(v2659) {
		v2610 = v2658
		v2614 = v2614 + int32(20)
		goto L326
	} else {
		goto L330
	}
L330:
	;
	goto L327
L331:
	;
	v2726 = v2721
	goto L334
L332:
	;
	goto L333
L333:
	;
	v2783 = int32(0)
	if v2697 == v2783 {
		v2824 = l3
		v2826 = v2783
		v2829 = v32
		v2844 = v34
		goto L11
	} else {
		goto L338
	}
L334:
	;
	v2751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2726)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v2720, v2726)
	mBase = m.M
	v2753 = m.ExcPending
	if v2753 != 0 {
		goto L1
	} else {
		goto L336
	}
L335:
	;
	goto L333
L336:
	;
	if v2751 != 0 {
		v2726 = v2751
		goto L334
	} else {
		goto L337
	}
L337:
	;
	goto L335
L338:
	;
	v2786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2697)), 8, 4)))
	if v2786 == int32(0) {
		v2824 = l3
		v2826 = v2783
		v2829 = v32
		v2844 = v34
		goto L11
	} else {
		goto L339
	}
L339:
	;
	v2793 = v2786
	goto L340
L340:
	;
	v2818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2793)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v2697, v2793)
	mBase = m.M
	v2820 = m.ExcPending
	if v2820 != 0 {
		goto L1
	} else {
		goto L342
	}
L341:
	;
	v2824 = l3
	v2826 = v2783
	v2829 = v32
	v2844 = v34
	goto L11
L342:
	;
	if v2818 != 0 {
		v2793 = v2818
		goto L340
	} else {
		goto L343
	}
L343:
	;
	goto L341
L344:
	;
	m.G0 = v2862 + int32(1056)
	return v2859
}
func F__ZL18trx_undo_free_pageP10trx_rseg_tbjjP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	if l2 != l3 {
		v13 = int32(-1)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))))
		v23 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(l3)|v16<<(uint(int64(32))%64), int32(2), int32(0), int32(10), l4, l5)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v23 == int32(0) {
				v168 = v13
				return v168
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v31 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4))))
				v38 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(l2)|v31<<(uint(int64(32))%64), int32(2), int32(0), int32(10), l4, l5)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					if v38 == int32(0) {
						v168 = v13
						return v168
					} else {
						v46 = base.AtomicLoad32_16u(m, v38, int32(30))
						if v46 == int32(0) {
							v51 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
							base.AtomicStore32_16(m, v38, int32(30), v51)
						} else {
						}
						v55 = base.AtomicLoad32_16u(m, v38, int32(178))
						if v55&int32(16) != 0 {
						} else {
							v60 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
							if v60 != 0 {
								v62 = base.AtomicLoad32_16u(m, v38, int32(30))
								if v62 == int32(0) {
								} else {
									v67 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
									if base.Ui32((v67-v62)&int32(65535)) <= base.Ui32(v60) {
									} else {
										v75 = base.AtomicRmwOr32_16u(m, v38, int32(178), int32(16))
									}
								}
							} else {
								v75 = base.AtomicRmwOr32_16u(m, v38, int32(178), int32(16))
							}
						}
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 76, 4)))
						v84 = F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m, v38, int32(70), v23, int32(44), v83, l4)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v84
							if v84 != 0 {
								v168 = v13
								return v168
							} else {
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4)))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 80, 4)))
								v94 = int32(8)
								v98 = int32(base.Ui32((v88^base.I32_rotr(v88, int32(16)))&int32(-16711936))>>(uint(v94)%32)) ^ base.I32_rotr(v88, v94)
								if v98 == l3 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(37)
									return int32(-1)
								} else {
									if base.B2i32(v88 != int32(-1))&base.B2i32(base.Ui32(v83) <= base.Ui32(v98)) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(37)
										return int32(-1)
									} else {
										v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 84, 2))))
										v105 = int32(8)
										v111 = (v104<<(uint(v105)%32) | int32(base.Ui32(v104)>>(uint(v105)%32))) & int32(65535)
										if base.Ui32(v111) < base.Ui32(int32(44)) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(37)
											return int32(-1)
										} else {
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
											if base.Ui32(v111) < base.Ui32(v115-int32(46)) {
												v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v128 = F__Z14fseg_free_pagePhP11fil_space_tjP5mtr_tb(m, v87+int32(60), v126, l3, l4, int32(0))
												mBase = m.M
												v129 = m.ExcPending
												if v129 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v128
													if v128 != 0 {
														return int32(-1)
													} else {
														v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														F__Z13buf_page_freeP11fil_space_tjP5mtr_t(m, v133, l3, l4)
														mBase = m.M
														v135 = m.ExcPending
														if v135 != 0 {
															return int32(0)
														} else {
															v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v137 - int32(1)
															if l1 != 0 {
																v141 = F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t(m, l0, l4, l5)
																mBase = m.M
																v142 = m.ExcPending
																if v142 != 0 {
																	return int32(0)
																} else {
																	if v141 == int32(0) {
																		v168 = int32(-1)
																		return v168
																	} else {
																		v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 168, 4)))
																		v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 42, 4)))
																		v154 = int32(8)
																		v161 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l4, v141, v145+int32(42), int32(base.Ui32((v148^base.I32_rotr(v148, int32(16)))&int32(-16711936))>>(uint(v154)%32))^base.I32_rotr(v148, v154)-int32(1))
																		mBase = m.M
																		v162 = m.ExcPending
																		if v162 != 0 {
																			return int32(0)
																		} else {
																			v168 = v98
																			return v168
																		}
																	}
																}
															} else {
																v168 = v98
																return v168
															}
														}
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(37)
												return int32(-1)
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8542970), int32(8703694), int32(716))
		mBase = m.M
		v177 = m.ExcPending
		if v177 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL18update_buffer_sizeP3THDP12st_key_cachely(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	if l3 == int64(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v213
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541988, 0, 4)))
	if v10 == l1 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v192 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(v192)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = l3
	v196 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 1))))
	if v197 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L5:
	;
	v13 = int32(0)
	F_my_error(m, int32(1438), v13, v13)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 1))))
	if v21 == int32(0) {
		v213 = int32(0)
		goto L1
	} else {
		goto L10
	}
L8:
	;
	return int32(0)
L9:
	;
	return int32(1)
L10:
	;
	v24 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(v24)
	v27 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(0)
	v30 = F__Z19ha_resize_key_cacheP12st_key_cache(m, l1)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541988, 0, 4)))
	v35 = F___pthread_mutex_lock(m, int32(18968660))
	mBase = m.M
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999636, 0, 4)))
	if v37 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v38 = v37
	goto L15
L13:
	;
	goto L14
L14:
	;
	v55 = int32(18999736)
	v58 = F___pthread_rwlock_trywrlock(m, v55)
	mBase = m.M
	if v58 != int32(10) {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 472, 4)))
	if l1 == v45 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v47 = F_mi_assign_to_key_cache(m, v43, v33)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L8
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if v49 != 0 {
		v38 = v49
		goto L15
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L16
L22:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999840, 0, 4)))
	if v125 != 0 {
		goto L47
	} else {
		goto L48
	}
L23:
	;
	goto L22
L24:
	;
	v63 = int32(-100)
	goto L25
L25:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999736, 0, 4)))
	if v65 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v78 = F___pthread_rwlock_trywrlock(m, v55)
	mBase = m.M
	if v78 != int32(10) {
		goto L23
	} else {
		goto L33
	}
L27:
	;
	goto L26
L28:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999736, 4, 4)))
	if v68 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v69 = base.AtomicFence(m)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999736, 0, 4)))
	if v70 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999736, 4, 4)))
	if v73 != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	v74 = base.AtomicFence(m)
	v76 = v63 + int32(2)
	if v76 != 0 {
		v63 = v76
		goto L25
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	goto L34
L34:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999736, 0, 4)))
	if v84 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L23
L36:
	;
	v118 = F___pthread_rwlock_trywrlock(m, v55)
	mBase = m.M
	if v118 == int32(10) {
		goto L34
	} else {
		goto L46
	}
L37:
	;
	goto L38
L38:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999736, 4, 4)))
	v94 = base.AtomicRmwCmpxchg32(m, v55, int32(4), v90, v90+int32(1))
	if v90 != v94 {
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v97 = v84 | int32(-2147483648)
	v99 = base.AtomicRmwCmpxchg32(m, v55, int32(0), v84, v97)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999736, 8, 4)))
	v101 = F___timedwait(m, v55, v97)
	mBase = m.M
	goto L41
L40:
	;
	goto L39
L41:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999736, 4, 4)))
	v109 = base.AtomicRmwCmpxchg32(m, v55, int32(4), v105, v105-int32(1))
	if v105 != v109 {
		goto L41
	} else {
		goto L43
	}
L42:
	;
	if v101 == int32(0) {
		goto L36
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	if v101 != int32(27) {
		goto L23
	} else {
		goto L45
	}
L45:
	;
	goto L36
L46:
	;
	goto L35
L47:
	;
	v128 = v125
	goto L50
L48:
	;
	goto L49
L49:
	;
	v151 = int32(18999736)
	goto L63
L50:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4)))
	if v132 != l1 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L49
L52:
	;
	if v131 != 0 {
		v128 = v131
		goto L50
	} else {
		goto L61
	}
L53:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999836, 0, 4)))
	if v135 == v33 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v131
	if v131 != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4))) = v33
	goto L52
L57:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 16, 4))) = v140
	goto L59
L58:
	;
	goto L59
L59:
	;
	v143 = F_my_hash_delete(m, int32(18999772), v128)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L8
	} else {
		goto L60
	}
L60:
	;
	goto L52
L61:
	;
	goto L51
L62:
	;
	v185 = F___pthread_mutex_unlock(m, int32(18968660))
	mBase = m.M
	v187 = F___pthread_mutex_lock(m, int32(27406416))
	mBase = m.M
	v188 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(v188)
	return v188
L63:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999736, 4, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999736, 0, 4)))
	v163 = int32(1)
	v167 = v162 & int32(2147483647)
	if v167 != v163 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v174 != 0 {
		goto L72
	} else {
		goto L73
	}
L65:
	;
	v170 = v162 - v163
	goto L67
L66:
	;
	v170 = int32(0)
	goto L67
L67:
	;
	if v167 != int32(2147483647) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v174 = v170
	goto L70
L69:
	;
	v174 = int32(0)
	goto L70
L70:
	;
	v176 = base.AtomicRmwCmpxchg32(m, v151, int32(0), v162, v174)
	if v176 != v162 {
		goto L63
	} else {
		goto L71
	}
L71:
	;
	goto L64
L72:
	;
	goto L62
L73:
	;
	v178 = int32(0)
	if base.B2i32(v161 == v178)&base.B2i32(v178 <= v162) != 0 {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	F___wasilibc_futex_wake_wasix(m, v151, v167)
	mBase = m.M
	goto L72
L75:
	;
	v208 = F___pthread_mutex_lock(m, int32(27406416))
	mBase = m.M
	v209 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(v209)
	v213 = base.B2i32(v206 != v209)
	goto L1
L76:
	;
	v200 = int32(0)
	v202 = F_ha_init_key_cache(m, v200, l1, v200)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L8
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v204 = F__Z19ha_resize_key_cacheP12st_key_cache(m, l1)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L8
	} else {
		goto L80
	}
L79:
	;
	v206 = v202
	goto L75
L80:
	;
	v206 = v204
	goto L75
}
