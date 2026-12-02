package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIyN12recovery_mdl9table_mdlEEENS_22__unordered_map_hasherIyS4_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS4_S9_S7_Lb1EEENS_9allocatorIS4_EEE4findIyEENS_15__hash_iteratorIPNS_11__hash_nodeIS4_PvEEEERKT_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v77 int64
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v108 int32
	_ = v108
	v3 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v8 == v3 {
		v108 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v108
L2:
	;
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v13 = int32(1540483477)
	v14 = base.I32_wrap_i64(v11) * v13
	v15 = int32(24)
	v28 = base.I32_wrap_i64(int64(base.Ui64(v11)>>(uint(int64(32))%64))) * v13
	v34 = ((int32(base.Ui32(v14)>>(uint(v15)%32))^v14)*v13^int32(-561034072))*v13 ^ (int32(base.Ui32(v28)>>(uint(v15)%32))^v28)*v13
	v39 = (int32(base.Ui32(v34)>>(uint(int32(13))%32)) ^ v34) * v13
	v42 = int32(base.Ui32(v39)>>(uint(int32(15))%32)) ^ v39
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v44 = int32(1)
	v47 = base.I32_popcnt(v8)
	if base.Ui32(v47) <= base.Ui32(v44) {
		v52 = v42 & (v8 - v44)
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v52<<(uint(int32(2))%32))), 0, 4)))
	if v56 == int32(0) {
		v108 = v3
		goto L1
	} else {
		goto L6
	}
L4:
	;
	if base.Ui32(v42) < base.Ui32(v8) {
		v52 = v42
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v51 = base.I32_rem_u_s(v42, v8)
	v52 = v51
	goto L3
L6:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if v59 == int32(0) {
		v108 = v3
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if base.Ui32(v47) < base.Ui32(int32(2)) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v108 = v96
	goto L1
L9:
	;
	v66 = v59
	goto L12
L10:
	;
	goto L11
L11:
	;
	v80 = v59
	goto L21
L12:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	if v42 != v73 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v108 = v3
	goto L1
L14:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v79 != 0 {
		v66 = v79
		goto L12
	} else {
		goto L20
	}
L15:
	;
	if (v8-int32(1))&v73 != v52 {
		v108 = v3
		goto L1
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 8)))
	if v77 == v11 {
		v96 = v66
		goto L8
	} else {
		goto L19
	}
L18:
	;
	goto L14
L19:
	;
	goto L14
L20:
	;
	goto L13
L21:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	if v42 != v87 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v108 = v3
	goto L1
L23:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if v95 != 0 {
		v80 = v95
		goto L21
	} else {
		goto L32
	}
L24:
	;
	if base.Ui32(v8) <= base.Ui32(v87) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 8)))
	if v93 == v11 {
		v96 = v80
		goto L8
	} else {
		goto L31
	}
L27:
	;
	v90 = base.I32_rem_u_s(v87, v8)
	v91 = v90
	goto L29
L28:
	;
	v91 = v87
	goto L29
L29:
	;
	if v91 != v52 {
		v108 = v3
		goto L1
	} else {
		goto L30
	}
L30:
	;
	goto L23
L31:
	;
	goto L23
L32:
	;
	goto L22
}
