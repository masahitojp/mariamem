package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z21binlog_get_cache_dataP17binlog_cache_mngrb(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	if l1 != 0 {
		v5 = int32(272)
	} else {
		v5 = int32(8)
	}
	return l0 + v5
}
func F__Z21buf_read_ahead_random9page_id_t(m *base.Module, l0 int64) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v66 int64
	_ = v66
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v142 int64
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int64
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v222 int64
	_ = v222
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v306 int32
	_ = v306
	var v320 int32
	_ = v320
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619136, 0, 1))))
	if v17 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return
L2:
	;
	if base.Ui64(int64(-8589934593)) < base.Ui64(l0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744380, 0, 1))))
	if v23&int32(1) != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4)))
	goto L5
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739852, 0, 4)))
	if base.Ui32(int32(base.Ui32(v30)>>(uint(int32(1))%32))) < base.Ui32(v28) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v37 = F__ZN11fil_space_t3getEj(m, base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(32))%64))))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return
L8:
	;
	if v37 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v44 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18739968), int32(0), 4)))))
	v45 = base.I32_rem_u_s(base.I32_wrap_i64(l0), v44)
	v47 = l0 - base.I64_extend_i32_u(v45)
	v49 = v47 + base.I64_extend_i32_u(v44)
	v53 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v37, int32(88), 4)))))
	v55 = v53 - int32(1)
	v56 = base.I32_wrap_i64(v49)
	if base.Ui32(v55) < base.Ui32(v56) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v320 = base.AtomicRmwSub32(m, v37, int32(92), int32(1))
	goto L1
L11:
	;
	v58 = v55
	goto L13
L12:
	;
	v58 = v56
	goto L13
L13:
	;
	v60 = v49&int64(-4294967296) | base.I64_extend_i32_u(v58)
	if base.Ui64(v60) <= base.Ui64(v47) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v66 = v47
	v76 = int32(base.Ui32(v44)>>(uint(int32(3))%32)) + int32(5)
	goto L15
L15:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740136, 0, 4)))
	v87 = int32(0)
	v88 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18740132), int32(0), 4)))))
	v89 = base.I32_rem_u_s(base.I32_wrap_i64(v66)+base.I32_wrap_i64(int64(base.Ui64(v66)>>(uint(int64(32))%64)))*int32(1048577), v88)
	v90 = int32(2)
	v94 = base.I32_div_u_s(v89, int32(15))
	v99 = v78 + v89<<(uint(v90)%32) + v94<<(uint(v90)%32) + int32(4)
	v101 = v99 & int32(-64)
	v104 = v87
	goto L17
L16:
	;
	v178 = base.AtomicRmwSub32(m, v101, int32(0), int32(1))
	v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v37, int32(92), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v180) {
		goto L10
	} else {
		goto L40
	}
L17:
	;
	v116 = int32(0)
	v117 = base.AtomicRmwCmpxchg32(m, v101, v116, v104, v104+int32(1))
	v118 = base.B2i32(v117 == v104)
	if v118 == v116 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v118 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	if base.Ui32(v117) < base.Ui32(int32(1073741824)) {
		v104 = v117
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	goto L21
L23:
	;
	F__ZN15page_hash_latch14read_lock_waitEv(m, v101)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L7
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	if v128 == int32(0) {
		v169 = v76
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L25
L27:
	;
	goto L16
L28:
	;
	v172 = base.AtomicRmwSub32(m, v101, int32(0), int32(1))
	v174 = v66 + int64(1)
	if base.Ui64(v174) < base.Ui64(v60) {
		v66 = v174
		v76 = v169
		goto L15
	} else {
		goto L39
	}
L29:
	;
	v132 = v128
	goto L30
L30:
	;
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8)))
	if v66 != v142 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v146 = base.AtomicLoad32_16u(m, v132, int32(178))
	v148 = base.AtomicLoad32_16u(m, v132, int32(30))
	if v148 == int32(0) {
		v169 = v76
		goto L28
	} else {
		goto L36
	}
