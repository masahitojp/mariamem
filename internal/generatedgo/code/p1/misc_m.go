package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___math_invalid(m *base.Module, l0 float64) float64 {
	var v2 float64
	_ = v2
	v2 = base.F64_sub(l0, l0)
	return base.F64_div(v2, v2)
}
func F___math_uflow(m *base.Module, l0 int32) float64 {
	var v2 float64
	_ = v2
	var v4 float64
	_ = v4
	v2 = float64(1.2882297539194267e-231)
	if l0 != 0 {
		v4 = base.F64_neg(v2)
	} else {
		v4 = v2
	}
	return base.F64_mul(v2, v4)
}
func F___muloti4(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v133 int64
	_ = v133
	var v136 int64
	_ = v136
	var v143 int64
	_ = v143
	var v144 int64
	_ = v144
	var v145 int64
	_ = v145
	var v146 int64
	_ = v146
	var v147 int64
	_ = v147
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v154 int64
	_ = v154
	var v156 int64
	_ = v156
	var v160 int64
	_ = v160
	var v161 int64
	_ = v161
	var v178 int64
	_ = v178
	var v179 int64
	_ = v179
	var v183 int64
	_ = v183
	var v188 int64
	_ = v188
	var v189 int64
	_ = v189
	var v193 int64
	_ = v193
	var v195 int64
	_ = v195
	var v213 int64
	_ = v213
	var v214 int64
	_ = v214
	var v218 int64
	_ = v218
	var v251 int32
	_ = v251
	var v254 int64
	_ = v254
	var v255 int64
	_ = v255
	var v261 int64
	_ = v261
	var v263 int64
	_ = v263
	var v266 int32
	_ = v266
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v278 int64
	_ = v278
	var v279 int64
	_ = v279
	var v284 int64
	_ = v284
	var v285 int64
	_ = v285
	var v288 int64
	_ = v288
	var v292 int64
	_ = v292
	var v299 int64
	_ = v299
	var v310 int64
	_ = v310
	var v312 int64
	_ = v312
	v5 = int64(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	if l1|int64(-9223372036854775807-1) == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v271 = int64(1000000000)
	v272 = int64(0)
	v278 = int64(32)
	v279 = int64(base.Ui64(l1) >> (uint(v278) % 64))
	v284 = int64(4294967295)
	v285 = l1 & v284
	v288 = v285 * v271
	v292 = int64(base.Ui64(v288)>>(uint(v278)%64)) + v285*v272
	v299 = v271*v279 + v292&v284
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v272 + v272*l1 + v279*v272 + int64(base.Ui64(v292)>>(uint(v278)%64)) + int64(base.Ui64(v299)>>(uint(v278)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v288&v284 | v299<<(uint(v278)%64)
	goto L52
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1)
	goto L1
L3:
	;
	if int32(1)&base.B2i32(base.Ui64(l1) < base.Ui64(int64(2))) != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = int32(16)
	v22 = v9 + v21
	v24 = int64(9223372036854775807)
	v25 = int64(1000000000)
	v35 = m.G0
	v37 = v35 - v21
	m.G0 = v37
	v39 = m.G0
	v41 = v39 - v21
	m.G0 = v41
	goto L7
L5:
	;
	v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
	v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8)))
	if v263 == v5 {
		goto L48
	} else {
		goto L49
	}
L7:
	;
	goto L8
L8:
	;
	goto L9
L9:
	;
	goto L14
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = v218 + v183<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 8))) = v133
	v251 = int32(16)
	m.G0 = v41 + v251
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 8)))
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v255
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8))) = v254
	m.G0 = v37 + v251
	goto L5
L12:
	;
	goto L11
L14:
	;
	goto L15
L15:
	;
	v133 = base.I64_div_u_s(v24, v25)
	v136 = base.I64_clz(v25)
	v143 = (v24-v133*v25)<<(uint(v136)%64) | int64(base.Ui64(int64(9223372036854775807))>>(uint(v136^int64(-1))%64))
	v144 = v25 << (uint(v136) % 64)
	v145 = int64(32)
	v146 = int64(base.Ui64(v144) >> (uint(v145) % 64))
	v147 = base.I64_div_u_s(v143, v146)
	v150 = int64(-1) << (uint(v136) % 64)
	v151 = int64(4294967295)
	v154 = int64(base.Ui64(v150) >> (uint(v145) % 64))
	v156 = v144 & v151
	v160 = v143 - v147*v146
	v161 = v147
	goto L32
