package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int64
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v171 int32
	_ = v171
	v11 = l0 + int32(4)
	v14 = int32(0)
	goto L2
L1:
	;
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, l0)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L13
	} else {
		goto L37
	}
L2:
	;
	if v14 != 0 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v137 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v28 = v23
	v29 = v25
	goto L5
L5:
	;
	v36 = v29 - int32(1)
	if v36&v28&int32(65531) == int32(112) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v126 = int32(65535)
	v128 = (v125 + v126) & v119
	switch v128&v126 - int32(99) {
	case 0, 2:
		goto L26
	default:
		goto L27
	}
L7:
	;
	goto L6
L8:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v108 = int32(65535)
	v110 = (v107 + v108) & v101
	switch v110&v108 - int32(99) {
	case 0, 2:
		v28 = v101
		v29 = v107
		goto L5
	default:
		goto L24
	}
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 168, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	if v44 == int32(-1) {
		v119 = v28
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v55 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v55
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-int32(2))), 0, 2))))
	v60 = int32(8)
	v66 = (v59<<(uint(v60)%32) | int32(base.Ui32(v59)>>(uint(v60)%32))) & int32(65535)
	v70 = v28 & (v55 - v29)
	v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 42, 1))))
	if v71 < v55 {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	v48 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, l0, l1, int32(0))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v48 == int32(0) {
		v101 = v52
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v119 = v52
	goto L7
L16:
	;
	v99 = v70 + v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v99
	v101 = v99
	goto L8
L17:
	;
	v96 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v96
	v119 = v96
	goto L7
L18:
	;
	if v59 == int32(0) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	v79 = v66
	v80 = int32(116)
	goto L20
L20:
	;
	if base.Ui32(v79) < base.Ui32(v80) {
		goto L17
	} else {
		goto L22
	}
L21:
	;
	v79 = v36 & (v28 + v66)
	v80 = int32(112)
	goto L20
L22:
	;
	v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(40))), 0, 2))))
	v85 = int32(8)
	if base.Ui32(v79) <= base.Ui32((v84<<(uint(v85)%32)|int32(base.Ui32(v84)>>(uint(v85)%32)))&int32(65535)) {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	goto L17
L24:
	;
	if v110&int32(65531) == int32(112) {
		v28 = v101
		v29 = v107
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v119 = v101
	goto L7
L26:
	;
	goto L3
L27:
	;
	if v128&int32(65531) != int32(112) {
		v14 = v119
		goto L2
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v150 != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	F_dlfree(m, v137)
	mBase = m.M
	goto L29
L31:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v141 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v145 = F_malloc_usable_size(m, v137)
	mBase = m.M
	v148 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v145))
	goto L30
L33:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v150, int32(1))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L13
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v154 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v154
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v154
	return v154
L36:
	;
	goto L35
L37:
	;
	return v14
}