L32:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4)))
	if v144 != 0 {
		v132 = v144
		goto L30
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L31
L35:
	;
	v169 = v76
	goto L28
L36:
	;
	if v146&int32(48) == int32(32) {
		v169 = v76
		goto L28
	} else {
		goto L37
	}
L37:
	;
	v156 = v76 - int32(1)
	if v156 == int32(0) {
		goto L27
	} else {
		goto L38
	}
L38:
	;
	v169 = v156
	goto L28
L39:
	;
	goto L10
L40:
	;
	v183 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v183
	goto L42
L41:
	;
	goto L10
L42:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 192, 4)))
	if v186&int32(16) != 0 {
		v205 = v183
		goto L46
	} else {
		goto L47
	}
L44:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L7
	} else {
		goto L67
	}
L45:
	;
	v222 = v47
	v224 = int32(0)
	goto L52
L46:
	;
	v207 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L44
	} else {
		goto L50
	}
L47:
	;
	v192 = int32(base.Ui32(v186)>>(uint(int32(1))%32)) & int32(7)
	if v192 == int32(0) {
		v205 = v183
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v196 = int32(512) << (uint(v192) % 32)
	v199 = base.AtomicLoad32_8u(m, int32(18737182), int32(0))
	if v199 != int32(1) {
		v213 = v196
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v205 = v196 | int32(1)
	goto L46
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v207
	if v207 == int32(0) {
		goto L41
	} else {
		goto L51
	}
L51:
	;
	v213 = v205
	goto L45
L52:
	;
	if base.Ui64(v60) <= base.Ui64(v222) {
		v283 = v224
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v286 = base.AtomicRmwSub32(m, v37, int32(92), int32(1))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F__ZL22buf_read_release_countP11buf_block_tm(m, v287, v283)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L44
	} else {
		goto L66
	}
L54:
	;
	goto L53
L55:
	;
	v230 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v37, int32(92), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v230) {
		v283 = v224
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740136, 0, 4)))
	v236 = int32(0)
	v237 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18740132), int32(0), 4)))))
	v240 = base.AtomicRmwAdd32(m, v37, int32(92), int32(1))
	v249 = base.I32_rem_u_s(base.I32_wrap_i64(v222)+base.I32_wrap_i64(int64(base.Ui64(v222)>>(uint(int64(32))%64)))*int32(1048577), v237)
	v250 = int32(2)
	v254 = base.I32_div_u_s(v249, int32(15))
	v263 = F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m, v222, v213, v236, v234+v249<<(uint(v250)%32)+v254<<(uint(v250)%32)+int32(4), v37, v14+int32(12), v236)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L44
	} else {
		goto L58
	}
L57:
	;
	v222 = v222 + int64(1)
	v224 = v278
	goto L52
L58:
	;
	if v263 != int32(-1) {
		v278 = v224
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v268 = v224 + int32(1)
	if v213&int32(1) != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v270 = int32(0)
	goto L62
L61:
	;
	v270 = v213
	goto L62
L62:
	;
	if v270 != 0 {
		v278 = v268
		goto L57
	} else {
		goto L63
	}
L63:
	;
	v272 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(2))
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L44
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v272
	if v272 == int32(0) {
		v283 = v268
		goto L54
	} else {
		goto L65
	}
L65:
	;
	v278 = v268
	goto L57
L66:
	;
	goto L1
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z21filename_to_tablenamePKcPcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v17 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, int32(18483584), l0, int32(512), v14, l1, l2, v9+int32(28))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
	if v21 == int32(0) {
		v75 = v17
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v9 + int32(32)
	return v75
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l0
	v28 = int32(16)
	v31 = m.G0
	v33 = v31 - v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v9 + v28
	goto L7
L5:
	;
	v70 = v63 - l1
	if l3 != 0 {
		v75 = v70
		goto L3
	} else {
		goto L19
	}
L6:
	;
	v68 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v68)
	goto L5
L7:
	;
	v37 = l1 + l2
	v38 = l1
	v40 = int32(8912097)
	goto L8
L8:
	;
	if v38 == v37 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v63 = v44
	goto L6
