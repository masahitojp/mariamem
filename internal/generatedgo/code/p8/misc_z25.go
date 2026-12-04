package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z25check_show_routine_accessP3THDP7sp_headPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v74 int32
	_ = v74
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v15 = v9 + int32(8)
	if v15 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = int64(1099511627775)
	} else {
	}
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
	if v21&int32(128) != 0 {
		v74 = int32(1)
	} else {
		v74 = int32(1)
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v74)
	m.G0 = v9 + int32(16)
	return int32(0)
}
func F__Z25fill_show_explain_tabularP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = int32(0)
	v6 = F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb(m, l0, l1, v4, v4)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__Z25fts_optimize_remove_tableP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int64
	_ = v137
	var v141 int64
	_ = v141
	var v145 int64
	_ = v145
	var v149 int64
	_ = v149
	var v153 int64
	_ = v153
	var v157 int64
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int64
	_ = v294
	var v298 int64
	_ = v298
	var v302 int64
	_ = v302
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v330 int32
	_ = v330
	v9 = m.G0
	v11 = v9 - int32(144)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	if v14 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(144)
	return
L2:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570216, 0, 1))))
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	F__ZN2ib4infoD2Ev(m, v22)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L7
	} else {
		goto L54
	}
L4:
	;
	base.MemoryFill(m, v11, int32(0), int32(140))
	v22 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v11)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v48 = F___pthread_mutex_lock(m, v14)
	mBase = m.M
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 1))))
	if v50 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	return
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 140, 4))) = int32(8924837)
	goto L9
L9:
	;
	v28 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v22, v11+int32(140))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v41 = int32(m.ExcTag)
	v42 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	F__ZN2ib4infoD2Ev(m, v22)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L7
	} else {
		goto L15
	}
L12:
	;
	v32 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v28, l0+int32(12))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 140, 4))) = int32(8845698)
	v38 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v32, v11+int32(140))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L3
L15:
	;
	{
		m.ExcTag = uint32(v41)
		m.ExcVals[0] = uint64(v42)
		m.ExcPending = 1
	}
	goto L7
L16:
	;
	v53 = int32(0)
	v56 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v53, int32(40), v53)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L21
	}
L17:
	;
	goto L18
L18:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v269 = F___pthread_mutex_unlock(m, v268)
	mBase = m.M
	goto L1
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 8))) = int64(2)
	v112 = m.G0
	v114 = v112 - int32(48)
	v115 = int32(8)
	v116 = v114 + v115
	v117 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 8))) = v117
	v119 = int32(16)
	v120 = v114 + v119
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8))) = v117
	v123 = int32(24)
	v124 = v114 + v123
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = v117
	v127 = int32(32)
	v128 = v114 + v127
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8))) = v117
	v131 = int32(40)
	v132 = v114 + v131
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8))) = v117
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8))) = v117
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v137
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v115)), 0, 8))) = v141
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v119)), 0, 8))) = v145
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v123)), 0, 8))) = v149
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v127)), 0, 8))) = v153
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v131)), 0, 8))) = v157
	goto L30
L20:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(36))), 0, 4)))
	v75 = v73 + int32(16)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(24))), 0, 4)))
	if base.Ui32(v78) < base.Ui32(v75) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	if v56 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v70 = v61
	goto L20
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v56
	v70 = v56
	goto L20
L25:
	;
	v82 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v56, int32(12))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L7
	} else {
		goto L28
	}
L26:
	;
	v91 = v70
	v92 = v73
	v93 = v75
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(36))), 0, 4))) = v93
	v101 = v91 + v92
	goto L19
L28:
	;
	if v82 == int32(0) {
		v101 = int32(0)
		goto L19
	} else {
		goto L29
	}
L29:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(36))), 0, 4)))
	v91 = v82
	v92 = v88
	v93 = v88 + int32(16)
	goto L27
L30:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+int32(24))), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+int32(36))), 0, 4)))
	v169 = v167 + int32(8)
	if base.Ui32(v164) < base.Ui32(v169) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = v188
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb(m, v196, v101, v197, int32(1))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L7
	} else {
		goto L37
	}
L32:
	;
	v172 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v160, int32(8))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L7
	} else {
		goto L35
	}
L33:
	;
	v181 = v161
	v182 = v167
	v183 = v169
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+int32(36))), 0, 4))) = v183
	v188 = v181 + v182
	goto L31
L35:
	;
	if v172 == int32(0) {
		v188 = int32(0)
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+int32(36))), 0, 4)))
	v181 = v172
	v182 = v178
	v183 = v178 + int32(8)
	goto L34
L37:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	m.T0[v205].(func(*base.Module, int32, int32))(m, v202, int32(27570112))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L7
	} else {
		goto L38
	}
L38:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v211 = F___pthread_cond_timedwait(m, v11, v209, int32(0))
	mBase = m.M
	goto L39
L39:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v214 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L18
L41:
	;
	goto L40
L42:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v217 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v221 = v11 + int32(12)
	goto L44
L44:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	v229 = base.AtomicRmwCmpxchg32(m, v221, int32(0), v225, v225|int32(-2147483648))
	if v225 != v229 {
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v232 = v11 + int32(8)
	goto L47
L46:
	;
	goto L45
L47:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v240 = base.AtomicRmwCmpxchg32(m, v232, int32(0), v236, v236+int32(1))
	if v236 != v240 {
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v242 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v232, v242)
	mBase = m.M
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	if v244&v242 == int32(0) {
		goto L41
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	v250 = v244
	goto L51
L51:
	;
	F___wait(m, v221, int32(0), v250)
	mBase = m.M
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	if v254&int32(2147483647) != 0 {
		v250 = v254
		goto L51
	} else {
		goto L53
	}
L52:
	;
	goto L41
L53:
	;
	goto L52
L54:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	if v273 == int32(0) {
		goto L1
	} else {
		goto L55
	}
L55:
	;
	goto L56
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = int64(10000000)
	v290 = m.G0
	v292 = v290 - int32(16)
	m.G0 = v292
	v294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
	if v294 <= int64(0) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L1
L58:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	if v330 != 0 {
		goto L56
	} else {
		goto L68
	}
L59:
	;
	m.G0 = v292 + int32(16)
	goto L58
L60:
	;
	v298 = base.I64_div_u_s(v294, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 8))) = v298
	v302 = v298*int64(3294967296) + v294
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 4))) = uint32(v302)
	v304 = m.G1
	goto L61
