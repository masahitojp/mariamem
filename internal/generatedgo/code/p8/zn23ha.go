package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN23ha_innodb_binlog_reader15init_legacy_posEP3THDPKcy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v126 int64
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	var v146 int64
	_ = v146
	var v155 int32
	_ = v155
	var v160 int64
	_ = v160
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v207 int64
	_ = v207
	var v210 int32
	_ = v210
	var v216 int64
	_ = v216
	var v218 int64
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int64
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	if l2 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 + int32(32)
	return v287
L2:
	;
	v146 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	if base.Ui64(v146) < base.Ui64(v143) {
		goto L39
	} else {
		goto L40
	}
L3:
	;
	v19 = int32(27614572)
	v20 = F___pthread_mutex_lock(m, v19)
	mBase = m.M
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614616, 0, 8)))
	v24 = F___pthread_mutex_unlock(m, v19)
	mBase = m.M
	v143 = v22
	goto L2
L4:
	;
	goto L5
L5:
	;
	v25 = int32(8863674)
	goto L9
L6:
	;
	v137 = int32(0)
	F_my_error(m, int32(1373), v137, v137)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L34
	} else {
		goto L38
	}
L7:
	;
	if v66-v68 != 0 {
		goto L6
	} else {
		goto L22
	}
L9:
	;
	goto L10
L10:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v32 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	goto L7
L12:
	;
	v64 = v25
	v66 = int32(0)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v40 = l2 + int32(1)
	v41 = v25
	v42 = int32(6)
	v43 = v32
	goto L16
L15:
	;
	v64 = v60
	v66 = v62
	goto L11
L16:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v43 != v45 {
		v60 = v41
		v62 = v43
		goto L15
	} else {
		goto L18
	}
L17:
	;
	v60 = v54
	v62 = int32(0)
	goto L15
L18:
	;
	if v45 == int32(0) {
		v60 = v41
		v62 = v43
		goto L15
	} else {
		goto L19
	}
L19:
	;
	if v42 == int32(0) {
		v60 = v41
		v62 = v43
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v51 = int32(1)
	v54 = v41 + v51
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v55 != 0 {
		v40 = v40 + v51
		v41 = v54
		v42 = v42 - v51
		v43 = v55
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	v76 = F_strlen(m, l2)
	mBase = m.M
	if base.Ui32(v76) < base.Ui32(int32(12)) {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	v81 = l2 + v76 - int32(4)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8708741, 0, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v86 == int32(0) {
		v109 = v85
		v110 = v86
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v110-v109 != 0 {
		goto L6
	} else {
		goto L32
	}
L25:
	;
	goto L24
L26:
	;
	if v85 != v86 {
		v109 = v85
		v110 = v86
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v94 = v81 + int32(1)
	v95 = int32(8708742)
	goto L28
L28:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	if v99 == int32(0) {
		v109 = v98
		v110 = v99
		goto L25
	} else {
		goto L30
	}
L29:
	;
	v109 = v98
	v110 = v99
	goto L25
L30:
	;
	v102 = int32(1)
	if v98 == v99 {
		v94 = v94 + v102
		v95 = v95 + v102
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v112-int32(48))&int32(255)) {
		goto L6
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = int32(0)
	v126 = F_strtoull(m, l2+int32(7), v15+int32(28), int32(10))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	return int32(0)
L35:
	;
	if v126 == int64(-1) {
		goto L6
	} else {
		goto L36
	}
L36:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	if v132 == v81 {
		v143 = v126
		goto L2
	} else {
		goto L37
	}
L37:
	;
	goto L6
L38:
	;
	v287 = int32(-1)
	goto L1
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = int32(8597688)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(8732641)
	F_my_error(m, int32(1220), int32(0), v15)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L34
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 8))) = v143
	v160 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4))))
	if base.Ui64(int64(4294967295)<<(uint(v160)%64)) <= base.Ui64(l3) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v287 = int32(-1)
	goto L1
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = l3
	F_my_error(m, int32(4251), int32(0), v15+int32(16))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L34
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v172 = l0 + int32(40)
	v174 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4))))
	if base.Ui64(v174) < base.Ui64(l3) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v287 = int32(-1)
	goto L1
L47:
	;
	v176 = l3
	goto L49
L48:
	;
	v176 = v174
	goto L49
L49:
	;
	F__ZN19binlog_chunk_reader4seekEyy(m, v172, v143, v176&(int64(-1)<<(uint(v160)%64)))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L34
	} else {
		goto L50
	}
L50:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	v187 = base.I32_wrap_i64(v176) & (v184 - int32(1))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 64, 4)))
	if v188 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	F__ZN19binlog_chunk_reader7releaseEb(m, v172, int32(1))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L34
	} else {
		goto L71
	}
L52:
	;
	v191 = F__ZN19binlog_chunk_reader18fetch_current_pageEv(m, v172)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L34
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v198 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 34, 1))) = uint8(v198)
	v201 = int32(255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 32, 2))) = uint16(v201)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 28, 4))) = v198
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 20, 8))) = int64(0)
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 40, 8)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	v216 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 16, 4))))
	v218 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4))))
	if v216 == int64(base.Ui64(v207)>>(uint(v218)%64)) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	if base.Ui32(int32(-3)) < base.Ui32(v191-int32(1)) {
		v267 = v191
		goto L51
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v221 = base.I32_wrap_i64(v207) & (v210 - int32(1))
	goto L59
L58:
	;
	v221 = v210 - int32(4)
	goto L59
L59:
	;
	if base.Ui32(v187) < base.Ui32(v221) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v223 = v187
	goto L62
L61:
	;
	v223 = v221
	goto L62
L62:
	;
	if v223 == int32(0) {
		v267 = v198
		goto L51
	} else {
		goto L63
	}
L63:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 64, 4)))
	v233 = int32(0)
	goto L64
L64:
	;
	v240 = v226 + v233
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	if base.Ui32((v241+int32(1))&int32(255)) < base.Ui32(int32(2)) {
		v267 = v198
		goto L51
	} else {
		goto L66
	}
L65:
	;
	v267 = v198
	goto L51
L66:
	;
	v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(1))), 0, 2))))
	v252 = v250 + int32(3)
	if base.Ui32(v221) < base.Ui32(v252) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v254 = v221
	goto L69
L68:
	;
	v254 = v252
	goto L69
L69:
	;
	v255 = v254 + v233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 20, 4))) = v255
	if base.Ui32(v255) < base.Ui32(v223) {
		v233 = v255
		goto L64
	} else {
		goto L70
	}
L70:
	;
	goto L65
L71:
	;
	v273 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v273)
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v275
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = base.I64_extend_i32_u(v277 + v278<<(uint(v280)%32))
	v287 = v267
	goto L1
}
func F__ZN23ha_innodb_binlog_reader18enable_single_fileEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v4 int64
	_ = v4
	var v7 int64
	_ = v7
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 8)))
	if v4 == int64(-1) {
		v7 = v3
	} else {
		v7 = v4
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v7
	return
}