L10:
	;
	v63 = v37
	goto L6
L11:
	;
	goto L12
L12:
	;
	v44 = v38
	v46 = v40
	goto L14
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v58 + int32(4)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v62 != 0 {
		v38 = v44
		v40 = v62
		goto L8
	} else {
		goto L18
	}
L14:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v49)
	if v49 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v63 = v37
	goto L6
L16:
	;
	v53 = int32(1)
	v56 = v44 + v53
	if v56 != v37 {
		v44 = v56
		v46 = v46 + v53
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	goto L9
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0
	F__Z15sql_print_errorPKcz(m, int32(8906511), v9)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v75 = v70
	goto L3
}
func F__Z21fts_index_get_charsetP12dict_index_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	v3 = m.G0
	v5 = v3 - int32(160)
	m.G0 = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))))
	v11 = v9 & int32(32767)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 152, 4))) = v11
	v14 = F_get_charset(m, v11, int32(16))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 == int32(0) {
			v21 = v5 + int32(12)
			base.MemoryFill(m, v21, int32(0), int32(140))
			v27 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v21)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 156, 4))) = int32(8919445)
				v33 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v27, v5+int32(156))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZN2ib5fatalD2Ev(m, v27)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v37 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v33, v5+int32(152))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						m.ExcPending = 0
						m.G0 = v5
						F__ZN2ib5fatalD2Ev(m, v27)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F__ZN2ib5fatalD2Ev(m, v27)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		} else {
			m.G0 = v5 + int32(160)
			return v14
		}
	}
}
func F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int64
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v164 int64
	_ = v164
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v279 int64
	_ = v279
	var v281 int64
	_ = v281
	var v284 int64
	_ = v284
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	v4 = int32(0)
	v16 = m.G0
	v17 = int32(16)
	v18 = v16 - v17
	m.G0 = v18
	v20 = m.G0
	v22 = v20 - v17
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 336, 4))) = v24 + int32(240)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 256, 4)))
	v36 = int32(base.Ui32(v30+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v36 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
	base.MemoryFill(m, v37, int32(0), v36)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v43 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v43
	v50 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, v42, v22, v40, int32(1))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v54 = v52 + int32(240)
	v55 = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	if base.Ui32(v58) <= base.Ui32(v59) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v82 = v78 & int32(1023)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v82 | v83&int32(-1024)
	if v82 != 0 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v62 = v55
	v63 = v58
	goto L10
L8:
	;
	v78 = v55
	goto L9
L9:
	;
	goto L6
L10:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	v73 = base.I32_popcnt(base.I32_wrap_i64(v65)) + v62 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v65)>>(uint(int64(32))%64))))
	v75 = v63 + int32(8)
	if base.Ui32(v75) <= base.Ui32(v59) {
		v62 = v73
		v63 = v75
		goto L10
	} else {
		goto L12
	}
L11:
	;
	v78 = v73
	goto L9
L12:
	;
	goto L11
L13:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(24))), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(36))), 0, 4)))
	v97 = v82 << (uint(int32(2)) % 32)
	v101 = (v97 + int32(4)) & int32(8184)
	v102 = v95 + v101
	if base.Ui32(v92) < base.Ui32(v102) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 336, 4))) = v25
	m.G0 = v22 + int32(16)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 588, 4)))
	if v133 != 0 {
		goto L23
	} else {
		goto L24
	}
L16:
	;
	v104 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v88, v97)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L4
	} else {
		goto L19
	}
L17:
	;
	v110 = v89
	v111 = v102
	v112 = v95
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(36))), 0, 4))) = v111
	v116 = v110 + v112
	if v97 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(36))), 0, 4)))
	v110 = v104
	v111 = v108 + v101
	v112 = v108
	goto L18
L20:
	;
	base.MemoryFill(m, v116, int32(0), v97)
	goto L22
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v116
	goto L15
L23:
	;
	v138 = v131
	v139 = v132
	v142 = v4
	v145 = v4
	goto L26
L24:
	;
	v374 = int32(0)
	goto L25