L61:
	;
	v310 = F_clock_nanosleep(m, v292)
	mBase = m.M
	if v310 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L59
L63:
	;
	v311 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v310
	v315 = int32(-1)
	goto L65
L64:
	;
	v315 = int32(0)
	goto L65
L65:
	;
	if v315 != int32(-1) {
		goto L59
	} else {
		goto L66
	}
L66:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	if v318 == int32(27) {
		goto L61
	} else {
		goto L67
	}
L67:
	;
	goto L62
L68:
	;
	goto L57
}
func F__Z25parse_engine_part_optionsP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v97 int32
	_ = v97
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v264 int32
	_ = v264
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 660, 4)))
	if v19 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v264
L2:
	;
	v264 = int32(0)
	goto L1
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v27 = l1 + int32(560)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v36 = v23
	v40 = v22
	goto L5
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 244, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 108, 4)))
	v47 = F__Z20merge_engine_optionsP19engine_option_valueS0_PS0_P11st_mem_root(m, v43, v44, v17+int32(12), v27)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L2
L7:
	;
	return int32(0)
L8:
	;
	if v47 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v264 = int32(1)
	goto L1
L10:
	;
	goto L11
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 812, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v52)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L7
	} else {
		goto L15
	}
L12:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 320, 4)))
	if v206 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L13:
	;
	v184 = F_alloc_root(m, v27, v173)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L7
	} else {
		goto L39
	}
L14:
	;
	v143 = v57
	v144 = int32(0)
	goto L33
L15:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 88, 4)))
	if v57 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	if v58 != 0 {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if v60 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L19:
	;
	v173 = int32(0)
	goto L13
L20:
	;
	v71 = v60
	goto L21
L21:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if v77 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L12
L23:
	;
	v137 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 1))) = uint8(v137)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
	if v139 != 0 {
		v71 = v139
		goto L21
	} else {
		goto L32
	}
L24:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v84 = int32(0)
	goto L25
L25:
	;
	v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v80)), 0, 1))))
	goto L28
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v80
	F_my_error(m, int32(1911), int32(0), v17)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L7
	} else {
		goto L31
	}
L27:
	;
	goto L26
L28:
	;
	if base.B2i32(base.B2i32(base.Ui32(v97-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v97|int32(32)-int32(97)) < base.Ui32(int32(26))) == int32(0))&base.B2i32(v97 != int32(95)) != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v115 = v84 + int32(1)
	if v115 != v77 {
		v84 = v115
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L23
L31:
	;
	v264 = int32(1)
	goto L1
L32:
	;
	goto L22
L33:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155<<(uint(int32(2))%32))), 16946144, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(12))), 0, 4)))
	v162 = v158 + v161
	if base.Ui32(v162) < base.Ui32(v144) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v173 = v164
	goto L13
L35:
	;
	v164 = v144
	goto L37
L36:
	;
	v164 = v162
	goto L37
L37:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(60))), 0, 4)))
	if v169 != 0 {
		v143 = v143 + int32(56)
		v144 = v164
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L34
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 4))) = v184
	v187 = int32(1)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v190 = F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root(m, l0, v184, v188, v57, v187, v27)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L7
	} else {
		goto L40
	}
L40:
	;
	if v190 != 0 {
		v264 = v187
		goto L1
	} else {
		goto L41
	}
L41:
	;
	goto L12
L42:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	if v246 != 0 {
		v36 = v246
		v40 = v245
		goto L5
	} else {
		goto L48
	}
L43:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
	if v210 == int32(0) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 4)))
	v216 = v209
	v217 = v210
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 112, 4))) = v213
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 4, 4)))
	if v230 != 0 {
		v216 = v229
		v217 = v230
		goto L45
	} else {
		goto L47
	}
L46:
	;
	goto L42
L47:
	;
	goto L46
L48:
	;
	goto L6
}
func F__Z25srv_printf_innodb_monitorP8_IO_FILEmPmS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v47 int64
	_ = v47
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v67 int64
	_ = v67
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 float64
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int64
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int64
	_ = v208
	var v210 int64
	_ = v210
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v236 int32
	_ = v236
	var v247 int32
	_ = v247
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v251, v251__h uint64
	_, _ = v251, v251__h
	var v254, v254__h uint64
	_, _ = v254, v254__h
	var v257, v257__h uint64
	_, _ = v257, v257__h
	var v258, v258__h uint64
	_, _ = v258, v258__h
	var v260 int32
	_ = v260
	var v265, v265__h uint64
	_, _ = v265, v265__h
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int64
	_ = v313
	var v314 int64
	_ = v314
	var v321 int64
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int64
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int64
	_ = v501
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v521 int32
	_ = v521
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v585 int32
	_ = v585
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v627 int64
	_ = v627
	var v630 int32
	_ = v630
	var v631 int64
	_ = v631
	var v633 int64
	_ = v633
	var v639 int64
	_ = v639
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v708 float64
	_ = v708
	var v714 int32
	_ = v714
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v753 int32
	_ = v753
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v840 int32
	_ = v840
	var v845, v845__h uint64
	_, _ = v845, v845__h
	var v866 int32
	_ = v866
	var v867, v867__h uint64
	_, _ = v867, v867__h
	var v870, v870__h uint64
	_, _ = v870, v870__h
	var v873, v873__h uint64
	_, _ = v873, v873__h
	var v876, v876__h uint64
	_, _ = v876, v876__h
	var v877, v877__h uint64
	_, _ = v877, v877__h
	var v879 int32
	_ = v879
	var v882, v882__h uint64
	_, _ = v882, v882__h
	var v887 int32
	_ = v887
	var v892 int32
	_ = v892
	var v897, v897__h uint64
	_, _ = v897, v897__h
	var v918 int32
	_ = v918
	var v919, v919__h uint64
	_, _ = v919, v919__h
	var v922, v922__h uint64
	_, _ = v922, v922__h
	var v925, v925__h uint64
	_, _ = v925, v925__h
	var v928, v928__h uint64
	_, _ = v928, v928__h
	var v929, v929__h uint64
	_, _ = v929, v929__h
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v940, v940__h uint64
	_, _ = v940, v940__h
	var v943, v943__h uint64
	_, _ = v943, v943__h
	var v947 int32
	_ = v947
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1019 int32
	_ = v1019
	var v1025 int32
	_ = v1025
	var v1029 int32
	_ = v1029
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1040 int32
	_ = v1040
	var v1044 int32
	_ = v1044
	var v1053 int32
	_ = v1053
	var v1063 int32
	_ = v1063
	var v1064 int64
	_ = v1064
	var v1067 int64
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1072 int64
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1080 int32
	_ = v1080
	var v1096 int64
	_ = v1096
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1112 int64
	_ = v1112
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1125 int64
	_ = v1125
	var v1128 int64
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1152 int32
	_ = v1152
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1196 int32
	_ = v1196
	var v1198 int32
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1227 float64
	_ = v1227
	var v1231 int32
	_ = v1231
	var v1235 int64
	_ = v1235
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1250 int32
	_ = v1250
	var v1254 int32
	_ = v1254
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1263 int32
	_ = v1263
	var v1267 int64
	_ = v1267
	var v1271 float64
	_ = v1271
	var v1276, v1276__h uint64
	_, _ = v1276, v1276__h
	var v1279 int64
	_ = v1279
	var v1282, v1282__h uint64
	_, _ = v1282, v1282__h
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1293 float64
	_ = v1293
	var v1295 float64
	_ = v1295
	var v1299 int32
	_ = v1299
	var v1306 float64
	_ = v1306
	var v1308 int32
	_ = v1308
	var v1310 float64
	_ = v1310
	var v1313 float64
	_ = v1313
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1332 float64
	_ = v1332
	var v1335, v1335__h uint64
	_, _ = v1335, v1335__h
	var v1336 int32
	_ = v1336
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1344 int32
	_ = v1344
	var v1347, v1347__h uint64
	_, _ = v1347, v1347__h
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1368 int32
	_ = v1368
	var v1370 int32
	_ = v1370
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1392 int32
	_ = v1392
	var v1410 int32
	_ = v1410
	var v1415 int32
	_ = v1415
	var v1416 int32
	_ = v1416
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1424 int32
	_ = v1424
	var v1425 int32
	_ = v1425
	var v1427 int32
	_ = v1427
	var v1430 int32
	_ = v1430
	var v1431 int32
	_ = v1431
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	v5 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(128)
	m.G0 = v21
	v24 = F___pthread_mutex_lock(m, int32(27745100))
	mBase = m.M
	v28 = m.G0
	v30 = v28 - int32(16)
	m.G0 = v30
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8))) = int64(0)
	v35 = int64(1000000000)
	v38 = F___wasi_clock_time_get(m, v5, v35, v30+int32(8))
	mBase = m.M
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8)))
	v41 = base.I64_div_u_s(v39, v35)
	goto L3
