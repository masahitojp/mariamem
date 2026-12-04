package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11fil_space_t10reopen_allEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int64
	_ = v113
	var v117 int64
	_ = v117
	var v121 int64
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v230 int32
	_ = v230
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(18741652)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4))) = v12 + int32(1)
	v17 = int32(18741656)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741656, 0, 4)))
	if v18 != v17 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = v18
	goto L5
L2:
	;
	v230 = v12
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4))) = v230
	m.G0 = v8 + int32(16)
	return
L4:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741652, 0, 4)))
	v230 = v222 - int32(1)
	goto L3
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
	if v26 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8879175), int32(8704221), int32(1391))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L30
	} else {
		goto L59
	}
L7:
	;
	goto L6
L8:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v213 != int32(18741656) {
		v23 = v213
		goto L5
	} else {
		goto L58
	}
L9:
	;
	v30 = v26
	goto L10
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	if v34 == int32(-1) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v40 = base.AtomicRmwOr32(m, v23, int32(76), int32(536870912))
	if base.Ui32(int32(536870911)) < base.Ui32(v40) {
		goto L8
	} else {
		goto L16
	}
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
	if v37 != 0 {
		v30 = v37
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	goto L8
L16:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
	if v43 == int32(0) {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v46 = v43
	goto L18
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	if v51 == int32(-1) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L8
L20:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
	if v207 != 0 {
		v46 = v207
		goto L18
	} else {
		goto L57
	}
L21:
	;
	v59 = int32(-10000)
	goto L23
L22:
	;
	if v188&int32(-536870912) != int32(536870912) {
		goto L20
	} else {
		goto L55
	}
L23:
	;
	v61 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v23, int32(76), 4)))))
	if v61&int32(-536870912) != int32(536870912) {
		v188 = v61
		goto L22
	} else {
		goto L25
	}
L24:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	v161 = F__Z18os_file_close_funci(m, v160)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L30
	} else {
		goto L47
	}
L25:
	;
	if v61&int32(268435455) != 0 {
		v95 = v61
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	v98 = base.AtomicRmwAdd32(m, v23, int32(76), int32(1))
	v100 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(100000)
	v109 = m.G0
	v111 = v109 - int32(16)
	m.G0 = v111
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 8)))
	if v113 <= int64(0) {
		goto L36
	} else {
		goto L37
	}
L28:
	;
	v69 = base.AtomicLoad32_8u(m, v46, int32(24))
	if v69 != 0 {
		v95 = v61
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v72 = base.AtomicRmwAdd32(m, v23, int32(76), int32(1))
	v74 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	v76 = F__Z18os_file_flush_funci(m, v75)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return
L31:
	;
	v79 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v80 = int32(1)
	v82 = base.AtomicRmwSub32(m, v23, int32(76), v80)
	v84 = v82 - v80
	if v84&int32(-536870912) != int32(536870912) {
		v188 = v84
		goto L22
	} else {
		goto L32
	}
L32:
	;
	if v84&int32(268435455) != 0 {
		v95 = v84
		goto L27
	} else {
		goto L33
	}
L33:
	;
	v92 = base.AtomicLoad32_8u(m, v46, int32(24))
	if v92 == int32(0) {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	v95 = v84
	goto L27
L35:
	;
	v149 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v152 = base.AtomicRmwSub32(m, v23, int32(76), int32(1))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	if v153 == int32(-1) {
		goto L20
	} else {
		goto L45
	}
L36:
	;
	m.G0 = v111 + int32(16)
	goto L35
L37:
	;
	v117 = base.I64_div_u_s(v113, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8))) = v117
	v121 = v117*int64(3294967296) + v113
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = uint32(v121)
	v123 = m.G1
	goto L38
L38:
	;
	v129 = F_clock_nanosleep(m, v111)
	mBase = m.M
	if v129 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L36
L40:
	;
	v130 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v129
	v134 = int32(-1)
	goto L42
L41:
	;
	v134 = int32(0)
	goto L42
L42:
	;
	if v134 != int32(-1) {
		goto L36
	} else {
		goto L43
	}
L43:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	if v137 == int32(27) {
		goto L38
	} else {
		goto L44
	}
L44:
	;
	goto L39
L45:
	;
	v157 = v59 + int32(1)
	if v157 == int32(0) {
		v188 = v95
		goto L22
	} else {
		goto L46
	}
L46:
	;
	v59 = v157
	goto L23
L47:
	;
	if v161 == int32(0) {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 1))))
	if v168&int32(16) != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v171 = int32(3)
	goto L51
L50:
	;
	v171 = int32(1)
	goto L51
L51:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	v179 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v165, v171, int32(100), base.B2i32(v174 != int32(0)), v8+int32(8))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L30
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))) = v179
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))))
	if v182 != 0 {
		goto L20
	} else {
		goto L53
	}
L53:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8465871), int32(8704221), int32(1398))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L30
	} else {
		goto L54
	}
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L55:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v188 & int32(268435455)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v194
	F__Z15sql_print_errorPKcz(m, int32(8473609), v8)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L30
	} else {
		goto L56
	}
L56:
	;
	goto L20
L57:
	;
	goto L19
L58:
	;
	goto L4
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