L25:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v374 | v375&int32(-1024)
	m.G0 = v18 + int32(16)
	return
L26:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 116, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v142<<(uint(int32(2))%32))), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 124, 4)))
	if v154 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v374 = v348 & int32(1023)
	goto L25
L28:
	;
	v353 = v142 + int32(1)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 588, 4)))
	if base.Ui32(v353) < base.Ui32(v354) {
		v138 = v341
		v139 = v342
		v142 = v353
		v145 = v348
		goto L26
	} else {
		goto L65
	}
L29:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	if v155 != int32(1) {
		v341 = v138
		v342 = v139
		v348 = v145
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 240, 4)))
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(base.Ui32(v142)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v164)>>(uint(base.I64_extend_i32_u(v142))%64))&int64(1) == int64(0) {
		v341 = v138
		v342 = v139
		v348 = v145
		goto L28
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 2))))
	if v171&int32(4092) == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+v145&int32(65535)<<(uint(int32(2))%32))), 0, 4))) = v328 + v310*int32(20)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v341 = v335
	v342 = v336
	v348 = v145 + int32(1)
	goto L28
L35:
	;
	v310 = int32(0)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v177 = int32(0)
	v182 = v177
	v183 = v177
	goto L38
L38:
	;
	v195 = v18 + int32(8)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v197 = v196 + v183
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 1, 1))))
	if v202&int32(32) != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v310 = v300
	goto L34
L40:
	;
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 24, 8)))
	v281 = int64(32)
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
	v293 = m.T0[v292].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v279), base.I32_wrap_i64(int64(base.Ui64(v279)>>(uint(v281)%64))), base.I32_wrap_i64(v284), base.I32_wrap_i64(int64(base.Ui64(v284)>>(uint(v281)%64))), int32(0))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L4
	} else {
		goto L62
	}
L41:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v205 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v241 = base.I32_div_s(v197-v238, int32(20))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v242 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L44:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 8))) = int64(0)
	goto L40
L45:
	;
	goto L46
L46:
	;
	v210 = F_strlen(m, v205)
	mBase = m.M
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v211 != v197 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v219 = v205
	v220 = v210
	v221 = (v197 - v211) >> (uint(int32(5)) % 32)
	goto L50
L48:
	;
	v232 = v205
	v233 = v210
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v232
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4))) = v233
	goto L40
L50:
	;
	v224 = int32(1)
	v225 = v219 + v220 + v224
	v226 = F_strlen(m, v225)
	mBase = m.M
	v228 = v221 - v224
	if v228 != 0 {
		v219 = v225
		v220 = v226
		v221 = v228
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v232 = v225
	v233 = v226
	goto L49
L52:
	;
	goto L51
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 8))) = int64(0)
	goto L40
L54:
	;
	goto L55
L55:
	;
	v247 = F_strlen(m, v242)
	mBase = m.M
	if v197 != v238 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v252 = v242
	v253 = v247
	v254 = v241
	goto L59
L57:
	;
	v265 = v242
	v266 = v247
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4))) = v266
	goto L40
L59:
	;
	v257 = int32(1)
	v258 = v252 + v253 + v257
	v259 = F_strlen(m, v258)
	mBase = m.M
	v261 = v254 - v257
	if v261 != 0 {
		v252 = v258
		v253 = v259
		v254 = v261
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v265 = v258
	v266 = v259
	goto L58
L61:
	;
	goto L60
L62:
	;
	if v293 == int32(0) {
		v310 = v182
		goto L34
	} else {
		goto L63
	}
L63:
	;
	v300 = v182 + int32(1)
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v300) < base.Ui32(int32(base.Ui32(v301)>>(uint(int32(10))%32))&int32(1023)) {
		v182 = v300
		v183 = v183 + int32(20)
		goto L38
	} else {
		goto L64
	}
L64:
	;
	goto L39