L1:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27745128, 0, 8)))
	goto L5
L3:
	;
	goto L4
L4:
	;
	m.G0 = v30 + int32(16)
	goto L1
L5:
	;
	v54 = m.G0
	v56 = v54 - int32(16)
	m.G0 = v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8))) = int64(0)
	v61 = int64(1000000000)
	v64 = F___wasi_clock_time_get(m, int32(0), v61, v56+int32(8))
	mBase = m.M
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8)))
	v67 = base.I64_div_u_s(v65, v61)
	goto L8
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27745128, 0, 8))) = v67
	v76 = F_fwrite(m, int32(8940194), int32(39), int32(1), l0)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	m.G0 = v56 + int32(16)
	goto L6
L10:
	;
	return int32(0)
L11:
	;
	F__Z18ut_print_timestampP8_IO_FILE(m, l0)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v83 = base.F64_add(base.F64_convert_i64_s(v41-v47), float64(0.001))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4))) = base.I32_trunc_sat_f64_u(v83)
	v89 = F_fprintf(m, l0, int32(8934286), v21+int32(112))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v94 = F_fwrite(m, int32(8950261), int32(54), int32(1), l0)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745072, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v97
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745076, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 100, 4))) = v100
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745080, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4))) = v103
	v108 = F_fprintf(m, l0, int32(8931813), v21+int32(96))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v113 = F_fwrite(m, int32(8950402), int32(33), int32(1), l0)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v116 = F___pthread_mutex_lock(m, int32(27619004))
	mBase = m.M
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v118 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v134 = F___pthread_mutex_unlock(m, int32(27619004))
	mBase = m.M
	v135 = m.G0
	v137 = v135 - int32(48)
	m.G0 = v137
	if l1 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L18:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	v121 = F_ftell(m, v120)
	mBase = m.M
	if v121 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v127 = F_fwrite(m, int32(8949978), int32(75), int32(1), l0)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	F__Z12ut_copy_fileP8_IO_FILES0_(m, l0, v130)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L10
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	m.G0 = v137 + int32(48)
	if v280 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L23:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587768, 0, 4)))
	if v178 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L24:
	;
	if v148 == int32(0) {
		goto L23
	} else {
		goto L44
	}
L25:
	;
	goto L28
L26:
	;
	goto L27
L27:
	;
	goto L35
L28:
	;
	v143 = int32(0)
	v147 = base.AtomicRmwCmpxchg32(m, int32(27587584), v143, v143, int32(2147483647))
	if v147 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L24
L32:
	;
	v148 = int32(10)
	goto L34
L33:
	;
	v148 = v143
	goto L34
L34:
	;
	goto L31
L35:
	;
	v154 = int32(0)
	v158 = base.AtomicRmwCmpxchg32(m, int32(27587584), v154, v154, int32(2147483647))
	if v158 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	if v159 == int32(0) {
		goto L23
	} else {
		goto L42
	}
L38:
	;
	goto L36
L39:
	;
	v159 = int32(10)
	goto L41
L40:
	;
	v159 = v154
	goto L41
L41:
	;
	goto L38
L42:
	;
	v168 = F_fwrite(m, int32(8939915), int32(51), int32(1), l0)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L10
	} else {
		goto L43
	}
L43:
	;
	v280 = int32(0)
	goto L22
L44:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27587584))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L10
	} else {
		goto L45
	}
L45:
	;
	goto L23
L46:
	;
	v192 = int32(1)
	v196 = F_fwrite(m, int32(8950362), int32(39), v192, l0)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L10
	} else {
		goto L51
	}
L47:
	;
	v184 = F_fwrite(m, int32(8950054), int32(75), int32(1), l0)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L10
	} else {
		goto L48
	}
L48:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v187 != 0 {
		goto L46
	} else {
		goto L49
	}
