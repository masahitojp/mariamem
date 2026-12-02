package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_flush_partitioned_key_cache_blocks(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v31 int64
	_ = v31
	var v37 int64
	_ = v37
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v91 int32
	_ = v91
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
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v159 int64
	_ = v159
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v277 int32
	_ = v277
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	v5 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v17 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	return v296
L2:
	;
	v296 = v5
	goto L1
L3:
	;
	goto L4
L4:
	;
	switch l3 {
	case 0, 3:
		goto L6
	default:
		goto L5
	}
L5:
	;
	v167 = v5
	v169 = v5
	goto L34
L6:
	;
	v27 = v5
	v31 = int64(0)
	goto L7
L7:
	;
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if int64(base.Ui64(v37)>>(uint(v31)%64))&int64(1) == int64(0) {
		v148 = v27
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v296 = v148
	goto L1
L9:
	;
	v159 = v31 + int64(1)
	if v159 != base.I64_extend_i32_u(v17) {
		v27 = v148
		v31 = v159
		goto L7
	} else {
		goto L33
	}
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+base.I32_wrap_i64(v31)<<(uint(int32(2))%32))), 0, 4)))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if v49 == int32(0) {
		v148 = v27
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v53 = v48 + int32(108)
	v54 = F___pthread_mutex_lock(m, v53)
	mBase = m.M
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 4)))
	if v55 <= int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v140 = F___pthread_mutex_unlock(m, v53)
	mBase = m.M
	v148 = v27 | v131
	goto L9
L13:
	;
	v131 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 68, 4))) = v59 + int32(1)
	v63 = F_flush_key_blocks_int(m, v48, l1, l3)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 68, 4)))
	v69 = v67 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 68, 4))) = v69
	if v69 != 0 {
		v131 = v63
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 140, 4)))
	if v71 == int32(0) {
		v131 = v63
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 84, 4)))
	v80 = v74
	goto L20
L20:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 84, 4)))
	v92 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 84, 4))) = v92
	v95 = v80 + int32(4)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v97 == v92 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 140, 4))) = int32(0)
	v131 = v63
	goto L12
L22:
	;
	if v80 != v71 {
		v80 = v91
		goto L20
	} else {
		goto L32
	}
L23:
	;
	v101 = F___private_cond_signal(m, v95, int32(1))
	mBase = m.M
	goto L22
L24:
	;
	goto L25
L25:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
	if v102 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v104 = v80 + int32(12)
	goto L29
L27:
	;
	goto L28
L28:
	;
	goto L22
L29:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v111 = base.AtomicRmwCmpxchg32(m, v104, int32(0), v107, v107+int32(1))
	if v107 != v111 {
		goto L29
	} else {
		goto L31
	}
L30:
	;
	F___wasilibc_futex_wake_wasix(m, v104, int32(1))
	mBase = m.M
	goto L28
L31:
	;
	goto L30
L32:
	;
	goto L21
L33:
	;
	goto L8
L34:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+v169<<(uint(int32(2))%32))), 0, 4)))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	if v182 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v296 = v277
	goto L1
L36:
	;
	v184 = v181 + int32(108)
	v185 = F___pthread_mutex_lock(m, v184)
	mBase = m.M
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 48, 4)))
	if v186 <= int32(0) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v277 = v167
	goto L38
L38:
	;
	v288 = v169 + int32(1)
	if v288 != v17 {
		v167 = v277
		v169 = v288
		goto L34
	} else {
		goto L59
	}
L39:
	;
	v269 = F___pthread_mutex_unlock(m, v184)
	mBase = m.M
	v277 = v167 | v266
	goto L38
L40:
	;
	v266 = int32(0)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 68, 4))) = v190 + int32(1)
	v194 = F_flush_key_blocks_int(m, v181, l1, l3)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L16
	} else {
		goto L43
	}
L43:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 68, 4)))
	v198 = v196 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 68, 4))) = v198
	if v198 != 0 {
		v266 = v194
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 140, 4)))
	if v200 == int32(0) {
		v266 = v194
		goto L39
	} else {
		goto L45
	}
L45:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 84, 4)))
	v209 = v203
	goto L46
L46:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 84, 4)))
	v221 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 84, 4))) = v221
	v224 = v209 + int32(4)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	if v226 == v221 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 140, 4))) = int32(0)
	v266 = v194
	goto L39
L48:
	;
	if v209 != v200 {
		v209 = v220
		goto L46
	} else {
		goto L58
	}
L49:
	;
	v230 = F___private_cond_signal(m, v224, int32(1))
	mBase = m.M
	goto L48
L50:
	;
	goto L51
L51:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 12, 4)))
	if v231 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v233 = v209 + int32(12)
	goto L55
L53:
	;
	goto L54
L54:
	;
	goto L48
L55:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v240 = base.AtomicRmwCmpxchg32(m, v233, int32(0), v236, v236+int32(1))
	if v236 != v240 {
		goto L55
	} else {
		goto L57
	}
L56:
	;
	F___wasilibc_futex_wake_wasix(m, v233, int32(1))
	mBase = m.M
	goto L54
L57:
	;
	goto L56
L58:
	;
	goto L47
L59:
	;
	goto L35
}
func F_partitioned_key_cache_insert(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int64
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v90 int32
	_ = v90
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v15 = base.I64_extend_i32_u(v14)
	v16 = base.I64_div_u_s(l2, v15)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v20 = base.I32_rem_u_s(l1+base.I32_wrap_i64(v16), v19)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v20<<(uint(int32(2))%32))), 0, 4)))
	v28 = v14 - base.I32_wrap_i64(l2-v15*v16)
	if base.Ui32(l5) < base.Ui32(v28) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v90
L2:
	;
	v30 = l5
	goto L4
L3:
	;
	v30 = v28
	goto L4
L4:
	;
	v31 = F_simple_key_cache_insert(m, v24, l1, l2, l3, l4, v30)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v31 != 0 {
		v90 = v12
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v35 = l5 - v30
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v41 = l2 + base.I64_extend_i32_u(v30)
	v44 = v35
	v45 = l4 + v30
	goto L11
L9:
	;
	goto L10
L10:
	;
	v90 = int32(0)
	goto L1
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v53 = base.I64_div_u_s(v41, base.I64_extend_i32_u(v51))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v57 = base.I32_rem_u_s(l1+base.I32_wrap_i64(v53), v56)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v57<<(uint(int32(2))%32))), 0, 4)))
	if base.Ui32(v44) < base.Ui32(v51) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v63 = v44
	goto L15
L14:
	;
	v63 = v51
	goto L15
L15:
	;
	v64 = F_simple_key_cache_insert(m, v61, l1, v41, l3, v45, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L5
	} else {
		goto L16
	}
L16:
	;
	if v64 != 0 {
		v90 = v12
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v69 = v44 - v63
	if v69 != 0 {
		v41 = v41 + base.I64_extend_i32_u(v63)
		v44 = v69
		v45 = v63 + v45
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L12
}
