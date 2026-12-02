package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Sys_var_flagsetC2EPKcS1_ilm8CMD_LINEPS1_yP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_Pi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) {
	mBase := m.M
	_ = mBase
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
	var v17 int64
	_ = v17
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v78 int32
	_ = v78
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v131 int64
	_ = v131
	var v138 int64
	_ = v138
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	v9 = int32(0)
	v11 = m.G0
	v12 = int32(80)
	v13 = v11 - v12
	m.G0 = v13
	v15 = int32(27470980)
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v28 = m.G0
	v30 = v28 - int32(16)
	m.G0 = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16763088)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	v46 = F_strlen(m, l1)
	mBase = m.M
	v47, v47__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(40), v47, v47__h)
	base.Simd_p_v128_store(m, l0, v12, v47, v47__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v46
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = l6
	base.Simd_p_v128_store(m, l0, int32(64), v47, v47__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = base.I32_wrap_i64(v17)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l3 + int32(27400680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = base.I32_wrap_i64(int64(base.Ui64(v17) >> (uint(int64(32)) % 64)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l0
	goto L2
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16845636)
	v90 = l0 + int32(128)
	v92 = l5
	v96 = int32(0)
	goto L9
L2:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470980, 4, 4)))
	if v78 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470980, 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(18559016)
	m.G0 = v30 + int32(16)
	goto L1
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = l0
	goto L5
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470980, 0, 4))) = l0
	goto L5
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v96
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	if v105 != 0 {
		v92 = v92 + int32(4)
		v96 = v96 + int32(1)
		goto L9
	} else {
		goto L11
	}
L10:
	;
	v108 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16850340)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v118 | int32(15)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(27400680))), 0, 8))) = l6
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v126) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	goto L10
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4))) = int32(8823954)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = l1
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v227 = F_fprintf(m, v223, int32(8950671), v13-int32(-64))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L29
	} else {
		goto L36
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = int32(8889772)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = l1
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v214 = F_fprintf(m, v210, int32(8950671), v13+int32(32))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L29
	} else {
		goto L34
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = int32(8811699)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = l1
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v201 = F_fprintf(m, v197, int32(8950671), v13+int32(16))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L29
	} else {
		goto L32
	}
L15:
	;
	if base.Ui32(int32(66)) <= base.Ui32(v126) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8818659)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l1
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v188 = F_fprintf(m, v186, int32(8950671), v13)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L29
	} else {
		goto L30
	}
L18:
	;
	v131 = int64(-1)
	v138 = int64(1)
	if base.Ui64((v131<<(uint(base.I64_extend_i32_u(v126-int32(2)))%64)^v131)<<(uint(v138)%64)|v138) < base.Ui64(l6) {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v126<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8449316, 0, 1))))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v153 == int32(0) {
		v176 = v152
		v177 = v153
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v177-v176 != 0 {
		goto L12
	} else {
		goto L28
	}
L21:
	;
	goto L20
L22:
	;
	if v152 != v153 {
		v176 = v152
		v177 = v153
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v161 = v148 + int32(1)
	v162 = int32(8449317)
	goto L24
L24:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	if v166 == int32(0) {
		v176 = v165
		v177 = v166
		goto L21
	} else {
		goto L26
	}
L25:
	;
	v176 = v165
	v177 = v166
	goto L21
L26:
	;
	v169 = int32(1)
	if v165 == v166 {
		v161 = v161 + v169
		v162 = v162 + v169
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	m.G0 = v13 + int32(80)
	return
L29:
	;
	return
L30:
	;
	F_exit(m, int32(255))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	F_exit(m, int32(255))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	F_exit(m, int32(255))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L29
	} else {
		goto L35
	}
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	F_exit(m, int32(255))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