L49:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587788, 0, 4)))
	F__Z12ut_copy_fileP8_IO_FILES0_(m, l0, v189)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L10
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	v200 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 32, 8))) = v200
	v205 = F_fprintf(m, l0, int32(8931946), v137+int32(32))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L10
	} else {
		goto L52
	}
L52:
	;
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587240, 0, 8)))
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587232, 0, 8)))
	v214 = base.AtomicLoad32_8u(m, int32(27587081), int32(0))
	if v214 != int32(1) {
		v228 = int32(8686625)
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v234, v234__h = 0x0, 0x0
	v236 = int32(0)
	goto L60
L54:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745616, 0, 4)))
	if int32(0) < v219 {
		v228 = int32(8604112)
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v226 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587084), int32(0), 4)))))
	if v226 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v227 = int32(8681018)
	goto L58
L57:
	;
	v227 = int32(8642061)
	goto L58
L58:
	;
	v228 = v227
	goto L53
L59:
	;
	__sv1, __sv1__h = base.Simd_p_fx97(m, v265, v265__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(20))), 0, 4))) = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(16))), 0, 4))) = v228
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 8))) = v208
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8))) = v210
	v278 = F_fprintf(m, l0, int32(8931664), v137)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L10
	} else {
		goto L63
	}
L60:
	;
	v247 = int32(0)
	v258, v258__h = base.Simd_p_fx194(m, v236, v234, v234__h)
	v260 = v236 + int32(512)
	if v260 != int32(16384) {
		v234, v234__h = v258, v258__h
		v236 = v260
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v265, v265__h = base.Simd_p_fx96(m, v258, v258__h)
	goto L59
L62:
	;
	goto L61
L63:
	;
	v280 = v192
	goto L22
L64:
	;
	v611 = F_fwrite(m, int32(8950436), int32(27), int32(1), l0)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L10
	} else {
		goto L180
	}
L65:
	;
	if l2 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v289 = F_ftell(m, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v289 | v289>>(uint(int32(31))%32)
	goto L68
L67:
	;
	goto L68
L68:
	;
	v295 = m.G0
	v297 = v295 - int32(32)
	m.G0 = v297
	v302 = F_fwrite(m, int32(8947415), int32(39), int32(1), l0)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L10
	} else {
		goto L69
	}
L69:
	;
	v307 = m.G0
	v308 = int32(16)
	v309 = v307 - v308
	m.G0 = v309
	v312 = F___clock_gettime(m, int32(0), v309)
	mBase = m.M
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 8)))
	v314 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 8, 4))))
	m.G0 = v309 + v308
	v321 = base.I64_div_u_s(v314, int64(1000))
	goto L70
L70:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 16, 8))) = v313*int64(1000000) + v321
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4))) = l0
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587228, 0, 4)))
	if v326 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 40, 4)))
	v329 = v327
	goto L73
L72:
	;
	v329 = int32(0)
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 24, 4))) = v329
	v332 = F___pthread_mutex_lock(m, int32(18640064))
	mBase = m.M
	v333 = int32(18640128)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18640128, 0, 4)))
	if v334 != v333 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v338 = v334
	goto L77
L75:
	;
	goto L76
L76:
	;
	v543 = F___pthread_mutex_unlock(m, int32(18640064))
	mBase = m.M
	goto L163
L77:
	;
	v355 = m.G0
	v357 = v355 - int32(720)
	m.G0 = v357
	v360 = v297 + int32(8)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 16, 4)))
	if v338 == v361 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L76
L79:
	;
	m.G0 = v357 + int32(720)
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	if v521 != int32(18640128) {
		v338 = v521
		goto L77
	} else {
		goto L162
	}
L80:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4)))
	v364 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 8, 8)))
	F__Z34lock_trx_print_wait_and_mvcc_stateP8_IO_FILEPK5trx_t11my_hrtime_t(m, v363, v338, v364)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L10
	} else {
		goto L81
	}
L81:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1594, 1))))
	if v367 != int32(1) {
		goto L79
	} else {
		goto L82
	}
L82:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744973, 0, 1))))
	if v371 == int32(0) {
		goto L79
	} else {
		goto L83
	}
L83:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4)))
	v375 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 688, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 160, 4))) = v375
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 12, 4))) = v375
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 20, 4))) = v357 + int32(32)
	v390 = v357 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 176, 4))) = v390
	v393 = v357 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 168, 4))) = v393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 164, 4))) = v393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = v390
	goto L84
L84:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1288, 4)))
	if v397 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	F__ZN5mtr_tD2Ev(m, v357)
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L10
	} else {
		goto L161
	}
L86:
	;
	goto L88
L87:
	;
	v510 = F_fwrite(m, int32(8939791), int32(58), int32(1), v374)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L10
	} else {
		goto L160
	}
L88:
	;
	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 56, 1))))
	if v400&int32(8) == int32(0) {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	goto L87
L90:
	;
	v500 = int32(m.ExcTag)
	v501 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v357
	F__ZN5mtr_tD2Ev(m, v357)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L10
	} else {
		goto L159
	}
L91:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 8, 4)))
	if v409 == int32(0) {
		goto L85
	} else {
		goto L97
	}
L92:
	;
	F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v374, v397, v357)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L90
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v374, v397)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L90
	} else {
		goto L96
	}
L95:
	;
	goto L91
L96:
	;
	goto L91
L97:
	;
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 56, 1))))
	if v412&int32(8) != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 8, 4)))
	if v419 == int32(0) {
		goto L85
	} else {
		goto L104
	}
L99:
	;
	F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v374, v409)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L90
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v374, v409, v357)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L90
	} else {
		goto L103
	}
L102:
	;
	goto L98
L103:
	;
	goto L98
L104:
	;
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 56, 1))))
	if v422&int32(8) != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 8, 4)))
	if v429 == int32(0) {
		goto L85
	} else {
		goto L111
	}
L106:
	;
	F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v374, v419)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L90
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v374, v419, v357)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L90
	} else {
		goto L110
	}
L109:
	;
	goto L105
L110:
	;
	goto L105
L111:
	;
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 56, 1))))
	if v432&int32(8) != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 8, 4)))
	if v439 == int32(0) {
		goto L85
	} else {
		goto L118
	}
L113:
	;
	F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v374, v429)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L90
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v374, v429, v357)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L90
	} else {
		goto L117
	}
L116:
	;
	goto L112
L117:
	;
	goto L112