L65:
	;
	goto L27
}
func F__Z21my_time_binary_lengthj(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	v2 = int32(1)
	return int32(base.Ui32(l0+v2)>>(uint(v2)%32)) + int32(3)
}
func F__Z21pars_insert_statementP10sym_node_tPvP10sel_node_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int64
	_ = v96
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v170 int32
	_ = v170
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v337 int32
	_ = v337
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v409 int32
	_ = v409
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	v12 = m.G0
	if l1|l2 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if v77 != 0 {
		goto L29
	} else {
		goto L30
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8455950), int32(8702681), int32(1261))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L10
	} else {
		goto L28
	}
L3:
	;
	if l2 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8455974), int32(8702681), int32(1260))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L10
	} else {
		goto L27
	}
L6:
	;
	v15 = l1
	goto L8
L7:
	;
	v15 = int32(0)
	goto L8
L8:
	;
	if v15 != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	F__ZL23pars_retrieve_table_defP10sym_node_t(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584724, 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(24))), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(36))), 0, 4)))
	v34 = v32 + int32(136)
	if base.Ui32(v29) < base.Ui32(v34) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v37 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v25, int32(136))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	v44 = v26
	v45 = v32
	v46 = v34
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(36))), 0, 4))) = v46
	v50 = v44 + v45
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 104, 8))) = int64(0)
	v53 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 56, 4))) = v53
	v55, v55__h = 0x0, 0x0
	v57, v57__h = base.Simd_p_i32x4_replace_lane(v55, v55__h, v53, v22)
	base.Simd_p_v128_store(m, v50, int32(40), v57, v57__h)
	base.Simd_p_v128_store(m, v50, int32(60), v55, v55__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(2)
	base.Simd_p_v128_store(m, v50, int32(4), v55, v55__h)
	base.Simd_p_v128_store(m, v50, int32(20), v55, v55__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 36, 4))) = base.B2i32(l1 != int32(0))
	goto L16
L15:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(36))), 0, 4)))
	v44 = v37
	v45 = v41
	v46 = v41 + int32(136)
	goto L14
L16:
	;
	v74 = int32(0)
	v77 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v74, int32(128), v74)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v79 = int32(m.ExcTag)
	v80 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 64, 4)))
	if v83 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L1
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 68, 4))) = v83
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4)))
	if v83 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	goto L22
L22:
	;
	{
		m.ExcTag = uint32(v79)
		m.ExcVals[0] = uint64(v80)
		m.ExcPending = 1
	}
	goto L10
L23:
	;
	goto L22
L24:
	;
	F_dlfree(m, v83)
	mBase = m.M
	goto L23
L25:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v89 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v93 = F_malloc_usable_size(m, v83)
	mBase = m.M
	v96 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v93))
	goto L24
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4))) = v77
	goto L31
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 128, 4))) = v77
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584724, 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 52, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(24))), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 44, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(40))), 0, 4)))
	v132 = int32(base.Ui32(v128)>>(uint(int32(10))%32)) & int32(1023)
	v133 = int32(20)
	v134 = v132 * v133
	v138 = (v134 + v133) & int32(65528)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(36))), 0, 4)))
	v142 = v138 + v141
	if base.Ui32(v124) < base.Ui32(v142) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v146 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v120, v134+int32(16))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L10
	} else {
		goto L35
	}
L33:
	;
	v152 = v121
	v153 = v142
	v154 = v141
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(36))), 0, 4))) = v153
	v158 = v152 + v154
	v159 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 6, 2))) = uint16(v159)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 2, 2))) = uint16(v132)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))) = uint8(v159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4))) = v158 + int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 2))) = uint16(v132)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 2, 2))))
	if v179 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(36))), 0, 4)))
	v152 = v146
	v153 = v150 + v138
	v154 = v150
	goto L34
L36:
	;
	F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t(m, v50, v158)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L10
	} else {
		goto L52
	}
L37:
	;
	v184 = v159
	v186 = v159
	goto L40
L38:
	;
	goto L39