L32:
	;
	if base.Ui64(v161) <= base.Ui64(int64(4294967295)) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v188 = v143<<(uint(int64(32))%64) | v154 - v183*v144
	v189 = base.I64_div_u_s(v188, v146)
	v193 = v188 - v189*v146
	v195 = v189
	goto L40
L34:
	;
	goto L33
L35:
	;
	if base.Ui64(v161*v156) <= base.Ui64(v160<<(uint(int64(32))%64)|v154) {
		v183 = v161
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v178 = v161 - int64(1)
	v179 = v146 + v160
	if base.Ui64(v179) < base.Ui64(int64(4294967296)) {
		v160 = v179
		v161 = v178
		goto L32
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v183 = v178
	goto L34
L40:
	;
	if base.Ui64(v195) <= base.Ui64(int64(4294967295)) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L12
L42:
	;
	goto L41
L43:
	;
	if base.Ui64(v195*v156) <= base.Ui64(v193<<(uint(int64(32))%64)|v150&v151) {
		v218 = v195
		goto L42
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v213 = v195 - int64(1)
	v214 = v193 + v146
	if base.Ui64(v214) < base.Ui64(int64(4294967296)) {
		v193 = v214
		v195 = v213
		goto L40
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	v218 = v213
	goto L42
L48:
	;
	v266 = base.B2i32(base.Ui64(v261) < base.Ui64(l1))
	goto L50
L49:
	;
	v266 = base.B2i32(base.Ui64(v263) < base.Ui64(v5))
	goto L50
L50:
	;
	if v266 != 0 {
		goto L2
	} else {
		goto L51
	}
L51:
	;
	goto L1
L52:
	;
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v310
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v312
	m.G0 = v9 + int32(48)
	return
}
func F_mariadb_sleep_for_space(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v47 int64
	_ = v47
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v56 int64
	_ = v56
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	if v14 == int32(0) {
		v18 = m.G0
		v19 = int32(16)
		v20 = v18 - v19
		m.G0 = v20
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = base.I64_extend_i32_u(l0)
		v26 = F_clock_nanosleep(m, v20)
		mBase = m.M
		m.G0 = v20 + v19
		m.G0 = v9 + int32(32)
		return
	} else {
		v33 = m.G0
		v34 = int32(16)
		v35 = v33 - v34
		m.G0 = v35
		v38 = F___clock_gettime(m, int32(0), v35)
		mBase = m.M
		v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
		v40 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))))
		m.G0 = v35 + v34
		v47 = base.I64_div_u_s(v40, int64(1000))
		v52 = int64(1000000000)
		v54 = (v39*int64(1000000)+v47)*int64(1000) + base.I64_extend_i32_u(l0)*v52
		v56 = base.I64_div_u_s(v54, v52)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v56
		v60 = v54 - v56*v52
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = uint32(v60)
		v63 = v14 + int32(16276)
		v64 = F___pthread_mutex_lock(m, v63)
		mBase = m.M
		v66 = v14 + int32(16304)
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4)))
		m.T0[v74].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v14, v66, v63, int32(18547956), v9+int32(20), int32(8800430), int32(8702651), int32(8900))
		mBase = m.M
		v76 = m.ExcPending
		if v76 != 0 {
			return
		} else {
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10404, 4)))
			if v77 == int32(0) {
				v80 = F___pthread_cond_timedwait(m, v66, v63, v9)
				mBase = m.M
			} else {
			}
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
			m.T0[v87].(func(*base.Module, int32, int32, int32, int32, int32))(m, v14, v9+int32(20), int32(8800430), int32(8702651), int32(8904))
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return
			} else {
				m.G0 = v9 + int32(32)
				return
			}
		}
	}
}
func F_mem_root_dynamic_array_get_val(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	return v3 + v4*l1
}
func F_myisam_update_optimizer_costs(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = int64(4562322844880790397)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(4544316775076257693)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(4546312417637127887)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(4558213387610670816)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = int64(4535250620027457125)
	return
}