L118:
	;
	v442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 56, 1))))
	if v442&int32(8) != 0 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 8, 4)))
	if v449 == int32(0) {
		goto L85
	} else {
		goto L125
	}
L120:
	;
	F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v374, v439)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L90
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v374, v439, v357)
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L90
	} else {
		goto L124
	}
L123:
	;
	goto L119
L124:
	;
	goto L119
L125:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 56, 1))))
	if v452&int32(8) != 0 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 8, 4)))
	if v459 == int32(0) {
		goto L85
	} else {
		goto L132
	}
L127:
	;
	F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v374, v449)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L90
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v374, v449, v357)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L90
	} else {
		goto L131
	}
L130:
	;
	goto L126
L131:
	;
	goto L126
L132:
	;
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 56, 1))))
	if v462&int32(8) != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 8, 4)))
	if v469 == int32(0) {
		goto L85
	} else {
		goto L139
	}
L134:
	;
	F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v374, v459)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L90
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v374, v459, v357)
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L90
	} else {
		goto L138
	}
L137:
	;
	goto L133
L138:
	;
	goto L133
L139:
	;
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 56, 1))))
	if v472&int32(8) != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 8, 4)))
	if v479 == int32(0) {
		goto L85
	} else {
		goto L146
	}
L141:
	;
	F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v374, v469)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L90
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v374, v469, v357)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L90
	} else {
		goto L145
	}
L144:
	;
	goto L140
L145:
	;
	goto L140
L146:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 56, 1))))
	if v482&int32(8) != 0 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 8, 4)))
	if v489 == int32(0) {
		goto L85
	} else {
		goto L153
	}
L148:
	;
	F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v374, v479)
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L90
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v374, v479, v357)
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L90
	} else {
		goto L152
	}
L151:
	;
	goto L147
L152:
	;
	goto L147
L153:
	;
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 56, 1))))
	if v492&int32(8) != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v374, v489)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L90
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v374, v489, v357)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L90
	} else {
		goto L158
	}
L157:
	;
	goto L87
L158:
	;
	goto L89
L159:
	;
	{
		m.ExcTag = uint32(v500)
		m.ExcVals[0] = uint64(v501)
		m.ExcPending = 1
	}
	goto L10
L160:
	;
	goto L85
L161:
	;
	goto L79
L162:
	;
	goto L78
L163:
	;
	v544 = int32(27587584)
	goto L167
L164:
	;
	m.G0 = v297 + int32(32)
	if l3 == int32(0) {
		goto L64
	} else {
		goto L179
	}
L166:
	;
	goto L164
L167:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v556 = int32(1)
	v560 = v555 & int32(2147483647)
	if v560 != v556 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	if v567 != 0 {
		goto L176
	} else {
		goto L177
	}
L169:
	;
	v563 = v555 - v556
	goto L171
L170:
	;
	v563 = int32(0)
	goto L171
L171:
	;
	if v560 != int32(2147483647) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v567 = v563
	goto L174
L173:
	;
	v567 = int32(0)
	goto L174
L174:
	;
	v569 = base.AtomicRmwCmpxchg32(m, v544, int32(0), v555, v567)
	if v569 != v555 {
		goto L167
	} else {
		goto L175
	}
L175:
	;
	goto L168
L176:
	;
	goto L166
L177:
	;
	v571 = int32(0)
	if base.B2i32(v554 == v571)&base.B2i32(v571 <= v555) != 0 {
		goto L176
	} else {
		goto L178
	}
L178:
	;
	F___wasilibc_futex_wake_wasix(m, v544, v560)
	mBase = m.M
	goto L176
L179:
	;
	v585 = F_ftell(m, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v585 | v585>>(uint(int32(31))%32)
	goto L64
L180:
	;
	v613 = m.G0
	v615 = v613 + int32(-64)
	m.G0 = v615
	goto L181
L181:
	;
	v620 = m.G0
	v622 = v620 - int32(16)
	m.G0 = v622
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 8, 8))) = int64(0)
	v627 = int64(1000000000)
	v630 = F___wasi_clock_time_get(m, int32(0), v627, v622+int32(8))
	mBase = m.M
	v631 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 8, 8)))
	v633 = base.I64_div_u_s(v631, v627)
	goto L186
L182:
	;
	v646 = int32(0)
	v647 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618852), int32(0), 4)))))
	v650 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618864), int32(0), 4)))))
	v653 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618868), int32(0), 4)))))
	v656 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618872), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 60, 4))) = v656
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 56, 4))) = v653
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 52, 4))) = v650
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 48, 4))) = v647
	v664 = F_fprintf(m, l0, int32(8934405), v613+int32(-16))
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L10
	} else {
		goto L189
	}
L184:
	;
	v639 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27618888, 0, 8)))
	goto L188
L186:
	;
	goto L187
L187:
	;
	m.G0 = v622 + int32(16)
	goto L184
L188:
	;
	goto L182
L189:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27561128, 0, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27561224, 0, 4)))
	if v667|v669 != 0 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 36, 4))) = v669
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 32, 4))) = v667
	v676 = F_fprintf(m, l0, int32(8934027), v613+int32(-32))
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L10
	} else {
		goto L193
	}
L191:
	;
	goto L192
L192:
	;
	v680 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618864), int32(0), 4)))))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618896, 0, 4)))
	if v680 != v682 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	goto L192
L194:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618880, 0, 4)))
	v688 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618864), int32(0), 4)))))
	v690 = base.I32_div_u_s(v685, v688-v682)
	v691 = v690
	goto L196
L195:
	;
	v691 = v5
	goto L196
L196:
	;
	v693 = int32(0)
	v694 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618864), int32(0), 4)))))
	v697 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618868), int32(0), 4)))))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618900, 0, 4)))
	v702 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618872), int32(0), 4)))))
	v708 = base.F64_add(base.F64_convert_i64_s(v633-v639), float64(0.001))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613+int32(-48))), 0, 8))) = base.F64_div(base.F64_convert_i32_u(v697-v699), v708)
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618904, 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613+int32(-40))), 0, 8))) = base.F64_div(base.F64_convert_i32_u(v702-v714), v708)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 0, 8))) = base.F64_div(base.F64_convert_i32_u(v694-v682), v708)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 8, 4))) = v691
	v725 = F_fprintf(m, l0, int32(8934974), v615)
	mBase = m.M
	v726 = m.ExcPending
	if v726 != 0 {
		goto L10
	} else {
		goto L197
	}