L39:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 44, 4)))
	v263 = int32(base.Ui32(v259)>>(uint(int32(10))%32)) & int32(1023)
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 6, 2))))
	if base.Ui32(v263) < base.Ui32(v264) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4)))
	v191 = v190 + v184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(0)
	v194 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v194)), 0, 4))) = int32(-1)
	v198 = int32(4)
	v199 = v191 + v198
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	v202 = v200 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v202)
	v205 = v191 + int32(16)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 52, 4)))
	v207 = v206 + v184
	v209 = v207 + v198
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v214 = v210 | v211&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v214
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+int32(12))), 0, 4))) = v218
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(5))), 0, 2))))
	v227 = v214&int32(-16776961) | v224<<(uint(v194)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v227
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	v234 = v227&int32(-117440513) | v231&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v234
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v234&int32(-939524097) | v238&int32(939524096)
	v246 = v186 + int32(1)
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 2, 2))))
	if base.Ui32(v246) < base.Ui32(v247) {
		v184 = v184 + int32(20)
		v186 = v246
		goto L40
	} else {
		goto L42
	}
L41:
	;
	goto L39
L42:
	;
	goto L41
L43:
	;
	v266 = v263
	goto L45
L44:
	;
	v266 = v264
	goto L45
L45:
	;
	if v266 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v269 = int32(0)
	v275 = v269
	v276 = v269
	goto L49
L47:
	;
	goto L48
L48:
	;
	goto L36
L49:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4)))
	v282 = v281 + v276
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = int32(0)
	v285 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+v285)), 0, 4))) = int32(-1)
	v289 = int32(4)
	v290 = v282 + v289
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))))
	v293 = v291 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))) = uint8(v293)
	v296 = v282 + int32(16)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 56, 4)))
	v298 = v297 + v275
	v300 = v298 + v289
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	v305 = v301 | v302&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v305
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(12))), 0, 4))) = v309
	v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+int32(5))), 0, 2))))
	v318 = v305&int32(-16776961) | v315<<(uint(v285)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v318
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	v325 = v318&int32(-117440513) | v322&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v325
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v325&int32(-939524097) | v329&int32(939524096)
	v337 = v276 + int32(20)
	if v266*int32(20) != v337 {
		v275 = v275 + int32(32)
		v276 = v337
		goto L49
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	goto L50
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 48, 4))) = l2
	if l2 != 0 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8877783), int32(8702681), int32(1296))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L10
	} else {
		goto L78
	}
L54:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8877692), int32(8702681), int32(1287))
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L10
	} else {
		goto L77
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v50
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	if v353 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 52, 4))) = l1
	if l1 != 0 {
		goto L66
	} else {
		goto L67
	}
L58:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+int32(40))), 0, 4)))
	if v375 != int32(base.Ui32(v386)>>(uint(int32(10))%32))&int32(1023)-int32(3) {
		goto L54
	} else {
		goto L65
	}
L59:
	;
	v375 = int32(0)
	goto L58
L60:
	;
	goto L61
L61:
	;
	v360 = v353
	v361 = int32(0)
	goto L62
L62:
	;
	v370 = v361 + int32(1)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 8, 4)))
	if v371 != 0 {
		v360 = v371
		v361 = v370
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v375 = v370
	goto L58
L64:
	;
	goto L63
L65:
	;
	goto L57
L66:
	;
	v409 = l1
	goto L69
L67:
	;
	goto L68
L68:
	;
	return v50
L69:
	;
	F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, int32(0), v409)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L10
	} else {
		goto L71
	}
L70:
	;
	v425 = l1
	v427 = int32(3)
	goto L73
L71:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(8))), 0, 4)))
	if v422 != 0 {
		v409 = v422
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	v436 = v427 + int32(1)
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 8, 4)))
	if v437 != 0 {
		v425 = v437
		v427 = v436
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+int32(40))), 0, 4)))
	if int32(base.Ui32(v441)>>(uint(int32(10))%32))&int32(1023) != v436 {
		goto L53
	} else {
		goto L76
	}
L75:
	;
	goto L74
L76:
	;
	goto L68
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z21read_first_record_seqP13st_join_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v3 = int32(1)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v7 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v5, v3)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v16 = v3
			return v16
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0+int32(104))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				v16 = v14
				return v16
			}
		}
	}
}