L197:
	;
	v729 = int32(0)
	v730 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618864), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618896, 0, 4))) = v730
	v735 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618868), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618900, 0, 4))) = v735
	v740 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618872), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618904, 0, 4))) = v740
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27618888, 0, 8))) = v633
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618880, 0, 4))) = v729
	m.G0 = v615 - int32(-64)
	v753 = base.AtomicLoad32_8u(m, int32(18673664), v729)
	if v753 == int32(1) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v759 = F_fwrite(m, int32(8950200), int32(60), int32(1), l0)
	mBase = m.M
	v760 = m.ExcPending
	if v760 != 0 {
		goto L10
	} else {
		goto L201
	}
L199:
	;
	goto L200
L200:
	;
	v984 = F_fwrite(m, int32(8950464), int32(12), int32(1), l0)
	mBase = m.M
	v985 = m.ExcPending
	if v985 != 0 {
		goto L10
	} else {
		goto L222
	}
L201:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if v762 != 0 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v767 = int32(0)
	v768 = int32(18673808)
	goto L205
L203:
	;
	goto L204
L204:
	;
	v840 = int32(-8192)
	v845, v845__h = 0x0, 0x0
	goto L215
L205:
	;
	goto L207
L206:
	;
	goto L204
L207:
	;
	v784 = v768 - int32(40)
	v785 = F___pthread_mutex_lock(m, v784)
	mBase = m.M
	goto L208
L208:
	;
	v791 = int32(0)
	v792 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v768-int32(48), int32(0), 4)))))
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768-int32(16))), 0, 4)))
	v797 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v768, int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v792
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v795 + base.B2i32(v797 != v791)
	v806 = F_fprintf(m, l0, int32(8951280), v21+int32(80))
	mBase = m.M
	v807 = m.ExcPending
	if v807 != 0 {
		goto L10
	} else {
		goto L210
	}
L210:
	;
	goto L211
L211:
	;
	v808 = F___pthread_mutex_unlock(m, v784)
	mBase = m.M
	goto L212
L212:
	;
	v815 = v767 + int32(1)
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if base.Ui32(v815) < base.Ui32(v817) {
		v767 = v815
		v768 = v768 + int32(128)
		goto L205
	} else {
		goto L214
	}
L214:
	;
	goto L206
L215:
	;
	v866 = int32(0)
	v877, v877__h = base.Simd_p_fx191(m, v840+int32(27578624)-int32(-8192), v840, v845, v845__h)
	v879 = v840 + int32(256)
	if v879 != 0 {
		v840 = v879
		v845, v845__h = v877, v877__h
		goto L215
	} else {
		goto L217
	}
L216:
	;
	v882, v882__h = base.Simd_p_fx96(m, v877, v877__h)
	__sv2, __sv2__h = base.Simd_p_fx97(m, v882, v882__h)
	v887 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
	v892 = int32(-8192)
	v897, v897__h = 0x0, 0x0
	goto L218
L217:
	;
	goto L216
L218:
	;
	v918 = int32(0)
	v929, v929__h = base.Simd_p_fx192(m, v892+int32(27570368)-int32(-8192), v892, v897, v897__h)
	v931 = v892 + int32(256)
	if v931 != 0 {
		v892 = v931
		v897, v897__h = v929, v929__h
		goto L218
	} else {
		goto L220
	}
L219:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586816, 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 8))) = base.F64_div(base.F64_convert_i32_u(v887-v933), v83)
	v943, v943__h = base.Simd_p_fx476(m, v929, v929__h)
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27578560, 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 8))) = base.F64_div(base.F64_convert_i32_u(base.Simd_p_i32x4_extract_lane(v943, v943__h, int32(0))-v947), v83)
	v955 = F_fprintf(m, l0, int32(8934926), v21-int32(-64))
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L10
	} else {
		goto L221
	}
L220:
	;
	goto L219
L221:
	;
	v957 = int32(0)
	base.Simd_p_v128_store32_lane(m, v957, int32(27578560), v957, v943, v943__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586816, 0, 4))) = v887
	goto L200
L222:
	;
	v986 = m.G0
	v988 = v986 - int32(32)
	m.G0 = v988
	goto L223
L223:
	;
	v990 = int32(27746216)
	v993 = F___pthread_rwlock_trywrlock(m, v990)
	mBase = m.M
	if v993 != int32(10) {
		goto L227
	} else {
		goto L228
	}
L224:
	;
	v1063 = int32(0)
	v1064 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v1067 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	v1069 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v1072 = v1064 + v1067&int64(8589934591)
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
	if v1074 == v1063 {
		v1112 = v1072
		goto L251
	} else {
		goto L252
	}
L226:
	;
	goto L224
L227:
	;
	goto L226
L228:
	;
	v998 = int32(-100)
	goto L229
L229:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v1000 == int32(0) {
		goto L231
	} else {
		goto L232
	}
L230:
	;
	v1013 = F___pthread_rwlock_trywrlock(m, v990)
	mBase = m.M
	if v1013 != int32(10) {
		goto L227
	} else {
		goto L237
	}
L231:
	;
	goto L230
L232:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v1003 != 0 {
		goto L231
	} else {
		goto L233
	}
L233:
	;
	v1004 = base.AtomicFence(m)
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v1005 == int32(0) {
		goto L231
	} else {
		goto L234
	}
L234:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v1008 != 0 {
		goto L231
	} else {
		goto L235
	}
L235:
	;
	v1009 = base.AtomicFence(m)
	v1011 = v998 + int32(2)
	if v1011 != 0 {
		v998 = v1011
		goto L229
	} else {
		goto L236
	}
L236:
	;
	goto L231
L237:
	;
	goto L238
L238:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v1019 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	goto L227
L240:
	;
	v1053 = F___pthread_rwlock_trywrlock(m, v990)
	mBase = m.M
	if v1053 == int32(10) {
		goto L238
	} else {
		goto L250
	}
L241:
	;
	goto L242
L242:
	;
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v1029 = base.AtomicRmwCmpxchg32(m, v990, int32(4), v1025, v1025+int32(1))
	if v1025 != v1029 {
		goto L242
	} else {
		goto L244
	}
L243:
	;
	v1032 = v1019 | int32(-2147483648)
	v1034 = base.AtomicRmwCmpxchg32(m, v990, int32(0), v1019, v1032)
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v1036 = F___timedwait(m, v990, v1032)
	mBase = m.M
	goto L245
L244:
	;
	goto L243
L245:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v1044 = base.AtomicRmwCmpxchg32(m, v990, int32(4), v1040, v1040-int32(1))
	if v1040 != v1044 {
		goto L245
	} else {
		goto L247
	}
L246:
	;
	if v1036 == int32(0) {
		goto L240
	} else {
		goto L248
	}
L247:
	;
	goto L246
L248:
	;
	if v1036 != int32(27) {
		goto L227
	} else {
		goto L249
	}
L249:
	;
	goto L240
L250:
	;
	goto L239
L251:
	;
	v1122 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	v1124 = int32(0)
	v1125 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	v1128 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	goto L258
L252:
	;
	v1080 = v1074
	goto L253
L253:
	;
	v1096 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v1080, int32(16), 8)))))
	if v1096 != int64(1) {
		v1112 = v1096
		goto L251
	} else {
		goto L255
	}
L254:
	;
	v1112 = v1072
	goto L251
L255:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v1080)
	mBase = m.M
	v1100 = m.ExcPending
	if v1100 != 0 {
		goto L10
	} else {
		goto L256
	}
L256:
	;
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
	if v1102 != 0 {
		v1080 = v1102
		goto L253
	} else {
		goto L257
	}
L257:
	;
	goto L254
L258:
	;
	v1129 = int32(27746216)
	goto L262
L259:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988+int32(24))), 0, 8))) = v1128
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988+int32(16))), 0, 8))) = v1112
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 8, 8))) = v1125
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 8))) = v1072
	v1174 = F_fprintf(m, l0, int32(8932028), v988)
	mBase = m.M
	v1175 = m.ExcPending
	if v1175 != 0 {
		goto L10
	} else {
		goto L274
	}
L261:
	;
	goto L259
L262:
	;
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v1141 = int32(1)
	v1145 = v1140 & int32(2147483647)
	if v1145 != v1141 {
		goto L264
	} else {
		goto L265
	}
L263:
	;
	if v1152 != 0 {
		goto L271
	} else {
		goto L272
	}
L264:
	;
	v1148 = v1140 - v1141
	goto L266
L265:
	;
	v1148 = int32(0)
	goto L266
L266:
	;
	if v1145 != int32(2147483647) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v1152 = v1148
	goto L269
L268:
	;
	v1152 = int32(0)
	goto L269
L269:
	;
	v1154 = base.AtomicRmwCmpxchg32(m, v1129, int32(0), v1140, v1152)
	if v1154 != v1140 {
		goto L262
	} else {
		goto L270
	}
L270:
	;
	goto L263
L271:
	;
	goto L261
L272:
	;
	v1156 = int32(0)
	if base.B2i32(v1139 == v1156)&base.B2i32(v1156 <= v1140) != 0 {
		goto L271
	} else {
		goto L273
	}
L273:
	;
	F___wasilibc_futex_wake_wasix(m, v1129, v1145)
	mBase = m.M
	goto L271
L274:
	;
	m.G0 = v988 + int32(32)
	v1182 = F_fwrite(m, int32(8950130), int32(69), int32(1), l0)
	mBase = m.M
	v1183 = m.ExcPending
	if v1183 != 0 {
		goto L10
	} else {
		goto L275
	}
L275:
	;
	v1186 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27549892), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = v1186
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741916, 0, 4)))
	v1191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741900, 0, 4)))
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741944, 0, 4)))
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741864, 0, 4)))
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741856, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4))) = (v1189+v1191)*int32(1572) + (v1196+(v1198+v1200))<<(uint(int32(2))%32)
	v1210 = F_fprintf(m, l0, int32(8931747), v21+int32(48))
	mBase = m.M
	v1211 = m.ExcPending
	if v1211 != 0 {
		goto L10
	} else {
		goto L276
	}
L276:
	;
	v1212 = m.G0
	v1214 = v1212 - int32(384)
	m.G0 = v1214
	F__ZN10buf_pool_t8get_infoEP15buf_pool_info_t(m, v1214+int32(200))
	mBase = m.M
	v1219 = m.ExcPending
	if v1219 != 0 {
		goto L10
	} else {
		goto L277
	}
L277:
	;
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214+int32(160))), 0, 4))) = v1222
	v1227 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27621336, 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214+int32(176))), 0, 8))) = v1227
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214+int32(184))), 0, 4))) = v1231
	v1235 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 228, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214+int32(188))), 0, 8))) = v1235
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 204, 4)))
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 212, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214+int32(168))), 0, 8))) = base.F64_mul(base.F64_div(base.F64_convert_i32_u(v1222), base.F64_add(base.F64_convert_i32_u(v1240+v1241), float64(1))), float64(100))
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 144, 4))) = v1250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 148, 4))) = v1241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 152, 4))) = v1240
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 156, 4))) = v1254
	v1259 = F_fprintf(m, l0, int32(8931321), v1214+int32(144))
	mBase = m.M
	v1260 = m.ExcPending
	if v1260 != 0 {
		goto L10
	} else {
		goto L278
	}
L278:
	;
	v1263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214+int32(104))), 0, 4))) = v1263
	v1267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 248, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214+int32(108))), 0, 8))) = v1267
	v1271 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 296, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214+int32(120))), 0, 8))) = v1271
	v1276, v1276__h = base.Simd_p_v128_load(m, v1214, int32(304))
	base.Simd_p_v128_store(m, v1214+int32(128), int32(0), v1276, v1276__h)
	v1279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 236, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 80, 8))) = v1279
	v1282, v1282__h = base.Simd_p_v128_load(m, v1214, int32(280))
	base.Simd_p_v128_store(m, v1214, int32(88), v1282, v1282__h)
	v1288 = F_fprintf(m, l0, int32(8934771), v1214+int32(80))
	mBase = m.M
	v1289 = m.ExcPending
	if v1289 != 0 {
		goto L10
	} else {
		goto L279
	}
L279:
	;
	v1290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 272, 4)))
	if v1290 != 0 {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	v1332 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 336, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214+int32(48))), 0, 8))) = v1332
	v1335, v1335__h = base.Simd_p_v128_load(m, v1214, int32(344))
	v1336 = int32(32)
	base.Simd_p_v128_store(m, v1214, v1336, v1335, v1335__h)
	v1341 = F_fprintf(m, l0, int32(8935038), v1214+v1336)
	mBase = m.M
	v1342 = m.ExcPending
	if v1342 != 0 {
		goto L10
	} else {
		goto L289
	}
L281:
	;
	v1291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 324, 4)))
	v1293 = float64(1000)
	v1295 = base.F64_convert_i32_u(v1290)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 68, 4))) = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_mul(base.F64_convert_i32_u(v1291), v1293), v1295))
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 72, 4))) = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_mul(base.F64_convert_i32_u(v1299), v1293), v1295))
	v1306 = float64(1)
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 320, 4)))
	v1310 = base.F64_div(base.F64_convert_i32_u(v1308), v1295)
	if base.F64_gt(v1310, v1306) != 0 {
		goto L284
	} else {
		goto L285
	}
L282:
	;
	goto L283
L283:
	;
	v1327 = F_fwrite(m, int32(8933108), int32(49), int32(1), l0)
	mBase = m.M
	v1328 = m.ExcPending
	if v1328 != 0 {
		goto L10
	} else {
		goto L288
	}
L284:
	;
	v1313 = v1306
	goto L286
L285:
	;
	v1313 = v1310
	goto L286
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 64, 4))) = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(v1306, v1313), float64(1000)))
	v1322 = F_fprintf(m, l0, int32(8947663), v1214-int32(-64))
	mBase = m.M
	v1323 = m.ExcPending
	if v1323 != 0 {
		goto L10
	} else {
		goto L287
	}
L287:
	;
	goto L280
L288:
	;
	goto L280
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 0, 4))) = v1240
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 360, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 4, 4))) = v1344
	v1347, v1347__h = base.Simd_p_v128_load(m, v1214, int32(364))
	base.Simd_p_v128_store(m, v1214, int32(8), v1347, v1347__h)
	v1351 = F_fprintf(m, l0, int32(8939710), v1214)
	mBase = m.M
	v1352 = m.ExcPending
	if v1352 != 0 {
		goto L10
	} else {
		goto L290
	}
L290:
	;
	m.G0 = v1214 + int32(384)
	v1359 = F_fwrite(m, int32(8950316), int32(45), int32(1), l0)
	mBase = m.M
	v1360 = m.ExcPending
	if v1360 != 0 {
		goto L10
	} else {
		goto L291
	}
L291:
	;
	v1362 = F___pthread_mutex_lock(m, int32(18640064))
	mBase = m.M
	v1363 = int32(18640128)
	v1364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18640128, 0, 4)))
	if v1364 != v1363 {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v1368 = v729
	v1370 = v1364
	goto L295
L293:
	;
	v1392 = v729
	goto L294
L294:
	;
	v1410 = F___pthread_mutex_unlock(m, int32(18640064))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = v1392
	v1415 = F_fprintf(m, l0, int32(8940080), v21+int32(32))
	mBase = m.M
	v1416 = m.ExcPending
	if v1416 != 0 {
		goto L10
	} else {
		goto L298
	}
L295:
	;
	v1386 = base.AtomicLoad32_8u(m, v1370, int32(1384))
	v1387 = v1368 + v1386
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1370)), 0, 4)))
	if v1388 != int32(18640128) {
		v1368 = v1387
		v1370 = v1388
		goto L295
	} else {
		goto L297
	}
L296:
	;
	v1392 = v1387
	goto L294
L297:
	;
	goto L296
L298:
	;
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v1419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 84, 4)))
	if v1419 != 0 {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v1419
	v1424 = F_fprintf(m, l0, int32(8933820), v21+int32(16))
	mBase = m.M
	v1425 = m.ExcPending
	if v1425 != 0 {
		goto L10
	} else {
		goto L302
	}
L300:
	;
	goto L301
L301:
	;
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18743108, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v1427
	v1430 = F_fprintf(m, l0, int32(8935856), v21)
	mBase = m.M
	v1431 = m.ExcPending
	if v1431 != 0 {
		goto L10
	} else {
		goto L303
	}
L302:
	;
	goto L301
L303:
	;
	v1435 = F_fwrite(m, int32(8940234), int32(87), int32(1), l0)
	mBase = m.M
	v1436 = m.ExcPending
	if v1436 != 0 {
		goto L10
	} else {
		goto L304
	}
L304:
	;
	v1438 = F___pthread_mutex_unlock(m, int32(27745100))
	mBase = m.M
	v1439 = F_fflush(m, l0)
	mBase = m.M
	v1440 = m.ExcPending
	if v1440 != 0 {
		goto L10
	} else {
		goto L305
	}
L305:
	;
	m.G0 = v21 + int32(128)
	return v280
}
func F__Z25write_bin_log_start_alterP3THDRbyb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v5 != 0 {
		v41 = v5
		v42 = int32(0)
		v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1584, 1))))
		if v43 != int32(1) {
			v48 = v42
		} else {
			v46 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v46)
			v48 = v42
		}
		return v48
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 4)))
		if v6 != 0 {
			v41 = v6
			v42 = int32(0)
			v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1584, 1))))
			if v43 != int32(1) {
				v48 = v42
			} else {
				v46 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v46)
				v48 = v42
			}
			return v48
		} else {
			v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2572, 1))))
			if v7 == int32(0) {
				return int32(0)
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
				if v13 != int32(1) {
					v16 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						v20 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1233, 1))) = uint8(v20)
						v22 = int32(0)
						v24 = F__Z28write_bin_log_with_if_existsP3THDbbbb(m, l0, v22, l2, v22)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return int32(0)
						} else {
							if v24 != 0 {
								v26 = int32(1)
								v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
								if v28 == v26 {
									v48 = v26
									return v48
								} else {
									v31 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
									mBase = m.M
									v32 = m.ExcPending
									if v32 != 0 {
										return int32(0)
									} else {
										v33 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1233, 1))) = uint8(v33)
										return int32(1)
									}
								}
							} else {
								v37 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v37)
								return int32(0)
							}
						}
					}
				} else {
					v22 = int32(0)
					v24 = F__Z28write_bin_log_with_if_existsP3THDbbbb(m, l0, v22, l2, v22)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						if v24 != 0 {
							v26 = int32(1)
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
							if v28 == v26 {
								v48 = v26
								return v48
							} else {
								v31 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
								mBase = m.M
								v32 = m.ExcPending
								if v32 != 0 {
									return int32(0)
								} else {
									v33 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1233, 1))) = uint8(v33)
									return int32(1)
								}
							}
						} else {
							v37 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v37)
							return int32(0)
						}
					}
				}
			}
		}
	}
}
